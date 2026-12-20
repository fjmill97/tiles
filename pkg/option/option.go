package option

type Option[T any] struct {
	value T
	valid bool
}

func (o Option[T]) Get() (T, bool) {
	return o.value, o.valid
}

func (o Option[T]) Unwrap() T {
	return o.value
}

func (o Option[T]) UnwrapOr(t T) T {
	if o.valid {
		return o.value
	}
	return t
}

func Some[T any](value T) Option[T] {
	return Option[T]{value: value, valid: true}
}

func None[T any]() Option[T] {
	return Option[T]{}
}

// Override encoding/json/v2 omitzero behaviour
func (o Option[T]) IsZero() bool {
	return !o.valid
}
