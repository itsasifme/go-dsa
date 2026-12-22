// Queue as a plain slice type, with no size limit.
//
// Queue is just []int with methods. append adds at the back and reslicing
// removes from the front. The methods take a pointer (*Queue) because both
// change the slice header, and the caller must see that change.
//
// Cost: enqueue is O(1) on average, dequeue and peek are O(1).
//
// Real use:
//   - A quick queue in Go. For heavy use, a ring buffer (02-circular) or a
//     buffered channel avoids the memory note in 03-slice-with-length.
//
// Run: go run ./02-queue/04-slice
package main

import "fmt"

// Queue is a slice used as a queue. Index 0 is the front.
type Queue []int

// enqueue appends item at the back. It always returns true, since the slice
// grows as needed.
func (q *Queue) enqueue(item int) bool {
	*q = append(*q, item)

	fmt.Printf("%d has enqueued to the Queue and updated Queue is %v \n", item, *q)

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

	item, *q = (*q)[0], (*q)[1:]

	fmt.Printf("%d has dequeued from the Queue and updated Queue is %v \n\n", item, *q)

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

	item = (*q)[0]

	fmt.Printf("%d is the peek item of the Queue and the Queue is %v \n", item, *q)

	return item, true
}

// isEmpty reports whether the queue has no items.
func (q *Queue) isEmpty() bool {
	return len(*q) == 0
}

// main adds items, removes one more than it added to show the empty case,
// then adds items again.
func main() {
	var queue Queue // Declare a queue using a slice
	// queue := Queue{} // Alternative declaration

	fmt.Println("Enqueuing elements to the Queue:")
	queue.enqueue(1)
	queue.enqueue(2)
	queue.enqueue(3)
	queue.enqueue(4)
	queue.enqueue(5)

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
