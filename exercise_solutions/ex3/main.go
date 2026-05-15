package main

import (
	"fmt"
	"slices"
	"strings"
)

// Use `slices.EqualFunc` together with `strings.EqualFold` to compare
// two `[]string` values for case-insensitive equality. Cover the cases
// of equal, unequal, and different lengths.
func main() {
	// equal
	slice1 := []string{"James", "Bond", "Shaken, not stirred"}
	slice2 := []string{"JAMES", "bond", "Shaken, NOT stirred"}
	fmt.Println(slices.EqualFunc(slice1, slice2, strings.EqualFold))
	// unequal
	slice1 = []string{"James", "Bond", "Shaken, not stirred"}
	slice2 = []string{"JAMES", "BLOND", "Shaken, NOT stirred"}
	fmt.Println(slices.EqualFunc(slice1, slice2, strings.EqualFold))
	// different lengths
	slice1 = []string{"James", "Bond", "Shaken, not stirred"}
	slice2 = []string{"JAMES", "bond"}
	fmt.Println(slices.EqualFunc(slice1, slice2, strings.EqualFold))
}
