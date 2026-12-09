use std::time::Duration;

use aether_core::{
    EditorCore, EditorSnapshot, Result,
    color::{AuditOptions, Colors, GroupShift},
    state::SaveThemeRequest,
};
use rune::Tx;

use crate::{
    bus::{How, canonical},
    motion,
    state::{Gesture, Group, Overlay, Peek, PeekBy, Persist, Picker, Plane, State, Target, Tool},
    sync,
};

pub const PEEK_ARM: f64 = 0.22;
pub const LIVE_DEBOUNCE: f64 = 0.5;

pub fn shown_colors(s: &State) -> Colors {
    if let Peek::Showing { name, .. } = &s.ui.peek
        && let Some(c) = s.variant_colors(name)
    {
        return c.clone();
    }
    s.snap.colors.clone()
}

pub fn refresh(s: &mut State, how: How) {
    let (snap, disk, recent) = {
        let core = s.editor.lock();
        (core.snapshot(), core.disk().clone(), core.recent_colors().to_vec())
    };
    let variants_before: Vec<String> = s.snap.variants.iter().map(|v| v.name.clone()).collect();
    let theme_changed = snap.colors_path != s.snap.colors_path;
    s.snap = snap;
    s.disk = disk;
    s.recent = recent;
    if theme_changed {
        s.ui.compare = "Original".into();
        s.ui.anchor_variant = "Original".into();
    }
    if !s.snap.active_variant.is_empty() {
        s.ui.anchor_variant.clone_from(&s.snap.active_variant);
    }
    if !s.snap.variants.iter().any(|v| v.name == s.ui.anchor_variant) {
        s.ui.anchor_variant = "Original".into();
    }
    if !s.snap.variants.iter().any(|v| v.name == s.ui.compare) {
        s.ui.compare = "Original".into();
    }
    if let Target::Override { app, .. } = &s.ui.target
        && s.snap.hand_written_apps.contains(app)
    {
        s.ui.target = Target::Key("accent");
    }
    let _ = variants_before;
    if let Some(a) = &s.app_shift {
        let now = s.snap.app_overrides.get(a.app).cloned().unwrap_or_default();
        if now != a.written || s.deck_app() != Some(a.app) {
            s.app_shift = None;
        }
    }
    let colors = shown_colors(s);
    sync::publish(s, &colors, how);
    sync_inputs(s);
}

pub fn sync_inputs(s: &mut State) {
    let hex = sync::target_hex(s, &s.snap.colors);
    s.ui.inputs[0] = rune::TextEdit::new(hex.clone());
    s.ui.inputs[1] = rune::TextEdit::new(crate::color_math::fmt_oklch(&hex));
    s.ui.inputs[2] = rune::TextEdit::new(crate::color_math::fmt_rgb(&hex));
    s.ui.input_error = None;
}

fn after_commit(s: &mut State, tx: &mut Tx) {
    tx.color_motion(motion::COLOR);
    refresh(s, How::Glide);
    schedule_live(s, tx);
}

pub fn commit(s: &mut State, tx: &mut Tx, f: impl FnOnce(&mut EditorCore) -> Result<EditorSnapshot>) -> bool {
    let result = f(&mut s.editor.lock());
    match result {
        Ok(_) => {
            after_commit(s, tx);
            true
        }
        Err(err) => {
            toast(s, tx, err.to_string());
            false
        }
    }
}

pub fn commit_ok(s: &mut State, tx: &mut Tx, f: impl FnOnce(&mut EditorCore) -> EditorSnapshot) {
    f(&mut s.editor.lock());
    after_commit(s, tx);
}

pub fn toast(s: &mut State, tx: &mut Tx, text: String) {
    let until = tx.clock() + 5.0;
    s.ui.toast = Some((text, until));
    tx.wake_at(until);
}

fn schedule_live(s: &mut State, tx: &mut Tx) {
    if s.ui.live && !s.scene {
        let due = tx.clock() + LIVE_DEBOUNCE;
        s.ui.live_due = Some(due);
        tx.wake_at(due);
    }
}

pub fn select_key(s: &mut State, tx: &mut Tx, key: &str) {
    let Some(key) = canonical(key) else { return };
    s.ui.target = Target::Key(key);
    if aether_core::color::SURFACE_KEYS.contains(&key) {
        s.ui.mat_surface = key;
    }
    if !s.frame().three() {
        s.ui.tool = Tool::Color;
    }
    let lch = aether_core::color::hex_to_oklch(crate::color_math::get(&s.snap.colors, key));
    if lch.c >= 0.002 {
        s.ui.held_hue = lch.h;
    }
    s.editor.lock().update_session_meta(|m| m.selected_key = Some(key.into()));
    tx.motion(motion::SETTLE);
    refresh(s, How::Glide);
}

pub fn select_override(s: &mut State, tx: &mut Tx, app: &str, key: &str) {
    s.ui.target = Target::Override { app: app.into(), key: key.into() };
    if !s.frame().three() {
        s.ui.tool = Tool::Color;
    }
    tx.motion(motion::SETTLE);
    refresh(s, How::Glide);
}

/// Put one app (or the whole desktop, `None`) on stage.
pub fn set_stage_app(s: &mut State, tx: &mut Tx, app: Option<&'static str>) {
    if s.ui.stage_app == app {
        return;
    }
    s.ui.stage_app = app;
    retarget_for_deck(s);
    tx.motion(motion::SETTLE);
    refresh(s, How::Glide);
}

/// Keep the selected color in step with what the deck edits: the deck app's own value for the
/// key when "only this app" is on and the app uses it, the theme's otherwise.
fn retarget_for_deck(s: &mut State) {
    let key = s.selected_key();
    s.ui.target = match s.deck_app() {
        Some(app) if s.app_uses(app, key) => Target::Override { app: app.into(), key: key.into() },
        _ => Target::Key(key),
    };
}

/// Flip whether the deck edits the app on stage only.
pub fn toggle_app_only(s: &mut State, tx: &mut Tx) {
    s.ui.app_only = !s.ui.app_only;
    retarget_for_deck(s);
    tx.motion(motion::SETTLE);
    refresh(s, How::Glide);
}

/// A click on a deck tile or a preview color: the theme color, or the deck app's own value for
/// it when "only this app" is on (keys the app never reads do nothing then).
pub fn press_deck_key(s: &mut State, tx: &mut Tx, key: &'static str) {
    match s.deck_app() {
        Some(app) if s.app_uses(app, key) => select_override(s, tx, app, key),
        Some(_) => {}
        None => select_key(s, tx, key),
    }
}

pub fn hover_key(s: &mut State, key: Option<&'static str>) {
    if s.ui.hover_key != key {
        s.ui.hover_key = key;
        let colors = shown_colors(s);
        sync::publish(s, &colors, How::Snap);
    }
}

pub fn set_tool(s: &mut State, tool: Tool) {
    s.ui.tool = tool;
    if tool == Tool::Wallpaper {
        crate::images::ensure_styles(s);
    }
    s.editor.lock().update_session_meta(|m| m.instrument = Some(tool.id().into()));
}

/// A deck heading was clicked: shift that group, and show the Shift tool.
pub fn scope_from_heading(s: &mut State, tx: &mut Tx, group: Group) {
    tx.motion(motion::SETTLE);
    set_group(s, tx, group);
    if s.ui.tool != Tool::Shift {
        set_tool(s, Tool::Shift);
    }
}

pub fn set_group(s: &mut State, tx: &mut Tx, group: Group) {
    s.ui.group = group;
    s.editor.lock().update_session_meta(|m| m.active_group = Some(group.id().into()));
    tx.motion(motion::SETTLE);
    let colors = shown_colors(s);
    sync::publish(s, &colors, How::Snap);
}

pub fn set_plane(s: &mut State, plane: Plane) {
    s.ui.plane = plane;
    s.editor.lock().update_session_meta(|m| {
        m.plane = Some(if plane == Plane::Tone { "tone" } else { "tint" }.into())
    });
    let colors = shown_colors(s);
    sync::publish(s, &colors, How::Snap);
}

pub fn set_picker(s: &mut State, picker: Picker) {
    s.ui.picker = picker;
    s.editor.lock().update_session_meta(|m| {
        m.picker = Some(picker.id().into())
    });
    let colors = shown_colors(s);
    sync::publish(s, &colors, How::Snap);
}

pub fn set_mode(s: &mut State, tx: &mut Tx, mode: &str) {
    if s.snap.mode != mode {
        commit(s, tx, |c| c.set_mode(mode));
    }
}

pub fn toggle_lock(s: &mut State, tx: &mut Tx, key: &str) {
    let key = key.to_owned();
    tx.motion(motion::SNAP);
    commit_ok(s, tx, |c| c.toggle_locked(&key));
}

pub fn undo(s: &mut State, tx: &mut Tx) {
    commit_ok(s, tx, EditorCore::undo);
}

pub fn redo(s: &mut State, tx: &mut Tx) {
    commit_ok(s, tx, EditorCore::redo);
}

pub fn revert_to_disk(s: &mut State, tx: &mut Tx) {
    s.ui.open = None;
    commit(s, tx, EditorCore::revert);
}

pub fn select_variant(s: &mut State, tx: &mut Tx, name: &str) {
    if s.snap.active_variant == name {
        return;
    }
    let previous = s.snap.active_variant.clone();
    let name = name.to_owned();
    if commit(s, tx, |c| c.select_variant(&name)) && !previous.is_empty() {
        s.ui.compare = previous;
        let compare = s.ui.compare.clone();
        s.editor.lock().update_session_meta(|m| m.compare = Some(compare));
    }
    tx.scroll_into_view(format!("rail/card/{name}"));
}

pub fn set_compare(s: &mut State, name: &str) {
    s.ui.compare = name.into();
}

pub fn delete_variant(s: &mut State, tx: &mut Tx, name: &str) {
    let name = name.to_owned();
    commit(s, tx, |c| c.delete_variant(&name));
}

pub fn pin_variant(s: &mut State, tx: &mut Tx) {
    let n = s.snap.variants.iter().filter(|v| v.source == aether_core::VariantSource::Pin).count() + 1;
    let name = format!("Pin {n}");
    commit(s, tx, |c| c.pin_variant(&name, "Pinned from the editor"));
}

pub fn peek_show(s: &mut State, tx: &mut Tx, name: String, by: PeekBy) {
    if s.variant_colors(&name).is_none() {
        return;
    }
    s.ui.peek = Peek::Showing { name, by };
    tx.color_motion(motion::COLOR);
    let colors = shown_colors(s);
    sync::publish(s, &colors, How::Glide);
}

pub fn peek_end(s: &mut State, tx: &mut Tx) {
    if s.ui.peek == Peek::Idle {
        return;
    }
    s.ui.peek = Peek::Idle;
    tx.color_motion(motion::COLOR);
    let colors = s.snap.colors.clone();
    sync::publish(s, &colors, How::Glide);
}

pub fn arm_peek(s: &mut State, tx: &mut Tx, name: &str) {
    let due = tx.clock() + PEEK_ARM;
    s.ui.peek = Peek::Armed { name: name.into(), due };
    tx.wake_at(due);
}

pub fn release_card(s: &mut State, tx: &mut Tx, name: &str) {
    match std::mem::replace(&mut s.ui.peek, Peek::Idle) {
        Peek::Showing { .. } => {
            s.ui.peek = Peek::Showing { name: name.into(), by: PeekBy::Card };
            peek_end(s, tx);
        }
        _ => select_variant(s, tx, name),
    }
}

pub fn set_wallpaper(s: &mut State, tx: &mut Tx, path: &str) {
    let path = path.to_owned();
    commit_ok(s, tx, |c| c.set_active_wallpaper(&path));
    crate::images::ensure_wallpaper(s, &path);
}

pub fn step_wallpaper(s: &mut State, tx: &mut Tx, delta: i32) {
    let n = s.snap.wallpapers.len();
    if n == 0 {
        return;
    }
    let i = s.wallpaper_index().unwrap_or(0) as i32;
    let next = (i + delta).rem_euclid(n as i32) as usize;
    let path = s.snap.wallpapers[next].clone();
    set_wallpaper(s, tx, &path);
}

pub fn apply_style(s: &mut State, tx: &mut Tx, style: &str) {
    if let Some(app) = s.deck_app() {
        let Some((_, colors)) = s.styles.styles.iter().find(|(id, _)| id == style) else { return };
        let keys = s.override_keys.get(app).map(|(_, k)| k.clone()).unwrap_or_default();
        let picked: Colors = colors.iter().filter(|(k, _)| keys.contains(k)).map(|(k, v)| (k.clone(), v.clone())).collect();
        tx.motion(motion::SETTLE);
        commit(s, tx, |c| c.set_app_overrides(app, picked, false));
        return;
    }
    let label = crate::palette_meta::style_label(style).to_owned();
    if s.snap.variants.iter().any(|v| v.name == label) {
        select_variant(s, tx, &label);
        return;
    }
    let Some((_, colors)) = s.styles.styles.iter().find(|(id, _)| id == style) else { return };
    let variant = aether_core::Variant {
        name: label.clone(),
        description: format!("{label} palette from the wallpaper"),
        mode: s.snap.mode.clone(),
        colors: colors.clone(),
        source: aether_core::VariantSource::Wallpaper,
    };
    let previous = s.snap.active_variant.clone();
    if commit(s, tx, |c| c.push_variants(vec![variant], &label, false)) && !previous.is_empty() {
        s.ui.compare = previous;
    }
}

pub fn set_target_color(s: &mut State, tx: &mut Tx, hex: &str) {
    let hex = hex.to_ascii_lowercase();
    match s.ui.target.clone() {
        Target::Key(key) => {
            if s.locked(key) || s.read_only() {
                return;
            }
            if commit(s, tx, |c| c.set_color(key, &hex)) {
                s.editor.lock().add_recent_color(&hex);
                refresh(s, How::Glide);
            }
        }
        Target::Override { app, key } => {
            let colors = Colors::from([(key, hex.clone())]);
            if commit(s, tx, |c| c.set_app_overrides(&app, colors, false)) {
                s.editor.lock().add_recent_color(&hex);
                refresh(s, How::Glide);
            }
        }
    }
}

pub fn restore_disk_value(s: &mut State, tx: &mut Tx) {
    let disk = match &s.ui.target {
        Target::Key(k) => s.disk.colors.get(*k).cloned(),
        Target::Override { app, key } => {
            let mut remaining = s.snap.app_overrides.get(app).cloned().unwrap_or_default();
            remaining.remove(key);
            let app = app.clone();
            commit(s, tx, |c| c.set_app_overrides(&app, remaining, true));
            return;
        }
    };
    if let Some(hex) = disk {
        set_target_color(s, tx, &hex);
    }
}

pub fn remove_override(s: &mut State, tx: &mut Tx, app: &str, key: &str) {
    let mut remaining = s.snap.app_overrides.get(app).cloned().unwrap_or_default();
    remaining.remove(key);
    let app = app.to_owned();
    commit(s, tx, |c| c.set_app_overrides(&app, remaining, true));
}

pub fn fix_contrast(s: &mut State, tx: &mut Tx) {
    s.editor.lock().fix_contrast(AuditOptions::default());
    after_commit(s, tx);
}

/// Starts (or continues) shifting the deck app's own colors.
fn app_shift_session<'a>(s: &'a mut State, app: &'static str) -> &'a mut crate::state::AppShift {
    if s.app_shift.as_ref().is_none_or(|a| a.app != app) {
        let start = s.snap.app_overrides.get(app).cloned().unwrap_or_default();
        s.app_shift = Some(crate::state::AppShift {
            app,
            base: s.app_palette(app),
            written: start.clone(),
            start,
            shifts: Default::default(),
        });
    }
    s.app_shift.as_mut().unwrap()
}

/// The overrides an app shift writes: the session's starting overrides, plus every color the
/// app uses that the shifts moved.
fn app_shift_overrides(s: &State, app: &str, shifts: &aether_core::color::GroupShifts) -> Colors {
    let Some(a) = &s.app_shift else { return Colors::new() };
    let shifted = aether_core::color::apply_group_shifts(&a.base, shifts, &s.snap.locked_keys);
    let mut out = a.start.clone();
    for key in s.override_keys.get(app).map(|(_, k)| k.as_slice()).unwrap_or_default() {
        if let (Some(new), Some(old)) = (shifted.get(key), a.base.get(key))
            && new != old
        {
            out.insert(key.clone(), new.clone());
        }
    }
    out
}

fn commit_app_shift(s: &mut State, tx: &mut Tx, app: &'static str) {
    let Some(shifts) = s.app_shift.as_ref().map(|a| a.shifts.clone()) else { return };
    let overrides = app_shift_overrides(s, app, &shifts);
    if let Some(a) = s.app_shift.as_mut() {
        a.written = overrides.clone();
    }
    s.app_live = None;
    commit(s, tx, |c| c.set_app_overrides(app, overrides, true));
}

pub fn bake(s: &mut State, tx: &mut Tx) {
    tx.motion(motion::SETTLE);
    if s.deck_app().is_some() {
        s.app_shift = None;
        refresh(s, How::Glide);
        return;
    }
    commit_ok(s, tx, EditorCore::bake_shifts);
}

pub fn reset_scope(s: &mut State, tx: &mut Tx, all: bool) {
    tx.motion(motion::SETTLE);
    if let Some(app) = s.deck_app() {
        if all {
            let start = s.app_shift.take().map(|a| a.start).unwrap_or_default();
            commit(s, tx, |c| c.set_app_overrides(app, start, true));
        } else {
            let group = s.ui.group.id();
            app_shift_session(s, app).shifts.remove(group);
            commit_app_shift(s, tx, app);
        }
        return;
    }
    if all {
        commit(s, tx, |c| c.reset_all_shifts(false));
    } else {
        let group = s.ui.group.id();
        commit_ok(s, tx, |c| c.reset_group_shift(group));
    }
}

pub fn reset_plane(s: &mut State, tx: &mut Tx) {
    let mut shift = s.shift(s.ui.group);
    match s.ui.plane {
        Plane::Tone => {
            shift.lightness = 0.0;
            shift.chroma_scale = 0.0;
        }
        Plane::Tint => {
            shift.shift_a = 0.0;
            shift.shift_b = 0.0;
        }
    }
    let group = s.ui.group.id();
    tx.motion(motion::SETTLE);
    if let Some(app) = s.deck_app() {
        app_shift_session(s, app).shifts.insert(group.into(), shift);
        commit_app_shift(s, tx, app);
        return;
    }
    commit(s, tx, |c| c.update_shift(group, shift, None));
}

pub fn copy_hex(s: &mut State, tx: &mut Tx, key: &'static str) {
    let hex = crate::color_math::get(&s.snap.colors, key).to_owned();
    tx.copy(hex);
    let until = tx.clock() + 0.9;
    s.ui.copied = Some((key, until));
    tx.wake_at(until);
}

pub fn toggle_overlay(s: &mut State, overlay: Overlay) {
    if overlay == Overlay::Themes {
        crate::images::ensure_theme_thumbs(s);
    }
    s.ui.open = if s.ui.open.as_ref() == Some(&overlay) { None } else { Some(overlay) };
}

/// Show the From wallpaper tool.
pub fn open_wallpaper(s: &mut State, tx: &mut Tx) {
    tx.motion(motion::SETTLE);
    set_tool(s, if s.ui.tool == Tool::Wallpaper && s.frame().three() { Tool::Shift } else { Tool::Wallpaper });
}

pub fn toggle_live(s: &mut State, tx: &mut Tx) {
    s.ui.live = !s.ui.live;
    if s.ui.live {
        schedule_live(s, tx);
    } else {
        s.ui.live_due = None;
        if !s.scene {
            let editor = s.editor.clone();
            let _ = rune::task::spawn("aether revert preview", move || {
                let _ = editor.lock().revert_preview();
            });
        }
    }
}

pub fn save(s: &mut State, tx: &mut Tx, apply: bool) {
    if s.read_only() {
        return;
    }
    s.ui.persist = Persist::Saving;
    let request = SaveThemeRequest { apply, ..Default::default() };
    if s.scene || s.handle.is_none() {
        let result = s.editor.lock().save_theme(request);
        finish_save(s, tx, result.map(|_| ()).map_err(|e| e.to_string()), apply);
        return;
    }
    let editor = s.editor.clone();
    let handle = s.handle.clone().expect("handle");
    let _ = rune::task::spawn("aether save", move || {
        let result = editor.lock().save_theme(request).map(|_| ()).map_err(|e| e.to_string());
        handle.update(move |s, tx| finish_save(s, tx, result, apply));
    });
}

pub fn finish_save(s: &mut State, tx: &mut Tx, result: std::result::Result<(), String>, applied: bool) {
    match result {
        Ok(()) => {
            s.ui.persist = Persist::Idle;
            after_commit(s, tx);
            let studio = s.studio();
            let accent = crate::color_math::col(&s.snap.colors, "accent");
            s.bus.sweep.pulse(accent, studio.rim_bottom, Duration::from_millis(240));
            if applied {
                s.ui.sweep_t0 = Some(tx.t() as f32);
                tx.wake_after(Duration::from_millis(700));
            }
        }
        Err(err) => {
            s.ui.persist = Persist::Failed(err);
        }
    }
}

pub fn open_theme(s: &mut State, tx: &mut Tx, path: &str) {
    s.ui.open = None;
    s.ui.peek = Peek::Idle;
    let path = path.to_owned();
    if commit(s, tx, |c| c.open_theme(&path)) {
        let wall = s.snap.active_wallpaper.clone();
        crate::images::ensure_wallpaper(s, &wall);
        if s.snap.restored_from_draft {
            let until = tx.clock() + 4.0;
            s.ui.persist = Persist::Restored { until };
            tx.wake_at(until);
        }
    }
}

pub fn begin_shift(s: &mut State, tx: &mut Tx, kind: crate::state::DragKind) {
    if let Some(app) = s.deck_app() {
        app_shift_session(s, app);
    }
    let start = s.shift(s.ui.group);
    s.gesture = Some(Gesture::Shift { group: s.ui.group, start: start.clone(), current: start });
    s.ui.dragging = Some(kind);
    tx.motion(motion::SNAP);
}

pub fn track_shift(s: &mut State, tx: &mut Tx, f: impl FnOnce(&GroupShift, &mut GroupShift)) {
    let Some(Gesture::Shift { group, start, current }) = &mut s.gesture else { return };
    f(start, current);
    let (group, current) = (*group, current.clone());
    if let Some(app) = s.deck_app() {
        let mut shifts = s.app_shift.as_ref().map(|a| a.shifts.clone()).unwrap_or_default();
        shifts.insert(group.id().into(), current);
        s.app_live = Some(app_shift_overrides(s, app, &shifts));
        let colors = s.snap.colors.clone();
        sync::publish(s, &colors, How::Track);
        return;
    }
    let mut shifts = s.snap.shifts.clone();
    if current.is_zero() {
        shifts.remove(group.id());
    } else {
        shifts.insert(group.id().into(), current);
    }
    let colors = aether_core::color::apply_group_shifts(&s.snap.base_colors, &shifts, &s.snap.locked_keys);
    sync::publish(s, &colors, How::Track);
    let _ = tx;
}

pub fn end_shift(s: &mut State, tx: &mut Tx, escaped: bool) {
    s.ui.dragging = None;
    let Some(Gesture::Shift { group, current, start }) = s.gesture.take() else { return };
    if escaped || current == start {
        s.app_live = None;
        tx.color_motion(motion::COLOR);
        tx.motion(motion::SETTLE);
        let colors = s.snap.colors.clone();
        sync::publish(s, &colors, How::Glide);
        return;
    }
    if let Some(app) = s.deck_app() {
        tx.motion(motion::SNAP);
        app_shift_session(s, app).shifts.insert(group.id().into(), current);
        commit_app_shift(s, tx, app);
        s.editor.lock().end_gesture();
        return;
    }
    let id = group.id();
    tx.motion(motion::SNAP);
    commit(s, tx, |c| {
        let r = c.update_shift(id, current, Some("drift"));
        c.end_gesture();
        r
    });
}

pub fn begin_color(s: &mut State, tx: &mut Tx, kind: crate::state::DragKind) -> bool {
    let id = match &s.ui.target {
        Target::Key(k) if s.locked(k) || s.read_only() => return false,
        Target::Key(k) => (*k).to_owned(),
        Target::Override { app, key } => sync::ovr_id(app, key),
    };
    let start = sync::target_hex(s, &s.snap.colors);
    s.gesture = Some(Gesture::Color { key: id, start: start.clone(), current: start });
    s.ui.dragging = Some(kind);
    tx.motion(motion::SNAP);
    true
}

pub fn track_color(s: &mut State, tx: &mut Tx, hex: String) {
    let Some(Gesture::Color { key, current, .. }) = &mut s.gesture else { return };
    *current = hex.clone();
    let mut colors = s.snap.colors.clone();
    if !key.starts_with("ovr:") {
        colors.insert(key.clone(), hex);
    }
    sync::publish(s, &colors, How::Track);
    let _ = tx;
}

pub fn end_color(s: &mut State, tx: &mut Tx, escaped: bool) {
    s.ui.dragging = None;
    let Some(Gesture::Color { current, start, .. }) = s.gesture.take() else { return };
    if escaped || current == start {
        tx.color_motion(motion::COLOR);
        refresh(s, How::Glide);
        return;
    }
    set_target_color(s, tx, &current);
    s.editor.lock().end_gesture();
}

pub fn poll(s: &mut State, now: f64, tx: &mut Tx) -> bool {
    let mut changed = false;
    if let Peek::Armed { name, due } = &s.ui.peek
        && now >= *due
    {
        let name = name.clone();
        peek_show(s, tx, name, PeekBy::Card);
        changed = true;
    }
    if let Some(due) = s.ui.live_due
        && now >= due
    {
        s.ui.live_due = None;
        s.ui.tally_at = now;
        s.bus.tally.pulse(1.0, 0.55, Duration::from_millis(120));
        if !s.scene {
            let editor = s.editor.clone();
            let _ = rune::task::spawn("aether live preview", move || {
                let _ = editor.lock().apply_live_preview();
            });
        }
    }
    if let Persist::Restored { until } = s.ui.persist
        && now >= until
    {
        s.ui.persist = Persist::Idle;
        changed = true;
    }
    if let Some((_, until)) = s.ui.copied
        && now >= until
    {
        s.ui.copied = None;
        changed = true;
    }
    if let Some((_, until)) = &s.ui.toast
        && now >= *until
    {
        s.ui.toast = None;
        changed = true;
    }
    if let Some(t0) = s.ui.sweep_t0
        && tx.t() as f32 >= t0 + 0.7
    {
        s.ui.sweep_t0 = None;
        changed = true;
    }
    if s.ui.agent_until > 0.0 && now >= s.ui.agent_until {
        s.ui.agent_until = -10.0;
        changed = true;
    }
    let before = s.ui.arrivals.len();
    s.ui.arrivals.retain(|(_, at)| now < at + 1.0);
    changed |= before != s.ui.arrivals.len();
    changed
}

pub fn agent_changed(s: &mut State, tx: &mut Tx) {
    let before: Vec<String> = s.snap.variants.iter().map(|v| v.name.clone()).collect();
    tx.color_motion(motion::COLOR);
    refresh(s, How::Glide);
    let now = tx.clock();
    let fresh: Vec<String> =
        s.snap.variants.iter().filter(|v| !before.contains(&v.name)).map(|v| v.name.clone()).collect();
    for (i, name) in fresh.iter().enumerate() {
        s.ui.arrivals.push((name.clone(), now + i as f64 * 0.06));
    }
    if let Some(first) = fresh.first() {
        tx.scroll_into_view(format!("rail/card/{first}"));
    }
    s.ui.agent_until = now + 1.5;
    tx.wake_at(now + 1.5);
    let wall = s.snap.active_wallpaper.clone();
    crate::images::ensure_wallpaper(s, &wall);
}
