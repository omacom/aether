use aether_core::color::SURFACE_KEYS;
use rune::{Color, Cursor, El, Tx, canvas, canvas_live, col, el, row, text};
use rune_kit::{Kit, Placement, Popover, RollingText};

use crate::{
    actions,
    assets::*,
    bus::canonical,
    color_math::{fmt_ratio, get, ratio},
    motion,
    palette_meta::key_label,
    state::{Overlay, State},
    sync::{staircase, stairs_size},
    tokens::{self, R_CARD, R_THUMB, shadows},
    widgets::{ElExt, dot, hairline, ic, label, pill_badge, rim, section_title},
};

use super::V;

fn count_vital(v: &V, key: &str, icon: &'static rune::Icon, n: usize, alert: Color, word: &'static str, help: &'static str) -> El {
    let st = &v.st;
    let ink = if n == 0 { st.ink_3 } else { alert };
    let count = RollingText::new(format!("vitals/{key}/n"), n.to_string())
        .font(tokens::MONO)
        .color(if n == 0 { st.ink_3 } else { st.ink })
        .build(v.s.kit());
    col()
        .key(format!("vitals/{key}"))
        .gap(0.0)
        .items_center()
        .help(help)
        .child(row().gap(4.0).items_center().child(ic(icon, 13.0, ink)).child(count))
        .child(label(word, tokens::CAPTION, st.ink_3))
}

fn fg_vital(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let chip = el()
        .key("vitals/fg/chip")
        .size(28.0, 28.0)
        .radius(R_THUMB)
        .continuous_corners()
        .center()
        .border(1.0, st.swatch_rim())
        .live_fill(s.bus.key("background").smooth(motion::COLOR))
        .child(
            text("Aa")
                .font(rune::TextStyle::new(14.0, 600.0).lh(16.0))
                .live_text_color(s.bus.key("foreground").smooth(motion::COLOR)),
        );
    let nums = col()
        .gap(0.0)
        .child(text("00.0").font(rune::TextStyle::new(13.0, 500.0).lh(16.0).family(rune::Family::SystemMono)).color(st.ink).live_text(&s.bus.fg_ratio))
        .child(text("AA-L").font(tokens::CAPTION).live_text_color(&s.bus.fg_grade_ink).live_text(&s.bus.fg_grade));
    row().key("vitals/fg").gap(8.0).items_center().help("Foreground contrast").child(chip).child(nums)
}

fn fix_button(v: &V) -> El {
    let st = &v.st;
    let n = v.s.snap.audit.failing_contrast.len();
    let enabled = n > 0 && !v.s.read_only();
    let mut b = row()
        .key("vitals/fix")
        .h(30.0)
        .px(10.0)
        .gap(6.0)
        .items_center()
        .radius(tokens::R_WELL)
        .continuous_corners()
        .fill(st.card)
        .role("button")
        .label("Fix contrast")
        .help("Raise failing keys to their contrast target")
        .child(label("Fix", tokens::BODY, if enabled { st.ink } else { st.ink_off }));
    if enabled {
        b = b.child(pill_badge(n, st));
    }
    let b = rim(b, st);
    if enabled {
        shadows(b, st.sh_swatch())
            .hover_fill(st.card_hover)
            .press_scale(0.97)
            .cursor(Cursor::Pointer)
            .focusable(true)
            .on_press_tx(|s: &mut State, tx: &mut Tx| actions::fix_contrast(s, tx))
    } else {
        b.disabled(true)
    }
}

pub fn view(v: &V, _layer: &mut Vec<El>) -> El {
    let s = v.s;
    let st = &v.st;
    let a = &s.snap.audit;
    let compact = v.f.compact();
    let [stairs_w, stairs_h] = stairs_size(compact);
    let vitals = row()
        .grow(1.0)
        .w(0.0)
        .h_full()
        .items_center()
        .justify_between()
        .pr(if compact { 8.0 } else { 10.0 })
        .child(fg_vital(v))
        .child(count_vital(v, "contrast", &ICON_CONTRAST, a.failing_contrast.len(), st.fail, "low", "Colors below their contrast target"))
        .child(count_vital(v, "pairs", &ICON_PAIR, a.close_pairs.len(), st.warn, "alike", "Pairs of colors too similar to tell apart"))
        .child(count_vital(v, "bluish", &ICON_DROPLET, a.bluish_keys.len(), st.info, "bluish", "Colors that drift toward blue"))
        .when(v.f.dock_w >= 300.0, |r| r.child(
            col()
                .key("vitals/stairs")
                .gap(1.0)
                .items_center()
                .help("Lightness steps between the four surfaces")
                .child(canvas_live(&s.bus.stairs).size(stairs_w, stairs_h))
                .child(label("surfaces", tokens::CAPTION, st.ink_3)),
        ));
    let open = s.ui.open == Some(Overlay::Audit);
    let strip = row()
        .key("vitals/strip")
        .w_full()
        .h(v.f.vitals_h())
        .pl(10.0)
        .pr(10.0)
        .items_center()
        .radius(R_CARD)
        .continuous_corners()
        .fill(if open { st.card_hover } else { st.card })
        .hover_fill(st.card_hover)
        .cursor(Cursor::Pointer)
        .role("button")
        .label("Audit detail")
        .focusable(true)
        .on_press_tx(|s: &mut State, tx: &mut Tx| {
            tx.motion(motion::SETTLE);
            actions::toggle_overlay(s, Overlay::Audit);
        })
        .child(vitals)
        .child(fix_button(v));
    shadows(rim(strip, st), st.sh_card())
}

fn key_chip(v: &V, key: &str, size: f32) -> El {
    let st = &v.st;
    match canonical(key) {
        Some(k) => el()
            .size(size, size)
            .radius(4.0)
            .border(1.0, st.swatch_rim())
            .live_fill(v.s.bus.key(k).smooth(motion::COLOR)),
        None => el().size(size, size),
    }
}

fn select_row(key: &str, e: El, st: &crate::tokens::Studio) -> El {
    let k = canonical(key);
    e.radius(6.0).hover_fill(st.card_hover).cursor(Cursor::Pointer).on_press_tx(move |s: &mut State, tx: &mut Tx| {
        if let Some(k) = k {
            s.ui.open = None;
            actions::select_key(s, tx, k);
        }
    })
}

fn detail(v: &V, w: f32) -> El {
    let s = v.s;
    let st = &v.st;
    let a = &s.snap.audit;
    let colors = &s.snap.colors;
    let mut body = col().w_full().gap(12.0);
    if a.failing_contrast.is_empty() && a.close_pairs.is_empty() && a.bluish_keys.is_empty() {
        body = body.child(row().gap(8.0).items_center().child(dot(6.0, st.pass)).child(label("No issues", tokens::BODY, st.ink)));
    }
    if !a.failing_contrast.is_empty() {
        let mut sec = col().gap(2.0).child(section_title("Contrast", st));
        for c in &a.failing_contrast {
            let r = row()
                .key(format!("pop/audit/contrast/{}", c.key))
                .h(26.0)
                .px(4.0)
                .gap(8.0)
                .items_center()
                .child(key_chip(v, &c.key, 14.0))
                .child(label(key_label(&c.key), tokens::BODY, st.ink).grow(1.0).truncate())
                .child(label(format!("{} / {:.1}", fmt_ratio(ratio(get(colors, &c.key), get(colors, "background"))), c.threshold), tokens::MONO, st.ink_2));
            sec = sec.child(select_row(&c.key, r, st));
        }
        body = body.child(sec);
    }
    if !a.close_pairs.is_empty() {
        let mut sec = col().gap(2.0).child(section_title("Close pairs", st));
        for p in &a.close_pairs {
            let r = row()
                .key(format!("pop/audit/pair/{}/{}", p.key_a, p.key_b))
                .h(26.0)
                .px(4.0)
                .gap(6.0)
                .items_center()
                .child(key_chip(v, &p.key_a, 14.0))
                .child(key_chip(v, &p.key_b, 14.0))
                .child(label(format!("{} · {}", key_label(&p.key_a), key_label(&p.key_b)), tokens::BODY, st.ink).grow(1.0).w(0.0).truncate())
                .child(label(format!("ΔE {:.1}", p.delta_e), tokens::MONO, st.ink_2));
            sec = sec.child(select_row(&p.key_a, r, st));
        }
        body = body.child(sec);
    }
    if !a.bluish_keys.is_empty() {
        let mut wrap = row().w_full().gap(6.0).flex_wrap();
        for k in &a.bluish_keys {
            let chip = row().h(22.0).px(6.0).gap(6.0).items_center().child(key_chip(v, k, 12.0)).child(label(key_label(k), tokens::CAPTION, st.ink_2));
            wrap = wrap.child(select_row(k, chip, st));
        }
        body = body.child(col().gap(4.0).child(section_title("Bluish", st)).child(wrap));
    }
    let sw = (w - 24.0).min(284.0);
    let stairs = staircase(&s.snap.colors, [sw, 64.0], st.ink_2, st.warn);
    let mut deltas = row().w(sw);
    for step in a.surface_steps.iter().take(SURFACE_KEYS.len() - 1) {
        deltas = deltas.child(label(format!("ΔL {:.2}", step.delta_l), tokens::MONO_S, st.ink_3).grow(1.0).w(0.0).align(rune::Align::Center));
    }
    body = body.child(
        col()
            .gap(6.0)
            .child(section_title("Surface steps", st))
            .child(canvas(stairs).size(sw, 64.0))
            .child(row().w(sw).child(el().w(sw / 8.0)).child(deltas.w(sw * 3.0 / 4.0))),
    );
    col()
        .w(w)
        .child(
            row()
                .h(40.0)
                .px(12.0)
                .items_center()
                .justify_between()
                .child(label("Audit", tokens::TITLE, st.ink))
                .child(label(format!("Foreground {}:1 · {}", fmt_ratio(ratio(get(colors, "foreground"), get(colors, "background"))), a.foreground_grade), tokens::MONO_S, st.ink_3)),
        )
        .child(hairline(st))
        .max_h(420.0)
        .child(
            col()
                .w_full()
                .shrink()
                .min_h(0.0)
                .clip_fade(0.0, 0.0, 0.0, 12.0)
                .child(col().key("pop/audit/body").w_full().shrink().min_h(0.0).scroll(rune::ScrollSpec::default()).padding(12.0).child(body)),
        )
}

pub fn popover(v: &V, k: &Kit, layer: &mut Vec<El>) {
    if v.s.ui.open != Some(Overlay::Audit) {
        return;
    }
    let w = v.f.dock_w - 24.0;
    Popover::new("pop/audit")
        .anchor_key("vitals/strip")
        .placement(Placement::Top)
        .gutter(8.0)
        .padding(0.0)
        .width(w)
        .surface_fill(k.c.surface_raised.alpha(0.94))
        .open(true)
        .on_close_tx(|s: &mut State, tx: &mut Tx| {
            tx.motion(motion::SNAP);
            s.ui.open = None;
        })
        .child(detail(v, w))
        .build_overlay(k, layer);
}
