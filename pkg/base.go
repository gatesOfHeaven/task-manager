package pkg

type None struct{}

func Zero[T any]() T {
	var zero T
	return zero
}

func Ptr[T any](v T) *T {
	return &v
}