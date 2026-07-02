// =============================================================================
// LESSON 2 — Variables, types, and constants
// =============================================================================
//
// RUN:  go run ./lessons/02-variables
//
// -----------------------------------------------------------------------------
// FIRST PRINCIPLES — how Go thinks about "a value with a name"
// -----------------------------------------------------------------------------
//
// In Python:  x = 5        (type is figured out at runtime, can change)
// In C++:     int x = 5;   (type is fixed, written by you)
// In Go:      both styles, but the type is ALWAYS fixed once set.
//
// Two ways to make a variable:
//
//   var x int = 5     // explicit: "declare x, an int, equal to 5"
//   y := 5            // short form: ":=" lets Go INFER the type (still an int!)
//
// The ':=' form only works INSIDE a function. At package level you must use var.
// Once y is an int, it is an int forever — you can't later do y = "hello".
// That strictness is the whole point: the compiler catches mistakes for you.

package main

import "fmt"

func main() {
	// --- Declaring variables, four flavors ---
	var a int = 10    // explicit type + value
	var b = 20        // type inferred from the value (still int)
	c := 30           // short form, the one you'll use most
	var d int         // no value given -> gets the ZERO VALUE (see below)

	fmt.Println("a, b, c, d =", a, b, c, d)

	// --- ZERO VALUES: Go never leaves a variable as "garbage" ---
	// Unlike C++ (where an uninitialized int is undefined), Go gives every
	// type a sensible default the moment it's declared:
	//   int     -> 0
	//   float64 -> 0
	//   string  -> ""   (empty string)
	//   bool    -> false
	var (
		count   int
		ratio   float64
		label   string
		enabled bool
	)
	fmt.Printf("zero values: count=%d ratio=%g label=%q enabled=%t\n",
		count, ratio, label, enabled)

	// --- The basic types you'll use daily ---
	var pi float64 = 3.14159
	var greeting string = "hi"
	var ok bool = true
	fmt.Println(pi, greeting, ok)

	// --- TYPE CONVERSION must be EXPLICIT ---
	// Go will NOT silently mix types (no surprise int->float promotion like C++,
	// no "5" + 5 weirdness like JavaScript). You convert on purpose:
	var n int = 9
	var half float64 = float64(n) / 2 // must wrap n in float64(...)
	fmt.Println("9 / 2 as float =", half)

	// If you wrote `float64(n) / 2` without the conversion, i.e. `n / 2`,
	// you'd get 4 (integer division). Try it later to feel the difference.

	// --- CONSTANTS: values fixed at compile time, can't change ---
	const maxRetries = 3
	const appName = "golearn"
	fmt.Printf("%s allows %d retries\n", appName, maxRetries)

	// --- Printf VERBS cheat-sheet (you'll reuse these forever) ---
	//   %d  integer        %f  float        %g  compact float
	//   %s  string         %q  quoted string "like this"
	//   %t  bool           %v  the value in a default format (works on anything)
	//   %T  the TYPE of the value   \n newline   \t tab
	fmt.Printf("%v has type %T\n", pi, pi)

	// -------------------------------------------------------------------------
	// ⚑ YOUR TURN
	// -------------------------------------------------------------------------
	// 1) Declare your age as an int (use :=) and a name as a string.
	// 2) Compute and print, as a float64, your age in "dog years" (age * 7),
	//    but make the result a float64 with one decimal (use %.1f in Printf).
	//      Hint: float64(age) * 7   then print with %.1f
	// 3) Make a const named bornYear and print:  <name> is <age> years old.
	//
	// Re-run:  go run ./lessons/02-variables
}

// -----------------------------------------------------------------------------
// Stuck? One solution:
// -----------------------------------------------------------------------------
//
//	age := 25
//	myName := "Arpit"
//	dogYears := float64(age) * 7
//	const bornYear = 2001
//	fmt.Printf("%s is %d years old (%.1f in dog years)\n", myName, age, dogYears)
