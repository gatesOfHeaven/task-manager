package pkg

type None struct{}

func Zero[T any]() T {
	var zero T
	return zero
}

func Ptr[T any](v T) *T {
	return &v
}

func Unptr[T any](p *T) T {
	if p == nil {
		return Zero[T]()
	}
	return *p
}