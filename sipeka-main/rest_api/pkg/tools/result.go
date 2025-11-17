package tools

type Result[T any] struct {
	Value T
	Err   error
}

func Try[T any](fn func() (T, error)) Result[T] {
	v, err := fn()
	return Result[T]{Value: v, Err: err}
}

func (r Result[T]) MapErr(transform func(error) error) Result[T] {
	if r.Err != nil {
		r.Err = transform(r.Err)
	}
	return r
}

func ThenMap[T, U any](r Result[T], fn func(T) (U, error)) Result[U] {
	if r.Err != nil {
		return Result[U]{Err: r.Err}
	}
	v, err := fn(r.Value)
	return Result[U]{Value: v, Err: err}
}

func (r Result[T]) Unwrap() (T, error) {
	return r.Value, r.Err
}
