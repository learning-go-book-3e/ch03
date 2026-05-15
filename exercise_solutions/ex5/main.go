package main

import "fmt"

// Convert the string `"Go 🦙!"` to `[]byte` and `[]rune`.
// Print both representations, then convert each back to a
// string and confirm the round-trip matches the original.
func main() {
	s := `Go 🦙!`
	sbytes := []byte(s)
	fmt.Println(sbytes)
	srunes := []rune(s)
	fmt.Println(srunes)
	sbRoundTrip := string(sbytes)
	srRoundTrip := string(srunes)
	fmt.Println(sbRoundTrip, sbRoundTrip == s)
	fmt.Println(srRoundTrip, srRoundTrip == s)
}
