package helpers

func Map[T any, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

func Contains[T any](slice []T, check func(T) bool) bool {
	if slice == nil {
		return false
	}
	for _, v := range slice {
		if check(v) {
			return true
		}
	}
	return false
}
