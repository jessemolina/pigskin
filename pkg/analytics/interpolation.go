package analytics

import (
	"sort"
)

// EstimateThresholdCrossings estimates the number of events (games,
// seasons, ...) crossing `target` given a sparse map of published
// event counts at other thresholds.
//
// The input semantic is monotone: published[t] is the count of events
// that reached OR exceeded threshold t. So higher t implies smaller
// published[t]. Linear interpolation between the two adjacent published
// thresholds bracketing target follows the same shape:
//
//	estimated(target) = published[low] - (target-low)/(high-low) × (published[low] - published[high])
//
// Semantics chosen for conservative approximation:
//
//   - Exact match: returns published[target].
//   - Between two published thresholds: linear interpolation.
//   - Above the highest published threshold: returns 0 (extrapolating
//     upward from a monotone-decreasing series conservatively yields
//     zero rather than a negative number).
//   - Below the lowest published threshold: returns published[lowest]
//     (target ≤ lowest means every event at the lowest bucket ALSO
//     crossed target).
//   - Empty published or nil: returns 0.
//
// This function has no domain knowledge — callers supply thresholds
// with a shared numeric scale (all yards, or all counts, etc.). The
// interpolation is uniform-distribution-within-bucket; players who
// cluster near a bucket's floor are overstated and players who cluster
// near its ceiling understated. Documented approximation error in the
// caller's context.
func EstimateThresholdCrossings(published map[int]float64, target int) float64 {
	if len(published) == 0 {
		return 0
	}

	// Exact match — no interpolation needed.
	if v, ok := published[target]; ok {
		return v
	}

	// Sort published thresholds ascending for a linear scan.
	thresholds := make([]int, 0, len(published))
	for t := range published {
		thresholds = append(thresholds, t)
	}
	sort.Ints(thresholds)

	// Below the lowest published bucket — every event at the lowest
	// threshold also cleared target (monotone-decreasing series).
	if target < thresholds[0] {
		return published[thresholds[0]]
	}

	// Above the highest published bucket — extrapolate to zero rather
	// than a linear-decreasing negative.
	if target > thresholds[len(thresholds)-1] {
		return 0
	}

	// Find the two brackets around target.
	var low, high int
	for i, t := range thresholds {
		if t > target {
			low = thresholds[i-1]
			high = t
			break
		}
	}

	// Linear interpolation.
	frac := float64(target-low) / float64(high-low)
	return published[low] - frac*(published[low]-published[high])
}
