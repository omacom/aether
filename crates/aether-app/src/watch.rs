//! Watches the open theme's colors.toml for edits made outside Aether.
//!
//! A worker thread stats the file every 1.5 s and re-reads it only when its mtime or length moved.
//! The parsed palette is compared with the editor's disk copy, so Aether's own saves never trip it.
//! A mismatch has to survive two polls, to skip a half-written file. A clean editor then reloads
//! quietly; one with a draft shows "Disk changed" instead.

use std::{
    fs,
    time::{Duration, SystemTime},
};

use aether_core::{SharedEditor, omarchy::editor_theme_from_toml};
use rune::{AppHandle, Tx};

use crate::{
    actions, motion,
    state::{Persist, State},
    tokens::Studio,
};

const EVERY: Duration = Duration::from_millis(1500);

/// Studio chrome dressed in the active Omarchy theme, with the colors.toml it came from.
pub fn omarchy_chrome() -> Option<(Studio, String)> {
    let content = fs::read_to_string(aether_core::omarchy::current_theme_colors_path()).ok()?;
    Some((chrome_from_toml(&content)?, content))
}

pub fn chrome_from_file(path: &std::path::Path) -> Option<Studio> {
    chrome_from_toml(&fs::read_to_string(path).ok()?)
}

fn chrome_from_toml(content: &str) -> Option<Studio> {
    let theme = editor_theme_from_toml("", content);
    let get = |k: &str| theme.colors.get(k).cloned();
    Some(Studio::from_theme(&theme.mode, &get("background")?, &get("foreground")?, &get("accent").or_else(|| get("blue"))?))
}

/// Polls the active Omarchy theme so the chrome follows the desktop when it changes theme,
/// including right after Save & Apply.
pub fn spawn_chrome(handle: AppHandle<State>) {
    let _ = std::thread::Builder::new().name("aether chrome watch".into()).spawn(move || {
        let mut stamp: Option<(SystemTime, u64)> = None;
        let mut last = omarchy_chrome().map(|(_, c)| c);
        loop {
            std::thread::sleep(EVERY);
            let path = aether_core::omarchy::current_theme_colors_path();
            let Ok(meta) = fs::metadata(&path) else { continue };
            let now = (meta.modified().unwrap_or(SystemTime::UNIX_EPOCH), meta.len());
            if stamp == Some(now) {
                continue;
            }
            stamp = Some(now);
            let Some((chrome, content)) = omarchy_chrome() else { continue };
            if last.as_deref() == Some(content.as_str()) {
                continue;
            }
            last = Some(content);
            handle.update(move |s: &mut State, tx: &mut Tx| {
                tx.motion(motion::SETTLE);
                s.set_chrome(chrome);
                actions::refresh(s, crate::bus::How::Snap);
            });
        }
    });
}

pub fn spawn(editor: SharedEditor, handle: AppHandle<State>) {
    let _ = std::thread::Builder::new().name("aether disk watch".into()).spawn(move || {
        let mut stamp: Option<(String, SystemTime, u64)> = None;
        let mut pending = false;
        let mut flagged: Option<String> = None;
        loop {
            std::thread::sleep(EVERY);
            let (path, name) = {
                let core = editor.lock();
                (core.disk().colors_path.clone(), core.disk().name.clone())
            };
            if path.is_empty() {
                continue;
            }
            let Ok(meta) = fs::metadata(&path) else { continue };
            let now = (path.clone(), meta.modified().unwrap_or(SystemTime::UNIX_EPOCH), meta.len());
            if stamp.as_ref() == Some(&now) && !pending {
                continue;
            }
            stamp = Some(now);
            let Ok(content) = fs::read_to_string(&path) else { continue };
            let differs = editor_theme_from_toml(&name, &content).colors != *editor.lock().disk_colors();
            if !differs {
                pending = false;
                if flagged.take().is_some() {
                    handle.update(|s: &mut State, _tx: &mut Tx| {
                        if s.ui.persist == Persist::DiskChanged {
                            s.ui.persist = Persist::Idle;
                        }
                    });
                }
                continue;
            }
            if !pending {
                pending = true;
                continue;
            }
            pending = false;
            if flagged.as_deref() == Some(content.as_str()) {
                continue;
            }
            flagged = Some(content);
            handle.update(disk_changed);
        }
    });
}

fn disk_changed(s: &mut State, tx: &mut Tx) {
    if matches!(s.ui.persist, Persist::Saving | Persist::Failed(_)) {
        return;
    }
    tx.motion(motion::SETTLE);
    if s.snap.dirty {
        s.ui.persist = Persist::DiskChanged;
    } else {
        actions::commit(s, tx, aether_core::EditorCore::reload_from_disk);
    }
}
