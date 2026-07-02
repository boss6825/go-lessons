// =============================================================================
// LESSON 4 — Functions, and the famous Go error pattern
// =============================================================================
//
// RUN:  go run ./lessons/04-functions-errors
//
// This is the MOST IMPORTANT lesson for writing real Go (including backends).
// If you understand this page, you understand the heart of Go's style.
//
// -----------------------------------------------------------------------------
// FIRST PRINCIPLES — functions can return MORE THAN ONE value
// -----------------------------------------------------------------------------
//
// In C++/Python you usually return one thing (or pack many into a struct/tuple).
// In Go, returning two or three values is normal and idiomatic. The single
// most common pattern is returning  (result, error):
//
//     value, err := doSomething()
//     if err != nil {
//         // it failed — handle it here
//     }
//     // it worked — use value
//
// Go has NO exceptions/try-catch for normal errors. Instead, a function that
// might fail RETURNS an error value as its last result, and the caller checks
// it. Errors are just values you pass around. This makes failure paths visible
// and impossible to ignore by accident.

package main

import (
	"errors"
	"fmt"
)

// A plain function. Syntax:  func name(params) returnType { ... }
// Note the type comes AFTER the name (opposite of C++: `int add` -> `add ... int`).
func add(x int, y int) int {
	return x + y
}

// When params share a type, you can write it once: (x, y int).
// This returns TWO values: the area and the perimeter.
func rectangle(w, h int) (int, int) {
	return w * h, 2 * (w + h)
}

// The (result, error) idiom. `error` is a built-in type.
// We return a real error when the operation can't be done.
func divide(a, b float64) (float64, error) {
	if b == 0 {
		// errors.New builds a simple error from a message.
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil // nil = "no error", the all-clear signal
}

// fmt.Errorf is like Printf but builds an error — use it to include context.
func sqrtChecked(x float64) (float64, error) {
	if x < 0 {
		return 0, fmt.Errorf("cannot sqrt a negative number: %g", x)
	}
	// (using a tiny manual sqrt to avoid importing math just yet)
	guess := x
	for i := 0; i < 20; i++ {
		guess = (guess + x/guess) / 2
	}
	return guess, nil
}

func main() {
	fmt.Println("add(3, 4) =", add(3, 4))

	// Receiving two return values at once:
	area, perim := rectangle(4, 5)
	fmt.Printf("rectangle 4x5 -> area=%d perimeter=%d\n", area, perim)

	// The core loop: call, then immediately check err.
	q, err := divide(10, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("10 / 2 =", q)
	}

	// Now the failing case:
	_, err = divide(10, 0) // '_' means "I don't care about this return value"
	if err != nil {
		fmt.Println("error:", err) // prints: cannot divide by zero
	}

	// Errorf with context:
	r, err := sqrtChecked(2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("sqrt(2) ≈ %.5f\n", r)
	}
	if _, err := sqrtChecked(-1); err != nil {
		fmt.Println("error:", err)
	}

	// -------------------------------------------------------------------------
	// ⚑ YOUR TURN
	// -------------------------------------------------------------------------
	// Write a function with this signature:
	//
	//     func parseAge(years int) (int, error)
	//
	// Rules:
	//   - if years < 0  -> return 0 and an error "age cannot be negative"
	//   - if years > 150 -> return 0 and an error like "age 999 is unrealistic"
	//                       (use fmt.Errorf so the number appears in the message)
	//   - otherwise      -> return years and nil
	//
	// Then in main, call it with -5, with 999, and with 30, and print the
	// result or the error for each (use the call-then-check pattern above).
	//
	// Re-run:  go run ./lessons/04-functions-errors
}

// -----------------------------------------------------------------------------
// Stuck? One solution (put the function at package level, like the others):
// -----------------------------------------------------------------------------
//
//	func parseAge(years int) (int, error) {
//		if years < 0 {
//			return 0, errors.New("age cannot be negative")
//		}
//		if years > 150 {
//			return 0, fmt.Errorf("age %d is unrealistic", years)
//		}
//		return years, nil
//	}
//
//	// in main:
//	for _, a := range []int{-5, 999, 30} {
//		if v, err := parseAge(a); err != nil {
//			fmt.Println("error:", err)
//		} else {
//			fmt.Println("ok, age =", v)
//		}
//	}
