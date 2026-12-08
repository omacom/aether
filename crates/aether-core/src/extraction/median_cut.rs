use crate::{
    Result,
    color::{Oklab, hex_to_oklab, oklab_distance, oklab_to_hex, rgb_to_oklab},
    error,
};

#[derive(Debug, Clone)]
pub struct ColorEntry {
    pub hex: String,
    pub count: usize,
}

struct Bucket {
    colors: Vec<Oklab>,
    ranges: [f64; 3],
}

impl Bucket {
    fn new(colors: Vec<Oklab>) -> Self {
        let mut min = [f64::INFINITY; 3];
        let mut max = [f64::NEG_INFINITY; 3];
        for color in &colors {
            for (i, value) in [color.l, color.a, color.b].into_iter().enumerate() {
                min[i] = min[i].min(value);
                max[i] = max[i].max(value);
            }
        }
        Self {
            colors,
            ranges: std::array::from_fn(|i| max[i] - min[i]),
        }
    }

    fn volume(&self) -> f64 {
        self.ranges[0] * self.ranges[1] * self.ranges[2] * self.colors.len() as f64
    }

    fn split(mut self) -> (Self, Self) {
        let [l, a, b] = self.ranges;
        let axis: fn(&Oklab) -> f64 = if l * 1.2 >= a && l * 1.2 >= b {
            |c| c.l
        } else if a >= b {
            |c| c.a
        } else {
            |c| c.b
        };
        self.colors
            .sort_unstable_by(|a, b| axis(a).total_cmp(&axis(b)));
        let right = self.colors.split_off(self.colors.len() / 2);
        (Self::new(self.colors), Self::new(right))
    }

    fn average(self) -> ColorEntry {
        let count = self.colors.len();
        let n = count as f64;
        let sum = self
            .colors
            .into_iter()
            .fold(Oklab::default(), |sum, color| Oklab {
                l: sum.l + color.l,
                a: sum.a + color.a,
                b: sum.b + color.b,
            });
        ColorEntry {
            hex: oklab_to_hex(Oklab {
                l: sum.l / n,
                a: sum.a / n,
                b: sum.b / n,
            }),
            count,
        }
    }
}

pub fn median_cut(colors: Vec<Oklab>, count: usize) -> Vec<ColorEntry> {
    if colors.is_empty() || count == 0 {
        return vec![];
    }
    if colors.len() <= count {
        let mut unique: Vec<ColorEntry> = vec![];
        for color in colors {
            if !unique
                .iter()
                .any(|entry| oklab_distance(color, hex_to_oklab(&entry.hex)) < 0.01)
            {
                unique.push(ColorEntry {
                    hex: oklab_to_hex(color),
                    count: 1,
                });
            }
        }
        return unique;
    }
    let mut buckets = vec![Bucket::new(colors)];
    while buckets.len() < count {
        let mut biggest = None;
        let mut volume = 0.;
        for (i, bucket) in buckets.iter().enumerate() {
            let candidate = bucket.volume();
            if bucket.colors.len() > 1 && candidate > volume {
                biggest = Some(i);
                volume = candidate;
            }
        }
        let Some(index) = biggest else { break };
        let (left, right) = buckets.remove(index).split();
        buckets.insert(index, right);
        buckets.insert(index, left);
    }
    buckets.into_iter().map(Bucket::average).collect()
}

pub fn extract_dominant_colors_from_pixels(
    pixels: &[[f64; 3]],
    count: usize,
) -> Result<(Vec<String>, Vec<usize>)> {
    if pixels.len() < 100 {
        return Err(error("not enough pixels to extract colors"));
    }
    let mut boosted = Vec::with_capacity(pixels.len() * 2);
    for &pixel in pixels {
        let px = rgb_to_oklab(pixel);
        boosted.push(px);
        let chroma = (px.a * px.a + px.b * px.b).sqrt();
        if chroma > 0.04 {
            let extra = (((chroma - 0.04) / 0.16 * 3.).round() as usize).clamp(1, 3);
            boosted.extend(std::iter::repeat_n(px, extra));
        }
    }
    let mut entries = median_cut(boosted, count);
    if entries.is_empty() {
        return Err(error("no colors extracted from image"));
    }
    entries.sort_unstable_by_key(|entry| std::cmp::Reverse(entry.count));
    Ok(entries
        .into_iter()
        .map(|entry| (entry.hex.to_ascii_uppercase(), entry.count))
        .unzip())
}
