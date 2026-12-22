// Depth-first search (DFS): go as deep as you can, then back up.
//
// Start at one vertex, mark it visited, then jump to its first unvisited
// neighbor and do the same from there. When a vertex has no unvisited
// neighbors left, step back and try the next one. The recursion does the
// "stepping back" for free. Marking vertices stops it from going in circles.
//
// Cost: O(vertices + edges), every vertex and edge is looked at once. The
// recursion can go as deep as the number of vertices.
//
// Real use:
//   - Finding a path through a maze, detecting cycles, topological sort
//     (ordering tasks that depend on each other).
//
// Run: go run ./08-graph/03-dfs
package main

import "fmt"

// Vertex is one entry in a neighbor list: a neighbor's number and the next
// entry.
type Vertex struct {
	data int
	next *Vertex
}

// Graph holds one neighbor list per vertex, and visited marks the vertices
// DFS has reached (1 = visited).
type Graph struct {
	visited  []int
	adjList  []*Vertex
	capacity int
}

// createGraph makes a graph with capacity vertices and no edges.
func createGraph(capacity int) *Graph {
	return &Graph{
		visited:  make([]int, capacity),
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

// addEdge joins src and dest in both directions. It returns false for
// vertices that don't exist.
func (g *Graph) addEdge(src, dest int) bool {

	if src < 0 || src >= g.capacity || dest < 0 || dest >= g.capacity {
		fmt.Printf("Sorry, edge between %d and %d is not allowed due to graph capacity issue! \n", src, dest)
		return false
	}

	// Add edge from src to dest
	destVertex := g.createVertex(dest)
	destVertex.next = g.adjList[src]
	g.adjList[src] = destVertex

	// Add edge from dest to src
	srcVertex := g.createVertex(src)
	srcVertex.next = g.adjList[dest]
	g.adjList[dest] = srcVertex

	return true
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

// dfs visits start, then recurses into each neighbor not visited yet,
// printing vertices in the order it reaches them.
func (g *Graph) dfs(start int) {
	g.visited[start] = 1

	fmt.Printf("\nVisited %d: %v", start, g.visited)

	current := g.adjList[start]
	for current != nil {
		connectedVertex := current.data
		if g.visited[connectedVertex] == 0 {
			g.dfs(connectedVertex)
		}

		current = current.next
	}
}

// main builds a small graph, prints it, and runs DFS from vertex 0.
func main() {
	g := createGraph(5)
	fmt.Print(g)

	g.addEdge(0, 3)
	g.addEdge(0, 2)
	g.addEdge(0, 1)
	g.addEdge(1, 2)
	g.addEdge(2, 4)

	g.printGraph()

	g.dfs(0)
}
