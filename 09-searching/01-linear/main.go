// Linear search: check every item, one by one, until you find it.
//
// It works on any slice, sorted or not, and it's the simplest search there
// is. The price is that it may have to look at every item.
//
// Cost: O(n) time, O(1) memory.
//
// Real use:
//   - Small or unsorted data. For a few dozen items it's often faster than
//     anything clever. slices.Index in the standard library does this.
//
// Run: go run ./09-searching/01-linear
package main

import (
	"fmt"
)

// *Time complexity of the Linear Search is O(n) [Linear]
// *Space complexity of the Linear Search is O(1)

// linearSearch returns the index of the first item equal to search, or -1 if
// there is none.
func linearSearch(array []int, search int) int {
	result := -1
	for i := 0; i < len(array); i++ {
		if array[i] == search {
			result = i
			break
		}
	}

	return result
}

// main searches a slice for one value and prints where it is.
func main() {
	arr := []int{2, 3, 4, 10, 40, 6, 99, 33}
	search := 99

	searchindex := linearSearch(arr, search)

	fmt.Println(arr)
	fmt.Printf("In the above array the index of %v is %v \n", search, searchindex)
}
