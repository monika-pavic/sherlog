package helpers

import (
	"os"
	"path/filepath"
	"strconv"
)

func Find[T any](slice []T, fn func(T) bool) *T {
	for _, v := range slice {
		if fn(v) {
			return &v
		}
	}
	return nil
}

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

func Filter[T any](s []T, filter func(T) bool) ([]T, []T) {
	filtered := s[:0]
	removed := make([]T, 0)
	for _, v := range s {
		if filter(v) { // condition to keep
			filtered = append(filtered, v)
		} else {
			removed = append(removed, v)
		}
	}
	return filtered, removed
}

func ProcessExists(pid int) bool {
	if pid <= 0 {
		return false
	}

	_, err := os.Stat(filepath.Join("/proc", strconv.Itoa(pid)))
	return err == nil
}
