// Graph as adjacency lists: each vertex keeps a list of its neighbors.
//
// Instead of an n x n grid (01-adjacency-matrix), every vertex has a linked
// list of the vertices it is joined to. The graph is undirected, so adding
// an edge puts each vertex in the other's list.
//
// Cost:
//   - add an edge: O(1), it goes to the front of both lists
//   - remove or check an edge: O(degree), you walk the list
//   - list a vertex's neighbors: O(degree)
//   - memory: O(vertices + edges)
//
// Real use:
//   - Most real graphs (roads, social networks, links) have few edges per
//     vertex, so lists use far less memory than a matrix. In Go you'd often
//     write it as [][]int or map[int][]int.
//
// Run: go run ./08-graph/02-adjacency-list
package main

import "fmt"

// Vertex is one entry in a neighbor list: a neighbor's number and the next
// entry.
type Vertex struct {
	data int
	next *Vertex
}

// Graph holds one neighbor list per vertex. capacity is the number of
// vertices, numbered 0 to capacity-1.
type Graph struct {
	adjList  []*Vertex
	capacity int
}

// createGraph makes a graph with capacity vertices and no edges.
func createGraph(capacity int) *Graph {
	return &Graph{
		adjList:  make([]*Vertex, capacity),
		capacity: capacity,
	}
}

// createVertex makes a list entry for vertex v.
func (g *Graph) createVertex(v int) *Vertex {
	return &Vertex{
		data: v,
		next: nil,
	}
}

// addEdge joins v1 and v2 in both directions. It returns false for vertices
// that don't exist.
func (g *Graph) addEdge(v1 int, v2 int) bool {
	if v1 < 0 || v1 >= g.capacity || v2 < 0 || v2 >= g.capacity {
		fmt.Printf("Sorry, edge between %d and %d is not allowed due to graph capacity issue! \n", v1, v2)
		return false
	}

	// Add edge from v1 to v2
	vertex2 := g.createVertex(v2)
	vertex2.next = g.adjList[v1]
	g.adjList[v1] = vertex2

	// Add edge from v2 to v1
	vertex1 := g.createVertex(v1)
	vertex1.next = g.adjList[v2]
	g.adjList[v2] = vertex1

	return true
}

// removeEdge removes the edge between v1 and v2 from both lists. It returns
// false for vertices that don't exist or have no edges.
func (g *Graph) removeEdge(v1 int, v2 int) bool {
	if v1 < 0 || v1 >= g.capacity || g.adjList[v1] == nil || v2 < 0 || v2 >= g.capacity || g.adjList[v2] == nil {
		fmt.Printf("Sorry, no edge found between %d and %d! \n", v1, v2)

		return false
	}

	g.removeDirectedEdge(v1, v2)
	g.removeDirectedEdge(v2, v1)

	return true
}

// removeDirectedEdge removes v2 from v1's list.
func (g *Graph) removeDirectedEdge(v1 int, v2 int) {
	if g.adjList[v1].data == v2 {
		g.adjList[v1] = g.adjList[v1].next
	} else {
		current := g.adjList[v1]
		for current.next != nil {
			if current.next.data == v2 {
				current.next = current.next.next
				break
			}
			current = current.next
		}
	}
}

// printGraph prints each vertex with its list of neighbors.
func (g *Graph) printGraph() {
	for v := 0; v < g.capacity; v++ {
		fmt.Printf("\n Vertex %d: ", v)
		temp := g.adjList[v]
		for temp != nil {
			fmt.Printf("%d -> ", temp.data)
			temp = temp.next
		}
		fmt.Printf("\n")
	}
}

// main joins a few vertices, prints the lists, removes an edge, and prints
// them again.
func main() {
	graph := createGraph(4)
	graph.addEdge(0, 1)
	graph.addEdge(0, 2)
	graph.addEdge(0, 3)
	graph.addEdge(1, 2)

	graph.printGraph()

	fmt.Println("\nRemoving edge (0, 1)")
	graph.removeEdge(0, 1)

	graph.printGraph()
}
