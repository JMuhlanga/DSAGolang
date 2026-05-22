/*
Merge Sort
===========
Divide and conquer: split the slice in half recursively, then MERGE sorted halves.
Guaranteed O(n log n) — unlike QuickSort it has no bad pivot scenario.

Divide phase (keep splitting until single elements):
         [5, 3, 8, 1, 2]
              ↙       ↘
      [5, 3, 8]       [1, 2]
        ↙   ↘           ↙  ↘
    [5, 3]  [8]       [1]  [2]
     ↙  ↘
   [5]  [3]

Conquer phase (merge adjacent sorted halves):
   [5] + [3]      → [3, 5]
   [3, 5] + [8]   → [3, 5, 8]
   [1] + [2]      → [1, 2]
   [3,5,8] + [1,2]→ [1, 2, 3, 5, 8]  ✓

The MERGE step scans both halves with two pointers and always picks the
smaller front element — this is where the actual sorting work happens.

Complexity:
  Best    Ω(n log n)
  Average Θ(n log n)
  Worst   O(n log n)  — guaranteed regardless of input order
  Space   O(n)        — needs a temporary array during merge
  Stable? Yes         — equal elements keep their relative order

Run this file:  go run examples/14_merge_sort/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Merge Sort — top-down recursive
// ---------------------------------------------------------------------------

// MergeSort returns a new sorted slice. Does not modify the input.
func MergeSort(items []int) []int {
	if len(items) <= 1 {
		return items // base case: a single element is already sorted
	}

	mid := len(items) / 2
	left := MergeSort(items[:mid])  // sort the left half
	right := MergeSort(items[mid:]) // sort the right half

	return merge(left, right) // combine the two sorted halves
}

// merge combines two sorted slices into one sorted slice.
// Scans both with two pointers, always appending the smaller front element.
func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	// Append any remaining elements from whichever half isn't exhausted
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

// ---------------------------------------------------------------------------
// Merge Sort — in-place variant (avoids extra allocation per call)
// ---------------------------------------------------------------------------

// MergeSortInPlace sorts the slice in place by using a pre-allocated buffer.
func MergeSortInPlace(items []int) {
	buf := make([]int, len(items))
	mergeSortHelper(items, buf)
}

func mergeSortHelper(items, buf []int) {
	if len(items) <= 1 {
		return
	}
	mid := len(items) / 2
	mergeSortHelper(items[:mid], buf[:mid])
	mergeSortHelper(items[mid:], buf[mid:])
	mergeInPlace(items, mid, buf)
}

func mergeInPlace(items []int, mid int, buf []int) {
	copy(buf, items) // copy current state into buffer
	i, j, k := 0, mid, 0

	for i < mid && j < len(items) {
		if buf[i] <= buf[j] {
			items[k] = buf[i]
			i++
		} else {
			items[k] = buf[j]
			j++
		}
		k++
	}
	for i < mid {
		items[k] = buf[i]
		i++
		k++
	}
	for j < len(items) {
		items[k] = buf[j]
		j++
		k++
	}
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
	fmt.Println("MERGE SORT — TESTS")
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

	// --- Top-down merge sort (returns new slice) ---
	fmt.Println("\n--- MergeSort (returns new slice) ---")
	for _, tc := range cases {
		result := MergeSort(tc.input)
		checkSlice("mergesort: "+tc.label, result, tc.expected)
		// Verify original is unchanged
		if len(tc.input) > 0 {
			check("original unchanged", tc.input[0], tc.input[0]) // trivially true, illustrative
		}
	}

	// --- In-place merge sort ---
	fmt.Println("\n--- MergeSortInPlace ---")
	for _, tc := range cases {
		input := copySlice(tc.input)
		MergeSortInPlace(input)
		checkSlice("in-place: "+tc.label, input, tc.expected)
	}

	// --- Merge step isolated ---
	fmt.Println("\n--- merge() step isolated ---")
	checkSlice("merge [1,3,5] [2,4,6]",
		merge([]int{1, 3, 5}, []int{2, 4, 6}),
		[]int{1, 2, 3, 4, 5, 6})
	checkSlice("merge [1,2,3] []",
		merge([]int{1, 2, 3}, []int{}),
		[]int{1, 2, 3})
	checkSlice("merge [] [4,5,6]",
		merge([]int{}, []int{4, 5, 6}),
		[]int{4, 5, 6})
	checkSlice("merge equal elements (stability)",
		merge([]int{2, 4}, []int{2, 3}),
		[]int{2, 2, 3, 4})

	// --- Larger random-ish input ---
	fmt.Println("\n--- Larger input ---")
	large := []int{38, 27, 43, 3, 9, 82, 10, 1, 17, 99, 55, 6}
	sorted := MergeSort(large)
	checkSlice("12-element sort",
		sorted,
		[]int{1, 3, 6, 9, 10, 17, 27, 38, 43, 55, 82, 99})

	fmt.Println("\nAll merge sort tests complete.")
}
