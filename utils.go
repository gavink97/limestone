package limestone

func CopyNoOverwrites[M1 ~map[K]V, M2 ~map[K]V, K comparable, V any](dst M1, src M2) {
	for k, v := range src {
		_, ok := dst[k]
		if !ok {
			dst[k] = v
		}
	}
}
