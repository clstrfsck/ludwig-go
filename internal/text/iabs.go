package text

import "math"

// Abs returns the absolute value of n, saturating at MaxInt for the most
// negative input.
func Abs(n int) int {
	if n < 0 {
		if n == math.MinInt {
			// Going to assume this is close enough
			return math.MaxInt
		}
		return -n
	}
	return n
}
