// Simple queue on a fixed-size array: first in, first out (FIFO).
//
// A queue is like a line at a shop. New items join at the back (enqueue) and
// leave from the front (dequeue). This version keeps two indexes: head is
// the front item and tail is the next free slot. Both only move forward.
//
// Problem: slots before head are never reused. After a few dequeues the
// queue can say "full" while it has free room at the front. It only starts
// over when it is completely empty. 02-circular fixes this.
//
// Cost: enqueue, dequeue and peek are O(1). Memory is O(capacity).
//
// Run: go run ./02-queue/01-simple
package main

import "fmt"

// Queue holds the items in a fixed-size slice. head is the index of the front
// item and tail is the index of the next free slot.
type Queue struct {
	items                []int
	capacity, head, tail int
}

// newQueue makes an empty queue that can hold capacity items.
func newQueue(capacity int) Queue {
	return Queue{
		items:    make([]int, capacity),
		capacity: capacity,
		head:     0,
		tail:     0,
	}
}

// enqueue adds item at the back. It returns false if the queue is full.
func (q *Queue) enqueue(item int) bool {
	if q.isFull() {
		fmt.Println("Queue is full, unable to push element:", item)
		return false
	}

	q.items[q.tail] = item
	q.tail += 1

	fmt.Printf("%d has enqueued to the queue and updated queue is %v \n", item, q.items)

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

	item = q.items[q.head]
	q.items[q.head] = 0
	q.head += 1

	fmt.Printf("%d has dequeued from the queue and updated Queue is %v \n\n", item, q.items)

	return item, true
}

// peek returns the front item without removing it. It returns 0 and false
// if the queue is empty.
func (q *Queue) peek() (int, bool) {
	if q.isEmpty() {
		fmt.Println("There is no peek element as the queue is empty!")
		return 0, false
	}

	item := q.items[q.head]

	fmt.Printf("%d is the peek item of the queue and the queue is %v \n", item, q.items)

	return item, true
}

// isEmpty reports whether the queue has no items.
func (q *Queue) isEmpty() bool {
	return q.head == q.tail
}

// isFull reports whether tail has reached the end of the slice. When the
// queue is empty it moves head and tail back to 0, so the slots can be used
// again.
func (q *Queue) isFull() bool {
	if q.isEmpty() {
		q.tail = 0
		q.head = 0

		return false
	}

	return q.tail == q.capacity
}

// main fills the queue past its limit, empties it past zero, and shows a
// message for each edge case.
func main() {
	queue := newQueue(5)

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

	queue.peek()
	queue.dequeue()

	queue.peek()
	queue.dequeue()

	queue.peek()
	queue.dequeue()

	queue.peek()    // Trying to get peek element from an empty Queue
	queue.dequeue() // Trying to dequeue element from an empty Queue

	queue.enqueue(7)
}
