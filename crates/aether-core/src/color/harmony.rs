use super::{Oklch, hex_to_oklch, oklch_to_hex_gamut_safe};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HarmonySwatch {
    pub label: &'static str,
    pub title: &'static str,
    pub delta: i32,
    pub hex: String,
}

pub fn harmony_swatches(hex: &str) -> Vec<HarmonySwatch> {
    let lch = hex_to_oklch(hex);
    [
        ("An−", "Analogous −30°", -30),
        ("Tri−", "Triad −120°", -120),
        ("Comp", "Complement 180°", 180),
        ("Tri+", "Triad +120°", 120),
        ("An+", "Analogous +30°", 30),
        ("Split−", "Split complement −150°", -150),
        ("Split+", "Split complement +150°", 150),
    ]
    .into_iter()
    .map(|(label, title, delta)| HarmonySwatch {
        label,
        title,
        delta,
        hex: oklch_to_hex_gamut_safe(Oklch {
            h: (lch.h + f64::from(delta)).rem_euclid(360.),
            ..lch
        }),
    })
    .collect()
}
