// Package parse provides generic functions to parse values
// from strings found from given sources interfaces.
// It essentially exists due to its use of generics, where its
// sibling package reader is not using generics.
package parse

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/qdm12/gosettings/validate"
	"golang.org/x/exp/constraints"
)

// Func is a function that parses a string into a value of type T
// and returns an error if the parsing failed.
type Func[T any] func(value string) (x T, err error)

var ErrValueNotInRange = errors.New("value is not in range")

func parseBool(value string) (output *bool, err error) {
	if value == "" {
		return nil, nil //nolint:nilnil
	}

	lowercasedValue := strings.ToLower(value)
	enabledStrings := []string{"enabled", "yes", "on", "true"}
	disabledStrings := []string{"disabled", "no", "off", "false"}
	if slices.Contains(enabledStrings, lowercasedValue) {
		return new(true), nil
	}

	if slices.Contains(disabledStrings, lowercasedValue) {
		return new(false), nil
	}

	possibilities := make([]string, len(enabledStrings), len(enabledStrings)+len(disabledStrings))
	copy(possibilities, enabledStrings)
	possibilities = append(possibilities, disabledStrings...)
	err = validate.IsOneOf(lowercasedValue, possibilities...)
	return new(false), err
}

func parseInt(value string) (output int, err error) {
	const minValue, maxValue = int64(math.MinInt), int64(math.MaxInt)
	return parseSigned[int](value, minValue, maxValue)
}

func parseInt8(value string) (output int8, err error) {
	const minValue, maxValue = math.MinInt8, math.MaxInt8
	return parseSigned[int8](value, minValue, maxValue)
}

func parseInt16(value string) (output int16, err error) {
	const minValue, maxValue = math.MinInt16, math.MaxInt16
	return parseSigned[int16](value, minValue, maxValue)
}

func parseInt32(value string) (output int32, err error) {
	const minValue, maxValue = math.MinInt32, math.MaxInt32
	return parseSigned[int32](value, minValue, maxValue)
}

func parseInt64(value string) (output int64, err error) {
	const minValue, maxValue = math.MinInt64, math.MaxInt64
	return parseSigned[int64](value, minValue, maxValue)
}

func parseSigned[T constraints.Signed](value string, minValue, maxValue int64) ( //nolint:ireturn
	n T, err error,
) {
	const base, bits = 10, 64
	xInt64, err := strconv.ParseInt(value, base, bits)
	if err != nil {
		return 0, err
	}
	if xInt64 < minValue || xInt64 > maxValue {
		return 0, fmt.Errorf("%w: %d is not between %d and %d",
			ErrValueNotInRange, xInt64, minValue, maxValue)
	}

	return T(xInt64), nil
}

func parseUint(value string) (output uint, err error) {
	const minValue, maxValue = 0, math.MaxUint
	return parseUnsigned[uint](value, minValue, maxValue)
}

func parseUint8(value string) (output uint8, err error) {
	const minValue, maxValue = 0, math.MaxUint8
	return parseUnsigned[uint8](value, minValue, maxValue)
}

func parseUint16(value string) (output uint16, err error) {
	const minValue, maxValue = 0, math.MaxUint16
	return parseUnsigned[uint16](value, minValue, maxValue)
}

func parseUint32(value string) (output uint32, err error) {
	const minValue, maxValue = 0, math.MaxUint32
	return parseUnsigned[uint32](value, minValue, maxValue)
}

func parseUint64(value string) (output uint64, err error) {
	const minValue, maxValue = 0, math.MaxUint64
	return parseUnsigned[uint64](value, minValue, maxValue)
}

func parseUnsigned[T constraints.Unsigned](value string, minValue, maxValue uint64) ( //nolint:ireturn
	n T, err error,
) {
	const base, bits = 10, 64
	xUint64, err := strconv.ParseUint(value, base, bits)
	if err != nil {
		return 0, err
	}
	if xUint64 < minValue || xUint64 > maxValue {
		return 0, fmt.Errorf("%w: %d is not between %d and %d",
			ErrValueNotInRange, xUint64, minValue, maxValue)
	}

	return T(xUint64), nil
}

func parseFloat32(value string) (output float32, err error) {
	const minValue, maxValue = 0, math.MaxFloat32
	return parseFloat[float32](value, minValue, maxValue)
}

func parseFloat64(value string) (output float64, err error) {
	const minValue, maxValue = 0, math.MaxFloat64
	return parseFloat[float64](value, minValue, maxValue)
}

func parseFloat[T constraints.Float](value string, minValue, maxValue float64) ( //nolint:ireturn
	n T, err error,
) {
	const bitSize = 64
	xFloat64, err := strconv.ParseFloat(value, bitSize)
	if err != nil {
		return 0, err
	}
	if xFloat64 < minValue || xFloat64 > maxValue {
		return 0, fmt.Errorf("%w: %f is not between %f and %f",
			ErrValueNotInRange, xFloat64, minValue, maxValue)
	}

	return T(xFloat64), nil
}
