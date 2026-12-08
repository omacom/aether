use rune::{Color, Cursor, El, ElementShader, Live, el};

use crate::widgets::ElExt;
use crate::{
    shaders::FIELD_SPEC,
    tokens::{R_SWATCH, Studio, shadows},
};

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum FieldMode {
    OklchLc = 2,
    HsvSv = 3,
    Spectrum = 4,
}

pub const INSET: f32 = 8.0;

pub fn plot([fx, fy]: [f32; 2], [w, h]: [f32; 2]) -> [f32; 2] {
    [INSET + fx.clamp(0.0, 1.0) * (w - 2.0 * INSET), INSET + fy.clamp(0.0, 1.0) * (h - 2.0 * INSET)]
}

pub fn unplot([x, y]: [f32; 2], [w, h]: [f32; 2]) -> [f32; 2] {
    [((x - INSET) / (w - 2.0 * INSET)).clamp(0.0, 1.0), ((y - INSET) / (h - 2.0 * INSET)).clamp(0.0, 1.0)]
}

pub const GAMUT_EDGE: u32 = 1;
pub const CONTOURS: u32 = 2;

pub struct FieldLive<'a> {
    pub hue: &'a Live<f32>,
    pub l_ref: &'a Live<f32>,
    pub partner: &'a Live<Color>,
}

pub struct Field<'a> {
    pub key: String,
    pub mode: FieldMode,
    pub size: [f32; 2],
    pub c_max: f32,
    pub flags: u32,
    pub live: FieldLive<'a>,
    pub fallback: (Color, Color),
}

impl Field<'_> {
    pub fn build(self, st: &Studio, overlay: Vec<El>) -> El {
        let [w, h] = self.size;
        let shader = ElementShader::new(&*FIELD_SPEC)
            .uniform_f32(self.mode as u32 as f32)
            .live_f32(self.live.hue)
            .uniform_f32(self.c_max)
            .uniform_f32(0.0)
            .uniform_f32(1.0)
            .uniform_f32(crate::sync::AB_RANGE as f32)
            .live_f32(self.live.l_ref)
            .uniform_f32(self.flags as f32)
            .live_color(self.live.partner)
            .uniform_color(st.well)
            .uniform_f32(INSET);
        let paint = el()
            .pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0))
            .gradient(self.fallback.0, self.fallback.1)
            .when(crate::shaders::enabled(), |e| e.shader(shader));
        let frame = el()
            .key(self.key)
            .size(w, h)
            .fill(st.input)
            .radius(R_SWATCH)
            .continuous_corners()
            .clip_rounded(R_SWATCH)
            .cursor(Cursor::Crosshair)
            .role("slider")
            .focusable(true)
            .child(paint)
            .children(overlay);
        shadows(frame, st.sh_well())
    }
}

pub fn handle_ring(size: f32) -> El {
    el().size(size, size)
        .radius(size / 2.0)
        .border(2.0, Color::WHITE)
        .outline(1.0, 0.0, Color::BLACK.alpha(0.55))
}

pub fn tick_chip(text: &rune::LiveText, alpha: &Live<f32>, st: &Studio, left: bool) -> El {
    let chip = el()
        .px(4.0)
        .py(2.0)
        .radius(crate::tokens::R_THUMB)
        .fill(st.scrim)
        .live_opacity(alpha)
        .child(rune::text("ΔL +0.000").font(crate::tokens::MONO_S).color(Color::WHITE).live_text(text));
    if left {
        chip.pin(Some(6.0), None, None, Some(6.0))
    } else {
        chip.pin(None, None, Some(6.0), Some(6.0))
    }
}
