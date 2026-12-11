use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::{
    collections::{BTreeMap, BTreeSet},
    env, fs,
    path::{Path, PathBuf},
};

use super::{
    AppOverrides, DesktopLook, desktop_look, hand_written_apps, load_app_overrides,
    toml_edit::{
        ALIASES, canonical_key, declared_mode, palette, parse_colors_kv, parse_native_colors,
    },
};
use crate::{
    Result,
    color::{ALL_CANONICAL_KEYS, Colors, hex_to_rgb, is_hex_color, relative_luminance, rgb_to_hex},
    error,
    files::{env_path, home, parent},
};

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct EditorTheme {
    pub name: String,
    pub dir: String,
    pub colors_path: String,
    pub mode: String,
    pub colors: Colors,
    pub explicit_keys: Vec<String>,
    pub native_colors: Colors,
    #[serde(
        serialize_with = "nullable_wallpapers",
        deserialize_with = "read_wallpapers"
    )]
    pub wallpapers: Vec<String>,
    pub active_wallpaper: String,
    pub is_omarchy_theme: bool,
    pub is_writable: bool,
    pub is_current: bool,
    pub app_overrides: AppOverrides,
    pub hand_written_apps: Vec<String>,
    #[serde(default)]
    pub desktop: DesktopLook,
}

pub(crate) fn nullable_wallpapers<S: serde::Serializer>(
    wallpapers: &[String],
    serializer: S,
) -> std::result::Result<S::Ok, S::Error> {
    (!wallpapers.is_empty())
        .then_some(wallpapers)
        .serialize(serializer)
}

pub(crate) fn read_wallpapers<'de, D: serde::Deserializer<'de>>(
    deserializer: D,
) -> std::result::Result<Vec<String>, D::Error> {
    Ok(Option::<Vec<String>>::deserialize(deserializer)?.unwrap_or_default())
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ThemeSummary {
    pub name: String,
    pub slug: String,
    pub path: String,
    pub real_path: String,
    pub mode: String,
    pub colors: Colors,
    pub background: String,
    pub foreground: String,
    pub accent: String,
    pub wallpaper_count: usize,
    pub is_current: bool,
    pub is_writable: bool,
    pub is_own: bool,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub tagline: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub thumb: Option<String>,
}

pub fn user_themes_dir() -> PathBuf {
    home().join(".config/omarchy/themes")
}
pub fn current_state_dir() -> PathBuf {
    home().join(".local/state/omarchy/current")
}
pub fn current_theme_colors_path() -> PathBuf {
    current_state_dir().join("theme/colors.toml")
}
pub fn stock_themes_dir() -> PathBuf {
    env_path("OMARCHY_PATH")
        .unwrap_or_else(|| "/usr/share/omarchy".into())
        .join("themes")
}
pub(crate) fn config_dir() -> PathBuf {
    env_path("XDG_CONFIG_HOME")
        .unwrap_or_else(|| home().join(".config"))
        .join("aether")
}

pub(crate) fn is_path_writable(dir: &Path) -> bool {
    let dir = fs::canonicalize(dir).unwrap_or_else(|_| dir.to_owned());
    let stock = stock_themes_dir();
    let stock = fs::canonicalize(&stock).unwrap_or(stock);
    !dir.starts_with(stock) && dir.is_dir()
}

fn text(path: impl AsRef<Path>) -> String {
    path.as_ref().to_string_lossy().into_owned()
}
pub(crate) fn filename(path: impl AsRef<Path>) -> String {
    path.as_ref()
        .file_name()
        .map(|name| name.to_string_lossy().into_owned())
        .unwrap_or_default()
}
pub(crate) fn current_background_path() -> Option<PathBuf> {
    fs::canonicalize(current_state_dir().join("background")).ok()
}

pub fn get_current_theme_name() -> String {
    [
        current_state_dir().join("theme.name"),
        current_state_dir().join("theme"),
        home().join(".config/omarchy/current/theme.name"),
    ]
    .iter()
    .find_map(|path| {
        let name = fs::read_to_string(path)
            .map(|name| name.trim().to_owned())
            .or_else(|_| fs::read_link(path).map(filename))
            .ok()?;
        (!name.is_empty()).then_some(name)
    })
    .unwrap_or_default()
}

pub fn slugify_theme_name(value: &str) -> String {
    let mut result = String::new();
    for c in value.trim().chars().flat_map(char::to_lowercase) {
        if c.is_ascii_alphanumeric() || c == '_' {
            result.push(c);
        } else if !result.ends_with('-') {
            result.push('-');
        }
    }
    result.trim_matches(['-', '_']).into()
}

fn sources_by_name() -> BTreeMap<String, Vec<PathBuf>> {
    let roots = env::var_os("AETHER_EXTRA_THEME_DIRS")
        .into_iter()
        .flat_map(|value| env::split_paths(&value).collect::<Vec<_>>())
        .chain([
            user_themes_dir(),
            stock_themes_dir(),
            home().join(".config/themes"),
        ]);
    let mut seen = BTreeSet::new();
    let mut themes: BTreeMap<String, Vec<PathBuf>> = BTreeMap::new();
    for root in roots {
        if root.as_os_str().is_empty() || !seen.insert(root.clone()) {
            continue;
        }
        for entry in fs::read_dir(root).into_iter().flatten().flatten() {
            if entry.path().is_dir() {
                themes
                    .entry(entry.file_name().to_string_lossy().into_owned())
                    .or_default()
                    .push(entry.path());
            }
        }
    }
    themes
}

fn first_file(sources: &[PathBuf], file: &str) -> Option<PathBuf> {
    sources
        .iter()
        .map(|source| source.join(file))
        .find(|path| path.is_file())
}

fn backgrounds(dir: &Path) -> BTreeMap<String, String> {
    fs::read_dir(dir)
        .into_iter()
        .flatten()
        .flatten()
        .filter_map(|entry| {
            let path = entry.path();
            let ext = path.extension()?.to_str()?.to_ascii_lowercase();
            matches!(ext.as_str(), "jpg" | "jpeg" | "png" | "webp")
                .then(|| (filename(&path), text(&path)))
        })
        .collect()
}

fn merged_backgrounds(name: &str, sources: &[PathBuf]) -> Vec<String> {
    let mut files = BTreeMap::new();
    for source in sources.iter().rev() {
        files.extend(backgrounds(&source.join("backgrounds")));
    }
    files.extend(backgrounds(
        &home().join(".config/omarchy/backgrounds").join(name),
    ));
    files.into_values().collect()
}

pub(crate) fn infer_mode(bg: &str) -> &'static str {
    if is_hex_color(bg) && relative_luminance(bg) >= 0.35 {
        "light"
    } else {
        "dark"
    }
}

fn normalized_mode(kv: &Colors, bg: &str) -> String {
    match declared_mode(kv) {
        "" => infer_mode(bg),
        mode => mode,
    }
    .into()
}

fn legacy_theme_kv(sources: &[PathBuf]) -> Colors {
    if let Some(path) = first_file(sources, "colors.toml") {
        return fs::read_to_string(path)
            .map(|s| parse_colors_kv(&s))
            .unwrap_or_default();
    }
    let kitty = first_file(sources, "kitty.conf")
        .and_then(|path| fs::read_to_string(path).ok())
        .unwrap_or_default();
    kitty
        .lines()
        .filter_map(|line| {
            let mut words = line.split_whitespace();
            let key = words.next()?;
            (!key.starts_with('#')).then_some((key.into(), words.next()?.into()))
        })
        .collect()
}

fn normalized_alnum(text: &str) -> String {
    text.chars()
        .filter(|c| c.is_alphanumeric())
        .flat_map(char::to_lowercase)
        .collect()
}

fn matches_theme_name(candidate: &str, target: &str) -> bool {
    if target.is_empty() {
        return false;
    }
    let norm = normalized_alnum(candidate);
    if norm == target {
        return true;
    }
    target
        .strip_suffix("theme")
        .is_some_and(|stripped| !stripped.is_empty() && norm == stripped)
}

fn strip_leading_name_prefix<'a>(text: &'a str, target: &str) -> &'a str {
    for sep in [" / ", " — ", " - ", " | "] {
        if let Some((head, tail)) = text.split_once(sep)
            && matches_theme_name(head, target)
            && !tail.trim().is_empty()
        {
            return tail.trim();
        }
    }
    text
}

pub fn parse_theme_tagline(content: &str, theme_name: &str) -> Option<String> {
    let target = normalized_alnum(theme_name);
    let mut paragraph = Vec::new();
    for line in content.lines() {
        let trimmed = line.trim();
        if trimmed.is_empty() {
            if !paragraph.is_empty() {
                break;
            }
            continue;
        }
        let Some(rest) = trimmed.strip_prefix('#') else {
            break;
        };
        let text = rest.trim();
        if text.is_empty() {
            if !paragraph.is_empty() {
                break;
            }
            continue;
        }
        if paragraph.is_empty() && matches_theme_name(text, &target) {
            continue;
        }
        let text = if paragraph.is_empty() {
            strip_leading_name_prefix(text, &target)
        } else {
            text
        };
        paragraph.push(text);
    }
    if paragraph.is_empty() {
        return None;
    }
    let joined = paragraph.join(" ");
    let cut_at = [joined.find(". "), joined.find(": ")]
        .into_iter()
        .flatten()
        .min()
        .unwrap_or(joined.len());
    let sentence = joined[..cut_at].trim().trim_end_matches('.');
    if sentence.is_empty() {
        return None;
    }
    if sentence.chars().count() > 72 {
        let truncated: String = sentence.chars().take(71).collect();
        Some(format!("{}…", truncated.trim_end()))
    } else {
        Some(sentence.to_owned())
    }
}

pub fn editor_theme_from_toml(name: &str, content: &str) -> EditorTheme {
    let kv = parse_colors_kv(content);
    let p = palette(&kv);
    let mode = normalized_mode(&kv, &p[0]);
    let (colors, explicit_keys) = editor_palette(&p, &kv, mode == "light");
    EditorTheme {
        name: name.into(),
        dir: String::new(),
        colors_path: String::new(),
        mode,
        colors,
        explicit_keys,
        native_colors: parse_native_colors(content),
        wallpapers: vec![],
        active_wallpaper: String::new(),
        is_omarchy_theme: true,
        is_writable: true,
        is_current: false,
        app_overrides: AppOverrides::new(),
        hand_written_apps: vec![],
        desktop: DesktopLook::default(),
    }
}

pub fn list_theme_summaries() -> Result<Vec<ThemeSummary>> {
    let current = get_current_theme_name();
    Ok(sources_by_name()
        .into_iter()
        .map(|(name, sources)| {
            let path = &sources[0];
            let real = fs::canonicalize(path).unwrap_or_else(|_| path.clone());
            let toml_text =
                first_file(&sources, "colors.toml").and_then(|file| fs::read_to_string(file).ok());
            let kv = match &toml_text {
                Some(content) => parse_colors_kv(content),
                None => legacy_theme_kv(&sources),
            };
            let tagline = toml_text
                .as_deref()
                .and_then(|content| parse_theme_tagline(content, &name));
            let p = palette(&kv);
            let mode = normalized_mode(&kv, &p[0]);
            let (colors, _) = editor_palette(&p, &kv, mode == "light");
            let bgs = merged_backgrounds(&name, &sources);
            let thumb = bgs.first().cloned();
            ThemeSummary {
                slug: name.clone(),
                path: text(path),
                real_path: text(&real),
                mode,
                background: p[0].clone(),
                foreground: p[7].clone(),
                accent: kv.get("accent").cloned().unwrap_or_else(|| p[4].clone()),
                wallpaper_count: bgs.len(),
                is_current: name == current,
                is_writable: is_path_writable(&real),
                is_own: fs::symlink_metadata(path).is_ok_and(|meta| meta.is_symlink()),
                tagline,
                thumb,
                colors,
                name,
            }
        })
        .collect())
}

pub fn load_editor_theme(name_or_path: &str) -> Result<EditorTheme> {
    load_editor_theme_with_hash(name_or_path).map(|(theme, _)| theme)
}

pub(crate) fn load_editor_theme_with_hash(name_or_path: &str) -> Result<(EditorTheme, String)> {
    let current = get_current_theme_name();
    let target = if name_or_path.trim().is_empty() {
        &current
    } else {
        name_or_path.trim()
    };
    let path = target
        .strip_prefix("~/")
        .map_or_else(|| PathBuf::from(target), |path| home().join(path));
    let themes = sources_by_name();
    let (name, dir, path, wallpapers, is_omarchy_theme) = if path.exists() {
        let path = if path.is_dir() {
            path.join("colors.toml")
        } else {
            path
        };
        let dir = fs::canonicalize(parent(&path))?;
        let path = dir.join(path.file_name().unwrap());
        match themes
            .iter()
            .find(|(_, sources)| fs::canonicalize(&sources[0]).ok().as_ref() == Some(&dir))
        {
            Some((name, sources)) => (
                name.clone(),
                dir,
                path,
                merged_backgrounds(name, sources),
                true,
            ),
            None => {
                let wallpapers = backgrounds(&dir.join("backgrounds"))
                    .into_values()
                    .collect();
                (filename(&dir), dir, path, wallpapers, false)
            }
        }
    } else {
        let slug = slugify_theme_name(target);
        let (name, sources) = themes
            .iter()
            .find(|(name, _)| name.eq_ignore_ascii_case(target) || **name == slug)
            .ok_or_else(|| error(format!("theme {name_or_path:?} not found")))?;
        let dir = fs::canonicalize(&sources[0]).unwrap_or_else(|_| sources[0].clone());
        let path = first_file(std::slice::from_ref(&dir), "colors.toml")
            .or_else(|| first_file(sources, "colors.toml"))
            .unwrap_or_else(|| dir.join("colors.toml"));
        (
            name.clone(),
            dir,
            path,
            merged_backgrounds(name, sources),
            true,
        )
    };
    let content = fs::read_to_string(&path)
        .map_err(|err| error(format!("read {}: {err}", path.display())))?;
    let kv = parse_colors_kv(&content);
    let p = palette(&kv);
    let mode = normalized_mode(&kv, &p[0]);
    let (colors, explicit_keys) = editor_palette(&p, &kv, mode == "light");
    let active_wallpaper = current_background_path()
        .and_then(|path| {
            let file = filename(path);
            wallpapers
                .iter()
                .find(|wallpaper| filename(wallpaper) == file)
        })
        .or_else(|| wallpapers.first())
        .cloned()
        .unwrap_or_default();
    let hash = format!("{:x}", Sha256::digest(content.as_bytes()));
    Ok((
        EditorTheme {
            is_current: is_omarchy_theme && name == current,
            is_writable: is_path_writable(&dir),
            app_overrides: load_app_overrides(&dir),
            hand_written_apps: hand_written_apps(&dir),
            desktop: desktop_look(&dir),
            name,
            dir: text(dir),
            colors_path: text(path),
            mode,
            colors,
            explicit_keys,
            native_colors: parse_native_colors(&content),
            wallpapers,
            active_wallpaper,
            is_omarchy_theme,
        },
        hash,
    ))
}

fn shade(hex: &str, pct: f64, lighter: bool) -> String {
    rgb_to_hex(hex_to_rgb(hex).map(|v| {
        if lighter {
            v + (255. - v) * pct / 100.
        } else {
            v * pct / 100.
        }
    }))
}

pub fn editor_colors_from_palette(palette: &[String; 16], light_mode: bool) -> Colors {
    editor_palette(palette, &Colors::new(), light_mode).0
}

pub(crate) fn editor_palette(
    p: &[String; 16],
    kv: &Colors,
    light_mode: bool,
) -> (Colors, Vec<String>) {
    let bg = &p[0];
    let fg = &p[7];
    let orange = shade(&p[1], 15., true);
    let mut colors: Colors = [
        ("background", bg.clone()),
        ("foreground", fg.clone()),
        ("accent", p[4].clone()),
        ("muted", p[8].clone()),
        ("dark_background", shade(bg, 75., false)),
        ("darker_background", shade(bg, 50., false)),
        ("lighter_background", shade(bg, 10., true)),
        ("dark_foreground", shade(fg, 75., false)),
        ("light_foreground", shade(fg, 15., true)),
        ("bright_foreground", shade(fg, 25., true)),
        ("brown", shade(&orange, 60., false)),
        ("orange", orange),
        ("cursor", fg.clone()),
    ]
    .into_iter()
    .map(|(key, value)| (key.into(), value))
    .collect();
    let ansi = [
        (1, "red"),
        (2, "green"),
        (3, "yellow"),
        (4, "blue"),
        (5, "magenta"),
        (6, "cyan"),
        (9, "bright_red"),
        (10, "bright_green"),
        (11, "bright_yellow"),
        (12, "bright_blue"),
        (13, "bright_magenta"),
        (14, "bright_cyan"),
    ];
    colors.extend(
        ansi.into_iter()
            .map(|(slot, key)| (key.into(), p[slot].clone())),
    );
    for key in ["bright_foreground", "bright_fg", "cursor"] {
        if let Some(value) = kv.get(key).filter(|hex| is_hex_color(hex)) {
            colors.insert("cursor".into(), value.clone());
        }
    }
    let mut explicit = BTreeSet::new();
    for raw in ALIASES.iter().copied().chain(ALL_CANONICAL_KEYS) {
        if let Some(value) = kv.get(raw).filter(|hex| is_hex_color(hex)) {
            let key = canonical_key(raw);
            colors.insert(key.into(), value.to_ascii_lowercase());
            explicit.insert(key.to_owned());
        }
    }
    let selection_fg = kv.get("selection_foreground").unwrap_or(bg);
    let selection_bg = kv
        .get("selection_background")
        .or_else(|| kv.get("selection"))
        .unwrap_or(fg);
    let inverted = selection_fg == bg && selection_bg == fg;
    if !explicit.contains("selection") {
        let fill = if inverted {
            if light_mode {
                shade(bg, 85., false)
            } else {
                shade(bg, 10., true)
            }
        } else {
            selection_bg.clone()
        };
        colors.insert("selection".into(), fill);
    }
    colors
        .entry("selection_foreground".into())
        .or_insert_with(|| {
            if inverted && !light_mode {
                kv.get("bright_foreground")
                    .or_else(|| kv.get("bright_fg"))
                    .cloned()
                    .unwrap_or_else(|| shade(fg, 25., true))
            } else {
                selection_fg.clone()
            }
        });
    colors.retain(|_, value| is_hex_color(value));
    colors
        .values_mut()
        .for_each(|value| value.make_ascii_lowercase());
    (colors, explicit.into_iter().collect())
}
