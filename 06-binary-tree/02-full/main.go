// Full binary tree: every node has either 0 or 2 children, never 1.
//
// Also called a proper binary tree. The check is recursive: a leaf is full,
// a node with two children is full if both subtrees are full, and a node
// with only one child is not.
//
// Cost: each traversal visits every node once, O(n). The stack goes as deep as
// the tree is tall. The check is O(n) too.
//
// Run: go run ./06-binary-tree/02-full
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
func insertLeft(parentNode *Node, leftNode *Node) bool {
	if parentNode.left != nil {
		fmt.Println("This node already assigned")
		return false
	}

	parentNode.left = leftNode

	return true
}

// insertRight sets the right child. It returns false if there already is one.
func insertRight(parentNode *Node, rightNode *Node) bool {
	if parentNode.right != nil {
		fmt.Println("This node already assigned")
		return false
	}

	parentNode.right = rightNode

	return true
}

// preorderTraversal prints the node, then its left subtree, then its right
// (root, left, right).
func preorderTraversal(tree *Node) {
	fmt.Print("->", tree.data)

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

	fmt.Print("->", tree.data)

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

	fmt.Print("->", tree.data)
}

// isFullBinaryTree reports whether every node in the tree has 0 or 2 children.
func isFullBinaryTree(tree *Node) bool {
	if tree == nil {
		return true
	}

	if tree.left == nil && tree.right == nil {
		return true
	}

	if tree.left != nil && tree.right != nil {
		return isFullBinaryTree(tree.left) && isFullBinaryTree(tree.right)
	}

	return false
}

// main builds a full tree, prints it in the three orders, and checks that it
// is full.
func main() {
	root := createNode(1)
	node2 := createNode(2)
	node3 := createNode(3)
	node4 := createNode(4)
	node5 := createNode(5)

	insertLeft(root, node2)
	insertRight(root, node3)

	insertLeft(node2, node4)
	insertRight(node2, node5)

	fmt.Print("Preorder Traversal")
	preorderTraversal(root)

	fmt.Print("\nInorder Traversal")
	inorderTraversal(root)

	fmt.Print("\nPostorder Traversal")
	postorderTraversal(root)

	fmt.Println("\nIs Full Binary Tree:", isFullBinaryTree(root))
}
