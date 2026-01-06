package slices

import (
	"bytes"
	"net"

	"slices"
)

// ContainsByte checks if byte slice contains given byte
func ContainsByte(haystack []byte, needle byte) bool {
	return bytes.IndexByte(haystack, needle) != -1
}

// ContainsIP checks if net.IP slice contains given net.IP
func ContainsIP(haystack []net.IP, needle net.IP) bool {
	for _, e := range haystack {
		if e.Equal(needle) {
			return true
		}
	}
	return false
}

// Contains checks if slice of T contains given T
func Contains[E comparable](haystack []E, needle E) (bool, error) {
	return slices.Contains(haystack, needle), nil
}
