use rune::{Color, El, Tx, col, el, row};
use rune_kit::{Keybind, Kit};

use crate::{
    motion,
    state::{Overlay, State},
    tokens::{self, R_PANEL, shadows},
    widgets::{hairline, label, rim, section_title},
};

use super::V;

type Entry = (&'static str, &'static [&'static str]);

const GENERAL: &[Entry] = &[
    ("Undo", &["Ctrl", "Z"]),
    ("Redo", &["Ctrl", "Shift", "Z"]),
    ("Save", &["Ctrl", "S"]),
    ("Save & Apply", &["Ctrl", "Enter"]),
    ("Revert to disk", &["Ctrl", "Shift", "R"]),
    ("Themes", &["Ctrl", "O"]),
    ("Toggle Live", &["Ctrl", "L"]),
    ("Zoom", &["Ctrl", "+/−"]),
    ("Keymap", &["?"]),
];

const CANVAS: &[Entry] = &[
    ("Peek at B", &["Space"]),
    ("Prev / next wall", &["[", "]"]),
    ("Copy hex", &["Ctrl", "C"]),
    ("Copy a swatch", &["Ctrl", "Click"]),
    ("Lock a swatch", &["Dbl-click"]),
];

const INSTRUMENTS: &[Entry] = &[
    ("Shift", &["D"]),
    ("From wallpaper", &["W"]),
    ("Edit color", &["C"]),
    ("Lock selected", &["L"]),
    ("Audit", &["A"]),
    ("Nudge", &["←↑→↓"]),
    ("Fine drag", &["Alt", "Drag"]),
    ("Axis lock", &["Shift", "Drag"]),
    ("Reset slider", &["Dbl-click"]),
    ("Cancel drag", &["Esc"]),
];

fn column(v: &V, k: &Kit, title: &'static str, entries: &[Entry], w: f32) -> El {
    let st = &v.st;
    let mut c = col().w(w).gap(0.0).child(section_title(title, st).mb(6.0));
    for (action, keys) in entries {
        c = c.child(
            row()
                .h(26.0)
                .w(w)
                .gap(8.0)
                .items_center()
                .child(label(*action, tokens::BODY, st.ink_2).grow(1.0).w(0.0).truncate())
                .child(Keybind::new(keys).keep_case().build(k)),
        );
    }
    c
}

pub fn build(v: &V, k: &Kit, layer: &mut Vec<El>) {
    if v.s.ui.open != Some(Overlay::Keymap) {
        return;
    }
    let st = &v.st;
    let card_w = 720.0;
    let col_w = (card_w - 48.0 - 2.0 * 24.0) / 3.0;
    let close = |s: &mut State, tx: &mut Tx| {
        tx.motion(motion::SNAP);
        s.ui.open = None;
    };
    let scrim = el()
        .key("pop/keymap/scrim")
        .pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0))
        .fill(Color::BLACK.alpha(0.35))
        .on_press_tx(close);
    let card = col()
        .key("pop/keymap")
        .w(card_w)
        .padding(24.0)
        .gap(14.0)
        .fill(st.panel)
        .radius(R_PANEL)
        .continuous_corners()
        .role("dialog")
        .label("Keyboard shortcuts")
        .on_press_tx(|_: &mut State, _: &mut Tx| {})
        .child(
            row()
                .w_full()
                .items_center()
                .justify_between()
                .child(label("Keyboard", tokens::TITLE, st.ink))
                .child(label("Esc to close", tokens::CAPTION, st.ink_3)),
        )
        .child(hairline(st))
        .child(
            row()
                .gap(24.0)
                .child(column(v, k, "General", GENERAL, col_w))
                .child(column(v, k, "Canvas", CANVAS, col_w))
                .child(column(v, k, "Instruments", INSTRUMENTS, col_w)),
        )
        .transition(rune::Transition::scale(0.96))
        .motion(motion::SETTLE);
    let card = shadows(rim(card, st), st.sh_pop());
    layer.push(scrim.center().child(card));
}
