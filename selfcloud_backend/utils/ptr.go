package utils

func Ptr[T any](v T) *T {
	return &v
}

func NullCoalescing[T any, U any](v *T, defaultValue U, mapper func(*T) U) U {
	if v == nil {
		return defaultValue
	}
	return mapper(v)
}
