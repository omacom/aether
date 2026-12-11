//! Headless scenes (DESIGN_SPEC §9). Every scene starts from an embedded fixture with an
//! in-memory core: no home-dir reads, no IPC, no worker waits.

use aether_core::{
    EditorCore, Variant, VariantSource,
    color::{ALL_CANONICAL_KEYS, Colors, GroupShift, LockedKeys, shift_keys},
};

use crate::{
    actions,
    boot::{fixture_core, scene_base},
    bus::How,
    images,
    state::{Group, Overlay, Picker, Plane, State, Target, Tool},
};

pub fn empty_state() -> State {
    crate::boot::empty_state()
}

#[allow(clippy::type_complexity)]
pub const SCENES: &[(&str, fn(&mut State))] = &[
    ("heavy-cream", heavy_cream),
    ("infrared-snooze", infrared_snooze),
    ("bloom-protocol", bloom_protocol),
    ("color-inspector", color_inspector),
    ("wallpaper-tray", wallpaper_tray),
    ("draft-popover", draft_popover),
    ("app-overrides", app_overrides),
    ("btop", btop),
    ("compact", heavy_cream),
    ("audit-popover", audit_popover),
    ("theme-switcher", theme_switcher),
    ("keymap", keymap),
    ("tall", heavy_cream),
    ("unsupported", unsupported),
];

fn edit(s: &mut State, f: impl FnOnce(&mut EditorCore)) {
    f(&mut s.editor.lock());
    actions::refresh(s, How::Snap);
}

fn variant(name: &str, description: &str, mode: &str, colors: Colors, source: VariantSource) -> Variant {
    Variant { name: name.into(), description: description.into(), mode: mode.into(), colors, source }
}

fn style(s: &mut State, id: &str) -> Option<Colors> {
    images::ensure_styles(s);
    s.styles.styles.iter().find(|(name, _)| name == id).map(|(_, c)| c.clone())
}

pub fn heavy_cream_state() -> State {
    let mut s = scene_base("heavy-cream");
    let base = s.snap.colors.clone();
    let mode = s.snap.mode.clone();
    let butter = shift_keys(
        &base,
        &ALL_CANONICAL_KEYS,
        &GroupShift { hue_shift: 10.0, chroma_scale: 0.35, ..Default::default() },
        &LockedKeys::new(),
    );
    let sunset = style(&mut s, "sunset").unwrap_or_else(|| butter.clone());
    let variants = vec![
        variant("Butter", "Warmer, richer cream from the agent", &mode, butter, VariantSource::Agent),
        variant("Pin 1", "Pinned from the editor", &mode, base, VariantSource::Pin),
        variant("Sunset", "Sunset palette from the wallpaper", &mode, sunset, VariantSource::Wallpaper),
    ];
    edit(&mut s, |c| {
        let _ = c.push_variants(variants, "Original", false);
    });
    s.ui.target = Target::Key("accent");
    s.ui.tool = Tool::Shift;
    s.ui.group = Group::All;
    actions::refresh(&mut s, How::Snap);
    s
}

fn heavy_cream(s: &mut State) {
    *s = heavy_cream_state();
}

/// Infrared Snooze with seven drafted items: the four surfaces lifted by the Surfaces shift,
/// plus three hand edits.
fn infrared_draft() -> State {
    let mut s = scene_base("infrared-snooze");
    edit(&mut s, |c| {
        let shift = GroupShift { lightness: 0.04, chroma_scale: 0.12, ..Default::default() };
        let _ = c.update_shift("surfaces", shift, None);
        let _ = c.set_color("accent", "#ff7a45");
        let _ = c.set_color("cursor", "#ffb08a");
        let _ = c.set_color("selection", "#4a2a22");
    });
    s.ui.group = Group::Surfaces;
    s.ui.plane = Plane::Tone;
    s.ui.tool = Tool::Shift;
    s.ui.target = Target::Key("background");
    s.ui.mat_surface = "background";
    s.ui.live = true;
    actions::refresh(&mut s, How::Snap);
    s
}

fn infrared_snooze(s: &mut State) {
    *s = infrared_draft();
}

fn draft_popover(s: &mut State) {
    *s = infrared_draft();
    s.ui.open = Some(Overlay::Draft);
}

fn bloom_state() -> State {
    let mut s = scene_base("bloom-protocol");
    let failing = s.snap.audit.failing_contrast.iter().any(|c| c.key == "muted");
    edit(&mut s, |c| {
        if !failing {
            let bg = c.snapshot().colors.get("background").cloned().unwrap_or_default();
            let muted = crate::color_math::mix_hex(&bg, c.snapshot().colors.get("muted").map(String::as_str).unwrap_or("#808080"), 0.45);
            let _ = c.set_color("muted", &muted);
        }
        let _ = c.toggle_locked("yellow");
    });
    s.ui.target = Target::Key("magenta");
    s.ui.tool = Tool::Color;
    actions::refresh(&mut s, How::Snap);
    s
}

fn bloom_protocol(s: &mut State) {
    *s = bloom_state();
}

fn audit_popover(s: &mut State) {
    let mut b = bloom_state();
    if b.snap.audit.close_pairs.is_empty() {
        edit(&mut b, |c| {
            let blue = c.snapshot().colors.get("blue").cloned().unwrap_or_default();
            let near = crate::color_math::mix_hex(&blue, "#808080", 0.06);
            let _ = c.set_color("bright_blue", &near);
        });
    }
    b.ui.open = Some(Overlay::Audit);
    *s = b;
}

fn color_inspector(s: &mut State) {
    let mut st = scene_base("infrared-snooze");
    edit(&mut st, |c| {
        for hex in ["#ff7a45", "#e0533a", "#ffd2a8", "#8a4b3c", "#c98a6b"] {
            c.add_recent_color(hex);
        }
        let _ = c.set_color("muted", "#94706a");
    });
    st.ui.tool = Tool::Color;
    st.ui.picker = Picker::Spectrum;
    st.ui.target = Target::Key("muted");
    actions::refresh(&mut st, How::Snap);
    *s = st;
}

fn wallpaper_tray(s: &mut State) {
    let mut b = scene_base("bloom-protocol");
    b.ui.tool = Tool::Wallpaper;
    images::ensure_styles(&mut b);
    actions::refresh(&mut b, How::Snap);
    *s = b;
}

fn app_overrides(s: &mut State) {
    let core = {
        let mut theme = aether_core::omarchy::editor_theme_from_toml(
            crate::boot::fixture_name("heavy-cream"),
            crate::images::FIXTURES[0].1,
        );
        let base = fixture_core("heavy-cream").disk().clone();
        theme.dir = base.dir;
        theme.colors_path = base.colors_path;
        theme.wallpapers = base.wallpapers;
        theme.active_wallpaper = base.active_wallpaper;
        theme.hand_written_apps = vec!["ghostty".into()];
        theme.app_overrides.insert(
            "alacritty".into(),
            Colors::from([("background".into(), "#fff4dc".into()), ("cursor".into(), "#c26a1b".into())]),
        );
        EditorCore::in_memory(theme)
    };
    let mut st = State::from_core(core, true);
    st.themes = crate::boot::fixture_summaries("heavy-cream");
    let fresh = scene_base("heavy-cream");
    st.override_keys = fresh.override_keys;
    st.images = fresh.images;
    st.ui.stage_app = Some("alacritty");
    st.ui.app_only = true;
    st.ui.target = Target::Override { app: "alacritty".into(), key: "background".into() };
    st.ui.tool = Tool::Color;
    actions::refresh(&mut st, How::Snap);
    *s = st;
}

/// Btop alone on stage, dressed the way Omarchy's `btop.theme` template dresses it.
fn btop(s: &mut State) {
    *s = heavy_cream_state();
    s.ui.stage_app = Some("btop");
}

fn theme_switcher(s: &mut State) {
    *s = heavy_cream_state();
    s.ui.open = Some(Overlay::Themes);
}

fn keymap(s: &mut State) {
    *s = heavy_cream_state();
    s.ui.open = Some(Overlay::Keymap);
}

fn unsupported(s: &mut State) {
    *s = heavy_cream_state();
    s.unsupported = Some(aether_core::omarchy::SupportStatus {
        state: aether_core::omarchy::SupportState::Old,
        output: "4.3.2".into(),
        lines: Vec::new(),
    });
}
