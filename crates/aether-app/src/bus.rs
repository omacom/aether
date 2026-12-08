use aether_core::color::ALL_CANONICAL_KEYS;
use rune::{Color, Live, LiveShape, LiveText, Shape};

pub const KEYS: usize = 27;
pub const RAMP_MAX: usize = 13;

pub fn key_index(key: &str) -> Option<usize> {
    ALL_CANONICAL_KEYS.iter().position(|k| *k == key)
}

pub fn canonical(key: &str) -> Option<&'static str> {
    key_index(key).map(|i| ALL_CANONICAL_KEYS[i])
}

#[derive(Clone)]
pub struct SliderLive {
    pub stops: Vec<Live<Color>>,
    pub thumb: Live<[f32; 2]>,
    pub fill: Live<[f32; 4]>,
    pub value: LiveText,
}

impl SliderLive {
    fn new(stops: usize) -> Self {
        SliderLive {
            stops: (0..stops).map(|_| Live::new(Color::BLACK)).collect(),
            thumb: Live::new([0.0, 0.0]),
            fill: Live::new([0.0, 0.0, 0.0, 0.0]),
            value: LiveText::new(""),
        }
    }
}

#[derive(Clone)]
pub struct Bus {
    pub key: Vec<Live<Color>>,
    /// The palette as the app on stage sees it: `key` with that app's overrides on top.
    pub app: Vec<Live<Color>>,
    pub app_hex: Vec<LiveText>,
    pub app_ink: Vec<Live<Color>>,
    pub hex: Vec<LiveText>,
    pub ink: Vec<Live<Color>>,
    pub punct: Live<Color>,
    pub cursorline: Live<Color>,
    pub mat: Live<Color>,
    pub spill: Live<Color>,
    pub border: [Live<Color>; 4],
    pub inactive_border: Live<Color>,
    pub sweep: Live<Color>,
    pub target: Live<Color>,
    pub tally: Live<f32>,
    pub handle: Live<[f32; 2]>,
    pub ticks: [LiveText; 2],
    pub tick_alpha: [Live<f32>; 2],
    pub field_hue: Live<f32>,
    pub field_l: Live<f32>,
    pub sliders: [SliderLive; 4],
    pub hue: SliderLive,
    pub puck: Live<[f32; 2]>,
    pub insp_hue: Live<f32>,
    pub insp_sat: Live<f32>,
    pub insp_ratio: LiveText,
    pub insp_detail: LiveText,
    pub insp_grade: LiveText,
    pub insp_grade_ink: Live<Color>,
    pub partner: Live<Color>,
    pub readouts: [LiveText; 3],
    pub spec_ratio: [LiveText; 5],
    pub spec_dot: [Live<Color>; 5],
    pub fg_ratio: LiveText,
    pub fg_grade: LiveText,
    pub fg_grade_ink: Live<Color>,
    pub readout_hex: LiveText,
    pub readout_ratio: LiveText,
    pub stairs: LiveShape,
}

impl Default for Bus {
    fn default() -> Self {
        let c = || Live::new(Color::BLACK);
        Bus {
            key: (0..KEYS).map(|_| c()).collect(),
            app: (0..KEYS).map(|_| c()).collect(),
            app_hex: (0..KEYS).map(|_| LiveText::new("")).collect(),
            app_ink: (0..KEYS).map(|_| c()).collect(),
            hex: (0..KEYS).map(|_| LiveText::new("")).collect(),
            ink: (0..KEYS).map(|_| c()).collect(),
            punct: c(),
            cursorline: c(),
            mat: c(),
            spill: c(),
            border: std::array::from_fn(|_| c()),
            inactive_border: c(),
            sweep: Live::new(Color::TRANSPARENT),
            target: c(),
            tally: Live::new(0.55),
            handle: Live::new([0.0, 0.0]),
            ticks: std::array::from_fn(|_| LiveText::new("")),
            tick_alpha: std::array::from_fn(|_| Live::new(0.0)),
            field_hue: Live::new(0.0),
            field_l: Live::new(0.6),
            sliders: std::array::from_fn(|_| SliderLive::new(RAMP_MAX)),
            hue: SliderLive::new(RAMP_MAX),
            puck: Live::new([0.0, 0.0]),
            insp_hue: Live::new(0.0),
            insp_sat: Live::new(1.0),
            insp_ratio: LiveText::new(""),
            insp_detail: LiveText::new(""),
            insp_grade: LiveText::new(""),
            insp_grade_ink: c(),
            partner: c(),
            readouts: std::array::from_fn(|_| LiveText::new("")),
            spec_ratio: std::array::from_fn(|_| LiveText::new("")),
            spec_dot: std::array::from_fn(|_| c()),
            fg_ratio: LiveText::new(""),
            fg_grade: LiveText::new(""),
            fg_grade_ink: c(),
            readout_hex: LiveText::new(""),
            readout_ratio: LiveText::new(""),
            stairs: LiveShape::new(Shape::new()),
        }
    }
}

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum How {
    Glide,
    Track,
    Snap,
}

pub fn put<T: rune::live::LiveValue>(live: &Live<T>, value: T, how: How) {
    match how {
        How::Glide => {
            live.set(value);
        }
        How::Track | How::Snap => {
            live.snap(value);
        }
    }
}

impl Bus {
    pub fn key(&self, key: &str) -> &Live<Color> {
        &self.key[key_index(key).unwrap_or(2)]
    }

    pub fn app_key(&self, key: &str) -> &Live<Color> {
        &self.app[key_index(key).unwrap_or(2)]
    }

    pub fn app_hex(&self, key: &str) -> &LiveText {
        &self.app_hex[key_index(key).unwrap_or(2)]
    }

    pub fn app_ink(&self, key: &str) -> &Live<Color> {
        &self.app_ink[key_index(key).unwrap_or(2)]
    }

    pub fn hex(&self, key: &str) -> &LiveText {
        &self.hex[key_index(key).unwrap_or(2)]
    }

    pub fn ink(&self, key: &str) -> &Live<Color> {
        &self.ink[key_index(key).unwrap_or(2)]
    }
}
