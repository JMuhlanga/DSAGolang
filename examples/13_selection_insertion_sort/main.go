/*
Selection Sort & Insertion Sort
=================================
Two simple O(n²) comparison-based sorts that each build a sorted portion
of the slice incrementally, but with very different strategies.

SELECTION SORT — find the minimum and place it:
  [5, 3, 8, 1, 2]
   ─────────────── find min=1, swap with index 0
  [1, | 3, 8, 5, 2]
       ─────────── find min=2, swap with index 1
  [1, 2, | 8, 5, 3]
          ──────── find min=3, swap with index 2
  [1, 2, 3, | 5, 8]  ✓
  Performs exactly n*(n-1)/2 comparisons — no early exit.
  NOT stable (equal elements may be reordered).

INSERTION SORT — pick the next element and slide it into place:
  [5, 3, 8, 1, 2]
   ↑ sorted
  [5 | 3, 8, 1, 2]  → insert 3: 3 < 5 → shift 5 right
  [3, 5 | 8, 1, 2]  → insert 8: 8 > 5 → stays
  [3, 5, 8 | 1, 2]  → insert 1: shift 8,5,3 right
  [1, 3, 5, 8 | 2]  → insert 2: shift 8,5,3 right
  [1, 2, 3, 5, 8]   ✓
  Best case O(n) for already-sorted input (each element stays in place).
  Stable: equal elements keep their relative order.

Complexity comparison:
  Algorithm       Best    Average  Worst  Space  Stable
  Selection Sort  Ω(n²)  Θ(n²)   O(n²)  O(1)   No
  Insertion Sort  Ω(n)   Θ(n²)   O(n²)  O(1)   Yes

Run this file:  go run examples/13_selection_insertion_sort/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Selection Sort
// ---------------------------------------------------------------------------

// SelectionSort sorts a slice in ascending order in-place.
// In each pass it finds the minimum of the unsorted portion and swaps it
// to the front of the unsorted portion.
func SelectionSort(items []int) {
	n := len(items)
	for i := 0; i < n-1; i++ {
		// Assume the first unsorted element is the minimum
		minIdx := i
		for j := i + 1; j < n; j++ {
			if items[j] < items[minIdx] {
				minIdx = j // found a smaller element
			}
		}
		// Swap only if we found something smaller
		if minIdx != i {
			items[i], items[minIdx] = items[minIdx], items[i]
		}
	}
}

// SelectionSortCounted sorts and returns the comparison count.
func SelectionSortCounted(items []int) int {
	n := len(items)
	comparisons := 0
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			comparisons++
			if items[j] < items[minIdx] {
				minIdx = j
			}
		}
		items[i], items[minIdx] = items[minIdx], items[i]
	}
	return comparisons
}

// ---------------------------------------------------------------------------
// Insertion Sort
// ---------------------------------------------------------------------------

// InsertionSort sorts a slice in ascending order in-place.
// In each pass it takes the next unsorted element and shifts sorted elements
// right until the correct insertion point is found.
func InsertionSort(items []int) {
	for i := 1; i < len(items); i++ {
		key := items[i] // the element to be placed
		j := i - 1
		// Shift elements that are greater than key one position to the right
		for j >= 0 && items[j] > key {
			items[j+1] = items[j]
			j--
		}
		items[j+1] = key // drop key into its correct slot
	}
}

// InsertionSortCounted sorts and returns the shift count.
func InsertionSortCounted(items []int) int {
	shifts := 0
	for i := 1; i < len(items); i++ {
		key := items[i]
		j := i - 1
		for j >= 0 && items[j] > key {
			items[j+1] = items[j]
			j--
			shifts++
		}
		items[j+1] = key
	}
	return shifts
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

func copySlice(s []int) []int {
	c := make([]int, len(s))
	copy(c, s)
	return c
}

func main() {
	fmt.Println("============================================================")
	fmt.Println("SELECTION SORT & INSERTION SORT — TESTS")
	fmt.Println("============================================================")

	cases := []struct {
		input    []int
		expected []int
		label    string
	}{
		{[]int{5, 3, 8, 1, 2}, []int{1, 2, 3, 5, 8}, "random"},
		{[]int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}, "already sorted"},
		{[]int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}, "reverse sorted"},
		{[]int{3, 1, 4, 1, 5, 9, 2, 6}, []int{1, 1, 2, 3, 4, 5, 6, 9}, "with duplicates"},
		{[]int{42}, []int{42}, "single element"},
		{[]int{}, []int{}, "empty slice"},
	}

	// --- Selection Sort ---
	fmt.Println("\n--- Selection Sort ---")
	for _, tc := range cases {
		input := copySlice(tc.input)
		SelectionSort(input)
		checkSlice("selection: "+tc.label, input, tc.expected)
	}

	// --- Insertion Sort ---
	fmt.Println("\n--- Insertion Sort ---")
	for _, tc := range cases {
		input := copySlice(tc.input)
		InsertionSort(input)
		checkSlice("insertion: "+tc.label, input, tc.expected)
	}

	// --- Comparison count: Selection always n*(n-1)/2 ---
	fmt.Println("\n--- Selection Sort: comparisons are always n*(n-1)/2 ---")
	for _, n := range []int{5, 10, 20} {
		sorted := makeRange(n)
		reversed := makeReverse(n)

		cSorted := SelectionSortCounted(copySlice(sorted))
		cReversed := SelectionSortCounted(copySlice(reversed))
		expected := n * (n - 1) / 2

		check(fmt.Sprintf("n=%d sorted comparisons = n*(n-1)/2=%d", n, expected), cSorted, expected)
		check(fmt.Sprintf("n=%d reversed comparisons = n*(n-1)/2=%d", n, expected), cReversed, expected)
	}

	// --- Insertion Sort: best case O(n) for sorted input ---
	fmt.Println("\n--- Insertion Sort: shifts on sorted vs reversed ---")
	for _, n := range []int{5, 10, 20} {
		sorted := makeRange(n)
		reversed := makeReverse(n)

		shiftsSorted := InsertionSortCounted(copySlice(sorted))
		shiftsReversed := InsertionSortCounted(copySlice(reversed))

		check(fmt.Sprintf("n=%d already sorted: 0 shifts", n), shiftsSorted, 0)
		fmt.Printf("  n=%d reversed: %d shifts  (worst case ≈ n²/2 = %d)\n",
			n, shiftsReversed, n*(n-1)/2)
	}

	fmt.Println("\nAll selection/insertion sort tests complete.")
}

func makeRange(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i + 1
	}
	return s
}

func makeReverse(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = n - i
	}
	return s
}
