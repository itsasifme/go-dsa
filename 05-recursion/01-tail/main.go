// Tail recursion: the recursive call is the last thing the function does.
//
// A recursive function calls itself on a smaller input until it hits a base
// case that stops it. Here the function prints num first, then calls itself
// with num-1. Nothing is left to do after the call returns, so it prints
// 10 down to 1.
//
// Note: Go does not optimize tail calls. Each call still adds a stack frame,
// so very deep recursion can run out of stack. A plain loop does the same
// job with no frames.
//
// Cost: O(n) time and O(n) stack.
//
// Run: go run ./05-recursion/01-tail
package main

import "fmt"

// tailRecursion prints num, then recurses on num-1. It stops at 0.
func tailRecursion(num int) {
	if num <= 0 {
		return
	}

	fmt.Print("->", num)

	tailRecursion(num - 1)
}

// main prints 10 down to 1.
func main() {
	tailRecursion(10)
}
