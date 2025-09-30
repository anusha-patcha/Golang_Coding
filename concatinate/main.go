package main

import "fmt"

func main() {
	var n int
	fmt.Print("Enter number of strings: ")
	fmt.Scan(&n)

	words := make([]string, n)

	// Take string inputs
	for i := 0; i < n; i++ {
		fmt.Printf("Enter string %d: ", i+1)
		fmt.Scan(&words[i])
	}

	// Start with first two strings as smallest
	smallest := words[0] + words[1]

	// Check all pairs
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i != j {
				concat := words[i] + words[j]
				if concat < smallest {
					smallest = concat
				}
			}
		}
	}

	fmt.Println("Smallest concatenated string:", smallest)
}
