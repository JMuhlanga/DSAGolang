/*
Binary Search Tree (BST)
=========================
A BST is a binary tree where every node obeys the ordering rule:

  LEFT subtree values < node value < RIGHT subtree values

          50
        /    \
      30      70
     /  \    /  \
   20   40  60   80

Searching 60:  60 > 50 → go right → 60 < 70 → go left → 60 == 60 ✓

This ordering makes search, insert, and delete all O(log n) average —
much better than scanning a plain slice or linked list O(n).

DELETION cases:
  1. Leaf node (no children)   — simply remove it.
  2. One child                 — replace node with its child.
  3. Two children              — replace with the IN-ORDER SUCCESSOR
     (smallest value in the RIGHT subtree), then delete the successor.

Run this file:  go run examples/09_binary_search_tree/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// TreeNode
// ---------------------------------------------------------------------------

type TreeNode struct {
	data       int
	leftChild  *TreeNode
	rightChild *TreeNode
}

// ---------------------------------------------------------------------------
// BinarySearchTree
// ---------------------------------------------------------------------------

type BinarySearchTree struct {
	root *TreeNode
}

// ------------------------------------------------------------------
// Search
// ------------------------------------------------------------------

// Search walks from the root using the BST ordering rule.
// O(log n) average, O(n) worst case (degenerate / unbalanced tree).
func (bst *BinarySearchTree) Search(value int) bool {
	current := bst.root
	for current != nil {
		if value == current.data {
			return true
		} else if value < current.data {
			current = current.leftChild // go left — smaller values
		} else {
			current = current.rightChild // go right — larger values
		}
	}
	return false // fell off the tree — not found
}

// ------------------------------------------------------------------
// Insert
// ------------------------------------------------------------------

// Insert finds the correct empty slot and places a new node there.
// Duplicate values are ignored.
func (bst *BinarySearchTree) Insert(data int) {
	newNode := &TreeNode{data: data}

	if bst.root == nil {
		bst.root = newNode
		return
	}

	current := bst.root
	for {
		if data < current.data {
			if current.leftChild == nil {
				current.leftChild = newNode
				return
			}
			current = current.leftChild
		} else if data > current.data {
			if current.rightChild == nil {
				current.rightChild = newNode
				return
			}
			current = current.rightChild
		} else {
			return // duplicate — do nothing
		}
	}
}

// ------------------------------------------------------------------
// Delete
// ------------------------------------------------------------------

// Delete removes a value from the BST while maintaining the ordering rule.
//
// Three cases:
//   - Case 1 — Leaf (no children): unlink from parent.
//   - Case 2 — One child:          parent adopts the grandchild.
//   - Case 3 — Two children:       replace data with in-order successor,
//     then delete the successor from the right subtree.
func (bst *BinarySearchTree) Delete(data int) {
	bst.root = deleteRecursive(bst.root, data)
}

func deleteRecursive(node *TreeNode, data int) *TreeNode {
	if node == nil {
		return nil // value not in tree — nothing to do
	}

	if data < node.data {
		// Target is in the left subtree
		node.leftChild = deleteRecursive(node.leftChild, data)
	} else if data > node.data {
		// Target is in the right subtree
		node.rightChild = deleteRecursive(node.rightChild, data)
	} else {
		// Found the node to delete
		if node.leftChild == nil && node.rightChild == nil {
			return nil // Case 1: leaf — just remove it
		} else if node.leftChild == nil {
			return node.rightChild // Case 2: only right child
		} else if node.rightChild == nil {
			return node.leftChild // Case 2: only left child
		} else {
			// Case 3: two children — find in-order successor
			// (smallest value in the RIGHT subtree)
			successorData := findMinValue(node.rightChild)
			node.data = successorData
			// Delete the successor from the right subtree
			node.rightChild = deleteRecursive(node.rightChild, successorData)
		}
	}
	return node
}

// ------------------------------------------------------------------
// Utilities
// ------------------------------------------------------------------

// FindMin returns the minimum value in the BST (always the leftmost node).
func (bst *BinarySearchTree) FindMin() (int, bool) {
	if bst.root == nil {
		return 0, false
	}
	current := bst.root
	for current.leftChild != nil {
		current = current.leftChild
	}
	return current.data, true
}

// FindMax returns the maximum value (always the rightmost node).
func (bst *BinarySearchTree) FindMax() (int, bool) {
	if bst.root == nil {
		return 0, false
	}
	current := bst.root
	for current.rightChild != nil {
		current = current.rightChild
	}
	return current.data, true
}

// Inorder returns all values in ascending sorted order via Left→Node→Right traversal.
func (bst *BinarySearchTree) Inorder() []int {
	var result []int
	inorderRecursive(bst.root, &result)
	return result
}

func inorderRecursive(node *TreeNode, result *[]int) {
	if node != nil {
		inorderRecursive(node.leftChild, result)
		*result = append(*result, node.data)
		inorderRecursive(node.rightChild, result)
	}
}

// Height returns the number of levels in the tree.
func (bst *BinarySearchTree) Height() int {
	return heightRecursive(bst.root)
}

func heightRecursive(node *TreeNode) int {
	if node == nil {
		return 0
	}
	left := heightRecursive(node.leftChild)
	right := heightRecursive(node.rightChild)
	if left > right {
		return 1 + left
	}
	return 1 + right
}

func findMinValue(node *TreeNode) int {
	for node.leftChild != nil {
		node = node.leftChild
	}
	return node.data
}

// buildBST is a test helper that inserts values in order.
func buildBST(values ...int) *BinarySearchTree {
	bst := &BinarySearchTree{}
	for _, v := range values {
		bst.Insert(v)
	}
	return bst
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

func sliceEq(a, b []int) bool {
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

func checkSlice(label string, got, expected []int) {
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
	fmt.Println("BINARY SEARCH TREE — TESTS")
	fmt.Println("============================================================")

	// --- Insert & inorder (sorted output) ---
	fmt.Println("\n--- Insert & Inorder ---")
	bst := buildBST(50, 30, 70, 20, 40, 60, 80)
	checkSlice("inorder is sorted ascending",
		bst.Inorder(), []int{20, 30, 40, 50, 60, 70, 80})

	// --- Search ---
	fmt.Println("\n--- Search ---")
	check("search 50 (root)", bst.Search(50), true)
	check("search 20 (leftmost)", bst.Search(20), true)
	check("search 80 (rightmost)", bst.Search(80), true)
	check("search 60", bst.Search(60), true)
	check("search 99 (missing)", bst.Search(99), false)
	check("search -1 (missing)", bst.Search(-1), false)

	// --- FindMin / FindMax ---
	fmt.Println("\n--- FindMin / FindMax ---")
	min, _ := bst.FindMin()
	max, _ := bst.FindMax()
	check("minimum value = 20", min, 20)
	check("maximum value = 80", max, 80)

	emptyBST := &BinarySearchTree{}
	_, okMin := emptyBST.FindMin()
	_, okMax := emptyBST.FindMax()
	check("min of empty tree: not found", okMin, false)
	check("max of empty tree: not found", okMax, false)

	// --- Height ---
	fmt.Println("\n--- Height ---")
	check("balanced 7-node tree height = 3", bst.Height(), 3)
	check("empty tree height = 0", emptyBST.Height(), 0)
	single := buildBST(42)
	check("single node height = 1", single.Height(), 1)

	// --- Duplicate insert ---
	fmt.Println("\n--- Duplicate insert ---")
	bst.Insert(50) // already present — should be ignored
	checkSlice("inorder unchanged after duplicate",
		bst.Inorder(), []int{20, 30, 40, 50, 60, 70, 80})

	// --- Delete: Case 1 — leaf node ---
	fmt.Println("\n--- Delete: Case 1 — leaf ---")
	bst2 := buildBST(50, 30, 70, 20, 40, 60, 80)
	bst2.Delete(20) // leaf
	check("20 removed", bst2.Search(20), false)
	checkSlice("inorder after deleting leaf 20",
		bst2.Inorder(), []int{30, 40, 50, 60, 70, 80})

	// --- Delete: Case 2 — one child ---
	fmt.Println("\n--- Delete: Case 2 — one child ---")
	bst3 := buildBST(50, 30, 70, 20)
	// 30 has only left child (20)
	bst3.Delete(30)
	check("30 removed", bst3.Search(30), false)
	check("20 still present", bst3.Search(20), true)
	checkSlice("inorder after deleting 30", bst3.Inorder(), []int{20, 50, 70})

	// --- Delete: Case 3 — two children ---
	fmt.Println("\n--- Delete: Case 3 — two children ---")
	bst4 := buildBST(50, 30, 70, 20, 40, 60, 80)
	// 50 (root) has two children; successor is 60
	bst4.Delete(50)
	check("50 removed", bst4.Search(50), false)
	check("60 still present (was successor)", bst4.Search(60), true)
	checkSlice("inorder still correct", bst4.Inorder(), []int{20, 30, 40, 60, 70, 80})

	// --- Delete non-existent value ---
	fmt.Println("\n--- Delete non-existent value ---")
	bst5 := buildBST(10, 5, 15)
	bst5.Delete(99) // should not panic or change the tree
	checkSlice("tree unchanged after deleting missing value",
		bst5.Inorder(), []int{5, 10, 15})

	fmt.Println("\nAll BST tests complete.")
}
