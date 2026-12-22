// Head recursion: the recursive call comes first, the work comes after.
//
// Same function as 01-tail, with the two lines swapped: it calls itself with
// num-1 first, and prints num only when that call returns. The calls go all
// the way down to 0 first, then print on the way back up, so it prints 1 up
// to 10.
//
// Cost: O(n) time and O(n) stack.
//
// Real use:
//   - Doing work "on the way back", like printing a linked list in reverse.
//
// Run: go run ./05-recursion/02-head
package main

import "fmt"

// headRecursion recurses on num-1 first, then prints num on the way back.
func headRecursion(num int) {
	if num <= 0 {
		return
	}

	headRecursion(num - 1)

	fmt.Print("->", num)
}

// main prints 1 up to 10.
func main() {
	headRecursion(10)
}
