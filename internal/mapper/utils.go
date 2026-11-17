package mapper

type MapFunc[I any, O any] func(in I) (out O)

func MapMany[I any, O any](collection []I, mapper MapFunc[I, O]) []O {
	result := make([]O, len(collection))
	for i, item := range collection {
		result[i] = mapper(item)
	}
	return result
}
