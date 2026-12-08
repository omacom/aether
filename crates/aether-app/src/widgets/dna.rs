use aether_core::color::Colors;
use rune::{El, el, row};

use crate::{
    bus::Bus,
    color_math::{color, get},
    motion,
    palette_meta::DNA_SEGMENTS,
};

pub enum Dna<'a> {
    Live(&'a Bus),
    Static(&'a Colors),
}

pub fn dna(src: Dna<'_>, w: f32, h: f32, radius: f32) -> El {
    let mut bar = row().size(w, h).clip_rounded(radius);
    if radius > 0.0 {
        bar = bar.radius(radius).continuous_corners();
    }
    for (key, share) in DNA_SEGMENTS {
        let seg = el().h_full().w(0.0).grow(*share);
        bar = bar.child(match &src {
            Dna::Live(bus) => seg.live_fill(bus.key(key).smooth(motion::COLOR)),
            Dna::Static(colors) => seg.fill(color(get(colors, key))),
        });
    }
    bar
}
