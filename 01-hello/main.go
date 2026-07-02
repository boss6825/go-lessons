// =============================================================================
// LESSON 1 — Hello, Go: the shape of every program
// =============================================================================
//
// HOW TO RUN THIS FILE (do this first, see it work, THEN read):
//
//     go run ./lessons/01-hello
//
// (Run that from the project root: C:\Users\arpit\Projects\New folder)
//
// -----------------------------------------------------------------------------
// FIRST PRINCIPLES — what is a Go program made of?
// -----------------------------------------------------------------------------
//
// You already know C++ and Python, so I'll teach by comparison.
//
//   Go is COMPILED and STATICALLY TYPED, like C++.
//     -> Types are checked before the program runs. A whole class of bugs is
//        caught at compile time, not at 3am in production.
//   But Go FEELS as light as Python.
//     -> No header files, no manual memory management, garbage collected,
//        fast compiles. You write, you run, almost instantly.
//
// Three rules that are true of EVERY Go file:
//
//   1) Every file starts with `package <name>`.
//      A "package" is just a folder of code that belongs together.
//      The SPECIAL package name `main` means: "this builds into a runnable
//      program." (Library packages have other names; more on that later.)
//
//   2) `import` pulls in other packages. "fmt" is the standard library's
//      formatting/printing package (think Python's print + format strings,
//      or C++'s <iostream>).
//
//   3) `func main()` is the entry point — exactly like `int main()` in C++.
//      When you run the program, Go calls main() and that's where life begins.
//
// Notice what's MISSING vs C++: no semicolons at line ends, no `#include`,
// no `return 0`. Go's compiler and the `gofmt` tool handle the fuss for you.

package main

import "fmt"

func main() {
	// Println = "print line": writes its arguments and adds a newline.
	fmt.Println("hello go")

	// You can pass several values; Go separates them with spaces.
	fmt.Println("2 + 2 =", 2+2)

	// Printf = "print formatted". %s = string, %d = integer, \n = newline.
	// (Just like C's printf, which you've likely seen in C++.)
	name := "learner" // ':=' declares AND assigns. More on this in Lesson 2.
	fmt.Printf("Welcome, %s. You ran your first Go program.\n", name)

	// -------------------------------------------------------------------------
	// ⚑ YOUR TURN
	// -------------------------------------------------------------------------
	// 1) Add a line that prints your actual name.
	// 2) Add a line that prints the result of 7 * 6 with a label, e.g.:
	//        7 * 6 = 42
	// 3) Re-run:  go run ./lessons/01-hello
	//
	// Expected output should now include your two new lines.
	//
	// GOTCHA you'll hit eventually: if you `import` a package and never use it,
	// or declare a variable and never use it, Go REFUSES to compile. This is
	// intentional — unused code is dead weight. Surprising at first, freeing later.
}

// -----------------------------------------------------------------------------
// Stuck? One possible solution (uncomment to compare, or just peek):
// -----------------------------------------------------------------------------
//
//	fmt.Println("My name is Arpit")
//	fmt.Println("7 * 6 =", 7*6)
