use std::{
    collections::BTreeMap,
    fs,
    path::{Path, PathBuf},
    process::Command,
};

use aether_core::{
    color::{ALL_CANONICAL_KEYS, is_hex_color},
    extraction::{
        AnsiPalette, EXTRACTION_MODES, WeightedColor, decode_image_rgba, decode_thumbnail_rgba,
        extract_dominant_colors, extract_theme_palette, palette_from_pixels,
        thumbnail::load_and_sample_pixels,
    },
};
use image::{Rgba, RgbaImage};
use serde::Deserialize;

#[derive(Deserialize)]
struct Reference {
    image: String,
    dominant: Vec<WeightedColor>,
    light: bool,
    palettes: BTreeMap<String, AnsiPalette>,
}

fn make_image(kind: &str, path: &Path) {
    let swatches = [
        [34, 16, 66],
        [247, 234, 204],
        [205, 22, 78],
        [66, 156, 69],
        [247, 200, 96],
        [57, 88, 219],
        [179, 62, 153],
        [49, 187, 202],
    ];
    let image = RgbaImage::from_fn(101, 73, |x, y| {
        let v = (30 + (x * 2 + y) % 175) as u8;
        let [r, g, b] = match kind {
            "mono" => [v / 2, v, 98 + v / 2],
            "grayscale" => [v; 3],
            _ => {
                let [r, g, b] = swatches[(x * 8 / 101) as usize];
                [
                    r + ((x + y) % 8) as u8,
                    g + ((x * 3 + y) % 9) as u8,
                    b + ((x + y * 3) % 11) as u8,
                ]
            }
        };
        let a = if x < 6 {
            50
        } else if (67..90).contains(&x) {
            190
        } else {
            255
        };
        Rgba([r, g, b, a])
    });
    image.save(path).unwrap();
}

#[test]
fn extraction_matches_go_for_all_modes_and_both_color_schemes() {
    let dir = tempfile::tempdir().unwrap();
    for line in include_str!("fixtures/go-extraction.jsonl").lines() {
        let entry: Reference = serde_json::from_str(line).unwrap();
        let path = dir.path().join(format!("{}.png", entry.image));
        make_image(&entry.image, &path);
        let dominant = extract_dominant_colors(&path, 8).unwrap();
        assert_eq!(dominant, entry.dominant, "{}", entry.image);
        assert_eq!(dominant.iter().map(|color| color.weight).sum::<u32>(), 100);
        let pixels = load_and_sample_pixels(&path).unwrap();
        if entry.image == "chromatic" {
            assert_eq!(entry.palettes.len(), EXTRACTION_MODES.len());
        }
        for (mode, expected) in entry.palettes {
            let actual = palette_from_pixels(&pixels, entry.light, &mode).unwrap();
            assert_eq!(
                actual, expected,
                "{} {mode} light={}",
                entry.image, entry.light
            );
        }
    }
}

#[test]
fn bounded_rgba_decode_and_extraction_produce_frontend_ready_results() {
    let root = match std::env::var_os("AETHER_TEST_CACHE_ROOT") {
        Some(root) => PathBuf::from(root),
        None => {
            let root = tempfile::tempdir().unwrap();
            let status = Command::new(std::env::current_exe().unwrap())
                .args([
                    "--exact",
                    "bounded_rgba_decode_and_extraction_produce_frontend_ready_results",
                ])
                .env("AETHER_TEST_CACHE_ROOT", root.path())
                .env("AETHER_CACHE_DIR", root.path().join("results"))
                .status()
                .unwrap();
            assert!(status.success());
            return;
        }
    };
    let path = root.join("color.png");
    make_image("chromatic", &path);
    let thumb = decode_thumbnail_rgba(&path, 28, 20).unwrap();
    assert!(thumb.width <= 28 && thumb.height <= 20);
    assert_eq!(thumb.rgba.len(), (thumb.width * thumb.height * 4) as usize);
    let full = decode_image_rgba(&path, 500).unwrap();
    assert_eq!((full.width, full.height), (101, 73));
    assert_eq!(&full.rgba[..4], &[34, 16, 66, 50]);
    assert!(decode_image_rgba(&path, 0).is_err());
    let palette = extract_theme_palette(&path, false, "normal").unwrap();
    assert_eq!(palette.len(), ALL_CANONICAL_KEYS.len());
    assert!(palette.values().all(|hex| is_hex_color(hex)));
    let cache = root.join("results");
    let entries: Vec<_> = fs::read_dir(&cache)
        .unwrap()
        .map(|entry| entry.unwrap().path())
        .collect();
    assert_eq!(entries.len(), 1);
    let key = entries[0].file_stem().unwrap().to_str().unwrap();
    let cached = aether_core::extraction::cache::load_cached_palette(key).unwrap();
    assert_eq!(
        aether_core::omarchy::editor_colors_from_palette(&cached, false),
        palette
    );
    fs::write(&entries[0], b"partial").unwrap();
    assert_eq!(
        extract_theme_palette(&path, false, "normal").unwrap(),
        palette
    );
    assert!(aether_core::extraction::cache::load_cached_palette(key).is_some());
    make_image("mono", &path);
    assert_ne!(
        extract_theme_palette(&path, false, "normal").unwrap(),
        palette
    );
    assert_eq!(fs::read_dir(cache).unwrap().count(), 2);
    assert!(extract_theme_palette(&path, false, "missing").is_err());
}
