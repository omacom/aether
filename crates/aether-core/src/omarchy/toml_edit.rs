use std::{
    fs,
    path::{Path, PathBuf},
};

use crate::{
    Result,
    color::{ALL_CANONICAL_KEYS, Colors, LockedKeys, is_hex_color},
    error,
    files::{atomic_write, parent},
};

pub(crate) const SLOTS: [&[&str]; 16] = [
    &["background", "bg", "color0", "black"],
    &["red", "color1"],
    &["green", "color2"],
    &["yellow", "color3"],
    &["blue", "color4"],
    &["magenta", "purple", "color5"],
    &["cyan", "color6"],
    &[
        "foreground",
        "fg",
        "color7",
        "white",
        "light_foreground",
        "light_fg",
    ],
    &[
        "muted",
        "color8",
        "bright_black",
        "dark_foreground",
        "dark_fg",
    ],
    &["bright_red", "color9", "red"],
    &["bright_green", "color10", "green"],
    &["bright_yellow", "color11", "yellow"],
    &["bright_blue", "color12", "blue"],
    &[
        "bright_magenta",
        "bright_purple",
        "color13",
        "magenta",
        "purple",
    ],
    &["bright_cyan", "color14", "cyan"],
    &[
        "bright_foreground",
        "bright_fg",
        "color15",
        "bright_white",
        "foreground",
        "light_foreground",
        "light_fg",
    ],
];

pub(crate) fn canonical_key(key: &str) -> &str {
    match key {
        "bg" => "background",
        "fg" => "foreground",
        "dark_bg" => "dark_background",
        "darker_bg" => "darker_background",
        "lighter_bg" => "lighter_background",
        "dark_fg" => "dark_foreground",
        "light_fg" => "light_foreground",
        "bright_fg" => "bright_foreground",
        "purple" => "magenta",
        "bright_purple" => "bright_magenta",
        "selection_background" => "selection",
        _ => key,
    }
}

pub(crate) const ALIASES: &[&str] = &[
    "bg",
    "fg",
    "dark_bg",
    "darker_bg",
    "lighter_bg",
    "dark_fg",
    "light_fg",
    "bright_fg",
    "purple",
    "bright_purple",
    "selection_background",
];

fn comment_index(value: &str) -> Option<usize> {
    let mut quote = None;
    let mut escaped = false;
    for (i, ch) in value.char_indices() {
        if let Some(active) = quote {
            if ch == active && !escaped {
                quote = None;
            }
            escaped = active == '"' && ch == '\\' && !escaped;
        } else if matches!(ch, '"' | '\'') {
            quote = Some(ch);
        } else if ch == '#' && i > 0 && (i != 1 || !value.starts_with('#')) {
            return Some(i);
        }
    }
    None
}

fn assignment(line: &str) -> Option<(&str, &str)> {
    let line = line.trim();
    if line.starts_with('#') {
        return None;
    }
    let (key, value) = line.split_once('=')?;
    Some((key.trim(), value.trim()))
}

pub fn parse_colors_kv(content: &str) -> Colors {
    content
        .lines()
        .filter_map(assignment)
        .filter_map(|(key, value)| {
            let value = value[..comment_index(value).unwrap_or(value.len())].trim();
            let value = if value.starts_with('"') {
                serde_json::from_str::<String>(value)
                    .unwrap_or_else(|_| value.trim_matches('"').into())
            } else {
                value.trim_matches('\'').into()
            };
            (!value.is_empty()).then(|| (key.into(), value))
        })
        .collect()
}

pub(crate) fn get<'a>(kv: &'a Colors, key: &str) -> &'a str {
    kv.get(key).map_or("", String::as_str)
}

pub(crate) fn declared_mode(kv: &Colors) -> &'static str {
    let mode = kv
        .get("mode")
        .map_or_else(|| get(kv, "theme_type"), String::as_str);
    match mode.to_ascii_lowercase().as_str() {
        "light" => "light",
        "dark" => "dark",
        _ => match get(kv, "light_mode").to_ascii_lowercase().as_str() {
            "true" | "1" | "yes" => "light",
            "false" | "0" | "no" => "dark",
            _ => "",
        },
    }
}

pub(crate) fn palette(kv: &Colors) -> [String; 16] {
    std::array::from_fn(|i| {
        SLOTS[i]
            .iter()
            .map(|key| get(kv, key))
            .find(|v| !v.is_empty())
            .unwrap_or_default()
            .to_owned()
    })
}

fn reserved(key: &str) -> bool {
    ALL_CANONICAL_KEYS.contains(&canonical_key(key))
        || matches!(
            key,
            "mode"
                | "theme_type"
                | "light_mode"
                | "black"
                | "white"
                | "bright_black"
                | "bright_white"
        )
        || key.strip_prefix("color").is_some_and(|n| {
            n.parse::<usize>()
                .is_ok_and(|i| i < 16 && n == i.to_string())
        })
}

pub fn parse_native_colors(content: &str) -> Colors {
    parse_colors_kv(content)
        .into_iter()
        .filter(|(key, _)| !reserved(key))
        .collect()
}

pub fn validate_native_colors(native: &Colors) -> Result<()> {
    for (key, value) in native {
        if key.is_empty()
            || !key
                .bytes()
                .all(|c| c.is_ascii_alphanumeric() || b"_-".contains(&c))
        {
            return Err(error(format!(
                "native Omarchy color key {key:?} is invalid"
            )));
        }
        if reserved(key) {
            return Err(error(format!(
                "native Omarchy color key {key:?} is reserved"
            )));
        }
        if value.is_empty()
            || !value
                .bytes()
                .all(|c| c.is_ascii_alphanumeric() || b"#(),.%+/_ -".contains(&c))
        {
            return Err(error(format!(
                "native Omarchy color {key:?} has an invalid value"
            )));
        }
    }
    Ok(())
}

pub(crate) fn toml_literal(value: &str) -> String {
    serde_json::to_string(value).expect("a string is serializable")
}

fn replace_value(line: &str, value: &str) -> String {
    let (prefix, rhs) = line.split_once('=').unwrap();
    let trimmed = rhs.trim_start_matches([' ', '\t']);
    let left = &rhs[..rhs.len() - trimmed.len()];
    let offset = comment_index(trimmed).unwrap_or(trimmed.len());
    let old = trimmed[..offset].trim_end_matches([' ', '\t', '\r']);
    if old == value
        || serde_json::from_str::<String>(old).is_ok_and(|existing| existing == value)
        || old.strip_prefix('\'').and_then(|v| v.strip_suffix('\'')) == Some(value)
    {
        return line.into();
    }
    let right = &trimmed[old.len()..];
    let literal = if old.starts_with('\'') && !value.contains(['\'', '\n', '\r']) {
        format!("'{value}'")
    } else {
        toml_literal(value)
    };
    format!("{prefix}={left}{literal}{right}")
}

fn backup(path: &Path, data: &[u8]) -> Result<PathBuf> {
    let time = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap_or_default();
    let seconds = time.as_secs() as libc::time_t;
    let mut tm = std::mem::MaybeUninit::<libc::tm>::uninit();
    let name = if unsafe { libc::localtime_r(&seconds, tm.as_mut_ptr()) }.is_null() {
        format!("colors-{}.toml", time.as_secs())
    } else {
        let tm = unsafe { tm.assume_init() };
        format!(
            "colors-{:04}{:02}{:02}-{:02}{:02}{:02}.toml",
            tm.tm_year + 1900,
            tm.tm_mon + 1,
            tm.tm_mday,
            tm.tm_hour,
            tm.tm_min,
            tm.tm_sec
        )
    };
    let mut destination = parent(path).join("archive/palettes").join(name);
    if destination.exists() {
        destination = destination.with_file_name(format!(
            "{}-{}.toml",
            destination.file_stem().unwrap().to_string_lossy(),
            time.subsec_nanos()
        ));
    }
    atomic_write(&destination, data, 0o644)?;
    Ok(destination)
}

pub fn save_colors_toml(
    path: impl AsRef<Path>,
    mode: &str,
    colors: &Colors,
    native_colors: &Colors,
    include_keys: Option<&LockedKeys>,
    archive_backup: bool,
) -> Result<Option<PathBuf>> {
    save_colors_toml_inner(
        path.as_ref(),
        mode,
        colors,
        native_colors,
        include_keys,
        archive_backup,
        false,
    )
}

pub(crate) fn save_editor_colors_toml(
    path: &Path,
    mode: &str,
    colors: &Colors,
    native_colors: &Colors,
    include_keys: &LockedKeys,
    archive_backup: bool,
) -> Result<Option<PathBuf>> {
    save_colors_toml_inner(
        path,
        mode,
        colors,
        native_colors,
        Some(include_keys),
        archive_backup,
        true,
    )
}

fn save_colors_toml_inner(
    path: &Path,
    mode: &str,
    colors: &Colors,
    native_colors: &Colors,
    include_keys: Option<&LockedKeys>,
    archive_backup: bool,
    preserve_palette: bool,
) -> Result<Option<PathBuf>> {
    if path.as_os_str().is_empty() {
        return Err(error("colors.toml path is required"));
    }
    let path = fs::canonicalize(path).unwrap_or_else(|_| path.to_owned());
    if !super::themes::is_path_writable(parent(&path)) {
        return Err(error(format!(
            "refusing to write to stock Omarchy theme {}",
            path.display()
        )));
    }
    let original = match fs::read_to_string(&path) {
        Ok(content) => content,
        Err(err) if err.kind() == std::io::ErrorKind::NotFound => String::new(),
        Err(err) => return Err(err.into()),
    };
    let mut output = render_colors_toml(&original, mode, colors, native_colors, include_keys);
    if preserve_palette && let Some(include_keys) = include_keys {
        let kv = parse_colors_kv(&output);
        let loaded = super::themes::editor_palette(&palette(&kv), &kv, mode == "light").0;
        let mut include = include_keys.clone();
        for (key, hex) in colors {
            if loaded
                .get(key)
                .is_none_or(|value| !value.eq_ignore_ascii_case(hex.trim()))
            {
                include.insert(key.clone(), true);
            }
        }
        if include != *include_keys {
            output = render_colors_toml(&original, mode, colors, native_colors, Some(&include));
        }
    }
    let backup_path = if archive_backup && !original.is_empty() {
        Some(backup(&path, original.as_bytes())?)
    } else {
        None
    };
    use std::os::unix::fs::PermissionsExt;
    let permissions = fs::metadata(&path)
        .map(|meta| meta.permissions().mode() & 0o777)
        .unwrap_or(0o644);
    if output != original || !path.exists() {
        atomic_write(&path, output.as_bytes(), permissions)?;
    }
    Ok(backup_path)
}

fn render_colors_toml(
    original: &str,
    mode: &str,
    colors: &Colors,
    native_colors: &Colors,
    include_keys: Option<&LockedKeys>,
) -> String {
    let mode = if matches!(mode, "light" | "dark") {
        mode
    } else {
        super::themes::infer_mode(get(colors, "background"))
    };
    let mut desired: Colors = ALL_CANONICAL_KEYS
        .into_iter()
        .filter_map(|key| {
            let value = get(colors, key).trim().to_ascii_lowercase();
            is_hex_color(&value).then(|| (key.into(), value))
        })
        .collect();
    desired.insert("mode".into(), mode.into());
    desired.extend(
        native_colors
            .iter()
            .filter(|(key, value)| {
                !key.is_empty()
                    && key
                        .bytes()
                        .all(|c| c.is_ascii_alphanumeric() || b"_-".contains(&c))
                    && !value.trim().is_empty()
                    && !reserved(key)
            })
            .map(|(key, value)| (key.clone(), value.clone())),
    );
    let mut written = std::collections::BTreeSet::new();
    let mut output = String::new();
    for line in original.split_inclusive('\n') {
        let body = line.trim_end_matches('\n');
        if let Some((key, _)) = assignment(body) {
            let canonical = canonical_key(key);
            if let Some(value) = desired.get(key).or_else(|| desired.get(canonical)) {
                output.push_str(&replace_value(body, value));
                written.insert(canonical);
            } else {
                output.push_str(body);
            }
        } else {
            output.push_str(body);
        }
        if line.ends_with('\n') {
            output.push('\n');
        }
    }
    let newline = if original.contains("\r\n") {
        "\r\n"
    } else {
        "\n"
    };
    let extra_keys = std::iter::once("mode")
        .chain(
            ALL_CANONICAL_KEYS
                .into_iter()
                .filter(|key| include_keys.is_none_or(|keys| keys.get(*key) == Some(&true))),
        )
        .chain(
            native_colors
                .keys()
                .map(String::as_str)
                .filter(|key| !reserved(key)),
        );
    let mut extras = extra_keys
        .filter(|key| !written.contains(key))
        .filter_map(|key| {
            desired
                .get(key)
                .map(|value| format!("{key} = {}{newline}", toml_literal(value)))
        })
        .peekable();
    if extras.peek().is_some() {
        if !output.is_empty() && !output.ends_with('\n') {
            output.push_str(newline);
        }
        if output
            .lines()
            .last()
            .is_some_and(|line| !line.trim().is_empty())
        {
            output.push_str(newline);
        }
        output.extend(extras);
    }
    output
}
