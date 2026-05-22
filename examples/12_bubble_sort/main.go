/*
Bubble Sort
============
Compare adjacent pairs; swap if out of order. Repeat until no swaps needed.
Larger elements "bubble up" to their correct position at the end.

Pass 1:  [5, 3, 8, 1, 2]
          ↕ swap       → [3, 5, 8, 1, 2]
             (no swap) → [3, 5, 8, 1, 2]
                  ↕    → [3, 5, 1, 8, 2]
                     ↕ → [3, 5, 1, 2, 8]  ← 8 bubbles to its final position ✓

Pass 2:  [3, 5, 1, 2, | 8]
...continues until sorted: [1, 2, 3, 5, 8]

Optimisation: if a full pass makes no swaps, the slice is already sorted.
  This gives best-case O(n) for an already-sorted input.

Complexity:
  Best    Ω(n)   — already sorted (only one pass needed)
  Average Θ(n²)
  Worst   O(n²)  — reverse sorted
  Space   O(1)   — sorts in-place
  Stable? Yes    — equal elements keep their relative order

Run this file:  go run examples/12_bubble_sort/main.go
*/
package main

import "fmt"

// BubbleSort sorts a slice of ints in ascending order in-place.
// Uses the early-exit optimisation: if a pass has no swaps, we're done.
func BubbleSort(items []int) {
	n := len(items)
	for i := 0; i < n-1; i++ {
		swapped := false
		// After pass i, the last i elements are already in their final place.
		// We don't need to compare them again.
		for j := 0; j < n-1-i; j++ {
			if items[j] > items[j+1] {
				items[j], items[j+1] = items[j+1], items[j] // swap
				swapped = true
			}
		}
		if !swapped {
			break // no swaps → already sorted
		}
	}
}

// BubbleSortCounted sorts and returns the number of swaps and comparisons.
// Useful for visualising how work grows with input size.
func BubbleSortCounted(items []int) (swaps, comparisons int) {
	n := len(items)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			comparisons++
			if items[j] > items[j+1] {
				items[j], items[j+1] = items[j+1], items[j]
				swaps++
			}
		}
	}
	return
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
	fmt.Println("BUBBLE SORT — TESTS")
	fmt.Println("============================================================")

	// --- Basic sort ---
	fmt.Println("\n--- Basic Sort ---")
	s1 := []int{5, 3, 8, 1, 2}
	BubbleSort(s1)
	checkSlice("sort [5,3,8,1,2]", s1, []int{1, 2, 3, 5, 8})

	s2 := []int{64, 34, 25, 12, 22, 11, 90}
	BubbleSort(s2)
	checkSlice("sort [64,34,25,12,22,11,90]", s2, []int{11, 12, 22, 25, 34, 64, 90})

	// --- Edge cases ---
	fmt.Println("\n--- Edge Cases ---")
	empty := []int{}
	BubbleSort(empty)
	checkSlice("empty slice", empty, []int{})

	single := []int{42}
	BubbleSort(single)
	checkSlice("single element", single, []int{42})

	alreadySorted := []int{1, 2, 3, 4, 5}
	BubbleSort(alreadySorted)
	checkSlice("already sorted", alreadySorted, []int{1, 2, 3, 4, 5})

	reversed := []int{5, 4, 3, 2, 1}
	BubbleSort(reversed)
	checkSlice("reverse sorted", reversed, []int{1, 2, 3, 4, 5})

	duplicates := []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3}
	BubbleSort(duplicates)
	checkSlice("with duplicates", duplicates, []int{1, 1, 2, 3, 3, 4, 5, 5, 6, 9})

	// --- Swap count comparison ---
	fmt.Println("\n--- Swap Count vs Input Size ---")
	fmt.Printf("  %-8s  %-12s  %-14s  %-12s\n", "n", "best (sorted)", "avg (random)", "worst (rev)")
	fmt.Println("  " + repeat("-", 52))

	for _, n := range []int{5, 10, 20} {
		// Best case: already sorted → 0 swaps
		best := makeRange(n)
		bestSwaps, bestComps := BubbleSortCounted(best)

		// Worst case: reverse sorted
		worst := makeReverse(n)
		worstSwaps, _ := BubbleSortCounted(worst)

		fmt.Printf("  %-8d  %-12d  %-14s  %-12d  (comps≈%d)\n",
			n, bestSwaps, "varies", worstSwaps, bestComps)
	}
	fmt.Println("\n  Worst-case swaps ≈ n*(n-1)/2 (quadratic growth).")

	fmt.Println("\nAll bubble sort tests complete.")
}

func makeRange(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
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

func repeat(s string, n int) string {
	result := ""
	for range n {
		result += s
	}
	return result
}
