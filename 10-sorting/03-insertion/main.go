// Insertion sort: take each item and slide it back into place.
//
// Like sorting playing cards in your hand. The left part is sorted. Take the
// next item, shift every bigger item in the sorted part one step right, and
// drop the item into the gap.
//
// Cost: O(n^2) time, but O(n) when the slice is almost sorted. O(1) memory.
//
// Real use:
//   - Small or nearly sorted slices. Go's sort uses it for short runs, because
//     on tiny inputs it beats the fancy sorts.
//
// Run: go run ./10-sorting/03-insertion
package main

import (
	"fmt"
)

// *Time complexity of this insertionSort is O(n^2) [Quadratic]
// *Space complexity of this insertionSort is O(1)

// insertionSort sorts array in place, smallest first, and returns it.
func insertionSort(array []int) []int {
	n := len(array)

	for i := 1; i < n; i++ {
		fmt.Println("Array:", array)

		item := array[i]

		j := i - 1
		for j >= 0 && array[j] > item {
			// Swap
			array[j+1] = array[j]

			j--
		}

		array[j+1] = item

	}

	return array
}

// main sorts a small slice and prints it before and after.
func main() {
	arr := []int{9, 8, 7, 6, 5, 4, 3, 2, 1}
	fmt.Println("Unsorted array:", arr)

	sortedArray := insertionSort(arr)
	fmt.Println("Sorted array:", sortedArray)
}
