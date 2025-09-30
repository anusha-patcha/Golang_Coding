package main

import (
	"fmt"
)

func main() {
	// Input array
	arr := []int{1, 2, 3, 2, 5, 4, 1, 4, 5}

	// Result array to store unique elements
	var result []int

	// Loop through each element in arr
	for i := 0; i < len(arr); i++ {
		// Check if arr[i] is already in result
		duplicate := false
		for j := 0; j < len(result); j++ {
			if arr[i] == result[j] {
				duplicate = true
				break
			}
		}
		// If not duplicate, add to result
		if !duplicate {
			result = append(result, arr[i])
		}
	}

	fmt.Println("Array without duplicates:", result)
}
