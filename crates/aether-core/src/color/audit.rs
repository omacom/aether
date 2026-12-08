use super::*;
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct AuditOptions {
    #[serde(rename = "minDE", alias = "min_de")]
    pub min_de: f64,
    #[serde(alias = "min_fg_contrast")]
    pub min_fg_contrast: f64,
    #[serde(alias = "min_ansi_contrast")]
    pub min_ansi_contrast: f64,
}

impl Default for AuditOptions {
    fn default() -> Self {
        Self {
            min_de: 10.,
            min_fg_contrast: 7.,
            min_ansi_contrast: 3.,
        }
    }
}

impl AuditOptions {
    fn normalized(self) -> Self {
        let default = Self::default();
        let threshold = |x, fallback| if x > 0. { x } else { fallback };
        Self {
            min_de: threshold(self.min_de, default.min_de),
            min_fg_contrast: threshold(self.min_fg_contrast, default.min_fg_contrast),
            min_ansi_contrast: threshold(self.min_ansi_contrast, default.min_ansi_contrast),
        }
    }

    fn contrast_for(self, key: &str) -> f64 {
        if key == "foreground" {
            self.min_fg_contrast
        } else {
            self.min_ansi_contrast
        }
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ContrastCheck {
    pub key: String,
    pub hex: String,
    pub ratio: f64,
    pub threshold: f64,
    pub grade: String,
    pub pass: bool,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ClosePair {
    pub key_a: String,
    pub hex_a: String,
    pub key_b: String,
    pub hex_b: String,
    pub delta_e: f64,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct SurfaceStep {
    pub from: String,
    pub to: String,
    pub delta_l: f64,
    pub delta_e: f64,
}

#[derive(Debug, Default, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct AuditReport {
    pub background_hex: String,
    pub background_luminance: f64,
    pub foreground_hex: String,
    pub foreground_luminance: f64,
    pub foreground_contrast: f64,
    pub foreground_grade: String,
    pub checks: Vec<ContrastCheck>,
    pub failing_contrast: Vec<ContrastCheck>,
    pub close_pairs: Vec<ClosePair>,
    pub bluish_keys: Vec<String>,
    pub surface_steps: Vec<SurfaceStep>,
    pub pass: bool,
}

fn linear_channels(hex: &str) -> [f64; 3] {
    hex_to_rgb(hex).map(|value| srgb_to_linear(value / 255.))
}

fn cielab(hex: &str) -> [f64; 3] {
    let [r, g, b] = linear_channels(hex);
    let x = (0.4124 * r + 0.3576 * g + 0.1805 * b) / 0.95047;
    let y = 0.2126 * r + 0.7152 * g + 0.0722 * b;
    let z = (0.0193 * r + 0.1192 * g + 0.9505 * b) / 1.08883;
    let [fx, fy, fz] = [x, y, z].map(|t| {
        if t > 0.008856 {
            t.cbrt()
        } else {
            7.787 * t + 16. / 116.
        }
    });
    [116. * fy - 16., 500. * (fx - fy), 200. * (fy - fz)]
}

pub fn delta_e76(a: &str, b: &str) -> f64 {
    let [l1, a1, b1] = cielab(a);
    let [l2, a2, b2] = cielab(b);
    let (dl, da, db) = (l1 - l2, a1 - a2, b1 - b2);
    (dl * dl + da * da + db * db).sqrt()
}

pub fn relative_luminance(hex: &str) -> f64 {
    let [r, g, b] = linear_channels(hex);
    0.2126 * r + 0.7152 * g + 0.0722 * b
}

pub fn contrast_ratio(a: &str, b: &str) -> f64 {
    let (a, b) = (relative_luminance(a), relative_luminance(b));
    (a.max(b) + 0.05) / (a.min(b) + 0.05)
}

pub fn contrast_grade(ratio: f64) -> &'static str {
    if ratio >= 7. {
        "AAA"
    } else if ratio >= 4.5 {
        "AA"
    } else if ratio >= 3. {
        "AA-L"
    } else {
        "fail"
    }
}

pub fn contrast_ink(hex: &str) -> &'static str {
    let [r, g, b] = hex_to_rgb(hex);
    if (r * 299. + g * 587. + b * 114.) / 1000. > 128. {
        "#111116"
    } else {
        "#ffffff"
    }
}

fn check_keys() -> impl Iterator<Item = &'static str> {
    TEXT_KEYS
        .iter()
        .copied()
        .chain(["accent"])
        .chain(ANSI_KEYS.iter().copied())
}

fn base_name(key: &str) -> &str {
    match key.split_once('_') {
        Some(("dark" | "darker" | "light" | "lighter" | "bright", base)) => base,
        _ => key,
    }
}

pub fn audit_palette(colors: &Colors, opts: AuditOptions) -> AuditReport {
    let opts = opts.normalized();
    let get = |key: &str| colors.get(key).map_or("", String::as_str);
    let (bg, fg) = (get("background"), get("foreground"));
    let mut report = AuditReport {
        background_hex: bg.into(),
        foreground_hex: fg.into(),
        ..Default::default()
    };
    if is_hex_color(fg) {
        report.foreground_luminance = (relative_luminance(fg) * 1000.).round() / 10.;
    }
    if is_hex_color(bg) {
        report.background_luminance = (relative_luminance(bg) * 1000.).round() / 10.;
        if is_hex_color(fg) {
            let ratio = contrast_ratio(fg, bg);
            report.foreground_contrast = (ratio * 100.).round() / 100.;
            report.foreground_grade = contrast_grade(ratio).into();
        }
        for key in check_keys().filter(|key| is_hex_color(get(key))) {
            let hex = get(key);
            let threshold = opts.contrast_for(key);
            let ratio = contrast_ratio(hex, bg);
            let check = ContrastCheck {
                key: key.into(),
                hex: hex.to_ascii_lowercase(),
                ratio: (ratio * 100.).round() / 100.,
                threshold,
                grade: contrast_grade(ratio).into(),
                pass: ratio >= threshold,
            };
            if !check.pass {
                report.failing_contrast.push(check.clone());
            }
            report.checks.push(check);
        }
    }

    let present: Vec<_> = ALL_CANONICAL_KEYS
        .into_iter()
        .filter(|key| is_hex_color(get(key)))
        .collect();
    let pair_keys: Vec<_> = present
        .iter()
        .copied()
        .filter(|key| !matches!(*key, "selection_foreground" | "cursor"))
        .collect();
    for (i, &a) in pair_keys.iter().enumerate() {
        for &b in &pair_keys[i + 1..] {
            if base_name(a) == base_name(b) {
                continue;
            }
            let de = delta_e76(get(a), get(b));
            if de < opts.min_de {
                report.close_pairs.push(ClosePair {
                    key_a: a.into(),
                    hex_a: get(a).to_ascii_lowercase(),
                    key_b: b.into(),
                    hex_b: get(b).to_ascii_lowercase(),
                    delta_e: (de * 10.).round() / 10.,
                });
            }
        }
    }
    report.bluish_keys = present
        .into_iter()
        .filter(|key| {
            let [r, g, b] = hex_to_rgb(get(key));
            b > r && b > g
        })
        .map(String::from)
        .collect();
    report.bluish_keys.sort();
    for keys in SURFACE_KEYS.windows(2) {
        let (a, b) = (get(keys[0]), get(keys[1]));
        if is_hex_color(a) && is_hex_color(b) {
            report.surface_steps.push(SurfaceStep {
                from: keys[0].into(),
                to: keys[1].into(),
                delta_l: ((hex_to_oklab(b).l - hex_to_oklab(a).l) * 1000.).round() / 1000.,
                delta_e: (delta_e76(a, b) * 10.).round() / 10.,
            });
        }
    }
    report.pass = report.failing_contrast.is_empty() && report.close_pairs.is_empty();
    report
}

pub fn fix_contrast(
    colors: &Colors,
    locked: &LockedKeys,
    opts: AuditOptions,
) -> (Colors, Vec<String>) {
    let opts = opts.normalized();
    let mut out = colors.clone();
    let mut changed = Vec::new();
    let Some(bg) = colors.get("background").filter(|hex| is_hex_color(hex)) else {
        return (out, changed);
    };
    let bg_light = relative_luminance(bg) >= 0.35;
    for key in check_keys() {
        if locked.get(key) == Some(&true) {
            continue;
        }
        let Some(hex) = colors.get(key).filter(|hex| is_hex_color(hex)) else {
            continue;
        };
        let threshold = opts.contrast_for(key);
        if contrast_ratio(hex, bg) >= threshold {
            continue;
        }
        let lch = hex_to_oklch(hex);
        let (mut lo, mut hi) = if bg_light { (0., lch.l) } else { (lch.l, 1.) };
        let mut best = hex.clone();
        for _ in 0..24 {
            let l = (lo + hi) * 0.5;
            let candidate = oklch_to_hex_gamut_safe(Oklch { l, ..lch });
            let pass = contrast_ratio(&candidate, bg) >= threshold;
            if pass {
                best = candidate;
            }
            if pass == bg_light {
                lo = l;
            } else {
                hi = l;
            }
        }
        if best != *hex {
            out.insert(key.into(), best);
            changed.push(key.into());
        }
    }
    (out, changed)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn go_shift_and_audit_fixture_matches_every_case() {
        #[derive(Deserialize)]
        struct Fixture {
            name: String,
            colors: Colors,
            audit: AuditReport,
            cases: Vec<Case>,
        }
        #[derive(Deserialize)]
        struct Case {
            name: String,
            shifts: GroupShifts,
            locked: LockedKeys,
            result: Colors,
            audit: AuditReport,
        }
        let fixtures: Vec<Fixture> = serde_json::from_str(include_str!(concat!(
            env!("CARGO_MANIFEST_DIR"),
            "/tests/fixtures/go-shift-audit.json"
        )))
        .unwrap();
        for fixture in fixtures {
            assert_eq!(
                audit_palette(&fixture.colors, AuditOptions::default()),
                fixture.audit,
                "{}",
                fixture.name
            );
            for case in fixture.cases {
                let result = apply_group_shifts(&fixture.colors, &case.shifts, &case.locked);
                assert_eq!(result, case.result, "{}/{}", fixture.name, case.name);
                assert_eq!(
                    audit_palette(&result, AuditOptions::default()),
                    case.audit,
                    "{}/{}",
                    fixture.name,
                    case.name
                );
            }
        }
    }

    #[test]
    fn grayscale_hsv_retains_hue_and_harmonies_rotate_in_oklch() {
        for hex in ["#ffffff", "#000000", "#808080"] {
            let hsv = hex_to_hsv_with_hue(hex, 250.);
            assert_eq!(hsv.h, 250.);
            assert_eq!(hsv.s, 0.);
            assert_eq!(hsv_to_hex(hsv), hex);
        }
        let swatches = harmony_swatches("#73abcd");
        assert_eq!(
            swatches
                .iter()
                .map(|swatch| swatch.delta)
                .collect::<Vec<_>>(),
            [-30, -120, 180, 120, 30, -150, 150]
        );
        assert!(
            swatches
                .iter()
                .all(|swatch| is_hex_color(&swatch.hex) && swatch.hex != "#73abcd")
        );
    }
}
