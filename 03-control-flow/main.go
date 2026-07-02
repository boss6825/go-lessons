// =============================================================================
// LESSON 3 — Control flow: if, for, switch
// =============================================================================
//
// RUN:  go run ./lessons/03-control-flow
//
// -----------------------------------------------------------------------------
// FIRST PRINCIPLES — Go deliberately has FEWER ways to do things
// -----------------------------------------------------------------------------
//
// The big surprise coming from C++/Python/JS:
//
//   Go has exactly ONE loop keyword: `for`.
//   There is no `while`. There is no `do-while`. `for` does all of it.
//
// This is a theme in Go: one obvious way, less to memorize, easier to read
// other people's code. Let's see each construct.

package main

import "fmt"

func main() {
	// --- IF / ELSE ---
	// No parentheses around the condition (unlike C++). Braces are required.
	temp := 30
	if temp > 25 {
		fmt.Println("It's hot")
	} else if temp > 15 {
		fmt.Println("It's mild")
	} else {
		fmt.Println("It's cold")
	}

	// IF WITH AN INIT STATEMENT — a very common Go pattern.
	// You can run a short statement, then test its result. The variable `n`
	// only exists inside this if/else (tidy scoping).
	if n := len("golang"); n > 5 {
		fmt.Println("word is long, length =", n)
	} else {
		fmt.Println("word is short, length =", n)
	}

	// --- FOR, form 1: the classic three-part loop (like C++) ---
	//   init; condition; post
	sum := 0
	for i := 1; i <= 5; i++ {
		sum += i
	}
	fmt.Println("1+2+3+4+5 =", sum)

	// --- FOR, form 2: condition only = a "while" loop ---
	count := 3
	for count > 0 { // <- this is Go's "while count > 0"
		fmt.Println("countdown:", count)
		count--
	}

	// --- FOR, form 3: infinite loop, exit with break ---
	tries := 0
	for {
		tries++
		if tries == 2 {
			break // jump out of the loop
		}
	}
	fmt.Println("broke out after tries =", tries)
	// `continue` also exists: skip to the next iteration.

	// --- SWITCH ---
	// Cleaner than C++: NO `break` needed, cases don't fall through by default.
	day := 6
	switch day {
	case 0, 6: // one case can match several values
		fmt.Println("weekend")
	case 5:
		fmt.Println("almost weekend")
	default:
		fmt.Println("weekday")
	}

	// SWITCH with no value = a clean replacement for long if/else-if chains.
	score := 82
	switch {
	case score >= 90:
		fmt.Println("grade A")
	case score >= 80:
		fmt.Println("grade B")
	default:
		fmt.Println("grade C or below")
	}

	// -------------------------------------------------------------------------
	// ⚑ YOUR TURN — classic FizzBuzz (great for feeling control flow)
	// -------------------------------------------------------------------------
	// Loop i from 1 to 15 and for each i print:
	//   - "FizzBuzz" if i is divisible by BOTH 3 and 5
	//   - "Fizz"     if divisible by 3
	//   - "Buzz"     if divisible by 5
	//   - otherwise just the number i
	//
	// Hints: the remainder operator is %  (i%3 == 0 means "divisible by 3").
	//        Use a for loop + if/else if/else, OR a switch with no value.
	//
	// Re-run:  go run ./lessons/03-control-flow
}

// -----------------------------------------------------------------------------
// Stuck? One solution:
// -----------------------------------------------------------------------------
//
//	for i := 1; i <= 15; i++ {
//		switch {
//		case i%15 == 0:
//			fmt.Println("FizzBuzz")
//		case i%3 == 0:
//			fmt.Println("Fizz")
//		case i%5 == 0:
//			fmt.Println("Buzz")
//		default:
//			fmt.Println(i)
//		}
//	}
