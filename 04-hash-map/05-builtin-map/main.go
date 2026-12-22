// Go's built-in map: what you use in real code.
//
// map[K]V is a hash map built into the language. It grows by itself, and
// you add with m[k] = v, read with v, ok := m[k], and remove with delete.
//
// Notes:
//   - Looping over a map gives the keys in random order, on purpose. Run
//     this twice and the order changes. Sort the keys if you need an order.
//   - A nil map can be read but not written. Make it with make or a literal.
//   - Maps are not safe for writes from several goroutines. Use a mutex or
//     sync.Map.
//
// Cost: add, read and delete are O(1) on average.
//
// Run: go run ./04-hash-map/05-builtin-map
package main

import "fmt"

// main makes a map, adds and removes a key, and loops over the rest.
func main() {
	// create a map
	personAge := map[string]int{"Hermione": 21, "Harry": 20, "John": 25}
	fmt.Println("Initial Map: ", personAge)

	// add element with the key Robin
	personAge["Robin"] = 18

	// remove element of map with key John
	delete(personAge, "John")

	fmt.Println("Updated Map: ", personAge)

	// for-range loop to iterate through each key-value of map
	for name, age := range personAge {
		fmt.Printf("%s is %d years old\n", name, age)
	}
}
