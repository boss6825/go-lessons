# Lesson 1 — Hello, Go: the shape of every program

Code: [`main.go`](./main.go) · Run: `go run ./lessons/01-hello`

## The big picture

Every Go program — from a one-file script to a production backend — is built
from the same three ingredients. Learn these once and you can read *any* Go
file.

## Concept 1: `package main`

```go
package main
```

A **package** is just a folder of Go files that belong together. Every `.go`
file must declare which package it's part of.

The name `main` is special: it tells the Go compiler "this package produces a
**runnable program**", not a library. If you name a package anything else
(e.g. `package mathutil`), Go treats it as code meant to be *imported* by
other programs, not run directly.

| Language | Equivalent idea |
|---|---|
| C++ | A `.cpp`/`.h` pair belongs to a translation unit / library |
| Python | A folder with `__init__.py` is a package/module |
| Go | `package main` = "build me into an executable" |

## Concept 2: `import`

```go
import "fmt"
```

`import` pulls in another package so you can use its exported (capitalized)
names. `fmt` is the standard library's formatting/printing package.

- C++ comparison: like `#include <iostream>`.
- Python comparison: like `import` + the builtin `print`.

**Gotcha:** if you import a package and never use anything from it, Go
**refuses to compile**. This is intentional — dead imports are a smell Go
forces you to clean up immediately instead of letting it rot.

## Concept 3: `func main()`

```go
func main() {
    // program starts here
}
```

This is the entry point, exactly like `int main()` in C++. When you run the
compiled binary (or `go run`), execution begins at the first line inside
`main()` and ends when it returns (or the program exits).

## Concept 4: Printing values

```go
fmt.Println("hello go")                 // adds a newline, space-separates args
fmt.Println("2 + 2 =", 2+2)             // multiple values, space-joined
fmt.Printf("Welcome, %s.\n", name)      // format string with verbs
```

- `Println` = "print line" — quick and simple, good for debugging.
- `Printf` = "print formatted" — like C's `printf`. `%s` = string, `%d` =
  integer, `\n` = newline (not added automatically, unlike `Println`).

## Concept 5: `:=` (a first taste)

```go
name := "learner"
```

`:=` declares a new variable **and** infers its type from the value on the
right, in one step. Lesson 2 covers this — and `var` — in full depth.

## What's different from C++ / Python (at a glance)

- No semicolons at line ends (the compiler inserts them for you).
- No header files — one package, potentially many files, no forward
  declarations needed.
- No manual memory management, but still compiled and statically typed —
  you get C++-level performance/safety with much less ceremony.
- No `return 0;` needed — reaching the end of `main()` successfully exits
  the program.
- **Unused variables are a compile error**, just like unused imports. Go
  treats "you wrote it but never used it" as a bug, not a warning.

## Try it yourself

See the "⚑ YOUR TURN" section at the bottom of `main.go`:
1. Print your own name.
2. Print `7 * 6 = 42` using a labeled `Println` or `Printf`.
3. Re-run with `go run ./lessons/01-hello` and confirm the new lines appear.

A worked solution is commented out at the bottom of the file if you get stuck.
