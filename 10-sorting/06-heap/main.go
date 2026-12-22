// Heap sort: build a max heap, then keep moving the biggest item to the end.
//
// First turn the slice into a max heap (07-heap) in place. The biggest item
// is now at index 0. Swap it with the last item, shrink the heap by one,
// and let the new root sink to its place. Repeat until the heap is empty.
//
// Cost: O(n log n) time in every case, O(1) memory. Not stable.
//
// Real use:
//   - When you need a guaranteed O(n log n) with no extra memory. Go's
//     pdqsort falls back to heap sort if quick sort keeps going badly.
//
// Run: go run ./10-sorting/06-heap
package main

import "fmt"

// heapSort sorts arr in place, smallest first.
func heapSort(arr []int) {
	n := len(arr)

	// Build max heap
	for i := n/2 - 1; i >= 0; i-- {
		heapify(arr, n, i)
	}

	// Extract elements from the heap one by one
	for i := n - 1; i > 0; i-- {
		// Swap the root (maximum element) with the last element
		arr[0], arr[i] = arr[i], arr[0]

		// Heapify the reduced heap
		heapify(arr, i, 0)
	}
}

// heapify lets arr[i] sink until it is bigger than both children, looking
// only at the first n items.
func heapify(arr []int, n, i int) {
	largest := i
	left := 2*i + 1
	right := 2*i + 2

	// Find the largest element among the root, left child, and right child
	if left < n && arr[left] > arr[largest] {
		largest = left
	}
	if right < n && arr[right] > arr[largest] {
		largest = right
	}

	// If the largest is not the root, swap and heapify the affected sub-tree
	if largest != i {
		arr[i], arr[largest] = arr[largest], arr[i]
		heapify(arr, n, largest)
	}
}

// main sorts a small slice and prints it before and after.
func main() {
	arr := []int{12, 11, 13, 5, 6, 7}
	fmt.Println("Original array:", arr)

	heapSort(arr)

	fmt.Println("Sorted array:", arr)
}
