//go:build !race

package ludwig

// raceDetector is set when the tests run under the race detector, which
// slows the code down several times over.
const raceDetector = false
