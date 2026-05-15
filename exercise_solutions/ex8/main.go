package main

import "fmt"

// Write a program that defines two different struct
// types that can be converted to each other.
func main() {

	// structs can only be converted to each other if
	// they have the same number of fields with the same names,
	// the same types, and in the same order
	type S1 struct {
		name string
		age  int
	}

	type S2 struct {
		name string
		age  int
	}

	s1 := S1{
		name: "Jon",
		age:  25,
	}
	s2 := S2(s1)

	fmt.Println(s1, s2)
}
