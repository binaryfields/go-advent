package main

import (
	"errors"
	"fmt"
)

// Queue is a generic First-In-First-Out (FIFO) data structure
type Queue[T any] struct {
	items []T
}

// NewQueue creates a new empty queue
func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{
		items: make([]T, 0),
	}
}

// Enqueue adds an element to the end of the queue
func (q *Queue[T]) Enqueue(value T) {
	q.items = append(q.items, value)
}

// Dequeue removes and returns the front element from the queue
// Returns an error if the queue is empty
func (q *Queue[T]) Dequeue() (T, error) {
	var zero T
	if len(q.items) == 0 {
		return zero, errors.New("queue is empty")
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item, nil
}

// Front returns the front element without removing it
// Returns an error if the queue is empty
func (q *Queue[T]) Front() (T, error) {
	var zero T
	if len(q.items) == 0 {
		return zero, errors.New("queue is empty")
	}

	item := q.items[0]

	return item, nil
}

// Size returns the number of elements in the queue
func (q *Queue[T]) Size() int {
	return len(q.items)
}

// IsEmpty returns true if the queue contains no elements
func (q *Queue[T]) IsEmpty() bool {
	return len(q.items) == 0
}

func main() {
	// Example 1: Unweighted graph for BFS
	unweightedGraph := [][]int{
		{1, 2},    // Vertex 0 has edges to vertices 1 and 2
		{0, 3, 4}, // Vertex 1 has edges to vertices 0, 3, and 4
		{0, 5},    // Vertex 2 has edges to vertices 0 and 5
		{1},       // Vertex 3 has an edge to vertex 1
		{1},       // Vertex 4 has an edge to vertex 1
		{2},       // Vertex 5 has an edge to vertex 2
	}

	// Test BFS
	distances, predecessors := BreadthFirstSearch(unweightedGraph, 0)
	fmt.Println("BFS Results:")
	fmt.Printf("Distances: %v\n", distances)
	fmt.Printf("Predecessors: %v\n", predecessors)
	fmt.Println()

	// Example 2: Weighted graph for Dijkstra
	weightedGraph := [][]int{
		{1, 2},    // Vertex 0 has edges to vertices 1 and 2
		{0, 3, 4}, // Vertex 1 has edges to vertices 0, 3, and 4
		{0, 5},    // Vertex 2 has edges to vertices 0 and 5
		{1},       // Vertex 3 has an edge to vertex 1
		{1},       // Vertex 4 has an edge to vertex 1
		{2},       // Vertex 5 has an edge to vertex 2
	}
	weights := [][]int{
		{5, 10},   // Edge from 0 to 1 has weight 5, edge from 0 to 2 has weight 10
		{5, 3, 2}, // Edge weights from vertex 1
		{10, 2},   // Edge weights from vertex 2
		{3},       // Edge weights from vertex 3
		{2},       // Edge weights from vertex 4
		{2},       // Edge weights from vertex 5
	}

	// Test Dijkstra
	dijkstraDistances, dijkstraPredecessors := Dijkstra(weightedGraph, weights, 0)
	fmt.Println("Dijkstra Results:")
	fmt.Printf("Distances: %v\n", dijkstraDistances)
	fmt.Printf("Predecessors: %v\n", dijkstraPredecessors)
	fmt.Println()

	// Example 3: Graph with negative weights for Bellman-Ford
	negativeWeightGraph := [][]int{
		{1, 2},
		{3},
		{1, 3},
		{4},
		{},
	}
	negativeWeights := [][]int{
		{6, 7},  // Edge weights from vertex 0
		{5},     // Edge weights from vertex 1
		{-2, 4}, // Edge weights from vertex 2 (note the negative weight)
		{2},     // Edge weights from vertex 3
		{},      // Edge weights from vertex 4
	}

	// Test Bellman-Ford
	bfDistances, hasPath, bfPredecessors := BellmanFord(negativeWeightGraph, negativeWeights, 0)
	fmt.Println("Bellman-Ford Results:")
	fmt.Printf("Distances: %v\n", bfDistances)
	fmt.Printf("Has Path: %v\n", hasPath)
	fmt.Printf("Predecessors: %v\n", bfPredecessors)
}

// BreadthFirstSearch implements BFS for unweighted graphs to find shortest paths
// from a source vertex to all other vertices.
// Returns:
// - distances: slice where distances[i] is the shortest distance from source to vertex i
// - predecessors: slice where predecessors[i] is the vertex that comes before i in the shortest path
func BreadthFirstSearch(graph [][]int, source int) ([]int, []int) {
	n := len(graph)
	distances := make([]int, n)
	predecessors := make([]int, n)

	for i := range n {
		distances[i] = 1000000000
		predecessors[i] = -1
	}

	visited := make(map[int]bool)
	queue := NewQueue[int]()

	distances[source] = 0
	visited[source] = true
	queue.Enqueue(source)

	for !queue.IsEmpty() {
		u, _ := queue.Dequeue()
		for _, v := range graph[u] {
			if visited[v] {
				continue
			}
			distances[v] = distances[u] + 1
			predecessors[v] = u
			visited[v] = true
			queue.Enqueue(v)
		}
	}

	return distances, predecessors
}

type Item struct {
	Node     int
	Priority int
}

type IntHeap []Item

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i].Priority < h[j].Priority } // Min-heap
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) {
	*h = append(*h, x.(Item))
}

func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// Dijkstra implements Dijkstra's algorithm for weighted graphs with non-negative weights
// to find shortest paths from a source vertex to all other vertices.
// Returns:
// - distances: slice where distances[i] is the shortest distance from source to vertex i
// - predecessors: slice where predecessors[i] is the vertex that comes before i in the shortest path
func Dijkstra(graph [][]int, weights [][]int, source int) ([]int, []int) {
	n := len(graph)
	distances := make([]int, n)
	predecessors := make([]int, n)

	for i := range n {
		distances[i] = 1000000000
		predecessors[i] = -1
	}

	visited := make(map[int]bool)
	queue := make(IntHeap, 0)

	distances[source] = 0
	visited[source] = true
	queue.Push(Item{Node: source, Priority: 0})

	for len(queue) > 0 {
		u := queue.Pop().(Item)
		for i, v := range graph[u.Node] {
			if visited[v] {
				continue
			}
			weight := weights[u.Node][i]
			newDistance := distances[u.Node] + weight
			if newDistance < distances[v] {
				distances[v] = newDistance
				predecessors[v] = u.Node
				visited[v] = true
				queue.Push(Item{Node: v, Priority: newDistance})
			}
		}

	}

	return distances, predecessors
}

// BellmanFord implements the Bellman-Ford algorithm for weighted graphs that may contain
// negative weight edges to find shortest paths from a source vertex to all other vertices.
// Returns:
// - distances: slice where distances[i] is the shortest distance from source to vertex i
// - hasPath: slice where hasPath[i] is true if there is a path from source to i without a negative cycle
// - predecessors: slice where predecessors[i] is the vertex that comes before i in the shortest path
func BellmanFord(graph [][]int, weights [][]int, source int) ([]int, []bool, []int) {
	n := len(graph)
	distances := make([]int, n)
	predecessors := make([]int, n)
	hasPath := make([]bool, n)

	const inf = 1000000000

	for i := range n {
		distances[i] = inf
		predecessors[i] = -1
		hasPath[i] = false
	}

	distances[source] = 0
	hasPath[source] = true

	for i := 0; i < n-1; i++ {
		for u, adjacent := range graph {
			if distances[u] == inf {
				continue
			}
			for j, v := range adjacent {
				newDistance := distances[u] + weights[u][j]
				if newDistance < distances[v] {
					distances[v] = newDistance
					predecessors[v] = u
					hasPath[v] = true
				}
			}
		}
	}

	visited := make([]bool, n)
	for u, adjacent := range graph {
		if distances[u] == inf {
			continue
		}
		for j, v := range adjacent {
			newDistance := distances[u] + weights[u][j]
			if newDistance < distances[v] {
				markReachableFromCycle(graph, u, distances, hasPath, visited)
			}
		}
	}

	return distances, hasPath, predecessors
}

func markReachableFromCycle(graph [][]int, start int, distances []int, hasPath []bool, visited []bool) {

	for i := range visited {
		visited[i] = false
	}

	queue := []int{start}
	visited[start] = true

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]

		distances[u] = 1000000000
		hasPath[u] = false

		for _, v := range graph[u] {
			if !visited[v] {
				visited[v] = true
				queue = append(queue, v)
			}
		}
	}
}
