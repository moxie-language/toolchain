# Moxie Language Reference

Moxie is a compiled systems language for domain-isolated event-driven programs.
Programs compile to static native binaries or WebAssembly. Source files use the
`.mx` extension and are UTF-8 encoded.

This document specifies the Moxie language. Familiarity with C-family syntax is
assumed.

For canonical formatting rules see
[style.md](style.md).

---

## Notation

The grammar uses EBNF. `|` separates alternatives. `[...]` denotes optional
elements. `{...}` denotes zero or more repetitions. `(...)` groups.

---

## Source Files

Each source file begins with a `package` declaration followed by zero or more
`import` declarations, followed by top-level declarations.

```
SourceFile = PackageClause ";" { ImportDecl ";" } { TopLevelDecl ";" } .
```

File extension is `.mx`.

### Platform-Specific Files

Files are included or excluded by name suffix and build constraints:

- `_linux.mx` - included only when targeting Linux
- `_darwin.mx` - included only when targeting Darwin
- `_wasm.mx` - included only when targeting js/wasm
- `_amd64.mx` - included only when targeting amd64
- `_arm64.mx` - included only when targeting arm64
- `_unix.mx` - included on all Unix targets
- `_test.mx` - excluded from normal builds, included by `moxie test`

Build constraints use the Moxie spelling `//:build`, one expression per line.
Several lines are combined with `&&`. The inherited `//go:build` spelling is
still tolerated but is not the form new source should use:

```moxie
//:build linux && amd64
//:build !moxie.wasm
```

The following build tags are set by the compiler:

| Tag | Meaning |
|-----|---------|
| `moxie` | Moxie compiler (always set) |
| `moxie.unicore` | Single-core execution; there is no scheduler |
| `scheduler.none` | No preemptive or cooperative scheduler |
| `purego` | No cgo path |
| `osusergo` | Use the Go-style os/user implementation |
| `math_big_pure_go` | Pure Go big-number implementation |
| `moxie.wasm` | The js/wasm target |

Standard platform tags (`linux`, `darwin`, `amd64`, `arm64`, `js`, `wasm`)
are set according to the target.

---

## Modules

There is no module file. Moxie removed modules, and a `moxie.mod` or `go.mod`
sitting in a tree does not affect resolution.

A package belongs to one of three roots, in this order:

1. the toolchain tree, when its directory is under `MOXIEROOT`;
2. a repository under `MOXIEPATH`, whose first two path components name the
   module path;
3. nothing, when it is outside both, which leaves it subject to the language
   restrictions as user code.

Imports resolve through that layout, the package's `vendor/` directory, and the
installed-source cache. Version pins live in `MANIFEST`, which `moxie get`
writes. A `moxie.mod` is still read in one place: the major version it declares
is compared against the cached `.mxh` when the stable API is checked.

---

## Lexical Elements

### Comments

```
// line comment
/* block comment */
```

### Keywords

```
break    case     chan     continue  default
defer    else     for      func      goto
if       import   interface  map     package
range    return   select   struct    switch
type     var
```

`const` is not part of the grammar. The compiler recognizes the token only to
reject it with `const is not a declaration`; a positional constant block is
`enum ( ... )` and a single value is a binding (see
[Declarations and Scope](#declarations-and-scope)).

### Identifiers

Letter or underscore followed by letters, digits, or underscores. Unicode
letters are allowed.

All identifiers are accessible cross-package. There is no access control
based on case - any package can reference any identifier in any other package.

An identifier is part of the **stable API contract** if its first character is
a UTF-8 uppercase letter (Lu category) or if it carries the `#` prefix. This
includes ASCII A-Z and uppercase letters from any script with case distinction.

For scripts without case distinction (CJK, Arabic, Hebrew, Thai, etc.), the
`#` prefix marks an identifier as part of the stable API:

```moxie
func #计算(x, y int32) (sum int32) {    // stable API
    sum = x + y
    return
}

func 内部处理() (r int32) {              // accessible, but no stability guarantee
    r = 0
    return
}
```

The `#` is an annotation, not part of the identifier name. `#foo` and `foo`
are the same identifier - declaring both in the same scope is a redeclaration
error. The `#` only appears at the declaration site. Cross-package references
use the bare name:

```moxie
import "example/math"
result := math.计算(1, 2)
```

Removing or changing the signature of a stable API symbol (Capital or `#`)
without bumping the major version in `moxie.mod` is a compile error when
building against a cached `.mxh`. Lowercase symbols carry no stability
guarantee and may change freely between versions.

#### Predeclared Identifiers

The following identifiers are predeclared and may not be used as variable,
function, type, or constant names at any scope. Shadowing a predeclared
identifier is a compile error.

Types:

```
bool    byte    error     float32   float64
int8    int16   int32     int64     rune
string  uint8   uint16    uint32    uint64
uintptr comparable
```

`Edge`, `Sender` and `Receiver` are predeclared generic types and are subject
to the same no-shadowing rule:

```
Edge[In, Out]     a complementary pair: Recv In, Send Out
Sender[T]         a send-only channel
Receiver[T]       a receive-only channel
```

Constants:

```
true    false   nil     iota
```

Functions:

```
cap     clear   close   copy    delete  len
max     min     panic   pop     print   println
push    put     resize  spawn
```

Words:

```
shutdown    closed
```

`shutdown` and `closed` are predeclared channel words, not identifiers a
declaration may introduce. `shutdown` is the domain's termination channel;
`closed` is the spawn target's breaker result (see
[The Entry Point](#the-entry-point-main-spawn-targets-and-shutdown)).

#### No Scope Shadowing

Redeclaring an identifier that is already in scope is a compile error. This
applies at every level - a variable declared in a function body cannot be
redeclared in an `if`, `for`, `switch`, or any nested block:

```moxie
func f() {
    x := 1
    if true {
        x := 2         // compile error: x already declared in enclosing scope
    }
    for i := range s {
        i := i + 1     // compile error: i already declared in this scope
    }
}
```

To update a variable in a nested scope, assign to it:

```moxie
func f() {
    x := 1
    if true {
        x = 2          // legal: assignment, not redeclaration
    }
}
```

This rule eliminates an entire class of bugs where an inner declaration
silently hides an outer one, and the programmer reads the outer name while the
compiler reads the inner one.

### Operators and Punctuation

```
+    &     +=    &=     &&    ==    !=    (    )
-    |     -=    |=     ||    <     <=    [    ]
*    ^     *=    ^=           >     >=    {    }
/    <<    /=    <<=    <-    :=    ...   ;    :
%    >>    %=    >>=    &^    &^=         .    ,
~    !
```

The `|` operator has dual meaning depending on operand types:

| Context | Meaning |
|---------|---------|
| Integer operands | Bitwise OR (standard) |
| Slice or string operands | Concatenation - returns a slice containing elements from both operands |

The `+` operator is not defined on string or slice types. Use `|` for all
text and slice concatenation:

```moxie
msg := "hello " | name | "!"
s |= " suffix"
combined := sliceA | sliceB
```

The `...` token is valid in variadic parameter declarations
(`func f(args ...T)`) and in variadic call sites (`f(slice...)`).
`append` does not exist in any spelling - `push(s, v)` inserts elements and
`push(s, xs)` inserts a whole slice, with no `...` at the call site, and it is a
statement: `push` has no value, so `x := push(xs, v)` and `return push(xs, v)` do
not compile. Two mutators do carry one, and both write the caller's header:
`pop(s)` shortens the slice and returns the element it removed, and
`resize(s, n)` returns the header it set - the same backing at a new length, no
allocation and no copy. A map element is not addressable, so appending to one is
three statements - `s := m[k]; push(s, v); m[k] = s`. And
`a | b` concatenates slices. The name is not predeclared and
the compiler carries no append code path: the internal alias it once lowered to
(`__moxie_append`) is gone, so neither name resolves.

### Integer Literals

```
42        // decimal
0600      // octal (leading zero)
0o600     // octal (explicit prefix)
0xBadFace // hexadecimal
0b101010  // binary
1_000_000 // underscores for readability
```

### Floating-Point Literals

```
3.14
.5
1e10
1.5e-3
0x1p10    // hexadecimal float
```

### Rune Literals

```
'a'
'\n'
'\x41'
'A'
'\U00000041'
```

Rune literals have type `rune` (alias for `int32`). A rune is strictly a
Unicode code point value, not a byte or text fragment. `rune.String()` returns
a hexadecimal representation (e.g. `'a'.String()` returns `"0x0061"`), not a
UTF-8 encoding. To produce the UTF-8 byte sequence for a rune, use
`unicode/utf8.AppendRune` or `unicode/utf8.EncodeRune`.

Appending a rune directly to a string or `[]byte` with `|` is a compile error.
The programmer must explicitly convert the rune to its UTF-8 encoding first.

### String Literals

```
"hello\nworld"    // interpreted string literal
`hello\nworld`    // raw string literal (backslash is literal)
```

String literals produce values of type `string`. String constants are stored as
UTF-8 encoded byte sequences. The literal `"hello"` is five bytes of UTF-8; the
literal `"é"` is two bytes (`0xc3 0xa9`). To tokenize a string into runes
or process characters beyond raw bytes, iterate with `unicode/utf8`.

The `string` keyword is a representation pragma - it is the same type as
`[]byte` at the language level, but on the WASM target the compiler uses the
source spelling to choose between a native JS string (`string`) and a
byte-array object (`[]byte`). See [WASM String Pragma](#wasm-string-pragma).

### Slice Size Literals

```moxie
buf := []byte{:1024}          // slice of length 1024
table := []int32{:0:100}      // slice of length 0, capacity 100
```

The leading `:` after `{` distinguishes size literals from composite literals.
This is the only way to allocate a slice by size.

### Channel Literals

```moxie
ch := chan int32{}             // one-slot mailbox
ch := chan int32{10}           // 10 outstanding messages
```

This is the only way to create channels.

### Composite Literals

```moxie
p := Point{X: 1, Y: 2}
s := []int32{1, 2, 3}
m := map[string]int32{"a": 1, "b": 2}
```

---

## Types

### Boolean

```
bool
```

Values: `true`, `false`.

### Numeric Types

| Type | Size | Description |
|------|------|-------------|
| `int8` | 1 byte | Signed 8-bit integer |
| `int16` | 2 bytes | Signed 16-bit integer |
| `int32` | 4 bytes | Signed 32-bit integer |
| `int64` | 8 bytes | Signed 64-bit integer |
| `uint8` | 1 byte | Unsigned 8-bit integer |
| `uint16` | 2 bytes | Unsigned 16-bit integer |
| `uint32` | 4 bytes | Unsigned 32-bit integer |
| `uint64` | 8 bytes | Unsigned 64-bit integer |
| `float32` | 4 bytes | IEEE 754 32-bit float |
| `float64` | 8 bytes | IEEE 754 64-bit float |
| `byte` | 1 byte | Alias for `uint8` |
| `rune` | 4 bytes | Alias for `int32` |

`int` and `uint` are **undefined**, not restricted: they are not predeclared,
so `var x int` is `undefined: int` and a program may declare its own `int`
type. Always use explicit widths (`int32`, `int64`, `uint32`, `uint64`) for
real integers. Slice indexes and `len()`/`cap()` return `int32`.

`uintptr` is a predeclared pointer-sized integer, the type used for pointer
arithmetic with `unsafe.Pointer`; it is not a replacement for a typed pointer.

Complex number types do not exist.

#### Builtin Type Stringers

All builtin numeric and boolean types implement `String() string`, satisfying
`fmt.Stringer`. This is how `fmt` works without reflection or empty interfaces -
`fmt` variadics use `...Stringer` not `...any`/`...interface{}`, and each
argument's `.String()` method is called directly:

```moxie
n := int32(42)
msg := "count: " | n.String() | " items"
```

Output formats:

| Type | Example | Output |
|------|---------|--------|
| `bool` | `true.String()` | `"true"` |
| `int8`..`int64` | `int32(42).String()` | `"42"` |
| `uint8`..`uint64` | `uint64(255).String()` | `"255"` |
| `float32`, `float64` | `float64(3.14).String()` | `"+3.14000000000000e+000"` |
| `byte` | `byte(0xff).String()` | `"ff"` (hex pair) |
| `rune` | `'a'.String()` | `"0x0061"` (hex code point) |
| `string` | `"hi".String()` | `"hi"` (identity) |

Untyped constants resolve to their maximal typed equivalent for `.String()`:
`UntypedBool` to `bool`, `UntypedInt` to `int64`, `UntypedFloat` to `float64`,
`UntypedRune` to `rune`, `UntypedString` to `string`.

### Text Type

`string` and `[]byte` are the same type. They have identical runtime layout
(pointer, length, capacity), are mutually assignable, and are interchangeable
everywhere. There is no immutable string type - all text is a mutable byte
slice.

```moxie
name := "hello"              // type is string (= []byte)
var s string = []byte{72}    // direct assignment, no conversion
b := []byte("world")         // no-op, same layout
s = b                        // no copy
one := string{b[0]}          // a composite literal: one byte
```

A string type is a composite literal type for the same reason: `string{b[0]}` is
a one-byte slice, and a named string type takes the same literals. Go refuses
both spellings because a string is not a composite type there.

The keyword `string` is retained as a representation pragma. Use `string` in
signatures and struct fields for readability and correct WASM codegen:

```moxie
func greet(name string) (msg string) {
    return "hello " | name
}
```

`range` over a string yields individual bytes, not runes. To iterate over
UTF-8 code points, use `unicode/utf8.DecodeRune` or a rune iterator.

### Array Types: there are none

`[N]T` is not a type in Moxie. A slice covers every use an array has - it indexes
the same way, it compares with `==` element by element, and it grows when the
extent was wrong - so a fixed extent is a second type with a second set of
layout, copy and comparison rules for no gain.

The substitution is mechanical:

```moxie
// was: var a [4]int32
var a []int32 = []int32{:4:4}

// was: var b [3]string = [3]string{"x", "y", "z"}
b := []string{"x", "y", "z"}
```

`[]T{:len:cap}` allocates the extent and sets the length, so the result behaves
as the array did: `len(a)` is 4, indexing and writing work, and `a == c` compares
the elements. The difference is that `push` can extend it.

The stdlib still contains real array types at this revision in 33 files (86
declarations), concentrated in `crypto/internal/fips140/nistec` (31),
`runtime` (20), `internal/coverage` (18), `crypto/ec/secp256k1` (7),
`edwards25519` (4), the syscall definition tables, `internal/trace`, `embed` and
`x/crypto/chacha20`. They are residue from the Go-derived tree, not an exemption
from the rule; each is converted to a slice as its package is touched. The two
shapes are a fixed hash or key carried by value (`[16]byte`, `[32]byte`) and a
precomputed table struct. User code always gets `fixed-size arrays are not a
type` with the substitute in the message, and no package the transpiler emits
contains one.

### Slice Types

Dynamic-length view over a backing array.

```moxie
var s []int32
buf := []byte{:1024}          // allocate with size literal
table := []int32{:0:100}      // length 0, capacity 100
items := []string{"a", "b"}   // composite literal
```

#### Package-Level Bindings Used as Constants

A package-level binding whose initializer is an integer literal is usable where
a constant is required, because that is what the stdlib's tables are:

```moxie
rngLen = 607
rngTap = 273

type rngSource struct {
	tap  int32
	feed int32
	vec  []int64   // allocated to rngLen by Seed
}
```

- **The value is the DECLARATION's.** A binding that `init` later reassigns
  still resolves to its declared value in a constant context. Do not write a
  binding that is both reassigned and used as one.
- **State the type when the value does not fit `int32`.** An untyped integer
  binding takes `int32` at its declaration, so `rngMax = 1 << 63` overflows it
  and is refused. Write `rngMax = uint64(1) << 63`. This is the same rule as
  every other untyped constant in Moxie: it has a default type, and a value
  outside that type needs the type spelled out.
- The array-extent use of such a binding is **stdlib-only**: user code has no
  array types, so the only constant contexts left to it are the fixed-size
  literal dimensions in exempt packages.

## Slice Equality

Any slice with a comparable element type supports `==` and `!=`. The comparison
asks one question - are these two buffers equal - and the buffers are the
segments the lengths mark: the lengths are compared first, so a length
difference is already an answer, and then the bytes of the segment are compared
element for element. Capacity is not part of the question, and neither is
anything stored past the length, so two slices of the same length and the same
live bytes are equal however much room is left behind them.

```moxie
a := []int32{1, 2, 3}
b := []int32{1, 2, 3}
println(a == b)               // true
println([]int32{1, 2} == []int32{1, 2, 0})   // false: lengths differ
```

Text equality is the same rule, because `string` is `[]byte`. A four-byte buffer
whose first two bytes are `ab` and whose last two were never written is NOT equal
to `"ab"`: the zero tail is past the length, and past the length is not part of
the question. This is a decision, not an oversight - the alternative rule (a zero
tail is unwritten, so ignore it) makes every zero-filled buffer equal to `""`,
and a lookup that asks "is this key empty" then answers yes for an
uninitialised key. `tests/features/push/equality` pins the decision.

An element that is itself a header is compared as a header. A string element is
a `{ptr, len, cap}` header, and a string constant is one object per occurrence,
so two separately built `[]string` values holding the same text are NOT equal:

```moxie
x := []string{"a"}
y := []string{"a"}
println(x == y)               // false: the element headers differ
println(x[0] == y[0])         // true: string equality is by content
```

Compare the elements, not the slice, when the elements are strings or pointers.
`bytes.Equal` is the strict byte comparison and is the right tool for digests,
MACs and wire fields.

### Map Types

Hash maps with comparable key types and arbitrary value types.

```moxie
m := map[string]int32{}
m["key"] = 42
v, ok := m["key"]
delete(m, "key")
```

A map has no size declaration: there is no `map[K]V{:n}`, so a map cannot be
presized the way a slice can with `[]T{:n}`. Unbounded growth is therefore a
property of the type rather than a policy - the map grows when its load factor
demands it, and no write is refused for want of capacity. A slice that must not
grow is presized and written with `put`; a map has no equivalent and needs none.

Map iteration is deterministic. `range` over a map visits keys in ascending
lexicographic order of their encoded representation. This means identical maps
produce identical iteration sequences across runs and across machines.

#### Map key types

A key must be a type the map can store and compare on its own: a scalar, a
string, a struct of those, a pointer or a channel. `func` and `map` keys are
refused (`invalid map key type func()`), because neither has `==`.

A **slice is refused as a key** even though `==` on two slices compares their
elements. The map stores the key's header, so a second slice with the same
elements would be a different key: `m[k2]` would be the zero value while
`k == k2` was true. One question with two answers is the defect, and the map
cannot fix it by copying the key, because the elements are the caller's storage.
Copy the key to a string (`string(k)`) or to a comparable value when a keyed
lookup is what is wanted.

### Generic Types and Functions

A type declaration or function may take type parameters. The syntax is Go's:

```moxie
type Handle[T comparable] struct {
    v T
}

func Make[T comparable](value T) (out Handle[T]) {
    out.v = value
    return
}

func Clone[M ~map[K]V, K comparable, V comparable](m M) (out M) {
    out = map[K]V{}
    for k, v := range m {
        out[k] = v
    }
    return
}
```

A constraint names a type set or a method set, and it must be concrete and
non-empty:

- `comparable`, `cmp.Ordered`, or an interface with at least one method;
- a term `T`, a tilde term `~T` (the type whose underlying type is `T`), and
  unions of terms: `~int32 | ~int64`;
- never `any` or `interface{}`. The empty interface is not predeclared and the
  constraint would be rejected.

Instantiation is written `Handle[int32]`, `Edge[Req, int32]`, `iter.Seq[V]`.
A type parameter may not appear in a spawn frame path: no `cap` tag can bound
it, and the codec cannot size an unknown type.

### Channel Types

```
chan T          // bidirectional
chan<- T        // send-only
<-chan T        // receive-only
```

Channels are the primary synchronization mechanism within a domain. A channel
value crosses a domain boundary as a handle, not as payload.

### Edge Types

An `Edge` is a declared pair of complementary one-way channels, created once
and owned by one side:

```moxie
parent, child := edge[In, Out]{2}
```

`parent` has type `Edge[In, Out]`: `parent.Recv` receives `In` and
`parent.Send` sends `Out`. `child` is the complement, `Edge[Out, In]`:
`child.Recv` receives `Out` and `child.Send` sends `In`. The depth and the
optional frame budget follow the channel literal rules:
`edge[In, Out]{depth}`, `edge[In, Out]{depth, budget}`.

`Sender[T]` and `Receiver[T]` are the predeclared one-direction types, usable
as function parameters and struct fields:

```moxie
func publish(out Sender[Msg]) { out <- Msg{} }
func consume(in Receiver[Msg]) { println(<-in) }
```

An `Edge` is **affine**: it has one owner and moves once. The permitted uses
are field access, passing it to one `spawn`, or returning it from a function.
It cannot be copied, stored in a struct, slice or channel, or passed to two
spawns. Only the `Sender` end can be closed.

---

## Declarations and Scope

### Package Scope Rules

Package-level declarations follow strict rules. A package-scope variable is a
**binding**, and it is written without `var`:

**Allowed at package scope:**

- `Name Type` - zero-valued binding
- `Name = Expr` - binding with an initializer
- `Name Type = Expr` - binding with both
- `enum ( ... )` - a positional constant block
- `type` declarations
- `func` declarations, including methods
- the directives `//:linkdata`, `//:linkname` and `//:embed`

**Not allowed at package scope:**

- `var` in any form - `var` is a function-scope keyword
- `const` in any form - the compiler rejects it; use `enum` or a binding

A zero-valued binding is static storage placed by the linker in `.bss`; no
runtime code runs for it. A binding with an initializer is evaluated during
package initialization, in dependency order, before `init()`. A binding whose
initializer is an integer literal is also usable where a constant is required
(an array extent in the exempt stdlib), and its value is
the declared one even if `init` later assigns to it.

An untyped binding takes `int32` at its declaration. A value outside that range
must spell the type: `Big uint32 = 0xC1059ED8`, not `Big = 0xC1059ED8`.

### Enum Blocks

A positional constant block is `enum ( ... )`:

```moxie
type Form int32

enum (
    NFC Form = iota
    NFD
    NFKC
    NFKD
)
```

The rules:

- the block must contain `iota`, or it is not an enum block;
- a text literal is not allowed in the block;
- `iota` starts at 0 and advances by 1 for each line;
- an expression applied to `iota` is inherited by the following lines, so
  shifting, masking and arithmetic all work;
- a name may spell its type on the first line and successors inherit it;
- `_` skips a value.

```moxie
enum (
    _        = iota
    KB int64 = 1 << (10 * iota)  // 1024
    MB                           // 1048576
    GB                           // 1073741824
)
```

Untyped constants have unlimited precision and are narrowed to the required
type at the use site. A single named value that is not part of a block is a
binding, not a constant: `Pi = 3.14159`.

### Type Declarations

```moxie
type Duration int64
type Point struct { X, Y float64 }
type Reader interface { Read(p []byte) (n int, err error) }
```

Named types may be declared over any type that can carry methods: numeric,
bool, text, struct, slice, map and interface types. A fixed-extent array is not
a type, so it cannot be a base type either; a named slice carries the extent.
A name over a slice or map exists to give that type a METHOD SET, and that is
what makes the name worth having:

```moxie
type Events []Event
func (e *Events) Add(v Event) { push(*e, v) }

type Index map[string]int32
func (x *Index) Add(k string, n int32) { (*x)[k] = (*x)[k] + n }
```

A pointer receiver is what makes the mutation real: `push(*e, v)` writes
the caller's variable and the new header survives the return. Go's value
receiver is the reason a method on a named slice there looks like it "forks"
its receiver: element writes reach the shared backing array while a rebinding
of the receiver is lost, so some mutations persist and some vanish. Moxie does
not have that split. A value receiver on a named slice or map is a **reference
receiver**: the receiver is a header for storage the caller owns, so the method
body may reslice or push it and the caller sees the new header. The spelling is
accepted and treated exactly like `*Name`. A value receiver on a struct is a
compile error, because a struct value is a copy and the mutations would be
lost.

An alias of such a type is the same type, method set included:
`type A = Names` makes `A` another spelling of `Names`, not a new type.

### Variable Declarations

At package scope there is no `var`; the binding forms above are the whole
syntax:

```moxie
counter int32
buf []byte
ready bool
defaultTimeout int64 = 5000
```

Inside functions, full declaration syntax is available:

```moxie
var x int32 = 42
y := compute()
```

Variables are allocated at the point of declaration in execution order. There
is no hoisting. See [Memory Management](#memory-management) for lifetime
rules.

No declaration (`var` or `:=`) may reuse a name that is already visible in
the current or any enclosing scope. See [No Scope Shadowing](#no-scope-shadowing).

### External Data Bindings (`//:linkdata`)

A package-level byte slice can be bound to data that the link step supplies
instead of storage the package defines:

```moxie
//:linkdata 48 go:fipsinfo
var Linkinfo []byte
```

The compiler builds the slice header itself: the data pointer is the named
symbol, `len` is the declared length, and `cap` is `-1`. The symbol is declared
`extern_weak`, so a build in which nothing produces it still links and leaves
the data pointer null.

The directive exists because an externally-produced blob would otherwise need a
struct whose field layout has to match a foreign writer. A slice header is the
one shape the compiler can construct for data it does not define, so the layout
question never reaches a type.

The capacity word is the all-ones sentinel internally, but `cap()` reports the
length, so `0 <= len <= cap` holds for every consumer; the sentinel is what the
length-changing builtins check. The usual `len <= cap` invariant is deliberately violated, and every
builtin that would change the length refuses it:

- `push` dies with "linkdata slice: cap is foreign (copy it first)" instead of
  writing past the imported symbol - an all-ones capacity would otherwise look
  large enough and the store would silently run off the end of the blob;
- `pop` refuses, because shortening the slice is still a change of length;
- `resize` refuses any new length, including a smaller one.

Reading, indexing and slicing within `len` are unaffected.

Binding is one-way and read-only. A package-level variable cannot be assigned
outside `init`, and a store through it - `Linkinfo[0] = 0` - is rejected as a
package-global mutation, so a link-data slice cannot be written at all. Data
that has to be written belongs in a slice the application creates: in `main`
itself, or in an initializer function that something in `main` calls. A main
package may declare `init()` as well; it runs before `main`. Reads copy from
the bound slice into that storage.

Constraints:

- the variable must be a slice of one-byte elements;
- the length is fixed: `push`, `pop` and `resize` all refuse the binding;
- the declared length must be positive;
- the symbol is declared `[length x i8]`, so every package that binds the same
  symbol must declare the same length - `llvm-link` merges the declarations;
- `//:linkdata` is spelled `//:linkdata` in Moxie source and the Go toolchain
  used for the bootstrap sees it rewritten as `//go:linkdata`, exactly like
  `//:linkname`.

### `//:linkname` names a location, `//:embed` carries the data

`//:linkname <local> <symbol>` binds a declaration to a symbol that already
exists at link time: the address of a function the runtime exports, or the
address of a variable another object defines. It names a **memory location**,
and that is all it can do - it carries no length, no capacity and no ownership.
A blob brought in through a linkname is an address whose size the program does
not know, so it must not be used to import binary data.

Raw data belongs to `//:embed`, which copies the file's bytes into the
compiler's output and generates the length itself:

```moxie
//:embed data/C_r16.bin
var _C_r16 []uint16
```

`//moxie:embed_le <path>` does the same for a typed table, taking the element
size from the declaration (`[]uint16`, `[]uint32`, `[]int32`, `[]int64`, and the
unicode table structs `[]Range16`, `[]Range32`, `[]CaseRange`, `[]foldPair`) and
dividing the file size by it for the element count. The result is a normal
slice whose storage is part of the module, with `len` and `cap` derived from the
file - no external producer, no capacity sentinel, no struct layout to agree on.

Byte order: embed copies bytes verbatim and never swaps them. `_le` names the
file's order, so the file must match the target's; every current target
(amd64, arm64, 386, wasm) is little-endian, and a big-endian input would need a
conversion pass first - there is no `_be` variant.

`//:embed` is understood by both compilers (the bootstrap loader rewrites it to
`//go:embed`). `//moxie:embed_le` is implemented in stage4 only: the loader
rewrites `//:` pragmas, not `//moxie:` ones, so a legacy build of a package
using it sees a zero-valued global. Recorded as a bilateral gap in
`the work log`.

### Short Variable Declarations

```moxie
x := 42
name, err := readName()
```

Available only inside functions. The same no-shadowing rule applies - every
name on the left side of `:=` must be new to the current scope and not
declared in any enclosing scope.

### Function Declarations

All return values must be named. Unnamed return values are a compile error.
The names document what the function produces and are visible at the call site
in documentation and tooling - without them the meaning of each return
position is hidden inside the function body:

```moxie
func add(x, y int32) (sum int32) {
    sum = x + y
    return
}

func swap(a, b int32) (first, second int32) {
    return b, a
}

func greet(names ...string) {
    for _, n := range names {
        println(n)
    }
}

func read(p []byte) (int, error) {    // compile error: unnamed return values
    // ...
}
```

Named return values are implicit variable declarations at the top of the
function scope, initialized to zero. They are subject to the no-shadowing
rule - no parameter, local variable, or nested declaration may reuse a
return value name. A bare `return` statement returns their current values.
An explicit `return x, y` assigns to the named returns and then returns.

### Method Declarations

A method on a struct or scalar type must use a pointer receiver. A value
receiver there is a compile error.

```moxie
func (p *Point) Translate(dx, dy float64) {
    p.X += dx
    p.Y += dy
}

func (p Point) String() string {   // compile error: value receiver on a struct
    return "..."
}
```

A type with methods is state. The receiver is a reference to that state, not a
copy of it. On a struct, a value receiver creates a hidden copy that silently
discards mutations, splitting the caller's mental model between "this method
changes the object" and "this method pretends to". Pointer receivers make the
reference explicit and uniform.

A named slice or map is the exception: its value is a header for storage the
caller owns, so a value receiver is a **reference receiver** and is accepted.
`func (e Events) Add(v Event)` may push onto `e` and the caller sees the new
header, exactly as if the receiver were `*Events`. See
[Type Declarations](#type-declarations).

---

## Packages

### Package Declaration

Every source file starts with a package clause:

```moxie
package mypackage
```

A `package main` declaration defines an executable program. The entry point is
`func main()`.

### The Entry Point: main, spawn targets and shutdown

Two functions in a process are special, and the compiler enforces both shapes.

**`main`.** A main package may declare `init()`; it runs before `main`. The
shape of `main` is:

```moxie
func main() {
	select {
	case <-shutdown:
		return
	default:
	}

	// setup ...

	for {
		select {
		case <-shutdown:
			cleanup()
			return
		case msg := <-in:
			handle(msg)
		}
	}
}
```

The first select satisfies the check for a batch program that runs straight
through; the loop's arm is what makes the program stoppable while it runs. The
check is mandatory - a `main` without a `case <-shutdown:` arm is a compile
error:

    main must select on shutdown: add a `case <-shutdown:` arm to its select
    (or a non-blocking one at entry for a batch program), because a program
    that cannot be told to stop has to be killed

`shutdown` is a predeclared word, not `close`: `close(ch)` remains the builtin.
The channel is created on first use in the root arena, so it outlives every
frame that selects on it, and it is only ever closed.

**Spawn targets.** A function is a spawn target when its ONE result is named
`closed` and typed `chan struct{}`:

```moxie
func worker(in chan Request, out chan Response) (closed chan struct{}) {
	for {
		select {
		case <-closed:
			return closed
		case req := <-in:
			out <- handle(req)
		}
	}
}
```

The compiler enforces that shape too: a target must select on its `closed`
breaker and return it. A target that never selects on it is rejected:

    spawn: node never selects on its closed breaker; a spawned domain must
    handle termination, so its loop selects on <-closed and returns the breaker

The breaker is a SIGNAL, not a message: nothing is ever sent on it, `close` is
the whole event, and a parent stops a child with `close(done)`. A nil breaker
means never canceled. `shutdown` for the entry point and `closed` for a spawned
domain are the same primitive, which is why the shapes repeat.

**Graceful shutdown.** The close of `shutdown` is cooperative: the platform's
stop source raises it (SIGINT/SIGTERM hosted, `module_exit` in a module, the
host's teardown on wasm, where the channel never fires), and the runtime closes
the channel in normal context at the next wait - a signal handler only raises a
flag, it cannot allocate or close a channel. "Graceful" means:

- **reach a wait.** A domain parked in a select wakes; a domain in a tight
  compute loop does not see the close until it waits, so long tasks are broken
  into units that let the loop come back around.
- **finish the current unit, then leave.** The arm runs between units, never
  mid-store - the same rule a worker follows for its `closed` breaker.
- **close children first, then flush, then return.** A parent closes each
  child's breaker (the close propagates through the pipe-bound channels), then
  releases what it owns. There is no join primitive: if a parent must know a
  child has finished, the child sends on a completion channel before returning;
  the breaker itself only signals.
- **the breaker carries no payload and no acknowledgement.** Correctness cannot
  depend on the parent hearing back.

**The involuntary exit.** `panic` is death: there is no `recover`, deferred
calls do not run on the way out, and an involuntary stop - SIGKILL, OOM, power
loss, a crashed module unloaded by the kernel, a Worker torn down by the page -
runs neither the shutdown arm nor any deferred code. The shutdown path is an
optimization for a clean exit, never the mechanism that makes state correct.
State that must survive an involuntary exit has to be recoverable without it:
write the new file and `rename` it into place; append a commit record and treat
the last complete record as the state; make replay idempotent; checksum what is
persisted so a torn tail is detected rather than adopted. A program whose state
is only consistent if the shutdown arm ran was not graceful - it was lucky.

### Import Declarations

```moxie
import "fmt"
import (
    "bytes"
    "io"
)
import alias "some/package"
```

`import "strings"` is a compile error. Use `import "bytes"` - since `string`
and `[]byte` are the same type, the `bytes` package handles all text
operations.

**An import binds in the file that declares it.** A package may be imported by
one file and not by another, and a name used in a file must be imported in that
file. Two files of one package may bind the same local name to different
packages; each resolves to its own. This is go/types' file scope, so the legacy
compiler and stage4 agree on it, and it is the rule the `undefined: <pkg>`
diagnostic enforces - a name that only another file imported is undefined here,
not a package-scope binding.

### The `moxie` Package

The `moxie` package is force-imported by the compiler (like `runtime`). It
provides the `Codec` interface and built-in codec wrapper types for spawn
boundary serialization. User code imports `moxie` explicitly when using Codec
types.

### init Functions

Any package, main included, may declare at most one `init` function:

```moxie
func init() {
    // package initialization - assign non-zero values to package bindings
}
```

Rules:

- **All packages**: at most one `init()` per package. A main package's `init()`
  runs before `main()`, exactly like a library package's.
- **Body restrictions**: `init()` must not contain `spawn()` calls or
  `select` statements. It runs during the sequential package initialization
  phase before the program's event loop starts. No event dispatch or
  inter-domain communication is possible during init.
- `init()` takes no arguments and returns no values.
- `init()` is called automatically by the runtime during program startup, in
  dependency order.

The primary purpose of `init()` is to assign non-zero initial values to
package-scope bindings, since a binding's initializer is evaluated during
package initialization and some values can only be built by a statement:

```moxie
defaultTimeout int64

func init() {
    defaultTimeout = 5000
}
```

---

## Expressions

### Operands

```
Operand = Literal | OperandName | "(" Expression ")" .
```

### Primary Expressions

```moxie
x
x.f            // field or method
a[i]           // index
s[lo:hi]       // slice
s[lo:hi:max]   // full slice
f(args)        // function call
T(x)           // type conversion
x.(T)          // type assertion
```

### Type Assertions

```moxie
v := x.(int32)          // panics if x is not int32
v, ok := x.(int32)      // ok is false if x is not int32
```

### Type Switches

```moxie
switch v := x.(type) {
case int32:
    println(v)
case string:
    println(v)
default:
    println("unknown")
}
```

### Operators

Unary operators:

| Op | Meaning |
|----|---------|
| `+` | Numeric identity |
| `-` | Numeric negation |
| `!` | Logical NOT |
| `^` | Bitwise complement |
| `~` | Bitwise complement (alias for `^`) |
| `*` | Pointer dereference |
| `&` | Address-of |
| `<-` | Channel receive |

Binary operators (by precedence, highest first):

| Precedence | Operators |
|------------|-----------|
| 5 | `*` `/` `%` `<<` `>>` `&` `&^` |
| 4 | `+` `-` `\|` `^` |
| 3 | `==` `!=` `<` `<=` `>` `>=` |
| 2 | `&&` |
| 1 | `\|\|` |

The `|` operator at precedence 4 performs bitwise OR on integers and
concatenation on slices and strings.

The `+` operator is defined on numeric types only, not on strings or slices.

### Conversions

```moxie
x := int64(42)
f := float64(x)
s := string(buf)        // no-op (same type)
b := []byte(s)          // no-op (same type)
```

Conversions between `string` and `[]byte` are no-ops since they are the same
type.

---

## Statements

### Assignment

```moxie
x = 42
x += 1
x |= " more"          // string/slice append-assign
a, b = b, a            // parallel assignment
```

### Send Statement

```moxie
ch <- value
```

### If Statement

```moxie
if x > 0 {
    println("positive")
} else if x < 0 {
    println("negative")
} else {
    println("zero")
}

if err := do(); err != nil {
    return err
}
```

### For Statement

Three forms:

```moxie
// condition-only (while loop)
for x > 0 {
    x--
}

// C-style
for i := int32(0); i < 10; i++ {
    println(i)
}

// range
for i, v := range slice {
    println(i, v)
}

// infinite loop
for {
    select { ... }
}
```

#### Range Expressions

| Range over | Key type | Value type |
|------------|----------|------------|
| Array, slice | `int32` (index) | Element type |
| String | `int32` (byte index) | `uint8` (byte value) |
| Map | Key type | Value type |
| Channel | Element type | - |
| Integer | `int32` | - |

`range` over a string yields individual bytes, not runes. To iterate over
UTF-8 code points, use `unicode/utf8.DecodeRune` or a rune iterator.

### Switch Statement

```moxie
switch x {
case 1, 2:
    doOneOrTwo()
case 3:
    doThree()
default:
    doOther()
}
```

Each case is self-contained. There is no `fallthrough` statement. To handle
multiple values with shared and distinct logic, use comma-separated case
expressions with conditional subdivision inside the case body:

```moxie
switch x {
case 1, 2, 3:
    doCommon()
    if x == 1 {
        doSpecialForOne()
    }
case 4:
    doFour()
}
```

Expression switches and type switches are both supported.

### Select Statement

`select` is the central event dispatch mechanism of Moxie programming. It is
bidirectional - it can both send and receive on channels in the same statement.
All event-driven control flow within a domain reduces to `select`:

```moxie
select {
case v := <-ch1:
    handle(v)
case ch2 <- x:
    // sent
case <-timer:
    // timeout
default:
    // no channel ready
}
```

Cases are checked in the order they are written, top to bottom. If multiple
channels are ready simultaneously, the first ready case wins. This is
deterministic - there is no random selection among ready cases.

`select` multiplexes channel messages, I/O events, and timer expirations into
a single event loop. The idiomatic Moxie program structure is `for { select
{...} }` at the core of each domain. Case ordering determines priority - put
higher-priority channels first.

`select` must not appear inside `init()` functions. Event dispatch begins only
after all packages are initialized and `main()` starts.

### Defer Statement

```moxie
defer f.Close()
```

Deferred calls execute in LIFO order when the enclosing function returns,
before the frame's arena is released and before the return values are handed to
the caller. A deferred call's arguments are evaluated at the `defer` statement,
not at return.

Defers do not run when a `panic` kills the domain: a panic is death, there is
no `recover`, and the arena release and the deferred list both die with the
thread. Cleanup that must happen on an involuntary exit has to be recoverable
without running code.

A method value is not a closure environment, so `defer c.Close()` is legal: the
receiver travels as an argument on the defer record. `f := c.Close` is refused
as a capture.

### Return Statement

```moxie
return
return x
return x, nil
```

### Branch Statements

```moxie
break
break label
continue
continue label
goto label
```

`break` and `continue` with labels reference enclosing `for` loops only.
`goto` transfers control to any label within the same function - the target
label does not need to precede a `for` loop. A bare label (not preceding a
`for` loop) is legal only if referenced by a `goto`.

### Labeled Statements

Labels on `for` loops, referenced by `break` or `continue`:

```moxie
outer:
    for i := range items {
        for j := range items[i] {
            if done(i, j) {
                break outer
            }
        }
    }
```

Labels for `goto` targets:

```moxie
func process(data []byte) (err error) {
    if len(data) == 0 {
        goto cleanup
    }
    // ... processing ...
cleanup:
    release(data)
    return nil
}
```

---

## Built-in Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `push` | `push(s []T, xs ...)` | Appends: each argument is either one element of `[]T` or a whole `[]T`, and both mean append - no `...` is written at the call site. Grows when capacity is short (lazy-init floor 4, then doubling). The abandoned backing stays in the arena that allocated it. Store-back is implicit. |
| `put` | `put(s []T, elems ...T)` | Stores at `len(s)` and advances the length. Never allocates: panics when the capacity cannot hold the elements. Statement, like `push`. |
| `pop` | `pop(s []T) T`, `pop(s []T, elems ...T)` | **Function**: returns the element it removes and shortens the slice by one (`v := pop(s)`). The statement form discards the value. `pop(s, elems...)` removes `len(elems)` elements and returns nothing. Panics on an empty slice. Store-back is implicit. |
| `resize` | `resize(s []T, n int32)` | Sets the slice length to n. Panics if n > cap or n < 0. Store-back is implicit. |
| `cap` | `cap(v) int32` | Capacity of a slice or channel |
| `clear` | `clear(m)` | Clears a map, or zeroes a slice's elements in place (length unchanged) |
| `close` | `close(ch)` | Closes a channel |
| `copy` | `copy(dst, src []T) int32` | Copies elements between slices |
| `delete` | `delete(m, key)` | Deletes a map entry by key |
| `len` | `len(v) int32` | Length of a string, slice, map, or channel |
| `max` | `max(x, y...) T` | Maximum of comparable values |
| `min` | `min(x, y...) T` | Minimum of comparable values |
| `panic` | `panic(v error)` | Stops execution with an error value - FATAL, no recover |
| `print` | `print(args...)` | Prints to stderr (no newline) |
| `println` | `println(args...)` | Prints to stderr (with newline) |
| `spawn` | `spawn(fn, args...) chan struct{}` (target result named `closed`) | Creates a new isolated domain thread |

`len` and `cap` return `int32`, not a platform-dependent integer.
`recover` is not callable - a panic is fatal - and no longer appears above.
The full slice survey, including the reader costs, is [docs/slices.md](slices.md).

### push/pop/resize vs append

`append` is **undefined** in Moxie - the name is not predeclared, and the
compiler has no append lowering left: the internal `__moxie_append` alias it
used to keep is gone, so a source file cannot reach append semantics under any
spelling. It was removed because it conflates two operations - allocation and
element insertion - into one call with unpredictable behavior:

- `append` sometimes returns the same backing array, sometimes a new one.
  The caller cannot know which without comparing pointers.
- `append` sometimes copies, sometimes doesn't. Code that aliases a slice
  prefix and then appends to the original may or may not corrupt the alias,
  depending on whether capacity happened to be sufficient.
- `append` hides capacity decisions from the programmer. Growth strategy is
  runtime-internal; the programmer never declares intent about expected size.

`push` separates the two:

- **Allocation** is explicit: declare capacity with `[]T{:0:cap}`. A push from
  a zero-capacity slice lazy-inits it to the first push batch (floor 4) in one
  allocation.
- **Insertion** is `push(s, v1, v2, ...)` - stores elements into the capacity
  that is there. The compiler emits the store-back to `s` implicitly (like
  `i++` modifies `i`).
- **Each argument is one element or one whole slice, and the destination
  decides which.** `push(s, v)` appends the value, `push(s, xs)` appends every
  element of `xs`, and one call may mix them: `push(b, '"', k)` appends the
  byte `'"'` and then all of `k`. Nothing at the call site says which is which,
  because nothing needs to: an argument is a slice when it is assignable to the
  destination's type and an element otherwise, and the two cannot be confused -
  an element of `[]T` is never assignable to `[]T`. A string is a `[]byte`, so
  the same rule gives `push(b, "abc")` and `push(b, 'x', tail)` on text.
  `push(s, xs...)` is still accepted for code written before the rule, but it
  is no longer needed: Go's `append` needs the ellipsis because its variadic
  call has to pick one interpretation at the call site, and here the language
  picks it per argument. The ellipsis form is transitional - it exists so that
  code written against the old rule keeps compiling, and it can be removed once
  stage4 mirrors the per-argument rule, since stage4 is the only consumer that
  has not been updated. Removing it later is a language change, not a compiler
  fix, and it needs no deprecation period beyond the one it is having.
- **Overflow grows, and growth is charged to the arena.** Pushing past the
  capacity doubles it and copies the elements, so a push loop into a slice
  never presized enters the growth regime; every abandoned backing stays live
  in the arena that allocated it until that arena is released. In a sovereign
  receiver's arena that is permanent. This is why the tree's growth happens
  inside free functions (their frame arena dies at return). There is no capacity
  helper to call: `push` is the growth, for one element, for several, and for a
  spread, because `runtime.slicePush` takes an element count. Presize with
  `[]T{:n}` when the count is known, and let the one place that must grow be a
  function whose garbage dies early.

`pop` and `resize` complete the set: `pop` is the inverse of a single-element
push and returns what it removed, and `resize` gives direct control over length
without touching capacity.

```moxie
items := []int32{:0:100}      // explicit capacity
push(items, 1, 2, 3)         // items is now [1, 2, 3], len=3, cap=100
last := pop(items)           // last is 3, items is now [1, 2], len=2
pop(items)                   // value discarded, items is [1], len=1
resize(items, 0)             // items is now [], len=0, cap still 100
```

`pop(s, elems...)` is the bulk form and returns nothing, because there is no
single value to return: it removes as many elements as `elems` holds, which is
the mirror of `push(s, elems...)`.

#### `put`: insertion without allocation

`push` does two things: it allocates when the capacity is short, and it stores
the elements. `put` is the second half on its own. It stores at `len(s)`,
advances the length by the number of elements, and never allocates.

The grow is the expensive half, and it is worth naming what it costs: a new
buffer is allocated (through the arena, so it is not free), the live elements
are copied into it, the slice's buffer pointer is replaced, and the old buffer
is marked unused so the reaper can reclaim it. That is sound only where the
caller has said the slice may grow. `put` is for the case where the caller
already did that work by declaring the capacity:

```moxie
buf := []int32{:64}          // length 64, capacity 64
resize(buf, 0)               // length 0, capacity still 64
put(buf, 10, 20)             // length 2; buf[0] is 10, buf[1] is 20
```

The shape it is for is a presized buffer written through a cursor, where a
growth step would be a bug rather than a slow path: a scratch buffer owned by a
long-lived arena, an emitter's operand list, a wire encoder. `put` makes that
discipline checkable. It refuses, with a panic, when the capacity cannot hold
the elements:

- `cap(s) == 0`: there is nothing to write into, so the caller never presized.
- `len(s) + n > cap(s)`: the presize was wrong, or the count grew past it.
- the slice is a `//:linkdata` binding: its capacity is foreign and its length
  is fixed at build time, so there is no capacity to write into.

```
put: capacity exceeded; presize with []T{:n} - put does not grow
```

`put` takes one element, several, or a spread, exactly like `push`, and like
`push` it is a statement: the store-back to `s` is implicit.

---

## Self-Tail Calls

A function whose return is a call to itself is rewritten as a loop, by both
compilers. The shape is exact: the call must be the WHOLE operand of the
return, with nothing between them but stores of the call's own value.

```moxie
func count(n int32) (r int32) {
    if n <= 0 {
        return 0
    }
    return count(n - 1)   // a jump to the top, not a call
}
```

The prologue runs once, a block holding one PHI per parameter is the jump
target, and each tail site binds its arguments and jumps there. Nothing is
stored, so the argument-swap case (`return f(b, a)`) needs no temporaries.

What this buys and what it costs:

- **No frame per iteration.** The frame is pushed once and released at the
  terminating return, so a self-recursive function runs in constant stack
  regardless of depth. A million iterations is a million jumps.
- **Everything one iteration allocates stays until the function returns.**
  That is the same rule as everywhere else - the frame is the unit of
  reclamation - but a loop makes it easy to forget: `s = s | part` or a fresh
  `[]T` per iteration accumulates in the one frame instead of dying at each
  return. The authoring rule is the one from the concatenation section: build
  the result in a fresh slice with a known size, or do the per-iteration work
  in a free function so its garbage dies at its own return.
- **Only a self-call, and only in return position.** `return g(f(x))` is two
  calls; `return other(x)` from `f` is a plain call; a call whose result is
  used (added to, stored, compared) is a plain call. The rewrite never changes
  the meaning of a program that does not have the shape.

## Memory Management

Moxie has no garbage collector. Memory management is deterministic and
structural: every allocation belongs to an arena, and arenas are released in
bulk. There is no individual free, no mark/sweep, no reference counting.

### Domain Root

Each domain has a single `DomainRoot` structure, created once at domain init
via `mmap`. It contains:

- A **function arena stack** (`fnStack[512]*Arena`, `fnTop` counter) - the
  active arena is always `fnStack[fnTop]`.
- A **child domain stack** for tracking spawned children.
- An inline **root arena** at `fnStack[0]` that persists for the domain lifetime.

The root arena holds package-level zero-value `var` declarations and any
allocations made by the program's top-level functions (main, event loops).

### Arena Structure

Each arena is a bump-pointer allocator backed by one or more `mmap` regions.
The `Arena` struct is embedded at offset 0 of its primary mmap region - no
external allocation needed for metadata.

```
Arena layout:

    [Arena header | region 0 data ...............]
                   ^off                    ^cap

    If region 0 fills, a new region is mmap'd:
    regions[0]: [header | data...]
    regions[1]: [data................]
    regions[2]: [data....]
```

Each arena has a flat registry of chained regions (a slice, no linked list, up
to 128 regions).
When the active region fills, a chained region is mmap'd and appended: 64MB by
default, or twice the active region's capacity (capped at 64MB) for a sovereign
group arena, so a few-KB group does not reserve a whole 64MB region.
`alloc(size)` bumps the active region's offset and returns zeroed memory.

### Per-Function Arena Lifecycle

Every function that allocates gets its **own arena**, pushed onto the domain's
function arena stack. The compiler emits:

1. **Prologue**: `FnArenaPush(capacity)` - acquires an arena from the pool
   (or creates a new one via mmap) and pushes it onto `fnStack`.
2. **Body**: all allocations go into this function's private arena.
3. **Epilogue**: the named results and the receiver store-backs are encoded
   into the callee's frame, `FnArenaPopFree` releases the frame, and the caller
   decodes them into its own arena, rewriting every pointer. After the decode,
   nothing in the callee's arena is reachable.

```moxie
func buildPair(x, y int32) (result *Pair) {
    // compiler-emitted: FnArenaPush(65536)
    result = &Pair{X: x, Y: y}
    // compiler-emitted: encode result, FnArenaPopFree
    // caller: decode into its arena, pointers rewritten
    return
}
```

The encode/decode is the relocation. There is no mark-compact pass:
`RelocInit`, `RelocMark`, `RelocForward`, `RelocCompact` and `RelocFixupAll`
exist in `src/runtime/relocate.mx` as a description of the ownership model,
but neither compiler emits them and nothing calls them.

**The stable fast path.** A single result whose pointers are already stable is
returned as-is, with no encode and no decode. A pointer is stable when it is
not on the stack and it points into an arena that outlives the return: the
receiver's arena (sovereign group or read-only stable registration), a manual
phase arena, or the caller's own arena. A pointer into the callee's frame is
not stable and is copied. This is why a read-only method can return a view into
its receiver, and why a returned parameter aliases the caller's storage.

**Two results are two messages.** Each named result is encoded and decoded on
its own, so sharing *between* results is not preserved: a map and a pointer
that named one object in the callee name two copies in the caller. Sharing
*within* one result is preserved, because the codec registers a value before
walking it and a back-edge becomes a back-reference. A cycle inside one result
survives; identity across two results is not a thing the protocol promises.

### Arena Pool

A bounded freelist of reset arenas (capped by both count and bytes) eliminates
mmap/munmap syscalls for short-lived function arenas. `ArenaAcquire` checks the pool first;
`ArenaRelease` resets and returns the arena to the pool if there's room.

### Ownership Boundaries

Function boundaries are ownership boundaries. A function's allocations are
invisible outside that function. Data escapes only through return values and
receiver store-backs, which the return protocol carries. This means:

- No escape analysis needed
- No pointer tracking across call boundaries
- No use-after-free: a frame-owned result is copied, and a stable result points
  into an arena that outlives the return
- No dangling references into a called function's arena

Three boundaries exist where memory changes hands:

| Boundary | Mechanism | Direction |
|----------|-----------|-----------|
| Function return | encode results and store-backs, pop, decode; or stable as-is | Callee -> Caller |
| Spawn or channel | value copy, or the type's codec, into the receiver | Sender -> Receiver |
| Domain exit | munmap (bulk release) | Domain -> Kernel |

### Parameters

A **scalar parameter is a value copy**: `n = 5` on an `int32` parameter changes
the callee's copy only. A callee that must change a scalar caller variable takes
a pointer and writes through it.

A **slice or map parameter is a reference to the caller's header**, and text is a
slice, so `string` and `[]byte` parameters are references too. Everything the
callee does to it - `push`, `pop`, `resize`, a plain assignment - is visible to
the caller when it returns, with no `*[]T` at the call site:

	func add(s []int32) { push(s, 9) }   // the caller's length and capacity change

A slice that grows inside the callee is allocated in the **caller's** arena. The
header is the caller's, so the backing has to be too, or it would be released
when the callee returns; the caller compacts it like any other allocation it
owns. The rule is in the type, not inferred from a body, so two functions
satisfying one function type cannot disagree about the ABI - a function value, a
method value, a method expression and an interface method all pass the address.

Two exclusions, each decided by the type and not by the callee:

- **Variadic.** `xs ...T` has no caller variable to write back to: the call
  materialises the slice.
- **Generic functions.** A type parameter can be a slice (`S ~[]E`) and Go cannot
  convert `*S` to `*[]E`, so a generic function keeps value parameters and a
  `push` inside one is lost to the caller
  (`tests/features/push/generic_param`). This reaches further than it looks: a
  generic whose element is a text parameter cannot take a comparator, because
  `func([]byte, []byte) int32` is not the type any Moxie function of two text
  parameters has. `sort.Strings` therefore sorts through `slices.Sort` (lowered
  to the concrete runtime sort) and reads its own ordering loop.

The host boundary follows the same convention, and it is not optional:
`io.Writer.Write(p *[]byte)` is what a Moxie writer implements, so the shims that
provide `os`, `fmt` and the runtime take pointers to their slice parameters too.
A type whose method must match a Go interface keeps Go's signature and takes a
copy at that seam - `moxierun.readerAdapter.Read(p []byte)` is the example, and it
dereferences once inside.

One value cannot be a reference at all: one the emitter keeps as a Go `string`,
which is a `String()` or `Error()` result. It is copied into a `[]byte` at the
call, so a callee cannot write it back; the caller could not have written it
either.

The authoring rule this creates: an assignment to a slice parameter stores to the
caller's header, so a callee that wants a local view says so.

	mylist := resize(list, n + 1)   // a local header
	mylist[n] = maxNode()

`src/compress/flate/huffman_code.mx` resized its parameter instead, and the
caller's list then carried the sentinel node, which was a panic in `gzip`.

Two boundaries the rule does not remove. Lifetime is still the caller's: a callee
that stores a pointer to its own frame through a parameter hands the caller a
dangling pointer, because the frame is released at return and the return protocol
carries return values and receiver store-backs, not parameter targets. And a
package variable handed to a slice or map parameter is refused when the callee
writes that parameter, transitively: the check is whole-program, and it is silent
for a read.

Implemented in mxtogo and **not yet in stage4**, so the two disagree for a
program that relies on the rule. `tests/features/push/storeback` and
`push/closure` still assert the old copy rule for stage4 and the transpiler reads
`expect.mxtogo` beside them; `tests/mxtogo/cases/refparam` covers the rule
itself, including growth past capacity, function values, maps and literal
arguments.

Named return values are required (`func f() (n int32)`, never `func f() int32`),
and a named result is assignable like any local.

Package-scoped variables are immutable outside `init()`: every package variable
is thread-local, so a write after init would change one domain's copy while the
other domains keep the value they were born with.

### Between Domains

Each domain has its own arena tree. Domains are threads in one address space,
but there is no API that reaches another domain's memory: values crossing the
spawn boundary are copied (codec-relocated when they carry references) into the
child's arena, and a channel handle is the only shared capability. A domain's
arenas are released when its thread ends.

### Long-Running Event Loops

The per-function arena model means the outermost function of an infinite event
loop (`for { select { ... } }`) never returns and never frees its arena.
Allocations inside the loop body accumulate unless managed:

1. Factor allocation-heavy work into helper functions - their arena is
   released on return.
2. `delete(map, key)` when entries are done, and rotate maps that only grow.
3. Setting a slice to nil does **not** release its storage. There is no free:
   the bytes stay in the frame's arena until the frame returns, exactly like
   every other dead allocation. The fix is a helper function, not `s = nil`.
4. Monotonically growing maps and caches need rotation or bounded-size
   policies; the arena will not reclaim them.

```moxie
func eventLoop(ch chan Request) {
    for {
        select {
        case req := <-ch:
            handleRequest(req)  // allocations in own arena, freed on return
        }
    }
}
```

---

## spawn

```moxie
done := spawn(fn, arg1, arg2, ...)
```

`spawn` creates a new **domain** - an isolated execution context with its own
single-threaded event loop, TLS and arena tree. On native targets the domain is
a thread in the same process; on the WASM target it is a Web Worker.

`spawn` is a language builtin. No import is required. It must not appear inside
`init()` functions.

### Arguments

The first argument must be a **static function name** (not a variable, not a
closure). The target's single result must be named `closed` and typed
`chan struct{}`; the runtime binds the domain's breaker into it and the target
selects on it to observe shutdown.

```moxie
func worker(in chan Request, out chan Response) (closed chan struct{}) {
    for {
        select {
        case <-closed:
            return closed
        case req := <-in:
            out <- handle(req)
        }
    }
}

func main() {
    in := chan Request{}
    out := chan Response{}
    done := spawn(worker, in, out)
    _ = done
}
```

The compiler verifies at compile time:

- Argument count matches the function's parameter count exactly.
- Each argument type matches the corresponding parameter type exactly.
- The target has the spawn shape (one result, named `closed`, typed
  `chan struct{}`).
- The target does not capture closures.
- Every channel argument's ring can be sized from its declaration and the
  frame budget (`cap` tags).

### Spawn Boundary Rules

Value arguments are **copied and moved** at the call; channel arguments are
**shared handles** (both domains hold the same channel object). The parent may
not use a value after it has been passed to `spawn`: ownership has moved to the
child domain. The compiler rejects a later read or write with "variable used
after spawn". A constant, or a channel, is exempt.

The move is what makes the copy sound without tracking: the child owns the
value, and there is no second holder in the parent that could mutate it.

Every variable-length dimension of a value type declares its size in a `cap`
struct tag, one number per dimension, outermost first, counted in elements of
that dimension (bytes for `string`/`[]byte`). An unstated dimension is one page
(4096 bytes).

```moxie
type Request struct {
    ID   int64
    Tags []string `cap:"32,64"`   // 32 tags, 64 bytes each
    Body []byte   `cap:"65536"`   // 65536 bytes
}
```

A value that carries references is encoded by its codec: its own
`EncodeTo`/`DecodeFrom` when it defines them, the structural codec otherwise.
A pointer-free value moves as raw bytes. A channel, interface, function value or
type parameter in the frame path is a compile error: no count can bound it.

### Channel Completeness

Every channel created in a function must have both a sender and a listener
(receive or `select` case). Channels that escape the function are exempt.

```moxie
ch := chan int32{}
ch <- 42              // compile error: channel has no listener
```

### Channels at the Boundary

Channels passed to `spawn` are the same channel objects in the child; their
rings are already in shared memory. A channel is a mailbox with the depth its
declaration gives it: `chan T{}` is one slot, `chan T{:N}` is N. A send returns
once its frame is in the ring and parks on the ring's read index (a futex wake
on the receiver's advance) when the declared depth is outstanding. Close is a
flag on the ring; a dead peer is observed through the ring state and the
domain's breaker.

### Native Implementation

1. The channel object and its SPSC rings exist in the shared address space.
2. `pthread_create` starts the domain thread (64 MB stack) with a fresh
   `DomainRoot`/TLS and root arena.
3. The child marks the child-side ring halves for each channel argument, runs
   the target directly, and closes its breaker when it returns.
4. The parent registers the channel handles and returns the lifecycle channel.
5. A dead peer is detected through the breaker and the ring liveness bits; there
   is no `waitpid` and no socketpair.

### WASM Implementation

1. A new Worker is created; the domain gets its own event loop.
2. Values are copied across the worker boundary through the host shims;
   channels are the host's message ports.
3. Channel close and worker death are signalled through the same breaker.

---

## Execution Model

### Program Startup

1. All packages are initialized in dependency order. For each package, the
   zero-valued bindings establish static storage, the initialized bindings are
   evaluated, then `init()` (if present) runs.
2. `main()` in the `main` package is called. This is where event dispatch
   begins - `select` and `spawn` are available from this point forward.

### Domains

A Moxie program is a tree of **domains**. Each domain is a thread in one
process (native) or Worker (WASM) running a single event loop.

```
+-------------------------------------+
|              Program                |
|  +----------+     +----------+     |
|  | Domain 0  |----| Domain 1  |     |
|  | (parent)  |ring| (child)   |     |
|  |           |    |           |     |
|  |  select   |pair|  select   |     |
|  |  +- ch1   |    |  +- ch3   |     |
|  |  +- ch2   |    |  +- timer |     |
|  |  +- I/O   |    |           |     |
|  +-----------+    +-----------+     |
|  single thread    single thread     |
+-------------------------------------+
```

### Concurrency Within a Domain

Execution flow within a domain is controlled by three constructs:

| Construct | Behavior |
|-----------|----------|
| Send to `chan T{}` | Queued in the one-slot mailbox; a second send parks until the receiver takes the first. |
| Send to `chan T{:N}` | Queued while fewer than N are outstanding; the sender parks beyond that. |
| `select` | Event handler - blocks until a channel message, I/O event, or timer fires. |

Because there is exactly one thread per domain, there are no data races.
Mutexes are no-ops. Atomics are plain loads and stores.

### Concurrency Between Domains

`spawn` creates child domains. Communication happens through channel handles
whose rings are in shared memory; values are copied (codec-relocated when they
carry references) into the receiver's arena, and there is no API that lets one
domain address another's memory.

The answer to "when does domain A see domain B's write?" is: when B sends the
value on a channel and A receives it - not through shared addressable state.

### I/O Model

On Linux the readiness backend is `epoll` (`src/runtime/poll.mx`). The domain
waits in the event loop rather than blocking inside an operation, and readiness
is delivered to the loop as a `select` arm.

There is no `kqueue` implementation. The darwin targets are configured in the
toolchain, but they have no readiness backend in `src/runtime`: `poll.mx` is
`//:build !moxie.wasm` and calls the epoll libc wrappers, which do not exist on
darwin. A darwin build therefore does not provide the I/O model described here;
treat darwin as a compile target without a netpoller until a kqueue backend
exists.

---

## Runtime

The runtime provides:

- **One thread per domain.** There is no scheduler, no run queue, no task
  switching and no preemption. `spawn` creates the thread; `select` is the
  only place a domain waits.
- **Channels.** A pair of shared SPSC ring buffers, one per direction, with a
  declared message depth. A send copies its frame into the ring and parks on
  the ring's read index (a futex, with bounded rechecks) only when the declared
  depth is outstanding; the receiver's advance is the wake. Close is a flag on
  the ring.
- **Select.** Non-blocking probes over the arms in source order, so the first
  ready arm wins; there is no random tie-break.
- **I/O polling.** The epoll netpoller on Linux; the domain waits in
  `epoll_wait` as part of its event loop.
- **Arena memory.** The per-function arena stack and the codec return protocol
  described above. There is no GC and no `free`.
- **Termination.** The signal handler only raises a flag. Every wait point
  polls it and closes `shutdown` in normal context, so a select arm on
  `shutdown` fires like an arm on any closed channel.

---

## Targets

| Target | Output | Libc |
|--------|--------|------|
| linux/amd64 | Static ELF | musl |
| linux/arm64 | Static ELF | musl |
| darwin/amd64 | Mach-O | libSystem |
| darwin/arm64 | Mach-O | libSystem |
| js/wasm | WASM + JS runtime | - |

Linux binaries are fully statically linked and have no dynamic library
dependency at runtime. The darwin targets link libSystem. The darwin rows are
compile targets only for now: there is no kqueue netpoller, so the I/O model in
this document is a Linux property.

The WASM target outputs ES modules with a runtime library. Browser APIs (DOM,
WebSocket, IndexedDB, Service Workers) are accessible via bridge packages in
`jsruntime/`.

### JS Bridge Packages

| Bridge | Purpose |
|--------|---------|
| `dom` | Element creation, tree manipulation, events |
| `ws` | WebSocket dial/send/close |
| `sw` | Service Worker lifecycle, fetch/cache, SSE |
| `localstorage` | localStorage operations |
| `idb` | IndexedDB transactions |
| `crypto` | secp256k1 (schnorr / BIP340) via WASM |
| `subtle` | SubtleCrypto bridge |

### JS Runtime Shims

Helper modules in `jsruntime/` used as WASM host shims. Not importable from
Moxie source; wired into WASM bridge code:

| Shim | Purpose |
|------|---------|
| `aead.mjs` | XChaCha20-Poly1305 |
| `p256.mjs` | NIST P-256 ECDH / ECDSA |
| `ed25519.mjs` | Ed25519 signatures |
| `x25519.mjs` | X25519 ECDH |
| `poly1305.mjs` | Poly1305 MAC |

### Stdlib Crypto

Pure Moxie implementations that compile on both native and WASM:

| Package | Purpose |
|---------|---------|
| `crypto/ec/secp256k1` | Bitcoin curve operations |
| `crypto/ec/schnorr` | BIP340 Schnorr signatures |
| `crypto/ec/bech32` | Bech32 / Bech32m address encoding |
| `crypto/ec/ecdsa` | secp256k1 ECDSA |
| `crypto/ec/chainhash` | Double-SHA-256 helpers |
| `encoding/base58` | base58 / base58check encoding |

---

## External Dependencies

A package that is present is compiled from its source; the build does not
require the network for it. A repository that is **absent** and not pinned is
cloned from `https://<repo>` into `MOXIEPATH` on demand, and a failed clone
stops the build with the URL and the reason. A repository pinned in `MANIFEST`
is materialised under `$MOXIEPATH/.refs/<repo>/<ref>` and read at that commit,
so the build never mutates the checkout being edited.
### MANIFEST

A flat pin list in the build root. No module graph, no version solving, no
checksums.

```
# MANIFEST - repository refs this build pins. Run `moxie get`
repo git.smesh.lol/morly

require (
	git.smesh.lol/nostr main
	git.smesh.lol/actor v1.2.0
)
require git.example.com/somepkg stable
```

- `require <path> <ref>` on one line, or a `require (` ... `)` block with a bare
  `<path> <ref>` per line. The path is the canonical repository import path -
  `git.smesh.lol/morly`, the same string an import uses - and the ref is a branch,
  tag or commit, which may be omitted to pin whatever is checked out.
- `repo <path>` is mandatory for a build root that is not the toolchain itself,
  and it names this tree's own repository root. A package under it is an
  internal reference to a package in this filesystem, resolved in the tree being
  built, never fetched: without it an absolute self-import has to resolve through
  `$MOXIEPATH` like any other repository.
- A repository is fetched from the `origin` URL its checkout under `$MOXIEPATH`
  already carries, and from `https://<path>` when there is no checkout yet. An
  explicit `moxie get -remote <url>` wins over both.
- `//` and `#` start comments; blank lines are ignored; any other line is ignored
  rather than rejected.
- A pinned repository is materialised at `$MOXIEPATH/.refs/<repo>/<ref>`, and a
  pin whose worktree is missing is an error, not a fall back to the checkout.


`.mxh` protocol headers in the install cache describe installed packages and
are used for type-checking and the stable-API check; they are not a fetch path.

Dependencies are installed separately:

```sh
moxie get git.example.com/somepkg      # fetch the repository and pin it in MANIFEST
moxie install git.example.com/somepkg  # fetch, compile and cache the package + .mxh
```

### Protocol Headers (.mxh)

A `.mxh` file describes a package's codec types - types that implement
`moxie.Codec`, their wire layout, and method signatures. No implementation, no
unexported types.

Format:

```
// mxh v1 <fnv1a-hex-hash>
// wire: uint32-length-prefixed EncodeTo/DecodeFrom at cross-binary spawn boundaries
type Int32 int32
func (*Int32) EncodeTo(w io.Writer) (err error)
func (*Int32) DecodeFrom(r io.Reader) (err error)
```

The hash changes when any type layout changes. It is how an installed package is
checked for staleness against the source it was built from; `moxie install`
again when it does not match.

### There Is No Cross-Binary spawn

`spawn` starts a thread in the current process. It does not exec a cached
binary, open a socket to one, or exchange a protocol hash at spawn time. A
package installed from the cache is a package like any other once it is linked;
its `spawn` targets are local threads.

The `.mxh` file is a type description and an API-stability witness, not a
binary handoff format.

---

## Runtime Guarantees

1. **Single-threaded per domain.** No preemption.
2. **No data races.** Single-threaded execution makes races structurally
   impossible.
3. **Domain isolation is the contract.** Threads share one address space, but no
   API reaches another domain's memory; values cross only as copies (or
   codec-relocated frames) and a channel handle is the only shared capability.
4. **Deterministic execution.** Given the same inputs, execution follows one
   path.
5. **Static binaries.** No dynamic dependencies. Ship one file.

---

## WASM-Specific Notes

### WASM String Pragma

In the WASM target, the compiler preserves the source spelling of `string` vs
`[]byte` as a representation pragma. `string` tells the code generator to use a
native JS string at the WASM/JS boundary. `[]byte` tells it to use a byte-array
object.

A `[]byte` field receiving text at the WASM boundary will corrupt multi-byte
UTF-8 sequences (CJK, emoji) silently, because the JS runtime treats it as a
raw byte buffer rather than encoded text.

**Declare all text-holding struct fields as `string` when targeting WASM.**

This is not a type distinction - `string` and `[]byte` remain the same type
and are mutually assignable. The spelling is a hint to the code generator only.

---

## Quick Reference

| Feature | Moxie |
|---------|-------|
| File extension | `.mx` |
| Module file | none; MOXIEROOT/MOXIEPATH layout, `vendor/`, install cache; pins in `MANIFEST` |
| Build constraint | `//:build expr`; `//go:build` is tolerated but not canonical |
| Text type | `string = []byte`, mutable, `string` is a WASM representation pragma |
| Text concatenation | `\|` operator |
| Integer sizes | Explicit widths only; `int`/`uint` are undefined |
| Generics | Type parameters on types and functions, `~` terms, unions, `comparable` |
| Concurrency | Channels + `select` within a domain, `spawn` for new domains |
| Channel pairs | `edge[In, Out]{depth}`, affine, with `Send`/`Recv`; `Sender[T]`, `Receiver[T]` |
| Domain isolation | `spawn(fn, args...)` creates a thread with its own TLS/arena tree; channel handles are the only shared capability |
| Serialization | a value's own codec or the structural codec; pointer-free values move as bytes |
| Memory model | Per-function arena stack; results encoded, frame popped, caller decodes; stable results as-is; bulk release at domain exit |
| Domain memory | One address space, no addressable cross-domain state; channel rings are shared |
| Slice equality | `==` for any comparable element type |
| Slice literals | `[]T{:n}`, `[]T{:n:c}` |
| Channel literals | `chan T{}` (one slot), `chan T{:N}` (N outstanding messages), `chan T{N, bytes}` (declared frame budget) |
| Named slice/map types | Legal; they carry methods |
| Value receivers | Struct value receiver is a compile error; a value receiver on a named slice or map is a reference receiver |
| Unnamed return values | Compile error; all returns must be named |
| `any` / `interface{}` | Compile error; interfaces must have methods |
| Scope shadowing | Compile error; no redeclaration of visible names |
| Package scope | Bare bindings `Name Type`, `Name = Expr`, `Name Type = Expr`; no `var`, no `const` |
| `enum ( ... )` | Positional constant block; must contain `iota`; no text |
| `init()` | Every package including main, max one, no `select` or `spawn` |
| Targets | linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, js/wasm; darwin has no netpoller |
