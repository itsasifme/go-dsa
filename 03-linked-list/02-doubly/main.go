// Doubly linked list: each node points to the next and the previous node.
//
// Like 01-singly, but every node also has a prev pointer. So you can walk
// both ways, and insert before a node without searching for the one before
// it. The cost is one more pointer per node, and more pointers to keep
// right on every insert and delete.
//
// Cost:
//   - insert at the beginning, before or after a node you have: O(1)
//   - insert at the end, delete, search: O(n), because the list has no tail
//     (03-doubly-with-tail fixes the end)
//
// Real use:
//   - LRU caches: a map finds the node, and the list moves it to the front in O(1).
//   - Go's container/list is a doubly linked list.
//
// Run: go run ./03-linked-list/02-doubly
package main

import "fmt"

// Node holds a value and pointers to the previous and next nodes.
type Node struct {
	prev *Node
	data int
	next *Node
}

// DoublyLinkedList keeps only the first node. An empty list has a nil head.
type DoublyLinkedList struct {
	head *Node
}

// insertAtBeginning adds a node in front of head and makes it the new head.
func (list *DoublyLinkedList) insertAtBeginning(data int) {
	newNode := &Node{
		prev: nil,
		data: data,
		next: list.head,
	}

	if list.head != nil {
		list.head.prev = newNode
	}

	list.head = newNode
}

// insertAtEnd walks to the last node and links a new node after it.
func (list *DoublyLinkedList) insertAtEnd(data int) {
	newNode := &Node{
		prev: nil,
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

	newNode.prev = current
	current.next = newNode
}

// insertAfter links a new node right after node, fixing the prev and next
// pointers on both sides. It does nothing if node is nil.
func (list *DoublyLinkedList) insertAfter(node *Node, data int) {
	if node == nil {
		return
	}

	newNode := &Node{
		prev: node,
		data: data,
		next: node.next,
	}

	if node.next != nil {
		node.next.prev = newNode
	}

	node.next = newNode
}

// insertBefore links a new node right before node. If node was the head,
// the new node becomes the head.
func (list *DoublyLinkedList) insertBefore(node *Node, data int) {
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
	} else {
		list.head = newNode // node was the head, so the new node is the head now
	}

	node.prev = newNode
}

// deleteNode unlinks node from the list. It returns false if node isn't in
// the list.
func (l *DoublyLinkedList) deleteNode(node *Node) bool {
	if node == nil || l.head == nil {
		return false
	}

	// Case-1: If the node to be deleted is the head node
	if l.head == node {
		if node.next != nil {
			node.next.prev = nil
		}

		l.head = node.next
		return true
	}

	// Case-2: If the node to be deleted is not the head node
	isDeleted := false
	current := l.head
	for current.next != nil {
		if current.next == node {
			if node.next != nil {
				node.next.prev = current
			}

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
func (list *DoublyLinkedList) deleteNodeByData(data int) bool {
	if list.head == nil {
		return false
	}

	// Case-1: If the node to be deleted is the head node
	if list.head.data == data {
		if list.head.next != nil {
			list.head.next.prev = nil
		}

		list.head = list.head.next

		return true
	}

	// Case-2: If the node to be deleted is not the head node
	isDeleted := false
	current := list.head
	for current.next != nil {
		if current.next.data == data {
			if current.next.next != nil {
				current.next.next.prev = current
			}

			current.next = current.next.next
			isDeleted = true

			break
		}

		current = current.next
	}
	return isDeleted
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

// traverseBackward walks to the last node, then prints every value back to
// head using prev.
func (list *DoublyLinkedList) traverseBackward() {
	fmt.Print("Backward traversal: ")

	// Find the last node in the list
	current := list.head
	for current != nil && current.next != nil {
		current = current.next
	}

	// Traverse backward and print the elements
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
