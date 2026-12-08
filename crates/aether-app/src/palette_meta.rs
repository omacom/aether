#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct StyleFamily {
    pub name: &'static str,
    pub styles: &'static [(&'static str, &'static str)],
}

pub const STYLE_FAMILIES: &[StyleFamily] = &[
    StyleFamily {
        name: "Balanced",
        styles: &[
            ("normal", "Normal"),
            ("muted", "Muted"),
            ("pastel", "Pastel"),
            ("material", "Material"),
            ("bright", "Bright"),
            ("colorful", "Colorful"),
            ("high-contrast", "High Contrast"),
            ("duotone", "Duotone"),
        ],
    },
    StyleFamily {
        name: "Harmony",
        styles: &[
            ("monochromatic", "Monochromatic"),
            ("analogous", "Analogous"),
            ("complementary", "Complementary"),
            ("split-complementary", "Split-Comp"),
            ("triadic", "Triadic"),
            ("tetradic", "Tetradic"),
        ],
    },
    StyleFamily {
        name: "Mood",
        styles: &[
            ("earthtone", "Earthtone"),
            ("forest", "Forest"),
            ("ocean", "Ocean"),
            ("sunset", "Sunset"),
            ("fire", "Fire"),
            ("midnight", "Midnight"),
            ("aurora", "Aurora"),
            ("neon", "Neon"),
            ("vaporwave", "Vaporwave"),
        ],
    },
];

pub const DNA_SEGMENTS: &[(&str, f32)] = &[
    ("background", 0.32),
    ("darker_background", 0.04),
    ("dark_background", 0.04),
    ("lighter_background", 0.04),
    ("foreground", 0.16),
    ("accent", 0.12),
    ("red", 0.04),
    ("orange", 0.04),
    ("yellow", 0.04),
    ("green", 0.04),
    ("cyan", 0.04),
    ("blue", 0.04),
    ("magenta", 0.04),
];

pub const ANSI_PAIRS: &[(&str, Option<&str>)] = &[
    ("red", Some("bright_red")),
    ("orange", None),
    ("yellow", Some("bright_yellow")),
    ("green", Some("bright_green")),
    ("cyan", Some("bright_cyan")),
    ("blue", Some("bright_blue")),
    ("magenta", Some("bright_magenta")),
    ("brown", None),
];

pub const APP_ORDER: &[(&str, &str)] = &[
    ("alacritty", "Alacritty"),
    ("btop", "Btop"),
    ("chromium", "Chromium"),
    ("foot", "Foot"),
    ("ghostty", "Ghostty"),
    ("kitty", "Kitty"),
    ("neovim", "Neovim"),
    ("vscode", "VS Code"),
];

pub fn app_name(id: &str) -> &str {
    APP_ORDER.iter().find(|(a, _)| *a == id).map(|(_, n)| *n).unwrap_or(id)
}

pub fn key_label(key: &str) -> &'static str {
    match key {
        "darker_background" => "Darker Background",
        "dark_background" => "Dark Background",
        "background" => "Background",
        "lighter_background" => "Lighter Background",
        "foreground" => "Foreground",
        "bright_foreground" => "Bright Foreground",
        "light_foreground" => "Light Foreground",
        "dark_foreground" => "Dark Foreground",
        "muted" => "Muted",
        "accent" => "Accent",
        "selection" => "Selection",
        "selection_foreground" => "Selection Foreground",
        "cursor" => "Cursor",
        "red" => "Red",
        "orange" => "Orange",
        "yellow" => "Yellow",
        "green" => "Green",
        "cyan" => "Cyan",
        "blue" => "Blue",
        "magenta" => "Magenta",
        "brown" => "Brown",
        "bright_red" => "Bright Red",
        "bright_yellow" => "Bright Yellow",
        "bright_green" => "Bright Green",
        "bright_cyan" => "Bright Cyan",
        "bright_blue" => "Bright Blue",
        "bright_magenta" => "Bright Magenta",
        _ => "Color",
    }
}

pub fn text_short_label(key: &str) -> &'static str {
    match key {
        "foreground" => "Foreground",
        "bright_foreground" => "Bright",
        "light_foreground" => "Light",
        "dark_foreground" => "Dark",
        "muted" => "Muted",
        _ => key_label(key),
    }
}

pub fn key_group(key: &str) -> &'static str {
    match key {
        "darker_background" | "dark_background" | "background" | "lighter_background" => "Surfaces",
        "foreground" | "bright_foreground" | "light_foreground" | "dark_foreground" | "muted" => {
            "Text"
        }
        "accent" | "selection" | "selection_foreground" | "cursor" => "UI",
        _ => "ANSI",
    }
}

pub fn style_label(id: &str) -> &'static str {
    for family in STYLE_FAMILIES {
        for &(style_id, label) in family.styles {
            if style_id == id {
                return label;
            }
        }
    }
    "Custom"
}
