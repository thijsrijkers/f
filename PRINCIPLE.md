# Principles of F
 
This document describes how F should work and how it should be built. It is the reference for every design decision. When a new feature is proposed, it should fit these principles, or the principles should be changed on purpose and written down here.
 
## Guiding values
 
F values clarity above cleverness. A reader should be able to tell, by looking at a function, which values it creates, which values it borrows and which values it hands back. There should be no hidden work happening in the background, no surprise pauses and no rules that only the compiler understands.
 
F also values a small runtime. The program you write should be almost everything that runs. Anything the runtime does must be simple enough to explain in a few sentences.
 
Above all, F aims for lightness. Programs should start instantly, use as little memory as possible and run without unexpected pauses. This is the main reason F has no garbage collector. A collector brings extra memory use, background work and pauses that the programmer cannot predict or control, which goes against everything F wants to be. Every feature added to the language should be judged by whether it keeps F light.
 
## Memory rules
 
The memory model is the heart of F. It rests on five rules that work together.
 
### Rule one, every function call owns an arena
 
When a function is called, it receives its own arena, which is a block of memory where all its values are placed. Allocating in an arena is very cheap, because it only moves a pointer forward. When the function ends, the entire arena is released in a single step. There is no need to track or free individual values.
 
### Rule two, returned values move to the caller
 
When a function returns a value, that value moves into the arena of the caller. The caller is now its owner, and the value lives until the caller ends or returns it again. In practice the compiler avoids copying by letting the caller tell the callee where to place the return value, so the value is created in the right arena from the start.
 
### Rule three, arguments are borrowed
 
When a value is passed into a function, the function borrows it. It may read it and, when the parameter allows it, change it, but the value still belongs to the caller. When the called function ends, the borrowed value is untouched and remains with its owner.
 
### Rule four, references only travel downward
 
A reference may be passed into a function, but it may never be returned, stored inside a struct, placed in a collection or saved in a global variable. References can only travel down the call stack, never up or sideways. Whenever something must be stored, it is copied or moved instead.
 
This rule is what keeps F simple. Because a reference can never outlive the function that gave it away, the compiler can guarantee safety with straightforward checks, without the complex lifetime analysis that Rust requires.
 
### Rule five, loops have their own scope
 
Each iteration of a loop behaves like a small scope with its own memory. Values created inside an iteration are released when that iteration ends. This means a program that runs for days, like a server, uses the same amount of memory on its millionth request as on its first.
 
```go
func main() {
    for {
        request := readRequest()     // lives only in this iteration
        handle(request)
    }                                // request is freed here
}
```
 
## Handling the difficult cases
 
Some programs do not fit neatly into a model where every value has one owner. F handles them with clear, visible tools rather than hidden machinery.
 
### Shared data and graphs
 
When many parts of a program need to point at the same object, as in a graph, a tree with parent links or a cache, the objects are stored in a collection and referred to by a handle, which is simply an index into that collection. A handle is a plain number, so it can be stored and copied freely, while the collection remains the single owner of the objects.
 
```go
type Node struct {
    name   string
    parent Handle
}
 
nodes := Pool[Node]{}
root := nodes.add(Node{name: "root"})
child := nodes.add(Node{name: "child", parent: root})
```
 
### Long lived collections
 
Some data lives for the whole program and changes over time, like a list of connected clients. Such a collection owns its elements. When an element is removed, it is freed right away. Removal is always written explicitly in the code, so it is clear when memory is given back.
 
### Concurrency
 
When F gains lightweight tasks, similar to goroutines in Go, values sent to another task will be moved, not shared. After sending, the original task can no longer use the value. Only one task owns a value at any moment, which prevents data races by design.
 
### Closures
 
A closure that lives longer than the function that created it may not capture references. It must copy or move the values it needs. A closure that only lives during the current call, such as one passed into a sorting function, may borrow freely.
 
### Global values
 
Global values live for the whole program and are created at startup. They follow the same rules as long lived collections, and they can never hold references.
 
## The runtime
 
The F runtime should remain small enough to read in an afternoon. In its first version it contains four parts.
 
The startup code prepares the program, collects command line arguments, sets up the main arena and then calls main.
 
The arena allocator hands out memory for each function call and releases it when the call ends. Large arenas reuse memory from earlier calls so that the program rarely needs to ask the operating system for more.
 
The panic handler prints a clear error message with the location in the F source code, and then stops the program in an orderly way.
 
The task scheduler is planned for a later version and will run lightweight tasks on a small number of system threads.
 
F will deliberately never include a garbage collector or a background thread that manages memory.
 
## How the compiler is built
 
The compiler is written as a series of stages, where each stage takes the output of the previous one. Keeping the stages separate makes the compiler easier to understand, test and change.
 
### Lexing and parsing
 
The lexer turns source text into tokens, and the parser turns those tokens into a syntax tree that represents the structure of the program. The syntax stays close to Go so that it feels familiar from the first line.
 
### Type checking
 
The type checker makes sure every value is used according to its type and resolves names, functions and structs. It reports errors with clear messages that point to the exact place in the source.
 
### Ownership checking
 
The ownership checker enforces the five memory rules. It verifies that references never travel upward or get stored, that moved values are not used again and that every value has exactly one owner. This stage is what makes F safe, so its error messages must explain not only what is wrong but also how to fix it.
 
### Lowering
 
In this stage the compiler decides where every value lives. It assigns values to arenas, inserts the code that releases arenas at the end of functions and loop iterations, and arranges for returned values to be placed directly in the arena of the caller.
 
### Generating C
 
The final stage writes readable C code and calls a C compiler such as GCC or Clang to produce the program. The generated code uses line directives that point back to the original F source, so that debuggers and error messages show F lines rather than generated C. Later on, a direct backend through LLVM or QBE may replace C, but C is the right choice for the start because it is portable and well understood.
 
## Building it step by step
 
The project grows in small steps, where each step produces something that runs.
 
The first step supports functions, integers, booleans, if statements, loops and printing, compiled to C. This proves that the full pipeline works from source to running program.
 
The second step adds strings, structs and slices, together with arenas and the rule that returned values move to the caller. This is the first version where the memory model is real.
 
The third step adds the ownership checker with borrowing and the rule that references only travel downward, including clear error messages.
 
The fourth step adds handles and pools for shared data, long lived collections and a small standard library for files and text.
 
The fifth step adds lightweight tasks, moving values between tasks and the scheduler in the runtime.
 
## Open questions
 
Several questions are still open and should be decided as the project grows. It is not yet decided how mutable borrows are marked in the syntax, how large values are returned without copying in every case, how errors are returned from functions, and how F code will call existing C libraries safely. Each answer should be added to this document once it is chosen.
