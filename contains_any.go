package slices

// ContainsAny checks if slice of type E contains any element from given slice
func ContainsAny[E comparable](haystack, needle []E) bool {
	return len(Intersection(haystack, needle)) > 0
}
