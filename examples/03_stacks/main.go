/*
Stacks — LIFO (Last In, First Out)
====================================
A stack works like a stack of plates: you can only add or remove from the top.
The last item pushed is always the first item popped.

Visual:
        ┌──────────┐
push →  │  "cat"   │  ← top (peek here)
        ├──────────┤
        │  "dog"   │
        ├──────────┤
        │  "bird"  │
        └──────────┘  ← bottom
           pop ↑

Operations:
  Push(x)   — add item to top    O(1)
  Pop()     — remove & return top O(1)
  Peek()    — read top (no remove) O(1)
  IsEmpty() — check if empty      O(1)

Run this file:  go run examples/03_stacks/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Stack — backed by a linked list for O(1) push/pop at the top
// ---------------------------------------------------------------------------

type stackNode struct {
	data int
	next *stackNode
}

// Stack is a LIFO data structure. The top field points to the most-recently
// pushed node, which is also the first to be popped.
type Stack struct {
	top  *stackNode
	size int
}

// Push adds an item to the top of the stack. O(1).
func (s *Stack) Push(data int) {
	newNode := &stackNode{data: data, next: s.top}
	s.top = newNode
	s.size++
}

// Pop removes and returns the top item. O(1).
// Returns 0 and false if the stack is empty.
func (s *Stack) Pop() (int, bool) {
	if s.top == nil {
		return 0, false
	}
	removed := s.top.data
	s.top = s.top.next // advance top to the item below
	s.size--
	return removed, true
}

// Peek returns the top item without removing it. O(1).
// Returns 0 and false if the stack is empty.
func (s *Stack) Peek() (int, bool) {
	if s.top == nil {
		return 0, false
	}
	return s.top.data, true
}

// IsEmpty reports whether the stack has no items.
func (s *Stack) IsEmpty() bool {
	return s.top == nil
}

// Size returns the number of items in the stack.
func (s *Stack) Size() int {
	return s.size
}

// ---------------------------------------------------------------------------
// Real-world example: bracket / parenthesis balance checker
// ---------------------------------------------------------------------------

// IsBalanced returns true when every opening bracket has a matching closer
// in the correct order. Uses a stack to track unmatched openers.
//
// Examples:
//
//	"([]{})" → true
//	"([)]"   → false  (wrong order)
//	"((("    → false  (unclosed)
func IsBalanced(expr string) bool {
	stack := &Stack{}

	matching := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}
	openers := map[rune]bool{'(': true, '[': true, '{': true}

	for _, ch := range expr {
		if openers[ch] {
			// Push the rune's int value so we can reuse the int stack
			stack.Push(int(ch))
		} else if opener, isCloser := matching[ch]; isCloser {
			top, ok := stack.Pop()
			if !ok || rune(top) != opener {
				return false // mismatched or nothing to match
			}
		}
	}

	return stack.IsEmpty() // any remaining openers mean unclosed brackets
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
	fmt.Println("STACKS — TESTS")
	fmt.Println("============================================================")

	// --- Basic push / pop / peek ---
	fmt.Println("\n--- Push / Pop / Peek ---")
	s := &Stack{}
	check("new stack is empty", s.IsEmpty(), true)
	check("size of new stack", s.Size(), 0)

	s.Push(10)
	s.Push(20)
	s.Push(30)
	check("size after 3 pushes", s.Size(), 3)
	check("IsEmpty after pushes", s.IsEmpty(), false)

	top, ok := s.Peek()
	check("peek returns 30 (last pushed)", top, 30)
	check("peek ok = true", ok, true)
	check("size unchanged after peek", s.Size(), 3)

	val, ok2 := s.Pop()
	check("pop returns 30", val, 30)
	check("pop ok = true", ok2, true)
	check("size after pop = 2", s.Size(), 2)

	val2, _ := s.Pop()
	val3, _ := s.Pop()
	check("second pop = 20", val2, 20)
	check("third pop = 10", val3, 10)
	check("stack empty after 3 pops", s.IsEmpty(), true)

	// --- Empty stack edge cases ---
	fmt.Println("\n--- Empty stack edge cases ---")
	emptyStack := &Stack{}
	_, ok3 := emptyStack.Pop()
	check("pop from empty returns false", ok3, false)
	_, ok4 := emptyStack.Peek()
	check("peek from empty returns false", ok4, false)

	// --- LIFO order verification ---
	fmt.Println("\n--- LIFO order ---")
	s2 := &Stack{}
	for _, v := range []int{1, 2, 3, 4, 5} {
		s2.Push(v)
	}
	expected := []int{5, 4, 3, 2, 1}
	for i, exp := range expected {
		got, _ := s2.Pop()
		check(fmt.Sprintf("pop %d returns %d", i+1, exp), got, exp)
	}

	// --- IsBalanced bracket checker ---
	fmt.Println("\n--- IsBalanced ---")
	check(`"([]{})" → balanced`, IsBalanced("([]{})"), true)
	check(`"(())" → balanced`, IsBalanced("(())"), true)
	check(`"{[()]}" → balanced`, IsBalanced("{[()]}"), true)
	check(`"([)]" → not balanced`, IsBalanced("([)]"), false)
	check(`"(((" → not balanced (unclosed)`, IsBalanced("((("), false)
	check(`")))" → not balanced (no opener)`, IsBalanced(")))"), false)
	check(`"" → balanced (empty)`, IsBalanced(""), true)
	check(`"abc(def)ghi" → balanced (text + brackets)`, IsBalanced("abc(def)ghi"), true)

	fmt.Println("\nAll stack tests complete.")
}
