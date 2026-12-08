use aether_core::VariantSource;
use rune::{Color, Cursor, Drag, El, Phase, PointerPress, PopupItem, PopupMenu, Tx, el, row, text};

use crate::{
    actions,
    assets::*,
    color_math::mean_delta_e,
    motion,
    state::{Peek, State},
    tokens::{self, R_CARD, R_THUMB, shadows},
    widgets::{dna, ic, rim},
};

use super::V;

fn glyph(source: VariantSource) -> &'static rune::Icon {
    match source {
        VariantSource::Original => &ICON_FILE,
        VariantSource::Agent => &ICON_SPARKLES,
        VariantSource::Pin => &ICON_PIN,
        VariantSource::Wallpaper => &ICON_IMAGE,
    }
}

fn card_drag(name: String) -> impl Fn(&mut State, &mut Drag, &mut Tx) {
    move |s: &mut State, d: &mut Drag, tx: &mut Tx| match d.phase {
        Phase::Down => actions::arm_peek(s, tx, &name),
        Phase::Move => {}
        Phase::Up => {
            if d.escaped() || d.cancelled() {
                actions::peek_end(s, tx);
            } else {
                actions::release_card(s, tx, &name);
            }
        }
    }
}

fn card_menu(name: String, p: PointerPress, tx: &mut Tx) {
    let original = name == "Original";
    let menu = PopupMenu::new()
        .item(PopupItem::new("select", "Select"))
        .item(PopupItem::new("compare", "Compare with this"))
        .separator()
        .item(PopupItem::new("delete", "Delete").enabled(!original));
    tx.popup_menu(menu, p, move |s: &mut State, picked, tx| match picked {
        Some("select") => actions::select_variant(s, tx, &name),
        Some("compare") => actions::set_compare(s, &name),
        Some("delete") => actions::delete_variant(s, tx, &name),
        _ => {}
    });
}

fn card(v: &V, i: usize) -> El {
    let s = v.s;
    let st = &v.st;
    let var = &s.snap.variants[i];
    let compact = v.f.compact();
    let (w, h, bar_h) = if compact { (128.0, 40.0, 14.0) } else { (148.0, 52.0, 20.0) };
    let active = var.name == s.ui.anchor_variant;
    let compare = var.name == s.ui.compare && !active;
    let peeking = matches!(&s.ui.peek, Peek::Showing { name, .. } if *name == var.name);
    let bar = if active {
        dna::dna(dna::Dna::Live(&s.bus), w, bar_h, 0.0)
    } else {
        dna::dna(dna::Dna::Static(&var.colors), w, bar_h, 0.0)
    };
    let de = mean_delta_e(&var.colors, &s.snap.colors);
    let mut foot = row()
        .h(h - bar_h)
        .w(w)
        .px(if compact { 6.0 } else { 8.0 })
        .gap(6.0)
        .items_center()
        .child(ic(glyph(var.source), 12.0, st.ink_3))
        .child(text(var.name.clone()).font(tokens::LABEL).color(st.ink).truncate().shrink().grow(1.0));
    if de >= 0.05 {
        foot = foot.child(
            rune_kit::RollingText::new(format!("rail/de/{}", var.name), format!("{de:.1}"))
                .font(tokens::MONO_S)
                .color(st.ink_3)
                .build(s.kit()),
        );
    }
    let body = el()
        .size(w, h)
        .radius(R_CARD)
        .continuous_corners()
        .clip_rounded(R_CARD)
        .fill(st.card)
        .child(rune::col().child(bar).child(foot));
    let name = var.name.clone();
    let mut c = shadows(rim(body, st), st.sh_card())
        .key(format!("rail/card/{}", var.name))
        .hover_group()
        .role("button")
        .label(var.name.clone())
        .help(if var.description.is_empty() { var.name.clone() } else { var.description.clone() })
        .cursor(Cursor::Pointer)
        .focusable(true)
        .press_scale(0.98)
        .on_drag(card_drag(name.clone()))
        .on_secondary_press({
            let name = name.clone();
            move |_: &mut State, p: PointerPress, tx: &mut Tx| card_menu(name.clone(), p, tx)
        });
    if active {
        c = c.child(
            el().key("rail/active")
                .pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0))
                .radius(R_CARD)
                .continuous_corners()
                .border(2.0, st.ring_a)
                .outline(1.0, 0.0, st.ring_b)
                .matched("rail/active")
                .matched_in_place()
                .matched_motion(motion::SETTLE)
                .hover_passes_below(),
        );
    }
    if peeking {
        c = c.outline(1.0, 2.0, st.ring_a).border_dash(4.0, 3.0);
    }
    if compare {
        c = c.child(
            el().size(14.0, 14.0)
                .pin(None, Some(4.0), Some(4.0), None)
                .radius(R_THUMB)
                .fill(st.card)
                .center()
                .help("Compare (hold Space)")
                .child(text("B").font(tokens::MONO_S).color(st.ink)),
        );
    }
    if var.name != "Original" {
        let n = var.name.clone();
        c = c.child(
            el().key(format!("rail/card/{}/x", var.name))
                .size(16.0, 16.0)
                .pin(Some(4.0), Some(4.0), None, None)
                .radius(8.0)
                .fill(st.card)
                .center()
                .group_opacity(0.0, 1.0)
                .help("Delete")
                .cursor(Cursor::Pointer)
                .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::delete_variant(s, tx, &n))
                .child(ic(&ICON_CLOSE, 10.0, st.ink_2)),
        );
    }
    if s.ui.arrivals.iter().any(|(n, _)| *n == var.name) {
        c = c.transition(rune::Transition::scale(0.6)).motion(motion::POP);
    }
    c
}

pub fn view(v: &V) -> El {
    let st = &v.st;
    let f = &v.f;
    let compact = f.compact();
    let (pw, ph) = if compact { (40.0, 40.0) } else { (44.0, 52.0) };
    let pin = el()
        .key("rail/pin")
        .size(pw, ph)
        .radius(R_CARD)
        .continuous_corners()
        .border(1.0, st.ink_3)
        .border_dash(4.0, 3.0)
        .center()
        .help("Pin current palette")
        .role("button")
        .label("Pin current palette")
        .cursor(Cursor::Pointer)
        .focusable(true)
        .hover_fill(st.card)
        .press_scale(0.96)
        .on_press_tx(|s: &mut State, tx: &mut Tx| actions::pin_variant(s, tx))
        .child(ic(&ICON_PIN, 16.0, st.ink_2));
    let mut cards = row().gap(8.0).h(f.rail_h).items_center().px(4.0);
    for i in 0..v.s.snap.variants.len() {
        cards = cards.child(card(v, i));
    }
    cards = cards.child(pin);
    row()
        .key("rail")
        .w(f.main_w)
        .h(f.rail_h)
        .clip_fade(16.0, 0.0, 16.0, 0.0)
        .child(cards.scroll_x().w_full())
        .fill(Color::TRANSPARENT)
}
