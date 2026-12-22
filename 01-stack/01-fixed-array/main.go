// Stack with a fixed-size array: last in, first out (LIFO).
//
// A stack is like a pile of plates. You add (push) and take (pop) only from
// the top. This version makes one slice of a fixed size up front and keeps a
// "top" index that points to the next free slot. Popped slots are set back
// to 0, so the printed slice shows what's really left.
//
// Cost: push, pop and peek are O(1). Memory is O(capacity), even when empty.
//
// Real use:
//   - Undo history, the browser back button, and the call stack itself.
//   - Checking matching brackets in code or JSON.
//
// Run: go run ./01-stack/01-fixed-array
package main

import "fmt"

// Stack holds the items in a fixed-size slice. top is the index of the next
// free slot, so it is also the number of items.
type Stack struct {
	items         []int
	capacity, top int
}

// newStack makes an empty stack that can hold capacity items.
func newStack(capacity int) Stack {
	return Stack{
		items:    make([]int, capacity),
		capacity: capacity,
		top:      0,
	}
}

// push adds item to the top. It returns false if the stack is full.
func (s *Stack) push(item int) bool {
	if s.isFull() {
		fmt.Println("Stack is full, unable to push element:", item)
		return false
	}

	s.items[s.top] = item
	s.top++

	fmt.Printf("%d has pushed to the Stack and updated Stack is %v \n", item, s.items)

	return true
}

// pop removes the top item and returns it. It returns false if the stack is empty.
func (s *Stack) pop() (int, bool) {
	item := 0

	if s.isEmpty() {
		fmt.Println("Unable to pop element as the stack is empty!")
		return item, false
	}

	s.top -= 1
	item, s.items[s.top] = s.items[s.top], 0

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

	item := s.items[s.top-1]

	fmt.Printf("%d is the peek item of the stack and the stack is %v \n", item, s.items)

	return item, true
}

// isEmpty reports whether the stack has no items.
func (s *Stack) isEmpty() bool {
	return s.top == 0
}

// isFull reports whether every slot is used.
func (s *Stack) isFull() bool {
	return s.top == s.capacity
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
