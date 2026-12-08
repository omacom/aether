use std::f64::consts::PI;

use crate::color::{
    Oklch, contrast_ratio, hex_to_oklab, hex_to_oklch, oklab_distance, oklab_to_hex, oklch_to_hex,
};

use super::{
    ANSI_HUES, AnsiPalette, MIN_CONTRAST, MIN_FG_CONTRAST, finalize_palette, lch_hex,
    monochrome::salient_chroma,
};

fn hue_distance(a: f64, b: f64) -> f64 {
    let diff = (a - b).abs();
    if diff > 180. { 360. - diff } else { diff }
}

pub fn is_monochrome_image(colors: &[String]) -> bool {
    if colors.is_empty() {
        return false;
    }
    let mut chromatic = 0;
    let (mut sin, mut cos) = (0., 0.);
    for color in colors {
        let lch = hex_to_oklch(color);
        if lch.c < 0.04 {
            continue;
        }
        let rad = lch.h * PI / 180.;
        sin += rad.sin();
        cos += rad.cos();
        chromatic += 1;
    }
    (colors.len() - chromatic) as f64 / colors.len() as f64 > 0.6
        || (chromatic >= 4 && (sin * sin + cos * cos).sqrt() / chromatic as f64 > 0.85)
}

pub(super) fn monochrome_weighted(colors: &[String], weights: &[f64]) -> bool {
    if weights.is_empty() {
        return is_monochrome_image(colors);
    }
    let (mut achromatic, mut chromatic, mut sin, mut cos) = (0., 0., 0., 0.);
    for (i, color) in colors.iter().enumerate() {
        let weight = weights.get(i).copied().unwrap_or(0.);
        let lch = hex_to_oklch(color);
        if lch.c < 0.04 {
            achromatic += weight;
            continue;
        }
        let rad = lch.h * PI / 180.;
        chromatic += weight;
        sin += rad.sin() * weight;
        cos += rad.cos() * weight;
    }
    let total = achromatic + chromatic;
    total > 0. && (chromatic / total < 0.06 || (sin * sin + cos * cos).sqrt() / chromatic > 0.85)
}

fn by_lightness(colors: &[String], weights: &[f64], lightest: bool, used: &[bool]) -> usize {
    let (mut best_idx, mut best) = (0, f64::NEG_INFINITY);
    for (i, hex) in colors.iter().enumerate() {
        if used.get(i) == Some(&true) {
            continue;
        }
        let l = hex_to_oklab(hex).l;
        let extremity = if lightest { l } else { 1. - l };
        let score = extremity + 0.6 * weights.get(i).copied().unwrap_or(0.);
        if score > best {
            best = score;
            best_idx = i;
        }
    }
    best_idx
}

fn synthesize_bg(bg: &str, light: bool) -> String {
    let lch = hex_to_oklch(bg);
    if light && lch.l < 0.85 {
        lch_hex(0.94, lch.c.min(0.04), lch.h)
    } else if !light && lch.l > 0.20 {
        lch_hex(0.12, lch.c.min(0.05), lch.h)
    } else {
        bg.into()
    }
}

fn foreground(
    colors: &[String],
    weights: &[f64],
    light: bool,
    bg: &str,
    used: &[bool],
) -> (String, Option<usize>) {
    let first = by_lightness(colors, weights, !light, used);
    let initial = contrast_ratio(bg, &colors[first]);
    if initial >= MIN_FG_CONTRAST {
        return (colors[first].clone(), Some(first));
    }
    let (mut best, mut ratio) = (None, initial);
    for (i, hex) in colors.iter().enumerate() {
        if used[i] {
            continue;
        }
        let contrast = contrast_ratio(bg, hex);
        if contrast > ratio {
            best = Some(i);
            ratio = contrast;
        }
    }
    if let Some(best) = best.filter(|_| ratio >= MIN_CONTRAST) {
        return (colors[best].clone(), Some(best));
    }
    let mut lab = hex_to_oklab(&colors[first]);
    lab.l = if hex_to_oklab(bg).l < 0.5 { 0.97 } else { 0.05 };
    (oklab_to_hex(lab), None)
}

fn score(lch: Oklch, target: f64, light: bool) -> f64 {
    let hue = hue_distance(lch.h, target) * 2.;
    let chroma = if lch.c < 0.035 {
        80.
    } else if lch.c < 0.05 {
        40.
    } else if lch.c < 0.06 {
        15.
    } else if lch.c <= 0.20 {
        0.
    } else {
        (lch.c - 0.20) * 50.
    };
    let ideal = if light { 0.45 } else { 0.60 };
    let lightness = if lch.l < 0.25 {
        (0.25 - lch.l) * 200.
    } else if lch.l > 0.87 {
        (lch.l - 0.87) * 150.
    } else {
        (lch.l - ideal).abs() * 20.
    };
    hue + chroma + lightness
}

pub(super) fn best_match(hue: f64, pool: &[String], used: &[bool], light: bool) -> usize {
    let (mut best_idx, mut best_score) = (0, f64::INFINITY);
    for (i, hex) in pool.iter().enumerate() {
        if used[i] {
            continue;
        }
        let candidate = score(hex_to_oklch(hex), hue, light);
        if candidate < best_score {
            best_idx = i;
            best_score = candidate;
        }
    }
    best_idx
}

fn optimal_assignment(colors: &[String], mut used: Vec<bool>, light: bool) -> [usize; 6] {
    let lch: Vec<_> = colors.iter().map(|hex| hex_to_oklch(hex)).collect();
    let mut scores: [Vec<(usize, f64)>; 6] = ANSI_HUES.map(|hue| {
        lch.iter()
            .enumerate()
            .map(|(i, lch)| {
                (
                    i,
                    if used[i] {
                        f64::INFINITY
                    } else {
                        score(*lch, hue, light)
                    },
                )
            })
            .collect()
    });
    for scores in &mut scores {
        scores.sort_unstable_by(|a, b| a.1.total_cmp(&b.1));
    }
    let mut assigned = [None; 6];
    for _ in 0..6 {
        let (mut best, mut best_score) = (None, f64::INFINITY);
        for (slot, candidates) in scores.iter().enumerate() {
            if assigned[slot].is_some() {
                continue;
            }
            if let Some(&(i, score)) = candidates.iter().find(|&&(i, _)| !used[i])
                && score < best_score
            {
                best = Some((slot, i));
                best_score = score;
            }
        }
        let Some((slot, i)) = best else { break };
        assigned[slot] = Some(i);
        used[i] = true;
    }
    assigned.map(|value| value.unwrap_or(0))
}

pub(super) fn extract_hues(colors: &[String], weights: &[f64], light: bool) -> AnsiPalette {
    let top = colors.len().min(12);
    let bg_index = by_lightness(&colors[..top], weights, light, &[]);
    let bg = synthesize_bg(&colors[bg_index], light);
    let mut used = vec![false; colors.len()];
    used[bg_index] = true;
    let (fg, fg_index) = foreground(colors, weights, light, &bg, &used);
    if let Some(index) = fg_index {
        used[index] = true;
    }
    let mut p = AnsiPalette::default();
    p[0] = bg;
    p[7] = fg;
    for (i, index) in optimal_assignment(colors, used, light)
        .into_iter()
        .enumerate()
    {
        p[i + 1].clone_from(&colors[index]);
    }
    p
}

fn supported_clusters(colors: &[String], weights: &[f64]) -> Vec<f64> {
    let (mut sum, mut sin, mut cos) = ([0.; 12], [0.; 12], [0.; 12]);
    for (i, hex) in colors.iter().enumerate() {
        let lch = hex_to_oklch(hex);
        if lch.c < 0.04 {
            continue;
        }
        let w = weights.get(i).copied().unwrap_or(1. / colors.len() as f64);
        let bin = (lch.h / 30.) as usize % 12;
        let rad = lch.h * PI / 180.;
        sum[bin] += w;
        sin[bin] += rad.sin() * w;
        cos[bin] += rad.cos() * w;
    }
    (0..12)
        .filter(|&bin| sum[bin] >= 0.025)
        .map(|bin| (sin[bin].atan2(cos[bin]) * 180. / PI + 360.) % 360.)
        .collect()
}

pub(super) fn chromatic_palette(colors: &[String], weights: &[f64], light: bool) -> AnsiPalette {
    let mut p = extract_hues(colors, weights, light);
    let target = (salient_chroma(colors) * 0.85).clamp(0.05, 0.16);
    let clusters = supported_clusters(colors, weights);
    for i in 1..=6 {
        let mut lch = hex_to_oklch(&p[i]);
        let gray = lch.c < 0.03;
        if gray || !clusters.iter().any(|&hue| hue_distance(lch.h, hue) <= 30.) {
            if let Some(&hue) = clusters.iter().min_by(|&&a, &&b| {
                hue_distance(a, ANSI_HUES[i - 1]).total_cmp(&hue_distance(b, ANSI_HUES[i - 1]))
            }) {
                lch.h = hue;
            } else if gray {
                lch.c = 0.;
            }
        }
        if lch.c > 0. && lch.c < target {
            lch.c = target;
        }
        p[i] = oklch_to_hex(lch);
    }
    for i in 1..=6 {
        for j in (i + 1)..=6 {
            if oklab_distance(hex_to_oklab(&p[i]), hex_to_oklab(&p[j])) < 0.05 {
                let mut lch = hex_to_oklch(&p[j]);
                lch.l = if light {
                    (lch.l - 0.10).clamp(0.20, 0.85)
                } else {
                    (lch.l + 0.10).clamp(0.30, 0.92)
                };
                p[j] = oklch_to_hex(lch);
            }
        }
    }
    finalize_palette(&mut p);
    p
}
