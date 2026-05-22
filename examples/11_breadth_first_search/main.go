/*
Breadth-First Search (BFS)
===========================
BFS explores LEVEL BY LEVEL — all neighbours of a node before going deeper.
It uses a QUEUE (FIFO) to track which node to visit next.

BFS on a tree:
  Tree:
             A      Level 0
           /   \
          B     C   Level 1
         / \
        D   E       Level 2

  BFS order: A → B → C → D → E
             └── visits all of level 1 before level 2 ───┘

BFS on a graph:
  Graph:
    1 ── 2 ── 4
    │    │
    3    5

  BFS from 1:
    Queue: [1]        → visit 1, enqueue neighbours: 2, 3
    Queue: [2, 3]     → visit 2, enqueue new neighbours: 4, 5
    Queue: [3, 4, 5]  → visit 3 (no new neighbours)
    Queue: [4, 5]     → visit 4, 5
    Result: 1 → 2 → 3 → 4 → 5

BFS finds the SHORTEST PATH in an unweighted graph.

| Metric  | Value            |
|---------|------------------|
| Tree    | O(n)             |
| Graph   | O(V + E)         |
| DS used | Queue            |

Run this file:  go run examples/11_breadth_first_search/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Binary Tree BFS (level-order traversal)
// ---------------------------------------------------------------------------

type TreeNode struct {
	value int
	left  *TreeNode
	right *TreeNode
}

// LevelOrder returns all values layer by layer (BFS order).
func LevelOrder(root *TreeNode) []int {
	if root == nil {
		return nil
	}
	var result []int
	queue := []*TreeNode{root} // start with the root in the queue

	for len(queue) > 0 {
		// Dequeue the front node
		node := queue[0]
		queue = queue[1:]

		result = append(result, node.value)

		// Enqueue children (left before right → left-to-right level order)
		if node.left != nil {
			queue = append(queue, node.left)
		}
		if node.right != nil {
			queue = append(queue, node.right)
		}
	}
	return result
}

// LevelOrderLayers returns each level as its own slice — useful for seeing
// the layer structure explicitly.
func LevelOrderLayers(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}
	var layers [][]int
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		// Process every node that is currently in the queue (one whole level)
		levelSize := len(queue)
		var layer []int

		for range levelSize {
			node := queue[0]
			queue = queue[1:]
			layer = append(layer, node.value)

			if node.left != nil {
				queue = append(queue, node.left)
			}
			if node.right != nil {
				queue = append(queue, node.right)
			}
		}
		layers = append(layers, layer)
	}
	return layers
}

// ---------------------------------------------------------------------------
// Graph BFS
// ---------------------------------------------------------------------------

type Graph struct {
	adj map[string][]string
}

func NewGraph() *Graph {
	return &Graph{adj: map[string][]string{}}
}

func (g *Graph) AddEdge(u, v string) {
	g.adj[u] = append(g.adj[u], v)
	g.adj[v] = append(g.adj[v], u)
}

// BFS performs a breadth-first search starting from start.
// Returns vertices in visit order.
func (g *Graph) BFS(start string) []string {
	visited := map[string]bool{start: true}
	var result []string

	queue := []string{start}

	for len(queue) > 0 {
		// Dequeue the front vertex
		vertex := queue[0]
		queue = queue[1:]

		result = append(result, vertex)

		// Enqueue all unvisited neighbours
		for _, neighbour := range g.adj[vertex] {
			if !visited[neighbour] {
				visited[neighbour] = true
				queue = append(queue, neighbour)
			}
		}
	}
	return result
}

// ShortestPath returns the shortest path from start to end (unweighted graph).
// Returns nil if no path exists.
func (g *Graph) ShortestPath(start, end string) []string {
	if start == end {
		return []string{start}
	}

	visited := map[string]bool{start: true}
	// Store each vertex's predecessor so we can reconstruct the path
	prev := map[string]string{}
	queue := []string{start}

	for len(queue) > 0 {
		vertex := queue[0]
		queue = queue[1:]

		for _, neighbour := range g.adj[vertex] {
			if !visited[neighbour] {
				visited[neighbour] = true
				prev[neighbour] = vertex
				if neighbour == end {
					// Reconstruct path from end to start, then reverse
					path := []string{end}
					for cur := end; cur != start; cur = prev[cur] {
						path = append([]string{prev[cur]}, path...)
					}
					return path
				}
				queue = append(queue, neighbour)
			}
		}
	}
	return nil // no path found
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func check(label string, got, expected any) {
	eq := fmt.Sprintf("%v", got) == fmt.Sprintf("%v", expected)
	if eq {
		fmt.Printf("  [PASS] %s\n", label)
	} else {
		fmt.Printf("  [FAIL] %s\n", label)
		fmt.Printf("         expected: %v\n", expected)
		fmt.Printf("         got:      %v\n", got)
	}
}

func sliceEqInt(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func checkSliceInt(label string, got, expected []int) {
	if sliceEqInt(got, expected) {
		fmt.Printf("  [PASS] %s\n", label)
	} else {
		fmt.Printf("  [FAIL] %s\n", label)
		fmt.Printf("         expected: %v\n", expected)
		fmt.Printf("         got:      %v\n", got)
	}
}

func sliceEqStr(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func checkSliceStr(label string, got, expected []string) {
	if sliceEqStr(got, expected) {
		fmt.Printf("  [PASS] %s\n", label)
	} else {
		fmt.Printf("  [FAIL] %s\n", label)
		fmt.Printf("         expected: %v\n", expected)
		fmt.Printf("         got:      %v\n", got)
	}
}

func main() {
	fmt.Println("============================================================")
	fmt.Println("BREADTH-FIRST SEARCH — TESTS")
	fmt.Println("============================================================")

	// --- Tree BFS ---
	fmt.Println("\n--- Tree BFS (level-order) ---")
	//       1
	//     /   \
	//    2     3
	//   / \
	//  4   5
	root := &TreeNode{
		value: 1,
		left: &TreeNode{
			value: 2,
			left:  &TreeNode{value: 4},
			right: &TreeNode{value: 5},
		},
		right: &TreeNode{value: 3},
	}

	checkSliceInt("level-order: [1,2,3,4,5]", LevelOrder(root), []int{1, 2, 3, 4, 5})
	check("nil tree: nil result", LevelOrder(nil) == nil, true)

	single := &TreeNode{value: 42}
	checkSliceInt("single node level-order: [42]", LevelOrder(single), []int{42})

	// --- Layer-by-layer ---
	fmt.Println("\n--- Level-order layers ---")
	layers := LevelOrderLayers(root)
	check("number of layers = 3", len(layers), 3)
	checkSliceInt("layer 0 = [1]", layers[0], []int{1})
	checkSliceInt("layer 1 = [2,3]", layers[1], []int{2, 3})
	checkSliceInt("layer 2 = [4,5]", layers[2], []int{4, 5})

	// --- Graph BFS ---
	fmt.Println("\n--- Graph BFS ---")
	//  A ── B ── D
	//  │    │
	//  C    E
	g := NewGraph()
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	g.AddEdge("B", "D")
	g.AddEdge("B", "E")

	result := g.BFS("A")
	checkSliceStr("BFS from A: [A,B,C,D,E]", result, []string{"A", "B", "C", "D", "E"})

	resultFromD := g.BFS("D")
	checkSliceStr("BFS from D: [D,B,A,E,C]", resultFromD, []string{"D", "B", "A", "E", "C"})

	// --- Shortest path ---
	fmt.Println("\n--- Shortest Path ---")
	//  A ── B ── C ── D
	//       │
	//       E ── F
	g2 := NewGraph()
	g2.AddEdge("A", "B")
	g2.AddEdge("B", "C")
	g2.AddEdge("C", "D")
	g2.AddEdge("B", "E")
	g2.AddEdge("E", "F")

	pathAD := g2.ShortestPath("A", "D")
	checkSliceStr("shortest A→D: [A,B,C,D]", pathAD, []string{"A", "B", "C", "D"})

	pathAF := g2.ShortestPath("A", "F")
	checkSliceStr("shortest A→F: [A,B,E,F]", pathAF, []string{"A", "B", "E", "F"})

	pathSelf := g2.ShortestPath("A", "A")
	checkSliceStr("shortest A→A: [A]", pathSelf, []string{"A"})

	// Disconnected — no path
	g3 := NewGraph()
	g3.AddEdge("X", "Y")
	g3.adj["Z"] = []string{}
	noPath := g3.ShortestPath("X", "Z")
	check("no path returns nil", noPath == nil, true)

	fmt.Println("\nAll BFS tests complete.")
}
