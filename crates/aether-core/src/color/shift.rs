use super::*;
use serde::{Deserialize, Serialize};

#[derive(Debug, Default, Clone, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct GroupShift {
    pub lightness: f64,
    pub chroma_scale: f64,
    pub chroma_shift: f64,
    pub shift_a: f64,
    pub shift_b: f64,
    pub hue_shift: f64,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub toward_hex: String,
    #[serde(skip_serializing_if = "zero")]
    pub toward_amount: f64,
    #[serde(skip_serializing_if = "zero")]
    pub surface_spread: f64,
}

fn zero(value: &f64) -> bool {
    *value == 0.
}

impl GroupShift {
    pub fn is_zero(&self) -> bool {
        self.lightness == 0.
            && self.chroma_scale == 0.
            && self.chroma_shift == 0.
            && self.shift_a == 0.
            && self.shift_b == 0.
            && self.hue_shift == 0.
            && (self.toward_hex.is_empty() || self.toward_amount == 0.)
            && self.surface_spread == 0.
    }
}

pub fn shift_hex(hex: &str, shift: &GroupShift) -> String {
    if !is_hex_color(hex) || shift.is_zero() {
        return hex.to_owned();
    }
    let mut lch = hex_to_oklch(hex);
    if shift.hue_shift != 0. {
        lch.h = (lch.h + shift.hue_shift + 3600.) % 360.;
    }
    lch.c = (lch.c * (1. + shift.chroma_scale)).max(0.);
    lch.c = (lch.c + shift.chroma_shift).max(0.);
    let mut lab = oklch_to_oklab(lch);
    if shift.lightness != 0. {
        lab.l = (lab.l + shift.lightness).clamp(0., 1.);
    }
    lab.a += shift.shift_a;
    lab.b += shift.shift_b;
    if shift.toward_amount > 0. && is_hex_color(&shift.toward_hex) {
        let target = hex_to_oklab(&shift.toward_hex);
        let t = shift.toward_amount.min(1.);
        lab.l += (target.l - lab.l) * t;
        lab.a += (target.a - lab.a) * t;
        lab.b += (target.b - lab.b) * t;
    }
    oklab_to_hex_gamut_safe(lab)
}

fn spread_surfaces(colors: &mut Colors, spread: f64, locked: &LockedKeys) {
    if spread == 0. {
        return;
    }
    let Some(bg) = colors.get("background").filter(|hex| is_hex_color(hex)) else {
        return;
    };
    let bg = hex_to_oklab(bg);
    let factor = (1. + spread).max(0.1);
    for key in ["darker_background", "dark_background", "lighter_background"] {
        if locked.get(key) == Some(&true) {
            continue;
        }
        if let Some(hex) = colors.get_mut(key).filter(|hex| is_hex_color(hex)) {
            let lab = hex_to_oklab(hex);
            *hex = oklab_to_hex_gamut_safe(Oklab {
                l: (bg.l + (lab.l - bg.l) * factor).clamp(0., 1.),
                a: bg.a + (lab.a - bg.a) * factor,
                b: bg.b + (lab.b - bg.b) * factor,
            });
        }
    }
}

fn shift_in_place(
    colors: &mut Colors,
    keys: &[impl AsRef<str>],
    shift: &GroupShift,
    locked: &LockedKeys,
) {
    for key in keys {
        let key = key.as_ref();
        if locked.get(key) != Some(&true)
            && let Some(hex) = colors.get_mut(key)
        {
            *hex = shift_hex(hex, shift);
        }
    }
}

pub fn shift_keys(
    base: &Colors,
    keys: &[impl AsRef<str>],
    shift: &GroupShift,
    locked: &LockedKeys,
) -> Colors {
    let mut colors = base.clone();
    if !shift.is_zero() {
        shift_in_place(&mut colors, keys, shift, locked);
        spread_surfaces(&mut colors, shift.surface_spread, locked);
    }
    colors
}

pub fn apply_group_shifts(base: &Colors, shifts: &GroupShifts, locked: &LockedKeys) -> Colors {
    let mut colors = base.clone();
    for group in GROUP_ORDER {
        if let Some(shift) = shifts.get(group).filter(|shift| !shift.is_zero()) {
            shift_in_place(&mut colors, keys_for_group(group).unwrap(), shift, locked);
            if matches!(group, GROUP_ALL | GROUP_SURFACES) {
                spread_surfaces(&mut colors, shift.surface_spread, locked);
            }
        }
    }
    colors
}
