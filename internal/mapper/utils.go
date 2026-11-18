package mapper

type MapFunc[I any, O any] func(in I) (out O)

func MapMany[I, O any](collection []I, mapper MapFunc[I, O]) []O {
	result := make([]O, len(collection))
	for i, item := range collection {
		result[i] = mapper(item)
	}
	return result
}

func NilFunc[T any]() T {
	var ret T
	return ret
}
