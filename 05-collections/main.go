// =============================================================================
// LESSON 5 — Collections: slices and maps (your everyday data containers)
// =============================================================================
//
// RUN:  go run ./lessons/05-collections
//
// -----------------------------------------------------------------------------
// FIRST PRINCIPLES
// -----------------------------------------------------------------------------
//
// Two containers do 95% of the work in Go:
//
//   SLICE  -> an ordered, growable list.   Like Python's list / C++'s vector
//             / JavaScript's array. Written []T (a slice of T).
//
//   MAP    -> key/value lookup.            Like Python's dict / C++'s
//             unordered_map / JavaScript's object or Map. Written map[K]V.
//
// (There are also fixed-size "arrays" written [3]int, but in practice you reach
//  for slices almost every time. We'll keep arrays as a footnote.)

package main

import "fmt"

func main() {
	// =========================== SLICES ===================================

	// Create a slice with values:
	nums := []int{10, 20, 30}
	fmt.Println("nums:", nums, "len:", len(nums))

	// Index like any array. Indices start at 0.
	fmt.Println("first:", nums[0], "last:", nums[len(nums)-1])

	// GROW a slice with append. append RETURNS a new slice, so you must
	// assign it back. This trips up everyone once — do it, then it's muscle memory.
	nums = append(nums, 40)
	nums = append(nums, 50, 60) // can append several at once
	fmt.Println("after append:", nums)

	// Sub-slicing: nums[low:high] gives elements low..high-1 (high is EXCLUSIVE).
	fmt.Println("nums[1:3]:", nums[1:3]) // elements at index 1 and 2

	// RANGE: the idiomatic way to loop a slice. It yields index AND value.
	fmt.Println("looping with range:")
	for i, v := range nums {
		fmt.Printf("  index %d -> %d\n", i, v)
	}
	// If you don't need the index, use _ :   for _, v := range nums { ... }

	// =========================== MAPS =====================================

	// Make an empty map with make, then add keys:
	ages := make(map[string]int)
	ages["alice"] = 30
	ages["bob"] = 25

	// Or create it with values directly:
	scores := map[string]int{
		"math":    90,
		"physics": 82,
	}

	fmt.Println("alice's age:", ages["alice"])
	fmt.Println("math score:", scores["math"])

	// THE "comma ok" PATTERN — how to tell "key missing" from "value is zero".
	// Reading a missing key returns the zero value (0 for int), which is
	// ambiguous. The second result tells you if the key was actually present.
	if v, ok := scores["history"]; ok {
		fmt.Println("history:", v)
	} else {
		fmt.Println("no history score recorded")
	}

	delete(scores, "physics") // remove a key
	fmt.Println("scores after delete:", scores)

	// Range over a map yields key, value (ORDER IS RANDOM by design):
	for subject, score := range scores {
		fmt.Printf("  %s = %d\n", subject, score)
	}

	// -------------------------------------------------------------------------
	// ⚑ YOUR TURN — count word frequencies
	// -------------------------------------------------------------------------
	// Given this slice:
	//
	//     words := []string{"go", "rust", "go", "python", "go", "rust"}
	//
	// Build a  map[string]int  that counts how many times each word appears,
	// then print each word and its count. Expected counts:
	//     go=3  rust=2  python=1   (order will vary — that's fine)
	//
	// Hint: range over words; for each w do  counts[w]++
	//       (a missing key starts at 0, so ++ just works — no setup needed.)
	//
	// Re-run:  go run ./lessons/05-collections
}

// -----------------------------------------------------------------------------
// Stuck? One solution:
// -----------------------------------------------------------------------------
//
//	words := []string{"go", "rust", "go", "python", "go", "rust"}
//	counts := make(map[string]int)
//	for _, w := range words {
//		counts[w]++
//	}
//	for w, c := range counts {
//		fmt.Printf("%s=%d\n", w, c)
//	}
