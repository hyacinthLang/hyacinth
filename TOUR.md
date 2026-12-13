# A tour of hyacinth

hyacinth is a systems language with no garbage collector. Functions borrow arguments for reading by default. Use `mut` to change one or `take` to own it. The compiler checks how long a borrow can live, and you write `.copy()` when you want an independent copy of a buffer. The same rules apply in a loop, in a callback and across a group of tasks.

This tour teaches the language from the top down, using the spec in [`example.hyc`](example.hyc). The cheat sheet at the top of that file is the full reference. This page explains the ideas behind it.

> **Status:** the compiler is still being built (the lexer is done). The code here shows how hyacinth is designed to work. You can't run it yet.

---

## Contents

1. [Hello, hyacinth](#1-hello-hyacinth)
2. [Names and values](#2-names-and-values)
3. [Basic types and literals](#3-basic-types-and-literals)
4. [Lists, arrays, maps, tuples](#4-lists-arrays-maps-tuples)
5. [Control flow](#5-control-flow)
6. [Functions and closures](#6-functions-and-closures)
7. [Structs, enums and methods](#7-structs-enums-and-methods)
8. [Named types and types that keep rules](#8-named-types-and-types-that-keep-rules)
9. [Optionals and errors](#9-optionals-and-errors)
10. [Pattern matching](#10-pattern-matching)
11. [How values behave: moves, copies, cleanup](#11-how-values-behave-moves-copies-cleanup)
12. [Borrowing with pointers and slices](#12-borrowing-with-pointers-and-slices)
13. [Trees and shared ownership](#13-trees-and-shared-ownership)
14. [Generics, interfaces, iterators](#14-generics-interfaces-iterators)
15. [Comptime and attributes](#15-comptime-and-attributes)
16. [Concurrency](#16-concurrency)
17. [Tests and benchmarks](#17-tests-and-benchmarks)
18. [Going faster](#18-going-faster)
19. [Packages, visibility, tooling](#19-packages-visibility-tooling)
20. [Putting it together](#20-putting-it-together)

---

## 1. Hello, hyacinth

```hyacinth
pkg main

fn main() {
    print("hello, hyacinth")
}
```

```
$ hyacinth run
hello, hyacinth
```

Every file starts with a `pkg` line. One folder is one package. If a file uses other packages, all of its imports go in one block at the top, even when there's only one:

```hyacinth
pkg main

import (
    "std/io"
    "std/time"
    png "std/img/png"        // import under a different name
)
```

Some basics:

- A new line ends a statement. There are no semicolons.
- `// comment` runs to the end of the line. `/* comment */` can nest.
- There's one way to format code, and `hyacinth fmt` applies it. It has no options. The compiler never rejects code for its style: if you write a long form like `id: id` or `{ return x }`, `fmt` rewrites it into the short form.

**Naming** follows one rule, with no exceptions:

| what | style | examples |
|---|---|---|
| types | PascalCase | `Point`, `Map`, `UploadError` |
| primitives | lowercase | `int`, `str`, `u8` |
| constants | SCREAMING_CASE | `MAX_UPLOAD`, `THUMB_SIZE` |
| everything else | camelCase | `readFile`, `jobTx`, `tooLarge` |

A name's case never decides whether it's visible to other packages. Only `pub` does that ([§19](#19-packages-visibility-tooling)).

---

## 2. Names and values

```hyacinth
let x = 1            // can't change
var y = 1            // can change
const MB = 1 << 20   // worked out at compile time
```

Every binding has an `=`. To start at a zero value, you write the zero value: `var counts = [24]int{}`.

Values know their own type, so you don't usually write one. Write a type only when the value can't tell the compiler on its own (an empty list, `none`), or when you're widening a value to an interface:

```hyacinth
let p = Point{x: 1}          // not: let p Point = .{x: 1}
let t = Ms(1500)             // not: let t Ms = 1500
let xs []int = []            // [] can't name its own type
let e Encoder = PngEncoder{} // widening to an interface
```

Unpack a tuple, assign several names at once, or ignore something with `_`:

```hyacinth
let (lo, hi) = minMax(sizes)
(a, b) = (b, a + b)          // the right side is worked out first
for _ in 0..8 { ... }
```

---

## 3. Basic types and literals

| type | what it is |
|---|---|
| `int` | 64-bit signed integer. This is the default, and lengths are ints |
| `i8 i16 i32 i64` / `u8 u16 u32 u64` | integers of a fixed size, for when the size matters (file formats, C, SIMD) |
| `f32 f64` | floating-point numbers |
| `bool` | `true` or `false` |
| `byte` | one byte. It's the same type as `u8`. `[]byte` is raw binary data |
| `char` | one Unicode character |
| `str` | text: UTF-8 bytes that can grow |
| `void` | no value |

Converting between number types is always explicit: `i32(x)`, `u64(b)`, `f64(n)`.

**Number literals:** `1`, `0xFF`, `0b101`, `0o17`, `1.5`, `1e9`, `int.max`.

**Durations** are literals too: `1500ms`, `5s`, `2h`.

**Ranges:** `0..10` goes from 0 to 9. `0..=10` goes from 0 to 10.

**Strings.** A `str` is always valid UTF-8. `s.len` counts bytes and `s[i]` is a byte. To walk the characters, use `s.chars()`. Appending with `s += "x"` happens in place. A string literal costs nothing until you store or change it.

```hyacinth
let name = "jerren"
print("hi {name}")             // interpolation
print("{price:.2}")            // with a format: 2 decimal places
print("{p:?}")                 // debug form: Point{x: 1.0, y: 2.0}
print("a literal {{ brace")    // {{ is a literal {
let body = `{"id": "{id}"}`    // raw: no interpolation, no escapes, may span lines
let magic = b"\x89PNG"         // a []byte
let space = b' '               // one byte
```

`s.split(sep)` and `s.lines()` yield borrowed strings (`*str`). Walking the pieces requires no allocation per piece.

---

## 4. Lists, arrays, maps, tuples

```hyacinth
let sizes = [64, 128, 256]                 // []int: a list that can grow
var counts = [24]int{}                     // [24]int: exactly 24 ints, stored inline
var byType = Map[str, int]{"png": 0}       // a map
let pair = (1, "a")                        // a tuple. pair.1 is "a"
```

- `xs.len` is a read-only **field**, not a method.
- `xs[i]` indexes from 0. A slice such as `xs[1..]` borrows part of a list. A slice of a `[]T` has type `*[]T` and a slice of a `str` has type `*str`.
- A map lookup gives `none` if the key is missing. It returns `?V` for plain values and `?*V` for other entries, so looking up a buffer borrows it.

```hyacinth
let gifs = byType["gif"] ?? 0     // none if missing, so fall back to 0
byType["webp"] += 1               // starts from zero if the value type has a valid zero
```

---

## 5. Control flow

`if` is an expression, so hyacinth has no ternary operator:

```hyacinth
const EXE_SUFFIX = if os.target == .windows { ".exe" } else { "" }
```

Loops:

```hyacinth
for x in xs { }              // once per item
for i, x in xs { }           // with an index
for mut x in xs { x += 1 }   // change each item in place
for i in 0..10 { }           // over a range
while c { }
while true { }               // until break or return
```

To leave an outer loop, put a label on it:

```hyacinth
outer: for a in sizes {
    for b in sizes {
        if a + b == 384 { break outer }
    }
}
```

`defer stmt` runs a statement when the block ends. You'll rarely need it for cleanup, because values clean themselves up ([§11](#11-how-values-behave-moves-copies-cleanup)):

```hyacinth
fn appendLog(line str) ^void {
    let start = time.now()
    defer print("log write took {time.now() - start}")

    var f = try io.open("uploads.log", .append)
    try f.write("{line}\n")
}   // f closes here, then the deferred print runs
```

`assert c` crashes the program if `c` is false. Tests use it to check results.

---

## 6. Functions and closures

```hyacinth
fn area(w int, h int) int {
    let a = w * h
    return a
}

fn double(x int) int => x * 2     // a body that's one returned expression uses =>
```

If the whole body is a single returned expression, write it with `=>`. Anything else gets a block.

### How a function takes its parameters

This is the most important table in the language. The function's signature says what it does with each argument:

| signature | meaning | the call looks like |
|---|---|---|
| `fn f(x T)` | **borrows** `x`, read-only (the default) | `f(x)` |
| `fn f(mut x T)` | can **change** `x` | `f(mut x)` |
| `fn f(take x T)` | **keeps** `x`, so the caller gives it away | `f(x)` |

```hyacinth
fn bump(mut xs []int, n int) {
    for mut x in xs { x += n }       // mut params are aliases: x += n, never *x += n
}

var a = [1, 2, 3]
bump(mut a, 10)                      // the call site says this call may change a
```

A read-only borrow can share its source with other readers. The compiler can pass a small plain value in a register. A `mut` argument needs exclusive access, so `f(mut a, a)` is a compile error. When the compiler knows a write can't affect another argument, it can optimize loops over the two buffers independently.

### Defaults and named arguments

A parameter with a default is only ever passed by name. A parameter without one is only ever passed by position. So every call to a function reads the same way:

```hyacinth
fn thumbName(id str, width int = THUMB_SIZE, format Format = .webp) str =>
    "{id}_{width}.{format}"

thumbName("cat")                     // cat_256.webp
thumbName("cat", format: .png)       // cat_256.png
```

### Variadic parameters

Write `...` before a parameter's type to take any number of values. Inside the function, the parameter is a borrowed `[]T`:

```hyacinth
fn sum(xs ...int) int {
    var total = 0
    for x in xs { total += x }
    return total
}

sum(1, 2, 3)                         // 6
sum()                                // 0: xs is empty
sum(nums...)                         // pass a list you already have
```

A variadic must be the last positional parameter, and a function can have only one. Parameters with defaults can come after it, because they're always passed by name:

```hyacinth
fn join(parts ...str, sep str = " ") str { ... }

join("a", "b", "c", sep: ", ")       // a, b, c
```

A variadic can be `take` (`take xs ...T`) when the function keeps the list. It can't be `mut`, and it can't have a default. A spread argument like `nums...` must be the only argument in the variadic position. Function types can be variadic, as in `fn(...int) int`. Closures can't.

### Closures

```hyacinth
x => x * 2
(a, b) => a + b
() => f()
x => { ... }

let doubled = sizes.map(x => x * 2)
let big     = sizes.filter(x => x > 100)
```

The keyword `fn` is only for declarations and function types (`fn(int) str`). A closure *escapes* when it's returned, stored, or passed to a `take` parameter, and the signature shows when that happens:

```hyacinth
fn map(f fn(T) U)          // f is only used during the call
fn onClick(take f fn())    // f is kept: it escapes
```

A callback used only during a call can borrow and change local variables. An escaping closure takes ownership of its captures. Owned values move in, plain values copy, and a borrowed buffer needs an explicit `.copy()` if the closure must own it.

A closure can change state it owns. Each call to `makeCounter` creates a separate counter.

```hyacinth
fn makeCounter() fn() int {
    var n = 0
    return () => {
        n += 1
        return n
    }
}

var next = makeCounter()
print(next())    // 1
print(next())    // 2
```

Calling a closure that changes its captures requires exclusive access, so bind it with `var`. Assigning it to another variable moves the closure and its state together. Passing it to a function that calls it mutably uses `mut`. The counter needs no shared handle.

---

## 7. Structs, enums and methods

### Structs

```hyacinth
pub struct Point {
    pub x f64
    pub y f64

    pub fn length(self) f64 => math.sqrt(self.x*self.x + self.y*self.y)

    pub fn scale(mut self, by f64) {        // mut self: changes the receiver
        self.x *= by
        self.y *= by
    }

    pub fn +(self, o Point) Point => .{x: self.x + o.x, y: self.y + o.y}
}
```

- A type's methods go **in its body**. To work with a type from another package, write a package function.
- `mut self` methods don't need `mut` at the call site: `p.scale(2)`.
- Operators are methods, written `fn +(self, o T) T`. If you define `<`, the type gets all four comparisons.
- The compiler orders fields in memory to waste the least space. The order you write them in is for people.

An omitted field uses its declared default, then its type's zero value if there is one. Otherwise the field is required. For example, `*T` has no zero value, while `?*T` defaults to `none`. The same rule applies to zero-filled arrays and missing keys in map updates.

```hyacinth
struct JpegEncoder {
    quality int = 90
}

JpegEncoder{}                 // quality 90
JpegEncoder{quality: 80}
```

Some shortcuts for writing literals:

```hyacinth
Thumb{id, bytes}              // short for Thumb{id: id, bytes: bytes}
return .{x: 1, y: 2}          // .{..} when the type is already known (param, field, return, send)
Stats{}                       // every field at its default or zero
```

When a struct literal appears in an `if`, `for`, `while` or `match` header, it needs parentheses: `if p == (.{x: 1}) { }`.

### Composition

Store a value in a field and follow its name to reach its data and methods.

```hyacinth
pub struct Size {
    pub w int
    pub h int

    pub fn area(self) int => self.w * self.h
}

pub struct Image {
    pub size   Size
    pub format Format
    pub pixels []byte
}

let pixels = image.size.area()
```

Only methods declared on `Image` count toward the interfaces it satisfies. You can expose an operation on the outer type by writing a method that calls `self.size.area()`.

### Enums

```hyacinth
pub enum Format {
    png
    jpeg
    webp

    pub fn mime(self) str => match self {
        .png  => "image/png"
        .jpeg => "image/jpeg"
        .webp => "image/webp"
    }
}

pub enum Job {                         // variants can carry data
    thumbnail{id str, path str}
    resize{id str, path str, width int}
    shutdown
}

let f = Format.png
let j = Job.resize{id: "a", path: "a.png", width: 64}
```

When the enum's type is already known, write just the variant: `.png`, `.resize{id, path, width: 64}`.

Structs, enums and tuples automatically get `Eq` (`==`) and `Hash` (so they can be map keys) when all their fields have them. `Ord` is never automatic.

---

## 8. Named types and types that keep rules

### `type A B`: a new type with the same layout

```hyacinth
type UserId  str
type ImageId str

fn deleteImage(owner UserId, image ImageId) { ... }

let u = UserId("jerren")
let i = ImageId("a8f3c2")
deleteImage(u, i)          // ✓
deleteImage(i, u)          // ✗ expected UserId, got ImageId
let raw = str(u)           // moves the string into raw without copying its bytes
```

A named type keeps its base type's methods (`u.len` works). Bare literals take on the named type wherever it's expected, so `deleteImage("jerren", "a8f3c2")` works. That means the check protects you from mixing up *values*, not literals.

Named types can have methods of their own:

```hyacinth
type Ms int {
    pub fn seconds(self) f64 => f64(self) / 1000
}
```

### Ranged integers

```hyacinth
type Hour u8  in 0..24
type Port u16 in 1..=65535

let https = Port(443)                        // a constant: checked at compile time
let bad   = Port(0)                          // ✗ compile error
let setting = os.env("PORT") ?? "8080"
let port = try Port(setting.parseInt())          // malformed or out-of-range input fails
```

Once a value is an `Hour`, the compiler knows its range. Indexing a `[24]int` with `counts[u.hour]` needs no bounds check. A `?Hour` is still one byte because `none` fits in an unused value.

`Port` excludes zero, so an omitted `port Port` field needs a declared default such as `port Port = 8080`. The compiler rejects `[4]Port{}` for the same reason.

### Types that keep rules

Anyone can write `UserId(x)`, so a named type can't guarantee anything about its contents. When a type does need guarantees (a validated email, a sanitized path), use a struct with a **private field that has no default**. Outside its package, that struct can only be made through its own functions:

```hyacinth
pub struct Email {
    value str                                 // private, no default

    pub fn parse(s str) EmailError^Email {
        let (user, domain) = s.splitOnce("@") ?? throw .invalid
        if user.len == 0 || !domain.contains(".") { throw .invalid }
        return .{value: s.copy()}             // Email owns its text
    }

    pub fn text(self) *str => &self.value
}
```

From another package, `Email{value: "x"}`, `Email{}` and `email.value` are all compile errors. Every `Email` in the program went through `parse`. In memory, it's still just a `str`.

---

## 9. Optionals and errors

### Optionals: `?T`

A `?T` holds a `T`, or `none`.

```hyacinth
fn sniff(data []byte) ?Format {
    if data.startsWith(b"\x89PNG") { return .png }
    return none
}

let mime = sniff(data)?.mime() ?? "application/octet-stream"   // ?. chains, ?? falls back
if let some(f) = sniff(data) { print("format: {f}") }
let f = sniff(data) ?? return                                   // unwrap, or leave the function
```

`??` handles only `none`. Its fallback can be a value or an expression that leaves the function or loop, such as `return`, `throw`, `break` or `continue`.

When there's a value `T` can never hold, `none` is stored there, so the optional costs no extra bytes. A `?shared T` is one pointer, and a `?Hour` is one byte.

### Declaring errors

An `error` is an enum you can throw. Each variant has a message written for people, and a variant can carry data that its message uses:

```hyacinth
pub error UploadError {
    empty                "File was empty."
    tooLarge(size int)   "File was too large ({size / MB} MB, max {MAX_UPLOAD / MB} MB)."
    badFormat            "Unrecognized image format."
    noFile               "No file was uploaded."
    unreadable(path str, cause Error)  "Couldn't read {path}."
}
```

A field of type `Error` holds the **cause**. When you print the error, the cause prints underneath it, and patterns can match through it.

### Functions that can fail: `^T`

```hyacinth
fn decodeUpload(data []byte) ^Image {
    if data.len == 0         { throw UploadError.empty }
    if data.len > MAX_UPLOAD { throw UploadError.tooLarge(data.len) }
    let format = sniff(data) ?? throw UploadError.badFormat
    return try img.decode(data, format)
}
```

`^Image` means an `Image` or any error. It works in a return type, a callback, an interface, a field or a channel. For example, `chan[^Image]` carries successes and failures together.

| type | meaning |
|---|---|
| `^T` | a `T` or any error, short for `Error^T` |
| `E^T` | a `T` or an error from the declared type `E` |
| `Error` | an error by itself, for example a cause |

Use `E^T` when callers should be able to handle a fixed set of cases. Then `throw .invalid` can take its type from the signature, as in `Email.parse`. With `^T`, spell out `throw UploadError.empty`. The compiler can use a narrower set internally without changing the public signature.

### Handling errors

| you write | it means |
|---|---|
| `try f()` | if `f` fails, return its error from this function |
| `f() catch e { ... }` | if it fails, run the block, with the error as `e` |
| `f() catch { v }` | use a fallback when the error itself doesn't matter |
| `f() note "msg"` | if it fails, attach a note to the error as it passes through |
| `throw UploadError.empty` | fail with a specific error |

```hyacinth
let data = io.readFile(path) catch e {
    print("couldn't read {path}: {e}")
    return
}

let raw = os.env("RETRIES") ?? "3"       // missing setting
let retries = raw.parseInt() catch { 3 } // explicitly forgive invalid input

fn readUpload(path str) ^Image =>
    try decodeUpload(io.readFile(path)) note "reading {path}"
```

The rules:

- **One `try` covers the whole expression.** `try g(f())` is enough, because a `try` already covers every failing call inside it. The `try` stops at a block, though: `try scope { try f() }` is fine.
- **Errors leave a function only through `try` and `throw`.** `return` takes the plain value, so you write `return try f()`, never `return f()`. The same goes for `=>` bodies and closures: `e => try e.encode(i)`.
- **You can't ignore a `^T`.** Handle it with `catch` or `match`, propagate it with `try`, or pass it along as a result value, as in `results <- makeThumb(..)`.
- **Absence and failure are separate.** `let item = (try lookup(key)) ?? return` first propagates a failure from `^?Item`, then handles a missing item.
- When callers need to *match* on what went wrong, wrap the error in your own variant instead of adding a note:

```hyacinth
fn readBytes(path str) UploadError^[]byte =>
    io.readFile(path) catch e { throw .unreadable(path.copy(), e) }
```

A result carries a tag and either a value or an error. Small results can be returned in registers. A `note` only allocates on failure.

### Panics are for bugs

A failed `assert`, an out-of-bounds index, or overflow in a debug build is a **panic**. A panic means the code is wrong, so it ends the program immediately and prints where. There's no unwinding and no recover. The standard library never panics on bad *input*: a missing map key is `none`, and a bad parse is an error.

---

## 10. Pattern matching

`match` must cover every case, or it won't compile. Arms are tried from top to bottom, and the first one that fits wins.

```hyacinth
fn describe(s Size) str => match s {
    {w: 0, ..} | {h: 0, ..}     => "empty"
    {w, h} if w == h            => "{w}px square"
    {w: 0..=256, h: 0..=256}    => "small"
    _                           => "{s.w}x{s.h}"
}

fn route(job Job) str => match job {
    .thumbnail{id, ..}          => "thumbnail {id}"
    .resize{width: 0..=64, ..}  => "tiny resize"
    .resize{id, width, ..}      => "resize {id} to {width}px"
    .shutdown                   => "shutdown"
}

fn summarize(xs []int) str => match xs {
    []                => "nothing"
    [x]               => "just {x}"
    [a, b]            => "{a} and {b}"
    [first, .., last] => "{first} to {last}"
}
```

Patterns nest through optionals and errors:

```hyacinth
fn status(res UploadError^?Thumb) str => match res {
    ok(some(t)) if t.bytes.len > MB => "{t.id}: large"
    ok(some(t))                     => "{t.id}: ok"
    ok(none)                        => "skipped"
    err(.tooLarge(n))               => "too large ({n / MB} MB)"
    err(e)                          => "failed: {e}"
}
```

| pattern | matches |
|---|---|
| `_` | anything |
| `n` | anything, and calls it `n` |
| `0..=9`, `1 \| 2` | a range, either pattern |
| `.png`, `.resize{id, ..}` | an enum variant, pulling out fields |
| `{w, h}` | a struct |
| `[a, b]`, `[first, .., last]`, `[]` | lists |
| `some(x)`, `none` | optionals |
| `ok(x)`, `err(e)`, `err(.tooLarge(n))` | results |
| `pat if cond` | a pattern with a guard |

`if let` takes the same patterns: `if let .resize{width, ..} = job { return width }`.

When matching on `^T`, include a fallback such as `err(e)` for unfamiliar errors. With `E^T` you can cover every variant of `E` explicitly.

---

## 11. How values behave: moves, copies, cleanup

**Each ordinary value has one owner.** You can lend it to a function, give it away, or ask for a copy. The compiler never silently clones a string, list, map or a struct containing one.

**Plain values copy freely.** Numbers, bools and aggregates built only from plain values can be copied by value. Copying a read-only pointer copies the address. Copying a shared handle keeps another reference to the same object ([§13](#13-trees-and-shared-ownership)).

**Giving away an owned value moves it.** This applies to assignment, a `take` argument, a field, a channel send and a return.

```hyacinth
let image = Image{size: .{w: 800, h: 600}, format: .png, pixels: []}
archive(image)        // fn archive(take image Image)
print(image.size.w)   // ✗ image moved into archive
                      //   use archive(image.copy()) to keep the original
```

**A borrow gives access.** A plain parameter, an item in a loop over a list, and `xs[i]` borrow their source. To make a new owner, write `.copy()`. Passing a borrowed buffer to a `take` parameter without copying it is a compile error.

```hyacinth
fn firstPngCopy(paths []str) ?str {
    let path = firstPng(paths) ?? return none
    return path.copy()
}
```

Here `firstPng` returns a borrowed path ([§12](#12-borrowing-with-pointers-and-slices)). Call it directly if you only need to read the path. If you already own a buffer and only need the first `n` items, shorten it in place and move it out.

```hyacinth
fn keepPrefix(take buf []byte, n int) []byte {
    var out = buf
    out.truncate(n)    // drop the suffix, keep the allocation
    return out
}
```

### Cleanup with `drop`

```hyacinth
struct TempFile {
    pub path str

    fn drop(mut self) {
        io.remove(self.path) catch {}    // cleanup is best effort
    }
}

fn tempDemo() ^void {
    let tmp = TempFile{path: "/tmp/upload_{time.now().unixNanos()}"}
    try io.writeFile(tmp.path, b"scratch")
}   // tmp is dropped here, so the file is removed
```

- Values are dropped at the **end of their block**, newest first, unless they were moved out. A temporary is dropped at the end of its statement. So a lock guard lives exactly as long as its block, however you use it:

  ```hyacinth
  fn exclusiveJob() ^void {
      let lock = try sync.fileLock("/tmp/thumbs.lock")
      try regenerateAll()
  }   // released here
  ```

- To end a value sooner, give it away (`f.close()`, which is a `take self` method) or put it in an inner block.
- A type with `drop` and any value containing one can't be copied. Transfer ownership with `take` or lend the value instead.
- Drops and `defer`s run together, newest first.

---

## 12. Borrowing with pointers and slices

Use `*T` when the caller should be able to keep reading a value that belongs to someone else. For example, finding a path doesn't need to allocate a second string.

```hyacinth
fn firstPng(paths []str) ?*str {
    for i, path in paths {
        if path.endsWith(".png") { return &paths[i] }
    }
    return none
}

let path = firstPng(paths) ?? return
print(path.len)
let saved = path.copy()              // independent str
```

| you write | what it does |
|---|---|
| `&x` | borrow `x` for reading as a `*T` |
| `&mut x` | borrow a `var` or `mut` parameter exclusively as a `*mut T` |
| `*p` | access the pointed-to value. `*p = v` writes through a `*mut T` |
| `?*T` | a pointer or `none`. A plain `*T` always points at something |

A slice already is a borrow. A borrowed string or list carries a data address and a length. You can pass one directly to a read-only parameter. Storing a pointer keeps the borrow. Dereferencing never makes an owned copy of a buffer.

```hyacinth
let tail = data[10..]         // *[]byte
let another = tail            // still borrows data
let owned = tail.copy()       // []byte with independent storage
let args = os.args()[1..]     // keeps the temporary list alive
```

**The compiler checks where the result comes from.** A method borrows from `self`. A free function borrows from every compatible borrowed parameter. This includes results that contain pointers, such as an iterator. You never write a lifetime.

```hyacinth
pub struct Gallery {
    pub images []Image

    pub fn largest(self) ?*Image => self.images.maxBy(i => i.size.area())
}

pub fn longer(a str, b str) *str => if a.len >= b.len { &a } else { &b }
```

Both `a` and `b` must remain available while the result of `longer` is in use. This conservative rule can keep a parameter borrowed longer than strictly necessary, even if a particular implementation only returns part of the first input.

`.`, operators, indexing and `"{p}"` all see through a pointer, so you rarely write `*`. A struct can hold pointers with nothing extra written:

```hyacinth
pub struct Words {
    text *str

    pub fn all(self) Iter[*str] { ... yield self.text[start..pos] ... }
}

fn firstWord(text str) ?str {
    let words = Words{text: &text}
    let w = words.all().first() ?? return none     // w is a *str into `text`
    print("{w.len} bytes")
    return w.copy()                                // the caller owns this string
}
```

A `Words` built from `&text` borrows `text` until the last use of the struct or a result derived from it.

- While a read-only pointer is in use, its source can't be changed, moved or dropped.
- While a `*mut` to `x` is in use, nothing else can read or change `x`. This is the same exclusivity a `mut` param has.
- A `*T` copies freely, like a number. A `*mut T` can't be copied, so giving one away moves it.

```hyacinth
struct Cursor {
    out *mut []byte
    pos int = 0

    fn put(mut self, b byte) {
        self.out[self.pos] = b                     // writes into the caller's buffer
        self.pos += 1
    }
}

fn greet(mut buf []byte) {
    var c = Cursor{out: &mut buf}
    c.put(b'h')
    // print(buf.len)    // ✗ compile error: `buf` is borrowed as *mut by `c`, which is still used below
    c.put(b'i')
    print(buf.len)       // ✓ c is done with buf
}
```

The compiler rejects `return &local` because the local ends when the function returns. Return the owned value itself. If several owners need independent lifetimes, use a handle ([§13](#13-trees-and-shared-ownership)).

A struct keeps all its pointer sources borrowed together. To release one source earlier, split the struct or copy the part you need. For links within a single collection, store an index.

A raw pointer, `mem.Ptr[T]`, carries an unchecked address. Dereferencing one requires `unsafe` ([§18](#18-going-faster)).

---

## 13. Trees and shared ownership

### One owner for a tree

A parent and a child can point to each other without owning each other. Let the tree own the nodes. Each node stores the IDs of its neighbours.

```hyacinth
type NodeId int

struct Node {
    name     str
    parent   ?NodeId
    children []NodeId
}

struct Tree {
    nodes []Node

    fn addChild(mut self, parent NodeId, take name str) NodeId {
        assert int(parent) >= 0 && int(parent) < self.nodes.len
        let id = NodeId(self.nodes.len)
        self.nodes.append(.{name, parent})
        self.nodes[parent].children.append(id)
        return id
    }
}

fn treeDemo() {
    var tree = Tree{nodes: [Node{name: "photos"}]}
    let root = NodeId(0)
    let trips = tree.addChild(root, "trips")
    let tokyo = tree.addChild(trips, "tokyo")
    tree.nodes[tokyo].name = "tokyo-2026"
    assert (tree.nodes[tokyo].parent ?? root) == trips
}
```

Appending may move the list's storage. The indices stay valid because nodes keep their positions. This tree only appends, and each ID belongs to one tree. If you need deletion and slot reuse, the standard library's `SlotMap[T]` checks a generation number on lookup so an old ID can't silently select a replacement.

### Independent owners

A pointer only borrows. A strong handle keeps its object alive until the last strong handle goes away. Passing a handle to a plain parameter borrows it. Storing another strong handle increments the reference count.

| need | tool |
|---|---|
| Several owners read one value | `shared x` |
| Several tasks change one value | `locked x`, accessed in a `lock` block ([§16](#16-concurrency)) |
| Aliases within one task need to change one value | `cell.Cell[T]` from `std/cell` |
| An observer needs to find out whether an object still exists | `Weak[H]` from the standard library |

`shared` allows read access through `.` and indexing. `a.same(b)` checks object identity. The compiler can use a non-atomic count for `shared` if it proves the handle stays within one task. Readers that finish inside a `scope` can usually borrow the original directly.

### Observing an object

A guest can outlive a room. `room.downgrade()` creates a weak handle. The type parameter in `Weak[H]` is the complete handle type, such as `shared Image`, `locked Room` or `cell.Cell[int]`. Calling `upgrade()` returns `none` for an empty or expired link, or a strong handle with exactly the original access rules.

```hyacinth
struct Room {
    name str
}

struct Guest {
    room Weak[locked Room]
}

fn watch(room locked Room) Guest => .{room: room.downgrade()}

fn printRoom(guest Guest) {
    let room = guest.room.upgrade() ?? return
    lock room as mut r {
        print(r.name)
    }
}
```

Here `upgrade()` gives `?locked Room`. The check and the acquisition of a strong handle happen together, so the room stays alive even if another task releases its handle. Reading the name still requires the lock. Keep ownership in one direction when wiring up observers, since a cycle of strong handles keeps itself alive.

For task-local aliases, `cell.new(0)` creates a `cell.Cell[int]`. `withMut` lends its contents exclusively for one callback and checks for overlapping access at runtime. A borrow can't escape that callback. Neither a cell nor a weak handle to one can cross tasks. A counter owned by a single closure needs no cell ([§6](#6-functions-and-closures)).

---

## 14. Generics, interfaces, iterators

### Generics

```hyacinth
fn largest[T: Ord](xs []T) ?*T {
    if xs.len == 0 { return none }
    var best = 0
    for i in 1..xs.len {
        if xs[i] > xs[best] { best = i }
    }
    return &xs[best]
}
```

A generic is checked once, against its bounds. The built-in interfaces are `Eq` (`==` `!=`), `Ord` (`<` `>` `<=` `>=`) and `Hash` (what a map key needs). Floats have `Eq` and `Ord` but no `Hash`, because of NaN.

### Interfaces

Interfaces are structural, like Go's: any type with the right methods fits.

```hyacinth
pub interface Encoder {
    fn encode(self, image Image) ^[]byte
    fn format(self) Format
}

struct PngEncoder {
    pub fn encode(self, image Image) ^[]byte => try img.png.encode(image.pixels, image.size.w, image.size.h)
    pub fn format(self) Format => .png
}
```

How you use an interface decides what it costs:

- **As a bound, it's static.** `fn save[E: Encoder](enc E, ...)` is specialized for each type, so calls are direct and can be inlined.
- **As a plain type, it's dynamic.** `let encoders []Encoder = [...]` makes one vtable call per use. Storing one boxes the value on the heap (one allocation each, which `--explain-costs` lists). Passing one to a param doesn't box it.

### Closures that may fail

`map`, `filter` and `parMap` accept both plain and fallible callbacks. A callback returning `^U` makes the operation fallible. A callback returning a plain value needs no error handling.

```hyacinth
let doubled = sizes.map(x => x * 2)                        // can't fail: a plain []int, no try
let encoded = try encoders.map(e => try e.encode(image))   // try unwraps ^[][]byte
```

`map`, `filter`, `parMap` and similar functions stop at the first error.

### Functions on other packages' types

Write a package function when you want an operation on a type defined elsewhere. Importing a helper leaves the type's methods and interfaces unchanged.

```hyacinth
pub fn crc32(data []byte) u32 { ... }

let sum = crc32(data)
```

### Iterators

`yield` lets you write an iterator as a loop. The compiler can represent the loop's state as a small struct. The item type tells callers whether each step produces an owned value or a borrow.

```hyacinth
fn fib() Iter[u64] {
    var a u64 = 0
    var b u64 = 1
    while true {
        yield a
        (a, b) = (b, a + b)
    }
}

fn chunks(data []byte, size int) Iter[*[]byte] {
    assert size > 0
    var i = 0
    while i < data.len {
        yield data[i..math.min(i + size, data.len)]   // borrows data
        i += size
    }
}
```

Chains are lazy, so the compiler can fuse the steps into one loop.

```hyacinth
let first10 = fib().take(10).collect()
let evenSum = fib().filter(x => x % 2 == 0).take(5).sum()
```

`Iter[T]` is also an interface: anything with `fn next(mut self) ?T` is one. Write a struct instead of a `yield` function when the iterator needs more methods (`peek`, `remaining`, `reset`). A `for` over an iterator held in a `var` advances that variable in place.

---

## 15. Comptime and attributes

### Compile-time code

```hyacinth
const CRC_TABLE = comptime {
    var t = [256]u32{}
    for i in 0..256 {
        var c = u32(i)
        for _ in 0..8 {
            c = if c & 1 != 0 { 0xEDB88320 ^ (c >> 1) } else { c >> 1 }
        }
        t[i] = c
    }
    return t
}
```

- `comptime { }` runs at compile time, and its result is baked into the binary.
- `comptime if c { }` keeps only the branch that's true.
- `comptime for f in T.fields { }` repeats once per field, so reflection costs nothing at runtime.
- `T.name`, `T.fields`, `x.[f.name]` (the field whose name is `f.name`).

```hyacinth
fn debug[T](x T) {
    print("{T.name} {{")
    comptime for f in T.fields {
        print("  {f.name} = {x.[f.name]}")
    }
    print("}}")
}
```

`T.fields` only lists fields that are visible where the code is written, so reflection can't reach private fields.

### Attributes

An attribute is typed data attached to a field, struct or function. It does nothing by itself. Only comptime code that asks for it ever sees it. A package declares one like a function:

```hyacinth
pub attr query(key str) on .field
pub attr omit on .field

struct Search {
    @query("q")
    text  str
    page  int = 1
    @omit
    cache ?str
}

fn toQuery[T](x T) str {
    var parts []str = []
    comptime for f in T.fields {
        comptime if f.attr(omit) == none {
            let key = f.attr(query)?.key ?? f.name
            parts.append("{key}={x.[f.name]}")
        }
    }
    return parts.join("&")
}
```

`std/json` is built the same way, with no derive macros and no tag strings:

```hyacinth
@json.case(.snake)
pub struct User {
    pub id        u64
    pub email     ?str             // missing from the JSON: none
    pub tags      []str = []       // missing: the default
    @json.name("avatar")
    pub avatarUrl ?str
    @json.skip
    pub session   ?str
}

fn loadUser(data []byte) ^User => try json.decode[User](data)
```

Bare `@x` attributes belong to the compiler (`@inline`, `@noAlloc`). `@pkg.x` attributes come from packages. A misspelled attribute, a wrong argument type, or an attribute in the wrong place is a compile error.

---

## 16. Concurrency

hyacinth has lightweight tasks (M:N scheduled, like goroutines) and no async/await. A blocking call just parks the task, so any function can run anywhere.

### Scopes and tasks

`spawn` only works inside a `scope`, and a scope waits for all of its tasks:

```hyacinth
fn fetchAll(urls []str) ^void {
    try scope(timeout: 5s) {
        for url in urls {
            spawn fetch(url)
        }
    }
}
```

- An unhandled error in any task cancels its siblings. The scope waits for them and reports the first failure. A fallible scope returns `^void`, so use `try`, `catch` or `match`.
- `scope(timeout: 5s)` cancels whatever is still running after 5 seconds. `scope(shielded: true)` ignores cancellation from outside, for work that must finish.
- A cancelled task gets `.cancelled` from its next blocking call. CPU-heavy loops check in themselves with `try ctx.check()`.
- `spawn f(a, b)` passes arguments exactly like the call `f(a, b)`. There are no special rules to learn.

To get a value back from a task, keep its handle:

```hyacinth
try scope {
    let a = spawn readUpload("a.png")
    let b = spawn readUpload("b.png")
    let (ia, ib) = (a.wait(), b.wait())
}
```

A handle lets you wait for a value early. Keeping or dropping it never changes who reports errors. If the task fails, `wait()` produces no value and control leaves the block through the failing scope. Handle a recoverable failure inside the task if its siblings should continue.

For simple data parallelism, you can write `files.parMap(f => crc32(f))`.

### Data races are compile errors

Tasks can borrow inputs that live through the scope. The scope body can't change those inputs while the tasks use them. Here four tasks read one buffer. They need no copies or reference counts.

```hyacinth
fn uploadAll() ^void {
    let logo = try io.readFile("logo.png")
    try scope {
        for i in 0..4 {
            spawn uploadCopy(logo, "logo_{i}.png")
        }
    }
}

fn uploadCopy(data []byte, name str) ^void {
    try io.writeFile(name, data)
}
```

A child can't directly mutate an outer variable. To communicate changes, use channels, `locked` or atomics.

**Channels**, which move data between tasks:

```hyacinth
let (tx, rx) = chan[Job](cap: 64)
tx <- job                 // send: the value moves into the channel
tx.close()                // give up this sender before waiting for the end
for job in rx { }         // drain buffered jobs, then finish
```

A channel closes when every `Sender` has been closed or dropped. If you wait on a receive loop while still holding an open `Sender` for it, the loop could never end, so that's a compile error (help: `tx.close()` first).

**`locked`**, a value behind a mutex that you can only reach inside `lock`:

```hyacinth
let cache = locked Map[str, int]{}
lock cache as mut c {
    if !c.contains(name) { c[name.copy()] = name.len }    // the map owns its keys
}

lock alice as mut a, bob as mut b {               // two at once, always taken in one fixed order:
    a -= 10                                       // no deadlocks
    b += 10
}
```

Taking a second lock while you're already holding one is a compile error where the compiler can see it and a panic where it can't. It's never a silent deadlock.

**`sync.Atomic[T]`**, for a single counter or flag:

```hyacinth
let hits = sync.Atomic[int]{}
hits.add(1, order: .relaxed)     // the default order is .seqCst
```

A `lock` block releases its locks on exit. Pointers into the protected value can't escape the block. A `cell.Cell[T]` is local to one task, including when stored inside another value. Use `locked` if several tasks need access.

### `select`

`select` waits for whichever of several channel operations happens first:

```hyacinth
select {
    let name = <-heartbeats => print("{name} is alive")
    <-time.after(5s)        => return
    <-ctx.done()            => return
}
```

### Context

Every task carries a context (a deadline, a cancellation signal, and typed values), and anything it spawns inherits it. You never pass it as a parameter. The built-in `ctx` is the only way in:

```hyacinth
const REQUEST_ID = task.newKey[str]("request_id")

fn handle(req http.Request) ^http.Response {
    with REQUEST_ID = req.header("X-Request-Id") ?? newRequestId() {
        return try handleUpload(req)        // everything in here sees REQUEST_ID
    }
}

fn log(msg str) {
    let id = ctx.get(REQUEST_ID) ?? "-"
    print("[{id}] {msg}")
}
```

`ctx.check()`, `ctx.done()`, `ctx.deadline()` and `ctx.get(KEY)` are everything you can do with it. Each call to `task.newKey` makes a new key, so two packages' `"request_id"` keys never clash.

---

## 17. Tests and benchmarks

Tests and benchmarks live next to the code:

```hyacinth
test "crc32" {
    assert crc32(b"123456789") == 0xCBF43926
}

bench "crc32, 1 MB" b => {
    let data = []byte.filled(MB, 0xAB)
    b.bytes(MB)                     // report throughput
    b.loop(() => crc32(data))
}
```

`hyacinth test` runs tests in parallel, each in its own process. A panic only takes down its own test, and the runner reports it and moves on. `hyacinth bench` runs the benchmarks.

---

## 18. Going faster

Start with ordinary code, measure it, then tune the parts that matter. These levels organize the tour. Every package uses the same language.

### Level 0. Everyday code

- An `assert dst.len == src.len` before a loop can let the compiler prove both indices are in bounds.
- Integer overflow panics in debug builds and wraps in release builds. Use `a.wrappingAdd(b)`, `a.saturatingAdd(b)` or `a.checkedAdd(b)` for behaviour that stays the same across builds. The checked form returns `?T`. Subtraction and multiplication use the same method families.
- `cpu.has(.pclmul)` lets a binary choose an implementation for the current CPU.
- `@noAlloc` is available in every package. The compiler rejects a function if it or a callee might allocate. A preallocated buffer can still be read or updated in place.

```hyacinth
@noAlloc
fn sumLengths(chunks [][]byte) int {
    var n = 0
    for c in chunks { n += c.len }
    return n
}
```

### Level 1. Explicit arenas

An arena owns storage for temporary data and releases it together when dropped. Pass it to the operations that need scratch space. Other calls keep their usual allocator.

```hyacinth
fn handleUpload(req http.Request) ^http.Response {
    let scratch = mem.newArena()
    let form = try http.parseMultipart(req, alloc: scratch)
    let file = form["file"] ?? throw UploadError.noFile
    let image = try decodeUpload(file)
    let small = img.resize(image, THUMB_SIZE, image.size.h * THUMB_SIZE / image.size.w)
    let bytes = try JpegEncoder{}.encode(small)
    return .{status: 200, body: bytes}
}
```

Here the parsed form borrows storage from `scratch`. Returning it would outlive the arena, so the compiler rejects that. The encoder produces an independently owned buffer that moves straight into the response. Use `.copy()` when you need to keep bytes held by the arena.

### Level 2. Machine access

A raw pointer, `mem.Ptr[T]`, can be null or dangling. It can come from an integer or a C call. `mem.Ptr(&x)` converts a checked pointer into a raw address and discards its borrow tracking. Raw pointers never dereference automatically, and each dereference needs `unsafe`.

```hyacinth
unsafe { mem.set(buf.ptr, 0, buf.len) }            // buf.ptr is a mem.Ptr[byte]: you promise it's valid
unsafe { *p = v }                                  // p is a mem.Ptr[u32]: an unchecked write

unsafe { mem.volatileStore(mem.at[u32](0x10000000), u32(c)) } // device memory

var acc = f32x8.splat(0)                           // SIMD: 8 f32s per instruction
acc += f32x8.load(a[i..]) * f32x8.load(b[i..])

@layout(.c) @packed                                // exact layout for file formats and devices
struct BmpHeader {
    magic    [2]byte
    size     u32
    reserved u32
    offset   u32
}

@align(64)                                         // own cache line: no false sharing
struct CoreCounter {
    hits sync.Atomic[u64]
}
```

**Calling C:** import a header directly. Calling into C is `unsafe`, and C's pointers come in as `mem.Ptr[T]`.

```hyacinth
import (
    @link("z") zlib "zlib.h"
)

fn zlibCrc(data []byte) u32 =>
    u32(unsafe { zlib.crc32(0, data.ptr, u32(data.len)) })

@export("C")
pub fn thumbSize() int => THUMB_SIZE       // callable from C
```

---

## 19. Packages, visibility, tooling

**Packages.** One folder is one package. Imports are paths (`"std/io"`, `"github.com/someone/lib"`), and remote imports are pinned in a lockfile. Import cycles aren't allowed. Importers read a package summary containing public types, signatures and allocation information.

**Visibility:**

| keyword | visible to |
|---|---|
| *(nothing)* | this package only |
| `pub` | anyone who imports the package |
| `pub(mod)` | every package in this project, but not outside users |

Visibility applies to fields and methods too. Outside its package, a struct can only be built if every private field has a default.

**Package attributes** go on the `pkg` line, before `pkg`. `@noRuntime` runs spawned tasks on OS threads, and `@allocator(.system)` selects the system allocator.

```hyacinth
@noRuntime pkg main
```

**Tooling:** one binary, like `go`.

| command | does |
|---|---|
| `hyacinth run` | build and run |
| `hyacinth build` | build. Debug builds use a fast backend with every check on. Release builds always use LLVM with whole-program and link-time optimization |
| `hyacinth build --explain-costs` | list copies, reference count operations, allocations and remaining bounds checks by line |
| `hyacinth build --profile` | add profile-guided optimization |
| `hyacinth test` / `hyacinth bench` | run tests and benchmarks |
| `hyacinth fmt` | format: one style, no options |
| `hyacinth doc` | generate documentation |

Programs ship with a fast general-purpose allocator (mimalloc-class) instead of the system `malloc`.

---

## 20. Putting it together

Here's a parallel thumbnail generator: `thumbs cat.png dog.jpg ...`. It uses most of the language: channels, scopes, a worker per core, errors passed along as values, and a collector that needs no mutex.

```hyacinth
fn worker[E: Encoder](jobs Receiver[Job], take results Sender[^Thumb], enc E) {
    for job in jobs {
        match job {
            .thumbnail{id, path}     => results <- makeThumb(id, path, THUMB_SIZE, enc)
            .resize{id, path, width} => results <- makeThumb(id, path, width, enc)
            .shutdown                => return
        }
    }
}

fn makeThumb[E: Encoder](id str, path str, width int, enc E) ^Thumb {
    let image = try readUpload(path)
    let small = img.resize(image, width, image.size.h * width / image.size.w)
    return .{id: id.copy(), format: enc.format(), bytes: try enc.encode(small)}
}

struct Stats {
    ok     int
    failed int
    errors []str
}

fn main() ^void {
    let paths = os.args()[1..]
    if paths.len == 0 {
        print("usage: thumbs <images...>")
        return
    }

    let (jobTx, jobRx) = chan[Job](cap: 64)
    let (resTx, resRx) = chan[^Thumb](cap: 64)
    var stats = Stats{}
    let start = time.now()

    try scope(timeout: 60s) {
        for _ in 0..os.cpuCount() {
            spawn worker(jobRx, resTx, JpegEncoder{quality: 85})
        }
        resTx.close()       // only the workers hold one now, so resRx closes when they finish

        spawn {
            for i, path in paths {
                jobTx <- .thumbnail{id: "thumb_{i}", path: path.copy()}
            }
            jobTx.close()
        }

        for res in resRx {  // the scope body runs alongside its tasks
            match res {
                ok(t) => {
                    try io.writeFile(thumbPath(t.id, t.format), t.bytes)
                    stats.ok += 1
                }
                err(e) => {
                    stats.failed += 1
                    stats.errors.append("{e}")
                }
            }
        }
    }

    print("{stats.ok} ok, {stats.failed} failed in {time.now() - start:.2}")
    for e in stats.errors {
        print("  - {e}")
    }
}
```

The producer copies each borrowed path into an owned job. `makeThumb` copies the borrowed ID into the result and moves the encoded bytes. Each worker sends failures as data, so a bad image leaves its siblings running. A failed write or timeout fails the scope.

---

## Where to next

- The **cheat sheet** at the top of [`example.hyc`](example.hyc) lists every construct on one line each (part 1) and every rule (part 2).
- The numbered sections in `example.hyc` (1 to 13) are longer, commented examples of each topic in this tour.
