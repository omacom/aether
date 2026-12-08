use aether_core::color::{Hsv, Oklch, harmony_swatches, hex_to_hsv_with_hue, hex_to_oklch, hsv_to_hex, oklch_to_hex_gamut_safe};
use rune::{Color, Cursor, Drag, El, Phase, Tx, col, el, row, text};
use rune_kit::TextInput;

use crate::{
    actions,
    assets::*,
    color_math::{self as cm, color, get},
    motion,
    palette_meta::{app_name, key_group, key_label},
    state::{DragKind, Picker, State, Target},
    sync::{self, FIELD_C_MAX},
    tokens::{self, R_CARD, R_CHIP, R_SWATCH, R_WELL, shadows},
    widgets::{
        ElExt, SegLabel, app_logo, icon_button, rim, segmented,
        field2d::{CONTOURS, Field, FieldLive, FieldMode, GAMUT_EDGE, handle_ring, unplot},
        gradient_slider::Slider,
    },
};

use super::V;

fn was_hex(s: &State) -> String {
    match &s.ui.target {
        Target::Key(k) => s.disk.colors.get(*k).cloned().unwrap_or_else(|| get(&s.snap.colors, k).to_owned()),
        Target::Override { app, key } => s
            .disk
            .app_overrides
            .get(app)
            .and_then(|o| o.get(key))
            .cloned()
            .unwrap_or_else(|| get(&s.snap.colors, sync::override_theme_key(key)).to_owned()),
    }
}

fn specimen(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let compact = v.f.compact();
    let (cw, ch) = if compact { (96.0, 32.0) } else { (112.0, 40.0) };
    let split = row()
        .key("inst/specimen")
        .size(cw, ch)
        .radius(R_SWATCH)
        .continuous_corners()
        .clip_rounded(R_SWATCH)
        .matched("inst/specimen")
        .matched_motion(motion::SETTLE)
        .child(
            el().h_full()
                .grow(1.0)
                .w(0.0)
                .fill(color(&was_hex(s)))
                .help("On disk")
                .cursor(Cursor::Pointer)
                .on_press_tx(|s: &mut State, tx: &mut Tx| actions::restore_disk_value(s, tx)),
        )
        .child(el().h_full().w(1.0).fill(st.ring_b))
        .child(el().h_full().grow(1.0).w(0.0).live_fill(s.bus.target.smooth(motion::COLOR)).help("Now"));
    let split = shadows(split.border(1.0, st.swatch_rim()), st.sh_swatch());
    let (name, sub) = match &s.ui.target {
        Target::Key(k) => (key_label(k).to_owned(), key_group(k).to_owned()),
        Target::Override { app, key } => (key_label(key).to_owned(), app_name(app).to_owned()),
    };
    let mut card = row()
        .key("inst/specimen/card")
        .w_full()
        .h(if compact { 48.0 } else { 56.0 })
        .padding(8.0)
        .gap(10.0)
        .items_center()
        .fill(st.card)
        .radius(R_CARD)
        .continuous_corners()
        .child(split)
        .child(
            col()
                .grow(1.0)
                .w(0.0)
                .child(text(name).font(tokens::TITLE).color(st.ink).truncate())
                .child(text(sub).font(tokens::CAPTION).color(st.ink_3).truncate()),
        );
    match &s.ui.target {
        Target::Key(k) => {
            let key: &'static str = k;
            let locked = s.locked(key);
            card = card.child(
                icon_button("inst/lock", if locked { &ICON_LOCK } else { &ICON_UNLOCK }, 28.0, st, true, move |s: &mut State, tx: &mut Tx| {
                    actions::toggle_lock(s, tx, key)
                })
                .help(if locked { "Unlock  L" } else { "Lock  L" }),
            );
        }
        Target::Override { app, key } => {
            card = card.child(app_logo(s, st, app, 14.0));
            if s.snap.app_overrides.get(app).is_some_and(|o| o.contains_key(key)) {
                let (a, k) = (app.clone(), key.clone());
                card = card.child(
                    icon_button("inst/override/remove", &ICON_RESTORE, 28.0, st, true, move |s: &mut State, tx: &mut Tx| {
                        actions::remove_override(s, tx, &a, &k)
                    })
                    .help(format!("Use the theme's {}", key_label(key))),
                );
            }
        }
    }
    rim(card, st)
}

/// `held` is the hue the field is drawn for, or the saturation in the Spectrum picker.
fn field_hex(s: &State, x: f32, y: f32, size: [f32; 2], held: f64) -> String {
    let [fx, fy] = unplot([x, y], size);
    let (fx, fy) = (fx as f64, 1.0 - fy as f64);
    let hue = held;
    match s.ui.picker {
        Picker::Spectrum => cm::hsl_to_hex(fx * 360.0, held, fy),
        Picker::Oklch => oklch_to_hex_gamut_safe(Oklch { l: fy, c: fx * FIELD_C_MAX, h: hue }),
        Picker::Hsv => hsv_to_hex(Hsv { h: hue, s: fx * 100.0, v: fy * 100.0 }),
    }
}

fn current_hue(s: &State) -> f64 {
    let hex = sync::target_hex(s, &s.snap.colors);
    match s.ui.picker {
        Picker::Oklch => {
            let lch = hex_to_oklch(&hex);
            if lch.c < 0.002 { s.ui.held_hue } else { lch.h }
        }
        Picker::Hsv | Picker::Spectrum => hex_to_hsv_with_hue(&hex, s.ui.held_hue).h,
    }
}

fn field_held(s: &State) -> f64 {
    match s.ui.picker {
        Picker::Spectrum => {
            let hex = sync::target_hex(s, &s.snap.colors);
            sync::spectrum_sat(s, cm::hex_to_hsl(&hex, s.ui.held_hue).1)
        }
        _ => current_hue(s),
    }
}

fn field_drag(s: &mut State, d: &mut Drag, tx: &mut Tx) {
    let size = s.frame().color_field();
    match d.phase {
        Phase::Down => {
            d.data = field_held(s) as f32;
            if actions::begin_color(s, tx, DragKind::Field) {
                let hex = field_hex(s, d.x, d.y, size, d.data as f64);
                actions::track_color(s, tx, hex);
            }
        }
        Phase::Move => {
            let hex = field_hex(s, d.x, d.y, size, d.data as f64);
            actions::track_color(s, tx, hex);
            tx.live_only();
        }
        Phase::Up => {
            if s.ui.picker == Picker::Spectrum {
                s.ui.held_hue = (unplot([d.x, d.y], size)[0] * 360.0) as f64;
            } else {
                s.ui.held_hue = d.data as f64;
            }
            actions::end_color(s, tx, d.escaped() || d.cancelled());
        }
    }
}

fn sat_drag(s: &mut State, d: &mut Drag, tx: &mut Tx) {
    let sat = (d.x / d.w.max(1.0)).clamp(0.0, 1.0) as f64;
    let (h, _, l) = cm::hex_to_hsl(&sync::target_hex(s, &s.snap.colors), s.ui.held_hue);
    let hex = cm::hsl_to_hex(h, sat, l);
    match d.phase {
        Phase::Down => {
            if actions::begin_color(s, tx, DragKind::Hue) {
                d.data = sat as f32;
                actions::track_color(s, tx, hex);
            }
        }
        Phase::Move => {
            d.data = sat as f32;
            actions::track_color(s, tx, hex);
            tx.live_only();
        }
        Phase::Up => {
            if d.data >= 0.02 {
                s.ui.held_sat = d.data as f64;
            }
            actions::end_color(s, tx, d.escaped() || d.cancelled());
        }
    }
}

fn hue_drag(s: &mut State, d: &mut Drag, tx: &mut Tx) {
    if s.ui.picker == Picker::Spectrum {
        return sat_drag(s, d, tx);
    }
    let hue = ((d.x / d.w.max(1.0)).clamp(0.0, 1.0) * 360.0) as f64;
    let start = sync::target_hex(s, &s.snap.colors);
    let hex = match s.ui.picker {
        Picker::Oklch => {
            let lch = hex_to_oklch(&start);
            oklch_to_hex_gamut_safe(Oklch { h: hue, ..lch })
        }
        Picker::Hsv | Picker::Spectrum => {
            let hsv = hex_to_hsv_with_hue(&start, s.ui.held_hue);
            hsv_to_hex(Hsv { h: hue, ..hsv })
        }
    };
    match d.phase {
        Phase::Down => {
            if actions::begin_color(s, tx, DragKind::Hue) {
                d.data = hue as f32;
                actions::track_color(s, tx, hex);
            }
        }
        Phase::Move => {
            d.data = hue as f32;
            actions::track_color(s, tx, hex);
            tx.live_only();
        }
        Phase::Up => {
            s.ui.held_hue = d.data as f64;
            actions::end_color(s, tx, d.escaped() || d.cancelled());
        }
    }
}

fn field(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let size = v.f.color_field();
    let dragging = s.ui.dragging == Some(DragKind::Field);
    let r = if dragging { 11.0 } else { 8.0 };
    let puck = el()
        .key("inst/puck")
        .absolute(0.0, 0.0)
        .size(0.0, 0.0)
        .live_offset(&s.bus.puck)
        .child(handle_ring(2.0 * r).absolute(-r, -r).motion(motion::SNAP));
    let hex = sync::target_hex(s, &s.snap.colors);
    let lch = hex_to_oklch(&hex);
    let (mode, flags, fallback) = match s.ui.picker {
        Picker::Oklch => (
            FieldMode::OklchLc,
            GAMUT_EDGE | CONTOURS,
            (color(&cm::lch(0.85, 0.09, lch.h)), color(&cm::lch(0.25, 0.09, lch.h))),
        ),
        Picker::Hsv => (FieldMode::HsvSv, CONTOURS, (Color::WHITE, Color::BLACK)),
        Picker::Spectrum => (FieldMode::Spectrum, CONTOURS, (Color::WHITE, Color::BLACK)),
    };
    let held = if s.ui.picker == Picker::Spectrum { &s.bus.insp_sat } else { &s.bus.insp_hue };
    Field {
        key: "inst/color/field".into(),
        mode,
        size,
        c_max: FIELD_C_MAX as f32,
        flags,
        live: FieldLive { hue: held, l_ref: &s.bus.field_l, partner: &s.bus.partner },
        fallback,
    }
    .build(st, vec![puck])
    .label("Color field")
    .drag_threshold(0.0)
    .press_on_down()
    .on_drag(field_drag)
}

fn hue_strip(v: &V) -> El {
    let s = v.s;
    let hex = sync::target_hex(s, &s.snap.colors);
    let fallback = sync::hue_stops(s, &hex).iter().map(|h| color(h)).collect();
    Slider {
        key: "inst/hue".into(),
        label: None,
        value: None,
        lane: &s.bus.hue,
        n: 13,
        lanes: 1,
        width: v.f.inst_inner(),
        compact: v.f.compact(),
        notch: None,
        fallback,
        enabled: !matches!(s.ui.target, Target::Key(k) if s.locked(k)),
        dragging: s.ui.dragging == Some(DragKind::Hue),
        help: Some(if s.ui.picker == Picker::Spectrum { "Saturation" } else { "Hue" }.into()),
    }
    .build(&v.st, hue_drag)
}

/// Explains the two lines the field draws: where colors stop being readable on their partner.
fn contrast_legend(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let ink = st.ink_3;
    let solid = el().w(14.0).h(2.0).radius(1.0).fill(ink);
    let dashed = row().gap(2.0).children((0..3).map(|_| el().w(3.0).h(2.0).fill(ink)));
    let label = |t: String| text(t).font(tokens::CAPTION).color(ink);
    let partner = key_label(sync::partner_key(s));
    row()
        .key("inst/contrast-legend")
        .w_full()
        .h(14.0)
        .gap(5.0)
        .items_center()
        .child(solid)
        .child(label("4.5:1".into()))
        .child(el().w(4.0))
        .child(dashed)
        .child(label("3:1".into()))
        .child(el().w(4.0))
        .child(label(format!("contrast on {partner}")).truncate().grow(1.0).w(0.0))
        .help(format!(
            "Lines show contrast against {partner}. Colors on the far side of the solid line from {partner} read at 4.5:1 (AA for text); the dashed line marks 3:1."
        ))
}

fn commit_input(s: &mut State, tx: &mut Tx, i: usize) {
    let raw = s.ui.inputs[i].text.clone();
    let parsed = match i {
        0 => cm::parse_hex(&raw),
        1 => cm::parse_oklch(&raw),
        _ => cm::parse_rgb(&raw),
    };
    match parsed {
        Some(hex) => {
            s.ui.input_error = None;
            actions::set_target_color(s, tx, &hex);
        }
        None => s.ui.input_error = Some(i),
    }
}

fn readouts(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let k = s.kit();
    let compact = v.f.compact();
    let h = if compact { 24.0 } else { 28.0 };
    let w = v.f.inst_inner();
    let live = matches!(s.ui.dragging, Some(DragKind::Field | DragKind::Hue));
    let name_w = 40.0;
    let mut c = col().w_full().gap(4.0);
    for (i, name) in ["HEX", "OKLCH", "RGB"].into_iter().enumerate() {
        let caption = || text(name).font(tokens::CAPTION).color(st.ink_3).w(name_w);
        let field = if live {
            let b = row()
                .w(w)
                .h(h)
                .px(8.0)
                .items_center()
                .fill(st.input)
                .radius(R_WELL)
                .child(caption())
                .child(text("").grow(1.0).w(0.0).h(16.0).font(tokens::MONO).color(st.ink).live_text(&s.bus.readouts[i]));
            shadows(b, st.sh_well())
        } else {
            let copy = icon_button(format!("inst/read/{i}/copy"), &ICON_COPY, h - 6.0, st, true, move |s: &mut State, tx: &mut Tx| {
                let t = s.ui.inputs[i].text.clone();
                tx.copy(t);
            })
            .group_opacity(0.0, 1.0)
            .help("Copy");
            TextInput::new(&s.ui.inputs[i])
                .text_style(tokens::MONO)
                .height(h)
                .width(Some(w))
                .label(name)
                .leading(caption())
                .trailing(copy)
                .invalid(s.ui.input_error == Some(i))
                .on_edit(move |s: &mut State| &mut s.ui.inputs[i])
                .on_submit(move |s: &mut State, tx: &mut Tx| commit_input(s, tx, i))
                .build(k)
                .key(format!("inst/read/{}", name.to_lowercase()))
        };
        c = c.child(row().h(h).w_full().items_center().hover_group().child(field));
    }
    c
}

fn eyebrow(name: &str, v: &V) -> El {
    crate::widgets::label(name, tokens::CAPTION.tracking(0.8), v.st.ink_3)
}

fn section(name: &str, body: El, v: &V) -> El {
    col().w_full().gap(6.0).child(eyebrow(name, v)).child(body)
}

/// The selected color as text on its partner, with the WCAG ratio and grade.
fn contrast(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let partner = key_label(sync::partner_key(s));
    let sample = el()
        .key("inst/contrast/sample")
        .size(40.0, 32.0)
        .radius(R_CHIP)
        .continuous_corners()
        .center()
        .border(1.0, st.swatch_rim())
        .live_fill(s.bus.partner.smooth(motion::COLOR))
        .child(text("Aa").font(rune::TextStyle::new(16.0, 600.0).lh(18.0)).live_text_color(s.bus.target.smooth(motion::COLOR)));
    let nums = col()
        .grow(1.0)
        .w(0.0)
        .child(text("00.00:1").font(tokens::MONO).color(st.ink).w_full().live_text(&s.bus.insp_ratio))
        .child(text("").font(tokens::MONO_S).color(st.ink_3).w_full().truncate().live_text(&s.bus.insp_detail));
    let grade = row()
        .w(40.0)
        .h(20.0)
        .items_center()
        .justify_center()
        .radius(R_CHIP)
        .fill(st.input)
        .child(text("AA-L").font(tokens::CAPTION).live_text_color(&s.bus.insp_grade_ink).live_text(&s.bus.insp_grade));
    let card = row()
        .key("inst/contrast")
        .w_full()
        .padding(8.0)
        .gap(10.0)
        .items_center()
        .fill(st.card)
        .radius(R_CARD)
        .continuous_corners()
        .help(format!("Contrast against {partner}. AA needs 4.5:1 for text, AAA 7:1."))
        .child(sample)
        .child(nums)
        .child(grade);
    rim(card, st)
}

/// Nine lightness steps of the selected color's hue and saturation; the nearest one is ringed.
fn shades(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let hex = sync::target_hex(s, &s.snap.colors);
    let (h, sat, l) = cm::hex_to_hsl(&hex, s.ui.held_hue);
    let (lo, hi, n) = (0.08, 0.92, 9);
    let step = (hi - lo) / (n - 1) as f64;
    let mut r = row().key("inst/shades").w_full().h(v.f.control_h() - 4.0).gap(3.0);
    for i in 0..n {
        let sl = lo + i as f64 * step;
        let shade = cm::hsl_to_hex(h, sat, sl);
        let current = (sl - l).abs() < step / 2.0;
        let hx = shade.clone();
        let mut sw = el()
            .grow(1.0)
            .w(0.0)
            .h_full()
            .radius(R_CHIP)
            .continuous_corners()
            .fill(color(&shade))
            .border(1.0, st.swatch_rim())
            .help(shade.clone())
            .cursor(Cursor::Pointer)
            .press_scale(0.96)
            .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::set_target_color(s, tx, &hx));
        if current {
            sw = crate::widgets::ring(sw, st);
        }
        r = r.child(shadows(sw, st.sh_swatch()));
    }
    r
}

fn harmony(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let hex = sync::target_hex(s, &s.snap.colors);
    let order = [-30, -120, 180, 120, 30];
    let mut list: Vec<_> = harmony_swatches(&hex).into_iter().filter(|h| order.contains(&h.delta)).collect();
    list.sort_by_key(|h| order.iter().position(|d| *d == h.delta));
    let mut r = row().key("inst/harmony").w_full().gap(4.0);
    for h in list {
        let hx = h.hex.clone();
        let swatch = shadows(el().w_full().h(v.f.control_h() - 8.0).radius(R_CHIP).continuous_corners().fill(color(&h.hex)), st.sh_swatch())
            .border(1.0, st.swatch_rim());
        r = r.child(
            col()
                .grow(1.0)
                .w(0.0)
                .gap(3.0)
                .items_center()
                .child(swatch)
                .child(text(h.label).font(tokens::MONO_S).color(st.ink_3))
                .help(format!("{} · {}", h.title, h.hex))
                .cursor(Cursor::Pointer)
                .press_scale(0.96)
                .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::set_target_color(s, tx, &hx)),
        );
    }
    r
}

fn recent(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let size = if v.f.compact() { 20.0 } else { 22.0 };
    let mut r = row().key("inst/recent").w_full().h(size + 2.0).items_center().justify_between();
    for i in 0..12 {
        let slot = el().size(size, size).radius(R_CHIP).continuous_corners();
        r = r.child(match s.recent.get(i) {
            Some(hex) => {
                let hx = hex.clone();
                shadows(slot.fill(color(hex)), st.sh_swatch())
                    .border(1.0, st.swatch_rim())
                    .key(format!("inst/recent/{hex}"))
                    .help(hex.clone())
                    .cursor(Cursor::Pointer)
                    .press_scale(0.94)
                    .transition(rune::Transition::scale(0.6))
                    .motion(motion::POP)
                    .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::set_target_color(s, tx, &hx))
            }
            None => shadows(slot.fill(st.input), st.sh_well()),
        });
    }
    r
}

pub fn view(v: &V) -> El {
    let compact = v.f.compact();
    let s = v.s;
    let gap = if compact { 10.0 } else { 14.0 };
    let picker = segmented(
        "inst/picker",
        &[SegLabel::Text("RGB"), SegLabel::Text("HSV"), SegLabel::Text("OKLCH")],
        match s.ui.picker {
            Picker::Spectrum => 0,
            Picker::Hsv => 1,
            Picker::Oklch => 2,
        },
        [v.f.inst_inner().min(216.0), if compact { 24.0 } else { 26.0 }],
        &v.st,
        |s: &mut State, i, _: &mut Tx| {
            actions::set_picker(s, [Picker::Spectrum, Picker::Hsv, Picker::Oklch][i.min(2)])
        },
    );
    col()
        .w_full()
        .child(specimen(v))
        .child(el().h(if compact { 8.0 } else { 10.0 }))
        .child(row().w_full().child(picker))
        .child(el().h(6.0))
        .child(field(v))
        .child(el().h(5.0))
        .child(contrast_legend(v))
        .child(el().h(7.0))
        .child(hue_strip(v))
        .child(el().h(if compact { 8.0 } else { 10.0 }))
        .child(readouts(v))
        .child(el().h(gap))
        .child(section("CONTRAST", contrast(v), v))
        .child(el().h(gap))
        .child(section("SHADES", shades(v), v))
        .child(el().h(gap))
        .child(section("HARMONY", harmony(v), v))
        .child(el().h(gap))
        .child(section("RECENT", recent(v), v))
        .when(false, |e| e)
}
