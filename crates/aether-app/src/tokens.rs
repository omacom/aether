use rune::{Color, Family, Shadow, TextStyle, oklch};

#[derive(Clone, Copy, Debug, PartialEq)]
pub struct Studio {
    pub dark: bool,
    pub well: Color,
    pub input: Color,
    pub window: Color,
    pub panel: Color,
    pub card: Color,
    pub card_hover: Color,
    pub ink: Color,
    pub ink_2: Color,
    pub ink_3: Color,
    pub ink_off: Color,
    pub primary: Color,
    pub primary_hover: Color,
    pub on_primary: Color,
    pub rim_top: Color,
    pub rim_bottom: Color,
    pub hairline: Color,
    pub ring_a: Color,
    pub ring_b: Color,
    pub scrim: Color,
    pub pass: Color,
    pub warn: Color,
    pub fail: Color,
    pub info: Color,
}

fn base_ink_l(dark: bool) -> f64 {
    if dark { 0.94 } else { 0.22 }
}

const fn black(a: f32) -> Color {
    Color { r: 0.0, g: 0.0, b: 0.0, a }
}

const fn white(a: f32) -> Color {
    Color { r: 1.0, g: 1.0, b: 1.0, a }
}

impl Studio {
    pub fn for_mode(mode: &str) -> Studio {
        if mode == "light" { Self::light() } else { Self::dark() }
    }

    pub fn dark() -> Studio {
        Studio {
            dark: true,
            well: oklch(0.140, 0.0, 0.0),
            input: oklch(0.155, 0.0, 0.0),
            window: oklch(0.180, 0.0, 0.0),
            panel: oklch(0.210, 0.0, 0.0),
            card: oklch(0.245, 0.0, 0.0),
            card_hover: oklch(0.275, 0.0, 0.0),
            ink: oklch(0.940, 0.0, 0.0),
            ink_2: oklch(0.760, 0.0, 0.0),
            ink_3: oklch(0.630, 0.0, 0.0),
            ink_off: oklch(0.420, 0.0, 0.0),
            primary: oklch(0.930, 0.0, 0.0),
            primary_hover: oklch(0.980, 0.0, 0.0),
            on_primary: oklch(0.180, 0.0, 0.0),
            rim_top: white(0.09),
            rim_bottom: black(0.35),
            hairline: white(0.07),
            ring_a: oklch(0.98, 0.0, 0.0),
            ring_b: black(0.55),
            scrim: black(0.45),
            pass: oklch(0.78, 0.13, 150.0),
            warn: oklch(0.80, 0.14, 75.0),
            fail: oklch(0.70, 0.17, 25.0),
            info: oklch(0.76, 0.10, 240.0),
        }
    }

    pub fn light() -> Studio {
        Studio {
            dark: false,
            well: oklch(0.865, 0.0, 0.0),
            input: oklch(0.885, 0.0, 0.0),
            window: oklch(0.905, 0.0, 0.0),
            panel: oklch(0.935, 0.0, 0.0),
            card: oklch(0.968, 0.0, 0.0),
            card_hover: oklch(0.985, 0.0, 0.0),
            ink: oklch(0.220, 0.0, 0.0),
            ink_2: oklch(0.400, 0.0, 0.0),
            ink_3: oklch(0.500, 0.0, 0.0),
            ink_off: oklch(0.680, 0.0, 0.0),
            primary: oklch(0.240, 0.0, 0.0),
            primary_hover: oklch(0.300, 0.0, 0.0),
            on_primary: oklch(0.970, 0.0, 0.0),
            rim_top: white(0.85),
            rim_bottom: black(0.10),
            hairline: black(0.08),
            ring_a: oklch(0.20, 0.0, 0.0),
            ring_b: white(0.90),
            scrim: black(0.45),
            pass: oklch(0.48, 0.12, 150.0),
            warn: oklch(0.50, 0.12, 65.0),
            fail: oklch(0.50, 0.19, 27.0),
            info: oklch(0.48, 0.12, 250.0),
        }
    }

    /// Chrome dressed in an Omarchy theme: surfaces keep the background's hue and a capped share of
    /// its chroma on a fixed lightness ladder, text is the foreground (faded toward the panel for
    /// secondary text, never below 4.5:1), and the primary button is the accent.
    pub fn from_theme(mode: &str, bg: &str, fg: &str, accent: &str) -> Studio {
        use crate::color_math::{color, lch, mix_hex, ratio};
        let base = Self::for_mode(mode);
        let dark = base.dark;
        let b = aether_core::color::hex_to_oklch(bg);
        let (c, h) = (b.c.min(0.05), b.h);
        let panel_l = if dark { b.l.clamp(0.15, 0.40) } else { b.l.clamp(0.80, 0.945) };
        let at = |dl: f64| lch(panel_l + dl, c, h);
        let steps: [f64; 6] =
            if dark { [-0.07, -0.055, -0.03, 0.0, 0.035, 0.065] } else { [-0.07, -0.05, -0.03, 0.0, 0.033, 0.05] };
        let [well, input, window, panel, card, card_hover] = steps.map(at);
        let fg = if ratio(fg, &panel) >= 4.5 { fg.to_owned() } else { lch(base_ink_l(dark), c, h) };
        let fade = |t: f64, min: f64| {
            let mut t = t;
            while t > 0.0 && ratio(&mix_hex(&fg, &panel, t), &panel) < min {
                t -= 0.02;
            }
            color(&mix_hex(&fg, &panel, t.max(0.0)))
        };
        let a = aether_core::color::hex_to_oklch(accent);
        let accent_ok = a.c >= 0.03 && ratio(accent, &panel) >= 3.0;
        let (primary, primary_hover) = if accent_ok {
            (accent.to_owned(), lch(a.l + if dark { 0.05 } else { -0.05 }, a.c, a.h))
        } else {
            (fg.clone(), mix_hex(&fg, &panel, 0.12))
        };
        let on_primary = if ratio(&primary, "#ffffff") >= ratio(&primary, "#000000") { Color::WHITE } else { Color::BLACK };
        Studio {
            well: color(&well),
            input: color(&input),
            window: color(&window),
            panel: color(&panel),
            card: color(&card),
            card_hover: color(&card_hover),
            ink: color(&fg),
            ink_2: fade(0.25, 7.0),
            ink_3: fade(0.40, 4.5),
            ink_off: fade(0.62, 2.2),
            primary: color(&primary),
            primary_hover: color(&primary_hover),
            on_primary,
            ring_a: color(&fg),
            ..base
        }
    }

    fn k(&self, dark: f32, light: f32) -> f32 {
        if self.dark { dark } else { light }
    }

    fn drop(&self, y: f32, blur: f32, spread: f32, dark: f32, light: f32) -> Shadow {
        Shadow { x: 0.0, y, blur, spread, color: black(self.k(dark, light)), inset: false }
    }

    pub fn sh_card(&self) -> [Shadow; 2] {
        [self.drop(1.0, 2.0, 0.0, 0.40, 0.10), self.drop(6.0, 16.0, -2.0, 0.32, 0.10)]
    }

    pub fn sh_lift(&self) -> [Shadow; 2] {
        [self.drop(2.0, 3.0, 0.0, 0.40, 0.12), self.drop(12.0, 28.0, -4.0, 0.40, 0.14)]
    }

    pub fn sh_swatch(&self) -> [Shadow; 2] {
        [self.drop(1.0, 2.0, 0.0, 0.45, 0.12), self.drop(3.0, 8.0, -1.0, 0.30, 0.10)]
    }

    pub fn sh_pop(&self) -> [Shadow; 2] {
        [self.drop(1.0, 2.0, 0.0, 0.50, 0.12), self.drop(16.0, 40.0, -6.0, 0.55, 0.20)]
    }

    pub fn sh_hero(&self) -> [Shadow; 2] {
        [self.drop(2.0, 4.0, 0.0, 0.50, 0.14), self.drop(18.0, 44.0, -8.0, 0.50, 0.20)]
    }

    pub fn sh_sunk(&self) -> [Shadow; 1] {
        [Shadow { x: 0.0, y: 1.0, blur: 3.0, spread: 0.0, color: black(self.k(0.55, 0.18)), inset: true }]
    }

    pub fn sh_well(&self) -> [Shadow; 2] {
        [
            Shadow { x: 0.0, y: 2.0, blur: 6.0, spread: 0.0, color: black(self.k(0.55, 0.14)), inset: true },
            Shadow { x: 0.0, y: -1.0, blur: 0.0, spread: 0.0, color: white(self.k(0.05, 0.70)), inset: true },
        ]
    }

    pub fn swatch_rim(&self) -> Color {
        self.ring_b.alpha(self.ring_b.a * 0.25)
    }

    pub fn track_rim(&self) -> Color {
        if self.dark { white(0.10) } else { self.swatch_rim() }
    }
}

pub fn shadows<const N: usize>(mut el: rune::El, layers: [Shadow; N]) -> rune::El {
    for s in layers {
        el = el.box_shadow(s);
    }
    el
}

pub const R_PANEL: f32 = 16.0;
pub const R_MAT: f32 = 14.0;
pub const R_CARD: f32 = 12.0;
pub const R_SWATCH: f32 = 10.0;
pub const R_WELL: f32 = 9.0;
pub const R_CHIP: f32 = 8.0;
pub const R_SEG: f32 = 7.0;
pub const R_THUMB: f32 = 6.0;
pub const R_HERO: f32 = 4.0;

pub const DISPLAY: TextStyle = TextStyle::new(20.0, 600.0).lh(24.0).tracking(-0.2);
pub const TITLE: TextStyle = TextStyle::new(13.0, 600.0).lh(18.0);
pub const BODY: TextStyle = TextStyle::new(12.5, 500.0).lh(18.0);
pub const BODY_STRONG: TextStyle = TextStyle::new(12.5, 600.0).lh(18.0);
pub const LABEL: TextStyle = TextStyle::new(11.5, 500.0).lh(16.0);
pub const CAPTION: TextStyle = TextStyle::new(10.5, 500.0).lh(14.0).tracking(0.2);
pub const MONO: TextStyle = TextStyle::new(11.5, 500.0).lh(16.0).family(Family::SystemMono).features("'tnum' 1");
pub const MONO_S: TextStyle = TextStyle::new(10.5, 500.0).lh(14.0).family(Family::SystemMono).features("'tnum' 1");

pub fn mock_mono(size: f32, line: f32) -> TextStyle {
    TextStyle::new(size, 400.0).lh(line).family(Family::SystemMono)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn hex(c: Color) -> String {
        c.hex()[..7].to_owned()
    }

    #[test]
    fn omarchy_chrome_keeps_text_readable() {
        for (mode, bg, fg, accent) in [
            ("dark", "#1a1b26", "#a9b1d6", "#7aa2f7"),
            ("light", "#fffcf0", "#100f0f", "#205ea6"),
            ("dark", "#282828", "#d4be98", "#7daea3"),
            ("dark", "#101010", "#303030", "#303030"),
        ] {
            let st = Studio::from_theme(mode, bg, fg, accent);
            assert_eq!(st.dark, mode == "dark");
            let panel = hex(st.panel);
            assert!(crate::color_math::ratio(&hex(st.ink), &panel) >= 4.5, "{bg} ink");
            assert!(crate::color_math::ratio(&hex(st.ink_3), &panel) >= 4.4, "{bg} ink_3");
        }
    }
}
