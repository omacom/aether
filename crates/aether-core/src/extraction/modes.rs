mod chromatic;
mod monochrome;
mod styles;

use crate::color::{Oklch, contrast_ratio, hex_to_oklch, oklch_to_hex};

use super::AnsiPalette;
use chromatic::{chromatic_palette, monochrome_weighted};
use monochrome::monochrome_palette;
use styles::{analogous_palette, material_palette, mood_spec, scheme_palette, styled_palette};

pub const EXTRACTION_MODES: [&str; 23] = [
    "normal",
    "muted",
    "pastel",
    "material",
    "bright",
    "colorful",
    "monochromatic",
    "analogous",
    "complementary",
    "split-complementary",
    "triadic",
    "tetradic",
    "earthtone",
    "forest",
    "ocean",
    "sunset",
    "fire",
    "midnight",
    "aurora",
    "neon",
    "vaporwave",
    "high-contrast",
    "duotone",
];
const ANSI_HUES: [f64; 6] = [29.2, 139.1, 111.3, 266.7, 326.4, 194.8];
const MIN_CONTRAST: f64 = 4.5;
const MIN_FG_CONTRAST: f64 = 7.0;

pub fn generate_palette_by_mode(
    colors: &[String],
    weights: &[f64],
    light: bool,
    mode: &str,
) -> AnsiPalette {
    if colors.is_empty() {
        return AnsiPalette::default();
    }
    match mode {
        "monochromatic" => monochrome_palette(colors, light, 28.),
        "analogous" => analogous_palette(colors, light),
        "complementary" | "triadic" | "split-complementary" | "tetradic" | "duotone" => {
            scheme_palette(colors, light, mode)
        }
        "material" => material_palette(colors, light),
        "muted" | "pastel" | "bright" | "colorful" | "high-contrast" => {
            styled_palette(colors, light, mode)
        }
        _ => {
            if let Some(spec) = mood_spec(mode) {
                return spec.palette(colors, light);
            }
            if monochrome_weighted(colors, weights) {
                monochrome_palette(colors, light, 46.)
            } else {
                chromatic_palette(colors, weights, light)
            }
        }
    }
}

pub use chromatic::is_monochrome_image;

pub fn is_dark_color(hex: &str) -> bool {
    crate::color::hex_to_oklab(hex).l < 0.5
}

fn lch_hex(l: f64, c: f64, h: f64) -> String {
    oklch_to_hex(Oklch { l, c, h })
}

pub(super) fn normalize_brightness(mut palette: AnsiPalette) -> AnsiPalette {
    enforce_contrast(&mut palette, MIN_CONTRAST);
    palette
}

fn finalize_palette(p: &mut AnsiPalette) {
    p[8] = comment_color(&p[0]);
    for i in 1..=6 {
        p[i + 8] = bright_version(&p[i]);
    }
    p[15] = bright_version(&p[7]);
    enforce_contrast(p, MIN_CONTRAST);
}

fn enforce_contrast(p: &mut AnsiPalette, threshold: f64) {
    for i in 1..=6 {
        if contrast_ratio(&p[0], &p[i]) < threshold {
            p[i] = boost_contrast(&p[i], &p[0], threshold);
            p[i + 8] = bright_version(&p[i]);
        }
    }
}

fn bright_version(hex: &str) -> String {
    let lch = hex_to_oklch(hex);
    let (l, c) = if lch.l >= 0.78 {
        (
            (lch.l + 0.04).min(0.94),
            (lch.c + 0.04).max(lch.c * 1.3).min(0.32),
        )
    } else {
        let boost = ((0.92 - lch.l) * 0.6).clamp(0.04, 0.12);
        ((lch.l + boost).min(0.92), (lch.c * 1.1).min(0.30))
    };
    lch_hex(l, c, lch.h)
}

fn boost_contrast(hex: &str, bg: &str, ratio: f64) -> String {
    let mut lch = hex_to_oklch(hex);
    let dark = is_dark_color(bg);
    while if dark { lch.l < 0.95 } else { lch.l > 0.05 } {
        lch.l += if dark { 0.03 } else { -0.03 };
        let candidate = oklch_to_hex(lch);
        if contrast_ratio(bg, &candidate) >= ratio {
            return candidate;
        }
    }
    oklch_to_hex(lch)
}

fn comment_color(bg: &str) -> String {
    let bg_lch = hex_to_oklch(bg);
    let dark = bg_lch.l < 0.5;
    let mut l = if dark {
        (bg_lch.l + 0.30).min(1.)
    } else {
        (bg_lch.l - 0.30).max(0.)
    };
    let mut hex = lch_hex(l, 0.01, bg_lch.h);
    while contrast_ratio(bg, &hex) < 3. && if dark { l < 0.95 } else { l > 0.05 } {
        l += if dark { 0.05 } else { -0.05 };
        hex = lch_hex(l, 0.01, bg_lch.h);
    }
    hex
}

fn dominant_hue(colors: &[String]) -> f64 {
    let mut best = Oklch::default();
    for hex in colors {
        let lch = hex_to_oklch(hex);
        if lch.c > best.c {
            best = lch;
        }
    }
    best.h
}

fn lightness_extremes(colors: &[String]) -> ((&str, f64), (&str, f64)) {
    let mut sorted: Vec<_> = colors
        .iter()
        .map(|hex| (hex.as_str(), crate::color::hex_to_oklab(hex).l))
        .collect();
    sorted.sort_by(|a, b| a.1.total_cmp(&b.1));
    (sorted[0], sorted[sorted.len() - 1])
}
