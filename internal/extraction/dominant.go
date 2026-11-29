package extraction

import (
	"fmt"
	"sort"
	"strings"

	"aether/internal/color"
)

// WeightedColor is a dominant color of an image with its share of the sampled pixels.
type WeightedColor struct {
	Hex    string `json:"hex"`    // "#RRGGBB"
	Weight int    `json:"weight"` // percent of sampled pixels, the list sums to 100
}

// DominantColorWeights returns up to max dominant colors of the sampled pixels,
// sorted by coverage from high to low. Unlike ExtractDominantColors it applies no
// chroma boost, so the weights show real coverage. The integer weights sum to 100
// by largest remainder.
func DominantColorWeights(pixels []color.RGB, max int) ([]WeightedColor, error) {
	if len(pixels) == 0 {
		return nil, fmt.Errorf("no pixels to analyze")
	}
	if max < 1 {
		return nil, fmt.Errorf("max must be at least 1")
	}

	oklab := make([]color.OKLab, len(pixels))
	for i, px := range pixels {
		oklab[i] = color.RGBToOKLab(px)
	}

	entries := MedianCut(oklab, max)
	if len(entries) == 0 {
		return nil, fmt.Errorf("no colors extracted from image")
	}
	entries = mergeSimilarEntries(entries)
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Count > entries[j].Count
	})

	total := 0
	for _, e := range entries {
		total += e.Count
	}
	if total == 0 {
		return nil, fmt.Errorf("no colors extracted from image")
	}

	// Largest remainder: floor each share, then give the leftover points to the
	// largest fractional parts.
	type share struct {
		idx       int
		weight    int
		remainder int
	}
	shares := make([]share, len(entries))
	assigned := 0
	for i, e := range entries {
		w := e.Count * 100 / total
		shares[i] = share{idx: i, weight: w, remainder: e.Count * 100 % total}
		assigned += w
	}
	order := make([]int, len(shares))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return shares[order[a]].remainder > shares[order[b]].remainder
	})
	for k := 0; k < 100-assigned; k++ {
		shares[order[k%len(order)]].weight++
	}

	out := make([]WeightedColor, len(entries))
	for i, e := range entries {
		out[i] = WeightedColor{Hex: strings.ToLower(e.Hex), Weight: shares[i].weight}
	}
	return out, nil
}

// dominantMergeDistance is the OKLab distance under which 2 median-cut buckets
// count as the same color. Median cut splits a large flat area into several
// buckets of 1 color, and the bar must show that area once.
const dominantMergeDistance = 0.02

// mergeSimilarEntries folds each entry into the first larger entry that lies
// within dominantMergeDistance, and adds the counts.
func mergeSimilarEntries(entries []colorEntry) []colorEntry {
	sorted := make([]colorEntry, len(entries))
	copy(sorted, entries)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Count > sorted[j].Count })

	var merged []colorEntry
	for _, e := range sorted {
		lab := color.HexToOKLab(e.Hex)
		found := false
		for i := range merged {
			if color.OKLabDistance(lab, color.HexToOKLab(merged[i].Hex)) < dominantMergeDistance {
				merged[i].Count += e.Count
				found = true
				break
			}
		}
		if !found {
			merged = append(merged, e)
		}
	}
	return merged
}
