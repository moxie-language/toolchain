# nano-Moxie M0 — the fixpoint baseline

Status: **PASS at 2G**. The gate `sha256(s2) == sha256(s3)` was observed on
workhorse at `40cf97c0a` (2026-11-23): both binaries
`5b21e4947a8bb819fa2d48aa53de525f6f057d5e0ff9846c0c2e05ade254616b`,
`129s + 8063s + 33261s`. M0 is closed at 2G and M1 is tagged `nano-1.0`. The
2G exception is retired; the next measurement is the same chain at the rule's
1 GB, which is the chain's own budget (`s2`/`s3` accounted rss 910/913 MB in
the run that passed).

## The result

```
s1: legacy/moxie build -a -no-main-arena            129s   (unboxed)
s2: s1             build -a -no-main-arena        8,063s   peak rss 910 MB, arena net 924 MB
s3: s2             build -a -no-main-arena       33,261s   peak rss 913 MB, arena net 989 MB
sha256(s2) == sha256(s3) == 5b21e4947a8bb819fa2d48aa53de525f6f057d5e0ff9846c0c2e05ade254616b
```

The peaks are the compiler's own accounting (`mem ... rss=` and the SSA arena's
`net=`), not the cgroup journal, which rounds to the child unit and had been
recording the uninformative string `1G memory peak`. `scripts/m0-fixpoint.sh`
now reads the stage log for them.

s3 is 4.1x s2 at almost the same peak: the third generation is not doing more
work, it is doing the same work over a larger arena (net 989 MB vs 924 MB).
That is the superlinear-emission regime §9.1 of the plan describes, and it is
the thing to attack next, not the cap.

## The box M0 ran in

`scripts/moxbox.sh` was `MemoryMax=2G`, `MemoryHigh=1900M`,
`MemorySwapMax=0`, `AllowedCPUs`/`taskset` on two hardware threads for the run
that passed. That was an **exception to Rule 2's 1 GB**: the 2G base came from
`c9b5fdf6` (4G was rejected after the legacy bootstrap was measured OOM-killed
at 2G with anon-rss 2,091,796 kB and then needed 4G to finish), and
`legacy/moxie` itself runs unboxed for the same reason.

So every M0 number above is a **2G-box** number and is quoted with the cap. The
exception is now closed: the script is `MemoryMax=1G`, `MemoryHigh=900M` again,
because the peak the chain actually reached was 913 MB - inside the rule's
budget, and throttled rather than killed at High=900M. Whether the chain still
closes at 1G is the next measurement, and a 1G kill is a finding (record the
command, the input, the peak, then fix what grew).

## What M0 is

The plan's starting point: the recorded fixpoint at `287accaf`, reproduced on
this branch.

```
legacy/moxie build -a -no-main-arena           -> s1   (legacy-built stage4)
s1             build -a -no-main-arena         -> s2   (stage4-built stage4)
s2             build -a -no-main-arena         -> s3
sha256(s2) == sha256(s3)
```

`-no-main-arena` comes from `docs/building.md`: the compiler's own `package
main` gets no function arena and no return encode, otherwise the self-mutating
emitter methods hold sovereign arenas that cannot be compacted during a large
package and the box is exhausted. It belongs on the **first** generation too:
the first run of this chain built s1 without it, and s1's build of s2 ran for
78 minutes before the 2G box killed it (task `s1`, anon-rss 2,092,564 kB,
kernel `CONSTRAINT_MEMCG`). The recorded 15-minute, ~970 MB generation was a
no-main-arena builder.

Drive it with:

```sh
scripts/m0-fixpoint.sh [outdir]
```

## Build host

The host is `workhorse`, reached as `ssh root@workhorse` (4 CPUs, 15 GB,
Go 1.25.3, LLVM 22.1.2). The tree is `/root/nano-moxie`, cloned from a bundle
of this branch. The gitignored build inputs are copied from the provisioned
`/root/moxie`:

- `llvm-glue/libmoxie-llvm-glue.so`
- `lib/compiler-rt-builtins/`
- `sysroot/runtime_go.bc` — sha256 `24ca9343…`, the same blob as this laptop

`legacy/moxie` is built in that checkout by `legacy/build.sh`.

The host had only the versioned LLVM tools (`clang-22`, `llc-22`, …) and the
driver invokes them by bare name, so the provisioning script's symlinks are
load-bearing: `/usr/local/bin/{clang,clang++,llc,opt,llvm-link,llvm-extract,ld.lld,llvm-as,llvm-dis}`
now point at the `-22` binaries (22.1.2).

Run it under tmux so it survives the connection:

```sh
ssh root@workhorse
cd /root/nano-moxie
tmux new -d -s m0 'scripts/m0-fixpoint.sh /root/mxc-builds/nano-moxie/m0; tmux wait-for -S m0done'
tmux attach -t m0
cat /root/mxc-builds/nano-moxie/m0/status.txt
```

The script refuses a dirty tracked tree, keeps one log per stage, records wall
time and the cgroup peak, writes `sha256.txt`, and maintains a one-line
`status.txt` in the shape the operating rhythm reads:
`stage | gate | last comparison | elapsed | next action`.

## Measured on the laptop, 2026-11-22/23

| step | compiler that ran it | wall | sha256 | notes |
| --- | --- | --- | --- | --- |
| s1 | legacy, boxed at 4G | 108 s | `be8492414d5e6671e735dfcaf25c849b495aed3aec9e1e48776beaa4faf270c0` | without `-no-main-arena`; superseded |
| s1 | legacy, unboxed | 114 s | `be849241…` (identical) | without `-no-main-arena`; superseded |
| s1 | legacy, workhorse | 147 s | — | without `-no-main-arena`; s1 then OOM-killed s2 |
| s2 | s1, workhorse | 4,718 s (killed) | — | rc=137, anon-rss 2,092,564 kB; the missing flag |
| s2 | s1, workhorse | 4,113 s | — | rc=1, `object compile failed`: no unversioned `clang` on the host |
| s2 | s1 with the flag, workhorse | 8,063 s | — | after the LLVM 22 symlinks; §The result |

Two s1 builds under different caps produced the identical binary, so the cap
does not select the output. The 4G box was a temporary raise to get legacy into
moxbox and is reverted (`c9b5fdf6`); at the script's 2G cap the legacy step is
OOM-killed with anon-rss 2,091,796 kB (kernel `CONSTRAINT_MEMCG`, task `moxie`),
which is why the legacy step is the one unboxed program, as `claude.md` says.

The recorded baseline to compare against (`9fe81ac1`, on `287accaf`):
q1 → q2 ≈ 15 min at 438 MB, q2 → q3 6 h 07 min at 457 MB, both
`2d6101b2…`. The laptop's s1 at ~2 min is the same order as the record's
"legacy-built" generation once this machine's two pinned CPUs are accounted
for.

## The bake is excluded, and why

`build-runtime` by s1 entered a superlinear regime and was stopped after about
30 minutes. Measured from its own log, the successive functions of the runtime
package took:

```
6, 7, 7, 24, 117, 1070, 8379, 43273, 192766, 766311 ms
```

— a factor of about four per function. At the tenth function the SSA arena
reported `net=1645MB acap=1509MB` and RSS had reached 1.8 GB. That is a
memory/time defect in the bake path, not the M0 gate: the plan's M0 is
`s2 == s3`, and `tests/phase2_selfhost.sh` includes the bake only to keep the
blob in sync.

All three generations therefore share the existing bake,
`sysroot/runtime_go.bc`, sha256
`24ca93438d9d9bfbf9491f69104af680f54efcfc0158d2baac595da43620f06c`
(2026-11-19). Revisit the bake when the superlinear growth is understood; it is
the same family as the open 24.6× question.

## When the run returns

1. Record s2/s3 wall time, peak and sha256 in this file.
2. If `s2 == s3`, M0 is complete and M2 (the one generic declaration,
   `mergeAllocs[K comparable]` in `ir_scope.mx`) can start.
3. If they differ, keep both logs and the binaries; do not prune anything.

The checker baseline is independent and already committed: `docs/core-census.md`
(1 tparam, 4 iface, 351 map, 2 array).
