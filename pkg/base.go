package pkg

type None struct{}

func Zero[T any]() T {
	var zero T
	return zero
}