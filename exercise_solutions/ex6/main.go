package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// Use a map as a set to compute the union of `[]int{1, 2, 3, 4}`
// and `[]int{3, 4, 5, 6}` as a deduplicated `[]int`.
// Order doesn't matter.
func main() {
	v1 := []int{1, 2, 3, 4}
	v2 := []int{3, 4, 5, 6}
	mySet := map[int]bool{}
	for _, v := range v1 {
		mySet[v] = true
	}
	for _, v := range v2 {
		mySet[v] = true
	}
	out := make([]int, 0, len(mySet))
	for k := range mySet {
		out = append(out, k)
	}
	fmt.Println(out)

	// for advanced people using iterators:
	fmt.Println(
		slices.Collect(
			maps.Keys(
				maps.Collect(
					pair(
						join(slices.Values(v1), slices.Values(v2)),
						func(int) bool { return true })))))
}

func join[T any](s ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, x := range s {
			for y := range x {
				if !yield(y) {
					return
				}
			}
		}
	}
}

func pair[T, R any](s iter.Seq[T], f func(T) R) iter.Seq2[T, R] {
	return func(yield func(T, R) bool) {
		for v := range s {
			r := f(v)
			if !yield(v, r) {
				return
			}
		}
	}
}
