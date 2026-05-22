/*
Linked List — Singly Linked Implementation
===========================================
A linked list is a chain of nodes. Each node holds a VALUE and a POINTER
to the next node. The list itself only stores two pointers: head and tail.

Memory layout:
  HEAD                                        TAIL
   │
   ▼
  [data | next] ──▶ [data | next] ──▶ [data | nil]

Advantages over slices:
  - Insert/delete at head or tail is O(1) — no shifting of elements.
  - Memory does not need to be contiguous.

Disadvantage vs slices:
  - No direct index access — must traverse from head → O(n) to reach element i.

Run this file:  go run examples/02_linked_list/main.go
*/
package main

import (
	"errors"
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Node — the building block
// ---------------------------------------------------------------------------

type Node struct {
	data int
	next *Node // nil signals the end of the list (tail)
}

// ---------------------------------------------------------------------------
// LinkedList — manages the chain
// ---------------------------------------------------------------------------

// LinkedList is a singly linked list. Keeping both head and tail means
// appending to the end is O(1) instead of O(n).
type LinkedList struct {
	head *Node
	tail *Node
}

// ------------------------------------------------------------------
// Insert operations
// ------------------------------------------------------------------

// InsertAtBeginning prepends a node. O(1) — only touches the head pointer.
//
//	Before:  HEAD → [A] → [B] → nil
//	After:   HEAD → [NEW] → [A] → [B] → nil
func (ll *LinkedList) InsertAtBeginning(data int) {
	newNode := &Node{data: data}
	if ll.head == nil {
		// Empty list — new node is both head and tail
		ll.head = newNode
		ll.tail = newNode
	} else {
		// Point new node at the current head, then update head
		newNode.next = ll.head
		ll.head = newNode
	}
}

// InsertAtEnd appends a node. O(1) — tail pointer lets us skip traversal.
//
//	Before:  HEAD → [A] → [B] → nil   TAIL → [B]
//	After:   HEAD → [A] → [B] → [NEW] → nil   TAIL → [NEW]
func (ll *LinkedList) InsertAtEnd(data int) {
	newNode := &Node{data: data}
	if ll.head == nil {
		ll.head = newNode
		ll.tail = newNode
	} else {
		// Wire current tail to new node, then advance tail
		ll.tail.next = newNode
		ll.tail = newNode
	}
}

// InsertAt inserts at an arbitrary index. O(n) — must walk to position.
// Index 0 is equivalent to InsertAtBeginning.
func (ll *LinkedList) InsertAt(index, data int) error {
	if index == 0 {
		ll.InsertAtBeginning(data)
		return nil
	}

	newNode := &Node{data: data}
	current := ll.head
	// Walk until one step BEFORE the target position
	for i := 0; i < index-1; i++ {
		if current == nil {
			return fmt.Errorf("index %d is out of range", index)
		}
		current = current.next
	}

	if current == nil {
		return fmt.Errorf("index %d is out of range", index)
	}

	// Splice: new node points forward, predecessor points to new node
	newNode.next = current.next
	current.next = newNode

	// If we inserted at the very end, update the tail pointer
	if newNode.next == nil {
		ll.tail = newNode
	}
	return nil
}

// ------------------------------------------------------------------
// Remove operations
// ------------------------------------------------------------------

// RemoveAtBeginning removes the head node. O(1).
// Returns the removed value and false if the list was empty.
//
//	Before:  HEAD → [A] → [B] → [C]
//	After:   HEAD → [B] → [C]
func (ll *LinkedList) RemoveAtBeginning() (int, bool) {
	if ll.head == nil {
		return 0, false
	}

	removed := ll.head.data
	ll.head = ll.head.next // advance head one step forward

	// If the list is now empty, tail must also be cleared
	if ll.head == nil {
		ll.tail = nil
	}
	return removed, true
}

// RemoveAtEnd removes the tail node. O(n) for singly linked — must reach
// the second-to-last node to update its next pointer.
//
//	Before:  HEAD → [A] → [B] → [C]   TAIL → [C]
//	After:   HEAD → [A] → [B] → nil   TAIL → [B]
func (ll *LinkedList) RemoveAtEnd() (int, bool) {
	if ll.head == nil {
		return 0, false
	}

	removed := ll.tail.data

	if ll.head == ll.tail {
		// Only one element — clear both pointers
		ll.head = nil
		ll.tail = nil
		return removed, true
	}

	// Walk until we find the node just BEFORE the tail
	current := ll.head
	for current.next != ll.tail {
		current = current.next
	}

	// Detach the tail and update the tail pointer
	current.next = nil
	ll.tail = current
	return removed, true
}

// RemoveAt removes at an arbitrary index. O(n). Returns the removed value.
func (ll *LinkedList) RemoveAt(index int) (int, error) {
	if ll.head == nil {
		return 0, errors.New("cannot remove from an empty list")
	}
	if index == 0 {
		val, _ := ll.RemoveAtBeginning()
		return val, nil
	}

	// Walk to one step before the target node
	current := ll.head
	for i := 0; i < index-1; i++ {
		if current.next == nil {
			return 0, fmt.Errorf("index %d is out of range", index)
		}
		current = current.next
	}

	if current.next == nil {
		return 0, fmt.Errorf("index %d is out of range", index)
	}

	removed := current.next.data
	// If removing the tail, update the tail pointer
	if current.next == ll.tail {
		ll.tail = current
	}
	current.next = current.next.next
	return removed, nil
}

// ------------------------------------------------------------------
// Search
// ------------------------------------------------------------------

// Search walks the list and returns the index of the first match.
// Returns -1 if the value is not found. O(n).
func (ll *LinkedList) Search(target int) int {
	current := ll.head
	index := 0
	for current != nil {
		if current.data == target {
			return index
		}
		current = current.next
		index++
	}
	return -1
}

// ------------------------------------------------------------------
// Utility
// ------------------------------------------------------------------

// ToSlice collects all node values into a plain Go slice for easy testing.
func (ll *LinkedList) ToSlice() []int {
	var result []int
	current := ll.head
	for current != nil {
		result = append(result, current.data)
		current = current.next
	}
	return result
}

// Len returns the number of nodes. O(n).
func (ll *LinkedList) Len() int {
	count := 0
	current := ll.head
	for current != nil {
		count++
		current = current.next
	}
	return count
}

// String returns a visual representation: 10 → 20 → 30 → nil
func (ll *LinkedList) String() string {
	var parts []string
	current := ll.head
	for current != nil {
		parts = append(parts, fmt.Sprintf("%d", current.data))
		current = current.next
	}
	parts = append(parts, "nil")
	return strings.Join(parts, " → ")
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
	fmt.Println("LINKED LIST — TESTS")
	fmt.Println("============================================================")

	// --- Insert at beginning ---
	fmt.Println("\n--- InsertAtBeginning ---")
	ll := &LinkedList{}
	ll.InsertAtBeginning(3) // "C" equivalent
	ll.InsertAtBeginning(2)
	ll.InsertAtBeginning(1)
	// Expected: 1 → 2 → 3
	checkSlice("3 inserts at beginning", ll.ToSlice(), []int{1, 2, 3})
	check("head is 1", ll.head.data, 1)
	check("tail is 3", ll.tail.data, 3)

	// --- Insert at end ---
	fmt.Println("\n--- InsertAtEnd ---")
	ll2 := &LinkedList{}
	ll2.InsertAtEnd(1)
	ll2.InsertAtEnd(2)
	ll2.InsertAtEnd(3)
	checkSlice("3 appends", ll2.ToSlice(), []int{1, 2, 3})
	check("tail is 3", ll2.tail.data, 3)

	// --- Insert at index ---
	fmt.Println("\n--- InsertAt ---")
	ll3 := &LinkedList{}
	ll3.InsertAtEnd(1) // A
	ll3.InsertAtEnd(3) // C
	ll3.InsertAt(1, 2) // insert 2 between 1 and 3
	checkSlice("insert at index 1", ll3.ToSlice(), []int{1, 2, 3})
	ll3.InsertAt(0, 0) // insert 0 at front
	checkSlice("insert at index 0", ll3.ToSlice(), []int{0, 1, 2, 3})

	// --- Remove at beginning ---
	fmt.Println("\n--- RemoveAtBeginning ---")
	ll4 := &LinkedList{}
	for _, v := range []int{10, 20, 30} {
		ll4.InsertAtEnd(v)
	}
	removed, ok := ll4.RemoveAtBeginning()
	check("removed value is 10", removed, 10)
	check("ok is true", ok, true)
	checkSlice("list after removal", ll4.ToSlice(), []int{20, 30})
	check("head updated to 20", ll4.head.data, 20)

	// Edge case: remove from single-element list
	single := &LinkedList{}
	single.InsertAtEnd(99)
	single.RemoveAtBeginning()
	check("remove sole element — head is nil", single.head == nil, true)
	check("remove sole element — tail is nil", single.tail == nil, true)

	// Edge case: remove from empty list
	empty := &LinkedList{}
	_, ok2 := empty.RemoveAtBeginning()
	check("remove from empty returns false", ok2, false)

	// --- Remove at end ---
	fmt.Println("\n--- RemoveAtEnd ---")
	ll5 := &LinkedList{}
	for _, v := range []int{10, 20, 30} {
		ll5.InsertAtEnd(v)
	}
	removed2, _ := ll5.RemoveAtEnd()
	check("removed last value is 30", removed2, 30)
	checkSlice("list after tail removal", ll5.ToSlice(), []int{10, 20})
	check("tail updated to 20", ll5.tail.data, 20)

	// --- Remove at index ---
	fmt.Println("\n--- RemoveAt ---")
	ll6 := &LinkedList{}
	for _, v := range []int{10, 20, 30, 40} {
		ll6.InsertAtEnd(v)
	}
	removed3, _ := ll6.RemoveAt(2) // remove 30
	check("remove at index 2 returns 30", removed3, 30)
	checkSlice("list after remove", ll6.ToSlice(), []int{10, 20, 40})

	// --- Search ---
	fmt.Println("\n--- Search ---")
	ll7 := &LinkedList{}
	for _, v := range []int{5, 10, 15, 20} {
		ll7.InsertAtEnd(v)
	}
	check("search 15 → index 2", ll7.Search(15), 2)
	check("search  5 → index 0", ll7.Search(5), 0)
	check("search 20 → index 3", ll7.Search(20), 3)
	check("search 99 → -1", ll7.Search(99), -1)

	// --- Length ---
	fmt.Println("\n--- Len ---")
	ll8 := &LinkedList{}
	check("empty list length = 0", ll8.Len(), 0)
	for v := range 5 {
		ll8.InsertAtEnd(v)
	}
	check("length after 5 inserts = 5", ll8.Len(), 5)

	// --- String representation ---
	fmt.Println("\n--- String ---")
	ll9 := &LinkedList{}
	for _, v := range []int{1, 2, 3} {
		ll9.InsertAtEnd(v)
	}
	check("string form", ll9.String(), "1 → 2 → 3 → nil")

	fmt.Println("\nAll linked list tests complete.")
}
