// Circular queue (ring buffer): first in, first out (FIFO).
//
// Same as 01-simple, but head and tail wrap around to 0 when they reach the
// end, using "% size". Freed slots at the front get reused, so the queue is
// only full when it really holds capacity items.
//
// The slice has one extra slot that always stays empty. Without it, head ==
// tail would mean both "empty" and "full". With it:
//   - empty: head == tail
//   - full:  the slot after tail is head
//
// Cost: enqueue, dequeue and peek are O(1). Memory is O(capacity).
//
// Real use:
//   - Fixed-size buffers: audio and network buffers, logs that keep the last N lines.
//
// Run: go run ./02-queue/02-circular
package main

import "fmt"

// Queue holds the items in a slice of capacity+1 slots. head is the index of
// the front item and tail is the index of the next free slot. Both wrap
// around.
type Queue struct {
	items                []int
	capacity, head, tail int
}

// createQueue makes an empty queue that can hold capacity items. It uses one
// extra slot to tell "full" from "empty".
func createQueue(capacity int) *Queue {
	return &Queue{
		items:    make([]int, capacity+1),
		capacity: capacity,
		head:     0,
		tail:     0,
	}
}

// enqueue adds item at the back and moves tail forward, wrapping to 0 at the
// end. It returns false if the queue is full.
func (q *Queue) enqueue(item int) bool {
	if q.isFull() {
		fmt.Println("Queue is full, unable to enqueue element:", item)
		return false
	}

	q.items[q.tail] = item
	q.tail = (q.tail + 1) % (q.capacity + 1)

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

	item, q.items[q.head] = q.items[q.head], 0
	q.head = (q.head + 1) % (q.capacity + 1)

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

	item = q.items[q.head]

	fmt.Printf("%d is the peek item of the Queue and the Queue is %v \n", item, q.items)

	return item, true
}

// isEmpty reports whether the queue has no items.
func (q *Queue) isEmpty() bool {
	return q.head == q.tail
}

// isFull reports whether the slot after tail is head.
func (q *Queue) isFull() bool {
	return ((q.tail + 1) % (q.capacity + 1)) == q.head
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
	queue.dequeue()
	queue.dequeue()
	queue.enqueue(4)
	queue.enqueue(5)
	queue.enqueue(7)
	queue.enqueue(8)
	queue.enqueue(6) // Trying to enqueue element to a full Queue

	fmt.Println("\nDequeuing elements from the Queue:")
	queue.peek()
	queue.dequeue()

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
	queue.dequeue() // Trying to dequeue element from an empty queue

	queue.enqueue(8)

	queue.enqueue(9)

}
