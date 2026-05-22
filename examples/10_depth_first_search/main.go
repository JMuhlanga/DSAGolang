/*
Depth-First Search (DFS)
=========================
DFS explores AS DEEP AS POSSIBLE along each branch before backtracking.
It uses a STACK — either an explicit one or the call stack via recursion.

Binary tree traversal orders (Left → root for all three):
  Tree:
             1
           /   \
          2     3
         / \
        4   5

  In-order   (L → Node → R): 4, 2, 5, 1, 3   ← gives sorted output on a BST
  Pre-order  (Node → L → R): 1, 2, 4, 5, 3   ← used to copy/serialise tree
  Post-order (L → R → Node): 4, 5, 2, 3, 1   ← used to delete tree / postfix

DFS on a graph (uses a visited set to prevent revisiting cycles):
  Graph:
    A ── B ── D
    │    │
    C    E

  DFS from A:
    Visit A → visit neighbours of A: B, C
    Visit B → visit neighbours of B: D, E
    Visit D (dead end, backtrack)
    Visit E (dead end, backtrack)
    Visit C (dead end, backtrack)
    Result: A → B → D → E → C

Complexity:
  BST:   O(n)
  Graph: O(V + E)  — V vertices, E edges

Run this file:  go run examples/10_depth_first_search/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Binary Tree
// ---------------------------------------------------------------------------

type TreeNode struct {
	value int
	left  *TreeNode
	right *TreeNode
}

// In-order traversal: Left → Node → Right
// Returns values in ascending order when used on a BST.
func InOrder(node *TreeNode, result *[]int) {
	if node == nil {
		return
	}
	InOrder(node.left, result)
	*result = append(*result, node.value)
	InOrder(node.right, result)
}

// Pre-order traversal: Node → Left → Right
// Useful for copying or serialising the tree structure.
func PreOrder(node *TreeNode, result *[]int) {
	if node == nil {
		return
	}
	*result = append(*result, node.value)
	PreOrder(node.left, result)
	PreOrder(node.right, result)
}

// Post-order traversal: Left → Right → Node
// Useful for deletion (children before parent) or postfix evaluation.
func PostOrder(node *TreeNode, result *[]int) {
	if node == nil {
		return
	}
	PostOrder(node.left, result)
	PostOrder(node.right, result)
	*result = append(*result, node.value)
}

// buildTree creates the example tree used in the file header.
//
//	    1
//	  /   \
//	 2     3
//	/ \
//
// 4   5
func buildTree() *TreeNode {
	return &TreeNode{
		value: 1,
		left: &TreeNode{
			value: 2,
			left:  &TreeNode{value: 4},
			right: &TreeNode{value: 5},
		},
		right: &TreeNode{value: 3},
	}
}

// ---------------------------------------------------------------------------
// Graph DFS
// ---------------------------------------------------------------------------

// Graph is an undirected graph stored as an adjacency list.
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

// DFS performs a depth-first search starting from start.
// Returns the vertices in visit order.
// Uses a recursive approach — the Go call stack acts as the DFS stack.
func (g *Graph) DFS(start string) []string {
	visited := map[string]bool{}
	var result []string
	g.dfsHelper(start, visited, &result)
	return result
}

func (g *Graph) dfsHelper(vertex string, visited map[string]bool, result *[]string) {
	visited[vertex] = true
	*result = append(*result, vertex)

	// Visit each neighbour that hasn't been seen yet.
	// Note: adjacency list order determines visit order.
	for _, neighbour := range g.adj[vertex] {
		if !visited[neighbour] {
			g.dfsHelper(neighbour, visited, result)
		}
	}
}

// DFSIterative is the same algorithm but uses an explicit stack instead of recursion.
func (g *Graph) DFSIterative(start string) []string {
	visited := map[string]bool{}
	var result []string

	// Stack is a slice; we push to the end and pop from the end
	stack := []string{start}

	for len(stack) > 0 {
		// Pop from the top of the stack
		vertex := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[vertex] {
			continue
		}
		visited[vertex] = true
		result = append(result, vertex)

		// Push neighbours in reverse order so the first neighbour is popped first
		neighbours := g.adj[vertex]
		for i := len(neighbours) - 1; i >= 0; i-- {
			if !visited[neighbours[i]] {
				stack = append(stack, neighbours[i])
			}
		}
	}
	return result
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
	fmt.Println("DEPTH-FIRST SEARCH — TESTS")
	fmt.Println("============================================================")

	// --- Tree traversals ---
	fmt.Println("\n--- Binary Tree Traversals ---")
	root := buildTree()

	var inorder []int
	InOrder(root, &inorder)
	checkSliceInt("in-order   (L→N→R): [4,2,5,1,3]", inorder, []int{4, 2, 5, 1, 3})

	var preorder []int
	PreOrder(root, &preorder)
	checkSliceInt("pre-order  (N→L→R): [1,2,4,5,3]", preorder, []int{1, 2, 4, 5, 3})

	var postorder []int
	PostOrder(root, &postorder)
	checkSliceInt("post-order (L→R→N): [4,5,2,3,1]", postorder, []int{4, 5, 2, 3, 1})

	// Edge case: nil tree
	var nilResult []int
	InOrder(nil, &nilResult)
	check("in-order of nil tree = empty slice", len(nilResult), 0)

	// Single-node tree
	single := &TreeNode{value: 99}
	var singleIn []int
	InOrder(single, &singleIn)
	checkSliceInt("in-order of single node = [99]", singleIn, []int{99})

	// --- Graph DFS (recursive) ---
	fmt.Println("\n--- Graph DFS (recursive) ---")
	//  A ── B ── D
	//  │    │
	//  C    E
	g := NewGraph()
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	g.AddEdge("B", "D")
	g.AddEdge("B", "E")

	result := g.DFS("A")
	checkSliceStr("DFS from A: [A,B,D,E,C]", result, []string{"A", "B", "D", "E", "C"})

	resultFromD := g.DFS("D")
	checkSliceStr("DFS from D: [D,B,A,C,E]", resultFromD, []string{"D", "B", "A", "C", "E"})

	// --- Graph DFS (iterative) ---
	fmt.Println("\n--- Graph DFS (iterative) ---")
	resultIter := g.DFSIterative("A")
	checkSliceStr("DFS iterative from A: [A,B,D,E,C]", resultIter, []string{"A", "B", "D", "E", "C"})

	// --- Disconnected graph ---
	fmt.Println("\n--- Disconnected graph ---")
	g2 := NewGraph()
	g2.AddEdge("X", "Y")
	// Z is isolated
	g2.adj["Z"] = []string{}

	fromX := g2.DFS("X")
	checkSliceStr("DFS from X only visits X,Y", fromX, []string{"X", "Y"})

	fromZ := g2.DFS("Z")
	checkSliceStr("DFS from isolated Z only visits Z", fromZ, []string{"Z"})

	fmt.Println("\nAll DFS tests complete.")
}
