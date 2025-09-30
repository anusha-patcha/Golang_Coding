package main

import (
	"fmt"
)

func main() {
	var n int
	fmt.Print("Enter the length of Fibonacci sequence: ")
	fmt.Scanln(&n)

	a, b := 0, 1

	fmt.Print("Fibonacci sequence: ")

	for i := 0; i < n; i++ {
		fmt.Print(a)
		if i != n-1 {
			fmt.Print(",")
		}
		a, b = b, a+b
	}

	fmt.Println()
}
