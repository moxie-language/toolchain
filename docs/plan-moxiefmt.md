# Plan: moxiefmt, the formatter

Status: active. Owner: tooling. Spec: [style.md](style.md). Rule for agents:
[../AGENTS.md](../AGENTS.md).

## The goal

One tool, `moxiefmt`, that reprints a Moxie file from its syntax tree in the
shape `docs/style.md` describes, comments included: a brace block whose content
fits in 80 columns becomes one line (`if err != nil { return err }`), everything
else breaks and indents by the rules, comment text is reflowed to 80 columns, and
trailing comments stay attached to their statement. It is deterministic and
idempotent, and it never changes the token stream - only layout.

Wired into the IntelliJ plugin so Reformat Code runs it over the active file, and
required by `AGENTS.md` for every Moxie file an agent writes or generates.

## What blocks the AST route today

`pkg/syntax` (the compiler's front end, and its Go mirror `legacy/syntax`) does
not keep comments in the tree:

- `syntax.Comment` exists in `nodes.go`/`nodes.mx` and nothing constructs one;
  a grep for `*Comment` outside its own definition finds no user.
- The scanner can report comments (`comments` mode bit) but the report goes to
  `Scanner.comment`, which is `ErrorAtf`: the text becomes a diagnostic, not a
  node.
- `legacy/syntax/adapter.go` puts only pragmas into `ast.File.Comments`, so
  `go/printer` on the converted tree silently deletes every ordinary comment.

Printing the AST is therefore impossible until the front end carries the
comments, and that is the first phase. It is a small change in code volume and a
careful one in effect: both front ends, one commit, verified before anything is
printed.

## Phase 1: the front end carries comments

Both front ends, in the same change (`CLAUDE.md`, wood law):

1. **Scanner keeps the text and the position.** Add a comment sink to the
   scanner: `commentHandler(pos, text)` called where `Scanner.comment` is called
   today. When no handler is installed the old diagnostic behaviour stays, so
   nothing that exists today changes.
2. **Parser collects into the file.** `File.Comments []*CommentGroup` (or a flat
   `[]*Comment` with a line-group flag - decide by what the printer needs: a
   group is what a doc block is, a flat list is what interleaving needs; keep
   both: flat list plus a `Group` link). Attach by position, not by heuristic:
   the printer interpolates comments by offset, so attachment only has to record
   `Kind` (above/below/left/right) and text.
3. **Adapter emits all of them.** `legacy/syntax/adapter.go` appends every
   comment to `ast.File.Comments`, with positions, so anything that reads the Go
   AST sees them.
4. **Verify before printing anything:** a test that parses a file with comments
   in every position (doc block, trailing, inside a body, after a closing brace,
   in an import block, a `//:` directive) and asserts the count, the text and the
   order. The compiler must still build the same binaries: comments are inert.

Directives stay distinct: a `//:` line is a pragma today and the pragma path must
keep working. The comment record carries a flag rather than the printer
re-deriving it.

## Status: phases 1-2 landed, and the wall they hit

Phase 1 (comment retention) is done and verified in both front ends.

`cmd/moxiefmt` exists: a Moxie AST printer on `pkg/syntax`, built through
`mxtogo emit` + `go build`, with `-w`, `-l` and `-d`. It produces the canonical
shape on the sample:

    if b { return push(dst, "true"...) }

and is idempotent, and refuses to print a node kind it does not know instead of
writing a partial rewrite.

**The wall, and it is down.** The printer could not parse real files, and the
reason was not the printer:

    moxiefmt: parse pkg/token/pos.mx: 116:16: syntax error: unexpected :,
              expected expression

Line 116 is `buf := []byte{:0:10}`. The surface syntax is not the parser's:
`pkg/mxsrc/rewrite.mx` (compiler) and `legacy/mxtext/rewrite.go` (transpiler)
rewrite `[]T{:len:cap}`, `enum (` and the rest into parseable text *before* the
parser runs. So `pkg/syntax` never sees the language the programmer writes, and
a printer working from its AST can only emit the rewritten form.

Two ways out, and the choice is architectural:

1. **Teach the parser the surface syntax** (recommended). `[]T{:n}` becomes a real
   node (`CompositeLit` with a size, or a `SliceAlloc` expression), `enum` is
   already flagged on the ConstDecl, and codegen consumes the node instead of
   relying on the text rewrite. The rewrite layer then exists only for the
   legacy Go front end, and eventually not at all. This is the same shape as the
   `Enum` flag: the parser records what only it can see, and nothing downstream
   re-derives it from text.
2. **Invert the rewrite at print time.** Parse the rewritten text, and have the
   printer guess which construct became which form. Every guess is a way to
   print a file that means something else, and the rewrite is lossy by design
   (`{:0:10}` and `{0, 10}` need distinguish-and-report, not guess).

Option 1 is the only one whose output can be trusted, and it removes a
duplicated front end at the same time.

**Done, 2026-12-24.** `pkg/syntax` now parses the surface forms itself:

| form | parser action |
|---|---|
| `T{:len}` | `CompositeLit` marked `Alloc`, lowered to `__slicealloc(T, len)` where the type is known |
| `T{:len:cap}` | same, with the cap as the third argument |
| `chan T{}` | depth 1 |
| `chan T{N}` | depth N |
| `chan T{:depth}` / `chan T{:depth:bytes}` | depth, and the per-element budget |

The flag stays on the `CallExpr` (`Alloc`), so the printer writes the source
form back rather than the call. Codegen needed no change at all: it still sees
`__slicealloc(...)`, exactly as the text rewrite produced it. `ExprChanType` was
missing from the composite-literal type list in the operand loop, which is why
`chan T{}` never parsed.

Coverage after the change, measured over `pkg/**` and `src/*/` (444 files):

    443 formatted, 1 refused

The one refusal is `src/net/ip.mx`. It is not the construct: `copyIP` (the
function at line 579, `y := IP{:len(x)}`) parses in isolation, and the file
fails only with everything before it present, so a parser field is not being
restored somewhere - `Xnest`, `Fnest`, `enumDepth` or the comment cursor. The
next step is to assert those fields at every function boundary and see which one
carries over.

One real source bug fell out of this: `src/slices/slices.mx:560` read
`S{:int32(lo})` - a `}` where a `)` belonged - and the text rewrite was silently
repairing it, so the file compiled only because the typo was rewritten away.
Fixed. That is the argument for the parser owning the syntax in one line: a
preprocessing pass that rewrites text can also repair text, and nothing reports
it. The compiler's path is
unchanged because `pkg/mxsrc` still rewrites before parsing; deleting that pass
is now a separate, mechanical step (parse without the rewrite, compare the AST).

## Defect fixed: a statement printed before its block's brace

`moxiefmt` printed any block whose body was not inlinable with the body before
the opening brace, twice. Root cause was not the printer logic and not the
transpiler: an earlier edit to the assignment printing replaced the body of
`canInline`'s `case syntax.StmtAssign` instead of `stmtInline`'s, because both
functions begin that case with the same two lines and the edit matched the first
occurrence. `canInline` therefore printed the assignment it was asked to judge,
and the caller's brace followed it. The emitted Go showed it plainly - the
`canInline` function contained the whole compound-assignment printer.

Both functions were rewritten from scratch rather than patched: `canInline` is a
pure predicate again, `stmtInline` dispatches to a new `assignStmt`, and the
assignment spelling rules live in one place. The block rules are now:

    if n < 4 { n = 4 }
    if n > 8 { n++ }
    if n == 0 { println(n) }

The lesson worth keeping: an edit anchored on a text fragment rather than a
function boundary is how this happened, and the trace that found it was "the
bytes appear between two adjacent statements, so no code I wrote can have written
them" - which was true, and pointed at a second copy of the code.

## Open defect: crash on a large file

`src/unicode/tables.mx` (80 KB) kills the tool:

    fatal error: found bad pointer in Go heap (incorrect use of unsafe or cgo?)
    main.(*printer).field(...) print.go
    main.(*printer).fields(...)
    main.(*printer).funcTypeTail(...)

A pointer in the AST slice being iterated holds string bytes (`0x616e6f6974706972`
is "ription"), so the field slice itself is garbage by the time it is walked.
Sizes: 2 KB, 14 KB and 28 KB files format fine; 80 KB does not. That points at
arena growth or at the parser handing back state that outlived its region, which
makes it a transpiler question, not a printer one.

## Phase 2: the printer

`cmd/moxiefmt`, in Moxie, on the compiler's own tree. Not Go: the printer must
agree with the parser the compiler uses, and a second Go printer would drift from
`pkg/syntax` exactly as the copies in the app repos did.

Shape:

- `printer` walks `*File` and writes into a `bytes.Buffer`, tracking the current
  indent and column. Every node kind has one `print<Node>` function; an unknown
  node kind is a hard error (`moxiefmt: unsupported node <kind> at <pos>`), never
  a partial rewrite.
- **Comments interpolate by offset.** Before printing a node, flush every comment
  whose start is before the node's start; at the end of a line, take the comment
  whose start is on that line as a trailing comment if it fits.
- **The 80-column rule is a measurement, not a guess.** A block is printed
  single-line by rendering it into a side buffer with `; ` separators; if the
  result plus the current indent is at most 80 columns and the block holds no
  comment and no nested block, it is emitted inline. Otherwise it is emitted
  across lines with one indent level. This is the same code path for `if`, `for`,
  `switch` bodies, struct/interface field lists and composite literals, which is
  what §1 says.
- **Vertical alignment (§8)** is computed per contiguous run: a run ends at a
  double blank line, a blank line, or a non-aligned node. Trailing comments align
  in the same run.
- **Comment reflow** wraps the text to the remaining width. A `//` comment is
  re-filled into lines that keep the original indent and a `// ` prefix; a block
  comment is left alone unless it is a simple `/* text */`, because reflowing
  arbitrary block comments is guesswork. A directive line (`//:name args`) is
  never reflowed - it is code, not prose.
- **Spacing (§5)** lives in one place: a function that decides the spaces around
  a token given its neighbours, so `struct{`, `if x {`, `f()` and `a + b` are
  rules rather than literals sprinkled through the printer.

Return normalisation (§10) is a compiler invariant already; the printer asserts
it and reports a file that violates it rather than inventing names.

## Phase 3: verification

Order matters - each step is cheaper than the one after it and catches a
different class of damage:

1. **Token equality.** Scan before and after; the token stream (kind and text,
   whitespace excluded) must be identical. A formatter that changes a token is a
   bug, and this catches it without a compiler.
2. **Parse equality.** Parse before and after; the AST must be structurally
   identical (same kinds, same names, same order). Catches layout changes that
   move code between nodes.
3. **Idempotence.** Format twice; the second run must produce zero diffs. Any
   drift is a rule applied inconsistently.
4. **Whole-tree run.** `moxiefmt -l src/ pkg/` and then a build of the compiler
   and the test suites, so a formatting bug that survives token equality shows up
   as a compile error or a test failure rather than as a silent change.
5. **Per-rule fixtures.** `tests/mxtogo/fmt/` with input/expected pairs for the
   single-line rule, the multi-line break, alignment runs, comment reflow,
   directives, and the pathological cases (a block exactly 80 wide, a block 81
   wide, a comment that cannot fit, a single-line block that contains a comment).

## Phase 4: the IntelliJ side

- `MoxieSettings` gains `moxiefmtPath`, resolved the way the other tools are
  (`~/.local/bin`, `/usr/local/bin`, then PATH).
- A `PostFormatProcessor` is the hook that makes Reformat Code (Ctrl+Alt+L) run
  the tool: it takes the reformatted text range, writes the file to a temp copy,
  runs `moxiefmt`, and replaces the range with the result. It must be a no-op
  when the tool is missing, and it must not run on unsaved non-`.mx` files.
- An explicit `AnAction` ("Reformat Moxie File") bound to the same shortcut for
  the case where the platform's reformat path decides there is nothing to
  reformat (there is no `FormattingModelBuilder` for Moxie, so the platform has
  no opinion until the processor runs).
- The plugin's own README documents both, and the settings page documents that an
  empty formatter path disables the feature rather than silently doing nothing.

## Order of work

1. Phase 1 in `legacy/syntax` with a Go test, since that is where the change is
   fastest to prove; then the same change in `pkg/syntax`.
2. Phase 2 printer, node kind by node kind, growing the supported set until it
   can print `pkg/token/tokens.mx` and `pkg/syntax/nodes.mx` byte-identically
   under `-l`.
3. Phase 3 checks as a harness (`tests/mxtogo/fmt.sh`), wired into the sweep so a
   formatter regression is a build failure.
4. Phase 4, which is small once the binary exists.
5. `moxiefmt -w` over the tree as its own commit, with the token-equality check
   run first, so the diff is layout only and reviewable as such.

## What this does not do

- It does not reformat to a different meaning: no renaming, no reordering, no
  removing empty lines beyond the rules, no touching string contents.
- It does not format fragments or ranges at first; whole file only. Range
  formatting needs the printer to start mid-line, and that is a later feature.
- It does not replace `docs/style.md`; the spec is the source of rules and the
  printer is its only implementation.

## Round 1 results: what the printer does today

Measured, not claimed.

- **Coverage.** 444 of 444 `.mx` files under `pkg/*/` and `src/*/` format: no
  crash, no refusal. Two real typos in the tree were found by the strict parser
  and fixed in place, both of the shape the old text rewrite silently repaired:
  `src/slices/slices.mx:560` (`S{:int32(lo})`) and `src/net/ip.mx:580`
  (`IP{:len(x})`).
- **Meaning preserved.** `tests/mxtogo/fmt.sh` formats a package, emits both
  versions and compares the generated Go with whitespace removed and a trailing
  comma before a closing bracket dropped. Six packages pass: `pkg/token`,
  `src/bytes`, `src/io`, `src/fmt`, `src/unicode`, `src/net`. A collapsed block
  changes the emitter's layout (a literal written across lines gets a trailing
  comma, a collapsed one does not), which is why the comparison is token-level.
- **Idempotence: 435 of 444.** Nine files still format differently on the second
  pass, all of them in the same family: a comment sits between a block's opening
  brace and its first statement, and the printer's comment position and the
  statement position disagree by one line, so pass one keeps the block
  multi-line and pass two collapses it with the comment left outside. The nine:
  `pkg/syntax/parse_decl.mx`, `src/fmt/print.mx`, `src/runtime/algorithm.mx`,
  `src/runtime/chan.mx`, `src/runtime/print.mx`, `src/runtime/spawn.mx`,
  `src/strconv/ftoa.mx`, `src/strconv/ftoaryu.mx`, `src/time/format_rfc3339.mx`.
  A tree-wide `moxiefmt -w` waits for this, because a formatter that is not a
  fixed point cannot be run on a tree once.

### The one-line offset, located

`Scanner.comment` reports the position where the comment *ends*: `lineComment`
calls `skipLine` first and then `comment`, and `ErrorAtf(0, text)` uses the
current column, which is the last column of the comment. Statements use the
position of their first token. Compensating by subtracting `len(text)` from the
column made 228 files non-idempotent instead of 9, so the column is also used by
the `//line` pragma path (`col+2`) and by the alignment logic; the change has to
be made in the scanner's position tracking, not in the parser's `scanError`.

### Runtime defect found while chasing the 80 KB crash

`src/unicode/tables.mx` (80877 bytes) crashed the formatter with "found bad
pointer in Go heap" until the Go collector was disabled. Two independent causes,
both in the emitted runtime:

1. Arena regions are Go byte slices. Every pointer a Moxie value holds inside a
   region is invisible to the collector, so an object reachable only from arena
   memory looks unreachable and is freed under the program.
2. `moxierun.Push` allocated its backing array with `make`, so a slice header
   stored in arena memory pointed at an array the collector could not reach
   either.

Disabling the collector in the emitted runtime (`legacy/mxtogo/runtime/runtime.go`,
`debug.SetGCPercent(-1)` in `init`) fixes both, and matches the language: Moxie
has no collector, so emulating one can only collect storage the program still
holds. The `Push`-allocates-from-the-arena variant was tried and reverted: it
puts the backing array in the current *frame* arena, which is released at that
function's return, and every program that returns a struct holding a pushed slice
then read freed memory (measured: `moxiefmt` lost its argument list and printed
its usage message).

The collector change is host-only: it lives in `legacy/mxtogo/runtime/gc_host.go`
with `//go:build !tinygo`, because TinyGo's collector is conservative over the
heap and does not free arena-backed storage, and linking `runtime/debug` pushed
TinyGo's linker past the 1 GB build box (21 of 87 native cases failed with the
link killed). Measured after the split: host corpus 92 pass / 0 fail,
`src/unicode/tables.mx` (80877 bytes) formats to 2563 lines with the collector
off, native cases build and run again.

## Round 2: comments carry the positions they need

The nine non-idempotent files were a position bug, and the position bug was upstream
of the printer.

- **The scanner reported a comment where it stopped reading, not where the comment
  starts.** `ErrorAtf` passed the raw 0-based counters while token positions come
  from `Source.pos()`, which is 1-based; `scanError` then positioned the comment at
  the *end* of it. Every comment was therefore one line and its length of columns
  early, and a directive's `ast.Comment.End()` landed on the declaration's own line,
  which is what made a `//go:embed` move below the `var` it belongs to.
  Fixed by `commentStart` in both parsers: the position is the comment's first byte,
  and the pragma handler gets that position instead of `col+2`.
- **`BlockStmt` carries `HasComment`.** A printer cannot decide "is there a comment
  inside these braces" from positions without depending on where the scanner stopped
  inside a comment. The parser counts comments between the braces; the printer reads
  the flag.
- **Trailing comments stay on their line.** A comment that starts on the same source
  line as the code it follows is printed at the end of that line (both `//` and
  one-line `/* */`), in statements, specs, single declarations and case clauses.
  Moving it below attaches it to the next statement.
- **Prose paragraphs are reflowed, directives and examples are not.** Consecutive
  `//` lines are joined and refilled to the margin. A bare `//` ends a paragraph, a
  line ending in `.`, `:` or `?` ends a paragraph, a tab anywhere in the line means
  an indented example and is printed verbatim, and a `//`-comment whose third
  character is not a space or tab is a directive (`//:`, `//export`, `//go:build`,
  `//line`) and is printed verbatim. Without the last rule `//export fork` came back
  as `// export fork` and the host boundary file stopped being generated.
- **Blank lines are normalised once, on the finished text**: at most one in a row,
  none directly after `{` or `(`, none directly before `}` or `)`. Two parts of the
  printer independently deciding that a separator is wanted is how a file gained a
  blank line on every pass.
- **Case clauses sit at the switch's indent**, which is Go's layout and this tree's;
  they were being indented twice.
- **Interface methods print as signatures** (`Replace(s []byte) []byte`), not as
  fields holding a func type.
- **`for init; cond; {` keeps its second semicolon** when there is no post statement.

Measured after these changes:

- 444 of 444 files format, and **444 of 444 are idempotent**.
- `tests/mxtogo/fmt.sh` over every package under `pkg/`, `src/` and `cmd/`: 0
  failures. A package that cannot be emitted on its own (`src/net`, `src/builtin`,
  `src/runtime`) is reported as skipped, not passed.
- Host corpus 92 pass / 0 fail; native 87 pass / 0 fail.

Not done, and why: the tree-wide `moxiefmt -w`. It was run once (491 files, -48240
/+29243 lines), which is how the two directives bugs above were found, and then
reverted. It is a review-sized change that deserves its own pass now that the tool is
a fixed point, and it should be reviewed as layout rather than trusted.

Open elsewhere: `mxtogo emit -target wasm` fails on `src/runtime/alloc.mx:418:
undefined: addrMapped` for every case, so the wasm suite measured 0 of 87. That is a
missing wasm-side definition in the runtime, not a formatter defect.

## Round 3: the tree, one package at a time

The reformat was applied package by package: for each of the 279 package
directories under `pkg/` and `src/`, gate it (`emit` before, format a copy,
`emit` after, compare the two generated Go programs), and only write the
formatted files into the tree when the gate passes. The corpus ran every 20
packages, and passed 92/0 at every checkpoint.

Result: every `.mx` file under `pkg/`, `src/` and `cmd/` is formatted (1307
files), and **1307 of 1307 are idempotent**. Host corpus 92 pass / 0 fail,
native 87 pass / 0 fail after the whole tree was rewritten.

### What the per-package pass found

- `src/crypto/ec/schnorr` and `src/crypto/ec/secp256k1` failed the gate on a
  single difference: the emitter writes `;` between statements it puts on one
  line and a newline when the source had them on separate lines, and that is the
  same program. The gate now drops statement separators as well as whitespace
  before comparing.
- `src/net/http` (and any file with a large composite literal) drove the
  formatter into multiple gigabytes and then took the whole shell down with the
  OOM killer. Cause: `bytes.Buffer` grows to exactly what the writer asked for
  (`needed := m + n` in `src/bytes/buffer.mx`), so a printer that writes a few
  bytes at a time copies the whole buffer on every write, and with no collector
  every abandoned backing stays live. A 32-element `[]byte{...}` needed 265 MB;
  a 20 KB file needed 5 GB.
  The fix is not in the buffer: the printer now sizes its buffer once, from the
  source length (`bytes.Buffer.Grow(len(src) * 3 / 2)`), so the writes never
  re-grow. `src/net/http/server.mx` (134 KB) went from 2.9 GB to 12 MB.
  A doubling policy in `buffer.mx` was tried first and **reverted**: because
  `grow` sets the buffer's length to the allocation, doubling the capacity on
  every write doubles the length on every write, which is exponential (a
  32-element literal went from 265 MB to death at 5 GB).
- The formatter is now a one-file-per-process tool by construction: a batch
  invocation over many files accumulates their arenas, and that is what the OOM
  killer was reacting to.

Still open elsewhere: `mxtogo emit -target wasm` fails on `src/runtime/alloc.mx:
418: undefined: addrMapped`, so the wasm suite measured 0 of 87.

## Round 4: the gate was resolving against another tree

The per-package gate copied each package to `$HOME/mxc-builds/fmt-gate` and ran
`mxtogo emit` there. The loader derives a package's module from where the package
is, and a directory outside `MOXIEROOT` falls back to `$HOME/moxie` - so every
`moxielang.dev/pkg/...` import inside the copy resolved to
`/home/mleku/moxie/moxielang.dev`, an old checkout that is still on this machine,
not to the tree under test. The comparison still compared two emits of the same
package, so the formatter verdicts held, but they held against stale dependencies.

The work tree is now created inside the module (`$root/.fmt-gate`, removed as it
goes), which makes the copy's dependencies the tree under test. Every one of the
279 package directories was re-gated that way: **0 failures**.

That change surfaced two real defects:

- `_mxc_stage4` cannot be compiled at all against the current runtime. It calls
  `runtime.SetArenaScope` (first error, `ir_deepcopy.mx`), and a scan of all 27
  files finds 13 `runtime.` symbols the tree no longer defines:
  `Arena`, `ArenaScopeOf`, `ManualArenaEnter`, `ManualArenaExit`, `RawType`,
  `SetArenaScope`, `supportsRecover`, `structField`, plus three that are
  variables rather than functions (`GOOS`, `bc`, `X`) and two print helpers. That
  is drift from the manual-arena removal and the compiler rewrite, not a
  formatter defect, so `_mxc_stage4` is the one Moxie tree left unformatted: a
  package that cannot be compiled cannot be gated, and unformatted is recoverable
  while unverified formatting of a compiler is not.
- `tests/**` is deliberately not formatted either: a number of those fixtures are
  parse-reject cases (`tests/features/arrays/reject_decl` and friends) whose whole
  point is the syntax error.
