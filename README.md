<img src="assets/logo.svg" alt="F" width="80">

[![Tests](https://github.com/thijsrijkers/f/actions/workflows/test.yml/badge.svg)](https://github.com/thijsrijkers/f/actions/workflows/test.yml)
 
F, also called F lang, is a small, Go like programming language that manages memory without a garbage collector. The goal is a language that is easy to read, easy to reason about, and fast, where you can understand how long every value lives just by looking at the code.
 
## Why this project exists
 
Most languages make you choose between two worlds. Languages like Go, Java and Python are simple to write because a garbage collector cleans up memory for you, but that collector runs in the background, needs extra memory and can pause your program at moments you cannot control. Languages like C, Zig and Rust give you full control without a collector, but they ask you to free memory by hand or to learn complex ownership rules.
 
F aims for the space in between, with lightness as one of its main goals. It should feel as simple as Go, while programs start instantly, use little memory and run with steady, predictable speed. That is why F has no garbage collector. Instead, memory is tied to functions and cleaned up automatically at moments you can see in the code, which keeps both the runtime and the programs built with it small and light.

## The core idea
 
Memory in F follows functions. Every function call gets its own memory area, and everything the function creates lives there. When the function ends, its whole memory area is freed at once.
 
The only values that survive are the ones a function returns. A returned value moves to the caller, and the caller becomes its new owner. When the caller ends, the value is freed as well, unless it is returned again.
 
Values you pass into a function are borrowed. The function can read and change them, but it cannot keep them, so they always stay with the function that created them.
 
```go
func loadUsers() []User {
    text := readFile("users.txt")   // lives in loadUsers
    users := parse(text)            // lives in loadUsers
    return users                    // moves to the caller
}                                    // text is freed here
 
func main() {
    users := loadUsers()            // main now owns users
    printAll(users)                 // printAll borrows users
}                                    // users is freed here
```
 
There is no garbage collector, no reference counting and no manual free. The lifetime of every value is visible in the structure of the code.
 
## How F is built
 
The F compiler translates F source code into C, and then uses an existing C compiler such as GCC or Clang to produce the final program. This gives F fast output and support for nearly every platform from day one, the same approach used by Nim.
 
The runtime is deliberately small, in the spirit of C and Rust. It contains startup code, a fast arena allocator, error handling for panics and, later on, a lightweight task scheduler.

## Development

Run `make` to see all commands. The most common ones:

```sh
make test   # run the tests
make lint   # go vet + formatting check
make fmt    # format all Go files
make ci     # lint + test, same as CI
```

All tests live in `tests/`, with example F programs in `tests/fixtures/`.

## Next steps

The first goal is a compiler that runs a tiny F program from start to finish, using only functions, integers, booleans, `if`, loops and `print`.

1. **CLI**: add `f run file.f`.
2. **Lexer**: turn text into tokens, keeping the line and column of each.
3. **Parser**: turn tokens into a small syntax tree (functions, `if`, `for`, `return`, expressions).
4. **Type checker**: only `int` and `bool`, with clear error locations.
5. **C output**: write C, compile it with `cc` and run the binary.
6. **Tests**: example `.f` programs with expected output, checked by `go test`.

Once a recursive `fib` runs from start to finish, the next step is strings, structs and arenas.
 
## Contributing
 
The project is young and the design is still open. Ideas, questions and criticism of the memory rules are especially welcome, since getting those rules right is the most important part of the project.
 
