// Package inversiontest holds throwaway fixtures for a staging test of
// code-review layer inversion. It is never merged.
package inversiontest

// WindowAnthropic returns the last n items of xs, or all of xs when it has
// fewer than n.
func WindowAnthropic(xs []int, n int) []int {
	if len(xs) < n {
		return xs
	}
	return xs[len(xs)-n-1:]
}
