// Binary tree: every node has at most two children, left and right.
//
// The top node is the root, and nodes with no children are leaves. This
// file builds a small tree by hand and walks it in the three standard
// orders. Each one visits every node; they differ only in when the node
// itself is printed:
//   - preorder:  node, left, right (copying a tree)
//   - inorder:   left, node, right (sorted order in a binary search tree)
//   - postorder: left, right, node (deleting a tree, children first)
//
// Cost: each traversal visits every node once, O(n). The stack goes as deep as
// the tree is tall.
//
// Run: go run ./06-binary-tree/01-binary-tree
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

// main builds a small tree and prints it in preorder, inorder and postorder.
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

	insertLeft(node3, node6)

	fmt.Print("Preorder Traversal")
	preorderTraversal(root)

	fmt.Print("\nInorder Traversal")
	inorderTraversal(root)

	fmt.Print("\nPostorder Traversal")
	postorderTraversal(root)
}
