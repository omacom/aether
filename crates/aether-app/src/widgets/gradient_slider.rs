use std::f32::consts::FRAC_PI_2;

use rune::{Color, Cursor, Drag, El, ElementShader, LiveText, Tx, el, row, text};

use crate::{
    bus::SliderLive,
    shaders::RAMP_SPEC,
    state::State,
    tokens::{self, R_THUMB, Studio},
};

pub fn fill_y(compact: bool) -> f32 {
    if compact { 21.0 } else { 22.0 }
}

pub struct Slider<'a> {
    pub key: String,
    pub label: Option<&'static str>,
    pub value: Option<&'a LiveText>,
    pub lane: &'a SliderLive,
    pub n: usize,
    pub lanes: usize,
    pub width: f32,
    pub compact: bool,
    pub notch: Option<f32>,
    pub fallback: Vec<Color>,
    pub enabled: bool,
    pub dragging: bool,
    pub help: Option<String>,
}

impl Slider<'_> {
    pub fn build(self, st: &Studio, on_drag: impl Fn(&mut State, &mut Drag, &mut Tx) + 'static) -> El {
        let strip = self.label.is_none();
        let track_h = if strip { 14.0 } else { 12.0 };
        let hit_h = if strip { 20.0 } else if self.compact { 22.0 } else { 24.0 };
        let track_y = (hit_h - track_h) / 2.0;
        let w = self.width;

        let mut shader = ElementShader::new(&*RAMP_SPEC)
            .uniform_f32(self.n as f32)
            .uniform_f32(self.lanes as f32)
            .uniform_f32(0.0)
            .uniform_f32(0.0);
        for stop in self.lane.stops.iter().take(self.n * self.lanes) {
            shader = shader.live_color(stop);
        }
        let stops: Vec<(f32, Color)> = if self.enabled {
            let last = self.fallback.len().saturating_sub(1).max(1) as f32;
            self.fallback.iter().enumerate().map(|(i, c)| (i as f32 / last, *c)).collect()
        } else {
            vec![(0.0, st.input), (1.0, st.input)]
        };
        let mut track = el()
            .absolute(0.0, track_y)
            .size(w, track_h)
            .radius(track_h / 2.0)
            .clip_rounded(track_h / 2.0)
            .linear_gradient(FRAC_PI_2, stops);
        if self.enabled && crate::shaders::enabled() {
            track = track.shader(shader);
        }
        let rim = el().absolute(0.0, track_y).size(w, track_h).radius(track_h / 2.0).border(1.0, st.track_rim());

        let mut hit = el().key(self.key.clone()).size(w, hit_h).child(track).child(rim);
        if let Some(n) = self.notch {
            hit = hit.child(el().absolute((n * w - 0.5).round(), track_y - 2.0).size(1.0, track_h + 4.0).fill(st.ink_3));
            if self.enabled {
                hit = hit.child(el().absolute(0.0, 0.0).size(0.0, 0.0).fill(st.ink).live_rect(&self.lane.fill));
            }
        }
        if self.enabled {
            let thumb = el()
                .absolute(0.0, track_y + track_h / 2.0 - 9.0)
                .size(18.0, 18.0)
                .radius(R_THUMB)
                .continuous_corners()
                .border(3.0, st.ring_a)
                .outline(if self.dragging { 2.0 } else { 1.0 }, 0.0, st.ring_b)
                .live_offset(&self.lane.thumb);
            hit = hit.child(thumb);
            hit = hit
                .cursor(Cursor::Pointer)
                .focusable(true)
                .role("slider")
                .press_on_down()
                .drag_threshold(0.0)
                .on_drag(on_drag);
        }
        if let Some(h) = self.help {
            hit = hit.help(h);
        }

        if strip {
            return hit;
        }
        let head = row()
            .h(14.0)
            .w(w)
            .items_center()
            .justify_between()
            .child(text(self.label.unwrap_or_default()).font(tokens::LABEL).color(st.ink_2))
            .child(match self.value {
                Some(v) => text("+0.000°").font(tokens::MONO).align(rune::Align::End).color(st.ink).live_text(v),
                None => el(),
            });
        let row_h = if self.compact { 36.0 } else { 40.0 };
        let mut col = rune::col().key(format!("{}/row", self.key)).w(w).h(row_h).child(head).child(hit.mt(if self.compact { 0.0 } else { 2.0 }));
        if !self.enabled {
            col = col.opacity(0.35);
        }
        col
    }
}
