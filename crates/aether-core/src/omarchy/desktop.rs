//! How an Omarchy desktop dresses a theme beyond `colors.toml`: Hyprland's window gaps, borders,
//! rounding and shadow, and the Quattro bar. Omarchy's own defaults come first, then the theme's
//! `hyprland.lua`, then the user's `~/.config/hypr/looknfeel.lua`, in the order Hyprland loads
//! them. The bar follows a `shell.toml` the theme ships, which replaces Omarchy's generated one.

use std::{collections::BTreeMap, fs, path::Path};

use serde::{Deserialize, Serialize};

use crate::files::{env_path, home};

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct DesktopLook {
    pub gaps_in: f32,
    pub gaps_out: f32,
    pub border_size: f32,
    pub rounding: f32,
    pub shadow: Option<WindowShadow>,
    pub bar: BarLook,
}

impl Default for DesktopLook {
    fn default() -> Self {
        Self {
            gaps_in: 5.0,
            gaps_out: 10.0,
            border_size: 2.0,
            rounding: 0.0,
            shadow: None,
            bar: BarLook::default(),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct WindowShadow {
    pub range: f32,
    pub color: ShellColor,
    /// Unfocused windows' shadow; Hyprland falls back to `color` when a config leaves it out.
    pub color_inactive: Option<ShellColor>,
}

impl Default for WindowShadow {
    fn default() -> Self {
        Self { range: 4.0, color: ShellColor::hex("#1a1a1a", 0.93), color_inactive: None }
    }
}

/// A color the shell draws: a palette key it follows (`background`, `foreground`, `red`, ...) or
/// a literal the theme wrote down, which stays put while the palette is edited.
#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum ShellColor {
    Key(String),
    Hex { hex: String, alpha: f32 },
}

impl ShellColor {
    fn key(key: &str) -> Self {
        Self::Key(key.into())
    }

    fn hex(hex: &str, alpha: f32) -> Self {
        Self::Hex { hex: hex.into(), alpha }
    }
}

impl Default for ShellColor {
    fn default() -> Self {
        Self::key("foreground")
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct BarLook {
    pub background: ShellColor,
    pub background_alpha: f32,
    pub text: ShellColor,
    pub active: ShellColor,
    pub height: f32,
}

impl Default for BarLook {
    fn default() -> Self {
        Self {
            background: ShellColor::key("background"),
            background_alpha: 1.0,
            text: ShellColor::key("foreground"),
            active: ShellColor::key("red"),
            height: 26.0,
        }
    }
}

pub fn desktop_look(theme_dir: impl AsRef<Path>) -> DesktopLook {
    let dir = theme_dir.as_ref();
    let read = |path: &Path| fs::read_to_string(path).unwrap_or_default();
    let config = env_path("XDG_CONFIG_HOME").unwrap_or_else(|| home().join(".config"));
    let mut look = DesktopLook::default();
    apply_hyprland(&mut look, &read(&dir.join("hyprland.lua")));
    apply_hyprland(&mut look, &read(&config.join("hypr/looknfeel.lua")));
    look.bar = bar_look(&read(&dir.join("shell.toml")));
    look
}

/// Reads plain `key = value` settings out of Hyprland's Lua (or hyprlang) config, keeping track
/// of which block each one sits in so `groupbar.gaps_in` doesn't pass for `general.gaps_in`.
pub fn apply_hyprland(look: &mut DesktopLook, raw: &str) {
    let toks = tokens(raw);
    let mut path: Vec<String> = Vec::new();
    let mut vars: BTreeMap<String, String> = BTreeMap::new();
    let mut shadow_on: Option<bool> = None;
    let mut shadow = look.shadow.clone().unwrap_or_default();
    let mut i = 0;
    while i < toks.len() {
        match (&toks[i], toks.get(i + 1), toks.get(i + 2)) {
            (Tok::Word(key), Some(Tok::Eq), Some(Tok::Open)) => {
                path.push(key.clone());
                i += 3;
            }
            (Tok::Word(key), Some(Tok::Eq), Some(Tok::Word(value))) => {
                let resolved = vars.get(value).cloned().unwrap_or_else(|| value.clone());
                vars.insert(key.clone(), resolved.clone());
                let mut scope: Vec<&str> = path.iter().map(String::as_str).collect();
                let mut parts: Vec<&str> = key.split(':').collect();
                let name = parts.pop().unwrap_or("");
                scope.extend(parts);
                let block = scope.last().copied().unwrap_or("");
                let parent = scope.iter().rev().nth(1).copied().unwrap_or("");
                let num = resolved.parse::<f32>().ok();
                match (parent, block, name) {
                    (_, "general", "gaps_in") => set(&mut look.gaps_in, num, 0.0, 40.0),
                    (_, "general", "gaps_out") => set(&mut look.gaps_out, num, 0.0, 60.0),
                    (_, "general", "border_size") => set(&mut look.border_size, num, 0.0, 8.0),
                    (_, "decoration", "rounding") => set(&mut look.rounding, num, 0.0, 30.0),
                    ("decoration", "shadow", "enabled") => shadow_on = Some(resolved == "true" || resolved == "1"),
                    ("decoration", "shadow", "range") => set(&mut shadow.range, num, 0.0, 40.0),
                    ("decoration", "shadow", "color") => {
                        if let Some((hex, alpha)) = hypr_color(&resolved) {
                            shadow.color = ShellColor::hex(&hex, alpha);
                        }
                    }
                    ("decoration", "shadow", "color_inactive") => {
                        if let Some((hex, alpha)) = hypr_color(&resolved) {
                            shadow.color_inactive = Some(ShellColor::hex(&hex, alpha));
                        }
                    }
                    _ => {}
                }
                i += 3;
            }
            (Tok::Word(key), Some(Tok::Open), _) => {
                path.push(key.clone());
                i += 2;
            }
            (Tok::Open, _, _) => {
                path.push(String::new());
                i += 1;
            }
            (Tok::Close, _, _) => {
                path.pop();
                i += 1;
            }
            _ => i += 1,
        }
    }
    match shadow_on {
        Some(true) => look.shadow = Some(shadow),
        Some(false) => look.shadow = None,
        None => {
            if let Some(s) = look.shadow.as_mut() {
                *s = shadow;
            }
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
enum Tok {
    Word(String),
    Eq,
    Open,
    Close,
}

/// Words, `=`, `{` and `}`; strings and `rgba(...)` stay whole, call parentheses and separators
/// drop out, and `--` / `#` comments end the line.
fn tokens(raw: &str) -> Vec<Tok> {
    let mut out = Vec::new();
    for line in raw.lines() {
        let mut chars = line.char_indices().peekable();
        while let Some((at, c)) = chars.next() {
            match c {
                '{' => out.push(Tok::Open),
                '}' => out.push(Tok::Close),
                '=' => out.push(Tok::Eq),
                '#' => break,
                '-' if line[at..].starts_with("--") => break,
                '"' | '\'' => {
                    let mut s = String::new();
                    for (_, d) in chars.by_ref() {
                        if d == c {
                            break;
                        }
                        s.push(d);
                    }
                    out.push(Tok::Word(s));
                }
                c if is_word(c) => {
                    let mut s = String::from(c);
                    while let Some(&(_, d)) = chars.peek() {
                        if !is_word(d) {
                            break;
                        }
                        s.push(d);
                        chars.next();
                    }
                    if matches!(s.as_str(), "rgba" | "rgb") && chars.peek().is_some_and(|&(_, d)| d == '(') {
                        for (_, d) in chars.by_ref() {
                            s.push(d);
                            if d == ')' {
                                break;
                            }
                        }
                    }
                    out.push(Tok::Word(s));
                }
                _ => {}
            }
        }
    }
    out
}

fn is_word(c: char) -> bool {
    c.is_alphanumeric() || matches!(c, '_' | '.' | ':' | '-' | '+')
}

fn set(slot: &mut f32, value: Option<f32>, lo: f32, hi: f32) {
    if let Some(v) = value.filter(|v| v.is_finite()) {
        *slot = v.clamp(lo, hi);
    }
}

/// `rgba(rrggbbaa)`, `rgb(rrggbb)`, `0xaarrggbb` or `#rrggbb[aa]` as `#rrggbb` plus alpha. A
/// gradient's first stop stands in for it.
pub fn hypr_color(raw: &str) -> Option<(String, f32)> {
    raw.split_whitespace().find_map(|token| {
        let token = token.trim_matches(|c| c == '"' || c == '\'' || c == ',');
        let hex = if let Some(inner) = token.strip_prefix("rgba(").or_else(|| token.strip_prefix("rgb(")) {
            inner.strip_suffix(')')?.to_owned()
        } else if let Some(argb) = token.strip_prefix("0x").or_else(|| token.strip_prefix("0X")) {
            (argb.len() == 8).then(|| format!("{}{}", &argb[2..], &argb[..2]))?
        } else {
            token.strip_prefix('#')?.to_owned()
        };
        if !matches!(hex.len(), 6 | 8) || !hex.bytes().all(|b| b.is_ascii_hexdigit()) {
            return None;
        }
        let alpha = match hex.get(6..8) {
            Some(a) => u8::from_str_radix(a, 16).ok()? as f32 / 255.0,
            None => 1.0,
        };
        Some((format!("#{}", hex[..6].to_ascii_lowercase()), alpha))
    })
}

/// The `[bar]` section of a `shell.toml`, resolved the way the shell's `Color.qml` does:
/// `background` may name a palette role or another `section.key`; `text` and `active` are
/// plain colors.
pub fn bar_look(raw: &str) -> BarLook {
    let values = sectioned_toml(raw);
    let mut bar = BarLook::default();
    if let Some(c) = values.get("bar.background").and_then(|v| shell_role(&values, v)) {
        bar.background = c;
    }
    if let Some(a) = values.get("bar.background-alpha").and_then(|v| v.parse::<f32>().ok()) {
        bar.background_alpha = a.clamp(0.0, 1.0);
    }
    for (key, slot) in [("bar.text", &mut bar.text), ("bar.active", &mut bar.active)] {
        if let Some((hex, alpha)) = values.get(key).and_then(|v| hypr_color(v)) {
            *slot = ShellColor::hex(&hex, alpha);
        }
    }
    if let Some(h) = values.get("bar.size-horizontal").and_then(|v| v.parse::<f32>().ok()) {
        bar.height = h.clamp(16.0, 48.0);
    }
    let scales = values.get("bar.scale-with-font").is_none_or(|v| v != "false");
    if let Some(base) = values.get("font.base-size").and_then(|v| v.parse::<f32>().ok())
        && scales
        && base > 0.0
    {
        bar.height = (bar.height * base / 12.0).clamp(16.0, 48.0);
    }
    bar
}

fn shell_role(values: &BTreeMap<String, String>, raw: &str) -> Option<ShellColor> {
    let mut token = first_color_token(raw);
    for _ in 0..8 {
        match values.get(&token.to_ascii_lowercase()) {
            Some(next) if first_color_token(next) != token => token = first_color_token(next),
            _ => break,
        }
    }
    let key = match token.to_ascii_lowercase().as_str() {
        "foreground" | "text" => "foreground",
        "accent" => "accent",
        "urgent" => "red",
        "muted" => "muted",
        "background" => "background",
        "transparent" => return Some(ShellColor::hex("#000000", 0.0)),
        _ => return hypr_color(&token).map(|(hex, alpha)| ShellColor::hex(&hex, alpha)),
    };
    Some(ShellColor::key(key))
}

fn first_color_token(raw: &str) -> String {
    raw.split_whitespace()
        .find(|t| !t.strip_suffix("deg").is_some_and(|n| n.parse::<f32>().is_ok()))
        .unwrap_or(raw)
        .to_owned()
}

/// `section.key -> value` for a flat, sectioned TOML file, quotes and comments stripped.
fn sectioned_toml(raw: &str) -> BTreeMap<String, String> {
    let mut out = BTreeMap::new();
    let mut section = String::new();
    for line in raw.lines() {
        let line = line.trim();
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        if let Some(rest) = line.strip_prefix('[') {
            if let Some((name, _comment)) = rest.split_once(']') {
                section = name.trim().trim_matches(|c| c == '"' || c == '\'').to_ascii_lowercase();
            }
            continue;
        }
        let Some((key, value)) = line.split_once('=') else { continue };
        let value = toml_value(value.trim());
        let key = key.trim().to_ascii_lowercase();
        let full = if section.is_empty() { key } else { format!("{section}.{key}") };
        out.insert(full, value.to_owned());
    }
    out
}

/// A TOML scalar as text: basic (`"..."`, with escapes) and literal (`'...'`) strings unquoted,
/// bare values cut at a trailing comment.
fn toml_value(raw: &str) -> String {
    let mut chars = raw.chars();
    match chars.next() {
        Some('"') => {
            let mut out = String::new();
            while let Some(c) = chars.next() {
                match c {
                    '"' => break,
                    '\\' => {
                        if let Some(e) = chars.next() {
                            out.push(match e {
                                'n' => '\n',
                                't' => '\t',
                                other => other,
                            });
                        }
                    }
                    c => out.push(c),
                }
            }
            out
        }
        Some('\'') => chars.take_while(|&c| c != '\'').collect(),
        _ => raw.split('#').next().unwrap_or("").trim().to_owned(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const DEFAULT_LOOKNFEEL: &str = r#"
local active_border_color = { colors = { "rgba(33ccffee)", "rgba(00ff99ee)" }, angle = 45 }
hl.config({
  general = {
    gaps_in = 5,
    gaps_out = 10,
    border_size = 2,
    col = {
      active_border = active_border_color,
    },
  },
  decoration = {
    rounding = 0,
    shadow = {
      enabled = false,
    },
  },
  group = {
    groupbar = {
      gaps_in = 9,
      gaps_out = 0,
    },
  },
})
"#;

    #[test]
    fn reads_general_and_decoration_but_not_groupbar() {
        let mut look = DesktopLook { gaps_in: 1.0, gaps_out: 1.0, ..Default::default() };
        apply_hyprland(&mut look, DEFAULT_LOOKNFEEL);
        assert_eq!((look.gaps_in, look.gaps_out, look.border_size, look.rounding), (5.0, 10.0, 2.0, 0.0));
        assert_eq!(look.shadow, None);
    }

    #[test]
    fn theme_rounding_gaps_and_shadow() {
        let raw = r#"
local shadow_color = "rgba(00000099)"
hl.config({
  general = { gaps_in = 4, gaps_out = 12, border_size = 3 },
  decoration = {
    rounding = 14, -- soft corners
    shadow = {
      enabled = true,
      range = 20,
      color = shadow_color,
      color_inactive = "rgba(09050599)",
    },
  },
})
"#;
        let mut look = DesktopLook::default();
        apply_hyprland(&mut look, raw);
        assert_eq!((look.gaps_in, look.gaps_out, look.border_size, look.rounding), (4.0, 12.0, 3.0, 14.0));
        let shadow = look.shadow.expect("shadow on");
        assert_eq!(shadow.range, 20.0);
        assert_eq!(shadow.color, ShellColor::hex("#000000", 0x99 as f32 / 255.0));
        assert_eq!(shadow.color_inactive, Some(ShellColor::hex("#090505", 0x99 as f32 / 255.0)));
    }

    #[test]
    fn hyprlang_blocks_and_comments() {
        let raw = "general {\n    gaps_in = 2 # tight\n    # gaps_out = 99\n    gaps_out = 4\n}\ndecoration {\n    rounding = 6\n}\n";
        let mut look = DesktopLook::default();
        apply_hyprland(&mut look, raw);
        assert_eq!((look.gaps_in, look.gaps_out, look.rounding), (2.0, 4.0, 6.0));
    }

    #[test]
    fn commented_out_user_overrides_change_nothing() {
        let raw = "-- hl.config({\n--   general = {\n--     gaps_in = 0,\n--   },\n-- })\n";
        let mut look = DesktopLook::default();
        apply_hyprland(&mut look, raw);
        assert_eq!(look, DesktopLook::default());
    }

    #[test]
    fn shipped_bar_is_literal_and_translucent() {
        let raw = "[bar]\nbackground       = \"#1a1b26\"\nbackground-alpha = 0.5\ntext = \"#eceff7\"\nactive = \"#f7768e\"\nsize-horizontal  = 28\n";
        let bar = bar_look(raw);
        assert_eq!(bar.background, ShellColor::hex("#1a1b26", 1.0));
        assert_eq!(bar.background_alpha, 0.5);
        assert_eq!(bar.text, ShellColor::hex("#eceff7", 1.0));
        assert_eq!(bar.active, ShellColor::hex("#f7768e", 1.0));
        assert_eq!(bar.height, 28.0);
    }

    #[test]
    fn bar_roles_follow_the_palette() {
        let raw = "[hyprland]\nactive-border = \"rgba(89b4faee) rgba(cba6f7ee) 45deg\"\n[bar]\nbackground = \"accent\"\n";
        assert_eq!(bar_look(raw).background, ShellColor::key("accent"));
        let raw = "[hyprland]\nactive-border = \"rgba(89b4faee) rgba(cba6f7ee) 45deg\"\n[bar]\nbackground = \"hyprland.active-border\"\n";
        assert_eq!(bar_look(raw).background, ShellColor::hex("#89b4fa", 0xee as f32 / 255.0));
    }

    #[test]
    fn literal_strings_and_commented_headers() {
        let raw = "[bar] # top bar\nbackground = '#161616' # dark\nbackground-alpha = 0.9 # glass\ntext = \"#eeeeee\" # ink\n";
        let bar = bar_look(raw);
        assert_eq!(bar.background, ShellColor::hex("#161616", 1.0));
        assert_eq!(bar.background_alpha, 0.9);
        assert_eq!(bar.text, ShellColor::hex("#eeeeee", 1.0));
    }

    #[test]
    fn no_shell_toml_means_omarchy_defaults() {
        assert_eq!(bar_look(""), BarLook::default());
    }

    #[test]
    fn hypr_colors() {
        assert_eq!(hypr_color("0xee1a1a1a"), Some(("#1a1a1a".into(), 0xee as f32 / 255.0)));
        assert_eq!(hypr_color("rgb(ffffff)"), Some(("#ffffff".into(), 1.0)));
        assert_eq!(hypr_color("nope"), None);
    }
}
