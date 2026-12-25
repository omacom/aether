package extraction

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"aether/internal/color"
)

// OKLabBucket represents a group of colors in OKLab perceptual space for median-cut.
type OKLabBucket struct {
	Colors []color.OKLab
	Ranges [3][2]float64 // [axis][min, max] where axis 0=L, 1=A, 2=B
}

// NewOKLabBucket creates a new bucket and computes its axis ranges.
func NewOKLabBucket(colors []color.OKLab) *OKLabBucket {
	b := &OKLabBucket{Colors: colors}
	b.computeRanges()
	return b
}

// computeRanges computes the min/max for each OKLab axis.
func (b *OKLabBucket) computeRanges() {
	if len(b.Colors) == 0 {
		b.Ranges = [3][2]float64{{0, 0}, {0, 0}, {0, 0}}
		return
	}

	first := b.Colors[0]
	b.Ranges = [3][2]float64{
		{first.L, first.L},
		{first.A, first.A},
		{first.B, first.B},
	}

	for _, c := range b.Colors {
		vals := [3]float64{c.L, c.A, c.B}
		for ch := 0; ch < 3; ch++ {
			if vals[ch] < b.Ranges[ch][0] {
				b.Ranges[ch][0] = vals[ch]
			}
			if vals[ch] > b.Ranges[ch][1] {
				b.Ranges[ch][1] = vals[ch]
			}
		}
	}
}

// axisRange returns max - min for a given axis.
func (b *OKLabBucket) axisRange(axis int) float64 {
	return b.Ranges[axis][1] - b.Ranges[axis][0]
}

// LongestAxis returns the axis index (0=L, 1=A, 2=B) with the widest perceptual range.
// Weights L slightly higher since lightness differences are the most perceptible.
func (b *OKLabBucket) LongestAxis() int {
	lRange := b.axisRange(0) * 1.2 // Weight lightness slightly higher
	aRange := b.axisRange(1)
	bRange := b.axisRange(2)

	if lRange >= aRange && lRange >= bRange {
		return 0
	}
	if aRange >= bRange {
		return 1
	}
	return 2
}

// Split splits the bucket along its longest axis at the median point.
func (b *OKLabBucket) Split() (*OKLabBucket, *OKLabBucket) {
	axis := b.LongestAxis()

	slices.SortFunc(b.Colors, oklabCompare[axis])

	mid := len(b.Colors) / 2
	left := make([]color.OKLab, mid)
	right := make([]color.OKLab, len(b.Colors)-mid)
	copy(left, b.Colors[:mid])
	copy(right, b.Colors[mid:])

	return NewOKLabBucket(left), NewOKLabBucket(right)
}

// AverageColor returns the average color of the bucket in OKLab space and its pixel count.
// Averaging in OKLab produces perceptually natural intermediate colors.
func (b *OKLabBucket) AverageColor() (color.OKLab, int) {
	count := len(b.Colors)
	if count == 0 {
		return color.OKLab{}, 0
	}

	var lSum, aSum, bSum float64
	for _, c := range b.Colors {
		lSum += c.L
		aSum += c.A
		bSum += c.B
	}

	n := float64(count)
	return color.OKLab{
		L: lSum / n,
		A: aSum / n,
		B: bSum / n,
	}, count
}

// Volume returns the perceptual volume of this bucket.
// Larger volume = more perceptual color variation inside the bucket.
func (b *OKLabBucket) Volume() float64 {
	return b.axisRange(0) * b.axisRange(1) * b.axisRange(2) * float64(len(b.Colors))
}

// oklabCompare has one comparison for each axis of an OKLab color.
var oklabCompare = [3]func(x, y color.OKLab) int{
	func(x, y color.OKLab) int { return compareFloat(x.L, y.L) },
	func(x, y color.OKLab) int { return compareFloat(x.A, y.A) },
	func(x, y color.OKLab) int { return compareFloat(x.B, y.B) },
}

// compareFloat is cmp.Compare for values that are not NaN.
func compareFloat(x, y float64) int {
	if x < y {
		return -1
	}
	if x > y {
		return +1
	}
	return 0
}

// colorEntry holds an average color (as hex) and its pixel count.
type colorEntry struct {
	Hex   string
	Count int
}

// MedianCut performs median-cut color quantization in OKLab perceptual space.
// It iteratively splits the bucket with the largest perceptual volume until
// numColors buckets exist. Returns hex colors sorted by pixel count descending.
func MedianCut(colors []color.OKLab, numColors int) []colorEntry {
	if len(colors) == 0 {
		return nil
	}

	if len(colors) <= numColors {
		return deduplicateOKLabColors(colors)
	}

	buckets := []*OKLabBucket{NewOKLabBucket(colors)}

	for len(buckets) < numColors {
		splitIdx := findLargestSplittableOKLabBucket(buckets)
		if splitIdx == -1 {
			break
		}

		left, right := buckets[splitIdx].Split()
		newBuckets := make([]*OKLabBucket, 0, len(buckets)+1)
		newBuckets = append(newBuckets, buckets[:splitIdx]...)
		newBuckets = append(newBuckets, left, right)
		newBuckets = append(newBuckets, buckets[splitIdx+1:]...)
		buckets = newBuckets
	}

	var result []colorEntry
	for _, bucket := range buckets {
		avg, count := bucket.AverageColor()
		if count > 0 {
			hex := color.OKLabToHex(avg)
			result = append(result, colorEntry{Hex: hex, Count: count})
		}
	}

	return result
}

// ExtractDominantColors loads an image, samples its pixels, and returns dominant
// colors sorted by pixel count descending, alongside the per-color pixel counts
// (same order). Counts let downstream selection weigh how much of the image each
// color actually covers. The result of a recent file stays in memory with its
// sample.
func ExtractDominantColors(imagePath string, numColors int) ([]string, []int, error) {
	s, err := loadSample(imagePath)
	if err != nil {
		return nil, nil, err
	}
	return s.dominantColors(numColors)
}

// ExtractDominantColorsFromPixels runs the OKLab median-cut pipeline on already-sampled pixels.
// Exposed so callers (e.g. multi-image extraction) can concatenate pixel sets from multiple
// images before quantization, producing a palette blended across all inputs. Returns the
// dominant hex colors and their pixel counts, both sorted by count descending and aligned
// by index.
func ExtractDominantColorsFromPixels(pixels []color.RGB, numColors int) ([]string, []int, error) {
	if len(pixels) < MinPixelsToSample/10 {
		return nil, nil, fmt.Errorf("not enough pixels to extract colors")
	}

	oklabPixels := make([]color.OKLab, 0, len(pixels))
	for _, px := range pixels {
		oklabPixels = append(oklabPixels, color.RGBToOKLab(px))
	}

	// Boost chromatic pixels so colorful image regions aren't drowned out
	// by large uniform backgrounds (e.g., a sunset subject against a dark sky)
	boosted := boostChromaticPixels(oklabPixels)

	quantized := MedianCut(boosted, numColors)
	if len(quantized) == 0 {
		return nil, nil, fmt.Errorf("no colors extracted from image")
	}

	sort.Slice(quantized, func(i, j int) bool {
		return quantized[i].Count > quantized[j].Count
	})

	hexColors := make([]string, len(quantized))
	counts := make([]int, len(quantized))
	for i, entry := range quantized {
		hexColors[i] = strings.ToUpper(entry.Hex)
		counts[i] = entry.Count
	}

	return hexColors, counts, nil
}

// boostChromaticPixels duplicates pixels with high OKLCH chroma to give them more
// influence in median-cut, so colorful image regions are properly represented even
// when dominated by large uniform backgrounds. The number of extra copies is graded
// by chroma rather than a flat factor: at the threshold a pixel gets one extra copy
// (the old flat-2x behavior), ramping linearly to ChromaBoostMaxExtra copies for the
// most vivid pixels. This lets a small, intensely saturated highlight earn more
// representation than a merely-tinted region without a hard cliff at the threshold.
func boostChromaticPixels(pixels []color.OKLab) []color.OKLab {
	// Most pixels in a real image aren't chromatic, so the average copy count is far
	// below the 1+ChromaBoostMaxExtra ceiling. 2x is a realistic hint that lets append
	// grow for the rare vivid-heavy image without reserving the worst-case 4x up front.
	result := make([]color.OKLab, 0, len(pixels)*2)

	for _, px := range pixels {
		result = append(result, px)
		// Compute chroma (distance from neutral axis in a-b plane)
		chroma := math.Sqrt(px.A*px.A + px.B*px.B)
		if chroma <= ChromaBoostThreshold {
			continue
		}

		// Linear ramp from 1 extra copy at the threshold to ChromaBoostMaxExtra
		// at threshold+ChromaBoostRampChroma and beyond.
		t := (chroma - ChromaBoostThreshold) / ChromaBoostRampChroma
		extra := max(1, min(int(math.Round(t*float64(ChromaBoostMaxExtra))), ChromaBoostMaxExtra))
		for j := 0; j < extra; j++ {
			result = append(result, px)
		}
	}

	return result
}

// deduplicateOKLabColors removes near-duplicate OKLab colors (within perceptual threshold).
func deduplicateOKLabColors(colors []color.OKLab) []colorEntry {
	var unique []colorEntry
	const threshold = 0.01 // Very close in OKLab = same color

	for _, c := range colors {
		isDuplicate := false
		for _, u := range unique {
			uLab := color.HexToOKLab(u.Hex)
			if color.OKLabDistance(c, uLab) < threshold {
				isDuplicate = true
				break
			}
		}
		if !isDuplicate {
			hex := color.OKLabToHex(c)
			unique = append(unique, colorEntry{Hex: hex, Count: 1})
		}
	}

	return unique
}

// findLargestSplittableOKLabBucket finds the bucket with the largest perceptual volume
// that has more than 1 color. Returns -1 if no bucket can be split.
func findLargestSplittableOKLabBucket(buckets []*OKLabBucket) int {
	maxVolume := 0.0
	maxIndex := -1

	for i, bucket := range buckets {
		if len(bucket.Colors) > 1 {
			volume := bucket.Volume()
			if volume > maxVolume {
				maxVolume = volume
				maxIndex = i
			}
		}
	}

	return maxIndex
}
