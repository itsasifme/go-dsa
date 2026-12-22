// Min heap: a tree where every parent is smaller than its children.
//
// So the smallest value is always at the root. A heap is a complete binary
// tree (06-binary-tree/04-complete), which means it fits in a plain slice
// with no pointers: the children of index i are at 2i+1 and 2i+2, and its
// parent is at (i-1)/2.
//   - insert: add at the end, then swap upward while the parent is bigger
//   - extract: take the root, move the last item to the top, then swap it
//     downward with its smaller child
//
// Cost: insert and extract are O(log n), the height of the tree. Reading
// the smallest value is O(1).
//
// Real use:
//   - Priority queues: job schedulers, timers, Dijkstra's shortest path.
//   - Go's container/heap gives you this for any type.
//
// Run: go run ./07-heap/01-min-heap
package main

import "fmt"

// MinHeap stores the tree in a slice: the root is array[0], and size is the
// number of items.
type MinHeap struct {
	array []int
	size  int
}

// createMinHeap makes an empty heap.
func createMinHeap() *MinHeap {
	return &MinHeap{}
}

// parent returns the index of i's parent.
func (h *MinHeap) parent(i int) int {
	return (i - 1) / 2
}

// leftChild returns the index of i's left child.
func (h *MinHeap) leftChild(i int) int {
	return 2*i + 1
}

// rightChild returns the index of i's right child.
func (h *MinHeap) rightChild(i int) int {
	return 2*i + 2
}

// insert adds value at the end, then moves it up to its place.
func (h *MinHeap) insert(value int) {
	h.array = append(h.array, value)
	h.size++
	h.heapifyUp()
}

// heapifyUp swaps the last item with its parent while the parent is
// bigger, so the new item rises to its place.
func (h *MinHeap) heapifyUp() {
	index := h.size - 1
	for index > 0 && h.array[h.parent(index)] > h.array[index] {
		h.array[h.parent(index)], h.array[index] = h.array[index], h.array[h.parent(index)]
		index = h.parent(index)
	}
}

// extractMin removes and returns the root, the smallest value. The last item
// takes the root's place and sinks down. It returns -1 if the heap is empty.
func (h *MinHeap) extractMin() int {
	if h.size == 0 {
		return -1 // Heap is empty
	}

	minValue := h.array[0]

	h.array[0] = h.array[h.size-1]
	h.array = h.array[:h.size-1]

	h.size--
	h.heapifyDown(0)

	return minValue
}

// heapifyDown swaps the item at index with its smallest child until both
// children are bigger, so it sinks to its place.
func (h *MinHeap) heapifyDown(index int) {
	minIndex := index
	left := h.leftChild(index)
	right := h.rightChild(index)

	if left < h.size && h.array[left] < h.array[minIndex] {
		minIndex = left
	}

	if right < h.size && h.array[right] < h.array[minIndex] {
		minIndex = right
	}

	if index != minIndex {
		h.array[index], h.array[minIndex] = h.array[minIndex], h.array[index]

		h.heapifyDown(minIndex)
	}
}

// print prints the items in slice order (level by level).
func (h *MinHeap) print() {
	for i := 0; i < h.size; i++ {
		fmt.Printf("%d ", h.array[i])
	}
	fmt.Println()
}

// main inserts 5 values, prints the heap, extracts the smallest, and prints
// again.
func main() {
	minHeap := createMinHeap()

	minHeap.insert(3)
	minHeap.insert(4)
	minHeap.insert(9)
	minHeap.insert(5)
	minHeap.insert(2)

	fmt.Print("Min-Heap array: ")
	minHeap.print()

	extractedMin := minHeap.extractMin()
	fmt.Printf("Extracted min element: %d\n", extractedMin)

	fmt.Print("After extracting min element: ")

	minHeap.print()
}
