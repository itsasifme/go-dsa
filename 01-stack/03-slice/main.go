// Stack as a plain slice type, with no size limit.
//
// Stack is just []int with methods. append grows the slice when it runs out
// of room, so the stack is never full. The methods take a pointer (*Stack)
// because append and reslicing change the slice header, and the caller must
// see that change.
//
// Cost: push is O(1) on average (append sometimes copies to a bigger array),
// pop and peek are O(1).
//
// Real use:
//   - This is how stacks are usually written in Go: a slice and append.
//
// Run: go run ./01-stack/03-slice
package main

import "fmt"

// Stack is a slice used as a stack. The last element is the top.
type Stack []int

// push appends item to the top. The slice grows as needed.
func (s *Stack) push(item int) {
	*s = append(*s, item)
	fmt.Printf("%d has pushed to the stack and updated stack is %v \n", item, *s)
}

// pop removes the top item and returns it. It returns -1 and false if the
// stack is empty.
func (s *Stack) pop() (int, bool) {
	item := -1
	if s.isEmpty() {
		fmt.Println("Unable to pop element as the stack is empty!")
		return item, false
	}

	index := len(*s) - 1
	item, *s = (*s)[index], (*s)[:index]

	fmt.Printf("%d has popped from the stack and updated stack is %v \n\n", item, *s)

	return item, true
}

// peek returns the top item without removing it. It returns -1 and false if
// the stack is empty.
func (s *Stack) peek() (int, bool) {
	if s.isEmpty() {
		fmt.Println("There is no peek element as the stack is empty!")
		return -1, false
	}

	index := len(*s) - 1
	item := (*s)[index]

	fmt.Printf("%d is the peek value of the stack and the stack is %v \n", item, *s)

	return item, true
}

// isEmpty reports whether the stack has no items.
func (s *Stack) isEmpty() bool {
	return len(*s) == 0
}

// main pushes 10 items, pops one more than it pushed to show the empty
// case, then pushes 10 again.
func main() {
	var stack Stack // Declare a stack using a slice
	// stack := Stack{} // Alternative declaration

	inputItem := 10

	for i := 0; i < inputItem; i++ {
		stack.push(i + 1)
	}

	fmt.Println("------------------------")

	for i := 0; i < inputItem; i++ {
		stack.peek()
		stack.pop()
	}

	stack.peek()
	stack.pop()

	fmt.Println("------------------------")

	for i := 0; i < inputItem; i++ {
		stack.push(i + 1)
	}
}
