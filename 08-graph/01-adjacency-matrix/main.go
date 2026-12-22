// Graph as an adjacency matrix: a grid of 0s and 1s.
//
// A graph is a set of points (vertices) joined by lines (edges). With n
// vertices, the matrix is n x n, and matrix[a][b] is 1 when a and b are
// joined. The graph here is undirected, so every edge sets both [a][b] and
// [b][a], and the matrix is symmetric.
//
// Cost:
//   - check, add or remove an edge: O(1)
//   - list a vertex's neighbors: O(n), you scan its whole row
//   - memory: O(n^2), even when there are few edges
//
// Real use:
//   - Small or dense graphs, where most pairs are joined.
//
// Run: go run ./08-graph/01-adjacency-matrix
package main

import "fmt"

// Graph holds the matrix. capacity is the number of vertices, numbered 0 to
// capacity-1.
type Graph struct {
	adjMatrix [][]int
	capacity  int
}

// createGraph makes a graph with capacity vertices and no edges.
func createGraph(capacity int) *Graph {
	adjMatrix := make([][]int, capacity)
	for i := 0; i < capacity; i++ {
		adjMatrix[i] = make([]int, capacity)
	}

	return &Graph{
		adjMatrix: adjMatrix,
		capacity:  capacity,
	}
}

// addEdge joins v1 and v2 in both directions. It refuses vertices that don't
// exist.
func (g *Graph) addEdge(v1, v2 int) {
	if v1 >= g.capacity || v2 >= g.capacity {
		fmt.Printf("Vertex %d and %d combination not allowed due to graph capacity issue\n", v1, v2)
		return
	}

	g.adjMatrix[v1][v2] = 1
	g.adjMatrix[v2][v1] = 1
}

// removeEdge removes the edge between v1 and v2, if there is one.
func (g *Graph) removeEdge(v1, v2 int) {
	if v1 >= g.capacity || v2 >= g.capacity || g.adjMatrix[v1][v2] == 0 {
		fmt.Printf("No edge between %d and %d\n", v1, v2)
		return
	}

	g.adjMatrix[v1][v2] = 0
	g.adjMatrix[v2][v1] = 0
}

// printMatrix prints the matrix row by row.
func (g *Graph) printMatrix() {
	for _, row := range g.adjMatrix {
		for _, val := range row {
			fmt.Printf("%4d", val)
		}
		fmt.Println()
	}
}

// main joins a few vertices, tries one that doesn't exist, removes an edge,
// and prints the matrix.
func main() {
	g := createGraph(5)
	g.addEdge(0, 1)
	g.addEdge(0, 2)
	g.addEdge(1, 2)
	g.addEdge(2, 0)
	g.addEdge(2, 3)
	g.addEdge(5, 4)

	g.removeEdge(5, 4)

	g.printMatrix()
}
