package scanners

// Scanner is the common interface for all scanners.
// Each scanner returns its concrete result slice.
type Scanner[T any] interface {
	Scan() ([]T, error)
}
