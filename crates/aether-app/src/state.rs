use std::collections::HashMap;

use aether_core::{
    EditorCore, EditorSnapshot, SharedEditor,
    color::{Colors, GroupShift, GroupShifts},
    omarchy::{EditorTheme, ThemeSummary},
};
use rune::{AppHandle, Pixels, TextEdit};
use rune_kit::{Kit, PaletteSeed, PopupBackdrop};

use crate::{bus::Bus, tokens::Studio};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Tool {
    Shift,
    Wallpaper,
    Color,
}

impl Tool {
    pub fn id(self) -> &'static str {
        match self {
            Tool::Shift => "shift",
            Tool::Wallpaper => "wallpaper",
            Tool::Color => "color",
        }
    }

    pub fn from_id(id: &str) -> Tool {
        match id {
            "wallpaper" => Tool::Wallpaper,
            "color" => Tool::Color,
            _ => Tool::Shift,
        }
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Group {
    All,
    Surfaces,
    Text,
    Ui,
    Ansi,
}

impl Group {
    pub const ALL: [Group; 5] = [Group::All, Group::Surfaces, Group::Text, Group::Ui, Group::Ansi];

    pub fn id(self) -> &'static str {
        match self {
            Group::All => "all",
            Group::Surfaces => "surfaces",
            Group::Text => "text",
            Group::Ui => "ui",
            Group::Ansi => "ansi",
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Group::All => "All",
            Group::Surfaces => "Surfaces",
            Group::Text => "Text",
            Group::Ui => "UI",
            Group::Ansi => "ANSI",
        }
    }

    pub fn from_id(id: &str) -> Group {
        Group::ALL.into_iter().find(|g| g.id() == id).unwrap_or(Group::All)
    }

    pub fn keys(self) -> &'static [&'static str] {
        aether_core::color::keys_for_group(self.id()).unwrap_or(&aether_core::color::ALL_CANONICAL_KEYS)
    }

    pub fn anchor(self) -> &'static str {
        match self {
            Group::Surfaces => "background",
            Group::Text => "foreground",
            Group::Ansi => "blue",
            Group::All | Group::Ui => "accent",
        }
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Plane {
    Tone,
    Tint,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Picker {
    /// "RGB" in the UI: every hue left to right, white at the top through pure colors to black
    /// (HSL over sRGB), with a saturation strip under it.
    Spectrum,
    /// The saturation × brightness square for one hue, with a hue strip under it.
    Hsv,
    Oklch,
}

impl Picker {
    pub fn id(self) -> &'static str {
        match self {
            Picker::Spectrum => "spectrum",
            Picker::Hsv => "hsv-square",
            Picker::Oklch => "oklch",
        }
    }

    pub fn from_id(id: &str) -> Self {
        match id {
            "hsv-square" => Picker::Hsv,
            "oklch" => Picker::Oklch,
            _ => Picker::Spectrum,
        }
    }
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Target {
    Key(&'static str),
    Override { app: String, key: String },
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum PeekBy {
    Card,
    Space,
}

#[derive(Clone, Debug, PartialEq)]
pub enum Peek {
    Idle,
    Armed { name: String, due: f64 },
    Showing { name: String, by: PeekBy },
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Overlay {
    Themes,
    Draft,
    Audit,
    Keymap,
}

#[derive(Clone, Debug, PartialEq)]
pub enum Persist {
    Idle,
    Restored { until: f64 },
    Saving,
    Failed(String),
    DiskChanged,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum DragKind {
    Drift,
    Slider(usize),
    Field,
    Hue,
}

#[derive(Clone, Debug)]
pub enum Gesture {
    Shift { group: Group, start: GroupShift, current: GroupShift },
    Color { key: String, start: String, current: String },
}

/// Shifting one app's colors. Omarchy apps have no shift of their own, so the session keeps the
/// app's palette from when it began and writes `base` shifted by `shifts` as overrides. Any other
/// change to the app's overrides (a direct edit, undo, the CLI) ends it.
#[derive(Clone, Debug)]
pub struct AppShift {
    pub app: &'static str,
    /// The app's palette (theme colors under its overrides) when the session began.
    pub base: Colors,
    /// The app's overrides when the session began, which Reset all restores.
    pub start: Colors,
    /// The overrides the session last wrote.
    pub written: Colors,
    pub shifts: GroupShifts,
}

pub struct Ui {
    pub tool: Tool,
    /// Which family of wallpaper styles the From wallpaper tool lists.
    pub style_family: usize,
    pub group: Group,
    pub plane: Plane,
    pub picker: Picker,
    pub target: Target,
    pub mat_surface: &'static str,
    pub hover_key: Option<&'static str>,
    pub compare: String,
    pub anchor_variant: String,
    pub peek: Peek,
    pub open: Option<Overlay>,
    /// The app shown on stage; `None` is the whole desktop.
    pub stage_app: Option<&'static str>,
    /// With an app on stage, the deck shows and edits that app's own colors instead of the theme's.
    pub app_only: bool,
    pub live: bool,
    pub live_due: Option<f64>,
    pub tally_at: f64,
    pub copied: Option<(&'static str, f64)>,
    pub arrivals: Vec<(String, f64)>,
    pub agent_until: f64,
    pub sweep_t0: Option<f32>,
    pub dragging: Option<DragKind>,
    pub persist: Persist,
    pub show_all: bool,
    pub query: TextEdit,
    pub switcher_cursor: usize,
    pub inputs: [TextEdit; 3],
    pub input_error: Option<usize>,
    pub held_hue: f64,
    /// Saturation the Spectrum field keeps showing while the color itself is grey.
    pub held_sat: f64,
    pub toast: Option<(String, f64)>,
    pub zoom: f32,
}

impl Default for Ui {
    fn default() -> Self {
        Ui {
            tool: Tool::Shift,
            style_family: 0,
            group: Group::All,
            plane: Plane::Tone,
            picker: Picker::Spectrum,
            target: Target::Key("accent"),
            mat_surface: "background",
            hover_key: None,
            compare: "Original".into(),
            anchor_variant: "Original".into(),
            peek: Peek::Idle,
            open: None,
            stage_app: None,
            app_only: false,
            live: false,
            live_due: None,
            tally_at: -10.0,
            copied: None,
            arrivals: vec![],
            agent_until: -10.0,
            sweep_t0: None,
            dragging: None,
            persist: Persist::Idle,
            show_all: false,
            query: TextEdit::new(""),
            switcher_cursor: 0,
            inputs: std::array::from_fn(|_| TextEdit::new("")),
            input_error: None,
            held_hue: 0.0,
            held_sat: 1.0,
            toast: None,
            zoom: 1.0,
        }
    }
}

#[derive(Clone, Default)]
pub struct Images {
    pub walls: HashMap<String, Pixels>,
    pub thumbs: HashMap<String, Pixels>,
    pub dominants: HashMap<String, Vec<(String, f32)>>,
    pub pending: std::collections::HashSet<String>,
}

#[derive(Clone, Default)]
pub struct StyleStrip {
    pub source: String,
    pub mode: String,
    pub styles: Vec<(String, Colors)>,
    pub pending: bool,
}

pub struct State {
    pub editor: SharedEditor,
    pub snap: EditorSnapshot,
    pub disk: EditorTheme,
    pub bus: Bus,
    pub ui: Ui,
    pub images: Images,
    pub themes: Vec<ThemeSummary>,
    pub drafts: Vec<String>,
    pub override_keys: HashMap<String, (String, Vec<String>)>,
    pub styles: StyleStrip,
    pub kit: Kit,
    /// The studio chrome. Dressed in the active Omarchy theme's colors and mode, never the edited
    /// theme's (headless scenes, which have no desktop, use plain grey chrome in the edited
    /// theme's mode).
    pub chrome: Studio,
    pub gesture: Option<Gesture>,
    /// Shift session for the deck app ("only this app"): app shifts live here, not in the theme.
    pub app_shift: Option<AppShift>,
    /// The deck app's overrides while a shift drag is in flight, before it commits.
    pub app_live: Option<Colors>,
    pub win: std::cell::Cell<(f32, f32)>,
    pub published_win: (f32, f32),
    pub popup: Option<rune::PopupMenuRequest>,
    pub handle: Option<AppHandle<State>>,
    pub scene: bool,
    pub recent: Vec<String>,
    pub unsupported: Option<aether_core::omarchy::SupportStatus>,
    pub logos: HashMap<&'static str, Pixels>,
}

pub fn kit_for(studio: &Studio) -> Kit {
    let mut k = Kit::from_palette(PaletteSeed { bg: studio.panel, fg: studio.ink, accent: studio.ink });
    k.metrics.popup_backdrop = Some(PopupBackdrop::frosted(20.0, 0.88));
    k
}

impl State {
    pub fn from_core(core: EditorCore, scene: bool) -> State {
        let snap = core.snapshot();
        let disk = core.disk().clone();
        let recent = core.recent_colors().to_vec();
        let mut s = State {
            editor: SharedEditor::new(core),
            snap: snap.clone(),
            disk,
            bus: Bus::default(),
            ui: Ui::default(),
            images: Images::default(),
            themes: vec![],
            drafts: vec![],
            override_keys: HashMap::new(),
            styles: StyleStrip::default(),
            kit: kit_for(&Studio::for_mode(&snap.mode)),
            chrome: Studio::for_mode(&snap.mode),
            gesture: None,
            app_shift: None,
            app_live: None,
            win: std::cell::Cell::new((1280.0, 820.0)),
            published_win: (0.0, 0.0),
            popup: None,
            handle: None,
            scene,
            recent,
            unsupported: None,
            logos: crate::boot::logos(),
        };
        s.ui.held_hue = crate::color_math::hue_of(crate::color_math::get(&s.snap.colors, "accent"));
        s
    }

    pub fn set_chrome(&mut self, chrome: Studio) {
        self.kit = kit_for(&chrome);
        self.chrome = chrome;
    }

    /// The app whose own colors the deck edits: the app on stage, with "only this app" on and a
    /// config file Aether generates.
    pub fn deck_app(&self) -> Option<&'static str> {
        let app = self.ui.stage_app.filter(|_| self.ui.app_only)?;
        (!self.snap.hand_written_apps.iter().any(|h| h == app)).then_some(app)
    }

    /// Whether an app's Omarchy template uses a palette key.
    pub fn app_uses(&self, app: &str, key: &str) -> bool {
        self.override_keys.get(app).is_some_and(|(_, keys)| keys.iter().any(|k| k == key))
    }

    pub fn studio(&self) -> Studio {
        self.chrome
    }

    pub fn kit(&self) -> &Kit {
        &self.kit
    }

    pub fn frame(&self) -> crate::layout::Frame {
        let (w, h) = self.win.get();
        crate::layout::solve(w / self.ui.zoom, h / self.ui.zoom)
    }

    pub fn selected_key(&self) -> &'static str {
        match &self.ui.target {
            Target::Key(k) => k,
            Target::Override { key, .. } => crate::bus::canonical(key).unwrap_or("accent"),
        }
    }

    pub fn locked(&self, key: &str) -> bool {
        self.snap.locked_keys.get(key) == Some(&true)
    }

    pub fn shift(&self, group: Group) -> GroupShift {
        let shifts = match (self.deck_app(), &self.app_shift) {
            (Some(app), Some(a)) if a.app == app => &a.shifts,
            (Some(_), _) => return GroupShift::default(),
            (None, _) => &self.snap.shifts,
        };
        shifts.get(group.id()).cloned().unwrap_or_default()
    }

    /// The deck app's palette: theme colors with its overrides on top.
    pub fn app_palette(&self, app: &str) -> Colors {
        let mut c = self.snap.colors.clone();
        if let Some(o) = self.snap.app_overrides.get(app) {
            c.extend(o.iter().map(|(k, v)| (k.clone(), v.clone())));
        }
        c
    }

    pub fn read_only(&self) -> bool {
        !self.snap.is_writable || self.snap.colors_path.is_empty() && !self.scene
    }

    pub fn variant_colors(&self, name: &str) -> Option<&Colors> {
        self.snap.variants.iter().find(|v| v.name == name).map(|v| &v.colors)
    }

    pub fn changed_keys(&self) -> Vec<&'static str> {
        aether_core::color::ALL_CANONICAL_KEYS
            .into_iter()
            .filter(|k| self.snap.colors.get(*k) != self.disk.colors.get(*k))
            .collect()
    }

    pub fn changed_apps(&self) -> Vec<String> {
        let mut apps: Vec<String> = self
            .snap
            .app_overrides
            .keys()
            .chain(self.disk.app_overrides.keys())
            .filter(|app| self.snap.app_overrides.get(*app) != self.disk.app_overrides.get(*app))
            .cloned()
            .collect();
        apps.sort();
        apps.dedup();
        apps
    }

    pub fn draft_count(&self) -> usize {
        self.changed_keys().len()
            + usize::from(self.snap.mode != self.disk.mode)
            + usize::from(self.snap.active_wallpaper != self.disk.active_wallpaper)
            + self.changed_apps().len()
    }

    pub fn wallpaper_index(&self) -> Option<usize> {
        self.snap.wallpapers.iter().position(|w| *w == self.snap.active_wallpaper)
    }
}
