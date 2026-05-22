/*
Trees and Graphs
=================
A TREE is a hierarchical structure where each node can have multiple children.
A GRAPH is a set of vertices connected by edges — trees are a special case.

Tree terminology:
              ┌───┐
              │ A │   ← Root (Level 0)
              └─┬─┘
        ┌───────┴───────┐
       ┌┴──┐          ┌──┴┐
       │ B │          │ C │  ← Level 1
       └─┬─┘          └──┬┘
     ┌───┴───┐           │
    ┌┴──┐  ┌──┴┐       ┌──┴┐
    │ D │  │ E │       │ F │  ← Level 2 (Leaves)
    └───┘  └───┘       └───┘

Graph types:
  Undirected: A ──── B     Directed: A ──▶ B
  Weighted:   A ──5── B

In Go, a graph is commonly represented as an adjacency list: map[string][]string

Run this file:  go run examples/06_trees_and_graphs/main.go
*/
package main

import (
	"fmt"
	"sort"
)

// ---------------------------------------------------------------------------
// Binary Tree
// ---------------------------------------------------------------------------

// TreeNode is a node in a general binary tree (not a BST — no ordering rule here).
type TreeNode struct {
	value int
	left  *TreeNode
	right *TreeNode
}

// newTree builds the example binary tree:
//
//	        5
//	      /   \
//	     3     8
//	    / \   / \
//	   2   4 7   9
func newTree() *TreeNode {
	return &TreeNode{
		value: 5,
		left: &TreeNode{
			value: 3,
			left:  &TreeNode{value: 2},
			right: &TreeNode{value: 4},
		},
		right: &TreeNode{
			value: 8,
			left:  &TreeNode{value: 7},
			right: &TreeNode{value: 9},
		},
	}
}

// Height returns the number of levels in a tree rooted at node.
func Height(node *TreeNode) int {
	if node == nil {
		return 0
	}
	leftH := Height(node.left)
	rightH := Height(node.right)
	if leftH > rightH {
		return 1 + leftH
	}
	return 1 + rightH
}

// CountNodes returns the total number of nodes in the tree.
func CountNodes(node *TreeNode) int {
	if node == nil {
		return 0
	}
	return 1 + CountNodes(node.left) + CountNodes(node.right)
}

// IsLeaf reports whether node has no children.
func IsLeaf(node *TreeNode) bool {
	return node != nil && node.left == nil && node.right == nil
}

// ---------------------------------------------------------------------------
// Graph — adjacency list representation
// ---------------------------------------------------------------------------

// Graph is an undirected graph stored as an adjacency list.
type Graph struct {
	adjacency map[string][]string
}

// NewGraph creates an empty graph.
func NewGraph() *Graph {
	return &Graph{adjacency: map[string][]string{}}
}

// AddVertex registers a vertex with no edges.
func (g *Graph) AddVertex(v string) {
	if _, exists := g.adjacency[v]; !exists {
		g.adjacency[v] = []string{}
	}
}

// AddEdge adds an undirected edge between u and v.
func (g *Graph) AddEdge(u, v string) {
	g.adjacency[u] = append(g.adjacency[u], v)
	g.adjacency[v] = append(g.adjacency[v], u)
}

// Neighbours returns the neighbours of vertex v.
func (g *Graph) Neighbours(v string) []string {
	nb := g.adjacency[v]
	sorted := make([]string, len(nb))
	copy(sorted, nb)
	sort.Strings(sorted)
	return sorted
}

// Vertices returns all vertex names in sorted order.
func (g *Graph) Vertices() []string {
	keys := make([]string, 0, len(g.adjacency))
	for k := range g.adjacency {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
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

func sliceEq(a, b []string) bool {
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

func checkSlice(label string, got, expected []string) {
	if sliceEq(got, expected) {
		fmt.Printf("  [PASS] %s\n", label)
	} else {
		fmt.Printf("  [FAIL] %s\n", label)
		fmt.Printf("         expected: %v\n", expected)
		fmt.Printf("         got:      %v\n", got)
	}
}

func main() {
	fmt.Println("============================================================")
	fmt.Println("TREES AND GRAPHS — TESTS")
	fmt.Println("============================================================")

	// --- Binary Tree ---
	fmt.Println("\n--- Binary Tree ---")
	root := newTree()

	check("root value = 5", root.value, 5)
	check("root.left = 3", root.left.value, 3)
	check("root.right = 8", root.right.value, 8)
	check("height of 7-node balanced tree = 3", Height(root), 3)
	check("node count = 7", CountNodes(root), 7)

	check("leaf: node 2 is leaf", IsLeaf(root.left.left), true)
	check("leaf: node 3 is not leaf", IsLeaf(root.left), false)
	check("leaf: nil is not leaf", IsLeaf(nil), false)

	// Height of subtrees
	check("height of left subtree = 2", Height(root.left), 2)
	check("height of nil = 0", Height(nil), 0)
	single := &TreeNode{value: 42}
	check("height of single node = 1", Height(single), 1)

	// --- Graph ---
	fmt.Println("\n--- Graph ---")

	//  A ── B ── D
	//  │    │
	//  C    E
	g := NewGraph()
	for _, v := range []string{"A", "B", "C", "D", "E"} {
		g.AddVertex(v)
	}
	g.AddEdge("A", "B")
	g.AddEdge("A", "C")
	g.AddEdge("B", "D")
	g.AddEdge("B", "E")

	check("vertices count = 5", len(g.Vertices()), 5)
	checkSlice("neighbours of A (sorted)", g.Neighbours("A"), []string{"B", "C"})
	checkSlice("neighbours of B (sorted)", g.Neighbours("B"), []string{"A", "D", "E"})
	checkSlice("neighbours of D (sorted)", g.Neighbours("D"), []string{"B"})
	checkSlice("neighbours of C (sorted)", g.Neighbours("C"), []string{"A"})

	// Isolated vertex
	g2 := NewGraph()
	g2.AddVertex("X")
	checkSlice("isolated vertex has no neighbours", g2.Neighbours("X"), []string{})

	fmt.Println("\nAll tree and graph tests complete.")
}
