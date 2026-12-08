pub mod cache;
pub mod dominant;
pub mod median_cut;
pub mod modes;
pub mod thumbnail;

use std::path::Path;

use crate::{Result, color::Colors, error, omarchy::editor_colors_from_palette};

pub use dominant::{WeightedColor, dominant_color_weights, extract_dominant_colors};
pub use modes::{EXTRACTION_MODES, generate_palette_by_mode, is_dark_color, is_monochrome_image};
pub use thumbnail::{
    RgbaImageData, decode_image_rgba, decode_rgba_from_memory, decode_thumbnail_rgba,
    sample_pixels_from_memory,
};

pub type AnsiPalette = [String; 16];

fn validate_mode(mode: &str) -> Result<()> {
    if EXTRACTION_MODES.contains(&mode) {
        Ok(())
    } else {
        Err(error(format!("unknown extraction mode {mode:?}")))
    }
}

pub fn is_image_file(path: impl AsRef<Path>) -> bool {
    path.as_ref()
        .extension()
        .and_then(|ext| ext.to_str())
        .is_some_and(|ext| {
            matches!(
                ext.to_ascii_lowercase().as_str(),
                "jpg" | "jpeg" | "png" | "gif" | "webp" | "bmp"
            )
        })
}

pub fn extract_colors(path: impl AsRef<Path>, light_mode: bool, mode: &str) -> Result<AnsiPalette> {
    let path = path.as_ref();
    validate_mode(mode)?;
    let key = cache::key_for_paths(&[path], light_mode, mode, false);
    if let Some(palette) = key.as_ref().and_then(cache::load_cached_palette) {
        return Ok(palette);
    }
    let pixels = thumbnail::load_and_sample_pixels(path)
        .map_err(|err| error(format!("color extraction failed: {err}")))?;
    let palette = palette_from_pixels(&pixels, light_mode, mode)?;
    if let Some(key) = key {
        let _ = cache::save_palette_to_cache(&key, &palette);
    }
    Ok(palette)
}

pub fn extract_theme_palette(
    path: impl AsRef<Path>,
    light_mode: bool,
    mode: &str,
) -> Result<Colors> {
    let path = path.as_ref();
    if !is_image_file(path) {
        return Err(error(format!("unsupported image file: {}", path.display())));
    }
    let palette = extract_colors(
        path,
        light_mode,
        if mode.is_empty() { "normal" } else { mode },
    )?;
    Ok(editor_colors_from_palette(&palette, light_mode))
}

pub fn extract_colors_from_images<P: AsRef<Path>>(
    paths: &[P],
    light_mode: bool,
    mode: &str,
) -> Result<(AnsiPalette, usize)> {
    validate_mode(mode)?;
    if paths.is_empty() {
        return Err(error("no images provided"));
    }
    let paths: Vec<_> = paths.iter().map(AsRef::as_ref).collect();
    let key = cache::key_for_paths(&paths, light_mode, mode, true);
    if let Some(palette) = key.as_ref().and_then(cache::load_cached_palette) {
        return Ok((palette, 0));
    }
    let mut pixels = vec![];
    let mut skipped = 0;
    for path in paths {
        if is_image_file(path)
            && let Ok(sample) = thumbnail::load_and_sample_pixels(path)
        {
            pixels.extend(sample);
        } else {
            skipped += 1;
        }
    }
    let palette = palette_from_pixels(&pixels, light_mode, mode)?;
    if let Some(key) = key {
        let _ = cache::save_palette_to_cache(&key, &palette);
    }
    Ok((palette, skipped))
}

pub fn palette_from_pixels(
    pixels: &[[f64; 3]],
    light_mode: bool,
    mode: &str,
) -> Result<AnsiPalette> {
    validate_mode(mode)?;
    let (dominant, counts) = median_cut::extract_dominant_colors_from_pixels(pixels, 48)
        .map_err(|err| error(format!("color extraction failed: {err}")))?;
    if dominant.len() < 8 {
        return Err(error("not enough colors extracted from image"));
    }
    let total: usize = counts.iter().sum();
    let weights: Vec<_> = counts
        .into_iter()
        .map(|count| count as f64 / total as f64)
        .collect();
    Ok(modes::normalize_brightness(generate_palette_by_mode(
        &dominant, &weights, light_mode, mode,
    )))
}

pub fn extract_styles_from_pixels(
    pixels: &[[f64; 3]],
    light_mode: bool,
) -> Result<Vec<(String, Colors)>> {
    let (dominant, counts) = median_cut::extract_dominant_colors_from_pixels(pixels, 48)
        .map_err(|err| error(format!("color extraction failed: {err}")))?;
    if dominant.len() < 8 {
        return Err(error("not enough colors extracted from image"));
    }
    let total: usize = counts.iter().sum();
    let weights: Vec<_> = counts
        .into_iter()
        .map(|count| count as f64 / total as f64)
        .collect();
    Ok(EXTRACTION_MODES
        .into_iter()
        .map(|mode| {
            let ansi = modes::normalize_brightness(generate_palette_by_mode(
                &dominant, &weights, light_mode, mode,
            ));
            (mode.into(), editor_colors_from_palette(&ansi, light_mode))
        })
        .collect())
}

pub fn extract_styles(path: impl AsRef<Path>, light_mode: bool) -> Result<Vec<(String, Colors)>> {
    let path = path.as_ref();
    if !is_image_file(path) {
        return Err(error(format!("unsupported image file: {}", path.display())));
    }
    let pixels = thumbnail::load_and_sample_pixels(path)
        .map_err(|err| error(format!("color extraction failed: {err}")))?;
    extract_styles_from_pixels(&pixels, light_mode)
}
