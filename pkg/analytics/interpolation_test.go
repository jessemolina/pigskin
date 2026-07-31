package analytics

import (
	"testing"

	"github.com/mentaurolabs/go-check"
)

// interpArg is the compound input for EstimateThresholdCrossings —
// go-check requires single-argument functions, so wrap the two args in
// a struct.
type interpArg struct {
	published map[int]float64
	target    int
}

const interpEps = 1e-9

func TestEstimateThresholdCrossings(t *testing.T) {
	table := check.NewTable(
		check.WithPureFunc(func(a interpArg) float64 {
			return EstimateThresholdCrossings(a.published, a.target)
		}),
		check.WithEvaluator[interpArg, float64](check.ApproximateEpsilon(interpEps)),
	)
	table.Add(
		// Empty input returns 0.
		check.NewCase("empty published",
			interpArg{published: nil, target: 125}, 0.0),

		// Exact match returns the published value verbatim.
		check.NewCase("exact match at published threshold",
			interpArg{published: map[int]float64{100: 5}, target: 100}, 5.0),

		// Linear interpolation between two buckets: 125 is 25% of the way
		// from 100 to 200; interpolated value = 8 - 0.25*(8-2) = 6.5.
		check.NewCase("interpolate between 100 and 200 at 125",
			interpArg{published: map[int]float64{100: 8, 200: 2}, target: 125}, 6.5),

		// Rec-yardage shape — 145 between 100 and 200: 45% of the way;
		// interpolated = 10 - 0.45*(10-3) = 6.85.
		check.NewCase("interpolate between 100 and 200 at 145",
			interpArg{published: map[int]float64{100: 10, 200: 3}, target: 145}, 6.85),

		// Above the highest published — conservative extrapolation to 0.
		check.NewCase("above highest published",
			interpArg{published: map[int]float64{100: 8, 200: 2}, target: 300}, 0.0),

		// Below the lowest published — every event at the lowest also
		// cleared target.
		check.NewCase("below lowest published",
			interpArg{published: map[int]float64{200: 2}, target: 100}, 2.0),

		// Zero-width bucket (degenerate but handled) — exact match wins.
		check.NewCase("zero at published threshold",
			interpArg{published: map[int]float64{100: 0, 200: 0}, target: 125}, 0.0),
	)
	table.Run(t)
}
