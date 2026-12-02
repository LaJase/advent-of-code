// Package mathx holds small math helpers missing from the standard library.
package mathx

// Mod returns a modulo m, always in [0, m) for m > 0,
// unlike Go's % operator which keeps the sign of a (-18 % 100 == -18).
func Mod(a, m int) int {
	return ((a % m) + m) % m
}
