use rune::{Cursor, El, Tx, el, row, text};
use rune_kit::{Kit, RollingText};

use crate::{
    actions,
    assets::*,
    motion,
    state::{Overlay, Persist, State},
    tokens::{self, R_WELL, shadows},
    widgets::{ElExt, SegLabel, dna, dot, ic, icon_button, label, rim, segmented, switch},
};

use super::V;

pub fn view(v: &V, k: &Kit, _layer: &mut Vec<El>) -> El {
    let f = &v.f;
    let st = &v.st;
    let s = v.s;
    let control = f.control_h();
    let editable = !s.read_only();
    row()
        .key("bar")
        .h(f.bar_h)
        .w_full()
        .px(12.0)
        .gap(8.0)
        .items_center()
        .child(capsule(v))
        .child(segmented(
            "bar/mode",
            &[SegLabel::Icon(&ICON_MOON, "Dark"), SegLabel::Icon(&ICON_SUN, "Light")],
            usize::from(s.snap.mode == "light"),
            [68.0, control],
            st,
            |s: &mut State, i, tx: &mut Tx| actions::set_mode(s, tx, if i == 0 { "dark" } else { "light" }),
        )
        .help("Theme mode: whether this theme is dark or light (mode in colors.toml)"))
        .child(state_pill(v, k))
        .child(el().grow(1.0).h_full().window_drag())
        .child(icon_button("bar/undo", &ICON_UNDO, control, st, s.snap.can_undo, |s: &mut State, tx: &mut Tx| {
            actions::undo(s, tx)
        }).help("Undo"))
        .child(icon_button("bar/redo", &ICON_REDO, control, st, s.snap.can_redo, |s: &mut State, tx: &mut Tx| {
            actions::redo(s, tx)
        }).help("Redo"))
        .child(live(v))
        .child(beacon(v))
        .child(save_button(v, editable))
        .child(apply_button(v, editable))
}

fn capsule(v: &V) -> El {
    let st = &v.st;
    let s = v.s;
    let name = if s.snap.theme_name.is_empty() { "Open a theme".to_owned() } else { s.snap.theme_name.clone() };
    let open = s.ui.open == Some(Overlay::Themes);
    let c = row()
        .key("bar/theme")
        .h(36.0)
        .max_w(360.0)
        .pl(8.0)
        .pr(12.0)
        .gap(10.0)
        .items_center()
        .radius(18.0)
        .fill(if open { st.card_hover } else { st.card })
        .hover_fill(st.card_hover)
        .cursor(Cursor::Pointer)
        .role("button")
        .label("Switch theme")
        .focusable(true)
        .child(dna::dna(dna::Dna::Live(&s.bus), 44.0, 20.0, 6.0))
        .child(text(name).font(tokens::DISPLAY).color(st.ink).truncate().shrink())
        .child(ic(&ICON_CHEVRON_DOWN, 14.0, st.ink_3))
        .on_press_tx(|s: &mut State, tx: &mut Tx| {
            tx.motion(motion::SETTLE);
            actions::toggle_overlay(s, Overlay::Themes);
        });
    shadows(rim(c, st), st.sh_card()).shrink()
}

fn state_pill(v: &V, k: &Kit) -> El {
    let st = &v.st;
    let s = v.s;
    let count = s.draft_count();
    let base = row().key("bar/state").h(28.0).px(10.0).gap(6.0).items_center().radius(14.0);
    let chip = |e: El| rim(e.fill(st.card), st).cursor(Cursor::Pointer).hover_fill(st.card_hover);
    let draft = |e: El, alpha: f32| {
        e.child(dot(6.0, st.ink).live_fill(s.bus.key("accent").smooth(motion::COLOR)).opacity(alpha))
            .child(RollingText::new("bar/state/count", count.to_string()).font(tokens::MONO).color(st.ink).build(k))
            .child(label(if count == 1 { "unsaved change" } else { "unsaved changes" }, tokens::LABEL, st.ink_2))
            .child(ic(&ICON_CHEVRON_DOWN, 12.0, st.ink_3))
    };
    let open_draft = |s: &mut State, tx: &mut Tx| {
        tx.motion(motion::SETTLE);
        actions::toggle_overlay(s, Overlay::Draft);
    };
    if s.read_only() {
        return base
            .cursor(Cursor::Pointer)
            .hover_fill(st.card)
            .role("button")
            .label("Read-only")
            .child(ic(&ICON_LOCK, 14.0, st.ink_3))
            .child(label("Read-only", tokens::LABEL, st.ink_3))
            .on_press_tx(open_draft);
    }
    match &s.ui.persist {
        Persist::Failed(err) => chip(base)
            .help(err.clone())
            .child(dot(6.0, st.fail))
            .child(label("Save failed", tokens::LABEL, st.ink))
            .on_press_tx(open_draft),
        Persist::DiskChanged => chip(base)
            .child(dot(6.0, st.warn))
            .child(label("Disk changed", tokens::LABEL, st.ink))
            .on_press_tx(open_draft),
        Persist::Restored { .. } => chip(base)
            .child(ic(&ICON_RESTORE, 14.0, st.ink_2))
            .child(label("Restored", tokens::LABEL, st.ink))
            .on_press_tx(open_draft),
        Persist::Saving => draft(chip(base), 0.5),
        Persist::Idle if count == 0 => base
            .help("No unsaved changes")
            .child(ic(&ICON_CHECK, 14.0, st.ink_3))
            .child(label("Saved", tokens::LABEL, st.ink_3)),
        Persist::Idle => draft(chip(base), 1.0).role("button").label("Draft changes").on_press_tx(open_draft),
    }
}

fn live(v: &V) -> El {
    let st = &v.st;
    let s = v.s;
    let tally = if s.ui.live {
        dot(6.0, st.ink).live_fill(s.bus.key("accent").smooth(motion::COLOR))
    } else {
        dot(6.0, st.ink_off)
    };
    row()
        .key("bar/live")
        .gap(8.0)
        .items_center()
        .px(4.0)
        .help("Apply changes to the desktop as you edit")
        .child(tally)
        .child(label("Live", tokens::LABEL, st.ink_2))
        .child(switch("bar/live/switch", s.ui.live, st, |s: &mut State, tx: &mut Tx| {
            tx.motion(motion::SNAP);
            actions::toggle_live(s, tx)
        }).label("Live preview"))
}

fn beacon(v: &V) -> El {
    let st = &v.st;
    let active = v.s.ui.agent_until > 0.0;
    let core = if active {
        dot(8.0, st.ink)
    } else {
        el().size(8.0, 8.0).radius(4.0).border(1.5, st.ink_3)
    };
    row()
        .key("bar/agent")
        .h(28.0)
        .px(4.0)
        .gap(6.0)
        .items_center()
        .help(if active { "An agent is editing through the aether CLI" } else { "No agent is editing" })
        .child(core.motion(motion::SETTLE))
        .child(label("Agent", tokens::LABEL, if active { st.ink_2 } else { st.ink_3 }))
}

fn save_button(v: &V, enabled: bool) -> El {
    let st = &v.st;
    let h = v.f.control_h();
    let ink = if enabled { st.ink } else { st.ink_off };
    let b = row()
        .key("bar/save")
        .h(h)
        .px(14.0)
        .items_center()
        .radius(R_WELL)
        .continuous_corners()
        .fill(st.card)
        .role("button")
        .help("Save  Ctrl+S")
        .child(label("Save", tokens::BODY, ink));
    let b = rim(b, st);
    if enabled {
        shadows(b, st.sh_swatch())
            .hover_fill(st.card_hover)
            .press_scale(0.97)
            .cursor(Cursor::Pointer)
            .focusable(true)
            .on_press_tx(|s: &mut State, tx: &mut Tx| actions::save(s, tx, false))
    } else {
        b.disabled(true)
    }
}

fn apply_button(v: &V, enabled: bool) -> El {
    let st = &v.st;
    let h = v.f.control_h();
    let gem = dot(6.0, st.on_primary)
        .live_fill(v.s.bus.key("accent").smooth(motion::COLOR))
        .outline(1.0, 0.0, st.on_primary.alpha(0.25));
    let b = row()
        .key("bar/apply")
        .h(h)
        .px(14.0)
        .gap(8.0)
        .items_center()
        .radius(R_WELL)
        .continuous_corners()
        .role("button")
        .help("Save and apply  Ctrl+Enter")
        .when(enabled, |b| b.child(gem))
        .child(label("Save & Apply", tokens::BODY_STRONG, if enabled { st.on_primary } else { st.ink_off }));
    if enabled {
        shadows(b.fill(st.primary), st.sh_card())
            .hover_fill(st.primary_hover)
            .press_scale(0.97)
            .cursor(Cursor::Pointer)
            .focusable(true)
            .on_press_tx(|s: &mut State, tx: &mut Tx| actions::save(s, tx, true))
    } else {
        rim(b.fill(st.card), st).disabled(true)
    }
}
