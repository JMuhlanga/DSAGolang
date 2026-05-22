/*
Queues — FIFO (First In, First Out)
=====================================
A queue works like a checkout line: the first person to join is the first to leave.
Items are added at the tail (back) and removed from the head (front).

Visual:
  enqueue (add) ──▶                    ──▶ dequeue (remove)
                  ┌────┬────┬────┬────┐
  TAIL ──▶        │ D  │ C  │ B  │ A  │        ◀── HEAD
                  └────┴────┴────┴────┘
              added last              added first (leaves first)

Operations:
  Enqueue(x) — add item to tail    O(1)
  Dequeue()  — remove head item    O(1)
  Peek()     — read head item      O(1)
  IsEmpty()  — check if empty      O(1)
  Size()     — number of items     O(1)

Run this file:  go run examples/04_queues/main.go
*/
package main

import "fmt"

// ---------------------------------------------------------------------------
// Queue — backed by a linked list for O(1) enqueue and dequeue
// ---------------------------------------------------------------------------

type queueNode struct {
	data int
	next *queueNode
}

// Queue is a FIFO data structure. Items are added at tail and removed at head.
type Queue struct {
	head *queueNode
	tail *queueNode
	size int
}

// Enqueue adds an item to the back of the queue. O(1).
func (q *Queue) Enqueue(data int) {
	newNode := &queueNode{data: data}
	if q.tail != nil {
		q.tail.next = newNode
	}
	q.tail = newNode
	if q.head == nil {
		q.head = newNode
	}
	q.size++
}

// Dequeue removes and returns the front item. O(1).
// Returns 0 and false if the queue is empty.
func (q *Queue) Dequeue() (int, bool) {
	if q.head == nil {
		return 0, false
	}
	removed := q.head.data
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil // last item removed — clear tail too
	}
	q.size--
	return removed, true
}

// Peek returns the front item without removing it. O(1).
// Returns 0 and false if the queue is empty.
func (q *Queue) Peek() (int, bool) {
	if q.head == nil {
		return 0, false
	}
	return q.head.data, true
}

// IsEmpty reports whether the queue has no items.
func (q *Queue) IsEmpty() bool {
	return q.head == nil
}

// Size returns the number of items in the queue.
func (q *Queue) Size() int {
	return q.size
}

// ToSlice returns all items in FIFO order for easy comparison in tests.
func (q *Queue) ToSlice() []int {
	var result []int
	current := q.head
	for current != nil {
		result = append(result, current.data)
		current = current.next
	}
	return result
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
	fmt.Println("QUEUES — TESTS")
	fmt.Println("============================================================")

	// --- Basic enqueue / dequeue / peek ---
	fmt.Println("\n--- Enqueue / Dequeue / Peek ---")
	q := &Queue{}
	check("new queue is empty", q.IsEmpty(), true)
	check("size of new queue", q.Size(), 0)

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)
	check("size after 3 enqueues", q.Size(), 3)
	check("IsEmpty after enqueues", q.IsEmpty(), false)

	front, ok := q.Peek()
	check("peek returns 10 (first enqueued)", front, 10)
	check("peek ok = true", ok, true)
	check("size unchanged after peek", q.Size(), 3)

	val, ok2 := q.Dequeue()
	check("dequeue returns 10", val, 10)
	check("dequeue ok = true", ok2, true)
	check("size after dequeue = 2", q.Size(), 2)

	val2, _ := q.Dequeue()
	val3, _ := q.Dequeue()
	check("second dequeue = 20", val2, 20)
	check("third dequeue = 30", val3, 30)
	check("queue empty after 3 dequeues", q.IsEmpty(), true)

	// --- Empty queue edge cases ---
	fmt.Println("\n--- Empty queue edge cases ---")
	emptyQ := &Queue{}
	_, ok3 := emptyQ.Dequeue()
	check("dequeue from empty returns false", ok3, false)
	_, ok4 := emptyQ.Peek()
	check("peek from empty returns false", ok4, false)

	// --- FIFO order verification ---
	fmt.Println("\n--- FIFO order ---")
	q2 := &Queue{}
	for _, v := range []int{1, 2, 3, 4, 5} {
		q2.Enqueue(v)
	}
	// Items should come out in the same order they went in
	expected := []int{1, 2, 3, 4, 5}
	for i, exp := range expected {
		got, _ := q2.Dequeue()
		check(fmt.Sprintf("dequeue %d returns %d", i+1, exp), got, exp)
	}

	// --- ToSlice snapshot ---
	fmt.Println("\n--- ToSlice ---")
	q3 := &Queue{}
	for _, v := range []int{7, 14, 21} {
		q3.Enqueue(v)
	}
	checkSlice("ToSlice [7,14,21]", q3.ToSlice(), []int{7, 14, 21})

	// Dequeue one, verify snapshot updates
	q3.Dequeue()
	checkSlice("ToSlice after one dequeue", q3.ToSlice(), []int{14, 21})

	// --- Single element ---
	fmt.Println("\n--- Single element ---")
	q4 := &Queue{}
	q4.Enqueue(42)
	check("head and tail both point to 42", q4.head.data, 42)
	q4.Dequeue()
	check("head nil after removing only element", q4.head == nil, true)
	check("tail nil after removing only element", q4.tail == nil, true)

	// --- Interleaved enqueue / dequeue ---
	fmt.Println("\n--- Interleaved enqueue / dequeue ---")
	q5 := &Queue{}
	q5.Enqueue(1)
	q5.Enqueue(2)
	v1, _ := q5.Dequeue() // removes 1
	q5.Enqueue(3)
	v2, _ := q5.Dequeue() // removes 2
	v3, _ := q5.Dequeue() // removes 3
	check("interleaved: first out = 1", v1, 1)
	check("interleaved: second out = 2", v2, 2)
	check("interleaved: third out = 3", v3, 3)

	fmt.Println("\nAll queue tests complete.")
}
