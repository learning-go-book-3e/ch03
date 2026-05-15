package main

import "fmt"

// For `s := "café"`, print `len(s)` and `len([]rune(s))`.
// Explain the difference using what you know about UTF-8.
func main() {
	// the code point é requires two bytes in UTF-8
	// (C3 A9 in hex). The length of a string is in bytes, which is 5
	// runes are 32-bit unsigned integers, so each code point in
	// café fits into a single rune, giving a length of 4.
	s := "café"
	fmt.Println(s, len(s), len([]rune(s)))
}
