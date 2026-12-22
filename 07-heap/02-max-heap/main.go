// Max heap: a tree where every parent is bigger than its children.
//
// The mirror image of 01-min-heap: the biggest value is always at the root.
// Same slice layout, with the comparisons flipped.
//
// Cost: insert and extract are O(log n). Reading the biggest value is O(1).
//
// Real use:
//   - Top-k problems, and heap sort (10-sorting/06-heap) uses a max heap.
//
// Run: go run ./07-heap/02-max-heap
package main

import "fmt"

// MaxHeap stores the tree in a slice: the root is array[0], and size is the
// number of items.
type MaxHeap struct {
	array []int
	size  int
}

// createMaxHeap makes an empty heap.
func createMaxHeap() *MaxHeap {
	return &MaxHeap{}
}

// parent returns the index of i's parent.
func (h *MaxHeap) parent(i int) int {
	return (i - 1) / 2
}

// leftChild returns the index of i's left child.
func (h *MaxHeap) leftChild(i int) int {
	return 2*i + 1
}

// rightChild returns the index of i's right child.
func (h *MaxHeap) rightChild(i int) int {
	return 2*i + 2
}

// insert adds value at the end, then moves it up to its place.
func (h *MaxHeap) insert(value int) {
	h.array = append(h.array, value)
	h.size++
	h.heapifyUp()
}

// heapifyUp swaps the last item with its parent while the parent is
// smaller, so the new item rises to its place.
func (h *MaxHeap) heapifyUp() {
	index := h.size - 1
	for index > 0 && h.array[h.parent(index)] < h.array[index] {
		h.array[h.parent(index)], h.array[index] = h.array[index], h.array[h.parent(index)]
		index = h.parent(index)
	}
}

// extractMax removes and returns the root, the biggest value. The last item
// takes the root's place and sinks down. It returns -1 if the heap is empty.
func (h *MaxHeap) extractMax() int {
	if h.size == 0 {
		return -1 // Heap is empty
	}

	maxValue := h.array[0]

	h.array[0] = h.array[h.size-1]
	h.array = h.array[:h.size-1]

	h.size--
	h.heapifyDown(0)

	return maxValue
}

// heapifyDown swaps the item at index with its biggest child until both
// children are smaller, so it sinks to its place.
func (h *MaxHeap) heapifyDown(index int) {
	maxIndex := index
	left := h.leftChild(index)
	right := h.rightChild(index)

	if left < h.size && h.array[left] > h.array[maxIndex] {
		maxIndex = left
	}

	if right < h.size && h.array[right] > h.array[maxIndex] {
		maxIndex = right
	}

	if index != maxIndex {
		h.array[maxIndex], h.array[index] = h.array[index], h.array[maxIndex]

		h.heapifyDown(maxIndex)
	}
}

// print prints the items in slice order (level by level).
func (h *MaxHeap) print() {
	for i := 0; i < h.size; i++ {
		fmt.Printf("%d ", h.array[i])
	}
	fmt.Println()
}

// main inserts 12 values, prints the heap, extracts the biggest, and prints
// again.
func main() {
	maxHeap := createMaxHeap()

	// maxHeap.insert(6)
	// maxHeap.insert(7)
	// maxHeap.insert(8)
	// maxHeap.insert(9)
	// maxHeap.insert(10)
	// maxHeap.insert(5)

	maxHeap.insert(10)
	maxHeap.insert(9)
	maxHeap.insert(8)
	maxHeap.insert(7)
	maxHeap.insert(6)
	maxHeap.insert(5)

	fmt.Print("Max-Heap array: ")
	// maxHeap.print()
	fmt.Printf("%v ", maxHeap.array)

	extractedMax := maxHeap.extractMax()
	fmt.Printf("Extracted max element: %d\n", extractedMax)

	fmt.Print("After extracting max element: ")

	maxHeap.print()
}
