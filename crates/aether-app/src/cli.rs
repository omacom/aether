use aether_core::cli_cmd::{cli_usage, is_cli_subcommand};

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Command {
    Help,
    Version,
    Removed(&'static str),
    Cli(Vec<String>),
    Gui {
        theme: Option<String>,
        headless: bool,
        scene_mode: bool,
        rune_args: Vec<String>,
    },
}

pub fn parse_args<I, S>(args: I) -> Command
where
    I: IntoIterator<Item = S>,
    S: Into<String>,
{
    let raw: Vec<String> = args.into_iter().map(Into::into).collect();
    if let Some(first) = raw.first().map(String::as_str) {
        match first {
            "mcp" => return Command::Removed(MCP_REMOVED),
            "--help" | "-h" => return Command::Help,
            "--version" | "-v" => return Command::Version,
            other if is_cli_subcommand(other) => return Command::Cli(raw),
            _ => {}
        }
    }

    let headless = raw.iter().any(|arg| {
        matches!(
            arg.as_str(),
            "--snap"
                | "--tree"
                | "--list-scenes"
                | "--list-windows"
                | "--script"
                | "--trace"
                | "--strip"
                | "--video"
                | "--html"
        )
    });

    let scene_mode = headless || raw.iter().any(|arg| arg == "--scene");

    let mut theme = None;
    let mut rune_args = Vec::new();
    let mut i = 0;
    while i < raw.len() {
        match raw[i].as_str() {
            "--theme" | "-t" => {
                if let Some(val) = raw.get(i + 1) {
                    if headless && matches!(val.as_str(), "dark" | "light") {
                        rune_args.push(raw[i].clone());
                        rune_args.push(val.clone());
                    } else {
                        theme = Some(val.clone());
                    }
                    i += 2;
                    continue;
                }
            }
            _ => rune_args.push(raw[i].clone()),
        }
        i += 1;
    }

    Command::Gui {
        theme,
        headless,
        scene_mode,
        rune_args,
    }
}

const MCP_REMOVED: &str =
    "`aether mcp` was removed. Agents drive Aether with the CLI: see `aether --help`.";

pub fn usage() -> &'static str {
    cli_usage()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_help_and_version() {
        assert_eq!(parse_args(["mcp"]), Command::Removed(MCP_REMOVED));
        assert_eq!(parse_args(["--help"]), Command::Help);
        assert_eq!(parse_args(["-h"]), Command::Help);
        assert_eq!(parse_args(["--version"]), Command::Version);
        assert_eq!(parse_args(["-v"]), Command::Version);
    }

    #[test]
    fn parses_gui_theme_and_strips_from_rune_args() {
        assert_eq!(
            parse_args(["--theme", "heavy-cream"]),
            Command::Gui {
                theme: Some("heavy-cream".into()),
                headless: false,
                scene_mode: false,
                rune_args: vec![],
            }
        );
    }

    #[test]
    fn forwards_rune_headless_flags_and_scheme_theme() {
        assert_eq!(
            parse_args(["--snap", "out.png", "--scene", "heavy-cream", "--theme", "light"]),
            Command::Gui {
                theme: None,
                headless: true,
                scene_mode: true,
                rune_args: vec![
                    "--snap".into(),
                    "out.png".into(),
                    "--scene".into(),
                    "heavy-cream".into(),
                    "--theme".into(),
                    "light".into(),
                ],
            }
        );
    }

    #[test]
    fn headless_still_extracts_named_omarchy_theme() {
        assert_eq!(
            parse_args(["--snap", "out.png", "--theme", "infrared-snooze"]),
            Command::Gui {
                theme: Some("infrared-snooze".into()),
                headless: true,
                scene_mode: true,
                rune_args: vec!["--snap".into(), "out.png".into()],
            }
        );
    }
}
