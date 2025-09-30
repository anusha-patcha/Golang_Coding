package main

import (
	"fmt"
)

func main() {
	var s string
	fmt.Print("Enter a string: ")
	fmt.Scanln(&s)

	longest := ""

	// Check all possible substrings
	for i := 0; i < len(s); i++ {
		for j := i; j < len(s); j++ {
			if isPalindrome(s, i, j) && (j-i+1) > len(longest) {
				longest = s[i : j+1]
			}
		}
	}

	fmt.Println("Longest Palindromic Substring:", longest)
}

// Check if substring from start to end is a palindrome
func isPalindrome(s string, start, end int) bool {
	for start < end {
		if s[start] != s[end] {
			return false
		}
		start++
		end--
	}
	return true
}
