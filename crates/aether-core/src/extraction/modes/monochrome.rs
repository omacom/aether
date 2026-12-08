use std::f64::consts::PI;

use crate::color::{contrast_ratio, hex_to_oklab, hex_to_oklch, oklab_to_hex};

use super::{
    ANSI_HUES, AnsiPalette, MIN_CONTRAST, MIN_FG_CONTRAST, comment_color, lch_hex,
    lightness_extremes,
};

pub(super) fn salient_chroma(colors: &[String]) -> f64 {
    if colors.is_empty() {
        return 0.;
    }
    let mut chroma: Vec<_> = colors.iter().map(|hex| hex_to_oklch(hex).c).collect();
    chroma.sort_unstable_by(f64::total_cmp);
    chroma[(0.9 * (chroma.len() - 1) as f64).round() as usize]
}

fn tint_hue(colors: &[String]) -> Option<f64> {
    let (mut sin, mut cos, mut chroma) = (0., 0., 0.);
    for hex in colors {
        let lch = hex_to_oklch(hex);
        if lch.c > 0.005 {
            let rad = lch.h * PI / 180.;
            sin += rad.sin() * lch.c;
            cos += rad.cos() * lch.c;
            chroma += lch.c;
        }
    }
    if chroma / (colors.len() as f64) < 0.008 {
        return None;
    }
    Some(((sin / chroma).atan2(cos / chroma) * 180. / PI + 360.) % 360.)
}

fn gray(l: f64) -> String {
    lch_hex(l, 0., 0.)
}

fn neutral_readable_l(bg: &str, light: bool) -> f64 {
    if light {
        let mut l = 0.80;
        while l >= 0.05 {
            if contrast_ratio(bg, &gray(l)) >= MIN_CONTRAST {
                return l;
            }
            l -= 0.01;
        }
        return 0.45;
    }
    let mut l = 0.20;
    while l <= 0.95 {
        if contrast_ratio(bg, &gray(l)) >= MIN_CONTRAST {
            return l;
        }
        l += 0.01;
    }
    0.55
}

fn ensure_headroom(bg: String, light: bool) -> String {
    let lch = hex_to_oklch(&bg);
    let readable = neutral_readable_l(&bg, light);
    if light && readable < 0.42 {
        lch_hex(0.95, lch.c.min(0.04), lch.h)
    } else if !light && readable > 0.60 {
        lch_hex(0.13, lch.c.min(0.06), lch.h)
    } else {
        bg
    }
}

fn accent_ramp(bg: &str, light: bool) -> [f64; 6] {
    let readable = neutral_readable_l(bg, light);
    let (start, step) = if light {
        let hi = readable - 0.02;
        (hi, -((hi - 0.16) / 5.).max(0.072))
    } else {
        let lo = readable + 0.02;
        (lo, ((0.92 - lo) / 5.).max(0.072))
    };
    let mut slot_l = [0.; 6];
    for (pos, slot) in [3, 0, 4, 1, 5, 2].into_iter().enumerate() {
        slot_l[slot] = (start + step * pos as f64).clamp(0.06, 0.97);
    }
    slot_l
}

pub(super) fn monochrome_palette(colors: &[String], light: bool, arc: f64) -> AnsiPalette {
    let (darkest, lightest) = lightness_extremes(colors);
    let Some(hue) = tint_hue(colors) else {
        return grayscale(darkest.1, lightest.1, light);
    };
    let (bg, fg) = if light {
        (lightest.0, darkest.0)
    } else {
        (darkest.0, lightest.0)
    };
    let lch = hex_to_oklch(bg);
    let bg = if light && lch.l < 0.75 {
        lch_hex(0.94, lch.c.min(0.04), lch.h)
    } else if !light && lch.l > 0.35 {
        lch_hex(0.14, lch.c.min(0.06), lch.h)
    } else {
        bg.to_owned()
    };
    let mut p = AnsiPalette::default();
    p[0] = ensure_headroom(bg, light);
    p[7] = if contrast_ratio(&p[0], fg) < MIN_FG_CONTRAST {
        let mut lab = hex_to_oklab(fg);
        lab.l = if hex_to_oklab(&p[0]).l < 0.5 {
            0.97
        } else {
            0.05
        };
        oklab_to_hex(lab)
    } else {
        fg.into()
    };
    let chroma = [0.09, 0.11, 0.13, 0.10, 0.12, 0.14];
    let bright_chroma = [0.11, 0.14, 0.16, 0.12, 0.15, 0.17];
    let scale = (salient_chroma(colors) / (chroma.iter().sum::<f64>() / 6.)).clamp(0.4, 1.);
    let lights = accent_ramp(&p[0], light);
    let bump = if light { -0.07 } else { 0.07 };
    for i in 0..6 {
        let delta = (ANSI_HUES[i] - hue + 540.) % 360. - 180.;
        let slot_hue = (hue + (delta / 180.) * arc + 360.) % 360.;
        p[i + 1] = lch_hex(lights[i], chroma[i] * scale, slot_hue);
        p[i + 9] = lch_hex(
            (lights[i] + bump).clamp(0.18, 0.96),
            bright_chroma[i] * scale,
            slot_hue,
        );
    }
    p[8] = comment_color(&p[0]);
    p[15] = if light {
        lch_hex(0.08, 0.03, hue)
    } else {
        lch_hex(0.97, 0.015, hue)
    };
    p
}

fn grayscale(darkest: f64, lightest: f64, light: bool) -> AnsiPalette {
    let mut p = AnsiPalette::default();
    let (bg, fg) = if light {
        (lightest.max(0.94), darkest.min(0.22))
    } else {
        (darkest.min(0.14), lightest.max(0.88))
    };
    p[0] = ensure_headroom(gray(bg), light);
    p[7] = gray(fg);
    let lights = accent_ramp(&p[0], light);
    let bump = if light { -0.06 } else { 0.06 };
    for (i, l) in lights.into_iter().enumerate() {
        p[i + 1] = gray(l);
        p[i + 9] = gray((l + bump).clamp(0.05, 0.97));
    }
    p[8] = comment_color(&p[0]);
    p[15] = gray(if light { 0.04 } else { 0.99 });
    p
}
