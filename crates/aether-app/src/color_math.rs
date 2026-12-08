use aether_core::color::{
    Colors, Oklch, contrast_ratio, hex_to_oklab, hex_to_oklch, oklab_to_hex_gamut_safe, oklch_to_hex_gamut_safe,
};
use rune::Color;

pub fn color(hex: &str) -> Color {
    rune::color::hex(hex).unwrap_or(Color::BLACK)
}

pub fn get<'a>(colors: &'a Colors, key: &str) -> &'a str {
    colors.get(key).map(String::as_str).unwrap_or("#808080")
}

pub fn col(colors: &Colors, key: &str) -> Color {
    color(get(colors, key))
}

pub fn mix_hex(a: &str, b: &str, t: f64) -> String {
    let (x, y) = (hex_to_oklab(a), hex_to_oklab(b));
    oklab_to_hex_gamut_safe(aether_core::color::Oklab {
        l: x.l + (y.l - x.l) * t,
        a: x.a + (y.a - x.a) * t,
        b: x.b + (y.b - x.b) * t,
    })
}

pub fn lch(l: f64, c: f64, h: f64) -> String {
    oklch_to_hex_gamut_safe(Oklch { l: l.clamp(0.0, 1.0), c: c.max(0.0), h: h.rem_euclid(360.0) })
}

pub fn ratio(a: &str, b: &str) -> f64 {
    contrast_ratio(a, b)
}

pub fn fmt_ratio(r: f64) -> String {
    format!("{:.1}", (r * 10.0 + 1e-9).floor() / 10.0)
}

pub fn grade_ink(ratio: f64, studio: &crate::tokens::Studio) -> Color {
    if ratio >= 4.5 {
        studio.pass
    } else if ratio >= 3.0 {
        studio.warn
    } else {
        studio.fail
    }
}

/// HSL as (hue°, saturation 0..1, lightness 0..1); greys keep `held_hue`.
pub fn hex_to_hsl(hex: &str, held_hue: f64) -> (f64, f64, f64) {
    let hsv = aether_core::color::hex_to_hsv_with_hue(hex, held_hue);
    let (v, sv) = (hsv.v / 100.0, hsv.s / 100.0);
    let l = v * (1.0 - sv / 2.0);
    let s = if l <= 0.0 || l >= 1.0 { 0.0 } else { (v - l) / l.min(1.0 - l) };
    (hsv.h, s, l)
}

pub fn hsl_to_hex(h: f64, s: f64, l: f64) -> String {
    let (s, l) = (s.clamp(0.0, 1.0), l.clamp(0.0, 1.0));
    let v = l + s * l.min(1.0 - l);
    let sv = if v <= 0.0 { 0.0 } else { 2.0 * (1.0 - l / v) };
    aether_core::color::hsv_to_hex(aether_core::color::Hsv { h, s: sv * 100.0, v: v * 100.0 })
}

pub fn hue_of(hex: &str) -> f64 {
    hex_to_oklch(hex).h
}

pub fn chroma_weighted_hue(colors: &Colors, keys: &[&str]) -> f64 {
    let (mut x, mut y) = (0.0, 0.0);
    for key in keys {
        let lab = hex_to_oklab(get(colors, key));
        x += lab.a;
        y += lab.b;
    }
    if x.abs() + y.abs() < 1e-6 { 60.0 } else { y.atan2(x).to_degrees().rem_euclid(360.0) }
}

pub fn mean_l(colors: &Colors, keys: &[&str]) -> f64 {
    if keys.is_empty() {
        return 0.6;
    }
    keys.iter().map(|k| hex_to_oklab(get(colors, k)).l).sum::<f64>() / keys.len() as f64
}

pub fn max_c(colors: &Colors, keys: &[&str]) -> f64 {
    keys.iter().map(|k| hex_to_oklch(get(colors, k)).c).fold(0.0, f64::max)
}

pub fn tone_c_max(colors: &Colors, keys: &[&str]) -> f64 {
    let raw = (1.25 * max_c(colors, keys)).max(0.16);
    ((raw / 0.02).ceil() * 0.02).min(0.37)
}

pub fn fmt_signed(v: f64, digits: usize) -> String {
    let s = format!("{:+.*}", digits, v);
    s.replace('-', "−")
}

pub fn fmt_pct(v: f64) -> String {
    let p = (v * 100.0).round() as i64;
    if p < 0 { format!("−{}%", -p) } else { format!("+{p}%") }
}

pub fn fmt_oklch(hex: &str) -> String {
    let c = hex_to_oklch(hex);
    format!("{:.3} {:.3} {:.1}", c.l, c.c, c.h)
}

pub fn fmt_rgb(hex: &str) -> String {
    let [r, g, b] = aether_core::color::hex_to_rgb(hex);
    format!("{} {} {}", r.round(), g.round(), b.round())
}

pub fn parse_oklch(text: &str) -> Option<String> {
    let parts: Vec<f64> = text
        .split(|c: char| c.is_whitespace() || c == ',')
        .filter(|p| !p.is_empty())
        .map(|p| p.trim_end_matches('°').parse::<f64>())
        .collect::<Result<_, _>>()
        .ok()?;
    let [l, c, h] = parts.as_slice() else { return None };
    let l = if *l > 1.0 { l / 100.0 } else { *l };
    Some(lch(l, *c, *h))
}

pub fn parse_rgb(text: &str) -> Option<String> {
    let parts: Vec<f64> = text
        .split(|c: char| c.is_whitespace() || c == ',')
        .filter(|p| !p.is_empty())
        .map(str::parse::<f64>)
        .collect::<Result<_, _>>()
        .ok()?;
    let [r, g, b] = parts.as_slice() else { return None };
    if [r, g, b].iter().any(|v| !(0.0..=255.0).contains(*v)) {
        return None;
    }
    Some(aether_core::color::rgb_to_hex([*r, *g, *b]))
}

pub fn parse_hex(text: &str) -> Option<String> {
    let t = text.trim().to_ascii_lowercase();
    let t = if t.starts_with('#') { t } else { format!("#{t}") };
    aether_core::color::is_hex_color(&t).then_some(t)
}

pub fn mean_delta_e(a: &Colors, b: &Colors) -> f64 {
    let keys = aether_core::color::ALL_CANONICAL_KEYS;
    keys.iter().map(|k| aether_core::color::delta_e76(get(a, k), get(b, k))).sum::<f64>() / keys.len() as f64
}

pub fn spill_color(dominants: &[(String, f32)], accent: &str, well_l: f64) -> String {
    let top: Vec<_> = dominants.iter().take(3).collect();
    let total: f32 = top.iter().map(|(_, w)| *w).sum();
    let (l, a, b) = if top.is_empty() || total <= 0.0 {
        let lab = hex_to_oklab(accent);
        (lab.l, lab.a, lab.b)
    } else {
        top.iter().fold((0.0, 0.0, 0.0), |acc, (hex, w)| {
            let lab = hex_to_oklab(hex);
            let w = f64::from(*w / total);
            (acc.0 + lab.l * w, acc.1 + lab.a * w, acc.2 + lab.b * w)
        })
    };
    let c = (a * a + b * b).sqrt();
    let h = b.atan2(a).to_degrees();
    lch(l.clamp(well_l - 0.03, well_l + 0.03), (c * 0.25).min(0.02), h)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_readout_formats() {
        assert_eq!(parse_hex("9B6D00").as_deref(), Some("#9b6d00"));
        assert_eq!(parse_rgb("155 109 0").as_deref(), Some("#9b6d00"));
        assert!(parse_oklch("0.560 0.121 82.4").is_some());
        assert!(parse_rgb("300 0 0").is_none());
    }

    #[test]
    fn signed_formats_use_true_minus() {
        assert_eq!(fmt_signed(-0.004, 3), "−0.004");
        assert_eq!(fmt_pct(0.12), "+12%");
    }
}
