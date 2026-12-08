use std::{
    fs,
    path::{Path, PathBuf},
    time::UNIX_EPOCH,
};

use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};

use super::AnsiPalette;
use crate::{
    Result,
    color::is_hex_color,
    error,
    files::{atomic_write, env_path, home},
    session::unix_ms,
};

const CACHE_VERSION: u32 = 12;

#[derive(Serialize, Deserialize)]
struct CacheData {
    palette: AnsiPalette,
    timestamp: u64,
    version: u32,
}

pub fn cache_dir() -> PathBuf {
    env_path("AETHER_CACHE_DIR").unwrap_or_else(|| {
        env_path("XDG_CACHE_HOME")
            .filter(|path| path.is_absolute())
            .unwrap_or_else(|| home().join(".cache"))
            .join("aether/extraction")
    })
}

pub(super) fn key_for_paths(
    paths: &[&Path],
    light_mode: bool,
    mode: &str,
    multi: bool,
) -> Option<String> {
    let mut entries: Vec<_> = paths
        .iter()
        .filter_map(|path| {
            let meta = fs::metadata(path).ok()?;
            let stamp = meta
                .modified()
                .ok()?
                .duration_since(UNIX_EPOCH)
                .ok()?
                .as_nanos();
            Some((path.as_os_str().as_encoded_bytes(), stamp, meta.len()))
        })
        .collect();
    if entries.is_empty() {
        return None;
    }
    entries.sort_unstable();
    let mut hash = Sha256::new();
    hash.update([u8::from(multi), u8::from(light_mode)]);
    for (path, stamp, len) in entries {
        hash.update((path.len() as u64).to_le_bytes());
        hash.update(path);
        hash.update(stamp.to_le_bytes());
        hash.update(len.to_le_bytes());
    }
    let suffix = match mode {
        "normal" => "v6".into(),
        "monochromatic" => "monochromatic_v5".into(),
        _ => mode.to_owned(),
    };
    Some(format!("{:x}_{suffix}", hash.finalize()))
}

fn cache_path(key: &str) -> Option<PathBuf> {
    (!key.is_empty()
        && key.len() <= 128
        && key
            .bytes()
            .all(|c| c.is_ascii_alphanumeric() || b"_-".contains(&c)))
    .then(|| cache_dir().join(format!("{key}.json")))
}

pub fn load_cached_palette(key: impl AsRef<str>) -> Option<AnsiPalette> {
    let bytes = fs::read(cache_path(key.as_ref())?).ok()?;
    let data: CacheData = serde_json::from_slice(&bytes).ok()?;
    (data.version == CACHE_VERSION && data.palette.iter().all(|hex| is_hex_color(hex)))
        .then_some(data.palette)
}

pub fn save_palette_to_cache(key: &str, palette: &AnsiPalette) -> Result<()> {
    let path = cache_path(key).ok_or_else(|| error("invalid extraction cache key"))?;
    let bytes = serde_json::to_vec(&CacheData {
        palette: palette.clone(),
        timestamp: unix_ms(),
        version: CACHE_VERSION,
    })?;
    Ok(atomic_write(&path, &bytes, 0o600)?)
}
