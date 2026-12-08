use aether_core::color::{
    ALL_CANONICAL_KEYS, Colors, GroupShift, SURFACE_KEYS, TEXT_KEYS, contrast_grade, delta_e76, hex_to_hsv_with_hue,
    hex_to_oklab, hex_to_oklch, hsv_to_hex, shift_hex, shift_keys,
};
use rune::{Color, LineCap, Shape};

use crate::{
    bus::{How, SliderLive, put},
    color_math::{self as cm, color, get},
    preview_data::parse_hypr_border,
    state::{Gesture, Picker, Plane, State, Target},
    widgets::field2d::plot,
};

pub const SLIDER_RANGES: [(f64, f64); 4] = [(-0.30, 0.30), (-1.0, 1.0), (-180.0, 180.0), (-0.80, 1.00)];
pub const AB_RANGE: f64 = 0.20;
/// Lightness shift at the top or bottom edge of the Shift pad.
pub const PAD_L_MAX: f64 = 0.30;
/// Tint shift at any edge of the Shift pad.
pub const PAD_TINT_MAX: f64 = 0.12;

/// Where the Shift pad's handle sits for a shift: the centre is no shift, each edge the maximum.
pub fn handle_pos(plane: Plane, shift: &GroupShift, [w, h]: [f32; 2]) -> [f32; 2] {
    let (nx, ny) = match plane {
        Plane::Tone => (shift.chroma_scale, shift.lightness / PAD_L_MAX),
        Plane::Tint => (shift.shift_a / PAD_TINT_MAX, shift.shift_b / PAD_TINT_MAX),
    };
    plot([(0.5 + nx / 2.0) as f32, (0.5 - ny / 2.0) as f32], [w, h])
}

/// The shift a point on the Shift pad stands for, as (x value, y value) for the plane.
pub fn pad_values(plane: Plane, [x, y]: [f32; 2], [w, h]: [f32; 2]) -> (f64, f64) {
    let [fx, fy] = crate::widgets::field2d::unplot([x, y], [w, h]);
    let (nx, ny) = (fx as f64 * 2.0 - 1.0, 1.0 - fy as f64 * 2.0);
    match plane {
        Plane::Tone => (nx, ny * PAD_L_MAX),
        Plane::Tint => (nx * PAD_TINT_MAX, ny * PAD_TINT_MAX),
    }
}
pub const FIELD_C_MAX: f64 = 0.37;

pub fn active_shift(s: &State) -> GroupShift {
    match &s.gesture {
        Some(Gesture::Shift { group, current, .. }) if *group == s.ui.group => current.clone(),
        _ => s.shift(s.ui.group),
    }
}

pub fn slider_value(shift: &GroupShift, i: usize) -> f64 {
    match i {
        0 => shift.lightness,
        1 => shift.chroma_scale,
        2 => shift.hue_shift,
        _ => shift.surface_spread,
    }
}

pub fn set_slider_value(shift: &mut GroupShift, i: usize, v: f64) {
    match i {
        0 => shift.lightness = v,
        1 => shift.chroma_scale = v,
        2 => shift.hue_shift = v,
        _ => shift.surface_spread = v,
    }
}

pub fn slider_text(i: usize, v: f64) -> String {
    match i {
        0 => cm::fmt_signed(v, 3),
        2 => format!("{}°", cm::fmt_signed(v, 0)),
        _ => cm::fmt_pct(v),
    }
}

pub fn frac(v: f64, (lo, hi): (f64, f64)) -> f32 {
    (((v - lo) / (hi - lo)) as f32).clamp(0.0, 1.0)
}

pub fn subject(s: &State) -> &'static str {
    let key = s.selected_key();
    if s.ui.group.keys().contains(&key) && !s.locked(key) { key } else { s.ui.group.anchor() }
}

pub fn target_hex(s: &State, colors: &Colors) -> String {
    match (&s.ui.target, &s.gesture) {
        (Target::Override { app, key }, Some(Gesture::Color { key: g, current, .. })) if *g == ovr_id(app, key) => {
            current.clone()
        }
        (Target::Override { app, key }, _) => s
            .snap
            .app_overrides
            .get(app)
            .and_then(|o| o.get(key))
            .cloned()
            .unwrap_or_else(|| get(colors, override_theme_key(key)).to_owned()),
        (Target::Key(k), _) => get(colors, k).to_owned(),
    }
}

pub fn ovr_id(app: &str, key: &str) -> String {
    format!("ovr:{app}:{key}")
}

pub fn override_theme_key(key: &str) -> &str {
    crate::bus::canonical(key).unwrap_or("foreground")
}

pub fn partner_key(s: &State) -> &'static str {
    let key = s.selected_key();
    if TEXT_KEYS.contains(&key) {
        s.ui.mat_surface
    } else if SURFACE_KEYS.contains(&key) {
        "foreground"
    } else {
        "background"
    }
}

pub fn border_stops(s: &State, colors: &Colors) -> (f32, Vec<String>) {
    match s.snap.native_colors.get("hyprland_active_border").and_then(|raw| parse_hypr_border(raw)) {
        Some(b) => (b.angle_deg, b.stops),
        None => (0.0, vec![get(colors, "accent").to_owned()]),
    }
}

pub fn inactive_border(s: &State, colors: &Colors) -> String {
    s.snap
        .native_colors
        .get("hyprland_inactive_border")
        .and_then(|raw| parse_hypr_border(raw))
        .and_then(|b| b.stops.into_iter().next())
        .unwrap_or_else(|| get(colors, "muted").to_owned())
}

/// Ink for a label printed on a swatch: whichever of the theme's own foreground or background reads
/// better on it, falling back to near-black or near-white when neither reaches 3:1.
fn label_ink(hex: &str, fg: &str, bg: &str) -> Color {
    let (rf, rb) = (cm::ratio(fg, hex), cm::ratio(bg, hex));
    let (best, r) = if rf >= rb { (fg, rf) } else { (bg, rb) };
    if r >= 3.0 {
        return color(best);
    }
    if cm::ratio("#000000", hex) >= cm::ratio("#ffffff", hex) { Color::BLACK.alpha(0.82) } else { Color::WHITE.alpha(0.92) }
}

pub fn publish(s: &State, colors: &Colors, how: How) {
    let b = &s.bus;
    let (bg, fg) = (get(colors, "background"), get(colors, "foreground"));
    for (i, key) in ALL_CANONICAL_KEYS.iter().enumerate() {
        let hex = get(colors, key);
        put(&b.key[i], color(hex), how);
        b.hex[i].set(hex.to_owned());
        put(&b.ink[i], label_ink(hex, fg, bg), how);
    }
    let app = s.ui.stage_app;
    let over = app.and_then(|a| s.snap.app_overrides.get(a)).filter(|_| !app.is_some_and(|a| s.snap.hand_written_apps.iter().any(|h| h == a)));
    let over = s.app_live.as_ref().filter(|_| s.deck_app().is_some()).or(over);
    let live_target = match &s.ui.target {
        Target::Override { app: a, key } if Some(a.as_str()) == app => Some((key.as_str(), target_hex(s, colors))),
        _ => None,
    };
    for (i, key) in ALL_CANONICAL_KEYS.iter().enumerate() {
        let hex = match &live_target {
            Some((k, hex)) if k == key => hex.as_str(),
            _ => over.and_then(|o| o.get(*key)).map(String::as_str).unwrap_or(get(colors, key)),
        };
        put(&b.app[i], color(hex), how);
        b.app_hex[i].set(hex.to_owned());
        put(&b.app_ink[i], label_ink(hex, fg, bg), how);
    }
    put(&b.punct, color(&cm::mix_hex(bg, fg, 0.5)), how);
    put(&b.cursorline, color(&cm::mix_hex(bg, fg, 0.08)), how);
    put(&b.mat, color(get(colors, s.ui.mat_surface)), how);
    let (_, stops) = border_stops(s, colors);
    for (i, lane) in b.border.iter().enumerate() {
        put(lane, color(&stops[i.min(stops.len() - 1)]), how);
    }
    put(&b.inactive_border, color(&inactive_border(s, colors)), how);
    let studio = s.studio();
    let well_l = if studio.dark { 0.14 } else { 0.865 };
    let dominants = s.images.dominants.get(&s.snap.active_wallpaper).map(Vec::as_slice).unwrap_or(&[]);
    put(&b.spill, color(&cm::spill_color(dominants, get(colors, "accent"), well_l)), how);
    if how == How::Snap {
        b.sweep.snap(studio.rim_bottom);
    }
    publish_drift(s, colors, how);
    publish_sliders(s, how);
    publish_inspector(s, colors, how);
    publish_readouts(s, colors, how);
}

fn publish_drift(s: &State, colors: &Colors, how: How) {
    let b = &s.bus;
    let frame = s.frame();
    let size = frame.pad();
    let keys = s.ui.group.keys();
    let hue = cm::chroma_weighted_hue(colors, keys) as f32;
    let l_ref = cm::mean_l(colors, keys).clamp(0.35, 0.85) as f32;
    b.field_hue.snap(hue);
    b.field_l.snap(l_ref);
    let shift = active_shift(s);
    put(&b.handle, handle_pos(s.ui.plane, &shift, size), how);
    let (t0, t1, on0, on1) = match s.ui.plane {
        Plane::Tone => (
            format!("ΔL {}", cm::fmt_signed(shift.lightness, 3)),
            format!("ΔC {}", cm::fmt_pct(shift.chroma_scale)),
            shift.lightness != 0.0,
            shift.chroma_scale != 0.0,
        ),
        Plane::Tint => (
            format!("Δa {}", cm::fmt_signed(shift.shift_a, 3)),
            format!("Δb {}", cm::fmt_signed(shift.shift_b, 3)),
            shift.shift_a != 0.0,
            shift.shift_b != 0.0,
        ),
    };
    b.ticks[0].set(t0);
    b.ticks[1].set(t1);
    b.tick_alpha[0].snap(if on0 { 1.0 } else { 0.0 });
    b.tick_alpha[1].snap(if on1 { 1.0 } else { 0.0 });
}

fn place_thumb(lane: &SliderLive, f: f32, notch: Option<f32>, width: f32, fill_y: f32) {
    let x = f * width;
    lane.thumb.snap([x - 9.0, 0.0]);
    if let Some(n) = notch {
        let x0 = n * width;
        lane.fill.snap([x0.min(x), fill_y, (x - x0).abs(), 2.0]);
    }
}

pub const SLIDER_STOPS: [usize; 4] = [7, 7, 13, 5];

pub fn slider_stops(s: &State, i: usize, shift: &GroupShift) -> Vec<String> {
    let range = SLIDER_RANGES[i];
    let n = SLIDER_STOPS[i];
    let at = |j: usize| range.0 + (range.1 - range.0) * j as f64 / (n - 1) as f64;
    if i < 3 {
        let base_hex = get(&s.snap.base_colors, subject(s)).to_owned();
        (0..n)
            .map(|j| {
                let mut sh = shift.clone();
                set_slider_value(&mut sh, i, at(j));
                shift_hex(&base_hex, &sh)
            })
            .collect()
    } else {
        let mut top = Vec::with_capacity(2 * n);
        let mut bottom = Vec::with_capacity(n);
        for j in 0..n {
            let mut sh = shift.clone();
            sh.surface_spread = at(j);
            let spread = shift_keys(&s.snap.base_colors, SURFACE_KEYS, &sh, &s.snap.locked_keys);
            top.push(get(&spread, "lighter_background").to_owned());
            bottom.push(get(&spread, "darker_background").to_owned());
        }
        top.extend(bottom);
        top
    }
}

fn publish_sliders(s: &State, how: How) {
    let width = s.frame().inst_inner();
    let fill_y = crate::widgets::gradient_slider::fill_y(s.frame().compact());
    let shift = active_shift(s);
    for (i, lane) in s.bus.sliders.iter().enumerate() {
        let range = SLIDER_RANGES[i];
        for (j, hex) in slider_stops(s, i, &shift).iter().enumerate() {
            put(&lane.stops[j], color(hex), how);
        }
        let v = slider_value(&shift, i);
        place_thumb(lane, frac(v, range), Some(frac(0.0, range)), width, fill_y);
        lane.value.set(slider_text(i, v));
    }
}

/// The saturation the Spectrum field paints: the color's own, or the held one for greys.
pub fn spectrum_sat(s: &State, sat: f64) -> f64 {
    if sat < 0.02 { s.ui.held_sat } else { sat }
}

pub fn hue_stops(s: &State, hex: &str) -> Vec<String> {
    match s.ui.picker {
        Picker::Spectrum => {
            let (h, _, l) = cm::hex_to_hsl(hex, s.ui.held_hue);
            (0..13).map(|j| cm::hsl_to_hex(h, j as f64 / 12.0, l.clamp(0.25, 0.75))).collect()
        }
        Picker::Oklch => {
            let lch = hex_to_oklch(hex);
            (0..13).map(|j| cm::lch(lch.l, lch.c, j as f64 * 30.0)).collect()
        }
        Picker::Hsv => {
            let hsv = hex_to_hsv_with_hue(hex, s.ui.held_hue);
            (0..13)
                .map(|j| hsv_to_hex(aether_core::color::Hsv { h: j as f64 * 30.0, s: 100.0, v: hsv.v.max(5.0) }))
                .collect()
        }
    }
}

fn publish_inspector(s: &State, colors: &Colors, how: How) {
    let b = &s.bus;
    let frame = s.frame();
    let field = frame.color_field();
    let hex = target_hex(s, colors);
    put(&b.target, color(&hex), how);
    let lch = hex_to_oklch(&hex);
    let held = if lch.c < 0.002 { s.ui.held_hue } else { lch.h };
    let width = frame.inst_inner();
    match s.ui.picker {
        Picker::Spectrum => {
            let (h, sat, l) = cm::hex_to_hsl(&hex, s.ui.held_hue);
            if s.ui.dragging != Some(crate::state::DragKind::Field) {
                b.insp_sat.snap(spectrum_sat(s, sat) as f32);
            }
            b.puck.snap(plot([(h / 360.0) as f32, 1.0 - l as f32], field));
            place_thumb(&b.hue, sat as f32, None, width, 0.0);
        }
        Picker::Oklch => {
            b.insp_hue.snap(held as f32);
            b.puck.snap(plot([(lch.c / FIELD_C_MAX) as f32, 1.0 - lch.l as f32], field));
            place_thumb(&b.hue, (held / 360.0) as f32, None, width, 0.0);
        }
        Picker::Hsv => {
            let hsv = hex_to_hsv_with_hue(&hex, s.ui.held_hue);
            b.insp_hue.snap(hsv.h as f32);
            b.puck.snap(plot([(hsv.s / 100.0) as f32, 1.0 - (hsv.v / 100.0) as f32], field));
            place_thumb(&b.hue, (hsv.h / 360.0) as f32, None, width, 0.0);
        }
    }
    for (j, h) in hue_stops(s, &hex).iter().enumerate() {
        put(&b.hue.stops[j], color(h), how);
    }
    let partner = partner_key(s);
    put(&b.partner, color(get(colors, partner)), how);
    let ratio = cm::ratio(&hex, get(colors, partner));
    b.insp_ratio.set(format!("{ratio:.2}:1"));
    b.insp_detail.set(format!("on {}", crate::palette_meta::key_label(partner)));
    b.insp_grade.set(contrast_grade(ratio));
    put(&b.insp_grade_ink, cm::grade_ink(ratio, &s.studio()), how);
    b.readouts[0].set(hex.clone());
    b.readouts[1].set(cm::fmt_oklch(&hex));
    b.readouts[2].set(cm::fmt_rgb(&hex));
}

fn publish_readouts(s: &State, colors: &Colors, how: How) {
    let b = &s.bus;
    let studio = s.studio();
    for (i, key) in TEXT_KEYS.iter().enumerate() {
        let r = cm::ratio(get(colors, key), get(colors, "background"));
        b.spec_ratio[i].set(cm::fmt_ratio(r));
        put(&b.spec_dot[i], cm::grade_ink(r, &studio), how);
    }
    let fg = cm::ratio(get(colors, "foreground"), get(colors, "background"));
    b.fg_ratio.set(cm::fmt_ratio(fg));
    let grade = contrast_grade(fg);
    b.fg_grade.set(grade);
    let ink = match grade {
        "AAA" | "AA" => studio.pass,
        "AA-L" => studio.warn,
        _ => studio.fail,
    };
    put(&b.fg_grade_ink, ink, how);
    let key = s.ui.hover_key.unwrap_or(s.selected_key());
    let target = target_hex(s, colors);
    let hex = match (&s.ui.target, s.ui.hover_key) {
        (Target::Override { .. }, None) => target.as_str(),
        _ => get(colors, key),
    };
    b.readout_hex.set(hex);
    let checked = key != "background" && !SURFACE_KEYS.contains(&key);
    b.readout_ratio.set(if checked {
        format!("{}:1", cm::fmt_ratio(cm::ratio(hex, get(colors, "background"))))
    } else {
        String::new()
    });
    b.stairs.set(staircase(colors, stairs_size(s.frame().compact()), studio.ink_2, studio.warn));
}

pub fn stairs_size(compact: bool) -> [f32; 2] {
    if compact { [36.0, 18.0] } else { [44.0, 20.0] }
}

pub fn staircase(colors: &Colors, [w, h]: [f32; 2], ink: Color, warn: Color) -> Shape {
    let ls: Vec<f32> = SURFACE_KEYS.iter().map(|k| hex_to_oklab(get(colors, k)).l as f32).collect();
    let (lo, hi) = ls.iter().fold((f32::MAX, f32::MIN), |(a, b), l| (a.min(*l), b.max(*l)));
    let span = (hi - lo).max(1e-4);
    let floor = 6.0f32.min(h * 0.3);
    let bw = w / 4.0;
    let mut shape = Shape::new();
    let mut prev: Option<f32> = None;
    for (i, l) in ls.iter().enumerate() {
        let bh = floor + (h - floor) * (l - lo) / span;
        let x = i as f32 * bw;
        shape = shape.rect([x + 1.0, h - bh, bw - 2.0, bh], ink.alpha(0.55));
        if let Some(p) = prev {
            let de = delta_e76(get(colors, SURFACE_KEYS[i - 1]), get(colors, SURFACE_KEYS[i]));
            let c = if de < 10.0 { warn } else { ink };
            shape = shape.line([x, h - p], [x, h - bh], 1.5, LineCap::Butt, c);
        }
        prev = Some(bh);
    }
    shape
}
