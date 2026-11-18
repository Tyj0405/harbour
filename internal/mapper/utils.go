package mapper

func NilFunc[T any]() T {
	var ret T
	return ret
}
