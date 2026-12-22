// Merge sort: split in half, sort each half, then merge them.
//
// Split the slice in two, sort each half the same way (recursion), and
// stop when a piece has one item, which is always sorted. Then merge: walk
// both sorted halves and keep taking the smaller front item.
//
// Cost: O(n log n) time in every case. O(n) memory for the merged slices.
// It's stable: equal items keep their order.
//
// Real use:
//   - Sorting linked lists and huge files that don't fit in memory.
//     slices.SortStableFunc uses a merge-based approach.
//
// Run: go run ./10-sorting/04-merge
package main

import (
	"fmt"
)

// mergeSort returns a sorted copy of arr.
func mergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	middle := len(arr) / 2
	fmt.Println(middle)
	left := mergeSort(arr[:middle])
	right := mergeSort(arr[middle:])

	return merge(left, right)
}

// merge joins two sorted slices into one sorted slice.
func merge(left, right []int) []int {
	result := []int{}
	l, r := 0, 0

	for l < len(left) && r < len(right) {
		if left[l] <= right[r] { // <= keeps equal values in order (a stable sort)
			result = append(result, left[l])
			l++
		} else {
			result = append(result, right[r])
			r++
		}
	}

	result = append(result, left[l:]...)
	result = append(result, right[r:]...)

	return result
}

// main sorts a small slice and prints it before and after.
func main() {
	arr := []int{38, 27, 43, 3, 9, 82, 10}
	fmt.Println("Unsorted array:", arr)

	sortedArr := mergeSort(arr)
	fmt.Println("Sorted array:", sortedArr)
}
