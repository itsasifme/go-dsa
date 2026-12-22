// Queue on a slice with a length limit: first in, first out (FIFO).
//
// No indexes here. enqueue appends to the end, and dequeue takes items[0]
// and reslices to items[1:]. The slice's length is the queue size.
//
// Note: items[1:] doesn't free the front slot. The slice just starts one
// step later in the same array. When append runs out of room it copies the
// items to a new array, and only then is the old front memory freed.
//
// Cost: enqueue, dequeue and peek are O(1). Memory is O(capacity).
//
// Run: go run ./02-queue/03-slice-with-length
package main

import "fmt"

// Queue holds the items in a slice. len(items) is the number of items, and
// capacity is the most it may hold.
type Queue struct {
	items    []int
	capacity int
}

// createQueue makes an empty queue with room for capacity items.
func createQueue(capacity int) *Queue {
	return &Queue{
		items:    make([]int, 0, capacity),
		capacity: capacity,
	}
}

// enqueue appends item at the back. It returns false if the queue is full.
func (q *Queue) enqueue(item int) bool {
	if q.isFull() {
		fmt.Println("Queue is full, unable to push element:", item)
		return false
	}

	q.items = append(q.items, item)

	fmt.Printf("%d has enqueued to the Queue and updated Queue is %v \n", item, q.items)

	return true
}

// dequeue removes the front item and returns it. It returns 0 and false if
// the queue is empty.
func (q *Queue) dequeue() (int, bool) {
	item := 0

	if q.isEmpty() {
		fmt.Println("Unable to dequeue element as the queue is empty!")
		return item, false
	}

	item, q.items = q.items[0], q.items[1:]

	fmt.Printf("%d has dequeued from the Queue and updated Queue is %v \n\n", item, q.items)

	return item, true
}

// peek returns the front item without removing it. It returns 0 and false
// if the queue is empty.
func (q *Queue) peek() (int, bool) {
	item := 0

	if q.isEmpty() {
		fmt.Println("There is no peek element as the queue is empty!")
		return item, false
	}

	item = q.items[0]

	fmt.Printf("%d is the peek item of the Queue and the Queue is %v \n", item, q.items)

	return item, true
}

// isEmpty reports whether the queue has no items.
func (q *Queue) isEmpty() bool {
	return len(q.items) == 0
}

// isFull reports whether the queue holds capacity items.
func (q *Queue) isFull() bool {
	return len(q.items) == q.capacity
}

// main fills the queue past its limit, empties it past zero, and shows a
// message for each edge case.
func main() {
	queue := createQueue(5)
	fmt.Println(queue.items)

	fmt.Println("Enqueuing elements to the Queue:")
	queue.enqueue(1)
	queue.enqueue(2)
	queue.enqueue(3)
	queue.enqueue(4)
	queue.enqueue(5)
	queue.enqueue(6) // Trying to enqueue element to a full Queue

	fmt.Println("\nDequeuing elements from the Queue:")
	queue.peek()
	queue.dequeue()

	queue.peek()
	queue.dequeue()

	queue.enqueue(6)

	queue.peek()
	queue.dequeue()

	queue.enqueue(7)

	queue.peek()
	queue.dequeue()

	queue.peek()
	queue.dequeue()

	queue.peek()
	queue.dequeue()

	queue.peek()
	queue.dequeue()

	queue.peek()    // Trying to get peek element from an empty Queue
	queue.dequeue() // Trying to dequeue element from an empty Queue

	queue.enqueue(8)
}
