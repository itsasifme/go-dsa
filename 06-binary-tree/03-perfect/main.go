// Perfect binary tree: every inner node has 2 children, and all leaves are on
// the same level.
//
// A perfect tree of height h has exactly 2^h - 1 nodes, the most a tree of
// that height can hold. The check finds the height first, then makes sure
// every leaf is at the last level and every other node has two children.
//
// Cost: each traversal visits every node once, O(n). The stack goes as deep as
// the tree is tall. The check is O(n) too.
//
// Run: go run ./06-binary-tree/03-perfect
package main

import "fmt"

// Node is one node in the tree: a value and pointers to its left and right
// children. A nil child means there is none.
type Node struct {
	data  int
	left  *Node
	right *Node
}

// createNode makes a node with no children.
func createNode(data int) *Node {
	return &Node{
		data:  data,
		left:  nil,
		right: nil,
	}
}

// insertLeft sets the left child. It returns false if there already is one.
func insertLeft(parent *Node, node *Node) bool {
	if parent.left != nil {
		return false
	}

	parent.left = node

	return true
}

// insertRight sets the right child. It returns false if there already is one.
func insertRight(parent *Node, node *Node) bool {
	if parent.right != nil {
		return false
	}

	parent.right = node

	return true
}

// preorderTraversal prints the node, then its left subtree, then its right
// (root, left, right).
func preorderTraversal(tree *Node) {
	fmt.Print(" →", tree.data)

	if tree.left != nil {
		preorderTraversal(tree.left)
	}

	if tree.right != nil {
		preorderTraversal(tree.right)
	}
}

// inorderTraversal prints the left subtree, then the node, then the right
// (left, root, right).
func inorderTraversal(tree *Node) {
	if tree.left != nil {
		inorderTraversal(tree.left)
	}

	fmt.Print(" →", tree.data)

	if tree.right != nil {
		inorderTraversal(tree.right)
	}
}

// postorderTraversal prints the left subtree, then the right, then the node
// (left, right, root).
func postorderTraversal(tree *Node) {
	if tree.left != nil {
		postorderTraversal(tree.left)
	}

	if tree.right != nil {
		postorderTraversal(tree.right)
	}

	fmt.Print(" →", tree.data)
}

// findTreeHeight returns the number of levels in the tree. An empty tree has
// height 0.
func findTreeHeight(root *Node) int {
	if root == nil {
		return 0
	}

	leftHeight := findTreeHeight(root.left)
	rightHeight := findTreeHeight(root.right)

	return max(leftHeight, rightHeight) + 1
}

// isLeaf reports whether node has no children.
func isLeaf(node *Node) bool {
	return node != nil && node.left == nil && node.right == nil
}

// isPerfectBinaryTree reports whether the tree is perfect.
func isPerfectBinaryTree(root *Node) bool {
	if root == nil {
		return true
	}

	height := findTreeHeight(root)
	return checkPerfect(root, height, 0)
}

// checkPerfect walks the tree. Every leaf must sit on the last level
// (level+1 == height), and every other node must have both children.
func checkPerfect(node *Node, height, level int) bool {
	if node == nil {
		return true
	}

	// Check if the node is a leaf.
	if isLeaf(node) {
		return height == level+1
	}

	// Check if the node is an internal node and has two children.
	if node.left == nil || node.right == nil {
		return false
	}

	// Recursively check the left and right subtrees.
	return checkPerfect(node.left, height, level+1) && checkPerfect(node.right, height, level+1)
}

// main builds a perfect tree of height 3, prints it, and checks that it is
// perfect.
func main() {
	root := createNode(1)
	node2 := createNode(2)
	node3 := createNode(3)
	node4 := createNode(4)
	node5 := createNode(5)
	node6 := createNode(6)
	node7 := createNode(7)

	insertLeft(root, node2)
	insertRight(root, node3)

	insertLeft(node2, node4)
	insertRight(node2, node5)

	insertLeft(node3, node6)
	insertRight(node3, node7)

	fmt.Print("Preorder Traversal:")
	preorderTraversal(root)

	fmt.Print("\nInorder Traversal:")
	inorderTraversal(root)

	fmt.Print("\nPostorder Traversal:")
	postorderTraversal(root)

	fmt.Println("\nIs Perfect Binary Tree:", isPerfectBinaryTree(root))
}
