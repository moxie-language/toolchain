# Moxie for IntelliJ

A language package for `.mx` files, built against the IDE on this machine
(`/opt/idea-IC-242.23339.11`, IntelliJ IDEA Community 2024.2) with no Gradle and
no downloaded SDK: `build.sh` compiles the sources against the IDE's own jars and
zips the result.

## What it does

| feature | where |
|---|---|
| file type, language, icon | `MoxieFileType`, `MoxieLanguage` |
| lexer | `lexer/MoxieLexer` |
| tokens (keywords, builtins, operators) | `lexer/MoxieTokens` |
| structural parser | `parser/MoxieParser` |
| node kinds | `psi/MoxieElementTypes` |
| syntax highlighting | `highlight/MoxieSyntaxHighlighter` |
| folding | `highlight/MoxieFoldingBuilder` |
| comments, brace matching | `MoxieCommenter`, `MoxieBraceMatcher` |
| completion (keywords, builtins, in-file names) | `MoxieCompletionContributor` |
| Reformat Code (Ctrl+Alt+L) runs moxiefmt | `MoxieExternalFormatProcessor` |
| structure view | `MoxieStructureViewFactory` |
| run configurations (wasm dev server, native) | `run/*` |

## Build

```
cd editors/intellij
./build.sh                       # uses /opt/idea-IC-*
./build.sh /path/to/idea         # or point at an install
```

Output: `moxie-<version>-<ide-build>.zip`, named by the IDE it compiled
against. Install with Settings > Plugins > gear > Install Plugin from Disk,
then restart.

Two IDEs on this box were built against and both compile clean:
`moxie-0.1.0-IC-242.23339.11.zip` for `/opt/idea-IC-242.23339.11` and
`moxie-0.1.0-GO-243.26574.108.zip` for the Toolbox GoLand 243.

`plugin.properties` holds the version; bump it when the plugin changes so two
builds do not overwrite each other in the IDE's plugin cache.

## Formatting

Reformat Code, in the Code menu and on Ctrl+Alt+L, runs `moxiefmt` over the file
through the platform's `ExternalFormatProcessor` hook. There is no
`FormattingModelBuilder`: the layout rules belong to the tool, and the IDE has
neither the parser nor the rules. The whole file is formatted and the edit is one
undo step; errors are logged to `idea.log` and reported in a dialog.

## Run configurations

One type, `Moxie`, with a target:

- **wasm**: `mxtogo emit`, then `tinygo build -scheduler=threads -target=wasm`,
  copies the JS shim (`wasm_exec.js` from TinyGo and `moxie.js` from
  `<MOXIEROOT>/tests/mxtogo/moxie.js`) next to `app.wasm`, and serves the output
  directory on the configured port with a generated loader page. The server is
  in the IDE process, so stopping the configuration stops the server and leaves
  no stray process.
- **native**: `mxtogo emit`, then `go build`, then runs the binary in the run
  console.

Settings > Languages & Frameworks > Moxie (`MoxieConfigurable`, stored in
`moxie.xml`): `mxtogo` path, `MOXIEROOT`, `tinygo` path, the Go 1.26 bin
directory TinyGo needs, the JS shim path and `moxiefmt`. Empty means the default:
`mxtogo`, `tinygo` and `moxiefmt` are looked for in `~/.local/bin`,
`/usr/local/bin`, `/usr/bin` and `/bin`, `MOXIEROOT` is
`~/moxie/git.smesh.lol/moxie`, and the shim is
`<MOXIEROOT>/tests/mxtogo/moxie.js`.

The Go bin directory is used for TinyGo only. `mxtogo` embeds the `go/types` of
the toolchain that built it and refuses a newer `go` on PATH, so the two cannot
share one.

The native run target uses `mxtogo build`, so it benefits from the
transpiled-source cache: an unchanged program is one `go build`, and a one-file
edit recompiles only what changed.

## What the parser covers, and what it does not

It builds the declaration skeleton with real structure: package clause, imports,
`type`/`var`/`const`/`enum` declarations (including `enum ( ... )` positional
blocks), function signatures with receivers, parameters and results, and the
control-flow statements (`if`, `for`, `range`, `switch`/`select` with their
clauses). Statement bodies are kept as nodes without modelling every expression.

That is enough for structure view, folding, brace matching, completion and
in-file go-to-declaration. It is not a type checker, and there is no
cross-package symbol index: completion offers what is in the file plus the
language's own names, and nothing resolves across files.

The lexer follows `pkg/token/tokens.mx` and `pkg/syntax/scanner.mx`: there is no
`go` and no `fallthrough`; `enum` is Moxie's positional constant block;
`push`/`pop`/`put`/`resize` are predeclared and `make`/`new`/`append` are not;
`//:directive` lines are their own token kind, not comments.

## Why no Gradle

The IntelliJ Platform Gradle plugin downloads a second copy of the IDE (about a
gigabyte) to compile against something the machine already has. `javac` against
`$IDEA_HOME/lib/*.jar` produces the same jar in seconds, and the build stays
reproducible on a box with no network. If the plugin grows a dependency that
needs the Gradle pipeline (Kotlin, Grammar-Kit, bundled libraries), that is the
point to switch, not before.
