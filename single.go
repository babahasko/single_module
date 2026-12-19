// Package single_module provides AddFunction
// It is test of working with repositories and docs
package single_module

import (
	"golang.org/x/exp/constraints"
)

// Number represents a constraint for integer and floating-point types.
type Number interface {
	constraints.Integer | constraints.Float
}

// Add returns the sum of two Number values, a and b.
//
// For more information about addition, see
// [Addition]: https://www.mathsisfun.com/numbers/addition.html.
func Add[T Number](a, b T) T {
	return a + b
}