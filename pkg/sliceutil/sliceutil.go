package sliceutil

func Map[S any, T any](s []S, f func(s S) T) []T {
	if s == nil {
		return nil
	}
	t := make([]T, len(s))
	for i, ss := range s {
		t[i] = f(ss)
	}
	return t
}

func TryMap[S any, T any](s []S, f func(s S) (T, error)) ([]T, error) {
	if s == nil {
		return nil, nil
	}
	t := make([]T, len(s))
	var err error
	for i, ss := range s {
		if t[i], err = f(ss); err != nil {
			return nil, err
		}

	}
	return t, nil
}
