package mapper

func NilFunc[T any]() T {
	var ret T
	return ret
}

func SafeReference[T any](v *T, defaultValue T) T {
	if v != nil {
		return *v
	}
	return defaultValue
}
