package analytics

import (
	"math"
	"testing"

	"github.com/mentaurolabs/go-check"
)

const statsEps = 1e-6

func TestSum(t *testing.T) {
	table := check.NewTable(
		check.WithPureFunc[[]float64, float64](Sum),
		check.WithEvaluator[[]float64, float64](check.ApproximateEpsilon(statsEps)),
	)
	table.Add(
		check.NewCase("empty", []float64(nil), 0.0),
		check.NewCase("single element", []float64{7.5}, 7.5),
		check.NewCase("simple positives", []float64{1, 2, 3, 4}, 10.0),
		check.NewCase("with negatives", []float64{-1, 2, -3, 4}, 2.0),
		check.NewCase("with zeros", []float64{0, 0, 5, 0}, 5.0),
	)
	table.Run(t)
}

func TestMean(t *testing.T) {
	table := check.NewTable(
		check.WithPureFunc[[]float64, float64](Mean),
		check.WithEvaluator[[]float64, float64](check.ApproximateEpsilon(statsEps)),
	)
	table.Add(
		// Empty is undefined; documented to return 0.
		check.NewCase("empty (undefined → 0)", []float64(nil), 0.0),
		check.NewCase("single element", []float64{7.5}, 7.5),
		check.NewCase("simple", []float64{2, 4, 6, 8}, 5.0),
		check.NewCase("cancels to zero", []float64{-2, 2}, 0.0),
		check.NewCase("negative mean", []float64{-3, -5, -1}, -3.0),
	)
	table.Run(t)
}

func TestStdDev(t *testing.T) {
	table := check.NewTable(
		check.WithPureFunc[[]float64, float64](StdDev),
		check.WithEvaluator[[]float64, float64](check.ApproximateEpsilon(statsEps)),
	)
	table.Add(
		// Undefined for n<2; documented to return 0.
		check.NewCase("empty (undefined → 0)", []float64(nil), 0.0),
		check.NewCase("single element (undefined → 0)", []float64{5}, 0.0),
		// Two elements: sample stddev = |x2-x1| / sqrt(2*(n-1)/n) → for n=2, sqrt(2)/2 * |diff|
		// Concretely {2,4}: mean=3, sum sq dev = 1+1 = 2, /(n-1)=2, sqrt=sqrt(2).
		check.NewCase("two elements", []float64{2, 4}, math.Sqrt(2)),
		// Classic textbook sample: {2,4,4,4,5,5,7,9}: mean=5, sum sq dev=32, /(8-1)=32/7, sqrt≈2.138
		check.NewCase("classic eight", []float64{2, 4, 4, 4, 5, 5, 7, 9}, math.Sqrt(32.0/7.0)),
		check.NewCase("all equal → 0 spread", []float64{3, 3, 3, 3}, 0.0),
	)
	table.Run(t)
}
