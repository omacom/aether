use std::{cmp::Reverse, path::Path};

use serde::{Deserialize, Serialize};

use super::{
    is_image_file,
    median_cut::{ColorEntry, median_cut},
    thumbnail::load_and_sample_pixels,
};
use crate::{
    Result,
    color::{hex_to_oklab, oklab_distance, rgb_to_oklab},
    error,
};

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct WeightedColor {
    pub hex: String,
    pub weight: u32,
}

pub fn extract_dominant_colors(path: impl AsRef<Path>, count: usize) -> Result<Vec<WeightedColor>> {
    let path = path.as_ref();
    if !is_image_file(path) {
        return Err(error(format!("unsupported image file: {}", path.display())));
    }
    dominant_color_weights(&load_and_sample_pixels(path)?, count)
}

pub fn dominant_color_weights(pixels: &[[f64; 3]], count: usize) -> Result<Vec<WeightedColor>> {
    if pixels.is_empty() {
        return Err(error("no pixels to analyze"));
    }
    if count == 0 {
        return Err(error("max must be at least 1"));
    }
    let mut entries = median_cut(pixels.iter().copied().map(rgb_to_oklab).collect(), count);
    if entries.is_empty() {
        return Err(error("no colors extracted from image"));
    }
    entries.sort_by_key(|entry| Reverse(entry.count));
    let mut merged: Vec<ColorEntry> = Vec::new();
    for entry in entries {
        let lab = hex_to_oklab(&entry.hex);
        if let Some(existing) = merged
            .iter_mut()
            .find(|other| oklab_distance(lab, hex_to_oklab(&other.hex)) < 0.02)
        {
            existing.count += entry.count;
        } else {
            merged.push(entry);
        }
    }
    merged.sort_by_key(|entry| Reverse(entry.count));
    let total = merged.iter().map(|entry| entry.count).sum::<usize>();
    let mut result: Vec<_> = merged
        .iter()
        .map(|entry| WeightedColor {
            hex: entry.hex.to_ascii_lowercase(),
            weight: (entry.count * 100 / total) as u32,
        })
        .collect();
    let mut order: Vec<_> = (0..merged.len()).collect();
    order.sort_by_key(|&i| Reverse(merged[i].count * 100 % total));
    let assigned: u32 = result.iter().map(|entry| entry.weight).sum();
    for i in order.into_iter().take((100 - assigned) as usize) {
        result[i].weight += 1;
    }
    Ok(result)
}
