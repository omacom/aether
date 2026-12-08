use std::time::Duration;

use rune::{Cursor, El, PointerPress, PopupItem, PopupMenu, Tx, el};

use crate::{
    actions,
    bus::canonical,
    motion,
    palette_meta::key_label,
    state::{State, Target},
    tokens::{R_THUMB, Studio, shadows},
    widgets::ic,
};

pub struct SwatchCx<'a> {
    pub s: &'a State,
    pub st: &'a Studio,
}

impl SwatchCx<'_> {
    pub fn selected(&self, key: &str) -> bool {
        match (&self.s.ui.target, self.s.deck_app()) {
            (Target::Override { app, key: k }, Some(a)) => app == a && k == key,
            (Target::Key(k), None) => *k == key,
            _ => false,
        }
    }

    /// The deck shows the deck app's own colors when there is one.
    pub fn fill(&self, key: &str) -> &rune::Live<rune::Color> {
        if self.s.deck_app().is_some() { self.s.bus.app_key(key) } else { self.s.bus.key(key) }
    }

    pub fn hex(&self, key: &str) -> &rune::LiveText {
        if self.s.deck_app().is_some() { self.s.bus.app_hex(key) } else { self.s.bus.hex(key) }
    }

    pub fn ink(&self, key: &str) -> &rune::Live<rune::Color> {
        if self.s.deck_app().is_some() { self.s.bus.app_ink(key) } else { self.s.bus.ink(key) }
    }

    /// Off-limits in "only this app" mode: a key the app's template never reads.
    pub fn unused(&self, key: &str) -> Option<&'static str> {
        self.s.deck_app().filter(|app| !self.s.app_uses(app, key))
    }

    pub fn lifted(&self, key: &str) -> bool {
        self.s.ui.hover_key == Some(canonical(key).unwrap_or("")) && !self.s.locked(key)
    }

    pub fn low_contrast(&self, key: &str) -> bool {
        self.s.snap.audit.failing_contrast.iter().any(|c| c.key == key)
    }
}

pub fn paint(cx: &SwatchCx, key: &'static str) -> El {
    el().live_fill(cx.fill(key).smooth(motion::COLOR))
}

pub fn frame(cx: &SwatchCx, key: &'static str, e: El, radius: f32) -> El {
    frame_inner(cx, key, e.border(1.0, cx.st.swatch_rim()), radius, true, true)
}

fn frame_inner(cx: &SwatchCx, key: &'static str, mut e: El, radius: f32, ring: bool, solid: bool) -> El {
    let st = cx.st;
    let locked = cx.s.locked(key);
    e = e
        .key(format!("deck/swatch/{key}"))
        .radius(radius)
        .continuous_corners()
        .hover_group_shared(format!("key:{key}"))
        .help(key_label(key))
        .role("button")
        .label(key_label(key))
        .focusable(true)
        .cursor(Cursor::Pointer)
        .press_scale(0.97)
        .hover_delays(Duration::from_millis(0), Duration::from_millis(0))
        .on_hover_change(move |s: &mut State, on: bool, tx: &mut Tx| {
            tx.motion(motion::SNAP);
            actions::hover_key(s, if on { Some(key) } else { None });
        })
        .on_press_tx(move |s: &mut State, tx: &mut Tx| {
            if tx.mods().ctrl {
                actions::copy_hex(s, tx, key);
            } else {
                actions::press_deck_key(s, tx, key);
            }
        })
        .on_double_press_tx(move |s: &mut State, tx: &mut Tx| actions::toggle_lock(s, tx, key))
        .on_secondary_press(move |_: &mut State, p: PointerPress, tx: &mut Tx| swatch_menu(key, p, tx));
    if locked {
        e = shadows(e, st.sh_sunk());
    } else if cx.lifted(key) {
        e = e.offset(0.0, -2.0);
        if solid {
            e = shadows(e, st.sh_lift());
        }
    } else if solid {
        e = shadows(e, st.sh_swatch());
    }
    if cx.low_contrast(key) {
        e = e.child(warn_ring(st, radius));
    }
    if locked {
        e = e.child(lock_chip(st));
    }
    if ring && cx.selected(key) {
        e = e.child(select_ring(st, radius));
    }
    if let Some(app) = cx.unused(key) {
        e = e.opacity(0.3).help(format!("{} doesn't use {}", crate::palette_meta::app_name(app), key_label(key)));
    }
    e
}

pub fn lock_chip(st: &Studio) -> El {
    el().size(16.0, 16.0)
        .pin(None, Some(3.0), Some(3.0), None)
        .radius(R_THUMB)
        .fill(st.card)
        .center()
        .child(ic(&crate::assets::ICON_LOCK, 10.0, st.ink_2))
}

pub fn warn_ring(st: &Studio, radius: f32) -> El {
    el().pin(Some(-3.5), Some(-3.5), Some(-3.5), Some(-3.5))
        .radius(radius + 3.5)
        .continuous_corners()
        .border(1.5, st.warn)
        .border_dash(4.0, 3.0)
        .hover_passes_below()
}

pub fn select_ring(st: &Studio, radius: f32) -> El {
    el().key("deck/select")
        .pin(Some(-3.0), Some(-3.0), Some(-3.0), Some(-3.0))
        .radius(radius + 3.0)
        .continuous_corners()
        .border(2.0, st.ring_a)
        .outline(1.0, 0.0, st.ring_b)
        .matched("deck/select")
        .matched_in_place()
        .matched_motion(motion::SETTLE)
        .hover_passes_below()
        .raise()
}

fn swatch_menu(key: &'static str, p: PointerPress, tx: &mut Tx) {
    let menu = PopupMenu::new()
        .item(PopupItem::new("copy", "Copy hex"))
        .item(PopupItem::new("lock", "Lock or unlock"))
        .item(PopupItem::new("reset", "Reset to disk"));
    tx.popup_menu(menu, p, move |s: &mut State, picked, tx| match picked {
        Some("copy") => actions::copy_hex(s, tx, key),
        Some("lock") => actions::toggle_lock(s, tx, key),
        Some("reset") => {
            if let Some(hex) = s.disk.colors.get(key).cloned() {
                s.ui.target = Target::Key(key);
                actions::set_target_color(s, tx, &hex);
            }
        }
        _ => {}
    });
}
