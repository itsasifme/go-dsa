<div align="center">

# go-dsa

Data structures and algorithms in Go, with runnable examples for linked lists, trees and sorting.

[![Tests](https://github.com/itsasifme/go-dsa/actions/workflows/tests.yml/badge.svg)](https://github.com/itsasifme/go-dsa/actions/workflows/tests.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)

</div>

---

Each example is a small `main` program in its own folder, so you can run it on its own. The comment at the top of each file explains the idea, its cost in Big-O and where it is used in real code. Some topics also have a `notes.txt` with short notes.

## Topics

| Topic | Folder | Examples |
|---|---|---|
| Stack | [`01-stack`](01-stack) | Fixed-size stack, slice stack, slice with a length counter |
| Queue | [`02-queue`](02-queue) | Simple queue, circular queue (ring buffer) and slice queues |
| Linked list | [`03-linked-list`](03-linked-list) | Singly, doubly (with and without tail) and circular |
| Hash map | [`04-hash-map`](04-hash-map) | Separate chaining, linear probing, quadratic probing, double hashing, Go's built-in map |
| Recursion | [`05-recursion`](05-recursion) | Tail, head and tree recursion |
| Binary tree | [`06-binary-tree`](06-binary-tree) | Full, perfect, complete and balanced trees, binary search tree |
| Heap | [`07-heap`](07-heap) | Min heap and max heap |
| Graph | [`08-graph`](08-graph) | Adjacency matrix, adjacency list, DFS and BFS |
| Searching | [`09-searching`](09-searching) | Linear search and binary search |
| Sorting | [`10-sorting`](10-sorting) | Selection, bubble, insertion, merge, quick and heap sort |

## Run an example

You need Go 1.26 or later.

```bash
git clone https://github.com/itsasifme/go-dsa.git
cd go-dsa
go run ./10-sorting/04-merge
```

To check everything at once:

```bash
go vet ./...
```
