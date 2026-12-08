use super::{hex_to_rgb, rgb_to_hex};

#[derive(Debug, Default, Clone, Copy, PartialEq)]
pub struct Hsv {
    pub h: f64,
    pub s: f64,
    pub v: f64,
}

pub fn hex_to_hsv(hex: &str) -> Hsv {
    hex_to_hsv_with_hue(hex, 0.)
}

pub fn hex_to_hsv_with_hue(hex: &str, previous_hue: f64) -> Hsv {
    let [r, g, b] = hex_to_rgb(hex).map(|value| value / 255.);
    let max = r.max(g).max(b);
    let delta = max - r.min(g).min(b);
    let h = if delta == 0. {
        previous_hue
    } else if max == r {
        ((g - b) / delta).rem_euclid(6.) * 60.
    } else if max == g {
        ((b - r) / delta + 2.) * 60.
    } else {
        ((r - g) / delta + 4.) * 60.
    };
    Hsv {
        h,
        s: if max == 0. { 0. } else { delta / max * 100. },
        v: max * 100.,
    }
}

pub fn hsv_to_hex(hsv: Hsv) -> String {
    let s = (hsv.s / 100.).clamp(0., 1.);
    let v = (hsv.v / 100.).clamp(0., 1.);
    rgb_to_hex([5., 3., 1.].map(|n| {
        let k = (n + hsv.h.rem_euclid(360.) / 60.) % 6.;
        (v - v * s * k.min(4. - k).clamp(0., 1.)) * 255.
    }))
}
