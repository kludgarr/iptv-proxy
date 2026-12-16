package validate

import (
	"fmt"
	"strings"
)

func orStrings[T comparable](elements []T) (result string) {
	return joinStrings(elements, "or")
}

func joinStrings[T comparable](elements []T, lastJoin string) (result string) {
	if len(elements) == 0 {
		return ""
	}

	var builder strings.Builder
	fmt.Fprint(&builder, elements[0])
	for i := 1; i < len(elements); i++ {
		lastElement := i == len(elements)-1
		if lastElement {
			builder.WriteString(" ")
			builder.WriteString(lastJoin)
			builder.WriteString(" ")
		} else {
			builder.WriteString(", ")
		}
		fmt.Fprint(&builder, elements[i])
	}

	return builder.String()
}
