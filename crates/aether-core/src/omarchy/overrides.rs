use std::{
    collections::{BTreeMap, BTreeSet},
    fs,
    io::{self, Write},
    os::{fd::AsRawFd, unix::fs::PermissionsExt},
    path::{Path, PathBuf},
    process::Command,
};

use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};

use super::{
    themes::filename,
    toml_edit::{ALIASES, canonical_key, get, toml_literal},
};
use crate::{
    Result,
    color::{ALL_CANONICAL_KEYS, Colors, hex_to_rgb, is_hex_color, rgb_to_hex},
    error,
    files::{atomic_write, env_path, home, remove_if_present},
};

pub type AppOverrides = BTreeMap<String, Colors>;
pub const OVERRIDES_FILE: &str = "aether-overrides.json";

const APPS: [(&str, &str, &str); 8] = [
    ("alacritty", "Alacritty", "alacritty.toml"),
    ("btop", "Btop", "btop.theme"),
    ("chromium", "Chromium", "chromium.theme"),
    ("foot", "Foot", "foot.ini"),
    ("ghostty", "Ghostty", "ghostty.conf"),
    ("kitty", "Kitty", "kitty.conf"),
    ("neovim", "Neovim", "neovim.lua"),
    ("vscode", "VS Code", "vscode-theme.json"),
];

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct OverrideApp {
    pub id: String,
    pub label: String,
    pub file: String,
    pub keys: Vec<String>,
}

#[derive(Default, PartialEq, Eq, Serialize, Deserialize)]
struct OverridesDoc {
    version: u32,
    apps: AppOverrides,
    #[serde(
        default,
        rename = "generatedSha256",
        skip_serializing_if = "Colors::is_empty"
    )]
    generated_sha256: Colors,
}

impl OverridesDoc {
    fn load(theme_dir: &Path) -> Self {
        fs::read(theme_dir.join(OVERRIDES_FILE))
            .ok()
            .and_then(|data| serde_json::from_slice(&data).ok())
            .unwrap_or_default()
    }

    fn manages(&self, app: &str, path: &Path) -> bool {
        self.apps.contains_key(app)
            && file_hash(path).is_some_and(|actual| {
                self.generated_sha256
                    .get(app)
                    .is_none_or(|expected| actual == *expected)
            })
    }
}

fn sha256(bytes: &[u8]) -> String {
    format!("{:x}", Sha256::digest(bytes))
}

fn file_hash(path: &Path) -> Option<String> {
    if !fs::symlink_metadata(path).ok()?.is_file() {
        return None;
    }
    fs::read(path).ok().map(|bytes| sha256(&bytes))
}

pub fn theme_override_apps() -> Vec<String> {
    APPS.iter().map(|(app, _, _)| (*app).into()).collect()
}

pub fn supports_theme_override(app: &str) -> bool {
    APPS.iter().any(|(id, _, _)| *id == app)
}

fn app_file(app: &str) -> Result<&'static str> {
    APPS.iter()
        .find(|(id, _, _)| *id == app)
        .map(|(_, _, file)| *file)
        .ok_or_else(|| error(format!("unknown override app {app:?}")))
}

pub fn template_dirs() -> Vec<PathBuf> {
    let mut dirs = vec![home().join(".config/omarchy/themed")];
    if let Some(root) = env_path("OMARCHY_PATH") {
        dirs.push(root.join("default/themed"));
    }
    dirs.extend([
        "/usr/share/omarchy/default/themed".into(),
        home().join(".local/share/omarchy/default/themed"),
    ]);
    dirs
}

fn read_template(file: &str) -> Result<String> {
    template_dirs()
        .into_iter()
        .find_map(|dir| fs::read_to_string(dir.join(format!("{file}.tpl"))).ok())
        .ok_or_else(|| error(format!("no Omarchy template for {file}")))
}

fn tokens(content: &str) -> impl Iterator<Item = (&str, &str, &str)> {
    let mut remaining = content;
    std::iter::from_fn(move || {
        let (prefix, rest) = remaining.split_once("{{")?;
        let end = rest.find("}}")?;
        let token = &rest[..end];
        remaining = &rest[end + 2..];
        Some((prefix, token, remaining))
    })
}

fn split_suffix(name: &str) -> (&str, &str) {
    for suffix in ["_strip", "_rgb"] {
        if let Some(base) = name.strip_suffix(suffix) {
            return (base, suffix);
        }
    }
    (name, "")
}

fn template_keys(content: &str) -> Vec<String> {
    let mut seen = BTreeSet::new();
    for (_, token, _) in tokens(content) {
        let parts: Vec<_> = token.split_whitespace().collect();
        let names = match parts.as_slice() {
            [command, _, _, ..] if command.starts_with("mix") => &parts[1..3],
            [_, ..] => &parts[..1],
            [] => continue,
        };
        seen.extend(names.iter().map(|name| canonical_key(split_suffix(name).0)));
    }
    ALL_CANONICAL_KEYS
        .into_iter()
        .filter(|key| seen.contains(key))
        .map(String::from)
        .collect()
}

pub fn list_override_apps() -> Vec<OverrideApp> {
    APPS.into_iter()
        .filter_map(|(id, label, file)| {
            Some(OverrideApp {
                id: id.into(),
                label: label.into(),
                file: file.into(),
                keys: template_keys(&read_template(file).ok()?),
            })
        })
        .collect()
}

pub fn load_app_overrides(theme_dir: impl AsRef<Path>) -> AppOverrides {
    let theme_dir = theme_dir.as_ref();
    let doc = OverridesDoc::load(theme_dir);
    doc.apps
        .into_iter()
        .filter(|(app, _)| {
            let Ok(file) = app_file(app) else {
                return false;
            };
            let path = theme_dir.join(file);
            if fs::symlink_metadata(&path).is_err() {
                return true;
            }
            file_hash(&path).is_some_and(|actual| {
                doc.generated_sha256
                    .get(app)
                    .is_none_or(|expected| actual == *expected)
            })
        })
        .map(|(app, keys)| {
            let keys = keys
                .into_iter()
                .filter_map(|(key, value)| {
                    let value = value.trim().to_ascii_lowercase();
                    is_hex_color(&value).then_some((key, value))
                })
                .collect();
            (app, keys)
        })
        .collect()
}

pub fn hand_written_apps(theme_dir: impl AsRef<Path>) -> Vec<String> {
    let theme_dir = theme_dir.as_ref();
    if theme_dir.as_os_str().is_empty() {
        return Vec::new();
    }
    let managed = OverridesDoc::load(theme_dir);
    APPS.into_iter()
        .filter_map(|(app, _, file)| {
            let path = theme_dir.join(file);
            (fs::symlink_metadata(&path).is_ok() && !managed.manages(app, &path))
                .then(|| app.to_owned())
        })
        .collect()
}

pub fn clean_app_overrides(overrides: &AppOverrides) -> Result<AppOverrides> {
    let mut clean = AppOverrides::new();
    for (app, keys) in overrides {
        app_file(app)?;
        let mut values = Colors::new();
        for (key, value) in keys {
            let value = value.trim().to_ascii_lowercase();
            if value.is_empty() {
                continue;
            }
            if !is_hex_color(&value) {
                return Err(error(format!(
                    "{app} override {key:?} is not a hex color: {value:?}"
                )));
            }
            values.insert(key.clone(), value);
        }
        if !values.is_empty() {
            clean.insert(app.clone(), values);
        }
    }
    Ok(clean)
}

fn resolved_table(mode: &str, colors: &Colors, native: &Colors) -> Result<Colors> {
    let mut table = native.clone();
    table.extend(colors.clone());
    if super::support::command_exists("omarchy-theme-color") {
        let tmp = tempfile::Builder::new()
            .prefix("aether-colors-")
            .suffix(".toml")
            .tempfile()?;
        let mut content = String::new();
        if matches!(mode, "light" | "dark") {
            content.push_str(&format!("mode = {}\n", toml_literal(mode)));
        }
        for (key, value) in &table {
            if key
                .bytes()
                .all(|c| c.is_ascii_alphanumeric() || b"-_".contains(&c))
            {
                content.push_str(&format!("{key} = {}\n", toml_literal(value)));
            }
        }
        fs::write(tmp.path(), content)?;
        if let Ok(output) = Command::new("omarchy-theme-color")
            .arg("--file")
            .arg(tmp.path())
            .arg("--all")
            .output()
            && output.status.success()
        {
            let resolved: Colors = String::from_utf8_lossy(&output.stdout)
                .lines()
                .filter_map(|line| {
                    line.split_once('\t')
                        .map(|(key, value)| (key.into(), value.into()))
                })
                .collect();
            if !resolved.is_empty() {
                return Ok(resolved);
            }
        }
    }
    for alias in ALIASES {
        if let Some(value) = table.get(canonical_key(alias)) {
            table.insert((*alias).into(), value.clone());
        }
    }
    if !mode.is_empty() {
        table.insert("mode".into(), mode.into());
        table.insert("theme_type".into(), mode.into());
    }
    Ok(table)
}

fn template_rgb(hex: &str) -> [f64; 3] {
    if let Some(hex) = hex
        .strip_prefix('#')
        .filter(|hex| hex.len() == 3 && hex.bytes().all(|c| c.is_ascii_hexdigit()))
    {
        let expanded: String = hex.chars().flat_map(|c| [c, c]).collect();
        return hex_to_rgb(&expanded);
    }
    hex_to_rgb(hex)
}

fn format_value(value: &str, suffix: &str) -> String {
    match suffix {
        "_strip" => value.strip_prefix('#').unwrap_or(value).into(),
        "_rgb" if is_hex_color(value) => {
            let [r, g, b] = template_rgb(value);
            format!("{},{},{}", r as u8, g as u8, b as u8)
        }
        _ => value.into(),
    }
}

pub fn render_omarchy_template(content: &str, table: &Colors) -> String {
    let mut out = String::new();
    let mut remaining = content;
    for (prefix, token, rest) in tokens(content) {
        out.push_str(prefix);
        let fields: Vec<_> = token.split_whitespace().collect();
        let replacement = match fields.as_slice() {
            [command @ ("mix" | "mix_strip" | "mix_rgb"), a, b, amount] => {
                let a = get(table, a);
                let b = get(table, b);
                amount
                    .trim_end_matches('%')
                    .parse::<f64>()
                    .ok()
                    .filter(|amount| amount.is_finite() && is_hex_color(a) && is_hex_color(b))
                    .map(|mut pct| {
                        if amount.ends_with('%') || pct > 1. {
                            pct /= 100.;
                        }
                        let t = pct.clamp(0., 1.);
                        let (a, b) = (template_rgb(a), template_rgb(b));
                        let hex = rgb_to_hex(std::array::from_fn(|i| a[i] * (1. - t) + b[i] * t));
                        format_value(&hex, &command[3..])
                    })
            }
            [name] => {
                let (base, suffix) = split_suffix(name);
                table
                    .get(*name)
                    .cloned()
                    .or_else(|| table.get(base).map(|value| format_value(value, suffix)))
            }
            _ => None,
        };
        if let Some(value) = replacement {
            out.push_str(&value);
        } else {
            out.push_str("{{");
            out.push_str(token);
            out.push_str("}}");
        }
        remaining = rest;
    }
    out.push_str(remaining);
    out
}

pub fn render_app_file(
    app: &str,
    mode: &str,
    colors: &Colors,
    native: &Colors,
    overrides: &Colors,
) -> Result<String> {
    let content = read_template(app_file(app)?)?;
    let mut merged = colors.clone();
    merged.extend(overrides.clone());
    Ok(render_omarchy_template(
        &content,
        &resolved_table(mode, &merged, native)?,
    ))
}

pub(crate) struct PreparedOverrides {
    previous: OverridesDoc,
    clean: AppOverrides,
    files: Vec<(String, PathBuf, String, bool)>,
}

pub(crate) fn prepare_overrides(
    theme_dir: &Path,
    mode: &str,
    colors: &Colors,
    native: &Colors,
    overrides: &AppOverrides,
) -> Result<PreparedOverrides> {
    let clean = clean_app_overrides(overrides)?;
    let previous = OverridesDoc::load(theme_dir);
    let mut files = Vec::new();
    for (app, keys) in &clean {
        let file = app_file(app)?;
        let path = theme_dir.join(file);
        let managed = previous.manages(app, &path);
        if !managed && fs::symlink_metadata(&path).is_ok() {
            return Err(error(format!(
                "{} already ships a hand-written {file}; Aether will not replace it",
                filename(theme_dir)
            )));
        }
        files.push((
            app.clone(),
            path,
            render_app_file(app, mode, colors, native, keys)?,
            managed,
        ));
    }
    Ok(PreparedOverrides {
        previous,
        clean,
        files,
    })
}

fn create_app_file(path: &Path, data: &[u8], mode: u32) -> Result<()> {
    let mut temp = tempfile::NamedTempFile::new_in(crate::files::parent(path))?;
    temp.write_all(data)?;
    temp.as_file()
        .set_permissions(fs::Permissions::from_mode(mode))?;
    temp.as_file().sync_all()?;
    temp.persist_noclobber(path).map_err(|err| err.error)?;
    Ok(())
}

fn read_app_file(path: &Path) -> Result<(Vec<u8>, u32)> {
    let permissions = fs::symlink_metadata(path)?.permissions().mode() & 0o777;
    Ok((fs::read(path)?, permissions))
}

struct AppFileChange {
    path: PathBuf,
    before: Option<(Vec<u8>, u32)>,
    after: Option<String>,
}

impl AppFileChange {
    fn rollback(self) {
        match (self.before, self.after) {
            (None, Some(hash)) if file_hash(&self.path).as_ref() == Some(&hash) => {
                let _ = remove_if_present(&self.path);
            }
            (Some((bytes, mode)), Some(hash)) if file_hash(&self.path).as_ref() == Some(&hash) => {
                let _ = atomic_write(&self.path, &bytes, mode);
            }
            (Some((bytes, mode)), None) => {
                let _ = create_app_file(&self.path, &bytes, mode);
            }
            _ => (),
        }
    }
}

impl PreparedOverrides {
    pub(crate) fn save(self, theme_dir: &Path) -> Result<()> {
        let Self {
            previous,
            clean,
            files,
        } = self;
        let lock = fs::File::open(theme_dir)?;
        if unsafe { libc::flock(lock.as_raw_fd(), libc::LOCK_EX) } != 0 {
            return Err(io::Error::last_os_error().into());
        }
        if previous != OverridesDoc::load(theme_dir) {
            return Err(error(
                "app overrides changed while preparing the save; retry the save",
            ));
        }
        let mut changes = Vec::new();
        let mut generated_sha256 = Colors::new();
        let result = (|| {
            for (app, path, output, managed) in files {
                let hash = sha256(output.as_bytes());
                let before = if managed {
                    if !previous.manages(&app, &path) {
                        return Err(error(format!(
                            "{} changed while preparing overrides",
                            path.display()
                        )));
                    }
                    let before = read_app_file(&path)?;
                    atomic_write(&path, output.as_bytes(), before.1)?;
                    Some(before)
                } else {
                    create_app_file(&path, output.as_bytes(), 0o644)?;
                    None
                };
                changes.push(AppFileChange {
                    path,
                    before,
                    after: Some(hash.clone()),
                });
                generated_sha256.insert(app, hash);
            }
            for app in previous.apps.keys().filter(|app| !clean.contains_key(*app)) {
                let Ok(file) = app_file(app) else { continue };
                let path = theme_dir.join(file);
                if previous.manages(app, &path) {
                    let before = read_app_file(&path)?;
                    remove_if_present(&path)?;
                    changes.push(AppFileChange {
                        path,
                        before: Some(before),
                        after: None,
                    });
                }
            }
            let sidecar = theme_dir.join(OVERRIDES_FILE);
            if clean.is_empty() {
                remove_if_present(&sidecar)?;
            } else {
                let mut data = serde_json::to_vec_pretty(&OverridesDoc {
                    version: 1,
                    apps: clean,
                    generated_sha256,
                })?;
                data.push(b'\n');
                atomic_write(&sidecar, &data, 0o644)?;
            }
            Ok(())
        })();
        if result.is_err() {
            for change in changes.into_iter().rev() {
                change.rollback();
            }
        }
        result
    }
}

pub fn save_app_overrides(
    theme_dir: impl AsRef<Path>,
    mode: &str,
    colors: &Colors,
    native: &Colors,
    overrides: &AppOverrides,
) -> Result<()> {
    let theme_dir = theme_dir.as_ref();
    prepare_overrides(theme_dir, mode, colors, native, overrides)?.save(theme_dir)
}
