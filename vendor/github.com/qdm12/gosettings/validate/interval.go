//go:build go1.18

package validate

import (
	"errors"
	"fmt"

	"golang.org/x/exp/constraints"
)

var ErrValueOutOfBounds = errors.New("value is out of bounds")

// NumberBetween returns a `nil` error if the given `n` is between
// the given `minValue` and `maxValue` values. Otherwise, an error is
// returned, wrapping `ErrValueOutOfBounds` and describing details on
// the mismatch.
func NumberBetween[T constraints.Ordered](n, minValue, maxValue T) (err error) {
	if n < minValue || n > maxValue {
		return fmt.Errorf("%w: %v must be between %v and %v included",
			ErrValueOutOfBounds, n, minValue, maxValue)
	}
	return nil
}
