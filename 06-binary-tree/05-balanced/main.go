// Balanced binary tree: at every node, the left and right subtrees differ in
// height by at most 1.
//
// Balance keeps the tree short, about log2(n) levels, so searches stay fast.
// The check returns two things from each call, "is it balanced" and "how
// tall is it", so the whole tree is checked in one pass instead of
// measuring the height again at every node.
//
// Cost: each traversal visits every node once, O(n). The stack goes as deep as
// the tree is tall. The check is O(n) too.
//
// Real use:
//   - Self-balancing search trees (AVL, red-black) keep this shape on every
//     insert. Databases and sorted maps use them.
//
// Run: go run ./06-binary-tree/05-balanced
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
func insertLeft(rootNode *Node, leftNode *Node) bool {
	if rootNode.left != nil {
		fmt.Println("This node already assigned")
		return false
	}

	rootNode.left = leftNode

	return true
}

// insertRight sets the right child. It returns false if there already is one.
func insertRight(rootNode *Node, rightNode *Node) bool {
	if rootNode.right != nil {
		fmt.Println("This node already assigned")
		return false
	}

	rootNode.right = rightNode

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

// isBalancedBinaryTree reports whether the tree under node is balanced, and
// returns its height.
func isBalancedBinaryTree(node *Node) (bool, int) {
	if node == nil {
		return true, 0
	}

	left, leftHeight := isBalancedBinaryTree(node.left)
	right, rightHeight := isBalancedBinaryTree(node.right)

	height := max(leftHeight, rightHeight) + 1

	if abs(leftHeight-rightHeight) > 1 {
		return false, height
	}

	return left && right, height
}

// abs returns the absolute value of a.
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// main builds a tree, prints it, and checks whether it is balanced.
func main() {
	root := createNode(1)
	node2 := createNode(2)
	node3 := createNode(3)
	node4 := createNode(4)
	node5 := createNode(5)
	node6 := createNode(6)

	insertLeft(root, node2)
	insertRight(root, node3)

	insertLeft(node2, node4)
	insertRight(node2, node5)

	insertLeft(node3, node5)
	insertLeft(node4, node6)

	fmt.Print("Preorder Traversal")
	preorderTraversal(root)

	fmt.Print("\nInorder Traversal")
	inorderTraversal(root)

	fmt.Print("\nPostorder Traversal")
	postorderTraversal(root)

	flag, _ := isBalancedBinaryTree(root)
	if flag {
		fmt.Println("\nThe tree is balanced")
	} else {
		fmt.Println("\nThe tree is not balanced")
	}
}
