// Bubble sort: swap neighbors that are in the wrong order, over and over.
//
// Each pass walks the slice and swaps any pair where the left item is
// bigger. The biggest item "bubbles" to the end, so each pass can stop one
// step earlier. If a pass makes no swaps, the slice is sorted and it stops.
//
// Cost: O(n^2) time, but O(n) if the slice is already sorted, thanks to the
// early stop. O(1) memory.
//
// Run: go run ./10-sorting/02-bubble
package main

import "fmt"

// *Time complexity of the Bubble Sort is O(n^2) [Quadratic]
// *Space complexity of the Bubble Sort is O(1)

// bubbleSort sorts array in place, smallest first, and returns it.
func bubbleSort(array []int) []int {
	n := len(array)

	for i := 1; i < n; i++ {
		fmt.Println("Array:", array)

		isSwapped := false
		for j := 0; j < n-i; j++ {
			if array[j] > array[j+1] {
				// Swap
				array[j], array[j+1] = array[j+1], array[j]
				isSwapped = true
			}
		}

		if !isSwapped {
			break
		}
	}

	return array
}

// main sorts a small slice and prints it before and after.
func main() {
	arr := []int{9, 8, 7, 6, 5, 4, 3, 2, 1}
	fmt.Println("Unsorted array: ", arr)

	sortedArray := bubbleSort(arr)
	fmt.Println("Sorted array: ", sortedArray)
}
