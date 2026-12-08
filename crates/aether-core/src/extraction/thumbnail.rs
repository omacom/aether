use std::{
    fs::{self, File},
    io::{BufReader, Cursor, Seek, SeekFrom},
    path::{Path, PathBuf},
    time::UNIX_EPOCH,
};

use image::{DynamicImage, ImageReader, RgbaImage, imageops::FilterType};
use sha2::{Digest, Sha256};

use crate::{
    Result, error,
    files::{atomic_write, env_path, home},
};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RgbaImageData {
    pub width: u32,
    pub height: u32,
    pub rgba: Vec<u8>,
}

fn thumbnail_cache_dir() -> PathBuf {
    env_path("AETHER_THUMBNAIL_CACHE_DIR").unwrap_or_else(|| {
        env_path("XDG_CACHE_HOME")
            .filter(|path| path.is_absolute())
            .unwrap_or_else(|| home().join(".cache"))
            .join("aether/thumbnails")
    })
}

fn thumbnail_cache_path(path: &Path, max_w: u32, max_h: u32) -> Option<PathBuf> {
    let canonical = fs::canonicalize(path).ok()?;
    let meta = fs::metadata(&canonical).ok()?;
    let stamp = meta
        .modified()
        .ok()?
        .duration_since(UNIX_EPOCH)
        .ok()?
        .as_nanos();
    let mut hash = Sha256::new();
    hash.update(canonical.as_os_str().as_encoded_bytes());
    hash.update(meta.len().to_le_bytes());
    hash.update(stamp.to_le_bytes());
    hash.update(max_w.to_le_bytes());
    hash.update(max_h.to_le_bytes());
    Some(thumbnail_cache_dir().join(format!("{:x}.rgba", hash.finalize())))
}

fn read_cached_rgba(path: &Path) -> Option<RgbaImageData> {
    let bytes = fs::read(path).ok()?;
    if bytes.len() < 8 {
        return None;
    }
    let width = u32::from_le_bytes(bytes[0..4].try_into().ok()?);
    let height = u32::from_le_bytes(bytes[4..8].try_into().ok()?);
    let expected = usize::try_from(width)
        .ok()?
        .checked_mul(usize::try_from(height).ok()?)?
        .checked_mul(4)?;
    (bytes.len() == 8 + expected).then(|| RgbaImageData {
        width,
        height,
        rgba: bytes[8..].to_vec(),
    })
}

fn write_cached_rgba(path: &Path, data: &RgbaImageData) {
    if u64::from(data.width) * u64::from(data.height) > 2_500_000 {
        return;
    }
    let mut bytes = Vec::with_capacity(8 + data.rgba.len());
    bytes.extend_from_slice(&data.width.to_le_bytes());
    bytes.extend_from_slice(&data.height.to_le_bytes());
    bytes.extend_from_slice(&data.rgba);
    let _ = atomic_write(path, &bytes, 0o600);
}

fn decode_reader<R: std::io::BufRead + Seek>(reader: R) -> Result<DynamicImage> {
    let reader = ImageReader::new(reader).with_guessed_format()?;
    let format = reader
        .format()
        .ok_or_else(|| error("unsupported image format"))?;
    let mut source = reader.into_inner();
    let (width, height) = ImageReader::with_format(&mut source, format)
        .into_dimensions()
        .map_err(|err| error(format!("decode image header: {err}")))?;
    if width == 0
        || height == 0
        || width > 16384
        || height > 16384
        || u64::from(width) * u64::from(height) > 40_000_000
    {
        return Err(error(format!("unsafe image dimensions {width}x{height}")));
    }
    source.seek(SeekFrom::Start(0))?;
    ImageReader::with_format(source, format)
        .decode()
        .map_err(|err| error(format!("decode image: {err}")))
}

fn decode(path: &Path) -> Result<DynamicImage> {
    let file = File::open(path).map_err(|err| error(format!("open image: {err}")))?;
    decode_reader(BufReader::new(file))
}

fn rgba_data(image: RgbaImage) -> RgbaImageData {
    RgbaImageData {
        width: image.width(),
        height: image.height(),
        rgba: image.into_raw(),
    }
}

fn resize_to_rgba(image: DynamicImage, max_w: u32, max_h: u32) -> RgbaImageData {
    if image.width() <= max_w && image.height() <= max_h {
        return rgba_data(image.into_rgba8());
    }
    rgba_data(
        image
            .resize(max_w, max_h, FilterType::Triangle)
            .into_rgba8(),
    )
}

pub fn decode_rgba_from_memory(bytes: &[u8], max_w: u32, max_h: u32) -> Result<RgbaImageData> {
    if max_w == 0 || max_h == 0 {
        return Err(error("image bounds must be positive"));
    }
    Ok(resize_to_rgba(
        decode_reader(Cursor::new(bytes))?,
        max_w,
        max_h,
    ))
}

pub fn sample_pixels_from_memory(bytes: &[u8]) -> Result<Vec<[f64; 3]>> {
    let source = decode_reader(Cursor::new(bytes))?;
    Ok(sample_pixels(&source))
}

pub fn decode_thumbnail_rgba(
    path: impl AsRef<Path>,
    max_w: u32,
    max_h: u32,
) -> Result<RgbaImageData> {
    if max_w == 0 || max_h == 0 {
        return Err(error("image bounds must be positive"));
    }
    let path = path.as_ref();
    let cached = thumbnail_cache_path(path, max_w, max_h);
    if let Some(cached_data) = cached.as_deref().and_then(read_cached_rgba) {
        return Ok(cached_data);
    }
    let data = resize_to_rgba(decode(path)?, max_w, max_h);
    if let Some(cache_path) = cached {
        write_cached_rgba(&cache_path, &data);
    }
    Ok(data)
}

pub fn decode_image_rgba(path: impl AsRef<Path>, max_dim: u32) -> Result<RgbaImageData> {
    decode_thumbnail_rgba(path, max_dim, max_dim)
}

struct Contributions {
    weights: Vec<(usize, f64)>,
    inverse: f64,
}

fn contributions(source_len: u32, dest_len: u32) -> Vec<Contributions> {
    let scale = f64::from(source_len) / f64::from(dest_len);
    let half_width = 2. * scale.max(1.);
    let kernel_scale = 1. / scale.max(1.);
    (0..dest_len)
        .map(|index| {
            let center = (f64::from(index) + 0.5) * scale - 0.5;
            let start = (center - half_width).floor().max(0.) as u32;
            let end = ((center + half_width).ceil() as u32).min(source_len);
            let mut total = 0.;
            let weights = (start..end)
                .filter_map(|coord| {
                    let t = ((center - f64::from(coord)) * kernel_scale).abs();
                    let weight = if t < 1. {
                        ((1.5 * t - 2.5) * t * t) + 1.
                    } else if t < 2. {
                        (((-0.5 * t + 2.5) * t - 4.) * t) + 2.
                    } else {
                        0.
                    };
                    total += weight;
                    (weight != 0.).then_some((coord as usize, weight))
                })
                .collect();
            Contributions {
                weights,
                inverse: 1. / total,
            }
        })
        .collect()
}

pub fn load_and_sample_pixels(path: impl AsRef<Path>) -> Result<Vec<[f64; 3]>> {
    let source = decode(path.as_ref())?;
    Ok(sample_pixels(&source))
}

pub fn sample_pixels(source: &DynamicImage) -> Vec<[f64; 3]> {
    const SIZE: u32 = 400;
    let (src_width, src_height) = (source.width(), source.height());
    if src_width == 0 || src_height == 0 {
        return Vec::new();
    }
    let scaled = |size: u32, longest: u32| {
        (f64::from(size) * f64::from(SIZE) / f64::from(longest))
            .round()
            .max(1.) as u32
    };
    let (width, height) = if src_width >= src_height {
        (SIZE, scaled(src_height, src_width))
    } else {
        (scaled(src_width, src_height), SIZE)
    };
    let step = ((width * height / 50_000) as usize).max(1);
    let horizontal = contributions(src_width, width);
    let vertical = contributions(src_height, height);

    let source = source.to_rgba16().into_raw();
    let mut tmp = Vec::with_capacity(width as usize * src_height as usize);
    for source_row in source.chunks_exact(src_width as usize * 4) {
        for axis in &horizontal {
            let mut accum = [0.; 4];
            for &(x, weight) in &axis.weights {
                let pixel = &source_row[x * 4..x * 4 + 4];
                let alpha = u32::from(pixel[3]);
                for channel in 0..3 {
                    accum[channel] += f64::from(u32::from(pixel[channel]) * alpha / 65535) * weight;
                }
                accum[3] += f64::from(alpha) * weight;
            }
            let inv = axis.inverse / 65535.;
            tmp.push(accum.map(|c| c * inv));
        }
    }
    let mut samples = vec![];
    for axis in vertical.iter().step_by(step) {
        for x in (0..width as usize).step_by(step) {
            let mut accum = [0.; 4];
            for &(y, weight) in &axis.weights {
                for (sum, value) in accum.iter_mut().zip(tmp[y * width as usize + x]) {
                    *sum += value * weight;
                }
            }
            let to_u16 = |c: f64| (65535. * (c * axis.inverse) + 0.5).clamp(0., 65535.) as u32;
            let alpha = to_u16(accum[3]);
            if alpha >> 8 < 128 {
                continue;
            }
            samples.push(std::array::from_fn(|i| {
                f64::from((to_u16(accum[i].min(accum[3])) * 65535 / alpha) >> 8)
            }));
        }
    }
    samples
}
