# Stage Two — Pipeline Burn-down (rev. 2)

**Revision notes.** Added the prebuilt-component (`mxh`) path; dropped wasm as a target for the compiler; `main` now owns the line instead of stages spawning their successors; failure reporting goes through stdout plus channel close.

## 0. Preconditions

- Core checker zero on `_mxc_stage4`; legacy → stage4 self-host, `s2 == s3`, corpus green.
- Tag `nano-1.0` on that tip; branch `pipeline` from it.
- The 24.6× slowdown is understood or explicitly accepted.

## 1. The line

```
packages → [mxh hit?] → mxh-parse ─┐
                    └→ parse → G → I → M → C → AST→IR → LLVM → link
```

The package stage decides, per package, whether it is **source** or a **prebuilt component**. A component has a valid `.mxh` (export text) and an object; it is not re-parsed, re-desugared, or re-codegen'd. It is still **parsed as an mxh**: the export text is read to reconstruct the package's types and call references, so downstream type checking and ABI mangling work exactly as if the package had been built in this run.

| # | stage | in → out | granularity |
|---|---|---|---|
| 0 | packages | source tree + mxh cache → ordered package list, each tagged source or component | whole program |
| 0b | mxh-parse | mxh text → exported types + call refs | per component |
| 1 | parse | source → AST | per source package |
| 2 | G | AST → AST | cross-package manifest |
| 3 | I | AST → AST | cross-package method sets |
| 4 | M | AST → AST | per package |
| 5 | C | AST → AST | per package |
| 6 | AST→IR | AST → IR | per package |
| 7 | LLVM | IR → object (`llc` process) | per module |
| 8 | link | objects (sorted, components included) → binary | whole program |

G and I remain whole-program prepasses because instantiation needs type arguments and itabs need both sides of the method set. Everything after I is local.

## 2. The boundary artifact

A tagged artifact: `AST | MXH`. Both are byte artifacts — length-prefixed, versioned, deterministic. Components carry their object alongside, and the link stage consumes it untouched.

An `.mxh` is a cache entry with a key that includes the source hash, the dependency hashes, and the compiler version. A hit means the downstream stages for that package are skipped; a miss means a full build. The two paths must produce the same call references and the same mangled names, or the link will disagree with itself.

## 3. Orchestration

**`main` coordinates.** It performs the package scan and ordering, spawns the stage processes, wires the channels, owns the bounded buffers, and waits. Stages do not spawn their successors.

This buys three things: a single owner for teardown, a single place to cancel a failed run, and a single place to decide concurrency from the memory budget. The line is still one-directional; only the construction is centralized.

## 4. Determinism

- Sorted file paths, stable build-tag selection.
- Sorted symbol and call-reference tables in every artifact.
- Only the failing stage prints; the rest are silent.
- Sorted object list at link.
- `--serial` runs the same stage functions as direct calls; serial and pipelined must produce identical bytes.

## 5. Failure

Two paths, deliberately redundant:

- **The channel.** A dead stage closes its output; `main` observes the closure and stops the line.
- **stdout/stderr.** On native builds every stage can write to the process's stdout directly, so the failing stage reports its own diagnostic at the moment it dies — not after the cascade, and not through a shared record that may never be read.

`main` prints the terminal status and returns the exit code. Clean EOF and failure must differ at the exit code even though both close channels.

## 6. Targets

The compiler runs native only. No wasm build of the compiler, no host bridge, no single-thread collapse. The *output* may target wasm later; that is the linker's problem, not the pipeline's.

## 7. Milestones

| P | deliverable | gate |
|---|---|---|
| P0 | stages as functions, serial only | byte-identical to `nano-1.0` |
| P1 | package scan + mxh hit/miss + mxh-parse | component and source paths produce identical call refs |
| P2 | parse + G + I under `main` | byte-identical; cross-package fixtures |
| P3 | M + C | byte-identical |
| P4 | AST→IR + `llc` process | objects byte-identical |
| P5 | link with mixed components | binary byte-identical |
| P6 | full line | serial == pipelined ×10; `s2 == s3` |

## 8. Risks

1. **mxh staleness.** A hit that should have been a miss is silent and produces a link error far from the cause. The key must include the compiler version and the whole dependency set.
2. **Two paths, one ABI.** The mxh-parse path and the source path must emit identical call references and mangled names; that equality is a test, not an assumption.
3. **Nondeterminism** in artifact order, symbol tables, or link order — intermittent, and the worst failure mode.
4. **Debuggability.** `--serial` is mandatory.
5. **The 24.6× slowdown** can swamp every measurement until understood.

## 9. Discipline

One stage per commit, each with a byte-comparison gate against `--serial`. A component path is a stage and gets the same gate. No stage without its serial equivalent. Three attempts, then park.
