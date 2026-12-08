package generic

import "slices"

func Difference[T comparable](existing, incoming []T) []T {
	result := make([]T, 0)

	for _, v := range incoming {
		found := slices.Contains(existing, v)

		if !found {
			result = append(result, v)
		}
	}

	return result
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
