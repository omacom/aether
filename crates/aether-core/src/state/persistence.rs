use std::path::PathBuf;

use super::{
    EditorCore, EditorSnapshot, SaveThemeRequest, SaveThemeResult, Variant, VariantSource,
    clean_edit,
};
use crate::{
    Result,
    color::LockedKeys,
    error,
    files::parent,
    omarchy::{
        self, EditorTheme,
        overrides::prepare_overrides,
        themes::{filename, infer_mode, load_editor_theme_with_hash},
        toml_edit::save_editor_colors_toml,
    },
    session::{ThemeDraft, unix_ms},
};

impl EditorCore {
    pub fn open_initial_theme(&mut self, target: Option<&str>) -> Result<EditorSnapshot> {
        if let Some(target) = target.filter(|target| !target.trim().is_empty()) {
            return self.open_theme(target);
        }
        let last_path = self.meta.last_theme_path.clone();
        let last_name = self.meta.last_theme_name.clone();
        let current = omarchy::get_current_theme_name();
        for candidate in [
            last_path.as_deref(),
            last_name.as_deref(),
            Some(current.as_str()),
        ]
        .into_iter()
        .flatten()
        {
            if !candidate.is_empty()
                && let Ok(snapshot) = self.open_theme(candidate)
            {
                return Ok(snapshot);
            }
        }
        Ok(self.snapshot())
    }

    pub fn open_theme(&mut self, target: &str) -> Result<EditorSnapshot> {
        self.saver.flush()?;
        let (disk, sha) = load_editor_theme_with_hash(target)?;
        let draft = match self.store.load_draft(&disk.colors_path) {
            Ok(draft) => draft,
            Err(err) => {
                self.persistence_error = Some(err.to_string());
                None
            }
        };
        self.replace_theme(disk, sha, draft);
        Ok(self.snapshot())
    }

    pub fn reload_from_disk(&mut self) -> Result<EditorSnapshot> {
        let target = self.edit.colors_path.clone();
        if target.is_empty() {
            if !self.persist {
                let clean = clean_edit(&self.disk, self.disk_sha256.clone());
                self.restored_from_draft = false;
                self.draft_saved_at = None;
                return Ok(self.commit_edit(clean, None));
            }
            return Err(error("no open theme to reload"));
        }
        let (mut disk, sha) = load_editor_theme_with_hash(&target)?;
        disk.app_overrides.retain(|_, values| !values.is_empty());
        let clean = clean_edit(&disk, sha.clone());
        self.disk = disk;
        self.disk_sha256 = sha;
        self.restored_from_draft = false;
        self.draft_saved_at = None;
        self.extra_wallpapers.clear();
        if self.edit != clean {
            let previous = std::mem::replace(&mut self.edit, clean);
            if self.undo.len() == 100 {
                self.undo.pop_front();
            }
            self.undo.push_back(previous);
            self.redo.clear();
        }
        self.gesture = None;
        if self.persist {
            self.saver.clear_draft(&target)?;
            self.saver.flush()?;
        }
        Ok(self.snapshot())
    }

    pub fn revert(&mut self) -> Result<EditorSnapshot> {
        self.reload_from_disk()
    }

    fn replace_theme(&mut self, mut disk: EditorTheme, sha: String, draft: Option<ThemeDraft>) {
        disk.app_overrides.retain(|_, values| !values.is_empty());
        let mut edit = clean_edit(&disk, sha.clone());
        self.restored_from_draft = false;
        self.draft_saved_at = None;
        if let Some(mut draft) = draft.filter(|draft| has_edits(draft, &disk)) {
            self.restored_from_draft = true;
            self.draft_saved_at = Some(draft.saved_at_unix_ms);
            if draft.disk_sha256 == sha {
                draft.theme_name.clone_from(&disk.name);
                draft.theme_dir.clone_from(&disk.dir);
                draft.colors_path.clone_from(&disk.colors_path);
                draft.shifts.retain(|_, shift| !shift.is_zero());
                draft.locked_keys.retain(|_, locked| *locked);
                if draft
                    .variants
                    .iter()
                    .all(|variant| variant.name != "Original")
                {
                    draft.variants.insert(0, edit.variants[0].clone());
                }
                edit = draft;
            } else {
                let mut extra: Vec<_> = draft
                    .variants
                    .into_iter()
                    .filter(|variant| variant.name != "Original")
                    .collect();
                let reserved = "Unsaved draft";
                for index in 0..extra.len() {
                    if extra[index].name.eq_ignore_ascii_case(reserved) {
                        let mut suffix = 2;
                        loop {
                            let name = format!("{reserved} ({suffix})");
                            if !extra
                                .iter()
                                .any(|variant| variant.name.eq_ignore_ascii_case(&name))
                            {
                                extra[index].name = name;
                                break;
                            }
                            suffix += 1;
                        }
                    }
                }
                edit.variants.push(Variant {
                    name: reserved.into(),
                    description: "Recovered after colors.toml changed on disk".into(),
                    mode: draft.mode,
                    colors: draft.colors,
                    source: VariantSource::Pin,
                });
                edit.variants.extend(extra);
            }
        }
        self.edit = edit;
        self.disk = disk;
        self.disk_sha256 = sha;
        self.extra_wallpapers.clear();
        self.undo.clear();
        self.redo.clear();
        self.gesture = None;
        self.remember_open_theme();
    }

    fn remember_open_theme(&mut self) {
        self.meta.last_theme_path = Some(self.edit.colors_path.clone());
        self.meta.last_theme_name = Some(self.edit.theme_name.clone());
        self.queue_meta();
    }

    pub(super) fn queue_meta(&mut self) {
        if !self.persist {
            return;
        }
        if let Err(err) = self.saver.save_session(self.meta.clone()) {
            self.persistence_error = Some(err.to_string());
        }
    }

    pub(super) fn queue_draft(&mut self) {
        if !self.persist || self.edit.colors_path.is_empty() {
            return;
        }
        let result = if has_edits(&self.edit, &self.disk) {
            let mut draft = self.edit.clone();
            draft.disk_sha256.clone_from(&self.disk_sha256);
            draft.saved_at_unix_ms = unix_ms();
            self.saver.save_draft(draft)
        } else {
            self.draft_saved_at = None;
            self.restored_from_draft = false;
            self.saver.clear_draft(&self.edit.colors_path)
        };
        if let Err(err) = result {
            self.persistence_error = Some(err.to_string());
        }
    }

    pub fn save_theme(&mut self, request: SaveThemeRequest) -> Result<SaveThemeResult> {
        let path = if request.path.trim().is_empty() {
            &self.edit.colors_path
        } else {
            request.path.trim()
        };
        if path.is_empty() {
            return Err(error(
                "no theme is open; pass a colors.toml path or open a theme first",
            ));
        }
        let mut path = PathBuf::from(path);
        if path.is_dir() {
            path.push("colors.toml");
        }
        let dir = parent(&path);
        let mut edit = self.edit.clone();
        let explicit_colors = !request.colors.is_empty();
        if explicit_colors {
            edit.colors = request.colors;
            edit.base_colors.clone_from(&edit.colors);
            edit.shifts.clear();
        }
        if !request.mode.is_empty() {
            edit.mode = request.mode;
        }
        if !matches!(edit.mode.as_str(), "light" | "dark") {
            edit.mode = infer_mode(edit.colors.get("background").map_or("", String::as_str)).into();
        }
        if let Some(native) = request.native_colors {
            edit.native_colors = native;
        }
        if let Some(overrides) = request.app_overrides {
            edit.app_overrides = overrides;
        }
        edit.app_overrides = omarchy::clean_app_overrides(&edit.app_overrides)?;
        for app in omarchy::hand_written_apps(dir) {
            if edit.app_overrides.contains_key(&app) {
                return Err(error(format!(
                    "{} ships a hand-written {app} file; remove its overrides or the file first",
                    filename(dir)
                )));
            }
        }
        let same_target = std::fs::canonicalize(&path).is_ok_and(|target| {
            std::fs::canonicalize(&self.edit.colors_path).is_ok_and(|current| current == target)
        });
        let mut include: LockedKeys = edit
            .explicit_keys
            .iter()
            .cloned()
            .map(|key| (key, true))
            .collect();
        for (key, value) in &edit.colors {
            if !same_target
                || self
                    .disk
                    .colors
                    .get(key)
                    .is_none_or(|disk| !disk.eq_ignore_ascii_case(value.trim()))
            {
                include.insert(key.clone(), true);
            }
        }
        let prepared = prepare_overrides(
            dir,
            &edit.mode,
            &edit.colors,
            &edit.native_colors,
            &edit.app_overrides,
        )?;
        let backup = save_editor_colors_toml(
            &path,
            &edit.mode,
            &edit.colors,
            &edit.native_colors,
            &include,
            request.archive_backup,
        )?;
        let override_result = prepared.save(dir);
        let (disk, sha) = load_editor_theme_with_hash(&path.to_string_lossy())?;
        if override_result.is_ok() {
            edit.mode.clone_from(&disk.mode);
            edit.colors.clone_from(&disk.colors);
            edit.native_colors.clone_from(&disk.native_colors);
            if edit.shifts.is_empty() {
                edit.base_colors.clone_from(&disk.colors);
            }
        }
        edit.theme_name.clone_from(&disk.name);
        edit.theme_dir.clone_from(&disk.dir);
        edit.colors_path.clone_from(&disk.colors_path);
        edit.explicit_keys.clone_from(&disk.explicit_keys);
        edit.disk_sha256.clone_from(&sha);
        for variant in &mut edit.variants {
            if variant.name == "Original" {
                variant.mode.clone_from(&disk.mode);
                variant.colors.clone_from(&disk.colors);
            }
        }
        if !same_target {
            self.undo.clear();
            self.redo.clear();
        }
        self.gesture = None;
        self.disk = disk;
        self.disk_sha256 = sha;
        self.edit = edit;
        self.remember_open_theme();
        if override_result.is_ok() && !self.edit.has_extra_edits() {
            self.restored_from_draft = false;
            self.draft_saved_at = None;
            self.saver.clear_draft(&self.edit.colors_path)?;
        } else {
            self.queue_draft();
        }
        self.saver.flush()?;
        override_result?;
        if request.apply {
            if self.disk.is_omarchy_theme && !self.edit.theme_name.is_empty() {
                omarchy::apply_theme_skip_background(&self.edit.theme_name)?;
            } else {
                self.apply_live_preview()?;
            }
        }
        Ok(SaveThemeResult {
            saved_path: path.to_string_lossy().into(),
            backup_path: backup
                .map(|path| path.to_string_lossy().into_owned())
                .unwrap_or_default(),
            applied: request.apply,
            state: self.snapshot(),
        })
    }

    pub fn apply_live_preview(&self) -> Result<()> {
        let edit = &self.edit;
        omarchy::apply_live_preview(
            &edit.mode,
            &edit.colors,
            &edit.native_colors,
            &edit.app_overrides,
        )
    }

    pub fn revert_preview(&self) -> Result<()> {
        omarchy::revert_preview()
    }
}

fn has_edits(draft: &ThemeDraft, disk: &EditorTheme) -> bool {
    draft.has_extra_edits()
        || draft.mode != disk.mode
        || draft.colors != disk.colors
        || draft.native_colors != disk.native_colors
        || draft.app_overrides != disk.app_overrides
        || draft.active_wallpaper != disk.active_wallpaper
}
