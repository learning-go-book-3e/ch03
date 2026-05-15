package main

import "fmt"

// Write a program that defines two structs, +Person+ and +Pet+.
//
// +Pet+ has three fields, +name+, +species+, and +age+.
// The first two fields are of type +string+ and the last
// is of type +int+.
//
// Person has two fields, +name+, and +pet+.
// The first is a +string+ and the second is a +Pet+.
//
// Create an instance of Person and populate all fields.
//
// Print out the instance.
func main() {
	type Pet struct {
		name    string
		species string
		age     int
	}

	type Person struct {
		name string
		pet  Pet
	}

	jon := Person{
		name: "Jon",
		pet: Pet{
			name:    "Fluffy",
			species: "Cat",
			age:     11,
		},
	}

	fmt.Println(jon)
}
