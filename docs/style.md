# Moxie Formatting and Style Specification

This document specifies the canonical formatting for `.mx` source files.
Status: specification. There is no `moxiefmt` tool in the tree yet - these rules
are applied by hand and checked in review, so treat this as the target shape
rather than as a mechanical gate.

---

## 1. The 80-Column Single-Line Rule

If the content within a `{ }` block fits under 80 characters wide with `; `
separating statements, the single-line form is canonical.

This rule applies universally to all brace-delimited constructs:

- `if`, `for`, `select`, `switch`
- `struct`, `interface`
- `[]` (slice/array literals), `map[]` (map literals)
- `func` bodies

Single-line:

    if err != nil { return err }
    struct{ x int32; y int32 }
    for i := int32(0); i < n; i++ { sum += i }
    func name() { return 1 }

Multi-line (exceeds 80 chars, or author preference for clarity):

    struct{
        name string
        addr string
        port int32
    }

---

## 2. Indentation

Tabs, not spaces. One tab per nesting level. Tab width = 4 spaces. No mixed
indentation.

---

## 3. Multi-Line Break Rules

When a block exceeds the 80-column threshold:

- Opening `{` stays on the same line as the preamble
- Each statement gets its own line, indented one level
- Closing `}` on its own line, aligned with the preamble

---

## 4. Semicolons

Explicit semicolons separate statements on a single line. In multi-line form,
newlines replace semicolons - no trailing semicolons at line ends.

---

## 5. Spacing

- No space before `{` when it attaches to a type keyword or type name:
  `struct{`, `interface{`, `TypeName{`, `map[K]V{`, `[]T{`
- Space before `{` in control flow where `{` follows an expression:
  `if err != nil {`, `for i < n {`
- Space before `{` when it follows `)`:
  `func name() {`, `if f() {`
- Single space after `;` in single-line blocks
- Single space around binary operators
- No space between function name and `(`
- No space inside `()` or `[]`

Note (language constraint, not purely formatting): all return values must be
named. Return signatures take the form `(name type, name type)` with no spaces
between the parens and the list. This applies universally: top-level functions,
methods, and method fields within struct/interface definitions.

---

## 6. Blank Lines

- One blank line between top-level declarations, except a run of package-scope
  bindings: those stay contiguous unless the source separates them with a blank
  line, so a table of constants reads as a table and hand grouping survives
- No blank line after opening `{` or before closing `}`
- Optional single blank line within a function body to separate logical sections

---

## 7. Imports, Requires, Replace

Always multi-line with `()` wrapping, one statement per line. The single-line
form is not valid.

    import(
        "fmt"
        "os"
    )

    requires(
        example.com/pkg v1.2.3
    )

    replace(
        example.com/pkg => ../local/pkg
    )

---

## 8. Vertical Alignment

Contiguous items within `struct{`, `interface{`, and function bodies are
vertically aligned by column. A double blank line (two consecutive newlines with
no content) breaks an alignment group - items after the break start a new
independent alignment.

    struct{
        name    string
        address string
        port    int32


        x int32
        y int32
    }

Trailing `//` comments after statements are also vertically aligned within a
contiguous block. A single blank line continues the block; a double blank line
resets alignment.

Imports are sorted by their path, never by the alias: a blank line still
separates the standard library from the module's own packages, and the sort runs
within each such group. A comment written against an import travels with it.

A paragraph in a comment is a run of lines that each carry exactly one space
after the `//` and then a non-space character. The formatter joins those lines
and rewraps them to the margin. A line carrying a second space after the `//`
is laid out deliberately - a code sample, a table, an aligned list - and is
printed exactly as it stands; it also ends the paragraph above it, so prose
cannot swallow the first line of the block. A bare `//` separates paragraphs.

    x := compute()     // first pass
    y := transform(x)  // second pass
    z := finalize(y)   // done

    a := other()  // new alignment group
    b := more()   // independent of above

---

## 9. Line Width

80 columns is the hard threshold for the single-line rule, and the rule covers
every brace construct: an if or for body, a func body, a struct, an interface, a
struct/map/slice literal, and a switch or select case body. A struct or interface
whose fields or methods fit prints as `type point struct{ x int32; y int32 }`, one
line; a literal whose elements fit prints on one line, otherwise one element per
line with a trailing comma; a case whose body fits prints as `case 1: out = 1`.
A comment anywhere in a construct keeps it multi-line, because a comment has to
sit on a line of its own or after the statement it describes. An inline body may
not itself wrap - a nested statement that needs more than one line means the
outer one does too.

The other half of the rule is what happens when the head does not fit. The block's
`{` must stay inside the margin, so a head that would push it past it unfolds:

    if elementCount > 0 &&
        elementCount < limit &&
        n > 0 { ... }

    for i := int32(0);
        i < int32(len(list)) && list[i] < limit;
        i++ { ... }

    func longName(
        first int32,
        second int32,
    ) (
        n int32,
    ) { ... }

One clause per indented line for `;` separated for clauses and for `&&` / `||`
operands, and one item per indented line with its trailing comma for parameter and
result lists. Lines in multi-line
form should also target 80 columns but this is not enforced mechanically - the
formatter only uses 80 as the single-line/multi-line decision boundary.

---

## 10. Return Value Normalization

The formatter automatically wraps return values in `()` with named parameters.
Even a single return value is wrapped: `func f() (err error)` not
`func f() error`. This is a language constraint the compiler enforces
mechanically.
