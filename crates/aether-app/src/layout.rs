pub const P: f32 = 12.0;
pub const G: f32 = 12.0;

/// Windows at least this wide (in points, after zoom) get three columns: palette-wide tools on
/// the left, the theme in the middle and the selected color on the right.
pub const THREE_COLUMNS_W: f32 = 1200.0;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Tier {
    Compact,
    Regular,
    Wide,
}

#[derive(Clone, Copy, Debug, PartialEq)]
pub struct Frame {
    pub tier: Tier,
    pub w: f32,
    pub h: f32,
    pub bar_h: f32,
    pub rail_h: f32,
    pub main_w: f32,
    /// Width of each side dock (both docks in three columns, the one dock otherwise).
    pub dock_w: f32,
    pub columns: usize,
    pub pad: f32,
    pub gap: f32,
    pub stage_h: f32,
    /// The preview, as large as the stage allows at a 16:10 screen's shape above the app tabs.
    pub hero: [f32; 2],
    pub tabs_h: f32,
    pub deck_h: f32,
    pub zoom: f32,
}

impl Frame {
    pub fn compact(&self) -> bool {
        self.tier == Tier::Compact
    }

    pub fn three(&self) -> bool {
        self.columns == 3
    }

    pub fn control_h(&self) -> f32 {
        if self.compact() { 28.0 } else { 32.0 }
    }

    /// Content width inside a dock.
    pub fn inst_inner(&self) -> f32 {
        self.dock_w - 24.0
    }

    pub fn vitals_h(&self) -> f32 {
        if self.compact() { 48.0 } else { 56.0 }
    }

    pub fn panel_h(&self) -> f32 {
        self.h - self.bar_h - G - P
    }

    pub fn scope_h(&self) -> f32 {
        if self.compact() { 32.0 } else { 36.0 }
    }

    /// The Shift pad: as tall as the dock allows next to its tabs, sliders and audit strip.
    pub fn pad(&self) -> [f32; 2] {
        let w = self.inst_inner();
        let fixed = if self.compact() { 440.0 } else { 480.0 };
        [w, (self.panel_h() - fixed).clamp(140.0, (w * 0.8).max(140.0)).floor()]
    }

    /// The Color tool's picker field.
    pub fn color_field(&self) -> [f32; 2] {
        let w = self.inst_inner();
        let fixed = match (self.three(), self.compact()) {
            (true, _) => 580.0,
            (false, true) => 650.0,
            (false, false) => 680.0,
        };
        [w, (self.panel_h() - fixed).clamp(150.0, w).floor()]
    }
}

pub fn solve(w: f32, h: f32) -> Frame {
    let zoom = (w / 960.0).min(h / 660.0).clamp(0.70, 1.0);
    let (w, h) = if zoom < 1.0 { (w / zoom, h / zoom) } else { (w, h) };
    let tier = if w < 1120.0 || h < 740.0 {
        Tier::Compact
    } else if w < 1480.0 {
        Tier::Regular
    } else {
        Tier::Wide
    };
    let compact = tier == Tier::Compact;
    let columns = if w >= THREE_COLUMNS_W { 3 } else { 2 };
    let bar_h = if compact { 44.0 } else { 48.0 };
    let rail_h = if compact { 48.0 } else { 60.0 };
    let dock_w = match (columns, tier) {
        (3, Tier::Wide) => 304.0,
        (3, _) => 272.0,
        (_, Tier::Compact) => 304.0,
        _ => 340.0,
    };
    let (pad, gap) = if compact { (6.0, 6.0) } else { (8.0, 8.0) };
    let docks = if columns == 3 { 2.0 } else { 1.0 };
    let main_w = (w - 2.0 * P - docks * (G + dock_w)).floor();
    // Top padding, rail, two gaps and bottom padding leave the rest to stage and deck, halved.
    let avail = h - bar_h - G - rail_h - 2.0 * G - P;
    let stage_h = (avail / 2.0).floor();
    let deck_h = avail - stage_h;

    let (iw, ih) = (main_w - 2.0 * pad, stage_h - 2.0 * pad);
    let tabs_h = if compact { 30.0 } else { 34.0 };
    let hh = (ih - tabs_h - gap).min(iw / 1.6).floor();
    let hero = [(hh * 1.6).floor(), hh];
    Frame { tier, w, h, bar_h, rail_h, main_w, dock_w, columns, pad, gap, stage_h, hero, tabs_h, deck_h, zoom }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn regular_window_has_three_columns_and_equal_stage_and_deck() {
        let f = solve(1280.0, 820.0);
        assert_eq!(f.tier, Tier::Regular);
        assert!(f.three());
        assert_eq!(f.main_w, 1280.0 - 24.0 - 2.0 * (12.0 + 272.0));
        assert!((f.stage_h - f.deck_h).abs() <= 1.0);
    }

    #[test]
    fn narrow_window_has_one_dock() {
        let f = solve(960.0, 660.0);
        assert_eq!(f.tier, Tier::Compact);
        assert!(!f.three());
        assert_eq!(f.main_w, 960.0 - 24.0 - 12.0 - 304.0);
        assert!((f.stage_h - f.deck_h).abs() <= 1.0);
    }

    #[test]
    fn wide_window_uses_wider_docks() {
        let f = solve(1480.0, 860.0);
        assert_eq!(f.tier, Tier::Wide);
        assert_eq!(f.dock_w, 304.0);
        assert!(f.three());
    }

    #[test]
    fn hero_fits_inside_the_stage() {
        for (w, h) in [(960.0, 660.0), (1230.0, 800.0), (1280.0, 820.0), (1480.0, 860.0), (1920.0, 1080.0), (1270.0, 1380.0)] {
            let f = solve(w, h);
            assert!(f.hero[0] <= f.main_w - 2.0 * f.pad + 0.5, "{w}x{h}: {f:?}");
            assert!(f.hero[1] + f.gap + f.tabs_h <= f.stage_h - 2.0 * f.pad + 0.5, "{w}x{h}: {f:?}");
        }
    }
}
