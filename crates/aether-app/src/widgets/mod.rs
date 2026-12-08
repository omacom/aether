pub mod dna;
pub mod field2d;
pub mod gradient_slider;
pub mod swatch;

use rune::{Color, Cursor, El, Icon, Tx, el, row, text};

use crate::{
    motion,
    state::State,
    tokens::{self, R_SEG, R_WELL, Studio, shadows},
};

pub trait ElExt: Sized {
    fn when(self, cond: bool, f: impl FnOnce(Self) -> Self) -> Self;
}

impl ElExt for El {
    fn when(self, cond: bool, f: impl FnOnce(Self) -> Self) -> Self {
        if cond { f(self) } else { self }
    }
}

pub fn ic(icon: &'static Icon, size: f32, c: Color) -> El {
    rune::icon(icon, size).color(c)
}

pub fn app_logo(s: &State, st: &Studio, app: &str, size: f32) -> El {
    match s.logos.get(app) {
        Some(px) => el().size(size, size).pixels_fit(px, rune::SurfaceFit::Fit),
        None => ic(crate::assets::app_logo(app), size, st.ink),
    }
}

pub fn rim(e: El, st: &Studio) -> El {
    e.border_gradient(1.0, st.rim_top, st.rim_bottom)
}

pub fn ring(e: El, st: &Studio) -> El {
    e.border(2.0, st.ring_a).outline(1.0, 0.0, st.ring_b)
}

pub fn dot(size: f32, c: Color) -> El {
    el().size(size, size).radius(size / 2.0).fill(c)
}

pub fn label(s: impl Into<String>, style: rune::TextStyle, c: Color) -> El {
    text(s.into()).font(style).color(c)
}

pub struct Button {
    key: String,
    label: Option<String>,
    icon: Option<&'static Icon>,
    h: f32,
    enabled: bool,
    help: Option<String>,
    trailing: Option<El>,
    grow: bool,
}

impl Button {
    pub fn new(key: impl Into<String>) -> Button {
        Button { key: key.into(), label: None, icon: None, h: 32.0, enabled: true, help: None, trailing: None, grow: false }
    }

    pub fn label(mut self, s: impl Into<String>) -> Self {
        self.label = Some(s.into());
        self
    }

    pub fn icon(mut self, i: &'static Icon) -> Self {
        self.icon = Some(i);
        self
    }

    pub fn h(mut self, h: f32) -> Self {
        self.h = h;
        self
    }

    pub fn enabled(mut self, on: bool) -> Self {
        self.enabled = on;
        self
    }

    pub fn help(mut self, s: impl Into<String>) -> Self {
        self.help = Some(s.into());
        self
    }

    pub fn trailing(mut self, e: El) -> Self {
        self.trailing = Some(e);
        self
    }

    pub fn grow(mut self) -> Self {
        self.grow = true;
        self
    }

    pub fn secondary(self, st: &Studio, f: impl Fn(&mut State, &mut Tx) + 'static) -> El {
        let ink = if self.enabled { st.ink } else { st.ink_off };
        let mut r = row().key(self.key).h(self.h).px(12.0).gap(6.0).items_center().justify_center();
        if let Some(i) = self.icon {
            r = r.child(ic(i, 14.0, if self.enabled { st.ink_2 } else { st.ink_off }));
        }
        if let Some(l) = self.label {
            r = r.child(label(l, tokens::BODY, ink));
        }
        if let Some(t) = self.trailing {
            r = r.child(t);
        }
        r = r.fill(st.card).radius(R_WELL).continuous_corners().role("button").focusable(self.enabled);
        r = rim(r, st);
        if self.grow {
            r = r.grow(1.0).w(0.0);
        }
        if let Some(h) = self.help {
            r = r.help(h);
        }
        if self.enabled {
            shadows(r, st.sh_swatch())
                .hover_fill(st.card_hover)
                .press_scale(0.97)
                .cursor(Cursor::Pointer)
                .on_press_tx(f)
        } else {
            r.disabled(true)
        }
    }
}

pub fn icon_button(
    key: impl Into<String>,
    icon: &'static Icon,
    size: f32,
    st: &Studio,
    enabled: bool,
    f: impl Fn(&mut State, &mut Tx) + 'static,
) -> El {
    let isz = if size <= 28.0 { 15.0 } else { 16.0 };
    let e = el()
        .key(key)
        .size(size, size)
        .center()
        .radius(R_WELL)
        .continuous_corners()
        .role("button")
        .child(ic(icon, isz, st.ink_2));
    if enabled {
        e.focusable(true).hover_fill(st.card).press_scale(0.94).cursor(Cursor::Pointer).on_press_tx(f)
    } else {
        e.opacity(0.35).disabled(true)
    }
}

pub enum SegLabel {
    Text(&'static str),
    Icon(&'static Icon, &'static str),
}

pub fn segmented(
    key: &str,
    options: &[SegLabel],
    active: usize,
    [w, h]: [f32; 2],
    st: &Studio,
    pick: impl Fn(&mut State, usize, &mut Tx) + Clone + 'static,
) -> El {
    let mut track = row()
        .key(key.to_owned())
        .size(w, h)
        .padding(2.0)
        .gap(2.0)
        .fill(st.input)
        .radius(R_WELL)
        .continuous_corners()
        .role("radiogroup");
    track = shadows(track, st.sh_well());
    for (i, opt) in options.iter().enumerate() {
        let on = i == active;
        let ink = if on { st.ink } else { st.ink_3 };
        let (content, help) = match opt {
            SegLabel::Text(t) => (label(*t, tokens::BODY, ink), None),
            SegLabel::Icon(icon, name) => (ic(icon, 15.0, ink), Some(*name)),
        };
        let mut cell = el().key(format!("{key}/{i}")).grow(1.0).w(0.0).h_full().center().role("radio");
        if on {
            let thumb = shadows(
                rim(el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).fill(st.card).radius(R_SEG).continuous_corners(), st),
                st.sh_swatch(),
            )
            .matched(format!("{key}/thumb"))
            .matched_in_place()
            .matched_motion(motion::SETTLE);
            cell = cell.child(thumb);
        } else {
            let pick = pick.clone();
            cell = cell
                .cursor(Cursor::Pointer)
                .focusable(true)
                .on_press_tx(move |s: &mut State, tx: &mut Tx| pick(s, i, tx));
        }
        if let Some(h) = help {
            cell = cell.help(h);
        }
        track = track.child(cell.child(content));
    }
    track
}

pub fn switch(key: &str, on: bool, st: &Studio, f: impl Fn(&mut State, &mut Tx) + 'static) -> El {
    let track = el()
        .key(key.to_owned())
        .size(34.0, 20.0)
        .radius(10.0)
        .fill(if on { st.ink_3 } else { st.input })
        .role("switch")
        .focusable(true)
        .cursor(Cursor::Pointer)
        .on_press_tx(f);
    let thumb = rim(
        el().size(16.0, 16.0)
            .radius(8.0)
            .fill(if on { st.primary } else { st.card })
            .absolute(if on { 16.0 } else { 2.0 }, 2.0),
        st,
    );
    shadows(track, st.sh_well()).child(shadows(thumb, st.sh_swatch()))
}

pub fn pill_badge(n: usize, st: &Studio) -> El {
    el().h(14.0)
        .min_w(14.0)
        .px(3.0)
        .radius(7.0)
        .fill(st.primary)
        .center()
        .child(label(n.to_string(), tokens::MONO_S, st.on_primary))
}

pub fn hairline(st: &Studio) -> El {
    el().h(1.0).w_full().fill(st.hairline)
}

pub fn section_title(s: &str, st: &Studio) -> El {
    label(s, tokens::CAPTION, st.ink_3)
}

