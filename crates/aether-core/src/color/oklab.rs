use super::{hex_to_rgb, rgb_to_hex};
use std::f64::consts::PI;

#[derive(Debug, Default, Clone, Copy, PartialEq)]
pub struct Oklab {
    pub l: f64,
    pub a: f64,
    pub b: f64,
}

#[derive(Debug, Default, Clone, Copy, PartialEq)]
pub struct Oklch {
    pub l: f64,
    pub c: f64,
    pub h: f64,
}

pub type OKLab = Oklab;
pub type OKLCH = Oklch;

pub(crate) fn srgb_to_linear(c: f64) -> f64 {
    if c <= 0.04045 {
        c / 12.92
    } else {
        ((c + 0.055) / 1.055).powf(2.4)
    }
}

fn linear_to_srgb(c: f64) -> f64 {
    if c <= 0.0031308 {
        12.92 * c
    } else {
        1.055 * c.powf(1.0 / 2.4) - 0.055
    }
}

pub fn rgb_to_oklab(rgb: [f64; 3]) -> Oklab {
    let [r, g, b] = rgb.map(|channel| srgb_to_linear(channel / 255.));
    let l = (0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b).cbrt();
    let m = (0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b).cbrt();
    let s = (0.0883024619 * r + 0.2164557844 * g + 0.6952417517 * b).cbrt();
    Oklab {
        l: 0.2104542553 * l + 0.7936177850 * m - 0.0040720468 * s,
        a: 1.9779984951 * l - 2.4285922050 * m + 0.4505937099 * s,
        b: 0.0259040371 * l + 0.7827717662 * m - 0.8086757660 * s,
    }
}

pub fn oklab_to_oklch(lab: Oklab) -> Oklch {
    let h = lab.b.atan2(lab.a) * 180. / PI;
    Oklch {
        l: lab.l,
        c: (lab.a * lab.a + lab.b * lab.b).sqrt(),
        h: if h < 0. { h + 360. } else { h },
    }
}

pub fn oklch_to_oklab(lch: Oklch) -> Oklab {
    let rad = lch.h * PI / 180.;
    Oklab {
        l: lch.l,
        a: lch.c * rad.cos(),
        b: lch.c * rad.sin(),
    }
}

fn linear_rgb(lab: Oklab) -> [f64; 3] {
    let l = lab.l + 0.3963377774 * lab.a + 0.2158037573 * lab.b;
    let m = lab.l - 0.1055613458 * lab.a - 0.0638541728 * lab.b;
    let s = lab.l - 0.0894841775 * lab.a - 1.2914855480 * lab.b;
    let (l, m, s) = (l * l * l, m * m * m, s * s * s);
    [
        4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
        -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
        -0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s,
    ]
}

fn in_gamut(rgb: [f64; 3]) -> bool {
    rgb.into_iter()
        .all(|channel| (-1e-6..=1. + 1e-6).contains(&channel))
}

pub fn oklab_to_rgb(lab: Oklab) -> [f64; 3] {
    linear_rgb(lab).map(|value| (linear_to_srgb(value.clamp(0., 1.)) * 255.).round())
}

pub fn oklab_to_hex(lab: Oklab) -> String {
    rgb_to_hex(oklab_to_rgb(lab))
}

pub fn oklch_to_hex(lch: Oklch) -> String {
    oklab_to_hex(oklch_to_oklab(lch))
}

pub fn oklab_to_hex_gamut_safe(mut lab: Oklab) -> String {
    if lab.l <= 0. {
        return String::from("#000000");
    }
    if lab.l >= 1. {
        return String::from("#ffffff");
    }
    if !in_gamut(linear_rgb(lab)) {
        let (mut lo, mut hi) = (0., 1.);
        for _ in 0..24 {
            let mid = (lo + hi) * 0.5;
            if in_gamut(linear_rgb(Oklab {
                a: lab.a * mid,
                b: lab.b * mid,
                ..lab
            })) {
                lo = mid;
            } else {
                hi = mid;
            }
        }
        lab.a *= lo;
        lab.b *= lo;
    }
    oklab_to_hex(lab)
}

pub fn oklch_to_hex_gamut_safe(lch: Oklch) -> String {
    oklab_to_hex_gamut_safe(oklch_to_oklab(lch))
}

pub fn hex_to_oklab(hex: &str) -> Oklab {
    rgb_to_oklab(hex_to_rgb(hex))
}

pub fn hex_to_oklch(hex: &str) -> Oklch {
    oklab_to_oklch(hex_to_oklab(hex))
}

pub fn oklab_distance(a: Oklab, b: Oklab) -> f64 {
    let (dl, da, db) = (a.l - b.l, a.a - b.a, a.b - b.b);
    (dl * dl + da * da + db * db).sqrt()
}
