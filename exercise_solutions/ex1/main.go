package main

import "fmt"

// Starting from a `nil` `[]int`, append one value at a time, printing length and
// capacity after each call until capacity reaches 16.
//
// Predict the sequence before you run it.
func main() {
	// a nil slice starts with zero capacity.
	// adding a single element increases the capacity to 4.
	// each time a value is appended to a full slice with capacity less than 256, the capacity is doubled
	// the capacity changes to 4 with the 1st element, to 8 with the 5th element, and to 16 with the 9th element.
	var a []int
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
	a = append(a, 1)
	fmt.Println(len(a), cap(a))
}
