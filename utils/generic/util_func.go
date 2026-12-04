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

func FixAppend[T any](arr []T, data T, arrCap int) []T {
	if len(arr) == cap(arr) {
        newCap := cap(arr) + arrCap
        
        newSlice := make([]T, len(arr), newCap)
        copy(newSlice, arr)
        arr = newSlice
    }
	
    return append(arr, data)
}
