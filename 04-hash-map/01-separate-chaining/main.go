// Hash map with separate chaining: each slot holds a linked list.
//
// A hash map turns a key into a slot number with a hash function, so it can
// find the key without looking at every entry. Two keys can land in the
// same slot (a collision). Here every slot holds a doubly linked list of
// the entries that landed there, and new entries go to the front.
//
// The table never grows, so with many keys the lists get long and lookups
// slow down. Real maps grow the table to keep the lists short.
//
// Cost: Put, Get and Remove are O(1) on average, O(n) if every key lands in
// the same slot.
//
// Real use:
//   - Java's HashMap works this way. Go's built-in map also uses buckets,
//     see 05-builtin-map.
//
// Run: go run ./04-hash-map/01-separate-chaining
package main

import "fmt"

// Entry is one key-value pair, linked to the other entries in the same slot.
type Entry struct {
	key   string
	value int
	next  *Entry
	prev  *Entry
}

// HashMap has a fixed number of slots (buckets). Each slot is the head of a
// linked list. size is the number of entries.
type HashMap struct {
	buckets []*Entry
	size    int
}

// NewHashMap makes an empty map with 16 slots.
func NewHashMap() *HashMap {
	return &HashMap{
		buckets: make([]*Entry, 16),
		size:    0,
	}
}

// hashFunction turns key into a slot number. hash<<5 - hash is hash*31, the
// same mix Java uses for strings.
func (hm *HashMap) hashFunction(key string) int {
	hash := 0
	for i := 0; i < len(key); i++ {
		hash = (hash<<5 - hash) + int(key[i])
	}

	if hash < 0 {
		hash = -hash // long keys can overflow int and turn negative
	}

	return hash % len(hm.buckets)
}

// Put stores value under key. If the key is already there it only updates
// the value, otherwise it adds a new entry at the front of the slot's list.
func (hm *HashMap) Put(key string, value int) {
	hash := hm.hashFunction(key)

	// If the key is already here, only update its value
	for current := hm.buckets[hash]; current != nil; current = current.next {
		if current.key == key {
			current.value = value
			return
		}
	}

	newEntry := &Entry{
		key:   key,
		value: value,
	}

	if hm.buckets[hash] == nil {
		hm.buckets[hash] = newEntry
	} else {
		// Insert at the beginning of the doubly linked list
		newEntry.next = hm.buckets[hash]
		hm.buckets[hash].prev = newEntry
		hm.buckets[hash] = newEntry
	}
	hm.size++
}

// Get walks the key's slot list and returns the value. It returns false if
// the key isn't found.
func (hm *HashMap) Get(key string) (int, bool) {
	hash := hm.hashFunction(key)
	current := hm.buckets[hash]
	for current != nil {
		if current.key == key {
			return current.value, true
		}
		current = current.next
	}
	return 0, false
}

// Remove unlinks the key's entry from its slot list. It returns false if
// the key isn't found.
func (hm *HashMap) Remove(key string) bool {
	hash := hm.hashFunction(key)
	current := hm.buckets[hash]
	for current != nil {
		if current.key == key {
			// Remove the key-value pair
			if current.prev == nil {
				// First node in the list
				hm.buckets[hash] = current.next
			} else {
				current.prev.next = current.next
			}
			if current.next != nil {
				current.next.prev = current.prev
			}
			hm.size--
			return true
		}
		current = current.next
	}
	return false
}

// ContainsKey reports whether key is in the map.
func (hm *HashMap) ContainsKey(key string) bool {
	_, exists := hm.Get(key)
	return exists
}

// main adds three keys, reads one, removes one, and checks which keys are
// still there.
func main() {
	hm := NewHashMap()

	hm.Put("apple", 5)
	hm.Put("banana", 2)
	hm.Put("orange", 8)

	val, exists := hm.Get("apple")
	if exists {
		fmt.Println("Value for 'apple':", val)
	}

	hm.Remove("banana")

	fmt.Println("Contains 'banana':", hm.ContainsKey("banana"))
	fmt.Println("Contains 'orange':", hm.ContainsKey("orange"))
	fmt.Println("Size of the hash map:", hm.size)
}
