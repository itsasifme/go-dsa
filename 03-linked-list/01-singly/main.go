// Singly linked list: nodes in a chain, each pointing to the next.
//
// Each node holds a value and a pointer to the next node. The list only
// keeps the first node (head). To reach any other node you walk from head,
// one next at a time. The last node's next is nil.
//
// Unlike a slice, adding or removing a node doesn't shift the others. You
// only change one or two pointers.
//
// Cost:
//   - insert at the beginning, or after a node you already have: O(1)
//   - insert at the end, delete, search: O(n), because you walk from head
//
// Real use:
//   - Building block for stacks, queues and hash map buckets (04-hash-map).
//   - In Go you rarely need one: a slice is usually faster. container/list
//     has a ready-made doubly linked list.
//
// Run: go run ./03-linked-list/01-singly
package main

import (
	"fmt"
)

// Node is one link in the chain: a value and a pointer to the next node.
type Node struct {
	data int
	next *Node
}

// LinkedList keeps only the first node. An empty list has a nil head.
type LinkedList struct {
	head *Node
}

// insertAtBeginning adds a node in front of head and makes it the new head.
func (list *LinkedList) insertAtBeginning(data int) {
	newNode := &Node{
		data: data,
		next: list.head,
	}

	list.head = newNode
}

// insertAtEnd walks to the last node and links a new node after it.
func (list *LinkedList) insertAtEnd(data int) {
	newNode := &Node{
		data: data,
		next: nil,
	}

	if list.head == nil {
		list.head = newNode
		return
	}

	current := list.head
	for current.next != nil {
		current = current.next
	}

	current.next = newNode
}

// insertAfter links a new node right after node. It does nothing if node is nil.
func (list *LinkedList) insertAfter(node *Node, data int) {
	if node == nil {
		fmt.Println("Invalid node provided")
		return
	}

	newNode := &Node{
		data: data,
		next: node.next,
	}

	node.next = newNode
}

// deleteNode unlinks node from the list. It returns false if node isn't in
// the list.
func (list *LinkedList) deleteNode(node *Node) bool {
	if node == nil || list.head == nil {
		return false
	}

	// Case-1: If the node to be deleted is the head node
	if list.head == node {
		list.head = node.next
		return true
	}

	// Case-2: If the node to be deleted is an internal node
	isDeleted := false
	current := list.head
	for current.next != nil {
		if current.next == node {
			current.next = node.next
			isDeleted = true
			break
		}

		current = current.next
	}
	return isDeleted
}

// deleteNodeByData unlinks the first node that holds data. It returns false
// if no node holds it.
func (list *LinkedList) deleteNodeByData(data int) bool {
	if list.head == nil {
		return false
	}

	// Case-1: If the node to be deleted is the head node
	if list.head.data == data {
		list.head = list.head.next
		return true
	}

	// Case-2: If the node to be deleted is an internal node
	isDeleted := false
	current := list.head
	for current.next != nil {
		if current.next.data == data {
			current.next = current.next.next
			isDeleted = true
			break
		}

		current = current.next
	}
	return isDeleted
}

// traverse prints every value from head to the end.
func (list *LinkedList) traverse() {
	fmt.Print("Traversal: ")

	current := list.head
	for current != nil {
		fmt.Print(" →", current.data)
		current = current.next
	}
	fmt.Println()
}

// main builds a list with every kind of insert, prints it, deletes a few
// nodes, and prints it again.
func main() {
	list := LinkedList{}

	list.insertAtEnd(60)
	list.insertAtBeginning(40)
	list.insertAtBeginning(30)
	list.insertAfter(list.head.next, 50)
	list.insertAtBeginning(20)

	list.traverse()

	list.deleteNode(list.head.next)
	list.deleteNodeByData(40)
	list.deleteNode(list.head.next.next)

	fmt.Println("\n------- After delete operation -------")
	list.traverse()
}
