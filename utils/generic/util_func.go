package generic

import "slices"

func Difference[T comparable](existing, incoming []T) []T {
	result := make([]T, 0, len(existing))

	for _, v := range incoming {
		found := slices.Contains(existing, v)

		if !found {
			result = append(result, v)
		}
	}

	return result
}

func ZeroTwoArray[T any](colSize, rowSize int) [][]T {
	table := make([][]T, rowSize)
	for i := range rowSize {
		table[i] = make([]T, colSize)
	}

	return table
}

func HasIntersection[T comparable](a, b []T) bool {
	set := make(map[T]struct{}, len(a))

	for _, v := range a {
		set[v] = struct{}{}
	}

	for _, v := range b {
		if _, exists := set[v]; exists {
			return true
		}
	}

	return false
}

func ArrayFlatten[T any](src [][]T) []T {
	total := 0
	for _, row := range src {
		total += len(row)
	}

	dst := make([]T, 0, total)

	for _, row := range src {
		dst = append(dst, row...)
	}

	return dst
}

func FixAppend[T any](arr []T, data T, arrCap int) []T {
	if len(arr) == cap(arr) {
		newCap := cap(arr) + arrCap

		newSlice := make([]T, len(arr), newCap)
		copy(newSlice, arr)
		arr = newSlice
	}

	return append(arr, data)
}
