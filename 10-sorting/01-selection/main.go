// Selection sort: find the smallest item and put it first, then repeat.
//
// The slice has a sorted part on the left that grows by one each round.
// Each round scans the unsorted part for the smallest item and swaps it to
// the front of that part.
//
// Cost: O(n^2) time in every case, even if the slice is already sorted.
// O(1) memory. It makes at most n-1 swaps, the fewest of the simple sorts.
//
// Run: go run ./10-sorting/01-selection
package main

import "fmt"

// *Time complexity of the Selection Sort is O(n^2) [Quadratic]
// *Space complexity of the Selection Sort is O(1)

// selectionSort sorts array in place, smallest first, and returns it.
func selectionSort(array []int) []int {
	n := len(array)

	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if array[minIdx] > array[j] {
				minIdx = j
			}
		}

		if i != minIdx {
			// Swap
			array[i], array[minIdx] = array[minIdx], array[i]
		}
	}

	return array
}

// main sorts a small slice and prints it before and after.
func main() {
	arr := []int{4, 9, 2, 1, 5}

	fmt.Println("Unsorted array:", arr)

	sortedArray := selectionSort(arr)

	fmt.Println("Sorted array:", sortedArray)
}
