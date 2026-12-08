use rune::{Key, KeyEvent, Tx};

use crate::{
    actions, motion,
    state::{Overlay, Peek, PeekBy, State, Target, Tool},
};

fn open(s: &mut State, tx: &mut Tx, overlay: Overlay) {
    tx.motion(motion::SETTLE);
    actions::toggle_overlay(s, overlay);
}

fn zoom(s: &mut State, z: f32) {
    s.ui.zoom = ((z * 10.0).round() / 10.0).clamp(0.8, 1.5);
    let z = s.ui.zoom;
    s.editor.lock().update_session_meta(|m| m.zoom = Some(z));
}

fn command(s: &mut State, c: char, shift: bool, tx: &mut Tx) -> bool {
    let typing = tx.text_focused();
    match c {
        's' => actions::save(s, tx, false),
        'z' if !typing => {
            if shift {
                actions::redo(s, tx)
            } else {
                actions::undo(s, tx)
            }
        }
        'y' if !typing => actions::redo(s, tx),
        'r' if shift => actions::revert_to_disk(s, tx),
        'o' => open(s, tx, Overlay::Themes),
        'l' => {
            tx.motion(motion::SNAP);
            actions::toggle_live(s, tx)
        }
        'k' => open(s, tx, Overlay::Keymap),
        'c' if !typing => {
            let Target::Key(key) = s.ui.target else { return false };
            actions::copy_hex(s, tx, key);
        }
        '=' | '+' => zoom(s, s.ui.zoom + 0.1),
        '-' => zoom(s, s.ui.zoom - 0.1),
        '0' => zoom(s, 1.0),
        _ => return false,
    }
    true
}

pub fn on_key(s: &mut State, e: &KeyEvent, tx: &mut Tx) -> bool {
    if let Key::Command(c) = &e.key {
        return command(s, *c, e.mods.shift, tx);
    }
    if e.key == Key::Enter && e.mods.cmd {
        actions::save(s, tx, true);
        return true;
    }
    if e.key == Key::Escape {
        if s.ui.dragging.is_some() {
            return false;
        }
        if s.ui.open.is_some() {
            tx.motion(motion::SNAP);
            s.ui.open = None;
            return true;
        }
        return false;
    }
    if tx.text_focused() || e.mods.cmd || e.mods.alt {
        return false;
    }
    let Key::Text(t) = &e.key else { return false };
    match t.as_str() {
        " " => {
            if matches!(s.ui.peek, Peek::Idle) && s.ui.compare != s.snap.active_variant {
                let name = s.ui.compare.clone();
                actions::peek_show(s, tx, name, PeekBy::Space);
            }
        }
        "d" | "D" => {
            tx.motion(motion::SETTLE);
            actions::set_tool(s, Tool::Shift)
        }
        "c" | "C" => {
            tx.motion(motion::SETTLE);
            actions::set_tool(s, Tool::Color)
        }
        "l" | "L" => {
            let Target::Key(key) = s.ui.target else { return false };
            actions::toggle_lock(s, tx, key);
        }
        "w" | "W" => actions::open_wallpaper(s, tx),
        "[" => actions::step_wallpaper(s, tx, -1),
        "]" => actions::step_wallpaper(s, tx, 1),
        "a" | "A" => open(s, tx, Overlay::Audit),
        "?" => open(s, tx, Overlay::Keymap),
        _ => return false,
    }
    true
}

pub fn on_key_up(s: &mut State, e: &KeyEvent, tx: &mut Tx) -> bool {
    if matches!(&e.key, Key::Text(t) if t == " ") && matches!(s.ui.peek, Peek::Showing { by: PeekBy::Space, .. }) {
        actions::peek_end(s, tx);
        return true;
    }
    false
}
