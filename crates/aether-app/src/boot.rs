use aether_core::{
    EditorCore,
    omarchy::{SupportStatus, ThemeSummary, apply_hyprland, bar_look, editor_theme_from_toml, list_override_apps, list_theme_summaries, parse_theme_tagline},
};
use rune::AppHandle;

use crate::{
    actions,
    bus::How,
    color_math::get,
    images::{FIXTURES, fixture_path},
    state::{Group, Picker, Plane, State, Target, Tool},
};

/// Multi-colour app logos rasterized once (32 px for 16 pt at 2x); the SVGs are tiny, so this
/// waits synchronously and the deck never paints an empty tile.
pub fn logos() -> std::collections::HashMap<&'static str, rune::Pixels> {
    let cache = rune::ImageCache::new(std::sync::Arc::new(|| {}));
    crate::palette_meta::APP_ORDER
        .iter()
        .filter_map(|(id, _)| {
            let bytes = crate::assets::app_svg_bytes(id)?;
            let img = cache.svg(bytes, 16.0, 2.0);
            img.wait().ok()?;
            Some((*id, img.pixels().clone()))
        })
        .collect()
}

pub fn fixture_name(slug: &str) -> &'static str {
    match slug {
        "infrared-snooze" => "Infrared Snooze",
        "bloom-protocol" => "Bloom Protocol",
        _ => "Heavy Cream",
    }
}

fn fixture_toml(slug: &str) -> &'static str {
    FIXTURES.iter().find(|(n, _, _)| *n == slug).map(|(_, t, _)| *t).unwrap_or(FIXTURES[0].1)
}

pub fn fixture_colors_path(slug: &str) -> String {
    format!("fixture://{slug}/colors.toml")
}

pub fn fixture_core(slug: &str) -> EditorCore {
    let mut theme = editor_theme_from_toml(fixture_name(slug), fixture_toml(slug));
    theme.dir = format!("fixture://{slug}");
    theme.colors_path = fixture_colors_path(slug);
    theme.wallpapers = vec![fixture_path(slug)];
    theme.active_wallpaper = fixture_path(slug);
    theme.is_writable = true;
    if slug == "infrared-snooze" {
        apply_hyprland(&mut theme.desktop, include_str!("../fixtures/infrared-snooze/hyprland.lua"));
        theme.desktop.bar = bar_look(include_str!("../fixtures/infrared-snooze/shell.toml"));
    }
    EditorCore::in_memory(theme)
}

pub fn fixture_summaries(current: &str) -> Vec<ThemeSummary> {
    FIXTURES
        .iter()
        .map(|(slug, toml, _)| {
            let name = fixture_name(slug);
            let t = editor_theme_from_toml(name, toml);
            ThemeSummary {
                name: name.into(),
                slug: (*slug).into(),
                path: fixture_colors_path(slug),
                real_path: fixture_colors_path(slug),
                mode: t.mode.clone(),
                background: get(&t.colors, "background").into(),
                foreground: get(&t.colors, "foreground").into(),
                accent: get(&t.colors, "accent").into(),
                colors: t.colors,
                wallpaper_count: 1,
                is_current: *slug == current,
                is_writable: true,
                is_own: true,
                tagline: parse_theme_tagline(toml, name),
                thumb: Some(fixture_path(slug)),
            }
        })
        .collect()
}

const FALLBACK_OVERRIDE_KEYS: [(&str, &str); 8] = [
    ("alacritty", "alacritty.toml"),
    ("btop", "btop.theme"),
    ("chromium", "chromium.theme"),
    ("foot", "foot.ini"),
    ("ghostty", "ghostty.conf"),
    ("kitty", "kitty.conf"),
    ("neovim", "neovim.lua"),
    ("vscode", "vscode-theme.json"),
];

fn fallback_override_keys(s: &mut State) {
    let keys: Vec<String> = [
        "background",
        "foreground",
        "cursor",
        "selection",
        "selection_foreground",
        "accent",
        "red",
        "green",
        "yellow",
        "blue",
        "magenta",
        "cyan",
    ]
    .into_iter()
    .map(String::from)
    .collect();
    for (id, file) in FALLBACK_OVERRIDE_KEYS {
        s.override_keys.insert(id.into(), (file.into(), keys.clone()));
    }
}

/// Builds a state from an embedded fixture: in-memory core, no home-dir reads, images decoded
/// synchronously so the first headless frame already paints them.
pub fn scene_base(slug: &str) -> State {
    let mut s = State::from_core(fixture_core(slug), true);
    // `AETHER_CHROME=path/to/colors.toml` dresses a scene's chrome in that theme, to check how the
    // studio looks under different Omarchy themes headlessly.
    if let Some(chrome) = std::env::var_os("AETHER_CHROME").and_then(|p| crate::watch::chrome_from_file(std::path::Path::new(&p))) {
        s.set_chrome(chrome);
    }
    s.themes = fixture_summaries(slug);
    fallback_override_keys(&mut s);
    let wall = s.snap.active_wallpaper.clone();
    crate::images::ensure_wallpaper(&mut s, &wall);
    crate::images::ensure_thumbs(&mut s);
    crate::images::ensure_theme_thumbs(&mut s);
    actions::refresh(&mut s, How::Snap);
    s
}

pub fn scene_state() -> State {
    scene_base("heavy-cream")
}

pub fn empty_state() -> State {
    scene_state()
}

fn restore_meta(s: &mut State) {
    let meta = s.editor.lock().session_meta().clone();
    if let Some(g) = &meta.active_group {
        s.ui.group = Group::from_id(g);
    }
    if let Some(k) = meta.selected_key.as_deref().and_then(crate::bus::canonical) {
        s.ui.target = Target::Key(k);
    }
    s.ui.picker = Picker::from_id(meta.picker.as_deref().unwrap_or(""));
    s.ui.plane = if meta.plane.as_deref() == Some("tint") { Plane::Tint } else { Plane::Tone };
    s.ui.tool = Tool::from_id(meta.instrument.as_deref().unwrap_or("shift"));
    if s.ui.tool == Tool::Wallpaper {
        crate::images::ensure_styles(s);
    }
    if let Some(c) = meta.compare {
        s.ui.compare = c;
    }
    s.ui.show_all = meta.show_all_themes;
    s.ui.zoom = meta.zoom.unwrap_or(1.0).clamp(0.8, 1.5);
}

pub fn load_themes(s: &mut State) {
    s.themes = list_theme_summaries().unwrap_or_default();
    let core = s.editor.lock();
    let drafts = s.themes.iter().filter(|t| core.session_store().has_draft(&t.path)).map(|t| t.path.clone()).collect();
    drop(core);
    s.drafts = drafts;
}

pub fn live_state(theme: Option<&str>, support: SupportStatus, handle: AppHandle<State>) -> State {
    let mut core = EditorCore::new();
    let opened = core.open_initial_theme(theme);
    let mut s = State::from_core(core, false);
    s.handle = Some(handle);
    if let Some((chrome, _)) = crate::watch::omarchy_chrome() {
        s.set_chrome(chrome);
    }
    if !support.supported() {
        s.unsupported = Some(support);
    }
    if let Err(err) = opened {
        s.ui.toast = Some((err.to_string(), 5.0));
    }
    restore_meta(&mut s);
    load_themes(&mut s);
    for app in list_override_apps() {
        s.override_keys.insert(app.id, (app.file, app.keys));
    }
    let wall = s.snap.active_wallpaper.clone();
    crate::images::ensure_wallpaper(&mut s, &wall);
    actions::refresh(&mut s, How::Snap);
    s
}
