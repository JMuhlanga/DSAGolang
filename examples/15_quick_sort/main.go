/*
Quick Sort
===========
Divide and conquer: choose a PIVOT, PARTITION the slice so that all elements
smaller than the pivot are on the left and all larger are on the right, then
recurse on both halves.

Example with pivot = last element:
  [5, 3, 8, 1, 2]   pivot = 2
     ↕   ↕   ↕
  Elements < 2 → [1]
  Pivot         → [2]
  Elements > 2  → [5, 3, 8]

  Recurse on [5, 3, 8]: pivot = 8
    [5, 3] + [8] + []  → recurse [5,3]: pivot=3 → []+[3]+[5]
  Recurse on [5, 3]: pivot = 3
    [] + [3] + [5]

  Final: [1] + [2] + [3, 5, 8] = [1, 2, 3, 5, 8]  ✓

PIVOT CHOICE matters for performance:
  Bad pivot (always smallest/largest) → O(n²) — like a reverse-sorted slice.
  Good pivot (close to median)        → O(n log n).
  Randomised or median-of-three pivot avoids the worst case in practice.

Complexity:
  Best    Ω(n log n)
  Average Θ(n log n)
  Worst   O(n²)      — when pivot is always the min or max
  Space   O(log n)   — call stack depth
  Stable? No         — elements can be reordered during partitioning

Run this file:  go run examples/15_quick_sort/main.go
*/
package main

import (
	"fmt"
	"math/rand"
)

// ---------------------------------------------------------------------------
// Quick Sort — Lomuto partition scheme (pivot = last element)
// ---------------------------------------------------------------------------

// QuickSort sorts items in-place using the Lomuto partition scheme.
func QuickSort(items []int) {
	quickSortHelper(items, 0, len(items)-1)
}

func quickSortHelper(items []int, lo, hi int) {
	if lo >= hi {
		return // base case: 0 or 1 element is already sorted
	}
	pivotIdx := partition(items, lo, hi)
	quickSortHelper(items, lo, pivotIdx-1) // sort left of pivot
	quickSortHelper(items, pivotIdx+1, hi) // sort right of pivot
}

// partition rearranges items[lo..hi] so that all elements ≤ pivot come before
// the pivot and all elements > pivot come after. Returns the final pivot index.
// Uses the last element as the pivot (Lomuto scheme).
func partition(items []int, lo, hi int) int {
	pivot := items[hi]
	i := lo - 1 // i points to the last element known to be ≤ pivot

	for j := lo; j < hi; j++ {
		if items[j] <= pivot {
			i++
			items[i], items[j] = items[j], items[i] // move small element to left region
		}
	}
	// Place the pivot between the two regions
	items[i+1], items[hi] = items[hi], items[i+1]
	return i + 1
}

// ---------------------------------------------------------------------------
// Quick Sort — randomised pivot (avoids worst case on sorted input)
// ---------------------------------------------------------------------------

// QuickSortRandom uses a randomly chosen pivot to avoid O(n²) on sorted slices.
func QuickSortRandom(items []int) {
	quickSortRandomHelper(items, 0, len(items)-1)
}

func quickSortRandomHelper(items []int, lo, hi int) {
	if lo >= hi {
		return
	}
	// Swap a random element into the last position, then use Lomuto
	randIdx := lo + rand.Intn(hi-lo+1)
	items[randIdx], items[hi] = items[hi], items[randIdx]

	pivotIdx := partition(items, lo, hi)
	quickSortRandomHelper(items, lo, pivotIdx-1)
	quickSortRandomHelper(items, pivotIdx+1, hi)
}

// ---------------------------------------------------------------------------
// Quick Sort — median-of-three pivot
// ---------------------------------------------------------------------------

// QuickSortMedian chooses the median of the first, middle, and last elements
// as the pivot — reduces worst-case probability on partially sorted data.
func QuickSortMedian(items []int) {
	quickSortMedianHelper(items, 0, len(items)-1)
}

func quickSortMedianHelper(items []int, lo, hi int) {
	if lo >= hi {
		return
	}
	// Choose median-of-three and put it in the last position
	medianOfThree(items, lo, hi)
	pivotIdx := partition(items, lo, hi)
	quickSortMedianHelper(items, lo, pivotIdx-1)
	quickSortMedianHelper(items, pivotIdx+1, hi)
}

// medianOfThree picks the median of items[lo], items[mid], items[hi] and
// swaps it into items[hi] so that Lomuto's partition can use it.
func medianOfThree(items []int, lo, hi int) {
	mid := lo + (hi-lo)/2
	// Sort lo, mid, hi so items[mid] is the median
	if items[lo] > items[mid] {
		items[lo], items[mid] = items[mid], items[lo]
	}
	if items[lo] > items[hi] {
		items[lo], items[hi] = items[hi], items[lo]
	}
	if items[mid] > items[hi] {
		items[mid], items[hi] = items[hi], items[mid]
	}
	// Swap median (now at mid) to the last position for Lomuto
	items[mid], items[hi] = items[hi], items[mid]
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
	fmt.Println("QUICK SORT — TESTS")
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
		{[]int{2, 2, 2, 2}, []int{2, 2, 2, 2}, "all same"},
	}

	// --- Lomuto quick sort ---
	fmt.Println("\n--- QuickSort (Lomuto / last-element pivot) ---")
	for _, tc := range cases {
		input := copySlice(tc.input)
		QuickSort(input)
		checkSlice("lomuto: "+tc.label, input, tc.expected)
	}

	// --- Randomised pivot ---
	fmt.Println("\n--- QuickSortRandom (randomised pivot) ---")
	for _, tc := range cases {
		input := copySlice(tc.input)
		QuickSortRandom(input)
		checkSlice("random pivot: "+tc.label, input, tc.expected)
	}

	// --- Median-of-three pivot ---
	fmt.Println("\n--- QuickSortMedian (median-of-three pivot) ---")
	for _, tc := range cases {
		input := copySlice(tc.input)
		QuickSortMedian(input)
		checkSlice("median-of-three: "+tc.label, input, tc.expected)
	}

	// --- partition() isolated ---
	fmt.Println("\n--- partition() step isolated ---")
	p1 := []int{3, 6, 8, 10, 1, 2, 1} // pivot = items[hi] = 1
	idx1 := partition(p1, 0, len(p1)-1)
	// All elements before idx1 should be ≤ 1, all after should be > 1
	pivotVal := p1[idx1]
	ok := true
	for i := 0; i < idx1; i++ {
		if p1[i] > pivotVal {
			ok = false
		}
	}
	for i := idx1 + 1; i < len(p1); i++ {
		if p1[i] <= pivotVal {
			ok = false
		}
	}
	check("partition maintains ordering invariant", ok, true)

	// --- Larger input ---
	fmt.Println("\n--- Larger input ---")
	large := []int{38, 27, 43, 3, 9, 82, 10, 1, 17, 99, 55, 6}
	QuickSort(large)
	checkSlice("12-element sort",
		large,
		[]int{1, 3, 6, 9, 10, 17, 27, 38, 43, 55, 82, 99})

	fmt.Println("\nAll quick sort tests complete.")
}
