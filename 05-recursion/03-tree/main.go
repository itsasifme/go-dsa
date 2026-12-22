// Tree recursion: the function calls itself more than once.
//
// treeRecursion(n) prints n, then calls itself twice with n-1. Each call
// makes two more, so the calls form a tree. For n = 3 it prints
// "3 2 1 1 2 1 1". See tree-recursion.jpg for the drawing.
//
// Cost: O(2^n) time, because the number of calls doubles at every level.
// O(n) stack, because only one branch is active at a time.
//
// Real use:
//   - Walking a binary tree (06-binary-tree), merge sort and quick sort.
//   - Naive Fibonacci works like this, which is why it's so slow.
//
// Run: go run ./05-recursion/03-tree
package main

import "fmt"

// treeRecursion prints n, then calls itself twice with n-1.
func treeRecursion(n int) {
	// fmt.Printf("%d ", n)

	if n > 0 {
		fmt.Printf("%d ", n)

		// Calling once
		treeRecursion(n - 1)

		// Calling twice
		treeRecursion(n - 1)
	}
}

// main runs the tree for n = 3.
func main() {
	treeRecursion(3)
}
