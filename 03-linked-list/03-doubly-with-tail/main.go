// Doubly linked list with a tail pointer.
//
// Same as 02-doubly, but the list also keeps the last node (tail). Adding at
// the end and walking backward start right at tail, with no walk from head.
// Every insert and delete must now keep both head and tail right.
//
// Cost:
//   - insert at either end, before or after a node you have: O(1)
//   - delete a node you have: O(1)
//   - delete by value, search: O(n)
//
// Real use:
//   - A deque (double-ended queue): push and pop at both ends in O(1).
//
// Run: go run ./03-linked-list/03-doubly-with-tail
package main

import "fmt"

// Node holds a value and pointers to the previous and next nodes.
type Node struct {
	data int
	prev *Node
	next *Node
}

// DoublyLinkedList keeps the first node (head) and the last node (tail).
type DoublyLinkedList struct {
	head *Node
	tail *Node
}

// insertAtBeginning adds a node in front of head and makes it the new head.
// In an empty list it is also the tail.
func (list *DoublyLinkedList) insertAtBeginning(data int) {
	newNode := &Node{
		data: data,
		prev: nil,
		next: list.head,
	}

	if list.head != nil {
		list.head.prev = newNode
	}

	list.head = newNode

	if list.tail == nil {
		list.tail = newNode
	}
}

// insertAtEnd links a new node after tail in O(1), with no walk.
func (list *DoublyLinkedList) insertAtEnd(data int) {
	newNode := &Node{
		data: data,
		prev: list.tail,
		next: nil,
	}

	if list.tail != nil {
		list.tail.next = newNode
	}

	list.tail = newNode

	if list.head == nil {
		list.head = newNode
	}
}

// insertAfter links a new node right after node. If node was the tail, the
// new node becomes the tail. It does nothing if node is nil.
func (list *DoublyLinkedList) insertAfter(node *Node, data int) {
	if node == nil {
		fmt.Println("Invalid node provided")
		return
	}

	newNode := &Node{
		data: data,
		prev: node,
		next: node.next,
	}

	if node.next != nil {
		node.next.prev = newNode
	}

	node.next = newNode

	if list.tail == node {
		list.tail = newNode
	}
}

// insertBefore links a new node right before node. If node was the head,
// the new node becomes the head. It does nothing if node is nil.
func (l *DoublyLinkedList) insertBefore(node *Node, data int) {
	if node == nil {
		fmt.Println("Invalid node provided!")
		return
	}

	newNode := &Node{
		data: data,
		prev: node.prev,
		next: node,
	}

	if node.prev != nil {
		node.prev.next = newNode
	}

	node.prev = newNode

	if l.head == node {
		l.head = newNode
	}
}

// deleteNode unlinks node in O(1) using its own prev and next pointers, and
// moves head or tail if needed.
func (list *DoublyLinkedList) deleteNode(node *Node) {
	if node == nil {
		fmt.Println("Invalid node provided")
		return
	}

	if node.prev != nil {
		node.prev.next = node.next
	} else {
		list.head = node.next
	}

	if node.next != nil {
		node.next.prev = node.prev
	} else {
		list.tail = node.prev
	}
}

// deleteNodeByData finds the first node that holds data and unlinks it.
func (list *DoublyLinkedList) deleteNodeByData(data int) {
	current := list.head

	for current != nil {
		if current.data == data {
			if current.prev != nil {
				current.prev.next = current.next
			} else {
				list.head = current.next
			}

			if current.next != nil {
				current.next.prev = current.prev
			} else {
				list.tail = current.prev
			}

			// Free up the memory (optional in Go due to garbage collection)
			// current.prev = nil
			// current.next = nil
			return
		}

		current = current.next
	}
}

// traverseForward prints every value from head to the end.
func (list *DoublyLinkedList) traverseForward() {
	fmt.Print("Forward traversal: ")

	current := list.head
	for current != nil {
		fmt.Print(" →", current.data)
		current = current.next
	}
	fmt.Println()
}

// traverseBackward prints every value from tail back to head.
func (list *DoublyLinkedList) traverseBackward() {
	fmt.Print("Backward traversal: ")

	current := list.tail
	for current != nil {
		fmt.Print(" →", current.data)
		current = current.prev
	}
	fmt.Println()
}

// main builds a list with every kind of insert, prints it both ways, deletes
// a few nodes, and prints it again.
func main() {
	list := DoublyLinkedList{}

	list.insertAtEnd(70)
	list.insertAtBeginning(60)
	list.insertAtBeginning(30)
	list.insertAtEnd(80)
	list.insertBefore(list.head.next, 40)
	list.insertAfter(list.head.next, 50)

	list.traverseForward()
	list.traverseBackward()

	list.deleteNode(list.head.next)
	list.deleteNodeByData(70)

	fmt.Println("\n------- After delete operation -------")
	list.traverseForward()
	list.traverseBackward()
}
