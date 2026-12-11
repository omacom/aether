mod dispatch;
mod edits;
mod persistence;

use std::{
    collections::VecDeque,
    sync::{Arc, Mutex, MutexGuard},
};

use serde::{Deserialize, Serialize};

use crate::{
    color::{
        ALL_CANONICAL_KEYS, AuditOptions, AuditReport, Colors, GroupShifts, LockedKeys,
        audit_palette,
    },
    omarchy::{
        AppOverrides, DesktopLook, EditorTheme,
        themes::{nullable_wallpapers, read_wallpapers},
    },
    session::{DebouncedSessionSaver, SESSION_VERSION, SessionMeta, SessionStore, ThemeDraft},
};

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum VariantSource {
    Original,
    #[default]
    Agent,
    Pin,
    Wallpaper,
}

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Variant {
    pub name: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub description: String,
    pub mode: String,
    pub colors: Colors,
    pub source: VariantSource,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct EditorSnapshot {
    pub theme_name: String,
    pub theme_dir: String,
    pub colors_path: String,
    pub is_writable: bool,
    pub is_omarchy_theme: bool,
    pub mode: String,
    pub base_colors: Colors,
    pub colors: Colors,
    pub explicit_keys: Vec<String>,
    pub native_colors: Colors,
    pub shifts: GroupShifts,
    pub locked_keys: LockedKeys,
    #[serde(
        serialize_with = "nullable_wallpapers",
        deserialize_with = "read_wallpapers"
    )]
    pub wallpapers: Vec<String>,
    pub active_wallpaper: String,
    pub variants: Vec<Variant>,
    pub active_variant: String,
    pub app_overrides: AppOverrides,
    pub hand_written_apps: Vec<String>,
    #[serde(default)]
    pub desktop: DesktopLook,
    pub dirty: bool,
    pub audit: AuditReport,
    pub restored_from_draft: bool,
    pub draft_saved_at: Option<u64>,
    pub can_undo: bool,
    pub can_redo: bool,
}

fn is_false(value: &bool) -> bool {
    !value
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct SaveThemeRequest {
    #[serde(skip_serializing_if = "String::is_empty")]
    pub path: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub mode: String,
    #[serde(skip_serializing_if = "Colors::is_empty")]
    pub colors: Colors,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub native_colors: Option<Colors>,
    #[serde(skip_serializing_if = "is_false", alias = "archive_backup")]
    pub archive_backup: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub app_overrides: Option<AppOverrides>,
    #[serde(skip_serializing_if = "is_false")]
    pub apply: bool,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct SaveThemeResult {
    pub saved_path: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub backup_path: String,
    pub applied: bool,
    pub state: EditorSnapshot,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct FixContrastResult {
    pub colors: Colors,
    #[serde(
        serialize_with = "nullable_wallpapers",
        deserialize_with = "read_wallpapers"
    )]
    pub changed: Vec<String>,
    pub audit: AuditReport,
}

pub struct EditorCore {
    disk: EditorTheme,
    disk_sha256: String,
    edit: ThemeDraft,
    extra_wallpapers: Vec<String>,
    undo: VecDeque<ThemeDraft>,
    redo: Vec<ThemeDraft>,
    gesture: Option<String>,
    restored_from_draft: bool,
    draft_saved_at: Option<u64>,
    store: SessionStore,
    saver: DebouncedSessionSaver,
    meta: SessionMeta,
    persistence_error: Option<String>,
    persist: bool,
}

impl Default for EditorCore {
    fn default() -> Self {
        Self::new()
    }
}

impl EditorCore {
    pub fn new() -> Self {
        Self::with_session_store(SessionStore::default())
    }

    pub fn in_memory(disk: EditorTheme) -> Self {
        let store = SessionStore::new(std::path::PathBuf::new());
        let edit = clean_edit(&disk, String::new());
        Self {
            disk,
            disk_sha256: String::new(),
            edit,
            extra_wallpapers: vec![],
            undo: VecDeque::new(),
            redo: vec![],
            gesture: None,
            restored_from_draft: false,
            draft_saved_at: None,
            saver: DebouncedSessionSaver::new(store.clone()),
            store,
            meta: SessionMeta::default(),
            persistence_error: None,
            persist: false,
        }
    }

    pub fn with_session_store(store: SessionStore) -> Self {
        let disk = EditorTheme {
            mode: "dark".into(),
            colors: default_editor_colors(),
            ..Default::default()
        };
        let (meta, persistence_error) = match store.load_session() {
            Ok(meta) => (meta.unwrap_or_default(), None),
            Err(err) => (SessionMeta::default(), Some(err.to_string())),
        };
        let edit = clean_edit(&disk, "".into());
        Self {
            disk,
            disk_sha256: String::new(),
            edit,
            extra_wallpapers: vec![],
            undo: VecDeque::new(),
            redo: vec![],
            gesture: None,
            restored_from_draft: false,
            draft_saved_at: None,
            saver: DebouncedSessionSaver::new(store.clone()),
            store,
            meta,
            persistence_error,
            persist: true,
        }
    }

    pub fn disk(&self) -> &EditorTheme {
        &self.disk
    }

    pub fn disk_colors(&self) -> &Colors {
        &self.disk.colors
    }

    pub fn snapshot(&self) -> EditorSnapshot {
        let edit = &self.edit;
        let mut wallpapers = self.disk.wallpapers.clone();
        for wallpaper in self
            .extra_wallpapers
            .iter()
            .chain(std::iter::once(&edit.active_wallpaper))
        {
            if !wallpaper.is_empty() && !wallpapers.contains(wallpaper) {
                wallpapers.push(wallpaper.clone());
            }
        }
        EditorSnapshot {
            theme_name: edit.theme_name.clone(),
            theme_dir: edit.theme_dir.clone(),
            colors_path: edit.colors_path.clone(),
            is_writable: self.disk.is_writable,
            is_omarchy_theme: self.disk.is_omarchy_theme,
            mode: edit.mode.clone(),
            base_colors: edit.base_colors.clone(),
            colors: edit.colors.clone(),
            explicit_keys: edit.explicit_keys.clone(),
            native_colors: edit.native_colors.clone(),
            shifts: edit.shifts.clone(),
            locked_keys: edit.locked_keys.clone(),
            wallpapers,
            active_wallpaper: edit.active_wallpaper.clone(),
            variants: edit.variants.clone(),
            active_variant: edit.active_variant.clone(),
            app_overrides: edit.app_overrides.clone(),
            hand_written_apps: self.disk.hand_written_apps.clone(),
            desktop: self.disk.desktop.clone(),
            dirty: self.is_dirty(),
            audit: audit_palette(&edit.colors, AuditOptions::default()),
            restored_from_draft: self.restored_from_draft,
            draft_saved_at: self.draft_saved_at,
            can_undo: !self.undo.is_empty(),
            can_redo: !self.redo.is_empty(),
        }
    }

    pub fn is_dirty(&self) -> bool {
        let edit = &self.edit;
        edit.mode != self.disk.mode
            || edit.colors != self.disk.colors
            || edit.app_overrides != self.disk.app_overrides
    }

    pub fn session_store(&self) -> &SessionStore {
        &self.store
    }
    pub fn session_meta(&self) -> &SessionMeta {
        &self.meta
    }
    pub fn persistence_error(&self) -> Option<&str> {
        self.persistence_error.as_deref()
    }

    pub fn update_session_meta(&mut self, update: impl FnOnce(&mut SessionMeta)) {
        update(&mut self.meta);
        self.meta.version = SESSION_VERSION;
        self.queue_meta();
    }

    pub fn add_recent_color(&mut self, color: &str) {
        let color = color.trim().to_ascii_lowercase();
        if !crate::color::is_hex_color(&color) {
            return;
        }
        self.update_session_meta(|meta| {
            meta.recent_colors.retain(|existing| *existing != color);
            meta.recent_colors.insert(0, color);
            meta.recent_colors.truncate(12);
        });
    }

    pub fn recent_colors(&self) -> &[String] {
        &self.meta.recent_colors
    }
    pub fn flush_session(&self) -> crate::Result<()> {
        self.saver.flush()
    }
    pub fn shutdown_session(&mut self) -> crate::Result<()> {
        self.saver.shutdown()
    }

    pub fn undo(&mut self) -> EditorSnapshot {
        self.gesture = None;
        if let Some(previous) = self.undo.pop_back() {
            let previous = self.for_current_disk(previous);
            self.redo.push(std::mem::replace(&mut self.edit, previous));
            self.queue_draft();
        }
        self.snapshot()
    }

    pub fn redo(&mut self) -> EditorSnapshot {
        self.gesture = None;
        if let Some(next) = self.redo.pop() {
            let next = self.for_current_disk(next);
            self.undo.push_back(std::mem::replace(&mut self.edit, next));
            self.queue_draft();
        }
        self.snapshot()
    }

    fn for_current_disk(&self, mut edit: ThemeDraft) -> ThemeDraft {
        edit.disk_sha256.clone_from(&self.disk_sha256);
        if let Some(original) = edit
            .variants
            .iter_mut()
            .find(|variant| variant.name == "Original")
        {
            original.mode.clone_from(&self.disk.mode);
            original.colors.clone_from(&self.disk.colors);
        }
        edit
    }

    pub fn end_gesture(&mut self) {
        self.gesture = None;
    }

    fn commit_edit(&mut self, edit: ThemeDraft, gesture: Option<&str>) -> EditorSnapshot {
        if edit != self.edit {
            let previous = std::mem::replace(&mut self.edit, edit);
            let coalescing =
                gesture.is_some() && self.gesture.as_deref() == gesture && self.redo.is_empty();
            if !coalescing {
                if self.undo.len() == 100 {
                    self.undo.pop_front();
                }
                self.undo.push_back(previous);
            }
            self.redo.clear();
            self.gesture = gesture.map(String::from);
            self.queue_draft();
        } else if gesture.is_none() {
            self.gesture = None;
        }
        self.snapshot()
    }
}

#[derive(Clone)]
pub struct SharedEditor {
    pub core: Arc<Mutex<EditorCore>>,
    change_listener: Option<Arc<dyn Fn() + Send + Sync>>,
}

impl SharedEditor {
    pub fn new(core: EditorCore) -> Self {
        Self::from_arc(Arc::new(Mutex::new(core)))
    }

    pub fn from_arc(core: Arc<Mutex<EditorCore>>) -> Self {
        Self {
            core,
            change_listener: None,
        }
    }

    pub fn with_change_listener(mut self, listener: impl Fn() + Send + Sync + 'static) -> Self {
        self.change_listener = Some(Arc::new(listener));
        self
    }

    pub fn lock(&self) -> MutexGuard<'_, EditorCore> {
        self.core
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
    }

    pub fn snapshot(&self) -> EditorSnapshot {
        self.lock().snapshot()
    }
}

fn clean_edit(disk: &EditorTheme, disk_sha256: String) -> ThemeDraft {
    ThemeDraft {
        version: SESSION_VERSION,
        theme_name: disk.name.clone(),
        theme_dir: disk.dir.clone(),
        colors_path: disk.colors_path.clone(),
        saved_at_unix_ms: 0,
        disk_sha256,
        mode: disk.mode.clone(),
        base_colors: disk.colors.clone(),
        colors: disk.colors.clone(),
        explicit_keys: disk.explicit_keys.clone(),
        native_colors: disk.native_colors.clone(),
        shifts: GroupShifts::new(),
        locked_keys: LockedKeys::new(),
        active_wallpaper: disk.active_wallpaper.clone(),
        active_variant: "Original".into(),
        variants: vec![Variant {
            name: "Original".into(),
            description: if disk.colors_path.is_empty() {
                ""
            } else {
                "Loaded from colors.toml"
            }
            .into(),
            mode: disk.mode.clone(),
            colors: disk.colors.clone(),
            source: VariantSource::Original,
        }],
        app_overrides: disk.app_overrides.clone(),
        compare: "Original".into(),
        picker: String::new(),
        plane: String::new(),
        instrument: String::new(),
    }
}

pub fn default_editor_colors() -> Colors {
    ALL_CANONICAL_KEYS
        .into_iter()
        .zip([
            "#11111b", "#181825", "#1e1e2e", "#313244", "#cdd6f4", "#ffffff", "#bac2de", "#a6adc8",
            "#6c7086", "#89b4fa", "#45475a", "#cdd6f4", "#f5e0dc", "#f38ba8", "#fab387", "#f9e2af",
            "#a6e3a1", "#94e2d5", "#89b4fa", "#cba6f7", "#b4785a", "#f38ba8", "#f9e2af", "#a6e3a1",
            "#94e2d5", "#89b4fa", "#cba6f7",
        ])
        .map(|(key, hex)| (key.into(), hex.into()))
        .collect()
}
