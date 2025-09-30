package main

import (
	"fmt"
	"strings"
)

func isValid(s string) bool {
	for strings.Contains(s, "()") || strings.Contains(s, "{}") || strings.Contains(s, "[]") {
		s = strings.ReplaceAll(s, "()", "")
		s = strings.ReplaceAll(s, "{}", "")
		s = strings.ReplaceAll(s, "[]", "")
	}
	return len(s) == 0
}

func main() {
	var input string
	fmt.Print("Enter a string of brackets: ")
	fmt.Scanln(&input)

	if isValid(input) {
		fmt.Println("Valid string")
	} else {
		fmt.Println("Invalid string")
	}
}
