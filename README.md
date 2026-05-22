# DSA in Go

> **Data Structures & Algorithms** — the foundation of writing efficient, scalable code.
>
> - An **Algorithm** is a set of instructions that solve a problem.
> - A **Data Structure** holds and organises data so algorithms can work on it efficiently.
> - DSA helps you reason about *how fast* and *how much memory* your code uses — before it becomes a problem in production.

---

## Table of Contents

1. [Big O Notation](#big-o-notation)
2. [Linked Lists](#linked-lists)
3. [Stacks](#working-with-stacks)
4. [Queues](#working-with-queues)
5. [Hash Tables](#working-with-hash-tables)
6. [Trees & Graphs](#working-with-trees-and-graphs)
7. [Recursion & Dynamic Programming](#recursion--dynamic-programming)
8. [Linear Search & Binary Search](#linear-search--binary-search)
9. [Binary Search Tree (BST)](#binary-search-tree-bst)
10. [Depth-First Search (DFS)](#depth-first-search-dfs)
11. [Breadth-First Search (BFS)](#breadth-first-search-bfs)
12. [Sorting Algorithms](#sorting-algorithms)
13. [Complexity Cheat Sheet](#complexity-cheat-sheet)

---

## Big O Notation

Big O is a mathematical tool for describing how the **time or memory** an algorithm needs grows as the **input size (n)** grows. It always measures the **worst case**.

### Why not seconds or bytes?
The same code runs at different speeds on different hardware. Big O gives a hardware-independent measure.

### Common Complexities (best → worst)

```
Growth rate (n = input size)
──────────────────────────────────────────────────────────────
O(1)        ████  constant       — same cost regardless of n
O(log n)    ████░  logarithmic   — doubles input → +1 step
O(n)        ████████  linear     — cost grows with n
O(n log n)  ████████░  linearithmic — merge sort lives here
O(n²)       ████████████████  quadratic  — nested loops
O(2ⁿ)       ████████████████████████████████  exponential
──────────────────────────────────────────────────────────────
```

```
Operations
│
│                                         O(2ⁿ)
│                               O(n²)   ↗
│                         O(n log n) ↗
│                    O(n) ↗
│             O(log n) ↗
│  O(1) ──────────────────────────────────────────
└──────────────────────────────────────────────────── n (input size)
```

### Simplification Rules

| Rule | Example |
|------|---------|
| Drop constants | O(4 + 2n) → **O(n)** |
| Different inputs → different variables | O(n + m) stays **O(n + m)** |
| Drop smaller terms | O(n² + n) → **O(n²)** |

---

## Linked Lists

A linked list is a sequence of **nodes** connected by pointers. Unlike slices, nodes do **not** need to be in contiguous memory — each node stores data *and* a reference to the next node.

### Singly Linked List

```
HEAD                                        TAIL
 │
 ▼
┌──────┬──────┐   ┌──────┬──────┐   ┌──────┬──────┐
│  10  │  ──────▶ │  20  │  ──────▶ │  30  │  nil │
└──────┴──────┘   └──────┴──────┘   └──────┴──────┘
 Node 1              Node 2              Node 3
 (data | next)      (data | next)       (data | next)
```

### Doubly Linked List

```
HEAD                                                 TAIL
 │
 ▼
┌──────┬──────┬──────┐   ┌──────┬──────┬──────┐   ┌──────┬──────┬──────┐
│  nil │  10  │  ──────▶ │ ◀──  │  20  │  ──────▶ │ ◀──  │  30  │  nil │
└──────┴──────┴──────┘   └──────┴──────┴──────┘   └──────┴──────┴──────┘
 (prev | data | next)    (prev  | data | next)     (prev  | data | next)
```

### Key Properties

- **Head** — the first node (entry point).
- **Tail** — the last node; its `next` pointer is `nil`.
- Insertion/deletion at head or tail is **O(1)**.
- Search requires traversal → **O(n)**.

### Common Methods

| Method | Description |
|--------|-------------|
| `InsertAtBeginning()` | Prepend a new node at head — O(1) |
| `RemoveAtBeginning()` | Remove head node — O(1) |
| `InsertAtEnd()` | Append a new node at tail — O(1) with tail pointer |
| `RemoveAtEnd()` | Remove tail node — O(n) singly, O(1) doubly |
| `InsertAt(index)` | Insert at arbitrary position — O(n) |
| `RemoveAt(index)` | Remove at arbitrary position — O(n) |
| `Search(value)` | Traverse until value found — O(n) |

### Use Cases
- Web browser **back/forward** navigation
- Music playlist — previous/next track
- Foundation for stacks, queues, and graphs

---

## Working with Stacks

A stack follows **LIFO — Last In, First Out**. Think of a stack of plates: you can only add or remove from the top.

### Visual

```
        ┌──────────┐
push →  │   "cat"  │  ← top (peek here)
        ├──────────┤
        │   "dog"  │
        ├──────────┤
        │   "bird" │
        └──────────┘  ← bottom
           pop ↑
```

### Operations

| Operation | Action | Complexity |
|-----------|--------|------------|
| `Push(x)` | Add item to top | O(1) |
| `Pop()` | Remove & return top item | O(1) |
| `Peek()` | Read top item (no removal) | O(1) |
| `IsEmpty()` | Check if stack is empty | O(1) |

### Real-World Applications

```
Undo/Redo (text editor):
  Type "H" → push "H"
  Type "i" → push "i"
  Ctrl+Z   → pop  "i"   (undone)

Symbol Checker: ( [ { } ] )
  push opening: ( → stack: [(]
  push opening: [ → stack: [(, []
  close with ]: pop [ → matched ✓
  close with ): pop ( → matched ✓

Function Call Stack:
  main() calls foo() calls bar()
  push: [main, foo, bar]
  bar returns → pop: [main, foo]
  foo returns → pop: [main]
```

### Go Implementation

```go
// Go's standard library has no built-in stack, but a slice works perfectly.
stack := []string{}
stack = append(stack, "first")   // push
stack = append(stack, "second")  // push
top := stack[len(stack)-1]       // peek
stack = stack[:len(stack)-1]     // pop
fmt.Println(top)                 // → "second"  (LIFO)
```

---

## Working with Queues

A queue follows **FIFO — First In, First Out**. Like a checkout line: first person to join is first to be served.

### Visual

```
  enqueue (add) ──▶                    ──▶ dequeue (remove)
                  ┌────┬────┬────┬────┐
  TAIL ──▶        │ D  │ C  │ B  │ A  │        ◀── HEAD
                  └────┴────┴────┴────┘
              added last              added first (leaves first)
```

### Queue Variants

```
Simple Queue:      A → B → C → D       (FIFO)

Double-Ended (Deque):
  ◀── add/remove ──[ A, B, C, D ]── add/remove ──▶

Circular Queue:    ┌─▶ A → B → C → D ─┐
                   └───────────────────┘
                   (wraps around, fixed buffer)

Priority Queue:    [ (HIGH, A), (MED, B), (LOW, C) ]
                   highest priority always dequeued first
```

### Operations

| Operation | Action | Complexity |
|-----------|--------|------------|
| `Enqueue(x)` | Add item to tail | O(1) |
| `Dequeue()` | Remove & return head item | O(1) |
| `Peek()` | Read head item | O(1) |
| `IsEmpty()` | Check if empty | O(1) |
| `Size()` | Number of items | O(1) |

### Use Cases
- **Printer job scheduling** — documents print in order received
- **E-ticket order processing**
- **BFS graph traversal**
- Taxi / ride-sharing request queues

### Go Implementation

```go
// A slice used as a queue (dequeue from front is O(n); for O(1) use a linked list).
queue := []string{}
queue = append(queue, "first")    // enqueue
queue = append(queue, "second")   // enqueue
front := queue[0]                 // peek
queue = queue[1:]                 // dequeue
fmt.Println(front)                // → "first"  (FIFO)
```

---

## Working with Hash Tables

A hash table stores data as **key → value** pairs. In Go, this is a **map**.

### How It Works

```
  Key        Hash Function      Slot/Bucket
  ─────       ────────────       ──────────
 "lasagna"  ──▶  hash()  ──▶   slot 2  │ 14.75  │
 "moussaka" ──▶  hash()  ──▶   slot 5  │ 21.15  │
 "sushi"    ──▶  hash()  ──▶   slot 8  │ 16.05  │

 Internal array:
 ┌────┬────┬────────┬────┬────┬─────────┬────┬────┬───────┐
 │    │    │  14.75 │    │    │  21.15  │    │    │ 16.05 │
 └────┴────┴────────┴────┴────┴─────────┴────┴────┴───────┘
   0    1      2      3    4      5       6    7      8
```

### Collision

When two keys hash to the same slot, a **collision** occurs and must be resolved (e.g. chaining or open addressing).

```
 "apple" ──▶ slot 3
 "grape" ──▶ slot 3  ← collision!

 Chaining resolution:
 slot 3: ["apple": 1.20] → ["grape": 0.80] → nil
```

### Go Map Operations

| Operation | Syntax | Complexity |
|-----------|--------|------------|
| Create empty | `m := map[string]float64{}` | O(1) |
| Insert / update | `m["key"] = val` | O(1) avg |
| Lookup | `val := m["key"]` | O(1) avg |
| Safe lookup | `val, ok := m["key"]` | O(1) avg |
| Delete key | `delete(m, "key")` | O(1) avg |
| Key exists? | `_, ok := m["key"]; ok` | O(1) avg |
| Iterate | `for k, v := range m` | O(n) |

### Nested Map

```go
menu := map[string]map[string]float64{
    "breakfast": {"eggs": 3.50, "toast": 1.20},
    "dinner":    {"lasagna": 14.75, "sushi": 16.05},
}
fmt.Println(menu["dinner"]["lasagna"])   // → 14.75
```

---

## Working with Trees and Graphs

### Trees

A tree is a **hierarchical** node-based structure. Every node can link to multiple child nodes.

```
              ┌───┐
              │ A │   ← Root (Level 0)
              └─┬─┘
        ┌───────┴───────┐
       ┌┴──┐          ┌──┴┐
       │ B │          │ C │  ← Level 1
       └─┬─┘          └──┬┘
     ┌───┴───┐           │
    ┌┴──┐  ┌──┴┐       ┌──┴┐
    │ D │  │ E │       │ F │  ← Level 2 (Leaves)
    └───┘  └───┘       └───┘

  A is the parent of B and C.
  B is the parent of D and E.
  D, E, F are leaf nodes (no children).
```

### Binary Tree

Each node has **at most 2 children** (left and right).

```
           ┌───┐
           │ 5 │
           └─┬─┘
       ┌─────┴─────┐
      ┌┴──┐       ┌──┴┐
      │ 3 │       │ 8 │
      └─┬─┘       └──┬┘
    ┌───┴──┐      ┌───┴──┐
   ┌┴─┐  ┌─┴┐  ┌──┴┐  ┌──┴┐
   │2 │  │4 │  │ 7 │  │ 9 │
   └──┘  └──┘  └───┘  └───┘
```

### Tree Use Cases
- File system hierarchy
- HTML/DOM document structure
- Chess move analysis
- Search & sort algorithms

### Graphs

A graph is a set of **vertices (nodes)** connected by **edges**. Trees are a special type of graph.

```
Undirected Graph:              Directed Graph (Digraph):
                               
  A ──── B                       A ──▶ B
  │    ╱ │                       │     │
  │  ╱   │                       ▼     ▼
  │╱     │                       C ──▶ D
  C ──── D                       
                               
Weighted Graph:
  A ──5── B
  │       │
  3       7
  │       │
  C ──2── D
  Edges carry a numeric cost (distance, time, etc.)
```

### Trees vs Graphs

| Property | Tree | Graph |
|----------|------|-------|
| Cycles | Not allowed | Allowed |
| Connectivity | All nodes connected | Can have isolated nodes |
| Direction | One root, parent→child | Flexible (directed / undirected) |
| Edge count | Exactly n−1 for n nodes | Any number |

### Graph Use Cases
- Social network relationships (friends, follows, likes)
- GPS route optimisation (weighted directed graph)
- Graph databases
- Search & sort algorithms

```go
// Adjacency list representation in Go
graph := map[string][]string{
    "A": {"B", "C"},
    "B": {"A", "D"},
    "C": {"A"},
    "D": {"B"},
}
```

---

## Recursion & Dynamic Programming

### Recursion

A function that **calls itself** to solve a smaller version of the same problem.

```
factorial(4)
  └── 4 * factorial(3)
            └── 3 * factorial(2)
                      └── 2 * factorial(1)
                                └── 1  ← BASE CASE (stops here)
                      returns 2 * 1 = 2
            returns 3 * 2 = 6
  returns 4 * 6 = 24
```

```
Call Stack (memory):
┌──────────────┐
│ factorial(1) │  ← top
├──────────────┤
│ factorial(2) │
├──────────────┤
│ factorial(3) │
├──────────────┤
│ factorial(4) │  ← bottom
└──────────────┘
 Functions unwind (pop) once base case is reached.
```

**Rules:**
1. Define a **base case** — the condition that stops recursion.
2. Every recursive call must move **closer** to the base case.
3. Without a base case → infinite recursion → stack overflow.

### Dynamic Programming (DP)

An optimisation technique that avoids **recomputing** the same subproblem multiple times.

```
Fibonacci without DP (exponential — lots of repeated work):

fib(5)
├── fib(4)
│   ├── fib(3)
│   │   ├── fib(2) ← computed again
│   │   └── fib(1)
│   └── fib(2)     ← computed again
└── fib(3)         ← computed again
    ├── fib(2)     ← computed again
    └── fib(1)

Fibonacci with Memoisation (linear):
  Cache: { 0:0, 1:1, 2:1, 3:2, 4:3, 5:5 }
  Each subproblem solved once → O(n)
```

DP applies when:
- Problem splits into overlapping subproblems.
- Subproblem solutions can be **cached (memoised)** for reuse.

---

## Linear Search & Binary Search

### Linear Search

Scan each element one by one until the target is found.

```
Slice:  [3, 7, 1, 9, 4, 6]    Target: 9

Step 1: 3 == 9? No
Step 2: 7 == 9? No
Step 3: 1 == 9? No
Step 4: 9 == 9? Yes ✓ → return index 3

Complexity: O(n)  — worst case scans every element
```

### Binary Search

Works only on **sorted** slices. Repeatedly halves the search space.

```
Sorted:  [1, 3, 4, 6, 7, 9, 11, 15]    Target: 7

         lo              hi
         ↓               ↓
Step 1: [1, 3, 4, 6, 7, 9, 11, 15]
                    ↑
                   mid = 6  →  6 < 7, move lo right

              lo         hi
              ↓           ↓
Step 2: [7, 9, 11, 15]
              ↑
             mid = 9  →  9 > 7, move hi left

         lo hi
          ↓ ↓
Step 3: [7]
          ↑
         mid = 7  → Found ✓

Complexity: O(log n) — input doubles → only 1 extra step needed
```

| Algorithm | Best | Average | Worst | Requirement |
|-----------|------|---------|-------|-------------|
| Linear Search | O(1) | O(n) | O(n) | None |
| Binary Search | O(1) | O(log n) | O(log n) | Sorted slice |

---

## Binary Search Tree (BST)

A BST is a binary tree with an ordering rule:

```
  LEFT subtree values < node value < RIGHT subtree values

              ┌────┐
              │ 50 │
              └──┬─┘
        ┌────────┴────────┐
       ┌┴───┐           ┌──┴─┐
       │ 30 │           │ 70 │
       └─┬──┘           └──┬─┘
      ┌──┴──┐           ┌──┴──┐
    ┌─┴─┐ ┌─┴─┐       ┌─┴─┐ ┌─┴─┐
    │20 │ │40 │       │60 │ │80 │
    └───┘ └───┘       └───┘ └───┘

  Search 60: 60 > 50 → go right
             60 < 70 → go left
             60 == 60 → Found ✓
```

### BST Operations Complexity

| Operation | Average | Worst (unbalanced) |
|-----------|---------|-------------------|
| Search | O(log n) | O(n) |
| Insert | O(log n) | O(n) |
| Delete | O(log n) | O(n) |

### Deletion Cases

```
Case 1 — No children (leaf node):
  Delete 20 → simply remove it.

Case 2 — One child:
  Delete 30 (has only right child 40):
  Connect parent (50) directly to 40.

Case 3 — Two children:
  Delete 50 (has both 30 and 70):
  Find successor (smallest value in right subtree = 60).
  Replace 50 with 60.

  ┌────┐          ┌────┐
  │ 50 │  ──▶     │ 60 │
  └──┬─┘          └──┬─┘
  (30)(70)        (30)(70)
```

### Use Cases
- Ordered data storage (auto-sorted on insert)
- Dynamic sets and lookup tables
- Priority queues
- Foundation for AVL trees, Red-Black trees

---

## Depth-First Search (DFS)

DFS explores **as deep as possible** along each branch before backtracking. Uses a **stack** (explicit or call stack via recursion).

### Binary Tree Traversal Orders

```
Tree:
           ┌───┐
           │ 1 │
           └─┬─┘
         ┌───┴───┐
        ┌┴──┐  ┌──┴┐
        │ 2 │  │ 3 │
        └─┬─┘  └───┘
       ┌──┴──┐
      ┌┴──┐ ┌─┴┐
      │ 4 │ │5 │
      └───┘ └──┘

In-order   (L → Node → R): 4, 2, 5, 1, 3   ← gives sorted output on BST
Pre-order  (Node → L → R): 1, 2, 4, 5, 3   ← used to copy/serialize tree
Post-order (L → R → Node): 4, 5, 2, 3, 1   ← used to delete tree / postfix
```

### DFS on Graphs

```
Graph:
  A ── B ── D
  │    │
  C    E

DFS from A (visited set prevents revisiting cycles):

  Start: A  → visited: {A}
  Visit: B  → visited: {A, B}
  Visit: D  → visited: {A, B, D}  (dead end, backtrack)
  Visit: E  → visited: {A, B, D, E}  (dead end, backtrack)
  Visit: C  → visited: {A, B, D, E, C}

  Result order: A → B → D → E → C
```

| Metric | Value |
|--------|-------|
| BST complexity | O(n) |
| Graph complexity | O(V + E) — V vertices, E edges |
| Data structure used | Stack / Recursion |

---

## Breadth-First Search (BFS)

BFS explores **level by level** — all neighbours of a node before going deeper. Uses a **queue**.

### BFS on a Tree

```
Tree:
           ┌───┐
           │ A │   Level 0
           └─┬─┘
         ┌───┴───┐
        ┌┴──┐  ┌──┴┐
        │ B │  │ C │  Level 1
        └─┬─┘  └───┘
       ┌──┴──┐
      ┌┴──┐ ┌─┴┐
      │ D │ │ E│  Level 2
      └───┘ └──┘

BFS order: A → B → C → D → E
           └─── visits all of level 1 before level 2 ───┘
```

### BFS on a Graph

```
Graph:
  1 ── 2 ── 4
  │    │
  3    5

BFS from 1:
  Queue: [1]      → visit 1
  Queue: [2, 3]   → visit 2, 3
  Queue: [3, 4, 5]→ visit 3 → enqueue 4, 5
  Queue: [4, 5]   → visit 4, 5

  Result: 1 → 2 → 3 → 4 → 5
```

### BFS vs DFS Comparison

```
         BFS                          DFS
         ───                          ───
Strategy: Expand wide (level by level) Dive deep (one path at a time)
Structure: Queue                       Stack / Recursion
Best for:  Shortest path in unweighted  Solving mazes, cycle detection
           graphs, nearby targets       distant targets
Memory:    More (stores whole frontier) Less (stores current path)

BFS applications:
  • Web crawling
  • GPS shortest path (unweighted)
  • Social network: people within N connections

DFS applications:
  • Maze solving
  • Detecting cycles in graphs
  • Topological sort
```

---

## Sorting Algorithms

### Bubble Sort

Compare adjacent pairs; swap if out of order. Repeat until no swaps needed.

```
Pass 1:  [5, 3, 8, 1, 2]
          ↕ swap       → [3, 5, 8, 1, 2]
             (no swap) → [3, 5, 8, 1, 2]
                  ↕    → [3, 5, 1, 8, 2]
                     ↕ → [3, 5, 1, 2, 8]  ← 8 bubbles to end ✓

Pass 2:  [3, 5, 1, 2, |8]
...continues until sorted: [1, 2, 3, 5, 8]
```

### Selection Sort

Find the minimum in the unsorted portion; place it at the start.

```
[5, 3, 8, 1, 2]
 ─────────────── find min=1, swap with index 0
[1, | 3, 8, 5, 2]
     ─────────── find min=2, swap with index 1
[1, 2, | 8, 5, 3]
        ──────── find min=3, swap with index 2
[1, 2, 3, | 5, 8]
           ───── find min=5, swap with index 3
[1, 2, 3, 5, 8]  ✓
```

### Insertion Sort

Build a sorted portion by inserting each new element into its correct position.

```
[5, 3, 8, 1, 2]
 ↑ sorted
[5 | 3, 8, 1, 2]  → insert 3: 3 < 5 → shift 5 right
[3, 5 | 8, 1, 2]  → insert 8: 8 > 5 → stays
[3, 5, 8 | 1, 2]  → insert 1: shift 8,5,3 right
[1, 3, 5, 8 | 2]  → insert 2: shift 8,5,3 right
[1, 2, 3, 5, 8]   ✓
```

### Merge Sort

Divide and conquer: split slice in half recursively, then merge sorted halves.

```
         [5, 3, 8, 1, 2]
              ↙       ↘
      [5, 3, 8]       [1, 2]
        ↙   ↘           ↙  ↘
    [5, 3]  [8]       [1]  [2]
     ↙  ↘
   [5]  [3]
     ↖ merge
      [3, 5]
         ↖ merge with [8]
          [3, 5, 8]
                    ↖ merge with [1, 2]
              [1, 2, 3, 5, 8]  ✓
```

### Quick Sort

Pick a **pivot**, partition slice (smaller left, larger right), recurse on both halves.

```
[5, 3, 8, 1, 2]   pivot = 5

  Elements < 5 → [3, 1, 2]
  Pivot         → [5]
  Elements > 5  → [8]

Recurse on [3, 1, 2]:
  pivot = 3
  [1, 2] + [3] + []  → [1, 2, 3]

Final: [1, 2, 3] + [5] + [8] = [1, 2, 3, 5, 8]  ✓
```

---

## Complexity Cheat Sheet

### Sorting Algorithms

| Algorithm | Best | Average | Worst | Space | Stable? |
|-----------|------|---------|-------|-------|---------|
| Bubble Sort | Ω(n) | Θ(n²) | O(n²) | O(1) | Yes |
| Selection Sort | Ω(n²) | Θ(n²) | O(n²) | O(1) | No |
| Insertion Sort | Ω(n) | Θ(n²) | O(n²) | O(1) | Yes |
| Merge Sort | Ω(n log n) | Θ(n log n) | O(n log n) | O(n) | Yes |
| Quick Sort | Ω(n log n) | Θ(n log n) | O(n²) | O(log n) | No |

### Data Structures

| Structure | Access | Search | Insert | Delete | Space |
|-----------|--------|--------|--------|--------|-------|
| Slice | O(1) | O(n) | O(n) | O(n) | O(n) |
| Singly Linked List | O(n) | O(n) | O(1)* | O(1)* | O(n) |
| Stack (LIFO) | O(n) | O(n) | O(1) | O(1) | O(n) |
| Queue (FIFO) | O(n) | O(n) | O(1) | O(1) | O(n) |
| Map (Hash Table) | N/A | O(1) avg | O(1) avg | O(1) avg | O(n) |
| BST (balanced) | O(log n) | O(log n) | O(log n) | O(log n) | O(n) |
| BST (unbalanced) | O(n) | O(n) | O(n) | O(n) | O(n) |

*At head/tail with a known pointer.

### Search Algorithms

| Algorithm | Best | Average | Worst | Requirement |
|-----------|------|---------|-------|-------------|
| Linear Search | O(1) | O(n) | O(n) | None |
| Binary Search | O(1) | O(log n) | O(log n) | Sorted slice |
| BFS | O(1) | O(V+E) | O(V+E) | Graph/Tree |
| DFS | O(1) | O(V+E) | O(V+E) | Graph/Tree |

---

## Running the Examples

Each example lives in its own directory and can be run standalone:

```bash
go run examples/01_big_o_notation/main.go
go run examples/02_linked_list/main.go
# ... and so on
```

Or run all at once from the project root (requires Go 1.21+):

```bash
for dir in examples/*/; do go run "$dir"; done
```
