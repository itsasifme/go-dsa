// Quick sort: pick a pivot, put smaller items left of it, then repeat.
//
// Partition: choose a pivot (here the last item) and move every item that
// is smaller or equal to the left. Now the pivot is in its final place.
// Sort the left and right parts the same way. It sorts in place.
//
// Cost: O(n log n) time on average. O(n^2) in the worst case, when the
// pivot is always the smallest or biggest (for example, on sorted input
// with the last item as pivot). Picking a random or middle pivot avoids
// that. O(log n) stack on average.
//
// Real use:
//   - The usual choice for sorting arrays in memory. Go's sort uses a
//     quick sort variant (pdqsort).
//
// Run: go run ./10-sorting/05-quick
package main

import "fmt"

// partition moves every item <= the pivot (arr[end]) to the left, puts the
// pivot right after them, and returns the pivot's index.
func partition(arr []int, start, end int) int {
	// Choose the rightmost element as the pivot
	pivot := arr[end]

	// Initialize the index of the smaller element
	i := start - 1

	for j := start; j < end; j++ {
		// If the current element is less than or equal to the pivot
		if arr[j] <= pivot {
			i++
			// Swap arr[i] and arr[j]
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	fmt.Println("i:", i)
	fmt.Println("end:", end)

	// Swap the pivot element with the element at index (i+1)
	arr[i+1], arr[end] = arr[end], arr[i+1]
	fmt.Println("partrition2:", arr)

	// Return the index of the pivot element
	return i + 1
}

// quickSort sorts arr[start..end] in place.
func quickSort(arr []int, start, end int) {
	if start < end {
		// Partition the array into two parts and get the pivot index
		fmt.Println("---------------------------")
		fmt.Println("Start:", start)
		fmt.Println("End:", end)
		fmt.Println("Before partition:", arr)
		pivotIndex := partition(arr, start, end)
		fmt.Println("pivotIndex:", pivotIndex)

		fmt.Println("After partition:", arr)

		// Recursively sort the two sub-arrays
		quickSort(arr, start, pivotIndex-1)
		quickSort(arr, pivotIndex+1, end)
	}

}

// main sorts a small slice, printing each partition step.
func main() {
	// Test the Quick Sort algorithm
	arr := []int{12, 4, 5, 6, 7, 3, 1, 15}

	fmt.Println("Unsorted array:", arr)
	quickSort(arr, 0, len(arr)-1)

	fmt.Println("Sorted array:", arr)
}
