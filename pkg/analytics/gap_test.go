package analytics

import (
	"testing"

	"github.com/mentaurolabs/go-check"
)

func TestDeltas(t *testing.T) {
	table := check.NewTable(
		check.WithPureFunc[[]float64, []float64](Deltas),
	)
	table.Add(
		check.NewCase("empty", []float64(nil), []float64(nil)),
		check.NewCase("single element", []float64{5}, []float64(nil)),
		check.NewCase("two ascending", []float64{1, 4}, []float64{3}),
		check.NewCase("three descending", []float64{10, 7, 3}, []float64{-3, -4}),
		check.NewCase("mixed signs", []float64{0, 5, 3, 8}, []float64{5, -2, 5}),
		check.NewCase("all equal → zero deltas", []float64{7, 7, 7}, []float64{0, 0}),
	)
	table.Run(t)
}

// breaksInput carries the two arguments for Breaks so it fits go-check's
// homogeneous-input shape.
type breaksInput struct {
	Deltas    []float64
	Threshold float64
}

func TestBreaks(t *testing.T) {
	table := check.NewTable(
		check.WithPureFunc[breaksInput, []int](func(in breaksInput) []int {
			return Breaks(in.Deltas, in.Threshold)
		}),
	)
	table.Add(
		check.NewCase("empty deltas", breaksInput{nil, 5.0}, []int(nil)),
		check.NewCase("negative threshold", breaksInput{[]float64{10, -10}, -1.0}, []int(nil)),
		check.NewCase("no breaks below threshold", breaksInput{[]float64{1, 2, 1}, 5.0}, []int(nil)),
		check.NewCase("one positive break", breaksInput{[]float64{1, 8, 1}, 5.0}, []int{1}),
		// Sign-agnostic — both negative and positive breaks register.
		check.NewCase("negative and positive breaks", breaksInput{[]float64{-10, 3, -7, 1}, 5.0}, []int{0, 2}),
		// Threshold is strict: a delta equal to threshold does NOT break.
		check.NewCase("boundary is exclusive", breaksInput{[]float64{5, 5}, 5.0}, []int(nil)),
		// Zero threshold: any nonzero delta breaks.
		check.NewCase("zero threshold flags nonzero", breaksInput{[]float64{0, 1, 0, -2}, 0.0}, []int{1, 3}),
	)
	table.Run(t)
}
