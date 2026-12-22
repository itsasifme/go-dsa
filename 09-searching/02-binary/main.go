// Binary search: halve a sorted slice until you find the item.
//
// Look at the middle item. If it's the one, done. If it's smaller than what
// you want, the answer can only be in the right half; if bigger, the left
// half. Throw away the other half and repeat. The slice must be sorted.
//
// Cost: O(log n) time, O(1) memory. A million items take about 20 steps.
//
// Real use:
//   - Looking things up in sorted data, and in database indexes (B-trees
//     work on the same idea). slices.BinarySearch and sort.Search do this.
//
// Run: go run ./09-searching/02-binary
package main

import (
	"fmt"
)

// *Time complexity of the Binary Search is O(log n) [Logarithmic]
// *Space complexity of the Binary Search is O(1)

// binarySearch returns the index of search in the sorted slice arr, or -1 if
// it isn't there. left and right mark the part still worth searching.
func binarySearch(arr []int, search int) int {
	left := 0
	right := len(arr) - 1

	result := -1

	for left <= right {
		mid := left + (right-left)/2 // same as (left+right)/2, but can't overflow

		if arr[mid] == search {
			result = mid
			break
		}

		if arr[mid] < search {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}

// main searches a sorted slice for one value and prints where it is.
func main() {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	search := 7

	searchindex := binarySearch(arr, search)

	fmt.Println(arr)
	fmt.Printf("In the above array the index of %v is %v \n", search, searchindex)
}
