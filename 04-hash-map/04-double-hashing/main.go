// Hash map with double hashing: a second hash picks the jump size.
//
// Same as 02-linear-probing, but each key gets its own jump size from a
// second hash function. Two keys that land in the same slot usually jump
// by different amounts, so they don't follow each other.
//
// The jump size is always odd. With a power-of-2 table, an odd jump visits
// every slot before repeating. An even jump could skip slots and loop
// forever.
//
// Cost: Put, Get and Remove are O(1) on average. They get slower as the
// table fills up, which is why it grows at 75%.
//
// Run: go run ./04-hash-map/04-double-hashing
package main

import "fmt"

// Entry is one key-value pair. An empty key means the slot is free, and the
// key "DELETED" marks a removed entry (a tombstone).
type Entry struct {
	key   string
	value int
}

// HashMap keeps every entry in one slice of slots. capacity is always a power
// of 2, so "& (capacity-1)" works as a fast "% capacity". deleted counts the
// tombstones.
type HashMap struct {
	buckets   []Entry
	capacity  int
	size      int
	deleted   int
	loadLimit float64
}

// NewHashMap makes an empty map with 16 slots. It doubles when it is 75% full.
func NewHashMap() *HashMap {
	return &HashMap{
		buckets:   make([]Entry, 16),
		capacity:  16,
		loadLimit: 0.75,
	}
}

// hashFunction1 picks the first slot for key (hash*31 mix, then & mask).
func (hm *HashMap) hashFunction1(key string) int {
	hash := 0
	for i := 0; i < len(key); i++ {
		hash = (hash<<5 - hash) + int(key[i])
	}
	return hash & (hm.capacity - 1)
}

// hashFunction2 picks the jump size for key, using a different mix
// (hash*127). The result is always odd.
func (hm *HashMap) hashFunction2(key string) int {
	hash := 0
	for i := 0; i < len(key); i++ {
		hash = (hash<<7 - hash) + int(key[i])
	}
	return (hash & (hm.capacity - 1)) | 1 // always odd, so with a power-of-2 size every slot gets visited
}

// rehash doubles the number of slots and puts every live entry in again.
// Tombstones are dropped, so they stop slowing down lookups.
func (hm *HashMap) rehash() {
	hm.capacity *= 2
	newBuckets := make([]Entry, hm.capacity)
	hm.deleted = 0

	for i := 0; i < len(hm.buckets); i++ {
		if hm.buckets[i].key != "" && hm.buckets[i].key != "DELETED" { // skip empty and deleted slots
			hm.insertEntry(newBuckets, hm.buckets[i])
		}
	}

	hm.buckets = newBuckets
}

// insertEntry starts at the key's slot and jumps by the key's own step until
// it finds the key (and updates it) or a free slot. It returns true if it
// added a new entry.
func (hm *HashMap) insertEntry(buckets []Entry, entry Entry) bool {
	index := hm.hashFunction1(entry.key)
	step := hm.hashFunction2(entry.key)

	for buckets[index].key != "" {
		if buckets[index].key == entry.key {
			buckets[index].value = entry.value // the key is already here, so only update it
			return false
		}
		index = (index + step) & (hm.capacity - 1) // Double hashing to find the next available slot
	}
	buckets[index] = entry

	return true
}

// Put stores value under key, or updates it if the key is already there. It
// grows the table first if the slots (live and deleted) are 75% used.
func (hm *HashMap) Put(key string, value int) {
	loadFactor := float64(hm.size+hm.deleted) / float64(hm.capacity) // deleted slots still block probing

	if loadFactor >= hm.loadLimit {
		hm.rehash()
	}

	entry := Entry{
		key:   key,
		value: value,
	}

	if hm.insertEntry(hm.buckets, entry) {
		hm.size++
	}
}

// Get follows the same jumps as insertEntry. It stops at the key, or at an
// empty slot, which means the key isn't there.
func (hm *HashMap) Get(key string) (int, bool) {
	index := hm.hashFunction1(key)
	step := hm.hashFunction2(key)

	for hm.buckets[index].key != "" {
		if hm.buckets[index].key == key {
			return hm.buckets[index].value, true
		}
		index = (index + step) & (hm.capacity - 1) // Double hashing to find the next slot
	}
	return 0, false
}

// Remove marks the key's slot as "DELETED" and returns true, or returns false
// if the key isn't found. The slot isn't emptied, because an empty slot would
// end the search for keys that were probed past it.
func (hm *HashMap) Remove(key string) bool {
	index := hm.hashFunction1(key)
	step := hm.hashFunction2(key)

	for hm.buckets[index].key != "" {
		if hm.buckets[index].key == key {
			// Mark the entry as deleted instead of clearing it
			hm.buckets[index].key = "DELETED"
			hm.deleted++
			hm.size--
			return true
		}
		index = (index + step) & (hm.capacity - 1) // Double hashing to find the next slot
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
