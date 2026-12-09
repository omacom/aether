use std::{
    collections::BTreeMap,
    fs,
    io::{self, Read},
    path::Path,
};

use serde_json::{Map, Value, json};

use crate::{
    Result,
    client::EditorClient,
    color::{AuditReport, Colors},
    error,
    extraction::extract_theme_palette,
    omarchy::{OverrideApp, ThemeSummary},
    state::{EditorSnapshot, SaveThemeResult},
};

pub const CLI_SUBCOMMANDS: &[&str] = &[
    "themes",
    "list-themes",
    "launch",
    "launch-editor",
    "open",
    "open-theme",
    "status",
    "state",
    "get-state",
    "set",
    "set-colors",
    "shift",
    "shift-colors",
    "reset",
    "reset-shifts",
    "variants",
    "variant",
    "push-variants",
    "select-variant",
    "lock",
    "unlock",
    "set-locked",
    "wallpaper",
    "set-wallpaper",
    "audit",
    "audit-palette",
    "override-apps",
    "list-override-apps",
    "override",
    "set-app-overrides",
    "extract",
    "extract-from-wallpaper",
    "save",
    "save-theme",
    "preview",
    "apply-preview",
];

pub fn is_cli_subcommand(arg: &str) -> bool {
    CLI_SUBCOMMANDS.contains(&arg)
}

pub fn cli_usage() -> &'static str {
    "Aether — Omarchy Theme Studio\n\n\
     Usage:\n\
       aether                            Launch the theme studio\n\
       aether --theme <name|path>        Open a theme in the studio\n\
       aether <command> [options]        Control Aether from the command line\n\n\
     Commands (all support --json):\n\
       themes [--own]                    List installed Omarchy themes\n\
       launch [theme]                    Launch the GUI (optionally opening a theme)\n\
       open <theme|path>                 Open a theme in the live editor\n\
       status                            Read live editor state, shifts, variants, and audit\n\
       set <key=hex>... [--mode m]       Set semantic colors, mode, or --native key=val\n\
       shift [options]                   Shift a color group or --keys in OKLab/OKLCH\n\
       reset [--group g] [--reload]      Reset shifts or reload colors.toml from disk\n\
       variants                          List variants in the live editor\n\
       variant select <name>             Switch to a named variant\n\
       variant pin <name> [--desc d]     Pin the current palette as a variant\n\
       variant push [options]            Push candidate variants (--file path|- or key=hex)\n\
       lock <key>... / unlock <key>...   Lock or unlock keys against shifts and contrast fix\n\
       wallpaper <path>                  Switch the active preview wallpaper\n\
       audit [theme] [--fix]             Audit contrast, dE76, bluish keys, and surface steps\n\
       override-apps                     List apps supporting per-theme overrides\n\
       override <app> [k=hex|k=]...      Set or clear (--clear) per-app overrides\n\
       extract [path] [--mode style]     Extract palette from wallpaper (23 styles)\n\
       save [--path p] [--backup] [--apply]  Surgically save colors.toml and overrides\n\
       preview [--revert]                Apply or revert temporary desktop live preview\n\n\
     Run `aether <command> --help` for command-specific flags."
}

fn subcommand_help(cmd: &str) -> &'static str {
    match cmd {
        "themes" | "list-themes" => "Usage: aether themes [--own] [--json]",
        "launch" | "launch-editor" => "Usage: aether launch [theme|path] [--json]",
        "open" | "open-theme" => "Usage: aether open <theme|path> [--json]",
        "status" | "state" | "get-state" => "Usage: aether status [--json]",
        "set" | "set-colors" => {
            "Usage: aether set [key=#rrggbb]... [--mode light|dark] [--native key=value]... [--json]"
        }
        "shift" | "shift-colors" => {
            "Usage: aether shift [--group all|surfaces|text|ui|ansi] [--keys k1,k2] [options] [--json]\n\n\
             Shifts a color group (default all) or the listed keys in OKLab/OKLCH.\n\
             Every value is a delta from zero, not a target. Locked keys never move.\n\
             Each group holds one live shift: a new shift on a group replaces all of\n\
             its sliders, so pass every component for a group in one command.\n\n\
             Options:\n\
             \x20 --lightness F          Additive OKLab lightness, -0.35..0.35 (+ lighter, - darker)\n\
             \x20 --chroma-scale F       Relative chroma change, -1..1 (0.5 = 50% more vivid,\n\
             \x20                        -0.35 = 35% softer; 0.65 means +65%, not 65% of original)\n\
             \x20 --chroma-shift F       Additive OKLCH chroma nudge, -0.12..0.12\n\
             \x20 --hue-shift F          Hue rotation in degrees, -180..180\n\
             \x20 --shift-a F            OKLab green (-) to red (+) tint, -0.15..0.15\n\
             \x20 --shift-b F            OKLab blue (-) to yellow (+) tint, -0.15..0.15\n\
             \x20 --toward #hex          Pull colors toward this color in OKLab\n\
             \x20 --toward-amount F      Blend factor toward --toward, 0..1\n\
             \x20 --surface-spread F     Widen (+) or narrow (-) the four surface layer steps, -0.8..1\n\
             \x20 --bake                 Commit the shift into the palette and zero the sliders\n\
             \x20 --enforce-contrast     Lift unlocked failing keys to the contrast minimums\n\
             \x20 --min-fg-contrast F    Foreground minimum with --enforce-contrast (default 7)\n\
             \x20 --min-ansi-contrast F  Accent, muted and ANSI minimum (default 3)\n\n\
             Groups: surfaces = darker_background dark_background background lighter_background;\n\
             text = foreground bright_foreground light_foreground dark_foreground muted;\n\
             ui = accent selection selection_foreground cursor; ansi = red..bright_magenta."
        }
        "reset" | "reset-shifts" => {
            "Usage: aether reset [--group <name>] [--reload] [--json]\n\n\
             Zeroes one group's shift, or every group's without --group.\n\
             --reload discards unsaved edits and reloads colors.toml from disk."
        }
        "variants" | "variant" | "push-variants" | "select-variant" => {
            "Usage:\n\
               aether variants [--json]\n\
               aether variant select <name> [--json]\n\
               aether variant pin <name> [--desc text] [--json]\n\
               aether variant push --name <n> [--desc d] [--mode m] [k=#hex]... [--select] [--replace] [--json]\n\
               aether variant push --file <variants.json|-> [--select <name>] [--replace] [--json]\n\n\
             Pushed colors are partial: omitted keys inherit the current palette.\n\
             --replace drops existing variants other than Original. --select activates it.\n\
             A file holds [{\"name\":\"Dusk\",\"mode\":\"dark\",\"colors\":{\"accent\":\"#c59be8\"}}]."
        }
        "lock" | "unlock" | "set-locked" => {
            "Usage:\n\
               aether lock <key>... [--json]\n\
               aether unlock <key>... [--json]\n\
               aether set-locked <key=true|false>... [--json]"
        }
        "wallpaper" | "set-wallpaper" => "Usage: aether wallpaper <image-path> [--json]",
        "audit" | "audit-palette" => {
            "Usage: aether audit [theme|path] [--fix] [--min-de F] [--min-fg-contrast F] [--min-ansi-contrast F] [--json]\n\n\
             Audits the live editor, or a theme on disk without changing the editor.\n\
             Checks contrast against background (foreground default 7, accent/muted/ANSI\n\
             default 3), CIELAB dE76 separation (default 10), bluish keys and surface steps.\n\
             --fix lifts unlocked failing keys in the live editor; locked keys keep failing."
        }
        "override-apps" | "list-override-apps" => "Usage: aether override-apps [--json]",
        "override" | "set-app-overrides" => {
            "Usage: aether override <app> [key=#rrggbb|key=]... [--clear] [--json]\n\n\
             Overrides colors.toml keys for one app (see `aether override-apps`).\n\
             key= removes one override, --clear drops the app's overrides first.\n\
             The app's file is written into the theme folder on `aether save`."
        }
        "extract" | "extract-from-wallpaper" => {
            "Usage: aether extract [image-path] [--mode <style>] [--light|--dark] [--name <variant>] [--headless] [--json]\n\n\
             Builds a palette from the image (default: the active wallpaper) and adds it\n\
             as a new selected variant. Nothing is saved. --headless prints it instead.\n\
             Styles: normal muted pastel material bright colorful monochromatic analogous\n\
             complementary split-complementary triadic tetradic earthtone forest ocean\n\
             sunset fire midnight aurora neon vaporwave high-contrast duotone."
        }
        "save" | "save-theme" => {
            "Usage: aether save [--path <colors.toml|dir>] [--backup] [--apply] [--json]\n\n\
             Writes the live palette into colors.toml, keeping comments and key order,\n\
             and renders app overrides into their files. --backup archives the old\n\
             colors.toml, --apply also applies the theme to the desktop."
        }
        "preview" | "apply-preview" => {
            "Usage: aether preview [--revert] [--json]\n\n\
             Applies the draft palette to the desktop without touching colors.toml.\n\
             --revert restores the previous desktop theme."
        }
        _ => cli_usage(),
    }
}

pub fn run_cli<I, S>(client: &EditorClient, args: I) -> Result<String>
where
    I: IntoIterator<Item = S>,
    S: Into<String>,
{
    let raw: Vec<String> = args.into_iter().map(Into::into).collect();
    let Some((cmd, rest)) = raw.split_first() else {
        return Ok(cli_usage().into());
    };
    if rest.iter().any(|a| a == "--help" || a == "-h") {
        return Ok(subcommand_help(cmd).into());
    }
    let want_json = rest.iter().any(|a| a == "--json");
    let rest: Vec<&str> = rest
        .iter()
        .map(String::as_str)
        .filter(|a| *a != "--json")
        .collect();

    match cmd.as_str() {
        "themes" | "list-themes" => cmd_themes(client, &rest, want_json),
        "launch" | "launch-editor" => {
            let theme = rest.first().copied().unwrap_or("");
            let data = client.call("launch_editor", json!({"theme": theme}))?;
            format_snapshot(&data, want_json)
        }
        "open" | "open-theme" => {
            let theme = rest
                .first()
                .copied()
                .ok_or_else(|| error("usage: aether open <theme|path>"))?;
            let data = client.call("open_theme", json!({"theme": theme}))?;
            format_snapshot(&data, want_json)
        }
        "status" | "state" | "get-state" => {
            let data = client.call("get_state", json!({}))?;
            format_snapshot(&data, want_json)
        }
        "set" | "set-colors" => cmd_set(client, &rest, want_json),
        "shift" | "shift-colors" => cmd_shift(client, &rest, want_json),
        "reset" | "reset-shifts" => cmd_reset(client, &rest, want_json),
        "variants" => {
            let data = client.call("get_state", json!({}))?;
            format_variants(&data, want_json)
        }
        "variant" => cmd_variant(client, &rest, want_json),
        "select-variant" => {
            let name = rest
                .first()
                .copied()
                .ok_or_else(|| error("usage: aether select-variant <name>"))?;
            let data = client.call("select_variant", json!({"name": name}))?;
            format_snapshot(&data, want_json)
        }
        "push-variants" => cmd_variant_push(client, &rest, want_json),
        "lock" => cmd_lock_toggle(client, &rest, true, want_json),
        "unlock" => cmd_lock_toggle(client, &rest, false, want_json),
        "set-locked" => cmd_set_locked(client, &rest, want_json),
        "wallpaper" | "set-wallpaper" => {
            let path = rest
                .first()
                .copied()
                .ok_or_else(|| error("usage: aether wallpaper <image-path>"))?;
            let data = client.call("set_wallpaper", json!({"path": path}))?;
            format_snapshot(&data, want_json)
        }
        "audit" | "audit-palette" => cmd_audit(client, &rest, want_json),
        "override-apps" | "list-override-apps" => cmd_override_apps(client, want_json),
        "override" | "set-app-overrides" => cmd_override(client, &rest, want_json),
        "extract" | "extract-from-wallpaper" => cmd_extract(client, &rest, want_json),
        "save" | "save-theme" => cmd_save(client, &rest, want_json),
        "preview" | "apply-preview" => cmd_preview(client, &rest, want_json),
        _ => Err(error(format!(
            "unknown command {cmd:?}; run `aether --help`"
        ))),
    }
}

fn next_val<'a>(args: &[&'a str], i: &mut usize, flag: &str) -> Result<&'a str> {
    *i += 1;
    args.get(*i)
        .copied()
        .ok_or_else(|| error(format!("missing value for {flag}")))
}

fn next_f64(args: &[&str], i: &mut usize, flag: &str) -> Result<f64> {
    let raw = next_val(args, i, flag)?;
    raw.parse::<f64>()
        .map_err(|_| error(format!("invalid number for {flag}: {raw:?}")))
}

fn split_kv(token: &str) -> Result<(&str, &str)> {
    token
        .split_once('=')
        .ok_or_else(|| error(format!("expected key=value, got {token:?}")))
}

fn cmd_themes(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut own_only = false;
    for &arg in args {
        match arg {
            "--own" => own_only = true,
            other => return Err(error(format!("unknown flag for themes: {other}"))),
        }
    }
    let data = client.call("list_themes", json!({}))?;
    let mut summaries: Vec<ThemeSummary> = serde_json::from_value(data)?;
    if own_only {
        summaries.retain(|t| t.is_own);
    }
    if want_json {
        return Ok(serde_json::to_string_pretty(&summaries)?);
    }
    let mut lines = Vec::with_capacity(summaries.len());
    for theme in summaries {
        let marker = if theme.is_current { "*" } else { " " };
        let own = if theme.is_own { "own" } else { "stock" };
        let ro = if theme.is_writable { "" } else { " [ro]" };
        let tag = theme
            .tagline
            .as_deref()
            .map(|t| format!(" — {t}"))
            .unwrap_or_default();
        lines.push(format!(
            "{marker} {:<24} {:<5} {:<5} bg={} fg={} accent={}{ro}{tag}",
            theme.slug, theme.mode, own, theme.background, theme.foreground, theme.accent
        ));
    }
    Ok(lines.join("\n"))
}

fn cmd_set(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut colors = Colors::new();
    let mut native = Colors::new();
    let mut mode = String::new();
    let mut i = 0;
    while i < args.len() {
        match args[i] {
            "--mode" => mode = next_val(args, &mut i, "--mode")?.into(),
            "--native" => {
                let (k, v) = split_kv(next_val(args, &mut i, "--native")?)?;
                native.insert(k.into(), v.into());
            }
            other if other.starts_with('-') => {
                return Err(error(format!("unknown flag for set: {other}")));
            }
            token => {
                let (k, v) = split_kv(token)?;
                colors.insert(k.into(), v.into());
            }
        }
        i += 1;
    }
    if colors.is_empty() && native.is_empty() && mode.is_empty() {
        return Err(error(
            "provide at least one key=#rrggbb, --mode, or --native",
        ));
    }
    let mut params = Map::new();
    if !colors.is_empty() {
        params.insert("colors".into(), serde_json::to_value(colors)?);
    }
    if !mode.is_empty() {
        params.insert("mode".into(), json!(mode));
    }
    if !native.is_empty() {
        params.insert("native_colors".into(), serde_json::to_value(native)?);
    }
    let data = client.call("set_colors", Value::Object(params))?;
    format_snapshot(&data, want_json)
}

fn cmd_shift(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut params = Map::new();
    let mut i = 0;
    while i < args.len() {
        match args[i] {
            "--group" | "-g" => {
                params.insert("group".into(), json!(next_val(args, &mut i, "--group")?));
            }
            "--keys" => {
                let list: Vec<String> = next_val(args, &mut i, "--keys")?
                    .split(',')
                    .map(str::trim)
                    .filter(|s| !s.is_empty())
                    .map(String::from)
                    .collect();
                params.insert("keys".into(), json!(list));
            }
            "--lightness" | "-l" => {
                params.insert(
                    "lightness".into(),
                    json!(next_f64(args, &mut i, "--lightness")?),
                );
            }
            "--chroma-scale" | "-c" => {
                params.insert(
                    "chroma_scale".into(),
                    json!(next_f64(args, &mut i, "--chroma-scale")?),
                );
            }
            "--chroma-shift" => {
                params.insert(
                    "chroma_shift".into(),
                    json!(next_f64(args, &mut i, "--chroma-shift")?),
                );
            }
            "--shift-a" => {
                params.insert(
                    "shift_a".into(),
                    json!(next_f64(args, &mut i, "--shift-a")?),
                );
            }
            "--shift-b" => {
                params.insert(
                    "shift_b".into(),
                    json!(next_f64(args, &mut i, "--shift-b")?),
                );
            }
            "--hue-shift" | "-h" => {
                params.insert(
                    "hue_shift".into(),
                    json!(next_f64(args, &mut i, "--hue-shift")?),
                );
            }
            "--toward" => {
                params.insert(
                    "toward_hex".into(),
                    json!(next_val(args, &mut i, "--toward")?),
                );
            }
            "--toward-amount" => {
                params.insert(
                    "toward_amount".into(),
                    json!(next_f64(args, &mut i, "--toward-amount")?),
                );
            }
            "--surface-spread" => {
                params.insert(
                    "surface_spread".into(),
                    json!(next_f64(args, &mut i, "--surface-spread")?),
                );
            }
            "--bake" => {
                params.insert("bake".into(), json!(true));
            }
            "--enforce-contrast" => {
                params.insert("enforce_contrast".into(), json!(true));
            }
            "--min-fg-contrast" => {
                params.insert(
                    "min_fg_contrast".into(),
                    json!(next_f64(args, &mut i, "--min-fg-contrast")?),
                );
            }
            "--min-ansi-contrast" => {
                params.insert(
                    "min_ansi_contrast".into(),
                    json!(next_f64(args, &mut i, "--min-ansi-contrast")?),
                );
            }
            other => return Err(error(format!("unknown flag for shift: {other}"))),
        }
        i += 1;
    }
    let data = client.call("shift_colors", Value::Object(params))?;
    format_snapshot(&data, want_json)
}

fn cmd_reset(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut group = String::new();
    let mut reload = false;
    let mut i = 0;
    while i < args.len() {
        match args[i] {
            "--group" | "-g" => group = next_val(args, &mut i, "--group")?.into(),
            "--reload" | "--disk" => reload = true,
            other => return Err(error(format!("unknown flag for reset: {other}"))),
        }
        i += 1;
    }
    let data = client.call(
        "reset_shifts",
        json!({"group": group, "reload_from_disk": reload}),
    )?;
    format_snapshot(&data, want_json)
}

fn cmd_variant(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let Some((sub, rest)) = args.split_first() else {
        let data = client.call("get_state", json!({}))?;
        return format_variants(&data, want_json);
    };
    match *sub {
        "list" => {
            let data = client.call("get_state", json!({}))?;
            format_variants(&data, want_json)
        }
        "select" => {
            let name = rest
                .first()
                .copied()
                .ok_or_else(|| error("usage: aether variant select <name>"))?;
            let data = client.call("select_variant", json!({"name": name}))?;
            format_snapshot(&data, want_json)
        }
        "pin" => {
            let mut name = String::new();
            let mut desc = String::new();
            let mut i = 0;
            while i < rest.len() {
                match rest[i] {
                    "--desc" | "-d" => desc = next_val(rest, &mut i, "--desc")?.into(),
                    other if other.starts_with('-') => {
                        return Err(error(format!("unknown flag for variant pin: {other}")));
                    }
                    positional if name.is_empty() => name = positional.into(),
                    other => return Err(error(format!("unexpected argument: {other}"))),
                }
                i += 1;
            }
            if name.is_empty() {
                return Err(error("usage: aether variant pin <name> [--desc text]"));
            }
            let data = client.call(
                "push_variants",
                json!({
                    "variants": [{"name": name, "description": desc, "colors": {}, "source": "pin"}],
                    "select": name,
                }),
            )?;
            format_snapshot(&data, want_json)
        }
        "push" => cmd_variant_push(client, rest, want_json),
        other => Err(error(format!(
            "unknown variant subcommand {other:?} (expected list, select, pin, push)"
        ))),
    }
}

fn cmd_variant_push(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut file: Option<&str> = None;
    let mut name = String::new();
    let mut desc = String::new();
    let mut mode = String::new();
    let mut select = String::new();
    let mut select_pushed = false;
    let mut replace = false;
    let mut colors = Colors::new();
    let mut i = 0;
    while i < args.len() {
        match args[i] {
            "--file" | "-f" => file = Some(next_val(args, &mut i, "--file")?),
            "--name" | "-n" => name = next_val(args, &mut i, "--name")?.into(),
            "--desc" | "-d" => desc = next_val(args, &mut i, "--desc")?.into(),
            "--mode" => mode = next_val(args, &mut i, "--mode")?.into(),
            "--select" => {
                if let Some(next) = args.get(i + 1)
                    && !next.starts_with('-')
                    && !next.contains('=')
                {
                    select = next_val(args, &mut i, "--select")?.into();
                } else {
                    select_pushed = true;
                }
            }
            "--replace" => replace = true,
            other if other.starts_with('-') => {
                return Err(error(format!("unknown flag for variant push: {other}")));
            }
            token => {
                let (k, v) = split_kv(token)?;
                colors.insert(k.into(), v.into());
            }
        }
        i += 1;
    }

    let variants: Value = if let Some(path) = file {
        let raw = if path == "-" {
            let mut buf = String::new();
            io::stdin().read_to_string(&mut buf)?;
            buf
        } else {
            fs::read_to_string(path)?
        };
        let parsed: Value = serde_json::from_str(&raw)?;
        if parsed.is_array() {
            parsed
        } else {
            parsed.get("variants").cloned().ok_or_else(|| {
                error("JSON file must be an array of variants or {variants:[...]}")
            })?
        }
    } else {
        if name.is_empty() {
            return Err(error(
                "variant push requires --name <name> or --file <path>",
            ));
        }
        if select_pushed && select.is_empty() {
            select.clone_from(&name);
        }
        let mut v = Map::new();
        v.insert("name".into(), json!(name));
        if !desc.is_empty() {
            v.insert("description".into(), json!(desc));
        }
        if !mode.is_empty() {
            v.insert("mode".into(), json!(mode));
        }
        v.insert("colors".into(), serde_json::to_value(colors)?);
        Value::Array(vec![Value::Object(v)])
    };

    let data = client.call(
        "push_variants",
        json!({"variants": variants, "select": select, "replace": replace}),
    )?;
    format_snapshot(&data, want_json)
}

fn cmd_lock_toggle(
    client: &EditorClient,
    args: &[&str],
    locked: bool,
    want_json: bool,
) -> Result<String> {
    if args.is_empty() {
        return Err(error(if locked {
            "usage: aether lock <key>..."
        } else {
            "usage: aether unlock <key>..."
        }));
    }
    let mut locks = BTreeMap::new();
    for &key in args {
        if key.starts_with('-') {
            return Err(error(format!("unknown flag: {key}")));
        }
        locks.insert(key.to_owned(), locked);
    }
    let data = client.call("set_locked", json!({"locks": locks}))?;
    format_snapshot(&data, want_json)
}

fn cmd_set_locked(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    if args.is_empty() {
        return Err(error("usage: aether set-locked <key=true|false>..."));
    }
    let mut locks = BTreeMap::new();
    for &token in args {
        let (k, v) = split_kv(token)?;
        let flag = match v.to_ascii_lowercase().as_str() {
            "true" | "1" | "yes" | "on" => true,
            "false" | "0" | "no" | "off" => false,
            _ => return Err(error(format!("invalid boolean for {k}: {v:?}"))),
        };
        locks.insert(k.to_owned(), flag);
    }
    let data = client.call("set_locked", json!({"locks": locks}))?;
    format_snapshot(&data, want_json)
}

fn cmd_audit(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut params = Map::new();
    let mut i = 0;
    while i < args.len() {
        match args[i] {
            "--fix" => {
                params.insert("fix".into(), json!(true));
            }
            "--min-de" => {
                params.insert("min_de".into(), json!(next_f64(args, &mut i, "--min-de")?));
            }
            "--min-fg-contrast" => {
                params.insert(
                    "min_fg_contrast".into(),
                    json!(next_f64(args, &mut i, "--min-fg-contrast")?),
                );
            }
            "--min-ansi-contrast" => {
                params.insert(
                    "min_ansi_contrast".into(),
                    json!(next_f64(args, &mut i, "--min-ansi-contrast")?),
                );
            }
            other if other.starts_with('-') => {
                return Err(error(format!("unknown flag for audit: {other}")));
            }
            theme => {
                params.insert("theme".into(), json!(theme));
            }
        }
        i += 1;
    }
    let is_fix = params.get("fix").and_then(Value::as_bool).unwrap_or(false);
    let data = client.call("audit_palette", Value::Object(params))?;
    if want_json {
        return Ok(serde_json::to_string_pretty(&data)?);
    }
    if is_fix {
        let changed: Vec<String> = data
            .get("changed")
            .and_then(|v| serde_json::from_value(v.clone()).ok())
            .unwrap_or_default();
        let report: AuditReport = serde_json::from_value(
            data.get("audit")
                .cloned()
                .ok_or_else(|| error("missing audit report"))?,
        )?;
        let header = if changed.is_empty() {
            "Contrast fix: no unlocked keys needed changes".into()
        } else {
            format!(
                "Contrast fix updated {}: {}",
                changed.len(),
                changed.join(", ")
            )
        };
        return Ok(format!("{header}\n{}", format_audit_human(&report)));
    }
    let report: AuditReport = serde_json::from_value(data)?;
    Ok(format_audit_human(&report))
}

fn cmd_override_apps(client: &EditorClient, want_json: bool) -> Result<String> {
    let data = client.call("list_override_apps", json!({}))?;
    if want_json {
        return Ok(serde_json::to_string_pretty(&data)?);
    }
    let apps: Vec<OverrideApp> = serde_json::from_value(data)?;
    let lines: Vec<_> = apps
        .into_iter()
        .map(|app| {
            format!(
                "{:<12} {:<18} ({} keys: {})",
                app.id,
                app.file,
                app.keys.len(),
                app.keys.join(", ")
            )
        })
        .collect();
    Ok(lines.join("\n"))
}

fn cmd_override(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let Some((&app, rest)) = args.split_first() else {
        return Err(error(
            "usage: aether override <app> [key=#rrggbb|key=]... [--clear]",
        ));
    };
    let mut colors = Colors::new();
    let mut clear = false;
    for &arg in rest {
        match arg {
            "--clear" => clear = true,
            other if other.starts_with('-') => {
                return Err(error(format!("unknown flag for override: {other}")));
            }
            token => {
                let (k, v) = split_kv(token)?;
                colors.insert(k.into(), v.into());
            }
        }
    }
    let data = client.call(
        "set_app_overrides",
        json!({"app": app, "colors": colors, "clear": clear}),
    )?;
    format_snapshot(&data, want_json)
}

fn cmd_extract(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut path = String::new();
    let mut mode = "normal".to_owned();
    let mut light: Option<bool> = None;
    let mut name = String::new();
    let mut headless = false;
    let mut i = 0;
    while i < args.len() {
        match args[i] {
            "--mode" | "-m" => mode = next_val(args, &mut i, "--mode")?.into(),
            "--light" => light = Some(true),
            "--dark" => light = Some(false),
            "--name" | "-n" => name = next_val(args, &mut i, "--name")?.into(),
            "--headless" => headless = true,
            other if other.starts_with('-') => {
                return Err(error(format!("unknown flag for extract: {other}")));
            }
            positional if path.is_empty() => path = positional.into(),
            other => return Err(error(format!("unexpected argument: {other}"))),
        }
        i += 1;
    }
    if headless {
        if path.is_empty() {
            return Err(error("--headless extract requires an image path"));
        }
        let colors = extract_theme_palette(Path::new(&path), light.unwrap_or(false), &mode)?;
        if want_json {
            return Ok(serde_json::to_string_pretty(&colors)?);
        }
        let lines: Vec<_> = colors.iter().map(|(k, v)| format!("{k} = {v}")).collect();
        return Ok(lines.join("\n"));
    }
    let mut params = Map::new();
    if !path.is_empty() {
        params.insert("path".into(), json!(path));
    }
    params.insert("mode".into(), json!(mode));
    if let Some(is_light) = light {
        params.insert("light".into(), json!(is_light));
    }
    if !name.is_empty() {
        params.insert("name".into(), json!(name));
    }
    let data = client.call("extract_from_wallpaper", Value::Object(params))?;
    format_snapshot(&data, want_json)
}

fn cmd_save(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut path = String::new();
    let mut backup = false;
    let mut apply = false;
    let mut i = 0;
    while i < args.len() {
        match args[i] {
            "--path" | "-p" => path = next_val(args, &mut i, "--path")?.into(),
            "--backup" | "--archive-backup" => backup = true,
            "--apply" => apply = true,
            other => return Err(error(format!("unknown flag for save: {other}"))),
        }
        i += 1;
    }
    let data = client.call(
        "save_theme",
        json!({"path": path, "archive_backup": backup, "apply": apply}),
    )?;
    if want_json {
        return Ok(serde_json::to_string_pretty(&data)?);
    }
    let res: SaveThemeResult = serde_json::from_value(data)?;
    let mut msg = format!("Saved {}", res.saved_path);
    if !res.backup_path.is_empty() {
        msg.push_str(&format!(" (backup: {})", res.backup_path));
    }
    if res.applied {
        msg.push_str(" and applied to Omarchy");
    }
    Ok(msg)
}

fn cmd_preview(client: &EditorClient, args: &[&str], want_json: bool) -> Result<String> {
    let mut revert = false;
    for &arg in args {
        match arg {
            "--revert" | "-r" => revert = true,
            other => return Err(error(format!("unknown flag for preview: {other}"))),
        }
    }
    let data = client.call("apply_preview", json!({"revert": revert}))?;
    if want_json {
        return Ok(serde_json::to_string_pretty(&data)?);
    }
    Ok(if revert {
        "Reverted desktop live preview".into()
    } else {
        "Applied temporary live preview to Omarchy desktop".into()
    })
}

fn format_snapshot(data: &Value, want_json: bool) -> Result<String> {
    if want_json {
        return Ok(serde_json::to_string_pretty(data)?);
    }
    let snap: EditorSnapshot = serde_json::from_value(data.clone())?;
    let status = if snap.dirty { "draft" } else { "saved" };
    let restored = if snap.restored_from_draft {
        " (restored)"
    } else {
        ""
    };
    let bg = snap.colors.get("background").map_or("", String::as_str);
    let fg = snap.colors.get("foreground").map_or("", String::as_str);
    let accent = snap.colors.get("accent").map_or("", String::as_str);
    let active_var = if snap.active_variant.is_empty() {
        "-"
    } else {
        &snap.active_variant
    };
    let mut out = format!(
        "{} ({}, {status}{restored})\n  path:     {}\n  colors:   bg={bg} fg={fg} accent={accent}\n  variant:  {active_var} ({} total)\n  audit:    fg {:.2}:1 ({}), {} contrast fails, {} close pairs, {} bluish",
        snap.theme_name,
        snap.mode,
        snap.colors_path,
        snap.variants.len(),
        snap.audit.foreground_contrast,
        snap.audit.foreground_grade,
        snap.audit.failing_contrast.len(),
        snap.audit.close_pairs.len(),
        snap.audit.bluish_keys.len(),
    );
    if !snap.shifts.is_empty() {
        let shifted: Vec<&str> = snap.shifts.keys().map(String::as_str).collect();
        out.push_str(&format!("\n  shifts:   {}", shifted.join(", ")));
    }
    if !snap.locked_keys.is_empty() {
        let locked: Vec<&str> = snap
            .locked_keys
            .iter()
            .filter_map(|(k, &v)| v.then_some(k.as_str()))
            .collect();
        if !locked.is_empty() {
            out.push_str(&format!("\n  locked:   {}", locked.join(", ")));
        }
    }
    Ok(out)
}

fn format_variants(data: &Value, want_json: bool) -> Result<String> {
    let snap: EditorSnapshot = serde_json::from_value(data.clone())?;
    if want_json {
        return Ok(serde_json::to_string_pretty(&json!({
            "activeVariant": snap.active_variant,
            "variants": snap.variants,
        }))?);
    }
    let lines: Vec<_> = snap
        .variants
        .iter()
        .map(|v| {
            let mark = if v.name == snap.active_variant {
                "*"
            } else {
                " "
            };
            let desc = if v.description.is_empty() {
                String::new()
            } else {
                format!(" — {}", v.description)
            };
            format!("{mark} {:<20} ({}){desc}", v.name, v.mode)
        })
        .collect();
    Ok(lines.join("\n"))
}

fn format_audit_human(report: &AuditReport) -> String {
    let verdict = if report.pass { "PASS" } else { "ISSUES" };
    let mut lines = vec![format!(
        "Audit {verdict}: fg {} on bg {} -> {:.2}:1 ({}) | fg lum {:.1}%",
        report.foreground_hex,
        report.background_hex,
        report.foreground_contrast,
        report.foreground_grade,
        report.foreground_luminance
    )];
    if !report.failing_contrast.is_empty() {
        lines.push(format!(
            "  Failing contrast ({}):",
            report.failing_contrast.len()
        ));
        for item in &report.failing_contrast {
            lines.push(format!(
                "    - {:<18} {}  {:.2}:1 < {:.1}:1 ({})",
                item.key, item.hex, item.ratio, item.threshold, item.grade
            ));
        }
    }
    if !report.close_pairs.is_empty() {
        lines.push(format!("  Close pairs ({}):", report.close_pairs.len()));
        for pair in &report.close_pairs {
            lines.push(format!(
                "    - {} ({}) vs {} ({})  dE={:.1}",
                pair.key_a, pair.hex_a, pair.key_b, pair.hex_b, pair.delta_e
            ));
        }
    }
    if !report.bluish_keys.is_empty() {
        lines.push(format!("  Bluish keys: {}", report.bluish_keys.join(", ")));
    }
    lines.join("\n")
}
