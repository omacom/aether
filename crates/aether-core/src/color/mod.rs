pub mod audit;
pub mod harmony;
pub mod hsv;
pub mod oklab;
pub mod shift;

use std::collections::BTreeMap;

pub use audit::*;
pub use harmony::*;
pub use hsv::*;
pub use oklab::*;
pub use shift::*;

pub type Colors = BTreeMap<String, String>;
pub type LockedKeys = BTreeMap<String, bool>;
pub type GroupShifts = BTreeMap<String, GroupShift>;

pub const GROUP_ALL: &str = "all";
pub const GROUP_SURFACES: &str = "surfaces";
pub const GROUP_TEXT: &str = "text";
pub const GROUP_UI: &str = "ui";
pub const GROUP_ANSI: &str = "ansi";
pub const GROUP_ORDER: [&str; 5] = [GROUP_ALL, GROUP_SURFACES, GROUP_TEXT, GROUP_UI, GROUP_ANSI];

pub const ALL_CANONICAL_KEYS: [&str; 27] = [
    "darker_background",
    "dark_background",
    "background",
    "lighter_background",
    "foreground",
    "bright_foreground",
    "light_foreground",
    "dark_foreground",
    "muted",
    "accent",
    "selection",
    "selection_foreground",
    "cursor",
    "red",
    "orange",
    "yellow",
    "green",
    "cyan",
    "blue",
    "magenta",
    "brown",
    "bright_red",
    "bright_yellow",
    "bright_green",
    "bright_cyan",
    "bright_blue",
    "bright_magenta",
];
pub const SURFACE_KEYS: &[&str] = ALL_CANONICAL_KEYS.split_at(4).0;
pub const TEXT_KEYS: &[&str] = ALL_CANONICAL_KEYS.split_at(4).1.split_at(5).0;
pub const UI_KEYS: &[&str] = ALL_CANONICAL_KEYS.split_at(9).1.split_at(4).0;
pub const ANSI_KEYS: &[&str] = ALL_CANONICAL_KEYS.split_at(13).1;

pub fn keys_for_group(group: &str) -> Option<&'static [&'static str]> {
    match group.trim().to_ascii_lowercase().as_str() {
        "" | GROUP_ALL => Some(&ALL_CANONICAL_KEYS),
        GROUP_SURFACES => Some(SURFACE_KEYS),
        GROUP_TEXT => Some(TEXT_KEYS),
        GROUP_UI => Some(UI_KEYS),
        GROUP_ANSI => Some(ANSI_KEYS),
        _ => None,
    }
}

pub fn is_hex_color(value: &str) -> bool {
    matches!(value.len(), 4 | 7)
        && value.starts_with('#')
        && value.as_bytes()[1..].iter().all(u8::is_ascii_hexdigit)
}

pub fn hex_to_rgb(hex: &str) -> [f64; 3] {
    let bytes = hex.strip_prefix('#').unwrap_or(hex).as_bytes();
    if !bytes.iter().all(u8::is_ascii_hexdigit) {
        return [0.; 3];
    }
    let digit = |byte: u8| {
        if byte.is_ascii_digit() {
            byte - b'0'
        } else {
            byte.to_ascii_lowercase() - b'a' + 10
        }
    };
    match bytes.len() {
        3 => std::array::from_fn(|index| f64::from(17 * digit(bytes[index]))),
        6 => std::array::from_fn(|index| {
            f64::from(16 * digit(bytes[index * 2]) + digit(bytes[index * 2 + 1]))
        }),
        _ => [0.; 3],
    }
}

pub fn rgb_to_hex([r, g, b]: [f64; 3]) -> String {
    let byte = |value: f64| value.round().clamp(0., 255.) as u8;
    format!("#{:02x}{:02x}{:02x}", byte(r), byte(g), byte(b))
}
