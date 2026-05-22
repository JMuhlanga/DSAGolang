/*
Hash Tables — Key/Value Storage
=================================
A hash table stores data as key → value pairs and gives O(1) average-case
access for insert, lookup, and delete. In Go, the built-in map type is a
hash table.

How it works:
  Key        Hash Function      Slot/Bucket
  ─────       ────────────       ──────────
 "lasagna"  ──▶  hash()  ──▶   slot 2  │ 14.75  │
 "moussaka" ──▶  hash()  ──▶   slot 5  │ 21.15  │
 "sushi"    ──▶  hash()  ──▶   slot 8  │ 16.05  │

Collision — two keys hash to the same slot.
  "apple" ──▶ slot 3
  "grape" ──▶ slot 3  ← collision!
  Go's runtime resolves collisions internally via chaining/probing.

Run this file:  go run examples/05_hash_tables/main.go
*/
package main

import (
	"fmt"
	"sort"
)

// ---------------------------------------------------------------------------
// Basic map operations — demonstrating the Go map API
// ---------------------------------------------------------------------------

func demonstrateBasicOps() {
	fmt.Println("\n--- Basic Map Operations ---")

	// Create and populate
	prices := map[string]float64{}
	prices["lasagna"] = 14.75
	prices["moussaka"] = 21.15
	prices["sushi"] = 16.05
	fmt.Printf("  prices map: %v\n", sortedMapString(prices))

	// Lookup — always returns zero value for missing keys
	val := prices["lasagna"]
	fmt.Printf("  prices[\"lasagna\"] = %.2f\n", val)

	// Safe lookup — distinguishes missing from zero-value
	price, ok := prices["burger"]
	fmt.Printf("  prices[\"burger\"] = %.2f, ok = %v  (missing key)\n", price, ok)

	price2, ok2 := prices["sushi"]
	fmt.Printf("  prices[\"sushi\"]  = %.2f, ok = %v  (present key)\n", price2, ok2)

	// Update
	prices["lasagna"] = 15.50
	fmt.Printf("  After update: prices[\"lasagna\"] = %.2f\n", prices["lasagna"])

	// Delete
	delete(prices, "moussaka")
	_, stillThere := prices["moussaka"]
	fmt.Printf("  After delete: prices[\"moussaka\"] present = %v\n", stillThere)

	// Iterate (order is not guaranteed — we sort for stable output)
	fmt.Println("  Remaining items (sorted by key):")
	keys := make([]string, 0, len(prices))
	for k := range prices {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("    %s → %.2f\n", k, prices[k])
	}
}

// ---------------------------------------------------------------------------
// Nested maps
// ---------------------------------------------------------------------------

func demonstrateNestedMaps() {
	fmt.Println("\n--- Nested Maps ---")

	menu := map[string]map[string]float64{
		"breakfast": {"eggs": 3.50, "toast": 1.20},
		"dinner":    {"lasagna": 14.75, "sushi": 16.05},
	}

	fmt.Printf("  menu[\"dinner\"][\"lasagna\"] = %.2f\n", menu["dinner"]["lasagna"])
	fmt.Printf("  menu[\"breakfast\"][\"toast\"] = %.2f\n", menu["breakfast"]["toast"])

	// Add a new category
	menu["lunch"] = map[string]float64{"sandwich": 8.00}
	fmt.Printf("  menu[\"lunch\"][\"sandwich\"]  = %.2f\n", menu["lunch"]["sandwich"])
}

// ---------------------------------------------------------------------------
// Word frequency counter — a classic hash-table use case
// ---------------------------------------------------------------------------

func wordFrequency(words []string) map[string]int {
	freq := map[string]int{}
	for _, w := range words {
		freq[w]++ // if key is missing, Go initialises it to 0 before incrementing
	}
	return freq
}

func demonstrateWordFrequency() {
	fmt.Println("\n--- Word Frequency Counter ---")

	sentence := []string{"go", "is", "great", "go", "is", "fast", "go"}
	freq := wordFrequency(sentence)

	// Print in sorted order for stable output
	keys := make([]string, 0, len(freq))
	for k := range freq {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		fmt.Printf("  %-8s → %d\n", k, freq[k])
	}
}

// ---------------------------------------------------------------------------
// Two-sum problem — using a map for O(n) instead of O(n²) brute force
// ---------------------------------------------------------------------------

// TwoSum returns the indices of the two numbers that add up to target.
// Uses a map to store previously seen values for O(n) time.
func TwoSum(nums []int, target int) (int, int, bool) {
	seen := map[int]int{} // value → index
	for i, num := range nums {
		complement := target - num
		if j, found := seen[complement]; found {
			return j, i, true
		}
		seen[num] = i
	}
	return 0, 0, false
}

func demonstrateTwoSum() {
	fmt.Println("\n--- Two-Sum (O(n) via hash table) ---")

	nums := []int{2, 7, 11, 15}
	i, j, found := TwoSum(nums, 9) // 2 + 7 = 9
	fmt.Printf("  nums=%v target=9 → indices [%d, %d] found=%v\n", nums, i, j, found)

	i2, j2, found2 := TwoSum(nums, 26) // 11 + 15 = 26
	fmt.Printf("  nums=%v target=26 → indices [%d, %d] found=%v\n", nums, i2, j2, found2)

	_, _, notFound := TwoSum(nums, 100)
	fmt.Printf("  nums=%v target=100 → found=%v\n", nums, notFound)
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

func testMapOps() {
	fmt.Println("\n--- Map Operations Tests ---")

	m := map[string]int{}

	// insert
	m["a"] = 1
	m["b"] = 2
	check("insert a=1", m["a"], 1)
	check("insert b=2", m["b"], 2)
	check("length after 2 inserts", len(m), 2)

	// update
	m["a"] = 99
	check("update a=99", m["a"], 99)

	// safe lookup: present key
	val, ok := m["b"]
	check("safe lookup b: value=2", val, 2)
	check("safe lookup b: ok=true", ok, true)

	// safe lookup: missing key
	val2, ok2 := m["z"]
	check("safe lookup z: value=0 (zero value)", val2, 0)
	check("safe lookup z: ok=false", ok2, false)

	// delete
	delete(m, "a")
	_, stillThere := m["a"]
	check("key absent after delete", stillThere, false)
	check("length after delete", len(m), 1)

	// word frequency
	freq := wordFrequency([]string{"go", "go", "fast", "go"})
	check("word freq: go=3", freq["go"], 3)
	check("word freq: fast=1", freq["fast"], 1)

	// two-sum
	i, j, found := TwoSum([]int{3, 5, 2, 8}, 10) // 2 + 8 = 10
	check("two-sum found=true", found, true)
	check("two-sum index i=2", i, 2)
	check("two-sum index j=3", j, 3)

	_, _, notFound := TwoSum([]int{1, 2, 3}, 99)
	check("two-sum not found", notFound, false)
}

func sortedMapString(m map[string]float64) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	result := "{"
	for i, k := range keys {
		if i > 0 {
			result += " "
		}
		result += fmt.Sprintf("%s:%.2f", k, m[k])
	}
	return result + "}"
}

func main() {
	fmt.Println("============================================================")
	fmt.Println("HASH TABLES (MAPS) — TESTS & DEMONSTRATIONS")
	fmt.Println("============================================================")

	demonstrateBasicOps()
	demonstrateNestedMaps()
	demonstrateWordFrequency()
	demonstrateTwoSum()
	testMapOps()

	fmt.Println("\nAll hash table tests complete.")
}
