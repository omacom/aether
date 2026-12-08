use aether_core::{
    color::Colors,
    extraction::{
        decode_image_rgba, decode_rgba_from_memory, decode_thumbnail_rgba, dominant_color_weights,
        extract_dominant_colors, extract_styles, extract_styles_from_pixels, sample_pixels_from_memory,
    },
};
use rune::Pixels;

use crate::state::State;

pub const FIXTURES: [(&str, &str, &[u8]); 3] = [
    (
        "heavy-cream",
        include_str!("../fixtures/heavy-cream/colors.toml"),
        include_bytes!("../fixtures/heavy-cream/wallpaper.jpg"),
    ),
    (
        "infrared-snooze",
        include_str!("../fixtures/infrared-snooze/colors.toml"),
        include_bytes!("../fixtures/infrared-snooze/wallpaper.jpg"),
    ),
    (
        "bloom-protocol",
        include_str!("../fixtures/bloom-protocol/colors.toml"),
        include_bytes!("../fixtures/bloom-protocol/wallpaper.jpg"),
    ),
];

pub fn fixture_path(name: &str) -> String {
    format!("fixture://{name}/wallpaper.jpg")
}

fn fixture_bytes(path: &str) -> Option<&'static [u8]> {
    let name = path.strip_prefix("fixture://")?.split('/').next()?;
    FIXTURES.iter().find(|(n, _, _)| *n == name).map(|(_, _, b)| *b)
}

struct Decoded {
    wall: Option<Pixels>,
    thumb: Option<Pixels>,
    dominants: Vec<(String, f32)>,
}

fn pixels(data: aether_core::extraction::RgbaImageData) -> Pixels {
    Pixels::from_rgba(data.width, data.height, data.rgba)
}

fn weights(list: Vec<aether_core::extraction::WeightedColor>) -> Vec<(String, f32)> {
    let total: u32 = list.iter().map(|w| w.weight).sum::<u32>().max(1);
    list.into_iter().map(|w| (w.hex, w.weight as f32 / total as f32)).collect()
}

fn decode(path: &str, thumb_only: bool) -> Decoded {
    if let Some(bytes) = fixture_bytes(path) {
        let wall = (!thumb_only).then(|| decode_rgba_from_memory(bytes, 1280, 1280).ok().map(pixels)).flatten();
        let thumb = decode_rgba_from_memory(bytes, 240, 150).ok().map(pixels);
        let dominants = sample_pixels_from_memory(bytes)
            .ok()
            .and_then(|px| dominant_color_weights(&px, 6).ok())
            .map(weights)
            .unwrap_or_default();
        return Decoded { wall, thumb, dominants };
    }
    let wall = (!thumb_only).then(|| decode_image_rgba(path, 1600).ok().map(pixels)).flatten();
    let thumb = decode_thumbnail_rgba(path, 240, 150).ok().map(pixels);
    let dominants = extract_dominant_colors(path, 6).map(weights).unwrap_or_default();
    Decoded { wall, thumb, dominants }
}

fn store(s: &mut State, path: String, d: Decoded) {
    s.images.pending.remove(&path);
    if let Some(w) = d.wall {
        s.images.walls.insert(path.clone(), w);
    }
    if let Some(t) = d.thumb {
        s.images.thumbs.insert(path.clone(), t);
    }
    if !d.dominants.is_empty() {
        s.images.dominants.insert(path, d.dominants);
    }
}

pub fn ensure_wallpaper(s: &mut State, path: &str) {
    if path.is_empty() || s.images.walls.contains_key(path) || s.images.pending.contains(path) {
        return;
    }
    load(s, path, false);
}

pub fn ensure_thumbs(s: &mut State) {
    let paths: Vec<String> = s.snap.wallpapers.clone();
    for path in paths {
        if !s.images.thumbs.contains_key(&path) && !s.images.pending.contains(&path) {
            load(s, &path, true);
        }
    }
}

/// Thumbnails for the theme switcher rows (decoded off-thread in the app, inline in scenes).
pub fn ensure_theme_thumbs(s: &mut State) {
    let paths: Vec<String> = s.themes.iter().filter_map(|t| t.thumb.clone()).collect();
    for path in paths {
        if !s.images.thumbs.contains_key(&path) && !s.images.pending.contains(&path) {
            load(s, &path, true);
        }
    }
}

fn load(s: &mut State, path: &str, thumb_only: bool) {
    let path = path.to_owned();
    match s.handle.clone() {
        Some(handle) if !s.scene => {
            s.images.pending.insert(path.clone());
            let _ = rune::task::spawn("aether wallpaper", move || {
                let decoded = decode(&path, thumb_only);
                handle.update(move |s, tx| {
                    store(s, path, decoded);
                    let colors = crate::actions::shown_colors(s);
                    tx.color_motion(crate::motion::COLOR);
                    crate::sync::publish(s, &colors, crate::bus::How::Glide);
                });
            });
        }
        _ => {
            let decoded = decode(&path, thumb_only);
            store(s, path, decoded);
        }
    }
}

fn styles_for(path: &str, light: bool) -> Vec<(String, Colors)> {
    match fixture_bytes(path) {
        Some(bytes) => sample_pixels_from_memory(bytes)
            .ok()
            .and_then(|px| extract_styles_from_pixels(&px, light).ok())
            .unwrap_or_default(),
        None => extract_styles(path, light).unwrap_or_default(),
    }
}

pub fn ensure_styles(s: &mut State) {
    ensure_thumbs(s);
    let path = s.snap.active_wallpaper.clone();
    let mode = s.snap.mode.clone();
    if path.is_empty() || (s.styles.source == path && s.styles.mode == mode) || s.styles.pending {
        return;
    }
    let light = mode == "light";
    match s.handle.clone() {
        Some(handle) if !s.scene => {
            s.styles.pending = true;
            let _ = rune::task::spawn("aether styles", move || {
                let styles = styles_for(&path, light);
                handle.update(move |s, _| {
                    s.styles.pending = false;
                    s.styles.source = path;
                    s.styles.mode = mode;
                    s.styles.styles = styles;
                    if s.styles.source != s.snap.active_wallpaper || s.styles.mode != s.snap.mode {
                        ensure_styles(s);
                    }
                });
            });
        }
        _ => {
            s.styles.styles = styles_for(&path, light);
            s.styles.source = path;
            s.styles.mode = mode;
        }
    }
}
