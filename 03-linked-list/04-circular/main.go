// Circular linked list: the last node points back to the first.
//
// Like 01-singly, but the chain is a ring: the last node's next is head,
// not nil. A list with one node points to itself. Walking the list stops
// when you get back to head, not at nil, or it would loop forever.
//
// Cost:
//   - insert after a node you have: O(1)
//   - insert at the beginning or end: O(n) here, to find the last node and
//     keep the ring closed (keeping a tail pointer would make them O(1))
//   - delete, search: O(n)
//
// Real use:
//   - Round-robin: take turns between players, servers or tasks forever.
//
// Run: go run ./03-linked-list/04-circular
package main

import "fmt"

// Node is one link in the ring: a value and a pointer to the next node.
type Node struct {
	data int
	next *Node
}

// CircularLinkedList keeps one node of the ring as head. An empty list has a
// nil head.
type CircularLinkedList struct {
	head *Node
}

// insertAtBeginning adds a node before head, points the last node at it, and
// makes it the new head.
func (list *CircularLinkedList) insertAtBeginning(data int) {
	newNode := &Node{
		data: data,
		next: list.head,
	}

	if list.head == nil {
		newNode.next = newNode // Make the node point to itself to form a circular list
		list.head = newNode
		return
	}

	current := list.head
	for current.next != list.head {
		current = current.next
	}
	current.next = newNode
	list.head = newNode
}

// insertAtEnd links a new node after the last node and points it back at head.
func (list *CircularLinkedList) insertAtEnd(data int) {
	newNode := &Node{
		data: data,
		next: list.head,
	}

	if list.head == nil {
		newNode.next = newNode // Make the node point to itself to form a circular list
		list.head = newNode
		return
	}

	current := list.head
	for current.next != list.head {
		current = current.next
	}
	current.next = newNode
}

// insertAfter links a new node right after node. It does nothing if node is nil.
func (list *CircularLinkedList) insertAfter(node *Node, data int) {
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

// deleteNode unlinks node. If it was head, the last node is pointed at the
// new head to keep the ring closed. It returns false if node isn't found.
func (list *CircularLinkedList) deleteNode(node *Node) bool {
	if node == nil || list.head == nil {
		return false
	}

	// Case-1; If the node to be deleted is the head node
	if list.head == node {
		if node.next == list.head { // Case-1.1: If the node to be deleted is the only node in the list
			list.head = nil
		} else { // Case-1.2: If the node to be deleted is connected with both head and last node
			current := list.head
			for current.next != list.head {
				current = current.next
			}

			current.next = node.next
			list.head = node.next
		}
		return true
	}

	// Case-2: if the node to be deleted is the internal node
	isDeleted := false
	current := list.head
	for current.next != list.head {
		if current.next == node {
			current.next = node.next
			isDeleted = true
			break
		}

		current = current.next
	}
	return isDeleted
}

// deleteNodeByData unlinks the first node that holds data, keeping the ring
// closed. It returns false if no node holds it.
func (list *CircularLinkedList) deleteNodeByData(data int) bool {
	if list.head == nil {
		return false
	}

	// Case-1; If the node to be deleted is the head node
	if list.head.data == data {
		if list.head.next == list.head { // Case-1.1: If the node to be deleted is the only node in the list
			list.head = nil
		} else { // Case-1.2: If the node to be deleted is connected with both head and last node
			current := list.head
			for current.next != list.head {
				current = current.next
			}

			current.next = list.head.next
			list.head = current.next
		}
		return true
	}

	// Case-2: if the node to be deleted is the internal node
	isDeleted := false
	current := list.head
	for current.next != list.head {
		if current.next.data == data {
			current.next = current.next.next
			isDeleted = true
			break
		}

		current = current.next
	}
	return isDeleted
}

// traverse prints every value once, stopping when it gets back to head.
func (list *CircularLinkedList) traverse() {
	if list.head == nil {
		fmt.Println("Circular linked list is empty.")
		return
	}

	fmt.Print("Traversal: ")

	current := list.head
	for {
		fmt.Print(" →", current.data)
		if current.next == list.head {
			break
		}
		current = current.next
	}
	fmt.Println()
}

// main builds a ring with every kind of insert, prints it, deletes a few
// nodes, and prints it again.
func main() {
	list := CircularLinkedList{}

	list.insertAtBeginning(40)
	list.insertAfter(list.head, 60)
	list.insertAtBeginning(30)
	list.insertAfter(list.head.next, 50)
	list.insertAtBeginning(20)
	list.insertAtBeginning(10)
	list.insertAtEnd(70)

	list.traverse()

	list.deleteNode(list.head)
	list.deleteNode(list.head.next.next.next)
	list.deleteNode(list.head.next.next.next.next.next.next)
	list.deleteNodeByData(25)
	list.deleteNodeByData(70)

	fmt.Println("\n------- After delete operation -------")
	list.traverse()
}
