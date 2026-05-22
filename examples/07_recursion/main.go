/*
Recursion & Dynamic Programming
=================================
RECURSION: a function calls itself to solve a smaller version of the same problem.
Every recursive function needs:
  1. A BASE CASE — the condition that stops recursion.
  2. A RECURSIVE CASE — a call that moves closer to the base case.

Call stack for factorial(4):
  ┌──────────────┐
  │ factorial(1) │  ← top  (base case returns 1)
  ├──────────────┤
  │ factorial(2) │
  ├──────────────┤
  │ factorial(3) │
  ├──────────────┤
  │ factorial(4) │  ← bottom
  └──────────────┘
  Functions unwind (pop) once the base case is reached.

DYNAMIC PROGRAMMING (DP): avoids recomputing the same subproblem multiple
times by caching (memoising) results.

Fibonacci without DP (exponential):
  fib(5) → fib(4) + fib(3)
             fib(3) computed twice, fib(2) computed three times, …

Fibonacci with memoisation (linear):
  Cache: {0:0, 1:1, 2:1, 3:2, 4:3, 5:5}
  Each subproblem solved exactly once → O(n).

Run this file:  go run examples/07_recursion/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Factorial — classic recursion
// ---------------------------------------------------------------------------

// Factorial returns n! recursively. Base case: factorial(0) == 1.
func Factorial(n int) int {
	if n == 0 {
		return 1 // base case
	}
	return n * Factorial(n-1) // recursive case — n moves closer to 0 each call
}

// ---------------------------------------------------------------------------
// Fibonacci — naive vs memoised
// ---------------------------------------------------------------------------

// FibNaive uses pure recursion. Exponential time — recomputes subproblems.
func FibNaive(n int) int {
	if n <= 1 {
		return n // base cases: fib(0)=0, fib(1)=1
	}
	return FibNaive(n-1) + FibNaive(n-2)
}

// FibMemo uses a memo map to cache results. Linear time — each subproblem once.
func FibMemo(n int, memo map[int]int) int {
	if n <= 1 {
		return n
	}
	if cached, ok := memo[n]; ok {
		return cached // return the cached result instead of recomputing
	}
	result := FibMemo(n-1, memo) + FibMemo(n-2, memo)
	memo[n] = result // store before returning
	return result
}

// Fib is a convenient wrapper that creates the memo map for you.
func Fib(n int) int {
	return FibMemo(n, map[int]int{})
}

// ---------------------------------------------------------------------------
// Sum of digits — shows recursion without an explicit loop
// ---------------------------------------------------------------------------

// SumDigits returns the sum of all decimal digits of n.
// e.g. SumDigits(1234) → 1+2+3+4 = 10
func SumDigits(n int) int {
	if n < 10 {
		return n // base case: single digit
	}
	return n%10 + SumDigits(n/10) // last digit + recurse on remaining digits
}

// ---------------------------------------------------------------------------
// Power — O(log n) via fast exponentiation
// ---------------------------------------------------------------------------

// Power computes base^exp recursively using divide-and-conquer.
//
//	base^n = (base^(n/2))^2         when n is even
//	base^n = base * (base^(n/2))^2  when n is odd
//
// This runs in O(log n) instead of O(n) for a simple loop.
func Power(base, exp int) int {
	if exp == 0 {
		return 1 // any number^0 = 1
	}
	half := Power(base, exp/2)
	if exp%2 == 0 {
		return half * half
	}
	return base * half * half
}

// ---------------------------------------------------------------------------
// Tower of Hanoi — famous recursion puzzle
// ---------------------------------------------------------------------------

// Hanoi prints the moves needed to solve the Tower of Hanoi puzzle.
// Returns the number of moves (always 2^n - 1).
func Hanoi(n int, from, to, via string) int {
	if n == 1 {
		fmt.Printf("    Move disk 1 from %s to %s\n", from, to)
		return 1
	}
	moves := Hanoi(n-1, from, via, to) // move n-1 disks out of the way
	fmt.Printf("    Move disk %d from %s to %s\n", n, from, to)
	moves++
	moves += Hanoi(n-1, via, to, from) // move n-1 disks onto the target
	return moves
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
	fmt.Println("RECURSION & DYNAMIC PROGRAMMING — TESTS")
	fmt.Println("============================================================")

	// --- Factorial ---
	fmt.Println("\n--- Factorial ---")
	check("0! = 1", Factorial(0), 1)
	check("1! = 1", Factorial(1), 1)
	check("4! = 24", Factorial(4), 24)
	check("5! = 120", Factorial(5), 120)
	check("10! = 3628800", Factorial(10), 3628800)

	// --- Fibonacci naive ---
	fmt.Println("\n--- Fibonacci (naive recursion) ---")
	fibExpected := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}
	for i, exp := range fibExpected {
		check(fmt.Sprintf("FibNaive(%d) = %d", i, exp), FibNaive(i), exp)
	}

	// --- Fibonacci memoised ---
	fmt.Println("\n--- Fibonacci (memoised) ---")
	check("Fib(10) = 55", Fib(10), 55)
	check("Fib(20) = 6765", Fib(20), 6765)
	check("Fib(30) = 832040", Fib(30), 832040)
	// Naive would be very slow at 40+; memo handles it easily
	check("Fib(40) = 102334155", Fib(40), 102334155)

	// Verify naive and memo agree for small values
	fmt.Println("\n--- Naive vs Memo agreement ---")
	for i := range 15 {
		naive := FibNaive(i)
		memo := Fib(i)
		check(fmt.Sprintf("fib(%d): naive == memo", i), naive, memo)
	}

	// --- SumDigits ---
	fmt.Println("\n--- Sum of Digits ---")
	check("SumDigits(0)    = 0", SumDigits(0), 0)
	check("SumDigits(9)    = 9", SumDigits(9), 9)
	check("SumDigits(12)   = 3", SumDigits(12), 3)
	check("SumDigits(1234) = 10", SumDigits(1234), 10)
	check("SumDigits(9999) = 36", SumDigits(9999), 36)

	// --- Power ---
	fmt.Println("\n--- Power (O(log n) fast exponentiation) ---")
	check("Power(2,  0)  = 1", Power(2, 0), 1)
	check("Power(2,  1)  = 2", Power(2, 1), 2)
	check("Power(2, 10)  = 1024", Power(2, 10), 1024)
	check("Power(3,  4)  = 81", Power(3, 4), 81)
	check("Power(5,  3)  = 125", Power(5, 3), 125)
	check("Power(10, 6)  = 1000000", Power(10, 6), 1000000)

	// --- Tower of Hanoi ---
	fmt.Println("\n--- Tower of Hanoi (n=3 disks) ---")
	fmt.Println("  Moves:")
	moves := Hanoi(3, "A", "C", "B")
	check("3-disk Hanoi needs 7 moves (2^3 - 1)", moves, 7)

	fmt.Println("\nAll recursion tests complete.")
}
