use std::path::Path;

use crate::{
    Result,
    color::{
        AuditOptions, Colors, GroupShift, LockedKeys, apply_group_shifts, audit_palette,
        fix_contrast, is_hex_color, keys_for_group, shift_keys,
    },
    error,
    extraction::extract_theme_palette,
    omarchy::{clean_app_overrides, themes::filename},
    session::ThemeDraft,
};

use super::{EditorCore, EditorSnapshot, FixContrastResult, Variant, VariantSource};

fn normalized_colors(colors: Colors) -> Result<Colors> {
    colors
        .into_iter()
        .map(|(key, value)| {
            let hex = value.trim().to_ascii_lowercase();
            if is_hex_color(&hex) {
                Ok((key, hex))
            } else {
                Err(error(format!("invalid hex color for {key:?}: {value:?}")))
            }
        })
        .collect()
}

fn recompute(edit: &mut ThemeDraft) {
    edit.colors = apply_group_shifts(&edit.base_colors, &edit.shifts, &edit.locked_keys);
}

fn key_is_shifted(edit: &ThemeDraft, key: &str) -> bool {
    edit.locked_keys.get(key) != Some(&true)
        && edit.shifts.iter().any(|(group, shift)| {
            !shift.is_zero() && keys_for_group(group).is_some_and(|keys| keys.contains(&key))
        })
}

fn bake(edit: &mut ThemeDraft) {
    edit.base_colors.clone_from(&edit.colors);
    edit.shifts.clear();
}

impl EditorCore {
    pub fn set_mode(&mut self, mode: &str) -> Result<EditorSnapshot> {
        if !matches!(mode, "light" | "dark") {
            return Err(error("mode must be \"light\" or \"dark\""));
        }
        let mut edit = self.edit.clone();
        if edit.mode != mode {
            edit.mode = mode.into();
            edit.active_variant.clear();
        }
        Ok(self.commit_edit(edit, None))
    }

    pub fn set_color(&mut self, key: &str, hex: &str) -> Result<EditorSnapshot> {
        self.set_color_with_gesture(key, hex, None)
    }

    pub fn set_color_with_gesture(
        &mut self,
        key: &str,
        hex: &str,
        gesture: Option<&str>,
    ) -> Result<EditorSnapshot> {
        let hex = hex.trim().to_ascii_lowercase();
        if !is_hex_color(&hex) {
            return Err(error(format!("invalid hex color for {key:?}: {hex:?}")));
        }
        if self.edit.colors.get(key) == Some(&hex) {
            return Ok(self.snapshot());
        }
        let mut edit = self.edit.clone();
        if key_is_shifted(&edit, key) {
            bake(&mut edit);
        }
        edit.base_colors.insert(key.into(), hex);
        if let Err(index) = edit
            .explicit_keys
            .binary_search_by(|existing| existing.as_str().cmp(key))
        {
            edit.explicit_keys.insert(index, key.into());
        }
        recompute(&mut edit);
        edit.active_variant.clear();
        Ok(self.commit_edit(edit, gesture))
    }

    pub fn set_colors(
        &mut self,
        colors: Colors,
        mode: &str,
        native: Colors,
    ) -> Result<EditorSnapshot> {
        self.edit_colors(colors, mode, native, None)
    }

    pub fn set_native_colors(&mut self, native: Colors) -> Result<EditorSnapshot> {
        self.set_colors(Colors::new(), "", native)
    }

    fn edit_colors(
        &mut self,
        colors: Colors,
        mode: &str,
        native: Colors,
        gesture: Option<&str>,
    ) -> Result<EditorSnapshot> {
        if !matches!(mode, "" | "light" | "dark") {
            return Err(error("mode must be \"light\" or \"dark\""));
        }
        let colors = normalized_colors(colors)?;
        let mut edit = self.edit.clone();
        if !mode.is_empty() {
            edit.mode = mode.into();
        }
        if !colors.is_empty() {
            bake(&mut edit);
            edit.explicit_keys.extend(colors.keys().cloned());
            edit.explicit_keys.sort_unstable();
            edit.explicit_keys.dedup();
            edit.base_colors.extend(colors.clone());
            edit.colors.extend(colors);
            edit.active_variant.clear();
        }
        for (key, value) in native {
            if value.trim().is_empty() {
                edit.native_colors.remove(&key);
            } else {
                edit.native_colors.insert(key, value);
            }
        }
        Ok(self.commit_edit(edit, gesture))
    }

    pub fn update_shift(
        &mut self,
        group: &str,
        shift: GroupShift,
        gesture: Option<&str>,
    ) -> Result<EditorSnapshot> {
        self.shift_with_options(group, &[], shift, ShiftBehavior::default(), gesture)
    }

    pub(super) fn shift_with_options(
        &mut self,
        group: &str,
        keys: &[String],
        shift: GroupShift,
        behavior: ShiftBehavior,
        gesture: Option<&str>,
    ) -> Result<EditorSnapshot> {
        let mut edit = self.edit.clone();
        if keys.is_empty() {
            let group = if group.trim().is_empty() {
                "all".to_owned()
            } else {
                group.trim().to_ascii_lowercase()
            };
            if keys_for_group(&group).is_none() {
                return Err(error(format!(
                    "unknown group {group:?} (expected all, surfaces, text, ui, ansi)"
                )));
            }
            if shift.is_zero() {
                edit.shifts.remove(&group);
            } else {
                edit.shifts.insert(group, shift);
            }
            recompute(&mut edit);
        } else {
            edit.colors = shift_keys(&edit.colors, keys, &shift, &edit.locked_keys);
        }
        if let Some(opts) = behavior.enforce_contrast {
            edit.colors = fix_contrast(&edit.colors, &edit.locked_keys, opts).0;
        }
        if behavior.bake || !keys.is_empty() {
            bake(&mut edit);
        }
        edit.active_variant.clear();
        Ok(self.commit_edit(edit, gesture))
    }

    pub fn bake_shifts(&mut self) -> EditorSnapshot {
        let mut edit = self.edit.clone();
        bake(&mut edit);
        self.commit_edit(edit, None)
    }

    pub fn reset_group_shift(&mut self, group: &str) -> EditorSnapshot {
        let mut edit = self.edit.clone();
        let group = group.trim().to_ascii_lowercase();
        if group.is_empty() || group == "all_groups" {
            edit.shifts.clear();
        } else {
            edit.shifts.remove(&group);
        }
        recompute(&mut edit);
        self.commit_edit(edit, None)
    }

    pub fn reset_all_shifts(&mut self, reload_from_disk: bool) -> Result<EditorSnapshot> {
        if reload_from_disk {
            self.reload_from_disk()
        } else {
            Ok(self.reset_group_shift(""))
        }
    }

    pub fn toggle_locked(&mut self, key: &str) -> EditorSnapshot {
        let locked = self.edit.locked_keys.get(key) != Some(&true);
        let mut edit = self.edit.clone();
        if locked {
            if key_is_shifted(&edit, key)
                && let Some(value) = edit.colors.get(key)
            {
                edit.base_colors.insert(key.into(), value.clone());
            }
            edit.locked_keys.insert(key.into(), true);
        } else {
            edit.locked_keys.remove(key);
        }
        recompute(&mut edit);
        self.commit_edit(edit, None)
    }

    pub fn set_locked(&mut self, locks: LockedKeys) -> EditorSnapshot {
        let mut edit = self.edit.clone();
        for (key, value) in locks {
            if value {
                edit.locked_keys.insert(key, true);
            } else {
                edit.locked_keys.remove(&key);
            }
        }
        recompute(&mut edit);
        self.commit_edit(edit, None)
    }

    pub fn pin_variant(&mut self, name: &str, description: &str) -> Result<EditorSnapshot> {
        let mut edit = self.edit.clone();
        let name = name.trim();
        let taken = |candidate: &str| {
            edit.variants
                .iter()
                .any(|variant| variant.name.eq_ignore_ascii_case(candidate))
        };
        let name = if name.is_empty() || taken(name) {
            (1..)
                .map(|n| format!("V{n}"))
                .find(|name| !taken(name))
                .unwrap()
        } else {
            name.into()
        };
        edit.variants.push(Variant {
            name: name.clone(),
            description: description.into(),
            mode: edit.mode.clone(),
            colors: edit.colors.clone(),
            source: VariantSource::Pin,
        });
        edit.active_variant = name;
        Ok(self.commit_edit(edit, None))
    }

    pub fn push_variants(
        &mut self,
        variants: Vec<Variant>,
        select: &str,
        replace: bool,
    ) -> Result<EditorSnapshot> {
        let mut edit = self.edit.clone();
        if replace {
            edit.variants.retain(|variant| variant.name == "Original");
        }
        for mut variant in variants {
            variant.name = variant.name.trim().into();
            if variant.name.is_empty() {
                return Err(error("variant name is required"));
            }
            let colors = normalized_colors(variant.colors)
                .map_err(|err| error(format!("variant {:?} has {err}", variant.name)))?;
            variant.colors = edit.colors.clone();
            variant.colors.extend(colors);
            if !matches!(variant.mode.as_str(), "light" | "dark") {
                variant.mode.clone_from(&edit.mode);
            }
            if let Some(existing) = edit
                .variants
                .iter_mut()
                .find(|existing| existing.name.eq_ignore_ascii_case(&variant.name))
            {
                *existing = variant;
            } else {
                edit.variants.push(variant);
            }
        }
        if !select.is_empty() {
            select_variant(&mut edit, select)?;
        }
        Ok(self.commit_edit(edit, None))
    }

    pub fn select_variant(&mut self, name: &str) -> Result<EditorSnapshot> {
        let mut edit = self.edit.clone();
        select_variant(&mut edit, name)?;
        Ok(self.commit_edit(edit, None))
    }

    pub fn delete_variant(&mut self, name: &str) -> Result<EditorSnapshot> {
        if name.eq_ignore_ascii_case("Original") {
            return Err(error("cannot delete the Original variant"));
        }
        let mut edit = self.edit.clone();
        edit.variants
            .retain(|variant| !variant.name.eq_ignore_ascii_case(name));
        if edit.active_variant.eq_ignore_ascii_case(name) {
            edit.active_variant.clear();
        }
        Ok(self.commit_edit(edit, None))
    }

    pub fn set_active_wallpaper(&mut self, path: &str) -> EditorSnapshot {
        let mut edit = self.edit.clone();
        edit.active_wallpaper = path.into();
        if !path.is_empty()
            && !self
                .disk
                .wallpapers
                .iter()
                .chain(&self.extra_wallpapers)
                .any(|existing| existing == path)
        {
            self.extra_wallpapers.push(path.into());
        }
        self.commit_edit(edit, None)
    }

    pub fn set_app_overrides(
        &mut self,
        app: &str,
        colors: Colors,
        clear: bool,
    ) -> Result<EditorSnapshot> {
        let mut edit = self.edit.clone();
        let keys = edit.app_overrides.entry(app.into()).or_default();
        if clear {
            keys.clear();
        }
        keys.extend(colors);
        edit.app_overrides = clean_app_overrides(&edit.app_overrides)?;
        if edit.app_overrides.contains_key(app)
            && self.disk.hand_written_apps.iter().any(|hand| hand == app)
        {
            return Err(error(format!(
                "this theme ships a hand-written {app} file; edit it directly"
            )));
        }
        Ok(self.commit_edit(edit, None))
    }

    pub fn extract_from_wallpaper(
        &mut self,
        path: &str,
        mode: &str,
        light: Option<bool>,
        name: &str,
    ) -> Result<EditorSnapshot> {
        let path = if path.is_empty() {
            &self.edit.active_wallpaper
        } else {
            path
        };
        if path.is_empty() {
            return Err(error(
                "no wallpaper: pass path or set one with set_wallpaper",
            ));
        }
        let mode = if mode.is_empty() { "normal" } else { mode };
        let light_mode = light.unwrap_or(self.edit.mode == "light");
        let colors = extract_theme_palette(Path::new(path), light_mode, mode)?;
        let name = if name.is_empty() {
            format!("Wall · {mode}")
        } else {
            name.into()
        };
        let description = format!("Extracted from {}", filename(path));
        self.push_variants(
            vec![Variant {
                name: name.clone(),
                description,
                mode: if light_mode { "light" } else { "dark" }.into(),
                colors,
                source: VariantSource::Wallpaper,
            }],
            &name,
            false,
        )
    }

    pub fn fix_contrast(&mut self, opts: AuditOptions) -> FixContrastResult {
        let mut edit = self.edit.clone();
        let (colors, changed) = fix_contrast(&edit.colors, &edit.locked_keys, opts);
        edit.colors.clone_from(&colors);
        bake(&mut edit);
        if !changed.is_empty() {
            edit.active_variant.clear();
        }
        self.commit_edit(edit, None);
        FixContrastResult {
            audit: audit_palette(&colors, opts),
            colors,
            changed,
        }
    }
}

#[derive(Default)]
pub(super) struct ShiftBehavior {
    pub bake: bool,
    pub enforce_contrast: Option<AuditOptions>,
}

fn select_variant(edit: &mut ThemeDraft, name: &str) -> Result<()> {
    let variant = edit
        .variants
        .iter()
        .find(|variant| variant.name.eq_ignore_ascii_case(name))
        .ok_or_else(|| error(format!("variant {name:?} not found")))?;
    edit.base_colors.clone_from(&variant.colors);
    edit.colors.clone_from(&variant.colors);
    edit.shifts.clear();
    if matches!(variant.mode.as_str(), "light" | "dark") {
        edit.mode.clone_from(&variant.mode);
    }
    edit.active_variant.clone_from(&variant.name);
    Ok(())
}
