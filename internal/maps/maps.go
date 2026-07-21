// Package maps provides the subset of the standard-library maps package used
// by bart while retaining compatibility with Go 1.20.
package maps

// Equal reports whether two maps contain the same key/value pairs.
func Equal[M1 ~map[K]V, M2 ~map[K]V, K comparable, V comparable](m1 M1, m2 M2) bool {
	if len(m1) != len(m2) {
		return false
	}
	for k, v1 := range m1 {
		if v2, ok := m2[k]; !ok || v1 != v2 {
			return false
		}
	}
	return true
}

// Clone returns a shallow copy of m and preserves a nil input.
func Clone[M ~map[K]V, K comparable, V any](m M) M {
	if m == nil {
		return nil
	}
	result := make(M, len(m))
	for k, v := range m {
		result[k] = v
	}
	return result
}

// Collect consumes seq and returns a map containing its key/value pairs.
func Collect[K comparable, V any](seq func(yield func(K, V) bool)) map[K]V {
	result := make(map[K]V)
	seq(func(k K, v V) bool {
		result[k] = v
		return true
	})
	return result
}
