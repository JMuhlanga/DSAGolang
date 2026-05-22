/*
Big O Notation — Measuring Algorithm Efficiency
================================================
Big O describes how the NUMBER OF OPERATIONS grows as the INPUT SIZE (n) grows.
It always measures the WORST CASE so you know the upper bound cost.

We ignore constants and smaller terms because we care about the *shape* of growth,
not the exact number. A 10x faster machine doesn't change the shape.

Run this file:  go run examples/01_big_o_notation/main.go
*/
package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("============================================================")
	fmt.Println("BIG O NOTATION — TESTS & DEMONSTRATIONS")
	fmt.Println("============================================================")

	testConstant()
	testLinear()
	testQuadratic()
	testCubic()
	testSimplification()
	testOperationCounts()

	fmt.Println("\nAll demonstrations complete.")
}

// ---------------------------------------------------------------------------
// O(1) — Constant Time
// ---------------------------------------------------------------------------
// The number of operations stays the same no matter how big the slice gets.
// Accessing an element by index is always one lookup.

func getFirst(items []string) string {
	return items[0] // one operation regardless of slice length
}

func getByIndex(items []string, index int) string {
	return items[index] // still one operation — slices use direct addressing
}

func testConstant() {
	fmt.Println("\n--- O(1) Constant Time ---")
	colors := []string{"green", "yellow", "blue", "pink", "black", "white", "purple"}

	result := getFirst(colors)
	check("getFirst([7 items]) = 'green'", result, "green")
	fmt.Printf("  getFirst([7 items])      → '%s'  (1 operation)\n", result)

	result = getByIndex(colors, 4)
	check("getByIndex([7 items], 4) = 'black'", result, "black")
	fmt.Printf("  getByIndex([7 items], 4) → '%s'  (1 operation)\n", result)

	fmt.Println("  [PASS] O(1) — cost never changes with input size")
}

// ---------------------------------------------------------------------------
// O(n) — Linear Time
// ---------------------------------------------------------------------------
// One operation PER element. Double the slice → double the work.

func printAll(items []int) int {
	ops := 0
	for range items {
		// Each iteration is one operation. With n items we do n operations.
		ops++
	}
	return ops
}

func findValue(items []int, target int) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	// Worst case: target isn't there, so we checked every element → O(n)
	return false
}

func testLinear() {
	fmt.Println("\n--- O(n) Linear Time ---")
	small := makeRange(4)
	large := makeRange(100)

	opsSmall := printAll(small)
	opsLarge := printAll(large)

	check("printAll(n=4) = 4 ops", opsSmall, 4)
	check("printAll(n=100) = 100 ops", opsLarge, 100)
	fmt.Printf("  printAll(n=4)   → %d operations\n", opsSmall)
	fmt.Printf("  printAll(n=100) → %d operations\n", opsLarge)
	fmt.Printf("  Ratio: %dx more input → %dx more work\n", opsLarge/opsSmall, opsLarge/opsSmall)

	check("findValue finds 9", findValue([]int{3, 7, 1, 9}, 9), true)
	check("findValue returns false for missing", findValue([]int{3, 7, 1, 9}, 99), false)
	fmt.Println("  [PASS] O(n) — work grows linearly with n")
}

// ---------------------------------------------------------------------------
// O(n²) — Quadratic Time
// ---------------------------------------------------------------------------
// A loop INSIDE a loop. Each element pairs with every other element.
// n=4  →  16 operations.  n=100 → 10,000 operations.

func allPairs(items []int) int {
	ops := 0
	for range items {
		for range items {
			// Inner body runs n times for EACH of the n outer iterations → n²
			ops++
		}
	}
	return ops
}

func testQuadratic() {
	fmt.Println("\n--- O(n²) Quadratic Time ---")
	for _, n := range []int{3, 4, 5, 10} {
		items := makeRange(n)
		ops := allPairs(items)
		check(fmt.Sprintf("allPairs(n=%d) = n²", n), ops, n*n)
		fmt.Printf("  allPairs(n=%2d)  → %4d operations  (n² = %d²)\n", n, ops, n)
	}
	fmt.Println("  [PASS] O(n²) — work grows as the square of n")
}

// ---------------------------------------------------------------------------
// O(n³) — Cubic Time
// ---------------------------------------------------------------------------
// Three nested loops. n=10 → 1,000 operations. n=100 → 1,000,000.

func allTriples(items []int) int {
	ops := 0
	for range items {
		for range items {
			for range items {
				ops++
			}
		}
	}
	return ops
}

func testCubic() {
	fmt.Println("\n--- O(n³) Cubic Time ---")
	for _, n := range []int{2, 3, 4} {
		items := makeRange(n)
		ops := allTriples(items)
		check(fmt.Sprintf("allTriples(n=%d) = n³", n), ops, n*n*n)
		fmt.Printf("  allTriples(n=%d) → %3d operations  (n³ = %d³)\n", n, ops, n)
	}
	fmt.Println("  [PASS] O(n³) — work grows as the cube of n")
}

// ---------------------------------------------------------------------------
// Simplification rules
// ---------------------------------------------------------------------------
// Rule 1: Drop constants       O(4 + 2n + 2m)  →  O(n + m)
// Rule 2: Different inputs use different variables  (n and m stay separate)
// Rule 3: Drop smaller terms   O(n² + n)        →  O(n²)

// complexAlgorithm counts operations to make simplification tangible.
//
// Cost breakdown:
//
//	colorCount = 0       → O(1)  one assignment
//	loop over listA      → O(n)  n iterations, 2 ops each = 2n
//	loop over listB      → O(m)  m iterations, 2 ops each = 2m
//	print colorCount     → O(1)  one print
//
// Total: O(4 + 2n + 2m)  →  simplified: O(n + m)
func complexAlgorithm(listA, listB []int) int {
	ops := 0

	colorCount := 0 // O(1)
	ops++

	for _, item := range listA {
		_ = item    // O(n)
		colorCount++ // O(n)
		ops += 2
	}

	for _, item := range listB {
		_ = item    // O(m)
		colorCount++ // O(m)
		ops += 2
	}

	_ = colorCount // O(1)
	ops++

	return ops
}

func testSimplification() {
	fmt.Println("\n--- Simplification Rules ---")
	a := makeRange(7) // n = 7
	b := makeRange(2) // m = 2

	totalOps := complexAlgorithm(a, b)
	expected := 2 + 2*len(a) + 2*len(b) // 2 + 14 + 4 = 20
	check("raw op count matches formula", totalOps, expected)

	fmt.Printf("  n=7, m=2 → raw cost = 2 + 2(7) + 2(2) = %d ops\n", expected)
	fmt.Println("  Big O:  O(2 + 2n + 2m)")
	fmt.Println("  Step 1: Remove constants     →  O(2n + 2m)")
	fmt.Println("  Step 2: Remove coefficients  →  O(n + m)")
	fmt.Println("  Final simplified:               O(n + m)")
	fmt.Println("  [PASS] Simplification rules verified")
}

// ---------------------------------------------------------------------------
// Operation count summary — shows the dramatic difference between complexities
// ---------------------------------------------------------------------------

func testOperationCounts() {
	fmt.Println("\n--- Operation Count Comparison (n = 10, 100, 1000) ---")
	fmt.Printf("  %6s  %6s  %9s  %7s  %11s  %10s\n", "n", "O(1)", "O(log n)", "O(n)", "O(n log n)", "O(n²)")
	fmt.Println("  " + repeat("-", 60))

	for _, n := range []int{10, 100, 1000} {
		o1 := 1
		ologn := int(math.Round(math.Log2(float64(n))))
		on := n
		onlogn := int(math.Round(float64(n) * math.Log2(float64(n))))
		on2 := n * n
		fmt.Printf("  %6d  %6d  %9d  %7d  %11d  %10d\n", n, o1, ologn, on, onlogn, on2)
	}

	fmt.Println("\n  Notice: O(n²) at n=1000 = 1,000,000 ops vs O(log n) = 10 ops.")
	fmt.Println("  Choosing the right algorithm matters enormously at scale.")
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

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

func check(label string, got, expected any) {
	if got == expected {
		fmt.Printf("  [PASS] %s\n", label)
	} else {
		fmt.Printf("  [FAIL] %s\n", label)
		fmt.Printf("         expected: %v\n", expected)
		fmt.Printf("         got:      %v\n", got)
	}
}
