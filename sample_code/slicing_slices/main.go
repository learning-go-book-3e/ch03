package main

import "fmt"

func main() {
	x := []string{"a", "b", "c", "d"}
	fmt.Println("x\t", x)
	fmt.Println("x[:2]\t", x[:2])
	fmt.Println("x[1:]\t", x[1:])
	fmt.Println("x[1:3]\t", x[1:3])
	fmt.Println("x[:]\t", x[:])
}
