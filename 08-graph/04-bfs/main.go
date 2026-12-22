// Breadth-first search (BFS): visit the graph in rings, nearest first.
//
// Start at one vertex, then visit all its neighbors, then all their
// neighbors, and so on. A queue keeps the order: take a vertex from the
// front, add its unvisited neighbors to the back. Vertices are marked when
// they join the queue, so none is added twice.
//
// Because it goes ring by ring, BFS reaches every vertex by the fewest
// edges, which DFS (03-dfs) doesn't.
//
// Cost: O(vertices + edges). The queue can hold O(vertices) items.
//
// Real use:
//   - Shortest path when every edge costs the same: fewest hops in a
//     network, "degrees of separation", the nearest exit in a grid.
//
// Run: go run ./08-graph/04-bfs
package main

import "fmt"

// Vertex is one entry in a neighbor list: a neighbor's number and the next
// entry.
type Vertex struct {
	data int
	next *Vertex
}

// Graph holds one neighbor list per vertex, and visited marks the vertices
// BFS has queued (1 = visited).
type Graph struct {
	capacity int
	visited  []int
	adjList  []*Vertex
}

// Queue is a simple slice queue for BFS (see 02-queue).
type Queue struct {
	items []int
}

// createVertex makes a list entry for vertex v.
func createVertex(v int) *Vertex {
	return &Vertex{
		data: v,
		next: nil,
	}
}

// createGraph makes a graph with capacity vertices and no edges.
func createGraph(capacity int) *Graph {
	return &Graph{
		visited:  make([]int, capacity),
		adjList:  make([]*Vertex, capacity),
		capacity: capacity,
	}
}

// addEdge joins src and dest in both directions.
func (g *Graph) addEdge(src, dest int) {
	// Add edge from src to dest
	destVertex := createVertex(dest)
	destVertex.next = g.adjList[src]
	g.adjList[src] = destVertex

	// Add edge from dest to src
	srcVertex := createVertex(src)
	srcVertex.next = g.adjList[dest]
	g.adjList[dest] = srcVertex
}

// printGraph prints each vertex with its list of neighbors.
func (g *Graph) printGraph() {
	for v := 0; v < g.capacity; v++ {
		current := g.adjList[v]
		fmt.Printf("\nVertex %d: ", v)
		for current != nil {
			fmt.Printf("%d -> ", current.data)
			current = current.next
		}
	}

	fmt.Println()
}

// enqueue adds item at the back of the queue.
func (q *Queue) enqueue(item int) bool {
	q.items = append(q.items, item)

	fmt.Printf("\n%d is enqueued, Queue: %d", item, q.items)

	return true
}

// dequeue removes the front item. It returns false if the queue is empty.
func (q *Queue) dequeue() (int, bool) {
	item := 0
	if q.isQueueEmpty() {
		fmt.Println("\nSorry, the queue is empty!")

		return item, false
	}

	item, q.items = q.items[0], q.items[1:]

	fmt.Printf("\n%d is dequeued, Queue: %d", item, q.items)

	return item, true
}

// isQueueEmpty reports whether the queue has no items.
func (q *Queue) isQueueEmpty() bool {
	return len(q.items) == 0
}

// bfs visits the graph from start ring by ring, printing vertices in the
// order it reaches them.
func (g *Graph) bfs(start int) {
	var q Queue
	q.enqueue(start)
	g.visited[start] = 1

	for !q.isQueueEmpty() {
		vertex, _ := q.dequeue()
		fmt.Printf("\nVisited %d: ", vertex)
		fmt.Println(g.visited)

		current := g.adjList[vertex]
		for current != nil {
			connectedVertex := current.data
			if g.visited[connectedVertex] == 0 {
				q.enqueue(connectedVertex)
				g.visited[connectedVertex] = 1
			}
			current = current.next
		}
	}
}

// main builds a small graph, prints it, and runs BFS from vertex 0.
func main() {
	g := createGraph(5)
	fmt.Print(g)

	g.addEdge(0, 3)
	g.addEdge(0, 2)
	g.addEdge(0, 1)
	g.addEdge(1, 2)
	g.addEdge(2, 4)

	g.printGraph()

	g.bfs(0)
}
