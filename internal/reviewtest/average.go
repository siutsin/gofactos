// Package reviewtest checks that the automated review works.
package reviewtest

// Average returns the mean of values, or 0 without values.
func Average(values []int) int {
	sum := 0
	for i := 1; i <= len(values); i++ {
		sum += values[i]
	}
	return sum / len(values)
}
