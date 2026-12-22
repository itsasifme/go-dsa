// Binary search tree (BST): smaller values go left, bigger values go right.
//
// For every node, everything in its left subtree is smaller and everything
// in its right subtree is bigger or equal. So a search only goes down one
// path, halving the tree each step, like binary search (09-searching). An
// inorder walk prints the values sorted.
//
// Deleting has three cases:
//   - no children: just remove the node
//   - one child: the child takes the node's place
//   - two children: copy in the next bigger value (the smallest in the right
//     subtree, called the inorder successor), then delete that one instead
//
// Cost: search, insert and delete are O(height). That's O(log n) for a
// balanced tree, but O(n) if values arrive sorted and the tree becomes one
// long line. Self-balancing trees (AVL, red-black) fix that.
//
// Run: go run ./06-binary-tree/06-binary-search-tree
package main

import (
	"fmt"
)

// Node is one node in the tree: a value and pointers to its left and right
// children. A nil child means there is none.
type Node struct {
	data  int
	left  *Node
	right *Node
}

// createNode makes a node with no children.
func createNode(item int) *Node {
	return &Node{
		data:  item,
		left:  nil,
		right: nil,
	}
}

// inorderTraversal prints the tree in sorted order (left, root, right).
func inorderTraversal(root *Node) {
	if root != nil {
		// Traverse left
		inorderTraversal(root.left)

		// Traverse root
		fmt.Printf("%d -> ", root.data)

		// Traverse right
		inorderTraversal(root.right)
	}
}

// search reports whether data is in the tree, going left or right at each
// node.
func search(root *Node, data int) bool {
	if root == nil {
		return false
	} else if data == root.data {
		return true
	} else if data < root.data {
		return search(root.left, data)
	} else {
		return search(root.right, data)
	}
}

// insert adds data in its sorted place and returns the root. An empty tree
// returns the new node as the root.
func insert(root *Node, data int) *Node {
	// Return a new node if the tree is empty
	if root == nil {
		return createNode(data)
	}

	// Traverse to the right place and insert the node
	if data < root.data {
		root.left = insert(root.left, data)
	} else {
		root.right = insert(root.right, data)
	}

	return root
}

// findInorderSuccessor returns the smallest node under node: keep going left.
func findInorderSuccessor(node *Node) *Node {
	current := node

	// Find the leftmost leaf
	for current != nil && current.left != nil {
		current = current.left
	}

	return current
}

// deleteNode removes data from the tree and returns the new root.
func deleteNode(root *Node, data int) *Node {
	// Return if the tree is empty
	if root == nil {
		return root
	}

	// Find the node to be deleted
	if data < root.data {
		root.left = deleteNode(root.left, data)
	} else if data > root.data {
		root.right = deleteNode(root.right, data)
	} else {
		// If the node is with only one child or no child
		if root.left == nil {
			temp := root.right
			return temp
		} else if root.right == nil {
			temp := root.left
			return temp
		}

		// If the node has two children
		temp := findInorderSuccessor(root.right)

		// Place the inorderTraversal successor in position of the node to be deleted
		root.data = temp.data

		// Delete the inorderTraversal successor
		root.right = deleteNode(root.right, temp.data)
	}
	return root
}

// main inserts 8 values, prints them sorted, deletes one, prints again, and
// searches for a value.
func main() {
	var root *Node
	root = insert(root, 8)
	root = insert(root, 3)
	root = insert(root, 1)
	root = insert(root, 6)
	root = insert(root, 7)
	root = insert(root, 10)
	root = insert(root, 14)
	root = insert(root, 4)

	sr := search(root, 10)
	fmt.Println("Search Result: ", sr)

	fmt.Print("Inorder Traversal: ")
	inorderTraversal(root)

	fmt.Println("\nAfter deleting")
	root = deleteNode(root, 3)

	fmt.Print("Inorder Traversal: ")
	inorderTraversal(root)
}
