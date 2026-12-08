//! Headless `rune::Runtime` interaction tests against the Heavy Cream scene.

use rune::{Env, Key, KeyEvent, Mods, Runtime};

use crate::{
    build_app,
    layout::{Tier, solve},
    scenes,
    state::{Group, Peek, PeekBy, State, Target, Tool},
};

const DT: f64 = 1.0 / 60.0;
const SIZE: (f32, f32) = (1280.0, 820.0);

fn runtime(size: (f32, f32)) -> Runtime<State> {
    let mut rt = build_app().init(scenes::heavy_cream_state).headless_runtime(size, Env::new(true, 1.0));
    rt.frame(0.0);
    rt.settle_all();
    rt.frame(DT);
    rt
}

fn settle(rt: &mut Runtime<State>) {
    rt.settle_all();
    rt.frame(DT);
}

fn command(c: char, shift: bool) -> KeyEvent {
    KeyEvent { key: Key::Command(c), mods: Mods { shift, cmd: true, ctrl: true, ..Mods::default() } }
}

fn space() -> KeyEvent {
    KeyEvent { key: Key::Text(" ".into()), mods: Mods::default() }
}

fn rect(rt: &Runtime<State>, key: &str) -> [f32; 4] {
    rt.elements()
        .into_iter()
        .find(|e| e.key.as_deref() == Some(key))
        .unwrap_or_else(|| panic!("no element {key}"))
        .rect
}

#[test]
fn swatch_press_selects_its_key() {
    let mut rt = runtime(SIZE);
    assert_eq!(rt.state.ui.target, Target::Key("accent"));
    rt.click("deck/swatch/red");
    assert_eq!(rt.state.ui.target, Target::Key("red"));
    settle(&mut rt);
    let [x, y, ..] = rect(&rt, "deck/swatch/background");
    rt.pointer_move(x + 8.0, y + 8.0);
    rt.pointer_down(x + 8.0, y + 8.0);
    rt.pointer_up(x + 8.0, y + 8.0);
    rt.frame(DT);
    assert_eq!(rt.state.ui.target, Target::Key("background"));
    assert_eq!(rt.state.ui.mat_surface, "background");
}

#[test]
fn drift_drag_commits_one_shift_then_undoes_and_redoes() {
    let mut rt = runtime(SIZE);
    assert!(rt.state.snap.shifts.is_empty());
    let before = rt.state.snap.colors.clone();
    let (x, y) = rt.find("inst/drift/field").expect("drift field");
    rt.pointer_move(x, y);
    rt.pointer_down(x, y);
    for i in 1..=8 {
        rt.pointer_move(x + 6.0 * i as f32, y - 4.0 * i as f32);
        rt.frame(DT);
    }
    assert!(rt.state.ui.dragging.is_some(), "drag in progress");
    assert!(rt.state.snap.shifts.is_empty(), "drag only previews until release");
    rt.pointer_up(x + 48.0, y - 32.0);
    rt.frame(DT);
    assert!(rt.state.ui.dragging.is_none());
    let shift = rt.state.snap.shifts.get("all").cloned().expect("drift committed on release");
    assert!(!shift.is_zero());
    let after = rt.state.snap.colors.clone();
    assert_ne!(before, after);

    rt.key(command('z', false));
    settle(&mut rt);
    assert!(rt.state.snap.shifts.is_empty(), "one undo removes the whole gesture");
    assert_eq!(rt.state.snap.colors, before);
    assert!(rt.state.snap.can_redo);

    rt.key(command('z', true));
    settle(&mut rt);
    assert_eq!(rt.state.snap.shifts.get("all"), Some(&shift));
    assert_eq!(rt.state.snap.colors, after);
}

#[test]
fn variant_card_selects_and_space_peeks_at_the_previous_one() {
    let mut rt = runtime(SIZE);
    assert_eq!(rt.state.snap.active_variant, "Original");
    let original = rt.state.snap.colors.clone();
    rt.click("rail/card/Butter");
    settle(&mut rt);
    assert_eq!(rt.state.snap.active_variant, "Butter");
    assert_eq!(rt.state.ui.compare, "Original");
    assert_ne!(rt.state.snap.colors, original);

    rt.key(space());
    rt.frame(DT);
    assert_eq!(rt.state.ui.peek, Peek::Showing { name: "Original".into(), by: PeekBy::Space });
    assert_eq!(rt.state.snap.active_variant, "Butter", "peeking never commits");

    rt.key_up(space());
    rt.frame(DT);
    assert_eq!(rt.state.ui.peek, Peek::Idle);
    assert_eq!(rt.state.snap.active_variant, "Butter");
}

#[test]
fn mode_segment_sets_the_theme_mode_not_the_studio() {
    let mut rt = runtime(SIZE);
    let start = rt.state.snap.mode.clone();
    let studio = rt.state.studio().dark;
    let (to, back) = if start == "light" { ("bar/mode/0", "bar/mode/1") } else { ("bar/mode/1", "bar/mode/0") };
    rt.click(to);
    settle(&mut rt);
    assert_ne!(rt.state.snap.mode, start);
    assert_eq!(rt.state.studio().dark, studio);
    rt.click(back);
    settle(&mut rt);
    assert_eq!(rt.state.snap.mode, start);
    assert_eq!(rt.state.studio().dark, studio);
}

#[test]
fn layout_tiers_follow_the_window() {
    assert_eq!(solve(960.0, 660.0).tier, Tier::Compact);
    assert_eq!(solve(1280.0, 739.0).tier, Tier::Compact);
    assert_eq!(solve(1280.0, 820.0).tier, Tier::Regular);
    assert_eq!(solve(1479.0, 820.0).tier, Tier::Regular);
    assert_eq!(solve(1480.0, 860.0).tier, Tier::Wide);

    let mut rt = runtime(SIZE);
    for (size, tier) in [((960.0, 660.0), Tier::Compact), ((1280.0, 820.0), Tier::Regular), ((1600.0, 900.0), Tier::Wide)] {
        rt.set_viewport(size, 1.0);
        settle(&mut rt);
        assert_eq!(rt.state.frame().tier, tier, "{size:?}");
        let f = rt.state.frame();
        let panel = rect(&rt, "inst/panel");
        let well = rect(&rt, "stage/well");
        assert!((panel[2] - f.dock_w).abs() < 1.0, "{size:?}: panel {panel:?} vs {}", f.dock_w);
        assert!(panel[0] + panel[2] <= size.0 + 0.5, "{size:?}: panel overflows {panel:?}");
        if f.three() {
            let color = rect(&rt, "inst/color-panel");
            assert!(panel[0] + panel[2] <= well[0], "{size:?}: tools {panel:?} overlaps well {well:?}");
            assert!(well[0] + well[2] <= color[0], "{size:?}: well {well:?} overlaps color {color:?}");
            assert!(color[0] + color[2] <= size.0 + 0.5, "{size:?}: color overflows {color:?}");
        } else {
            assert!(well[0] + well[2] <= panel[0], "{size:?}: well {well:?} overlaps panel {panel:?}");
        }
        assert!(well[1] + well[3] <= size.1 + 0.5, "{size:?}: well overflows {well:?}");
    }
}

#[test]
fn app_tabs_put_one_app_on_stage() {
    let mut rt = runtime(SIZE);
    assert_eq!(rt.state.ui.stage_app, None);
    rt.click("stage/tab/btop");
    settle(&mut rt);
    assert_eq!(rt.state.ui.stage_app, Some("btop"));
    rect(&rt, "stage/app/btop");
    rt.click("stage/tab/overall");
    settle(&mut rt);
    assert_eq!(rt.state.ui.stage_app, None);
}

#[test]
fn only_this_app_sends_deck_edits_to_the_app() {
    let mut rt = runtime(SIZE);
    rt.click("stage/tab/alacritty");
    settle(&mut rt);
    rt.click("deck/swatch/background");
    settle(&mut rt);
    assert_eq!(rt.state.ui.target, Target::Key("background"));
    rt.click("deck/app-only/switch");
    settle(&mut rt);
    assert_eq!(rt.state.deck_app(), Some("alacritty"));
    assert_eq!(rt.state.ui.target, Target::Override { app: "alacritty".into(), key: "background".into() });
    rt.click("deck/app-only/switch");
    settle(&mut rt);
    assert_eq!(rt.state.ui.target, Target::Key("background"));
}

#[test]
fn shift_with_only_this_app_writes_app_colors_not_theme_shifts() {
    let mut rt = runtime(SIZE);
    rt.click("stage/tab/alacritty");
    settle(&mut rt);
    rt.click("deck/app-only/switch");
    settle(&mut rt);
    let theme = rt.state.snap.colors.clone();
    let (x, y) = rt.find("inst/drift/field").expect("drift field");
    rt.pointer_move(x, y);
    rt.pointer_down(x, y);
    for i in 1..=8 {
        rt.pointer_move(x + 6.0 * i as f32, y - 4.0 * i as f32);
        rt.frame(DT);
    }
    rt.pointer_up(x + 48.0, y - 32.0);
    settle(&mut rt);
    assert!(rt.state.snap.shifts.is_empty(), "theme shifts untouched");
    assert_eq!(rt.state.snap.colors, theme, "theme colors untouched");
    let overrides = rt.state.snap.app_overrides.get("alacritty").cloned().unwrap_or_default();
    assert!(!overrides.is_empty(), "the shift landed in Alacritty's own colors");
    assert!(!rt.state.shift(crate::state::Group::All).is_zero(), "the pad keeps the app's shift");

    rt.click("inst/reset");
    settle(&mut rt);
    assert!(rt.state.snap.app_overrides.get("alacritty").is_none_or(|o| o.is_empty()));
}

#[test]
fn unsupported_omarchy_replaces_the_studio_with_one_card() {
    let mut rt = runtime(SIZE);
    rt.state.unsupported = Some(aether_core::omarchy::SupportStatus {
        state: aether_core::omarchy::SupportState::Old,
        output: "4.3.2".into(),
        lines: Vec::new(),
    });
    settle(&mut rt);
    let card = rect(&rt, "unsupported");
    assert_eq!(card[2], 420.0);
    assert!((card[0] + card[2] / 2.0 - SIZE.0 / 2.0).abs() < 1.0, "centred: {card:?}");
    assert!(rt.find("bar").is_none() && rt.find("inst/panel").is_none());
}

#[test]
fn tools_stay_apart_in_three_columns() {
    let mut rt = runtime(SIZE);
    assert!(rt.state.frame().three());
    rt.click("deck/swatch/red");
    settle(&mut rt);
    assert_eq!(rt.state.ui.tool, Tool::Shift, "selecting a swatch leaves the Shift dock alone");
    assert!(rt.find("inst/drift/field").is_some() && rt.find("inst/color-panel").is_some());
    rt.click("deck/heading/surfaces");
    settle(&mut rt);
    assert_eq!(rt.state.ui.group, Group::Surfaces);
    assert!(rt.find("deck/bracket").is_some());
    rt.click("stage/hud/open");
    settle(&mut rt);
    assert_eq!(rt.state.ui.tool, Tool::Wallpaper);
    assert!(rt.find("inst/wallpaper").is_some() && rt.find("deck/bracket").is_none());
}

#[test]
fn one_dock_flips_to_color_on_a_swatch() {
    let mut rt = runtime((960.0, 660.0));
    assert!(!rt.state.frame().three());
    rt.click("deck/swatch/red");
    settle(&mut rt);
    assert_eq!(rt.state.ui.tool, Tool::Color);
    assert!(rt.find("inst/color").is_some() && rt.find("inst/drift/field").is_none());
    rt.click("deck/heading/ansi");
    settle(&mut rt);
    assert_eq!((rt.state.ui.tool, rt.state.ui.group), (Tool::Shift, Group::Ansi));
}
