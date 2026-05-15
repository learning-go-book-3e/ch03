package main

import "fmt"

// Create `s := []int{1, 2, 3, 4, 5}`. Take a subslice of length 3
// starting at index 1, using a three-part slice expression to
// set its capacity to 3. Append `100` to the subslice.
//
// Print both slices and explain why the parent is unchanged.
func main() {
	// using a 3 part slice expression allows you to specify
	// how much of the original slice's capacity is shared with
	// the subslice. Using 1:4:4 means we start at position 1,
	// end at position 4 (which gives a length of 3), and have
	// the shared part of the original slice end at position 4
	// as well.
	//
	// appending to a slice whose length == capacity allocates
	// a new backing array with an increased capacity, so appending
	// a new value to the subslice does not modify the original slice.
	s := []int{1, 2, 3, 4, 5}
	subSlice := s[1:4:4]
	fmt.Println(len(subSlice), cap(subSlice))
	subSlice = append(subSlice, 100)
	fmt.Println(s)
	fmt.Println(subSlice)
}
