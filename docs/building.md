# Building Moxie

## System Requirements

Moxie pins **LLVM 22** across the whole stack. This is not a preference: the
legacy Go compiler links `libLLVM-22`, stage4 emits LLVM IR and invokes
`clang-22`, `llc`, `llvm-link-22`, `ld.lld-22` and `opt` (for the
per-package middle-end), and LLVM
bitcode is not compatible across major versions. Mixing majors produces
bitcode that one of the tools cannot read, and the failure surfaces late, at
link time.

| Component | Version | Used for | Required |
|-----------|---------|----------|----------|
| clang | 22 | `.ll` -> `.bc` compilation | yes |
| llc | 22 | `.bc` -> `.o` codegen (also llc `--version` is checked with clang's) | yes |
| ld.lld | 22 | final link of every binary | yes |
| llvm-link | 22 | merging the runtime bake | yes |
| opt | 22 | `-passes=default<O2>` on compiled packages | yes |
| llvm-extract | 22 | extracting functions during IR validation | yes |
| libLLVM | 22 | linked into the legacy Go compiler | bootstrap only |
| llvm-config | 22 | `build.sh` asks it for the driver major, then holds every tool to that | yes |
| Go | 1.25.3 **exactly** | building the legacy bootstrap compiler | bootstrap only |
| git | any | `fetch`/`update` of module dependencies | yes |
| wasm-ld | 22 | linking WASM targets (browser) | WASM only |
| musl | - | `sysroot/musl/lib.a` and `crt1.o` | prebuilt in tree |

Go is pinned to 1.25.3, not "1.25+": `legacy/build/patch-gotypes.go` patches
`go/types` by exact source text, so a newer Go is a different source tree and
the patch refuses to apply (measured on 1.27.3). Bumping Go means re-checking
every anchor in that file in the same commit.

Note on tool names: the compiler invokes `clang`, `opt`, `llvm-link`, `llc`,
`ld.lld`, `llvm-extract` and `llvm-config` by their **unversioned** names, and
`build.sh` **verifies the major version each one reports** rather than trusting
the name. Distributions where 22 is the current release ship those names; on
Debian/Ubuntu the packages install only `opt-22` and friends, so the
unversioned names must be linked (see below). A machine whose unversioned
`clang` is actually 20 fails immediately with a list of what is wrong, rather
than producing unreadable bitcode halfway through a build.

### Provisioning a build host

`scripts/provision-build-host.sh` is the supported way to turn a bare Ubuntu
24.04 machine into a build host, and it is the only supported one - every step
in it exists because a fresh machine was missing it and a build failed:

```sh
sudo bash scripts/provision-build-host.sh --check     # report, change nothing
sudo bash scripts/provision-build-host.sh             # provision (idempotent)
sudo bash scripts/provision-build-host.sh --bootstrap # provision, then fixpoint
```

It installs the pinned Go and LLVM 22, links the unversioned tool names into
`/usr/local/bin`, sparse-clones llvm-project at `release/22.x` for
`lib/compiler-rt-builtins`, builds `llvm-glue/libmoxie-llvm-glue.so`, and then
runs the bootstrap through `s2 == s3` (or `s3 == s4`, the documented
one-extra-generation arrival) and the runtime bake. Those four things
are deliberately **not** in the repository: builtins sources are provisioned
rather than versioned, and the glue `.so` is a build product (a stale one is a
hard failure at start-up with "missing symbol MoxieCreateCompileUnit").

### What the test suite needs beyond the compiler

The script installs what the compiler and phases 0a/0b/0c/1/1b/1c/2/3/4/6/8
need. Two gates reach outside the toolchain:

- **Phases 1c and 5 (wasm)** run every wasm module in a real browser through
  Playwright's chromium, so a host needs `playwright` with its chromium
  installed. Without a browser those units report SKIPPED - and a suite of
  skips is not a verified wasm target, which is how a defect that trapped every
  wasm program in package init stayed hidden. The provisioning script installs
  it and proves it launches.
- **Phase 7 (UI app)** is a sample application, not part of this repository: it
  needs the app checkout beside this one (`$ROOT/../smesh`, override with
  `MOXIE_UI_APP`), the relay checkout (`$ROOT/../morly`, override with
  `MOXIE_RELAY_REPO`), and Python with `selenium`, `pytest` and
  `websocket-client`, plus a Firefox and geckodriver. A host without them fails
  at `ui:preconditions` with the path it looked for - a setup answer, not a
  compiler result.
- **The app workspace has to keep the compiler's module convention.** Neither
  `smesh` nor `morly` carries a `moxie.mod`: a package's module root is derived
  from its path under `$MOXIEPATH` (default `$HOME/moxie`) as `<host>/<repo>`.
  A checkout placed outside that tree resolves its own imports to nothing and
  the build tries to `git clone` them from the network, which is how phase 7
  failed on a host that had every checkout but in the wrong place:
  `auto-fetch git.smesh.lol ... the package is not vendored`. Put the
  checkouts at `$HOME/moxie/git.smesh.lol/<repo>` (and any sibling repos they
  import: `morly` needs `nostr` and `musiquay`) and a symlink from the app path
  the phase expects is enough.

### Arch Linux

LLVM 22 is in `extra` as the current release, so the unversioned packages are
what you want:

```sh
sudo pacman -S llvm clang lld
```

Verify:

```sh
clang --version | head -1   # expect 22.x
ld.lld --version            # expect 22.x
```

### Debian / Ubuntu

If your release carries LLVM 22, the versioned packages exist:

```sh
sudo apt install llvm-22 clang-22 lld-22
```

On releases that predate it, use the official LLVM APT repository, which is
the supported way to get a specific major version
(<https://apt.llvm.org>):

```sh
wget -qO- https://apt.llvm.org/llvm-snapshot.gpg.key \
  | sudo tee /etc/apt/trusted.gpg.d/apt.llvm.org.asc >/dev/null
. /etc/os-release
sudo add-apt-repository \
  "deb http://apt.llvm.org/${VERSION_CODENAME}/ llvm-toolchain-${VERSION_CODENAME}-22 main"
sudo apt update
sudo apt install llvm-22 clang-22 lld-22
```

### Fedora / RHEL / CentOS Stream

Fedora carries LLVM 22 in its main repositories:

```sh
sudo dnf install llvm clang lld
```

On RHEL-family releases whose base repositories stop at an older LLVM, enable
a newer LLVM module stream, or enable EPEL, which often carries a newer LLVM
than the base distribution:

```sh
sudo dnf install epel-release
sudo dnf install llvm clang lld
```

### Any distribution, or building LLVM from source

Prebuilt binaries for many platforms are published at
<https://releases.llvm.org>; LLVM 22 is announced at
<https://www.phoronix.com/news/LLVM-Clang-22.1-Released>. If you build from
source, put the resulting `bin` directory on `PATH` under the unversioned names
the driver asks for, since `build.sh` takes its major from `llvm-config` and then
requires `clang`, `llc`, `ld.lld`, `opt`, `llvm-link` and `llvm-extract` to
report that same major.

### musl and compiler-rt

The native target links `sysroot/musl/lib.a`, `sysroot/musl/crt1.o` and
`sysroot/compiler-rt/lib.a`. These are prebuilt artifacts carried in the tree.
They are target libraries rather than build tools, so a normal build does not
need a musl toolchain installed - only regenerating those artifacts does.

## Building the bootstrap compiler

Moxie is self-hosting: the compiler is written in Moxie, so a working compiler
is needed to build one. The legacy Go compiler in `legacy/` breaks that cycle,
and it is the only reason Go is required.

```sh
cd legacy
./build.sh          # produces legacy/moxie, links libLLVM-22
cd ..
```

Then run the bootstrap protocol. `scripts/provision-build-host.sh --bootstrap`
does the whole cycle, which is: the legacy compiler builds the stage4 compiler
(`build.sh`), that compiler rebuilds itself until a generation reproduces its own
binary byte for byte (`s2 == s3`), the `s2` binary is installed as `./moxie`, and
that installed compiler writes the runtime bake.

## The transpiler bootstrap (the legacy implementation)

`legacy/mxtogo` transpiles Moxie to Go, and the compiler is now expressible that
way: emit the compiler's source and `go build` the result. That makes the
transpiler the legacy implementation - the first generation no longer needs the
hand-written Go port of the compiler, and no libLLVM link of the bootstrap tool.

```sh
tests/mxtogo/selfhost.sh
```

The gate does three things and fails on any of them:

1. `mxtogo emit -o OUT ./_mxc_stage4` (the compiler's source typechecks and
   transpiles);
2. `cd OUT && go build` (the emitted Go is a program);
3. that compiler builds `tests/features/push/storeback` and the program's output
   matches the fixture's `expect` byte for byte.

It then tries the next milestone - the emitted compiler building itself - and
reports it without failing the gate, because a gate that fails on the milestone
it exists to measure stops being run. As of 2026-12-24 that step faults inside
`llvmType` while emitting a type assertion in `io/fs`; the record is in
`docs/plan-mxtogo-finish.md`.

`build.sh` uses this path by default when it finds no compiler binary: it
builds `legacy/mxtogo`, emits `_mxc_stage4` into `.bootstrap/gen`, builds that
with Go, and installs the result as `./moxie`. `BOOTSTRAP_TRANSPILER=1` forces it
even when a compiler binary is present, which is how the path is tested without
hiding `legacy/moxie`.

What this path does not remove: the produced compiler still invokes `clang` and
`ld.lld` to link its output, so a build host needs the sysroot that ships in the
tree plus those two binaries, exactly as before. What it removes is the Go port
of the compiler itself: `legacy/compiler` is no longer the only route from
source to a working `mxc`.

## Building from Source

The Moxie compiler is self-hosting. You need an existing moxie binary to bootstrap.

```sh
# from a release tarball or git clone
./build.sh
```

`build.sh` finds a moxie binary (in order: `./moxie-new`, `./moxie`,
`./legacy/moxie`, then `$PATH`), compiles the compiler source
(`_mxc_stage4/`), verifies the output, and installs it as `./moxie`. That is
**one generation** (s1), not the fixpoint: the self-hosting protocol in
`scripts/provision-build-host.sh --bootstrap` continues with s2 and s3 and
asserts `s2 == s3`, then bakes the runtime with the installed compiler.

To bootstrap with a specific binary:

```sh
MOXIE=/path/to/moxie ./build.sh
```

## Installing

### From Release Tarball

```sh
curl -fsSL https://raw.githubusercontent.com/moxie-language/toolchain/dev/install.sh | bash
```

The installer downloads the latest GitHub release asset
(`moxie-<tag>-linux-<arch>.tar.gz`), extracts it under
`$HOME/.local/share/moxie/versions/<tag>/` (or `$MOXIE_INSTALL_DIR`), and points
`$HOME/.local/share/moxie/current` at it. The top-level `src`, `sysroot`,
`llvm-glue`, `compiler` and `bin` names are symlinks into `current`, so the
stdlib and the compiler that expects it are versioned together and old versions
are kept. The binary is installed as `$HOME/.local/bin/moxie-<tag>` with a
`moxie` symlink, and the package cache is rebuilt with the new compiler.

Add to your shell profile:

```sh
export PATH="$HOME/.local/bin:$PATH"
export MOXIEROOT="$HOME/.local/share/moxie"
```

`MOXIEROOT` points at the install root, whose `src` symlink follows
`current/src`; switching versions only repoints `current`.

### From Git

```sh
git clone https://moxielang.dev
cd moxie
./build.sh
cp moxie ~/.local/bin/
export MOXIEROOT="$(pwd)"
```

## Subcommands

### `moxie build`

Compile a Moxie program to a statically linked binary.

```
moxie build [flags] <package>

Flags:
  -o <file>      output filename (default: package basename)
  -a             force rebuild all packages (ignore cache)
  -print-ir      print LLVM IR to stdout
```

A package that is present is resolved locally. A repository that is absent and
**not pinned** is cloned from `https://<repo>` into `$MOXIEPATH` on demand; a
failed clone stops the build with the URL and the reason. A pinned repository
is read from `$MOXIEPATH/.refs/<repo>/<ref>` at the pinned commit.

Package resolution order:

1. Direct paths (`.`, `./`, `../`, absolute) and bare directories
2. `$MOXIEROOT/src/<import-path>` (stdlib)
3. `$MOXIEROOT/src/vendor/<import-path>` (stdlib-vendored)
4. The build root's own tree, relative to the repository root
5. The repository layout: `$MOXIEPATH/<repo>` (default `~/moxie`), first two
   components of the import path; a `MANIFEST` pin is materialised under
   `$MOXIEPATH/.refs/<repo>/<ref>`, an absent unpinned repo is cloned here
6. `vendor/` in the build root
7. Installed source from the mxinstall cache
8. `moxielang.dev/pkg/<path>` -> `$MOXIEROOT/pkg/<path>` (compiler support)

### `moxie get`

Fetch a repository and pin the revision in `MANIFEST`.

```
moxie get git.smesh.lol/nostr
```

The pin is a `require <repo> <ref>` line; `MANIFEST` may also carry a
`require ( ... )` block. `moxie get` is the only command that writes a pin, and
the build reads it to choose which checkout of a sibling repository to use.

### `moxie install`

Fetch, compile and cache one external package plus its `.mxh`.

```
moxie install git.smesh.lol/somepkg
```

The source is cloned under the mxinstall cache, compiled for the current
target, and recorded with its source hash, compiler version and triple.
`moxie cache list` shows what is installed; `moxie cache clean` removes it.

There is no `moxie fetch` and no `moxie update`. A version bump removes stale
build directories on the next run because the cache key includes the compiler
version, the compiler hash, the compiler binary hash and the target.

### `moxie cache clean`

Remove all cached build artifacts for the current compiler version.

```
moxie cache clean
```

### `moxie version`

Print the compiler version.

```
moxie version
```

## Directory Layout

### Source Tree

```
moxie/
  _mxc_stage4/       compiler source (self-hosting)
  src/                standard library source
  sysroot/            target libraries and the runtime bake
    musl/             musl libc (static): lib.a, crt1.o
    compiler-rt/      LLVM builtins (static)
    obj/              precompiled assembly objects
    runtime_go.bc     runtime bake (arena, channels, spawn) - generated,
                      NOT tracked; regenerate with `moxie build-runtime`
  llvm-glue/          LLVM C++ shim library
  jsruntime/          WASM browser API shims
  build.sh            self-hosting build script
  release.sh          release tarball builder
  install.sh          one-line installer
```

### User Directory (`~/moxie/`)

```
~/moxie/
  git.smesh.lol/somepkg/    sibling repository checkout (inspectable, cd-able)
  github.com/user/pkg/      sibling repository checkout
  cache/
    mxc-<version>-<compiler-hash>-<binary-hash>-<os>-<arch>/
      pkg/
        errors/
          <hash>.bc          compiled bitcode
          <hash>.mxh         type header
        fmt/
          ...
```

The exact cache directory name is produced by the compiler: version, compiler
hash, compiler binary hash, target OS and target arch. A new compiler therefore
never reads another compiler's objects.

The install cache is separate, under `$GOCACHE/mxinstall`:

```
$GOCACHE/mxinstall/
  src/<import-path>/          cloned source
  protocols/<import-path>.mxh protocol header
  <triple>/<import-path>/     cached binary and .meta
```

### Cache Files

- `.bc` - LLVM bitcode, linked into the final binary
- `.mxh` - Moxie type header, a compact text format describing a package's
  exported types, functions, constants, and methods. Used to type-check
  against a dependency without recompiling its source.

## No Module File

There is no module file. A `moxie.mod` or `go.mod` in the tree is ignored for
resolution. A checkout belongs to the repository named by its first two path
components under `MOXIEPATH` (default `~/moxie`), and its import path is that
repository path plus the directory inside it.

Revision pins live in `MANIFEST` at the build root:

```
require git.smesh.lol/nostr v1.2.3

require (
    git.smesh.lol/nostr   v1.2.3
    git.smesh.lol/somepkg v0.3.0
)
```

`moxie get <repo>` fetches and writes the pin. A `vendor/` directory in the
build root still takes precedence over the sibling checkout for the packages
it contains.

## .mxh Format

Protocol header files describe a package's public API:

```
package errors errors
type Const string
method Const Error ->string 0
const ErrUnsupported Const unsupported operation
func Is interface{},interface{}->bool
func New string->interface{}
```

Line format:
- `package <path> <name>` - package declaration
- `func <name> <params->results>` - function signature
- `var <name> <type>` - variable
- `const <name> <type> <value>` - constant
- `type <name> <underlying>` - named type
- `method <type> <name> <sig> <ptrRecv>` - method (ptrRecv: 0 or 1)
- `iface <name> <method1=sig1;method2=sig2>` - interface type

Type descriptors use the same compact format as the compiler's internal
`parseTypeDesc`: `int32`, `string`, `[]uint8`, `*int32`, `interface{}`,
`bool`, etc. Signature descriptors: `param1,param2->result1,result2`.

## Output Binaries

Moxie produces fully static binaries linked against musl and compiler-rt.
No glibc, no dynamic libraries, no threads, no GC.

Typical sizes:
- Hello world: ~400KB
- Compiler (mxc): ~2.5MB

## Runtime Bake

`sysroot/runtime_go.bc` is the runtime compiled to bitcode. It is an **input**
to application links, used when the application links against the runtime
rather than compiling it from source - the compiler itself always compiles the
runtime from source, which is why a stale bake does not break the bootstrap.

It is a cache, and it is compiler-specific: a blob produced by the legacy
compiler does not satisfy a stage4 link. Regenerate it whenever the runtime
source or the compiler changes:

```sh
moxie build-runtime
```

The bootstrap protocol runs this step, so a normal bootstrap keeps the bake in
sync. If an application fails to link with undefined `moxie_*` or `runtime.*`
symbols, a stale bake is the first thing to check.

## Self-Hosting Verification

The compiler reaches a fixpoint: some generation emits the identical binary
that emitted it. Verification is bootstrap-against-bootstrap, not against the
legacy compiler:

```sh
export MOXIEROOT=$PWD

# legacy builds the first bootstrap; the flag is not optional on the first
# generation either - without it s1 holds the main arena and its build of s2
# was measured at 78 minutes before a 2G box killed it (anon-rss 2.09 GB)
legacy/moxie build -a -no-main-arena -o mxc-stage4 ./_mxc_stage4

# bake the runtime with the compiler just built
./mxc-stage4 build-runtime

# the compiler's own package main gets NO function arena and no return encode:
# without this flag every self-mutating emitter method holds a sovereign arena
# that cannot be compacted while it runs, and a large package exhausts the box.
./mxc-stage4   build -a -no-main-arena -o mxc-stage4-2 ./_mxc_stage4
./mxc-stage4-2 build -a -no-main-arena -o mxc-stage4-3 ./_mxc_stage4
cmp mxc-stage4-2 mxc-stage4-3 && echo "fixpoint verified"
```

Convergence can take one extra generation, because the legacy pipeline differs
(run `interp` + LowerInterfaces + globaldce) and the first bootstrap inherits
that difference. A mismatch between the legacy-built compiler and the first
bootstrap is expected and carries no signal; only a generation failing to
reproduce itself is a failure.

`tests/phase2_selfhost.sh` runs this whole chain, including the runtime bake.
