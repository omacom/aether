#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Role {
    Bg,
    Fg,
    Muted,
    Accent,
    SelectionFg,
    Red,
    Yellow,
    Green,
    Cyan,
    Blue,
    Magenta,
    BrightRed,
    BrightMagenta,
    Punct,
}

impl Role {
    pub const fn palette_key(self) -> Option<&'static str> {
        match self {
            Role::Bg => Some("background"),
            Role::Fg => Some("foreground"),
            Role::Muted => Some("muted"),
            Role::Accent => Some("accent"),
            Role::SelectionFg => Some("selection_foreground"),
            Role::Red => Some("red"),
            Role::Yellow => Some("yellow"),
            Role::Green => Some("green"),
            Role::Cyan => Some("cyan"),
            Role::Blue => Some("blue"),
            Role::Magenta => Some("magenta"),
            Role::BrightRed => Some("bright_red"),
            Role::BrightMagenta => Some("bright_magenta"),
            Role::Punct => None,
        }
    }
}

#[derive(Debug, Clone, Copy)]
pub struct Seg {
    pub text: &'static str,
    pub role: Option<Role>,
    pub bold: bool,
    pub italic: bool,
}

const fn seg(text: &'static str, role: Option<Role>, bold: bool, italic: bool) -> Seg {
    Seg {
        text,
        role,
        bold,
        italic,
    }
}

const fn plain(text: &'static str) -> Seg {
    seg(text, None, false, false)
}

const fn col(text: &'static str, role: Role) -> Seg {
    seg(text, Some(role), false, false)
}

const fn bold(text: &'static str, role: Role) -> Seg {
    seg(text, Some(role), true, false)
}

const fn italic(text: &'static str, role: Role) -> Seg {
    seg(text, Some(role), false, true)
}

#[derive(Debug, Clone, Copy)]
pub enum TermRow {
    Blank,
    Prompt { dirty: bool, cmd: &'static str },
    Cursor { dirty: bool },
    Text(&'static [Seg]),
}

const EZA_FRONTEND: &[Seg] = &[
    bold("d", Role::Blue),
    col("r", Role::Yellow),
    col("w", Role::Red),
    col("x", Role::Green),
    col("r", Role::Yellow),
    col("-", Role::Muted),
    col("x", Role::Green),
    col("r", Role::Yellow),
    col("-", Role::Muted),
    col("x", Role::Green),
    plain("    "),
    col("-", Role::Green),
    plain(" "),
    col("user", Role::Yellow),
    plain(" "),
    col("08 Dec", Role::Blue),
    plain(" "),
    bold("crates", Role::Blue),
];

const EZA_APP: &[Seg] = &[
    col("-", Role::Muted),
    col("r", Role::Yellow),
    col("w", Role::Red),
    col("-", Role::Muted),
    col("r", Role::Yellow),
    col("-", Role::Muted),
    col("-", Role::Muted),
    col("r", Role::Yellow),
    col("-", Role::Muted),
    col("-", Role::Muted),
    plain("  "),
    col("14k", Role::Green),
    plain(" "),
    col("user", Role::Yellow),
    plain(" "),
    col("08 Dec", Role::Blue),
    plain(" "),
    plain("colors.toml"),
];

const GIT_BRANCH: &[Seg] = &[
    plain("## "),
    col("main", Role::Green),
    plain("..."),
    col("origin/main", Role::Red),
];
const GIT_MOD: &[Seg] = &[plain(" "), col("M", Role::Red), plain(" colors.toml")];
const GIT_ADD: &[Seg] = &[col("A", Role::Green), plain("  crates/aether-core/src/session.rs")];

pub const DESKTOP_TERMINAL_ROWS: &[TermRow] = &[
    TermRow::Prompt {
        dirty: false,
        cmd: "g status -sb",
    },
    TermRow::Text(GIT_BRANCH),
    TermRow::Text(GIT_MOD),
    TermRow::Text(GIT_ADD),
    TermRow::Blank,
    TermRow::Prompt {
        dirty: true,
        cmd: "ls",
    },
    TermRow::Text(EZA_FRONTEND),
    TermRow::Text(EZA_APP),
    TermRow::Cursor { dirty: true },
];

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum GitSign {
    Add,
    Change,
}

#[derive(Debug, Clone, Copy)]
pub struct CodeRow {
    pub sign: Option<GitSign>,
    pub segs: &'static [Seg],
}

pub const DESKTOP_CODE_ROWS: &[CodeRow] = &[
    CodeRow {
        sign: None,
        segs: &[italic("-- Choose the colorscheme.", Role::Muted)],
    },
    CodeRow {
        sign: None,
        segs: &[
            italic("local", Role::BrightMagenta),
            plain(" M = "),
            col("{}", Role::Punct),
        ],
    },
    CodeRow {
        sign: Some(GitSign::Change),
        segs: &[
            col("function", Role::BrightMagenta),
            plain(" M"),
            col(".", Role::Punct),
            bold("setup", Role::Blue),
            col("(", Role::Punct),
            col("name", Role::Cyan),
            col(")", Role::Punct),
        ],
    },
    CodeRow {
        sign: Some(GitSign::Add),
        segs: &[
            plain("  "),
            italic("local", Role::BrightMagenta),
            plain(" ok = "),
            col("pcall", Role::Cyan),
            col("(", Role::Punct),
            col("vim", Role::BrightRed),
            col(".", Role::Punct),
            col("cmd", Role::Cyan),
            col(")", Role::Punct),
        ],
    },
    CodeRow {
        sign: Some(GitSign::Add),
        segs: &[
            plain("  "),
            italic("return", Role::BrightMagenta),
            plain(" ok"),
        ],
    },
    CodeRow {
        sign: None,
        segs: &[col("end", Role::BrightMagenta)],
    },
];

pub const DESKTOP_CURSOR_ROW: usize = 2;

pub struct BtopMeter {
    pub label: &'static str,
    pub pct: f32,
    pub roles: [Role; 3],
}

pub const BTOP_METERS: &[BtopMeter] = &[
    BtopMeter {
        label: "used",
        pct: 0.62,
        roles: [Role::Green, Role::Cyan, Role::Blue],
    },
    BtopMeter {
        label: "cach",
        pct: 0.21,
        roles: [Role::Blue, Role::Cyan, Role::Magenta],
    },
    BtopMeter {
        label: "free",
        pct: 0.17,
        roles: [Role::Magenta, Role::Blue, Role::Cyan],
    },
];

pub const BTOP_PROCS: &[(&str, &str, &str, bool)] = &[
    ("1423", "hyprland", "4.2", true),
    ("2210", "alacritty", "2.1", false),
    ("3012", "nvim", "0.8", false),
];

pub fn cpu_bars(count: usize) -> Vec<f32> {
    (0..count)
        .map(|i| {
            let seed = 7usize;
            let noise = (((seed + i) * 9301 + 49297) * (i + 3) % 233_280) as f32 / 233_280.0;
            (0.18 + 0.385 * ((i as f32 / 6.0) + seed as f32).sin().abs() + noise * 0.3)
                .clamp(0.08, 0.96)
        })
        .collect()
}

#[derive(Debug, Clone, PartialEq)]
pub struct HyprBorder {
    pub angle_deg: f32,
    pub stops: Vec<String>,
}

pub fn parse_hypr_border(raw: &str) -> Option<HyprBorder> {
    let mut stops = Vec::new();
    let mut angle_deg = 0.0f32;

    for token in raw.split_whitespace() {
        let t = token.trim();
        if let Some(deg) = t.strip_suffix("deg").or_else(|| t.strip_suffix("DEG"))
            && let Ok(parsed) = deg.parse::<f32>()
        {
            angle_deg = parsed;
            continue;
        }
        if let Some(inner) = t
            .strip_prefix("rgba(")
            .or_else(|| t.strip_prefix("rgb("))
            .and_then(|s| s.strip_suffix(')'))
        {
            let hex = inner.trim();
            if matches!(hex.len(), 6 | 8) && hex.bytes().all(|b| b.is_ascii_hexdigit()) {
                stops.push(format!("#{}", hex[..6].to_ascii_lowercase()));
                continue;
            }
        }
        if let Some(rest) = t.strip_prefix("0x").or_else(|| t.strip_prefix("0X"))
            && rest.len() == 8
            && rest.bytes().all(|b| b.is_ascii_hexdigit())
        {
            stops.push(format!("#{}", rest[2..8].to_ascii_lowercase()));
            continue;
        }
        if let Some(hex) = t.strip_prefix('#')
            && matches!(hex.len(), 6 | 8)
            && hex.bytes().all(|b| b.is_ascii_hexdigit())
        {
            stops.push(format!("#{}", hex[..6].to_ascii_lowercase()));
        }
    }

    (!stops.is_empty()).then_some(HyprBorder { angle_deg, stops })
}

const fn code(sign: Option<GitSign>, segs: &'static [Seg]) -> CodeRow {
    CodeRow { sign, segs }
}

/// A fuller Lua buffer for app previews that fill the stage.
pub const APP_CODE_ROWS: &[CodeRow] = &[
    code(None, &[italic("-- Choose the colorscheme for this session.", Role::Muted)]),
    code(None, &[italic("local", Role::BrightMagenta), plain(" M = "), col("{}", Role::Punct)]),
    code(None, &[]),
    code(None, &[italic("---@param name string", Role::Muted)]),
    code(
        Some(GitSign::Change),
        &[
            col("function", Role::BrightMagenta),
            plain(" M"),
            col(".", Role::Punct),
            bold("setup", Role::Blue),
            col("(", Role::Punct),
            col("name", Role::Cyan),
            col(")", Role::Punct),
        ],
    ),
    code(
        Some(GitSign::Add),
        &[
            plain("  "),
            italic("local", Role::BrightMagenta),
            plain(" ok, err = "),
            col("pcall", Role::Cyan),
            col("(", Role::Punct),
            col("vim", Role::BrightRed),
            col(".", Role::Punct),
            col("cmd", Role::Cyan),
            col(".", Role::Punct),
            col("colorscheme", Role::Cyan),
            col(", ", Role::Punct),
            plain("name"),
            col(")", Role::Punct),
        ],
    ),
    code(Some(GitSign::Add), &[plain("  "), col("if", Role::BrightMagenta), col(" not", Role::BrightMagenta), plain(" ok "), col("then", Role::BrightMagenta)]),
    code(
        None,
        &[
            plain("    "),
            col("vim", Role::BrightRed),
            col(".", Role::Punct),
            bold("notify", Role::Blue),
            col("(", Role::Punct),
            col("\"colorscheme failed: \"", Role::Green),
            col(" .. ", Role::Punct),
            plain("err"),
            col(", ", Role::Punct),
            col("vim", Role::BrightRed),
            col(".log.levels.", Role::Punct),
            col("WARN", Role::Yellow),
            col(")", Role::Punct),
        ],
    ),
    code(None, &[plain("    "), italic("return", Role::BrightMagenta), plain(" "), col("false", Role::Red)]),
    code(None, &[plain("  "), col("end", Role::BrightMagenta)]),
    code(None, &[plain("  "), italic("return", Role::BrightMagenta), plain(" "), col("true", Role::Red)]),
    code(None, &[col("end", Role::BrightMagenta)]),
    code(None, &[]),
    code(None, &[italic("local", Role::BrightMagenta), plain(" width = "), col("80", Role::Yellow), col(" -- columns", Role::Muted)]),
    code(None, &[italic("return", Role::BrightMagenta), plain(" M")]),
];

pub const APP_CURSOR_ROW: usize = 5;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_hyprland_gradient_border() {
        let border = parse_hypr_border("rgba(739fd2ff) rgba(fa40a9ff) 45deg").unwrap();
        assert_eq!(border.angle_deg, 45.0);
        assert_eq!(border.stops, vec!["#739fd2", "#fa40a9"]);
    }

    #[test]
    fn parses_plain_hex_border() {
        let border = parse_hypr_border("#466885").unwrap();
        assert_eq!(border.stops, vec!["#466885"]);
    }
}
