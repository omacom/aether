use crate::color::{hex_to_oklch, hex_to_rgb, rgb_to_hex};

use super::{
    ANSI_HUES, AnsiPalette,
    chromatic::{best_match, extract_hues},
    comment_color, dominant_hue, enforce_contrast, finalize_palette, lch_hex, lightness_extremes,
};

struct Style {
    bg: [(f64, f64); 2],
    fg: [(f64, f64); 2],
    ansi_l: [f64; 2],
    chroma: [(f64, f64); 2],
    chroma_scale: f64,
    stagger: [f64; 6],
}

pub(super) fn styled_palette(colors: &[String], light: bool, mode: &str) -> AnsiPalette {
    let spec = match mode {
        "pastel" => Style {
            bg: [(0.20, 0.022), (0.96, 0.012)],
            fg: [(0.85, 0.04), (0.32, 0.05)],
            ansi_l: [0.78, 0.55],
            chroma: [(0.05, 0.075), (0.045, 0.07)],
            chroma_scale: 1.,
            stagger: [-0.04, 0.02, 0.05, -0.03, -0.01, 0.03],
        },
        "colorful" => Style {
            bg: [(0.10, 0.022), (0.97, 0.012)],
            fg: [(0.92, 0.03), (0.18, 0.04)],
            ansi_l: [0.65, 0.50],
            chroma: [(0.14, 0.20); 2],
            chroma_scale: 1.,
            stagger: [-0.05, 0.02, 0.06, -0.03, -0.02, 0.04],
        },
        "muted" => Style {
            bg: [(0.16, 0.018), (0.94, 0.010)],
            fg: [(0.84, 0.035), (0.28, 0.045)],
            ansi_l: [0.62, 0.48],
            chroma: [(0.035, 0.065); 2],
            chroma_scale: 0.5,
            stagger: [-0.10, -0.04, 0.04, 0.10, -0.07, 0.07],
        },
        "bright" => Style {
            bg: [(0.10, 0.020), (0.98, 0.010)],
            fg: [(0.92, 0.025), (0.15, 0.04)],
            ansi_l: [0.78, 0.42],
            chroma: [(0.10, 0.18); 2],
            chroma_scale: 1.,
            stagger: [-0.04, 0.01, 0.06, -0.03, -0.02, 0.03],
        },
        _ => Style {
            bg: [(0.05, 0.010), (0.99, 0.005)],
            fg: [(0.95, 0.015), (0.10, 0.020)],
            ansi_l: [0.82, 0.32],
            chroma: [(0.10, 0.18); 2],
            chroma_scale: 1.,
            stagger: [-0.03, 0.01, 0.04, -0.02, -0.01, 0.02],
        },
    };
    let i = usize::from(light);
    let mut p = extract_hues(colors, &[], light);
    let (bg, fg) = (spec.bg[i], spec.fg[i]);
    p[0] = lch_hex(bg.0, bg.1, hex_to_oklch(&p[0]).h);
    p[7] = lch_hex(fg.0, fg.1, hex_to_oklch(&p[7]).h);
    let (min, max) = spec.chroma[i];
    for (slot, offset) in p[1..=6].iter_mut().zip(spec.stagger) {
        let lch = hex_to_oklch(slot);
        *slot = lch_hex(
            (spec.ansi_l[i] + offset).clamp(0.05, 0.95),
            (lch.c * spec.chroma_scale).clamp(min, max),
            lch.h,
        );
    }
    finalize_palette(&mut p);
    if mode == "high-contrast" {
        enforce_contrast(&mut p, 7.);
    }
    p
}

pub(super) struct MoodSpec {
    bg: [(f64, f64, f64); 2],
    fg: [(f64, f64, f64); 2],
    anchor: f64,
    tint: f64,
    chroma: (f64, f64),
    ansi_l: [f64; 2],
    stagger: [f64; 6],
}

impl MoodSpec {
    pub(super) fn palette(&self, colors: &[String], light: bool) -> AnsiPalette {
        let mut p = extract_hues(colors, &[], light);
        let i = usize::from(light);
        let (l, c, h) = self.bg[i];
        p[0] = lch_hex(l, c, h);
        let (l, c, h) = self.fg[i];
        p[7] = lch_hex(l, c, h);
        for (slot, offset) in p[1..=6].iter_mut().zip(self.stagger) {
            let lch = hex_to_oklch(slot);
            let diff = (self.anchor - lch.h + 540.) % 360. - 180.;
            let hue = (lch.h + diff * self.tint + 360.) % 360.;
            *slot = lch_hex(
                (self.ansi_l[i] + offset).clamp(0.05, 0.95),
                lch.c.clamp(self.chroma.0, self.chroma.1),
                hue,
            );
        }
        finalize_palette(&mut p);
        p
    }
}

pub(super) fn mood_spec(mode: &str) -> Option<MoodSpec> {
    Some(match mode {
        "fire" => MoodSpec {
            bg: [(0.09, 0.045, 28.), (0.95, 0.030, 45.)],
            fg: [(0.90, 0.040, 55.), (0.22, 0.060, 20.)],
            anchor: 30.,
            tint: 0.28,
            chroma: (0.07, 0.12),
            ansi_l: [0.62, 0.46],
            stagger: [-0.05, 0.01, 0.07, -0.04, -0.02, 0.03],
        },
        "ocean" => MoodSpec {
            bg: [(0.10, 0.050, 240.), (0.96, 0.030, 215.)],
            fg: [(0.90, 0.035, 205.), (0.20, 0.055, 230.)],
            anchor: 220.,
            tint: 0.28,
            chroma: (0.09, 0.14),
            ansi_l: [0.60, 0.44],
            stagger: [-0.05, 0.02, 0.06, -0.03, -0.01, 0.03],
        },
        "forest" => MoodSpec {
            bg: [(0.13, 0.040, 145.), (0.95, 0.025, 130.)],
            fg: [(0.88, 0.035, 125.), (0.24, 0.050, 140.)],
            anchor: 145.,
            tint: 0.25,
            chroma: (0.06, 0.10),
            ansi_l: [0.66, 0.48],
            stagger: [-0.05, 0.02, 0.07, -0.03, -0.01, 0.04],
        },
        "earthtone" => MoodSpec {
            bg: [(0.18, 0.040, 40.), (0.93, 0.025, 60.)],
            fg: [(0.84, 0.050, 50.), (0.26, 0.055, 35.)],
            anchor: 45.,
            tint: 0.40,
            chroma: (0.05, 0.09),
            ansi_l: [0.58, 0.44],
            stagger: [-0.10, -0.04, 0.04, 0.10, -0.07, 0.07],
        },
        "neon" => MoodSpec {
            bg: [(0.05, 0.030, 280.), (0.97, 0.015, 280.)],
            fg: [(0.92, 0.045, 175.), (0.18, 0.060, 290.)],
            anchor: 0.,
            tint: 0.,
            chroma: (0.20, 0.26),
            ansi_l: [0.72, 0.50],
            stagger: [-0.03, 0.01, 0.04, -0.02, -0.01, 0.02],
        },
        "sunset" => MoodSpec {
            bg: [(0.12, 0.060, 350.), (0.96, 0.030, 30.)],
            fg: [(0.90, 0.050, 30.), (0.24, 0.060, 350.)],
            anchor: 20.,
            tint: 0.32,
            chroma: (0.12, 0.18),
            ansi_l: [0.70, 0.50],
            stagger: [-0.05, 0.02, 0.07, -0.04, -0.02, 0.04],
        },
        "vaporwave" => MoodSpec {
            bg: [(0.15, 0.060, 315.), (0.96, 0.025, 320.)],
            fg: [(0.90, 0.060, 190.), (0.26, 0.060, 310.)],
            anchor: 320.,
            tint: 0.28,
            chroma: (0.10, 0.16),
            ansi_l: [0.74, 0.52],
            stagger: [-0.04, 0.02, 0.06, -0.03, -0.01, 0.04],
        },
        "midnight" => MoodSpec {
            bg: [(0.07, 0.035, 250.), (0.95, 0.020, 240.)],
            fg: [(0.88, 0.020, 220.), (0.22, 0.045, 250.)],
            anchor: 250.,
            tint: 0.20,
            chroma: (0.07, 0.12),
            ansi_l: [0.62, 0.42],
            stagger: [-0.04, 0.01, 0.05, -0.03, -0.02, 0.03],
        },
        "aurora" => MoodSpec {
            bg: [(0.08, 0.045, 240.), (0.96, 0.025, 220.)],
            fg: [(0.92, 0.040, 175.), (0.20, 0.055, 240.)],
            anchor: 160.,
            tint: 0.42,
            chroma: (0.12, 0.18),
            ansi_l: [0.70, 0.50],
            stagger: [-0.05, 0.02, 0.06, -0.03, -0.01, 0.04],
        },
        _ => return None,
    })
}

pub(super) fn scheme_palette(colors: &[String], light: bool, mode: &str) -> AnsiPalette {
    let hue = dominant_hue(colors);
    let shifted = |degrees| (hue + degrees) % 360.;
    let comp = shifted(180.);
    let mut p = AnsiPalette::default();
    let (mut base, bg, fg): (f64, _, _) = if light {
        (0.48, (0.96, 0.012), (0.22, 0.04))
    } else {
        (0.65, (0.13, 0.022), (0.88, 0.025))
    };
    p[0] = lch_hex(bg.0, bg.1, hue);
    p[7] = lch_hex(fg.0, fg.1, hue);
    let (hues, chroma, offsets) = match mode {
        "complementary" => (
            [hue - 8., comp - 8., hue, comp, hue + 8., comp + 8.],
            [0.14, 0.14, 0.11, 0.11, 0.16, 0.16],
            [-0.06, -0.04, 0.04, 0.02, 0.08, 0.06],
        ),
        "triadic" => {
            let (h2, h3) = (shifted(120.), shifted(240.));
            (
                [hue, h2, h3, hue, h2, h3],
                [0.13, 0.13, 0.13, 0.16, 0.16, 0.16],
                [0.05, 0.05, 0.05, -0.07, -0.07, -0.07],
            )
        }
        "split-complementary" => {
            let (h2, h3) = (shifted(150.), shifted(210.));
            (
                [hue, h2, h3, hue, h2, h3],
                [0.14, 0.13, 0.13, 0.17, 0.16, 0.16],
                [0.05, 0.05, 0.05, -0.06, -0.06, -0.06],
            )
        }
        "tetradic" => (
            [hue, shifted(90.), comp, shifted(270.), hue, comp],
            [0.12, 0.12, 0.12, 0.12, 0.15, 0.15],
            [0.04, -0.02, 0.04, -0.02, 0.10, 0.10],
        ),
        _ => {
            let (bg, fg) = if light {
                base = 0.50;
                ((0.97, 0.008), (0.20, 0.025))
            } else {
                base = 0.62;
                ((0.12, 0.018), (0.90, 0.020))
            };
            p[0] = lch_hex(bg.0, bg.1, hue);
            p[7] = lch_hex(fg.0, fg.1, hue);
            (
                [hue, comp, hue, comp, hue, comp],
                [0.09; 6],
                [-0.10, -0.10, 0.04, 0.04, 0.14, 0.14],
            )
        }
    };
    for i in 0..6 {
        let hue = if mode == "duotone" {
            hues[i]
        } else {
            (hues[i] + 360.) % 360.
        };
        p[i + 1] = lch_hex((base + offsets[i]).clamp(0.30, 0.85), chroma[i], hue);
    }
    finalize_palette(&mut p);
    p
}

pub(super) fn analogous_palette(colors: &[String], light: bool) -> AnsiPalette {
    let hue = dominant_hue(colors);
    let (darkest, lightest) = lightness_extremes(colors);
    let mut p = AnsiPalette::default();
    if light {
        p[0] = lch_hex(lightest.1.max(0.92), 0.02, hue);
        p[7] = lch_hex((darkest.1 + 0.05).min(0.28), 0.04, hue);
    } else {
        p[0] = lch_hex(darkest.1.min(0.16), 0.03, hue);
        p[7] = lch_hex((lightest.1 - 0.05).max(0.88), 0.025, hue);
    }
    let offsets = [-30., -18., -6., 6., 18., 30.];
    let chroma = [0.10, 0.13, 0.09, 0.14, 0.10, 0.12];
    let stagger = [-0.06, 0.04, -0.04, 0.06, -0.05, 0.05];
    let base: f64 = if light { 0.50 } else { 0.62 };
    for i in 0..6 {
        let hue = (hue + offsets[i] + 360.) % 360.;
        let l = base + stagger[i];
        p[i + 1] = lch_hex(l.clamp(0.30, 0.85), chroma[i], hue);
        let bright = if light {
            (l - 0.10).clamp(0.20, 0.70)
        } else {
            (l + 0.10).clamp(0.30, 0.92)
        };
        p[i + 9] = lch_hex(bright, chroma[i] + 0.02, hue);
    }
    p[8] = comment_color(&p[0]);
    p[15] = if light {
        lch_hex(0.10, 0.04, hue)
    } else {
        lch_hex(0.97, 0.015, hue)
    };
    p
}

fn hex_to_hsl(hex: &str) -> (f64, f64, f64) {
    let [r, g, b] = hex_to_rgb(hex).map(|value| value / 255.);
    let (max, min) = (r.max(g.max(b)), r.min(g.min(b)));
    let l = (max + min) / 2.;
    if max == min {
        return (0., 0., l * 100.);
    }
    let delta = max - min;
    let s = if l > 0.5 {
        delta / (2. - max - min)
    } else {
        delta / (max + min)
    };
    let h = if max == r {
        (g - b) / delta + if g < b { 6. } else { 0. }
    } else if max == g {
        (b - r) / delta + 2.
    } else {
        (r - g) / delta + 4.
    };
    (h / 6. * 360., s * 100., l * 100.)
}

fn hsl_to_hex(h: f64, s: f64, l: f64) -> String {
    let (h, s, l) = (h / 360., s / 100., l / 100.);
    if s == 0. {
        return rgb_to_hex([l * 255.; 3]);
    }
    let q = if l < 0.5 { l * (1. + s) } else { l + s - l * s };
    let p = 2. * l - q;
    rgb_to_hex([h + 1. / 3., h, h - 1. / 3.].map(|mut t| {
        if t < 0. {
            t += 1.;
        }
        if t > 1. {
            t -= 1.;
        }
        let v = if t < 1. / 6. {
            p + (q - p) * 6. * t
        } else if t < 1. / 2. {
            q
        } else if t < 2. / 3. {
            p + (q - p) * (2. / 3. - t) * 6.
        } else {
            p
        };
        v * 255.
    }))
}

pub(super) fn material_palette(colors: &[String], light: bool) -> AnsiPalette {
    let mut p = AnsiPalette::default();
    let (bg, fg, comment, end) = if light {
        ("#fafafa", "#212121", "#757575", "#000000")
    } else {
        ("#121212", "#ffffff", "#9e9e9e", "#ffffff")
    };
    p[0] = bg.into();
    p[7] = fg.into();
    p[8] = comment.into();
    p[15] = end.into();
    let mut used = vec![false; colors.len()];
    for (i, hue) in ANSI_HUES.into_iter().enumerate() {
        let chosen = best_match(hue, colors, &used, light);
        let (h, s, l) = hex_to_hsl(&colors[chosen]);
        let l = if light {
            l.clamp(35., 60.)
        } else {
            l.clamp(45., 70.)
        };
        p[i + 1] = hsl_to_hex(h, s.max(35.), l);
        used[chosen] = true;
        let (h, s, l) = hex_to_hsl(&p[i + 1]);
        let l = if light {
            (l - 8.).max(30.)
        } else {
            (l + 8.).min(75.)
        };
        p[i + 9] = hsl_to_hex(h, (s + 8.).min(100.), l);
    }
    p
}
