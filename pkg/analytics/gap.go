package analytics

// Deltas returns the consecutive differences of vs:
// [vs[1]-vs[0], vs[2]-vs[1], ...]. Length is len(vs)-1;
// inputs shorter than 2 return nil.
//
// The ordering is preserved — callers who sort vs descending
// (e.g. projected points, best-to-worst) get negative deltas
// where the drops occur. Sign is caller-meaningful.
func Deltas(vs []float64) []float64 {
	if len(vs) < 2 {
		return nil
	}
	out := make([]float64, len(vs)-1)
	for i := 1; i < len(vs); i++ {
		out[i-1] = vs[i] - vs[i-1]
	}
	return out
}

// Breaks returns the indices in deltas whose absolute value
// strictly exceeds threshold. Sign-agnostic — a "big drop"
// and a "big jump" both register.
//
// Returned indices are positions in the deltas slice; index i
// corresponds to the gap between original[i] and original[i+1].
// Negative threshold returns nil.
func Breaks(deltas []float64, threshold float64) []int {
	if threshold < 0 {
		return nil
	}
	var out []int
	for i, d := range deltas {
		if d < 0 {
			d = -d
		}
		if d > threshold {
			out = append(out, i)
		}
	}
	return out
}
