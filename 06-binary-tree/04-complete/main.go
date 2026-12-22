// Complete binary tree: every level is full except maybe the last, which is
// filled from the left.
//
// This is the shape a heap uses (07-heap). Because there are no gaps, the
// tree fits in an array: the children of index i are at 2i+1 and 2i+2.
//
// The check uses that idea. Number the nodes as if they were in an array.
// In a complete tree of n nodes, every index is below n. A gap pushes some
// node's index to n or higher.
//
// Cost: each traversal visits every node once, O(n). The stack goes as deep as
// the tree is tall. The check is O(n) too.
//
// Run: go run ./06-binary-tree/04-complete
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

// totalNodes counts the nodes in the tree.
func totalNodes(root *Node) int {
	if root == nil {
		return 0
	}

	return 1 + totalNodes(root.left) + totalNodes(root.right)
}

// isCompleteBinaryTree reports whether the tree is complete.
func isCompleteBinaryTree(root *Node) bool {
	if root == nil {
		return true
	}

	totalNodes := totalNodes(root)
	fmt.Println("\nNode Count: ", totalNodes)

	return checkComplete(root, totalNodes, 0)
}

// checkComplete gives root the array index index, and its children 2*index+1
// and 2*index+2. It fails if any index reaches totalNodes.
func checkComplete(root *Node, totalNodes, index int) bool {
	// Check if the tree is complete
	if root == nil {
		return true
	}

	if index >= totalNodes {
		return false
	}

	return checkComplete(root.left, totalNodes, 2*index+1) && checkComplete(root.right, totalNodes, 2*index+2)
}

// main builds a complete tree, prints it, and checks that it is complete.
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

	fmt.Print("Preorder Traversal")
	preorderTraversal(root)

	fmt.Print("\nInorder Traversal")
	inorderTraversal(root)

	fmt.Print("\nPostorder Traversal")
	postorderTraversal(root)

	if isCompleteBinaryTree(root) {
		fmt.Println("\nThe tree is a complete binary tree.")
	} else {
		fmt.Println("\nThe tree is not a complete binary tree.")
	}
}
