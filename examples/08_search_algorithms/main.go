/*
Search Algorithms — Linear Search & Binary Search
===================================================
LINEAR SEARCH: scan each element one by one. Works on any slice. O(n).

  Slice:  [3, 7, 1, 9, 4, 6]    Target: 9
  Step 1: 3 == 9? No
  Step 2: 7 == 9? No
  Step 3: 1 == 9? No
  Step 4: 9 == 9? Yes ✓ → return index 3

BINARY SEARCH: cut the search space in half each step. Requires a SORTED slice. O(log n).

  Sorted:  [1, 3, 4, 6, 7, 9, 11, 15]    Target: 7

  Step 1: lo=0 hi=7 mid=3 → slice[3]=6  < 7  → move lo right (lo=4)
  Step 2: lo=4 hi=7 mid=5 → slice[5]=9  > 7  → move hi left  (hi=4)
  Step 3: lo=4 hi=4 mid=4 → slice[4]=7 == 7  → Found ✓

  Each step eliminates half the remaining candidates.
  Doubling the input only adds ONE extra step → O(log n).

| Algorithm     | Best | Average  | Worst    | Requirement  |
|---------------|------|----------|----------|--------------|
| Linear Search | O(1) | O(n)     | O(n)     | None         |
| Binary Search | O(1) | O(log n) | O(log n) | Sorted slice |

Run this file:  go run examples/08_search_algorithms/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Linear Search
// ---------------------------------------------------------------------------

// LinearSearch scans from left to right and returns the index of the first
// match. Returns -1 if target is not found. O(n).
func LinearSearch(items []int, target int) int {
	for i, item := range items {
		if item == target {
			return i
		}
	}
	return -1 // not found
}

// LinearSearchString is the string variant.
func LinearSearchString(items []string, target string) int {
	for i, item := range items {
		if item == target {
			return i
		}
	}
	return -1
}

// ---------------------------------------------------------------------------
// Binary Search — iterative
// ---------------------------------------------------------------------------

// BinarySearch requires a sorted slice. Returns the index of target,
// or -1 if not present. O(log n).
func BinarySearch(sorted []int, target int) int {
	lo, hi := 0, len(sorted)-1

	for lo <= hi {
		mid := lo + (hi-lo)/2 // avoids integer overflow vs (lo+hi)/2

		if sorted[mid] == target {
			return mid // found
		} else if sorted[mid] < target {
			lo = mid + 1 // target is in the right half
		} else {
			hi = mid - 1 // target is in the left half
		}
	}
	return -1 // not found
}

// ---------------------------------------------------------------------------
// Binary Search — recursive variant
// ---------------------------------------------------------------------------

// BinarySearchRecursive is the recursive form of binary search.
func BinarySearchRecursive(sorted []int, target, lo, hi int) int {
	if lo > hi {
		return -1 // base case: search space exhausted
	}

	mid := lo + (hi-lo)/2
	if sorted[mid] == target {
		return mid
	} else if sorted[mid] < target {
		return BinarySearchRecursive(sorted, target, mid+1, hi)
	}
	return BinarySearchRecursive(sorted, target, lo, mid-1)
}

// ---------------------------------------------------------------------------
// Step counter — shows visually how few steps binary search needs
// ---------------------------------------------------------------------------

// countBinarySearchSteps returns the number of iterations needed to find
// (or determine absent) the target in sorted.
func countBinarySearchSteps(sorted []int, target int) int {
	lo, hi, steps := 0, len(sorted)-1, 0
	for lo <= hi {
		steps++
		mid := lo + (hi-lo)/2
		if sorted[mid] == target {
			return steps
		} else if sorted[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return steps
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

func main() {
	fmt.Println("============================================================")
	fmt.Println("SEARCH ALGORITHMS — TESTS")
	fmt.Println("============================================================")

	// --- Linear Search ---
	fmt.Println("\n--- Linear Search ---")
	items := []int{3, 7, 1, 9, 4, 6}
	check("find 9 at index 3", LinearSearch(items, 9), 3)
	check("find 3 at index 0", LinearSearch(items, 3), 0)
	check("find 6 at index 5", LinearSearch(items, 6), 5)
	check("missing value returns -1", LinearSearch(items, 99), -1)
	check("empty slice returns -1", LinearSearch([]int{}, 5), -1)

	// Linear search on strings
	words := []string{"apple", "banana", "cherry", "date"}
	check("find 'cherry' at index 2", LinearSearchString(words, "cherry"), 2)
	check("find 'apple' at index 0", LinearSearchString(words, "apple"), 0)
	check("missing word returns -1", LinearSearchString(words, "elderberry"), -1)

	// --- Binary Search (iterative) ---
	fmt.Println("\n--- Binary Search (iterative) ---")
	sorted := []int{1, 3, 4, 6, 7, 9, 11, 15}
	check("find 7 at index 4", BinarySearch(sorted, 7), 4)
	check("find 1 at index 0", BinarySearch(sorted, 1), 0)
	check("find 15 at index 7", BinarySearch(sorted, 15), 7)
	check("find 11 at index 6", BinarySearch(sorted, 11), 6)
	check("missing: 5 returns -1", BinarySearch(sorted, 5), -1)
	check("missing: 0 returns -1", BinarySearch(sorted, 0), -1)
	check("missing: 99 returns -1", BinarySearch(sorted, 99), -1)
	check("single-element found", BinarySearch([]int{42}, 42), 0)
	check("single-element not found", BinarySearch([]int{42}, 1), -1)
	check("empty slice returns -1", BinarySearch([]int{}, 5), -1)

	// --- Binary Search (recursive) ---
	fmt.Println("\n--- Binary Search (recursive) ---")
	check("recursive: find 9", BinarySearchRecursive(sorted, 9, 0, len(sorted)-1), 5)
	check("recursive: find 1", BinarySearchRecursive(sorted, 1, 0, len(sorted)-1), 0)
	check("recursive: missing 8", BinarySearchRecursive(sorted, 8, 0, len(sorted)-1), -1)

	// --- Step count comparison ---
	fmt.Println("\n--- Step Count: Linear vs Binary ---")
	fmt.Printf("  %-8s  %-15s  %-15s\n", "n", "linear (worst)", "binary (worst)")
	fmt.Println("  " + repeat("-", 44))
	for _, size := range []int{8, 64, 1024, 1_000_000} {
		bigSlice := makeRange(size)
		target := size + 1 // not present → worst case for both

		linearSteps := 0
		for _, v := range bigSlice {
			linearSteps++
			if v == target {
				break
			}
		}
		binarySteps := countBinarySearchSteps(bigSlice, target)
		fmt.Printf("  %-8d  %-15d  %-15d\n", size, linearSteps, binarySteps)
	}
	fmt.Println("\n  Binary search steps grow very slowly as n increases.")

	fmt.Println("\nAll search algorithm tests complete.")
}

func makeRange(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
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
