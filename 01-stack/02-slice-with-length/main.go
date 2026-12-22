// Stack on a slice with a length limit: last in, first out (LIFO).
//
// Same idea as 01-fixed-array, but there is no "top" index. The slice's own
// length is the top: push uses append and pop reslices to len-1. The slice
// starts with room for capacity items, so append never has to grow it.
//
// Cost: push, pop and peek are O(1). Memory is O(capacity).
//
// Real use:
//   - A stack with a hard limit, like an undo history that keeps the last N steps.
//
// Run: go run ./01-stack/02-slice-with-length
package main

import "fmt"

// Stack holds the items in a slice. len(items) is the number of items, and
// capacity is the most it may hold.
type Stack struct {
	items    []int
	capacity int
}

// newStack makes an empty stack with room for capacity items.
func newStack(capacity int) Stack {
	return Stack{
		items:    make([]int, 0, capacity),
		capacity: capacity,
	}
}

// push appends item to the top. It returns false if the stack is full.
func (s *Stack) push(item int) bool {
	if s.isFull() {
		fmt.Println("Stack is full, unable to push element:", item)
		return false
	}

	s.items = append(s.items, item)

	fmt.Printf("%d has pushed to the stack and updated stack is %v \n", item, s.items)

	return true
}

// pop removes the top item and returns it. It returns false if the stack is empty.
func (s *Stack) pop() (int, bool) {
	item := 0

	if s.isEmpty() {
		fmt.Println("Unable to pop element as the stack is empty!")
		return item, false
	}

	index := len(s.items) - 1
	item, s.items = s.items[index], s.items[:index]

	fmt.Printf("%d has popped from the stack and updated stack is %v \n\n", item, s.items)

	return item, true
}

// peek returns the top item without removing it. It returns false if the
// stack is empty.
func (s *Stack) peek() (int, bool) {
	if s.isEmpty() {
		fmt.Println("There is no peek element as the stack is empty!")
		return 0, false
	}

	item := s.items[len(s.items)-1]

	fmt.Printf("%d is the peek item of the stack and the stack is %v \n", item, s.items)

	return item, true
}

// isEmpty reports whether the stack has no items.
func (s *Stack) isEmpty() bool {
	return len(s.items) == 0
}

// isFull reports whether the stack holds capacity items.
func (s *Stack) isFull() bool {
	return len(s.items) == s.capacity
}

// main fills the stack past its limit, empties it past zero, then fills it
// again, so every edge case prints a message.
func main() {
	stack := newStack(5)

	stack.push(1)
	stack.push(2)
	stack.push(3)
	stack.push(4)
	stack.push(5)
	stack.push(6) // Trying to push element to a full stack

	fmt.Println("------------------------")

	stack.peek() // 5
	stack.pop()  // 5

	stack.peek() // 4
	stack.pop()  // 4

	stack.peek() // 3
	stack.pop()  // 3

	stack.peek() // 2
	stack.pop()  // 2

	stack.peek() // 1
	stack.pop()  // 1

	stack.peek() // Trying to get peek element from an empty stack
	stack.pop()  // Trying to pop element from an empty stack

	fmt.Println("------------------------")

	stack.push(1)
	stack.push(2)
	stack.push(3)
	stack.push(4)
	stack.push(5)
	stack.push(6) // Trying to push element to a full stack
}
