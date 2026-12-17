package gframe

func Must[T any](t T, err error) T {
	if err != nil {
		panic(err)
	}

	return t
}

// isNaN reports whether v is NaN. It is always false for int64.
// Only NaN is different from itself.
func isNaN[T Numeric](v T) bool {
	return v != v
}
