use rune::{Color, Cursor, Drag, El, Phase, Tx, col, el, row, text};

use crate::{
    actions,
    assets::*,
    color_math::{self as cm},
    motion,
    state::{DragKind, Group, Plane, State},
    sync::{self, SLIDER_RANGES, SLIDER_STOPS},
    tokens::{self, R_SEG, shadows},
    widgets::{
        Button, SegLabel, dot, ic, icon_button, rim, segmented,
        field2d::tick_chip,
        gradient_slider::Slider,
    },
};

use super::V;

const STEPS: [f64; 4] = [0.005, 0.01, 1.0, 0.02];

fn scope_icon(g: Group) -> &'static rune::Icon {
    match g {
        Group::All => &ICON_LAYERS,
        Group::Surfaces => &ICON_SURFACES,
        Group::Text => &ICON_TEXT,
        Group::Ui => &ICON_POINTER,
        Group::Ansi => &ICON_TERMINAL,
    }
}

fn scopes(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let h = v.f.scope_h();
    let mut r = row().key("inst/scope").w_full().h(h).gap(4.0);
    for g in Group::ALL {
        let on = s.ui.group == g;
        let ink = if on { st.ink } else { st.ink_3 };
        let mut chip = col()
            .key(format!("inst/scope/{}", g.id()))
            .grow(1.0)
            .w(0.0)
            .h_full()
            .center()
            .gap(1.0)
            .role("radio")
            .label(g.label())
            .help(g.label());
        if on {
            chip = chip.child(
                shadows(
                    rim(el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).fill(st.card).radius(R_SEG).continuous_corners(), st),
                    st.sh_swatch(),
                )
                .matched("inst/scope-ind")
                .matched_in_place()
                .matched_motion(motion::SETTLE),
            );
        } else {
            chip = chip
                .radius(R_SEG)
                .hover_fill(st.card.alpha(0.5))
                .cursor(Cursor::Pointer)
                .focusable(true)
                .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::set_group(s, tx, g));
        }
        chip = chip.child(ic(scope_icon(g), 14.0, ink)).child(text(g.label()).font(tokens::CAPTION).color(ink));
        if !s.shift(g).is_zero() {
            chip = chip.child(
                dot(5.0, st.ink).live_fill(s.bus.key("accent").smooth(motion::COLOR)).pin(None, Some(4.0), Some(5.0), None),
            );
        }
        r = r.child(chip);
    }
    r
}

fn plane_row(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let h = if v.f.compact() { 24.0 } else { 26.0 };
    let shift = s.shift(s.ui.group);
    let zero = match s.ui.plane {
        Plane::Tone => shift.lightness == 0.0 && shift.chroma_scale == 0.0,
        Plane::Tint => shift.shift_a == 0.0 && shift.shift_b == 0.0,
    };
    row()
        .w_full()
        .h(h)
        .items_center()
        .justify_between()
        .child(segmented(
            "inst/plane",
            &[SegLabel::Text("Tone"), SegLabel::Text("Tint")],
            usize::from(s.ui.plane == Plane::Tint),
            [132.0, h],
            st,
            |s: &mut State, i, _: &mut Tx| actions::set_plane(s, if i == 0 { Plane::Tone } else { Plane::Tint }),
        ))
        .child(
            icon_button("inst/plane/reset", &ICON_HOME, h, st, !zero, |s: &mut State, tx: &mut Tx| actions::reset_plane(s, tx))
                .help("Reset this plane"),
        )
}

fn pad_drag(s: &mut State, d: &mut Drag, tx: &mut Tx) {
    let size = s.frame().pad();
    let plane = s.ui.plane;
    let lock = |start: &aether_core::color::GroupShift, cur: &mut aether_core::color::GroupShift, d: &Drag, shift: bool| {
        let (x, y) = sync::pad_values(plane, [d.x, d.y], size);
        let (keep_x, keep_y) = if shift { (d.dx.abs() < d.dy.abs(), d.dx.abs() >= d.dy.abs()) } else { (false, false) };
        match plane {
            Plane::Tone => {
                cur.chroma_scale = if keep_x { start.chroma_scale } else { x };
                cur.lightness = if keep_y { start.lightness } else { y };
            }
            Plane::Tint => {
                cur.shift_a = if keep_x { start.shift_a } else { x };
                cur.shift_b = if keep_y { start.shift_b } else { y };
            }
        }
    };
    match d.phase {
        Phase::Down => {
            if d.clicks >= 2 {
                actions::reset_plane(s, tx);
                return;
            }
            actions::begin_shift(s, tx, DragKind::Drift);
            let dd = *d;
            actions::track_shift(s, tx, |start, cur| lock(start, cur, &dd, false));
            tx.live_only();
        }
        Phase::Move => {
            let shift = tx.mods().shift;
            let dd = *d;
            actions::track_shift(s, tx, |start, cur| lock(start, cur, &dd, shift));
            tx.live_only();
        }
        Phase::Up => {
            if s.gesture.is_some() {
                actions::end_shift(s, tx, d.escaped() || d.cancelled());
            }
        }
    }
}

/// The Shift pad: one handle for the whole group, centred when nothing is shifted, with
/// crosshair lines through it and the four directions named at the edges.
fn field(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let [w, h] = v.f.pad();
    let keys = s.ui.group.keys();
    let colors = &s.snap.base_colors;
    let hue = cm::chroma_weighted_hue(colors, keys);
    let (backdrop, wash) = match s.ui.plane {
        Plane::Tone => {
            let c = cm::tone_c_max(colors, keys).max(0.08);
            (
                el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).linear_gradient(
                    std::f32::consts::FRAC_PI_2,
                    [(0.0, cm::color(&cm::lch(0.62, 0.0, hue))), (1.0, cm::color(&cm::lch(0.68, c, hue)))],
                ),
                el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).linear_gradient(
                    std::f32::consts::PI,
                    [(0.0, Color::WHITE.alpha(0.92)), (0.5, Color::WHITE.alpha(0.0)), (0.5, Color::BLACK.alpha(0.0)), (1.0, Color::BLACK.alpha(0.92))],
                ),
            )
        }
        Plane::Tint => {
            let l = cm::mean_l(colors, keys).clamp(0.45, 0.8);
            (
                el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).linear_gradient(
                    std::f32::consts::FRAC_PI_2,
                    [(0.0, cm::color(&cm::lch(l, 0.12, 145.0))), (0.5, cm::color(&cm::lch(l, 0.0, 0.0))), (1.0, cm::color(&cm::lch(l, 0.12, 20.0)))],
                ),
                el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).linear_gradient(
                    std::f32::consts::PI,
                    [(0.0, cm::color(&cm::lch(l + 0.05, 0.13, 95.0)).alpha(0.75)), (0.5, Color::TRANSPARENT), (1.0, cm::color(&cm::lch(l - 0.1, 0.13, 265.0)).alpha(0.75))],
                ),
            )
        }
    };
    let line = Color::WHITE.alpha(0.75);
    let shade = Color::BLACK.alpha(0.35);
    let guides = el()
        .key("inst/drift/handle")
        .absolute(0.0, 0.0)
        .size(0.0, 0.0)
        .live_offset(s.bus.handle.smooth(motion::SETTLE))
        .hover_passes_below()
        .child(el().absolute(-0.5, -2.0 * h).size(1.0, 4.0 * h).border(0.5, line).border_dash(3.0, 3.0).outline(0.5, 0.0, shade))
        .child(el().absolute(-2.0 * w, -0.5).size(4.0 * w, 1.0).border(0.5, line).border_dash(3.0, 3.0).outline(0.5, 0.0, shade))
        .child(
            el().absolute(-7.0, -7.0)
                .size(14.0, 14.0)
                .radius(3.0)
                .fill(Color::WHITE)
                .border(3.0, Color::BLACK.alpha(0.85))
                .outline(1.0, 0.0, Color::WHITE.alpha(0.8)),
        );
    let [top, bottom, left, right] = match s.ui.plane {
        Plane::Tone => ["LIGHT", "DARK", "SOFT", "VIVID"],
        Plane::Tint => ["YELLOW", "BLUE", "GREEN", "RED"],
    };
    let frame = el()
        .key("inst/drift/field")
        .size(w, h)
        .fill(st.input)
        .radius(tokens::R_SWATCH)
        .continuous_corners()
        .clip_rounded(tokens::R_SWATCH)
        .cursor(Cursor::Crosshair)
        .role("slider")
        .label("Shift pad")
        .help("Drag to shift the whole group · Shift locks an axis · double-click to reset")
        .focusable(true)
        .child(backdrop)
        .child(wash)
        .child(guides)
        .child(row().pin(Some(0.0), Some(4.0), Some(0.0), None).justify_center().hover_passes_below().child(axis_chip(top, st)))
        .child(row().pin(Some(0.0), None, Some(0.0), Some(4.0)).justify_center().hover_passes_below().child(axis_chip(bottom, st)))
        .child(col().pin(Some(4.0), Some(0.0), None, Some(0.0)).justify_center().hover_passes_below().child(axis_chip(left, st)))
        .child(col().pin(None, Some(0.0), Some(4.0), Some(0.0)).justify_center().hover_passes_below().child(axis_chip(right, st)))
        .child(tick_chip(&s.bus.ticks[0], &s.bus.tick_alpha[0], st, true))
        .child(tick_chip(&s.bus.ticks[1], &s.bus.tick_alpha[1], st, false))
        .drag_threshold(0.0)
        .on_drag(pad_drag);
    shadows(frame, st.sh_well())
}

fn axis_chip(word: &'static str, st: &crate::tokens::Studio) -> El {
    el().px(5.0)
        .py(1.0)
        .radius(tokens::R_THUMB)
        .fill(st.scrim)
        .hover_passes_below()
        .child(text(word).font(tokens::CAPTION.tracking(0.8)).color(Color::WHITE.alpha(0.92)))
}

fn hint(v: &V) -> El {
    text("Drag to shift · double-click to reset").font(tokens::CAPTION).color(v.st.ink_3).truncate().w_full()
}

fn slider_drag(i: usize) -> impl Fn(&mut State, &mut Drag, &mut Tx) {
    move |s: &mut State, d: &mut Drag, tx: &mut Tx| {
        let (lo, hi) = SLIDER_RANGES[i];
        let w = d.w.max(1.0) as f64;
        let notch_x = (-lo / (hi - lo)) * w;
        let value_at = |x: f64| {
            if (x - notch_x).abs() <= 4.0 {
                return 0.0;
            }
            let v = lo + (x / w).clamp(0.0, 1.0) * (hi - lo);
            (v / STEPS[i]).round() * STEPS[i]
        };
        match d.phase {
            Phase::Down => {
                actions::begin_shift(s, tx, DragKind::Slider(i));
                let v = if d.clicks >= 2 { 0.0 } else { value_at(d.x as f64) };
                d.data = v as f32;
                actions::track_shift(s, tx, |_, cur| sync::set_slider_value(cur, i, v));
            }
            Phase::Move => {
                let v = if tx.mods().alt {
                    let base = d.data as f64;
                    (base + d.dx as f64 / w * (hi - lo) * 0.25).clamp(lo, hi)
                } else {
                    value_at(d.x as f64)
                };
                actions::track_shift(s, tx, |_, cur| sync::set_slider_value(cur, i, v));
                tx.live_only();
            }
            Phase::Up => actions::end_shift(s, tx, d.escaped() || d.cancelled()),
        }
    }
}

fn sliders(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let shift = s.shift(s.ui.group);
    let names = ["Lightness", "Chroma", "Hue", "Surface spread"];
    let mut c = col().w_full().gap(if v.f.compact() { 4.0 } else { 6.0 });
    for (i, name) in names.into_iter().enumerate() {
        let (lo, hi) = SLIDER_RANGES[i];
        let enabled = i < 3 || matches!(s.ui.group, Group::All | Group::Surfaces);
        let stops = sync::slider_stops(s, i, &shift);
        let fallback = stops.iter().take(SLIDER_STOPS[i]).map(|h| cm::color(h)).collect();
        c = c.child(
            Slider {
                key: format!("inst/slider/{i}"),
                label: Some(name),
                value: Some(&s.bus.sliders[i].value),
                lane: &s.bus.sliders[i],
                n: SLIDER_STOPS[i],
                lanes: if i == 3 { 2 } else { 1 },
                width: v.f.inst_inner(),
                compact: v.f.compact(),
                notch: Some((-lo / (hi - lo)) as f32),
                fallback,
                enabled,
                dragging: s.ui.dragging == Some(DragKind::Slider(i)),
                help: Some("Double-click to reset".into()),
            }
            .build(st, slider_drag(i)),
        );
    }
    c
}

fn actions_row(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let h = v.f.control_h();
    let any = s.snap.shifts.values().any(|sh| !sh.is_zero());
    let scoped = !s.shift(s.ui.group).is_zero();
    row()
        .w_full()
        .gap(8.0)
        .child(
            Button::new("inst/bake")
                .label("Bake")
                .icon(&ICON_BAKE)
                .h(h)
                .enabled(any)
                .grow()
                .help("Fold every shift into the palette")
                .secondary(st, |s: &mut State, tx: &mut Tx| actions::bake(s, tx)),
        )
        .child(
            Button::new("inst/reset")
                .label("Reset")
                .icon(&ICON_RESET)
                .h(h)
                .enabled(any || scoped)
                .grow()
                .help("Shift-click resets all")
                .secondary(st, |s: &mut State, tx: &mut Tx| {
                    let all = tx.mods().shift;
                    actions::reset_scope(s, tx, all)
                }),
        )
}

pub fn view(v: &V) -> El {
    let compact = v.f.compact();
    let gap = if compact { 8.0 } else { 10.0 };
    col()
        .w_full()
        .child(scopes(v))
        .child(el().h(gap))
        .child(plane_row(v))
        .child(el().h(6.0))
        .child(field(v))
        .child(el().h(6.0))
        .child(hint(v))
        .child(el().h(if compact { 8.0 } else { 10.0 }))
        .child(sliders(v))
        .child(el().h(if compact { 10.0 } else { 12.0 }))
        .child(actions_row(v))
}
