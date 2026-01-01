package main

import (
	"errors"
	"fmt"
	"sync"
)

type Graph map[int][]int
type BfsResult struct {
	StartNode int
	Order     []int
}

type Queue struct {
	items []int
}

func NewQueue() *Queue {
	return &Queue{
		items: []int{},
	}
}

func (q *Queue) Push(item int) {
	q.items = append(q.items, item)
}

func (q *Queue) Pop() (int, error) {
	if len(q.items) == 0 {
		return 0, errors.New("queue is empty")
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, nil
}

func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

func (q *Queue) Length() int {
	return len(q.items)
}

func bfs(graph Graph, start int) []int {
	order := []int{}
	visited := make(map[int]bool)
	queue := NewQueue()
	queue.Push(start)

	for !queue.IsEmpty() {
		current, _ := queue.Pop()
		if _, found := visited[current]; found {
			continue
		}
		order = append(order, current)
		visited[current] = true
		for _, node := range graph[current] {
			if _, found := visited[node]; !found {
				queue.Push(node)
			}
		}
	}
	return order
}

func bfsWorkerPool(graph Graph, queries []int, numWorkers int) <-chan BfsResult {
	var wg sync.WaitGroup

	jobs := make(chan int, len(queries))
	results := make(chan BfsResult, len(queries))

	// Start workers
	for range numWorkers {
		wg.Add(1)
		go func(graph Graph) {
			defer wg.Done()
			for start := range jobs {
				order := bfs(graph, start)
				results <- BfsResult{StartNode: start, Order: order}
			}
		}(graph)
	}

	// Send jobs
	for _, query := range queries {
		jobs <- query
	}
	close(jobs)

	// Wait when all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

// ConcurrentBFSQueries concurrently processes BFS queries on the provided graph.
// - graph: adjacency list, e.g., graph[u] = []int{v1, v2, ...}
// - queries: a list of starting nodes for BFS.
// - numWorkers: how many goroutines can process BFS queries simultaneously.
//
// Return a map from the query (starting node) to the BFS order as a slice of nodes.
// YOU MUST use concurrency (goroutines + channels) to pass the performance tests.
func ConcurrentBFSQueries(graph map[int][]int, queries []int, numWorkers int) map[int][]int {
	results := make(map[int][]int)

	for result := range bfsWorkerPool(graph, queries, numWorkers) {
		results[result.StartNode] = result.Order
	}

	return results
}

func main() {
	graph := map[int][]int{
		0: {1, 2},
		1: {2, 3},
		2: {3},
		3: {4},
		4: {},
	}
	queries := []int{0, 1, 2}

	results := ConcurrentBFSQueries(graph, queries, 2)
	for _, result := range results {
		fmt.Printf("result[%d] = %v\n", result[0], result)
	}
	for _, query := range queries {
		result := bfs(graph, query)
		fmt.Printf("result[%d] = %v\n", query, result)
	}
}

// visited
// adjacent
// job:node
// wg
