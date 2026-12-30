package util

func FoldLeft[A, B any](values []A, initial B, fold func(B, A) B) B {
	result := initial
	for _, value := range values {
		result = fold(result, value)
	}
	return result
}

func MergeMapsOfLists[K comparable, V any](maps ...map[K][]V) map[K][]V {
	merged := make(map[K][]V)
	for _, valuesByKey := range maps {
		for key, values := range valuesByKey {
			merged[key] = append(merged[key], values...)
		}
	}
	return merged
}
