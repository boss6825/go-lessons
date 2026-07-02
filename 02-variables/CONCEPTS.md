# Lesson 2 — Variables, types, and constants

Code: [`main.go`](./main.go) · Run: `go run ./lessons/02-variables`

## The big picture

Go is statically typed like C++ (types are fixed and checked before the
program runs), but it can *infer* types like Python does at first glance.
The catch: once a variable's type is set, it can **never** change.

```python
# Python — type can change
x = 5
x = "hello"   # totally fine in Python
```

```go
// Go — type is fixed forever
x := 5
x = "hello"   // COMPILE ERROR: cannot use "hello" (string) as int value
```

## Concept 1: Two ways to declare a variable

```go
var a int = 10   // explicit: "declare a, an int, equal to 10"
var b = 20       // type inferred from the value (still an int)
c := 30          // short form — infers type, most common inside functions
var d int        // no value given -> gets the zero value (see below)
```

**Rule of thumb:** use `:=` inside functions (it's shorter and idiomatic).
Use `var` when you need a package-level variable (`:=` only works *inside*
functions) or when you want a zero-valued variable with no initializer.

## Concept 2: Zero values — no such thing as "garbage" in Go

Unlike C++, where an uninitialized `int` holds unpredictable memory garbage,
every Go type has a well-defined **zero value** the instant it's declared:

| Type | Zero value |
|---|---|
| `int` | `0` |
| `float64` | `0` |
| `string` | `""` (empty string) |
| `bool` | `false` |

This eliminates an entire category of undefined-behavior bugs you'd worry
about in C++.

## Concept 3: Explicit type conversion

```go
var n int = 9
var half float64 = float64(n) / 2   // must wrap n in float64(...)
```

Go **never** silently converts between types — no C++-style implicit
`int → float` promotion, no JavaScript-style `"5" + 5` coercion. You always
convert on purpose with `TypeName(value)`.

**Gotcha:** if you forget the conversion and write `n / 2` where `n` is an
`int`, you get **integer division**: `9 / 2 == 4`, not `4.5`.

## Concept 4: Constants

```go
const maxRetries = 3
const appName = "golearn"
```

`const` values are fixed at compile time and can never be reassigned.
Use them for values that are truly constant throughout the program's life
(limits, names, magic numbers you want named).

## Concept 5: `Printf` verb cheat-sheet

| Verb | Meaning |
|---|---|
| `%d` | integer |
| `%f` | float (fixed-point) |
| `%g` | compact float (trims trailing zeros) |
| `%s` | string |
| `%q` | quoted string (`"like this"`) |
| `%t` | bool |
| `%v` | the value in its default format — works on *any* type |
| `%T` | the value's type |
| `\n` / `\t` | newline / tab |

These verbs show up constantly, so it's worth bookmarking this table.

## Try it yourself

See the "⚑ YOUR TURN" section at the bottom of `main.go`:
1. Declare `age` (int, via `:=`) and a name (string).
2. Compute "dog years" as `float64(age) * 7` and print with `%.1f`.
3. Add a `const bornYear` and print a full sentence using `Printf`.

A worked solution is commented out at the bottom of the file if you get stuck.
