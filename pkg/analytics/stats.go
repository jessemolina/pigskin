package analytics

import "math"

// Sum returns the sum of vs. Empty input returns 0.
func Sum(vs []float64) float64 {
	var s float64
	for _, v := range vs {
		s += v
	}
	return s
}

// Mean returns the arithmetic mean of vs. Empty input returns 0
// (undefined; callers guard with len() when the distinction matters).
func Mean(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	return Sum(vs) / float64(len(vs))
}

// StdDev returns the sample standard deviation of vs, using the
// (n-1) divisor. Inputs shorter than 2 return 0 (undefined).
func StdDev(vs []float64) float64 {
	n := len(vs)
	if n < 2 {
		return 0
	}
	m := Mean(vs)
	var ss float64
	for _, v := range vs {
		d := v - m
		ss += d * d
	}
	return math.Sqrt(ss / float64(n-1))
}
