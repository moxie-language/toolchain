package mxtogo

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
	"moxie/loader"
)

//go:embed runtime/runtime.go
var runtimeSource []byte

//go:embed runtime/io_host.go
var runtimeIOHost []byte

//go:embed runtime/io_wasm.go
var runtimeIOWasm []byte

//go:embed runtime/codec.go
var runtimeCodec []byte

//go:embed runtime/spawn_process.go
var runtimeSpawnProcess []byte

//go:embed runtime/entry_wasm.go
var runtimeEntryWasm []byte

//go:embed shims/runtime.go.txt
var runtimeShim []byte

//go:embed runtime/domain.go
var runtimeDomain []byte

//go:embed runtime/gc_host.go
var runtimeGCHost []byte

//go:embed runtime/spawn_std.go
var runtimeSpawnStd []byte

//go:embed runtime/spawn_wasm.go
var runtimeSpawnWasm []byte

//go:embed shims/time.go.txt
var timeShim []byte

//go:embed shims/cpu.go.txt
var cpuShim []byte

//go:embed shims/os.go.txt
var osShim []byte

//go:embed shims/os_host.go.txt
var osHostOps []byte

//go:embed shims/os_js.go.txt
var osJSOps []byte

//go:embed shims/fmt.go.txt
var fmtShim []byte

//go:embed shims/binary.go.txt
var binaryShim []byte

//go:embed shims/hex.go.txt
var hexShim []byte

//go:embed shims/os_proc_host.go.txt
var osProcHost []byte

//go:embed shims/os_proc_stub.go.txt
var osProcStub []byte

//go:embed shims/rand.go.txt
var randShim []byte

//go:embed shims/sysrand.go.txt
var sysrandShim []byte

//go:embed shims/syscall_host.go.txt
var syscallHostShim []byte

//go:embed shims/syscall_js.go.txt
var syscallJSShim []byte

//go:embed shims/asn1_typeinfo.go.txt
var asn1Typeinfo []byte

const outputModule = "moxieout"

// nativeImports are packages that are not transpiled from Moxie source. The
// standard-library entries are API-compatible with the Moxie surface; fmt and
// errors are shims because their text arguments are []byte in Moxie.
var nativeImports = map[string]string{
	"unsafe":       "unsafe",
	"embed":        "embed",
	"internal/cpu": outputModule + "/internal/cpu",

	"time":      outputModule + "/time",
	"math/rand": outputModule + "/math/rand",

	"crypto/internal/sysrand": outputModule + "/crypto/internal/sysrand",
	"encoding/binary":         outputModule + "/encoding/binary",
	"os":                      outputModule + "/os",
	"fmt":                     outputModule + "/fmt",
	"runtime":                 outputModule + "/runtime",
	"reflect":                 "reflect",
}

// Emit writes a Go module for the transpilable packages of the program.
func Emit(p *Program, outDir string) error { return EmitWithCache(p, outDir, nil) }

// EmitWithCache is Emit, reusing already-emitted packages from pc. A cache hit for every
// package costs a tree copy instead of a transpile; a cache hit for none costs one lookup per
// package.
func EmitWithCache(p *Program, outDir string, pc *PackageCache) error {
	if err := os.MkdirAll(filepath.Join(outDir, "moxierun"), 0o755); err != nil {
		return err
	}
	shims := map[string][]byte{
		"moxierun/runtime.go":             runtimeSource,
		"moxierun/gc_host.go":             runtimeGCHost,
		"moxierun/io_host.go":             runtimeIOHost,
		"moxierun/io_wasm.go":             runtimeIOWasm,
		"moxierun/codec.go":               runtimeCodec,
		"moxierun/spawn_process.go":       runtimeSpawnProcess,
		"moxierun/entry_wasm.go":          runtimeEntryWasm,
		"runtime/runtime.go":              runtimeShim,
		"moxierun/domain.go":              runtimeDomain,
		"moxierun/spawn_std.go":           runtimeSpawnStd,
		"moxierun/spawn_wasm.go":          runtimeSpawnWasm,
		"time/shim.go":                    timeShim,
		"internal/cpu/shim.go":            cpuShim,
		"os/shim.go":                      osShim,
		"os/hostops.go":                   osHostOps,
		"os/jsops.go":                     osJSOps,
		"fmt/shim.go":                     fmtShim,
		"encoding/binary/shim.go":         binaryShim,
		"os/proc_host.go":                 osProcHost,
		"os/proc_stub.go":                 osProcStub,
		"encoding/asn1/typeinfo_shim.go":  asn1Typeinfo,
		"math/rand/shim.go":               randShim,
		"crypto/internal/sysrand/shim.go": sysrandShim,
		"moxierun/syscall_host.go":        syscallHostShim,
		"moxierun/syscall_js.go":          syscallJSShim,
	}
	for name, data := range shims {
		path := filepath.Join(outDir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	gomod := "module " + outputModule + "\n\ngo 1.25\n"
	if err := os.WriteFile(filepath.Join(outDir, "go.mod"), []byte(gomod), 0o644); err != nil {
		return err
	}

	progs := append([]*Program{p}, p.Extra...)
	sets := make([]map[string]bool, len(progs))
	union := make(map[string]bool)
	addSet := func(i int) {
		sets[i] = emittedPackages(progs[i])
		if progs[i].Test && progs[i].TestDir != "" {
			sets[i]["."] = true
		}
		if i > 0 && progs[i].MainPath != "" && sets[i]["."] {
			sets[i][progs[i].MainPath] = true
		}
		for path := range sets[i] {
			if _, native := nativeImports[path]; native {
				delete(sets[i], path)
				continue
			}
			if path == "." && i > 0 {
				// An extra program's main package is keyed by its real import
				// path; the loader gave it ".".
				delete(sets[i], path)
				continue
			}
			union[path] = true
		}
	}
	for i := range progs {
		addSet(i)
	}
	// Complete the emitted dependency closure: a package that will be written
	// may import a package the source walk did not load (the loader prunes some
	// stdlib edges). Load each missing import as an extra program until the set
	// stops growing.
	root := os.Getenv("MOXIEROOT")
	for pass := 0; root != "" && pass < 128; pass++ {
		grew := false
		for i := 0; i < len(progs); i++ {
			for _, pkg := range progs[i].Packages() {
				if !sets[i][pkg.ImportPath] {
					continue
				}
				for _, imp := range importsOf(pkg) {
					if union[imp] || imp == "unsafe" || imp == "C" {
						continue
					}
					if _, native := nativeImports[imp]; native {
						continue
					}
					dir := filepath.Join(root, "src", filepath.FromSlash(imp))
					if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
						continue
					}
					extra, err := LoadTargetNamed(dir, p.GOOS, p.GOARCH, p.Target)
					if err != nil {
						return fmt.Errorf("mxtogo: load %s: %w", imp, err)
					}
					extra.EmitAll = true
					extra.MainPath = imp
					progs = append(progs, extra)
					sets = append(sets, nil)
					addSet(len(progs) - 1)
					grew = true
				}
			}
		}
		if !grew {
			break
		}
	}
	// A dependency the extras import may already be loaded in the primary
	// program without being in its emitted set (the whitelist is deliberately
	// narrow). Pull it in rather than loading it a second time.
	for _, prog := range progs[1:] {
		for _, pkg := range prog.Packages() {
			for _, imp := range pkg.Imports {
				if union[imp] || imp == "unsafe" {
					continue
				}
				if _, native := nativeImports[imp]; native {
					continue
				}
				if _, ok := p.Prog.Packages[imp]; ok {
					sets[0][imp] = true
					union[imp] = true
				}
			}
		}
	}
	collectCustomParams(p, union)
	// Which generic parameters can be reference parameters is a whole-program
	// answer: one call that hands a type parameter to a `[]E` parameter forces it
	// onto the value convention everywhere, and the declaration and every call
	// site must read the same answer (genabic.go).
	valueOnlyParams = valueOnlySliceParams(progs, union)
	if bad := checkRefGlobalWrites(p.Fset, progs, union); len(bad) > 0 {
		return errors.New(strings.Join(bad, "; "))
	}
	written := make(map[string]bool)
	for i, prog := range progs {
		if err := emitProgram(prog, outDir, sets[i], union, written, i == 0, pc); err != nil {
			return err
		}
	}
	// Stored once every package has been written: a package's directory is only complete
	// when the program that owns it has finished.
	pc.flush()
	return nil
}

// testedPath is where the package under test is emitted. It keeps its real
// import path, because its own imports may reach an internal package that Go
// only allows from inside that subtree; the loader addresses it as ".", which
// is not a path a module can hold.
const testedFallback = "testedpkg"

func testedPath(p *Program) string {
	if p.TestDir == "" {
		return testedFallback
	}
	for _, pkg := range p.Packages() {
		if pkg.Dir != p.TestDir {
			continue
		}
		if pkg.ImportPath != "" && pkg.ImportPath != "." {
			return pkg.ImportPath
		}
	}
	// The resolver addresses a directory target as ".", so recover the import
	// path from the tree it sits in: the stdlib root is MOXIEROOT/src.
	if root := os.Getenv("MOXIEROOT"); root != "" {
		src := filepath.Join(root, "src") + string(filepath.Separator)
		if strings.HasPrefix(p.TestDir, src) {
			if rel := strings.TrimPrefix(p.TestDir, src); rel != "" {
				return filepath.ToSlash(rel)
			}
		}
	}
	return testedFallback
}

// writeTestRunner writes the main that runs the package's test functions. The
// loader generates one too, but it imports the package under test as ".", which
// a module path cannot express, so the runner is written here with a real
// import.
func writeTestRunner(p *Program, dir string) error {
	tpkg := p.Main
	name := ""
	var tests []string
	for _, pkg := range p.Packages() {
		if pkg.ImportPath == "." {
			tpkg = pkg
		}
	}
	if tpkg == nil {
		return fmt.Errorf("test: no package under test")
	}
	name = tpkg.Name
	for _, file := range tpkg.Files {
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || !strings.HasPrefix(fd.Name.Name, "Test") {
				continue
			}
			if fd.Type.Params == nil || len(fd.Type.Params.List) != 1 {
				continue
			}
			tests = append(tests, fd.Name.Name)
		}
	}
	sort.Strings(tests)
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n\t\"moxieout/moxierun\"\n\t\"moxieout/testing\"\n\t\"" + outputModule + "/" + testedPath(p) + "\"\n)\n\n")
	b.WriteString("func main() {\n\ttests := []testing.InternalTest{\n")
	for _, t := range tests {
		b.WriteString("\t\t{moxierun.Lit(\"" + t + "\"), " + name + "." + t + "},\n")
	}
	// A slice parameter is the caller's header (docs/plan-slice-params.md), so
	// the runner hands testing.Main the address of its table.
	b.WriteString("\t}\n\ttesting.Main(&tests)\n}\n")
	src, err := format.Source([]byte(b.String()))
	if err != nil {
		return fmt.Errorf("test runner: %w", err)
	}
	return os.WriteFile(filepath.Join(dir, "test_main.go"), src, 0o644)
}

// emitProgram writes one loaded program's emitted packages. primary marks the
// program whose main package belongs at the output root and whose host entry
// points are generated; extras are shim dependencies emitted under their own
// import path.
func emitProgram(p *Program, outDir string, emitted, union, written map[string]bool, primary bool, pc *PackageCache) error {
	// A declaration the host provides has Go's own parameter convention, so it
	// is named once for the whole program before any file is rewritten.
	natives := nativeFuncSet(p.Packages())
	rewriteImport := func(path string) (string, error) {
		if native, ok := nativeImports[path]; ok {
			return native, nil
		}
		if p.Test && path == "." {
			// The package under test sits in the same directory as the program
			// that the loader's test main imports as ".".
			return outputModule + "/" + testedPath(p), nil
		}
		if union[path] {
			return outputModule + "/" + path, nil
		}
		return "", fmt.Errorf("import %q: no emitted package and no native shim", path)
	}
	for _, pkg := range p.Packages() {
		if p.Test && pkg == p.Main && primary {
			// The loader's generated test main is replaced by the runner
			// written below: it imports the tested package by name instead of
			// the relative path the generated file uses.
			continue
		}
		key := pkg.ImportPath
		if pkg == p.Main && !primary {
			key = p.MainPath
		}
		// The package under test is the one whose directory holds the _test.mx
		// files, whatever path the resolver gave it.
		if p.Test && p.TestDir != "" && pkg.Dir == p.TestDir {
			key = "."
			if !primary {
				continue
			}
		}
		if !emitted[key] || written[key] {
			continue
		}
		written[key] = true
		dir := outDir
		if pkg != p.Main {
			pkgPath := pkg.ImportPath
			if key == "." {
				pkgPath = testedPath(p)
			}
			if pkgPath == "." && p.LibraryTarget != "" {
				pkgPath = p.LibraryTarget
			}
			dir = filepath.Join(outDir, filepath.FromSlash(pkgPath))
		} else if p.LibraryTarget != "" {
			// A library target keeps its import path: at the module root its own
			// internal imports lose the prefix they require.
			dir = filepath.Join(outDir, filepath.FromSlash(p.LibraryTarget))
		} else if !primary || p.Main.Name != "main" {
			// Only a program belongs at the module root. A library target keeps
			// its import path: moved to the root its own path no longer has the
			// prefix an internal import requires, and two targets collide.
			mp := p.MainPath
			if mp == "" {
				mp = pkg.ImportPath
			}
			dir = filepath.Join(outDir, filepath.FromSlash(mp))
		}
		if pc != nil {
			if k := pc.key(p, pkg); k != "" {
				// Recorded either way: a dependent needs its dependency's address to
				// compute its own, whether this package came from the cache or did not.
				pc.Keys[pkg.ImportPath] = k
				if pc.Restore(k, dir) {
					continue
				}
				pc.dirs[k] = dir
			}
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		targets := collectSpawnTargets(pkg.Files)
		exports := packageExports(pkg.Files)
		var srcFiles []*ast.File
		for _, f := range pkg.Files {
			name := p.Fset.Position(f.Pos()).Filename
			if strings.HasPrefix(name, "<moxie:") {
				continue
			}
			srcFiles = append(srcFiles, f)
		}
		// Moxie spells the embed directive //:embed. The data is written as a
		// Go literal and assigned in init: //go:embed needs the loader to have
		// collected the pattern, which it does not for .mx sources, and a
		// literal works on every target including wasm.
		if err := writeEmbedData(p, pkg, srcFiles, dir); err != nil {
			return fmt.Errorf("%s: embed: %w", pkg.ImportPath, err)
		}
		pkgStringers := declaredStringers(srcFiles)
		pkgKeep := mapKeyStringTypes(srcFiles, pkg.TypeInfo())
		for _, file := range pkg.Files {
			name := p.Fset.Position(file.Pos()).Filename
			if strings.HasPrefix(name, "<moxie:") {
				continue
			}
			// encoding/asn1 reads the Moxie type-descriptor memory in
			// typeinfo.mx; the Go target substitutes a reflect-backed
			// implementation of the same identifiers.
			if strings.HasSuffix(name, "/encoding/asn1/typeinfo.mx") {
				continue
			}
			if err := emitFile(p.Fset, pkg.TypeInfo(), file, dir, targets, p.Target, emitted, natives, pkgStringers, pkgKeep, rewriteImport); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if primary && pkg == p.Main && p.Target != "host" {
			if err := writeEntryFile(p, dir, targets); err != nil {
				return fmt.Errorf("%s: entries: %w", pkg.ImportPath, err)
			}
		}
		if primary && len(exports) > 0 {
			if err := writeHost(dir, pkg.Name, exports); err != nil {
				return fmt.Errorf("%s: %w", pkg.ImportPath, err)
			}
		}
		if primary && p.Test {
			if err := writeTestRunner(p, outDir); err != nil {
				return err
			}
		}
		if len(pkg.EmbedGlobals) > 0 {
			srcFile := p.Fset.Position(pkg.Files[0].Pos()).Filename
			if err := copyEmbedded(pkg, dir, srcFile); err != nil {
				return fmt.Errorf("%s: %w", pkg.ImportPath, err)
			}
		}
	}
	return nil
}

// docHasEmbed reports whether a comment group carries an embed directive.
func docHasEmbed(g *ast.CommentGroup) bool {
	for _, c := range g.List {
		if _, ok := embedName(c.Text); ok {
			return true
		}
	}
	return false
}

// fixEmbedDirectives rewrites Moxie's //:embed into the //go:embed Go needs and
// adds the blank embed import that makes the directive legal.
func fixEmbedDirectives(fset *token.FileSet, file *ast.File) {
	found := false
	for _, g := range file.Comments {
		for _, c := range g.List {
			name, ok := embedName(c.Text)
			if !ok {
				continue
			}
			c.Text = "//go:embed " + name
			found = true
		}
	}
	if !found {
		return
	}
	for _, imp := range file.Imports {
		if imp.Path != nil && imp.Path.Value == `"embed"` {
			return
		}
	}
	astutil.AddNamedImport(fset, file, "_", "embed")
}

// writeEmbedData turns each //:embed directive into an init that fills the
// declared variable with the file's bytes.
func writeEmbedData(p *Program, pkg *loader.Package, files []*ast.File, dir string) error {
	srcDir := ""
	for _, file := range files {
		srcDir = filepath.Dir(p.Fset.Position(file.Pos()).Filename)
		break
	}
	if srcDir == "" {
		return nil
	}
	for _, file := range files {
		name := p.Fset.Position(file.Pos()).Filename
		data, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			t := strings.TrimSpace(line)
			file, ok := embedName(t)
			if !ok || i+1 >= len(lines) {
				continue
			}
			// The declaration that follows names the variable.
			varName := ""
			for j := i + 1; j < len(lines); j++ {
				next := strings.TrimSpace(lines[j])
				if next == "" || strings.HasPrefix(next, "//") {
					continue
				}
				for _, f := range strings.Fields(next) {
					if f == "" || strings.HasPrefix(f, "[") {
						continue
					}
					varName = strings.TrimSuffix(f, ",")
					break
				}
				break
			}
			if varName == "" {
				continue
			}
			blob, err := os.ReadFile(filepath.Join(srcDir, filepath.FromSlash(file)))
			if err != nil {
				return err
			}
			var b strings.Builder
			b.WriteString("package " + pkg.Name + "\n\n")
			b.WriteString("// Generated by mxtogo from the //:embed directive.\n")
			b.WriteString("func init() { " + varName + " = []byte{")
			for k, v := range blob {
				if k > 0 {
					b.WriteString(", ")
				}
				b.WriteString(strconv.Itoa(int(v)))
			}
			b.WriteString("} }\n")
			out := filepath.Join(dir, strings.TrimSuffix(filepath.Base(file), ".bin")+"_embed_gen.go")
			if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// copyEmbeddedSources copies every //:embed file a package's source names into
// the output directory, so the rewritten //go:embed directive finds it.
func copyEmbeddedSources(p *Program, pkg *loader.Package, files []*ast.File, dir string) error {
	srcDir := ""
	for _, file := range files {
		if n := file.Name; n != nil {
			srcDir = filepath.Dir(p.Fset.Position(file.Pos()).Filename)
			break
		}
	}
	if srcDir == "" {
		return nil
	}
	for _, file := range files {
		for _, g := range file.Comments {
			for _, c := range g.List {
				name, ok := embedName(c.Text)
				if !ok {
					continue
				}
				src := filepath.Join(srcDir, filepath.FromSlash(name))
				data, err := os.ReadFile(src)
				if err != nil {
					return err
				}
				dst := filepath.Join(dir, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(dst, data, 0o644); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// embedName returns the file named by a //:embed or //go:embed comment.
func embedName(text string) (string, bool) {
	for _, prefix := range []string{"//:embed ", "//go:embed "} {
		if strings.HasPrefix(text, prefix) {
			fields := strings.Fields(strings.TrimPrefix(text, prefix))
			if len(fields) == 0 {
				return "", false
			}
			return fields[0], true
		}
	}
	return "", false
}

// copyEmbedded writes each //go:embed file into the output package directory.
// The generated //go:embed directive is relative to that directory, so the
// bytes must travel with it.
func copyEmbedded(pkg *loader.Package, dir, srcFile string) error {
	srcDir := filepath.Dir(srcFile)
	for _, files := range pkg.EmbedGlobals {
		for _, ef := range files {
			dst := filepath.Join(dir, filepath.FromSlash(ef.Name))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			data := ef.Data
			if data == nil {
				var err error
				data, err = os.ReadFile(filepath.Join(srcDir, filepath.FromSlash(ef.Name)))
				if err != nil {
					return err
				}
			}
			if err := os.WriteFile(dst, data, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// packageExports returns the declarations marked //export with no body.
func packageExports(files []*ast.File) []*ast.FuncDecl {
	var out []*ast.FuncDecl
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body != nil || fd.Doc == nil {
				continue
			}
			for _, c := range fd.Doc.List {
				if strings.HasPrefix(c.Text, "//export ") {
					out = append(out, fd)
					break
				}
			}
		}
	}
	return out
}

// emittedPackages selects the packages compiled from Moxie source: the main
// package, the input module's own packages, and the fixture libraries. The
// toolchain's own runtime and support packages are not in this set.
func emittedPackages(p *Program) map[string]bool {
	set := map[string]bool{}
	if p.EmitAll {
		for _, pkg := range p.Packages() {
			if pkg.ImportPath == "unsafe" {
				continue
			}
			if _, native := nativeImports[pkg.ImportPath]; native {
				continue
			}
			set[pkg.ImportPath] = true
		}
		return set
	}
	// The module is the one the TESTED package belongs to. In test mode p.Main is the
	// generated test main, which has no module of its own, so reading the module from it
	// excluded every package of the project under test: `import ".../pkg/lol/chk": no emitted
	// package and no native shim`.
	owner := p.Main
	if p.Test && p.TestDir != "" {
		for _, pkg := range p.Packages() {
			if pkg.Dir == p.TestDir {
				owner = pkg
				break
			}
		}
	}
	mod := owner.Module.Path
	for _, pkg := range p.Packages() {
		path := pkg.ImportPath
		if pkg == p.Main {
			set[path] = true
			continue
		}
		if strings.HasPrefix(path, "moxielang.dev/") {
			set[path] = true
			continue
		}
		switch path {
		case "cmp", "errors", "sort", "slices", "iter", "math/bits",
			"unicode", "unicode/utf8", "internal/bytealg",
			"internal/stringslite", "internal/itoa", "internal/byteorder", "strconv", "io", "bytes", "math",
			"moxielang.dev/pkg/mxutil", "moxielang.dev/pkg/mxregexp",
			"internal/goarch", "math/rand/v2", "syscall", "io/fs", "bufio", "hash", "hash/crc32", "hash/adler32",
			"compress/flate", "compress/gzip", "compress/zlib":
			set[path] = true
		}
		if mod != "" && mod != "moxielang.dev" && strings.HasPrefix(path, mod+"/") {
			set[path] = true
		}
		if strings.HasPrefix(path, "crypto/") {
			set[path] = true
		}
		if strings.HasPrefix(path, "internal/") && path != "internal/cpu" {
			set[path] = true
		}
	}
	return set
}

func pkgIsMain(file *ast.File) bool { return file.Name.Name == "main" }

// isInitFunc reports whether a function is package initialisation code. The
// language exempts it: a package variable may be set there and nowhere else.
func isInitFunc(name string) bool {
	return name == "init" || strings.HasPrefix(name, "init")
}

// rootIdent returns the identifier at the base of an expression that names a
// variable: x, x.f, x[i], *x, x.f[i].g all reduce to x.
func rootIdent(e ast.Expr) *ast.Ident {
	for {
		switch v := e.(type) {
		case *ast.Ident:
			return v
		case *ast.SelectorExpr:
			e = v.X
		case *ast.IndexExpr:
			e = v.X
		case *ast.StarExpr:
			e = v.X
		case *ast.ParenExpr:
			e = v.X
		case *ast.SliceExpr:
			e = v.X
		case *ast.TypeAssertExpr:
			e = v.X
		default:
			return nil
		}
	}
}

// sliceMutators are the builtins that write their first argument.
var sliceMutators = map[string]bool{"push": true, "put": true, "pop": true, "resize": true}

// checkGlobalWrites rejects a write to a package-level variable outside package
// initialisation. Every package variable is thread-local in Moxie and immutable
// outside init(): a write after init changes one domain's copy while every other
// domain keeps the value it was born with, so the same declaration would mean two
// different things depending on who reads it. That is why it is a language error
// rather than a convention, and it is why a package's variables are read-only to
// every package that imports it.
func checkGlobalWrites(fset *token.FileSet, file *ast.File, info *types.Info) []string {
	var bad []string
	// pkgVarObj returns the package-scope variable an identifier names.
	pkgVarObj := func(id *ast.Ident) *types.Var {
		obj, ok := info.ObjectOf(id).(*types.Var)
		if !ok || obj.Pkg() == nil {
			return nil
		}
		if obj.Parent() != obj.Pkg().Scope() {
			return nil
		}
		return obj
	}
	// writesStorage reports whether writing through this expression changes the
	// variable's OWN storage. `x = v` always does. `x.f = v` and `x[i] = v` do
	// only when x is a value: a pointer, slice or map header names storage the
	// variable points at, and mutating what it points at is the escape the
	// language gives a package for state it must build after init.
	writesStorage := func(lhs ast.Expr, id *ast.Ident) bool {
		obj := pkgVarObj(id)
		if obj == nil {
			return false
		}
		if lhs == ast.Expr(id) {
			return true
		}
		switch obj.Type().Underlying().(type) {
		case *types.Pointer, *types.Slice, *types.Map:
			return false
		}
		return true
	}
	report := func(pos token.Pos, name string) {
		bad = append(bad, fmt.Sprintf("%s: write to package variable %s outside init", fset.Position(pos), name))
	}
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || isInitFunc(fd.Name.Name) {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.AssignStmt:
				for _, lhs := range v.Lhs {
					if id := rootIdent(lhs); id != nil && writesStorage(lhs, id) {
						report(id.Pos(), id.Name)
					}
				}
			case *ast.IncDecStmt:
				if id := rootIdent(v.X); id != nil && writesStorage(v.X, id) {
					report(id.Pos(), id.Name)
				}
			case *ast.CallExpr:
				id, ok := v.Fun.(*ast.Ident)
				if !ok || !sliceMutators[id.Name] || len(v.Args) == 0 {
					return true
				}
				// push(x, v) rebinds x's header when x is the variable itself;
				// push(p.f, v) through a pointer mutates the pointee.
				if a := rootIdent(v.Args[0]); a != nil && writesStorage(v.Args[0], a) {
					report(a.Pos(), a.Name)
				}
			}
			return true
		})
	}
	return bad
}

// pruneUnusedImports drops imports whose package name no longer appears as a
// selector qualifier. Rewrites can remove the only use (unsafe casts,
// converted calls), and Go rejects the unused import.
// stripRuntimeDirectives removes //go: pragmas that only the Go toolchain's
// own runtime is allowed to use. They describe a runtime the transpiled
// program does not have, and the Go compiler rejects them outside stdlib
// (or, for linkname, they point at symbols that do not exist here).
func stripRuntimeDirectives(file *ast.File) {
	drop := []string{
		"//go:uintptrkeepalive", "//go:nosplit", "//go:nowritebarrier",
		"//go:nowritebarrierrec", "//go:yeswritebarrierrec", "//go:systemstack",
		"//go:linkname", "//go:noescape", "//go:norace", "//go:uintptrescapes",
		"//go:notinheap", "//go:registerparams", "//go:noinline",
	}
	keep := func(text string) bool {
		for _, d := range drop {
			if strings.HasPrefix(text, d) {
				return false
			}
		}
		return true
	}
	filter := func(groups []*ast.CommentGroup) []*ast.CommentGroup {
		var out []*ast.CommentGroup
		for _, g := range groups {
			var list []*ast.Comment
			for _, c := range g.List {
				if keep(c.Text) {
					list = append(list, c)
				}
			}
			if len(list) > 0 {
				g.List = list
				out = append(out, g)
			}
		}
		return out
	}
	file.Comments = filter(file.Comments)
	file.Doc = nil
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			d.Doc = nil
		case *ast.GenDecl:
			// An embed directive lives in the doc comment and Go requires it
			// there; everything else is dropped.
			if d.Doc != nil && docHasEmbed(d.Doc) {
				continue
			}
			d.Doc = nil
			for _, spec := range d.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					vs.Doc = nil
				}
			}
		}
	}
	for _, decl := range file.Decls {
		_ = decl
	}
}

// fillBodylessFuncs gives a declared-but-unimplemented function a body. These
// are //:linkname targets provided by the Moxie runtime; the transpiled
// program has no such runtime, so the few with a defined host behaviour get an
// implementation and the rest fail loud when called.
func fillBodylessFuncs(file *ast.File) (needsRun bool) {
	filledRand := false
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body != nil {
			continue
		}
		if fd.Doc != nil {
			skip := false
			for _, c := range fd.Doc.List {
				// A wasmimport function is a declaration by contract; a body
				// makes the directive illegal. An exported one is provided
				// from outside.
				if strings.HasPrefix(c.Text, "//export ") || strings.HasPrefix(c.Text, "//go:wasmimport") {
					skip = true
				}
			}
			if skip {
				continue
			}
		}
		var body []ast.Stmt
		switch fd.Name.Name {
		case "Syscall6":
			// internal/runtime/syscall's entry is an assembly file in Moxie; on
			// the Go target the Go runtime's syscall entry is the same call.
			var args []ast.Expr
			if fd.Type.Params != nil {
				for _, f := range fd.Type.Params.List {
					for _, n := range f.Names {
						args = append(args, ast.NewIdent(n.Name))
					}
				}
			}
			var res []string
			if fd.Type.Results != nil {
				for _, f := range fd.Type.Results.List {
					for _, n := range f.Names {
						res = append(res, n.Name)
					}
				}
			}
			if len(args) == 7 && len(res) == 3 {
				needsRun = true
				body = []ast.Stmt{
					&ast.AssignStmt{
						Lhs: []ast.Expr{ast.NewIdent("__moxie_r1"), ast.NewIdent("__moxie_r2"), ast.NewIdent("__moxie_err")},
						Tok: token.DEFINE,
						Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{
							X:   ast.NewIdent("moxierun"),
							Sel: ast.NewIdent("Syscall6"),
						}, Args: args}},
					},
					&ast.ReturnStmt{Results: []ast.Expr{
						ast.NewIdent("__moxie_r1"),
						ast.NewIdent("__moxie_r2"),
						ast.NewIdent("__moxie_err"),
					}},
				}
			}
		case "runtime_entersyscall", "runtime_exitsyscall":
			// The Go runtime does its own syscall accounting; the Moxie
			// runtime hooks have nothing to do.
			body = nil
		case "runtimeSetenv", "runtimeUnsetenv":
			// The host owns the process environment: the linkname delegates to
			// the runtime, which calls Go's os. The parameters go through the
			// ordinary reference rewrite, so the identifiers are the headers.
			fn := "Setenv"
			if fd.Name.Name == "runtimeUnsetenv" {
				fn = "Unsetenv"
			}
			var args []ast.Expr
			for _, f := range fd.Type.Params.List {
				for _, nm := range f.Names {
					args = append(args, ast.NewIdent(nm.Name))
				}
			}
			body = []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent(fn)},
				Args: args,
			}}}
		case "runtime_rand":
			body = []ast.Stmt{
				&ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent("__moxie_rand_state")},
					Tok: token.XOR_ASSIGN,
					Rhs: []ast.Expr{&ast.BinaryExpr{X: ast.NewIdent("__moxie_rand_state"), Op: token.SHL, Y: ast.NewIdent("13")}},
				},
				&ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent("__moxie_rand_state")},
					Tok: token.XOR_ASSIGN,
					Rhs: []ast.Expr{&ast.BinaryExpr{X: ast.NewIdent("__moxie_rand_state"), Op: token.SHR, Y: ast.NewIdent("7")}},
				},
				&ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent("__moxie_rand_state")},
					Tok: token.XOR_ASSIGN,
					Rhs: []ast.Expr{&ast.BinaryExpr{X: ast.NewIdent("__moxie_rand_state"), Op: token.SHL, Y: ast.NewIdent("17")}},
				},
				&ast.ReturnStmt{Results: []ast.Expr{ast.NewIdent("__moxie_rand_state")}},
			}
		default:
			body = []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
				Fun: ast.NewIdent("panic"),
				Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING,
					Value: strconv.Quote("mxtogo: linkname " + fd.Name.Name + " is not implemented")}},
			}}}
		}
		fd.Body = &ast.BlockStmt{List: body}
		if fd.Name.Name == "runtime_rand" {
			filledRand = true
		}
	}
	if filledRand {
		file.Decls = append(file.Decls, &ast.GenDecl{
			Tok: token.VAR,
			Specs: []ast.Spec{&ast.ValueSpec{
				Names:  []*ast.Ident{ast.NewIdent("__moxie_rand_state")},
				Type:   ast.NewIdent("uint64"),
				Values: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: "88172645463325252"}},
			}},
		})
	}
	return needsRun
}

func pruneUnusedImports(fset *token.FileSet, file *ast.File, info *types.Info) {
	used := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok {
			used[id.Name] = true
		}
		return true
	})
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		for _, spec := range gd.Specs {
			is, ok := spec.(*ast.ImportSpec)
			if !ok {
				continue
			}
			path := strings.Trim(is.Path.Value, "\"")
			name := path[strings.LastIndex(path, "/")+1:]
			if is.Name != nil {
				name = is.Name.Name
			} else if pn, ok := info.Implicits[is].(*types.PkgName); ok {
				name = pn.Imported().Name()
			}
			if !used[name] {
				astutil.DeleteImport(fset, file, path)
			}
		}
	}
}

// fixPointerMethodCalls gives a non-addressable receiver a temp. Moxie method
// receivers are pointers and may be called on any value; Go requires the
// receiver to be addressable for a pointer method.
func fixPointerMethodCalls(file *ast.File, info *types.Info) {
	for sweep := 0; sweep < 10000; sweep++ {
		changed := false
		astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
			n, ok := c.Node().(*ast.CallExpr)
			if !ok || changed {
				return true
			}
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			var sig *types.Signature
			if selInfo, ok := info.Selections[sel]; ok && selInfo.Kind() == types.MethodVal {
				s, ok := selInfo.Obj().Type().(*types.Signature)
				if !ok {
					return true
				}
				sig = s
			} else if obj, ok := info.ObjectOf(sel.Sel).(*types.Func); ok {
				s, ok := obj.Type().(*types.Signature)
				if !ok {
					return true
				}
				sig = s
			} else {
				return true
			}
			if sig == nil || sig.Recv() == nil {
				return true
			}
			if _, ptr := sig.Recv().Type().(*types.Pointer); !ptr {
				return true
			}
			if addressableExpr(sel.X, info) {
				return true
			}
			tmp := ast.NewIdent("__moxie_recv")
			call := &ast.CallExpr{
				Fun:      &ast.SelectorExpr{X: ast.NewIdent(tmp.Name), Sel: sel.Sel},
				Args:     n.Args,
				Ellipsis: n.Ellipsis,
			}
			body := []ast.Stmt{&ast.AssignStmt{
				Lhs: []ast.Expr{tmp},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{sel.X},
			}}
			ft := &ast.FuncType{Params: &ast.FieldList{}}
			if t := info.TypeOf(n); t != nil && t != types.Typ[types.Invalid] {
				cur := file.Name.Name
				keepString := sel.Sel.Name == "String" || sel.Sel.Name == "Error"
				if tuple, ok := t.(*types.Tuple); ok {
					if tuple.Len() == 0 {
						body = append(body, &ast.ExprStmt{X: call})
					} else {
						var res []*ast.Field
						for i := 0; i < tuple.Len(); i++ {
							e := typeToExpr(tuple.At(i).Type(), cur, keepString)
							if e == nil {
								return true
							}
							fixQualifier(e, file, info)
							res = append(res, &ast.Field{Type: e})
						}
						ft.Results = &ast.FieldList{List: res}
						body = append(body, &ast.ReturnStmt{Results: []ast.Expr{call}})
					}
				} else if e := typeToExpr(t, cur, keepString); e != nil {
					// A result type that is a named, unexported type from
					// another package cannot be written down in Go. The value
					// still is that type, so the closure returns the underlying
					// type and converts.
					conv := ast.Expr(nil)
					if named, ok := t.(*types.Named); ok {
						obj := named.Obj()
						if !obj.Exported() && obj.Pkg() != nil && obj.Pkg().Name() != cur {
							if ue := typeToExpr(named.Underlying(), cur, keepString); ue != nil {
								e = ue
								conv = ue
							}
						}
					}
					fixQualifier(e, file, info)
					ft.Results = &ast.FieldList{List: []*ast.Field{{Type: e}}}
					ret := ast.Expr(call)
					if conv != nil {
						ret = &ast.CallExpr{Fun: conv, Args: []ast.Expr{call}}
					}
					body = append(body, &ast.ReturnStmt{Results: []ast.Expr{ret}})
				} else {
					return true
				}
			} else {
				body = append(body, &ast.ExprStmt{X: call})
			}
			c.Replace(&ast.CallExpr{Fun: &ast.FuncLit{Type: ft, Body: &ast.BlockStmt{List: body}}})
			changed = true
			return false
		})
		if !changed {
			return
		}
	}
}

// fixQualifier rewrites a package qualifier to the local name this file uses for
// that package. A file may import the same package name under an alias that
// does not collide, and a type expression built from the type object alone can
// only see the package's own name.
func fixQualifier(e ast.Expr, file *ast.File, info *types.Info) {
	alias := map[string]string{}
	paths := map[string]string{}
	for _, spec := range file.Imports {
		if spec.Name == nil {
			continue
		}
		obj, ok := info.Defs[spec.Name].(*types.PkgName)
		if !ok || obj.Imported() == nil {
			continue
		}
		alias[obj.Imported().Name()] = spec.Name.Name
		paths[spec.Name.Name] = obj.Imported().Path()
	}
	if len(alias) == 0 {
		return
	}
	ast.Inspect(e, func(n ast.Node) bool {
		se, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := se.X.(*ast.Ident)
		if !ok {
			return true
		}
		if local, ok := alias[id.Name]; ok {
			id.Name = local
		}
		return true
	})
}

// exprTypeOf resolves the type of an expression an earlier pass may have
// rewritten: a node created after type checking has no entry in the info maps,
// but a conversion names its type and a wrapper copies its argument's type.
func exprTypeOf(e ast.Expr, info *types.Info) types.Type {
	if t := info.TypeOf(e); t != nil {
		return t
	}
	ce, ok := e.(*ast.CallExpr)
	if !ok {
		return nil
	}
	if id, ok := ce.Fun.(*ast.Ident); ok && len(ce.Args) == 1 {
		if tn, ok := info.Uses[id].(*types.TypeName); ok {
			return tn.Type()
		}
	}
	if sel, ok := ce.Fun.(*ast.SelectorExpr); ok {
		if fn, ok := info.ObjectOf(sel.Sel).(*types.Func); ok {
			if sig, ok := fn.Type().(*types.Signature); ok && sig.Results().Len() >= 1 {
				return sig.Results().At(0).Type()
			}
		}
		if len(ce.Args) == 1 {
			return exprTypeOf(ce.Args[0], info)
		}
	}
	return nil
}

// pointerInterfaceReturns handles a returned value whose interface method set
// is satisfied only through a pointer receiver. Moxie method receivers are
// pointers, so a value that implements an interface there does not implement it
// in Go; the value is copied to a local and the local's address is returned.
func pointerInterfaceReturns(file *ast.File, info *types.Info) {
	cur := file.Name.Name
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Type.Results == nil {
			continue
		}
		var flat []types.Type
		for _, f := range fd.Type.Results.List {
			n := len(f.Names)
			if n == 0 {
				n = 1
			}
			t := info.TypeOf(f.Type)
			for k := 0; k < n; k++ {
				flat = append(flat, t)
			}
		}
		if len(flat) == 0 {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			ret, ok := n.(*ast.ReturnStmt)
			if !ok || len(ret.Results) != len(flat) {
				return true
			}
			for i, r := range ret.Results {
				rt := flat[i]
				if rt == nil {
					continue
				}
				iface, ok := rt.Underlying().(*types.Interface)
				if !ok || iface.NumMethods() == 0 {
					continue
				}
				xt := exprTypeOf(r, info)
				if xt == nil || goImplements(xt, iface) {
					continue
				}
				if _, isPtr := xt.Underlying().(*types.Pointer); isPtr || !goImplements(types.NewPointer(xt), iface) {
					continue
				}
				ifaceExpr := typeToExpr(rt, cur, false)
				if ifaceExpr == nil {
					continue
				}
				tmp := ast.NewIdent("__moxie_iface")
				ret.Results[i] = &ast.CallExpr{Fun: &ast.FuncLit{
					Type: &ast.FuncType{Results: &ast.FieldList{List: []*ast.Field{{Type: ifaceExpr}}}},
					Body: &ast.BlockStmt{List: []ast.Stmt{
						&ast.AssignStmt{Lhs: []ast.Expr{tmp}, Tok: token.DEFINE, Rhs: []ast.Expr{r}},
						&ast.ReturnStmt{Results: []ast.Expr{&ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(tmp.Name)}}},
					}},
				}}
			}
			return true
		})
	}
}

// goImplements reports Go's method-set rule for an interface: a method whose
// receiver is a pointer is not in the value's method set. The patched go/types
// follows Moxie's wider rule, so types.Implements cannot answer this.
func goImplements(t types.Type, iface *types.Interface) bool {
	_, isPtr := t.Underlying().(*types.Pointer)
	for i := 0; i < iface.NumMethods(); i++ {
		m := iface.Method(i)
		obj, _, _ := types.LookupFieldOrMethod(t, false, m.Pkg(), m.Name())
		fn, ok := obj.(*types.Func)
		if !ok {
			return false
		}
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.Recv() == nil {
			return false
		}
		if _, ptr := sig.Recv().Type().(*types.Pointer); ptr && !isPtr {
			return false
		}
	}
	return true
}

// fixInterfaceValues takes the address of an addressable value passed where an
// interface is required and only the pointer satisfies it. Moxie method
// receivers are pointers, so a value whose methods include the interface does
// not implement it under Go's method-set rules.
func (em *emitter) fixInterfaceValues(file *ast.File, info *types.Info) {
	takeAddr := func(e ast.Expr, want types.Type) ast.Expr {
		if want == nil {
			return e
		}
		iface, ok := want.Underlying().(*types.Interface)
		if !ok || iface.NumMethods() == 0 {
			return e
		}
		at := info.TypeOf(e)
		if at == nil {
			return e
		}
		if _, isPtr := at.Underlying().(*types.Pointer); isPtr {
			return e
		}
		// Moxie type-checks a value as satisfying an interface whose method is
		// declared on a pointer receiver; Go does not. Take the address when a
		// method the interface requires is emitted with a pointer receiver.
		needsPtr := false
		for i := 0; i < iface.NumMethods(); i++ {
			m := iface.Method(i)
			if m.Name() == "String" || m.Name() == "Error" {
				// These are emitted as value receivers where possible (see
				// valueReceivers), so the value already satisfies them.
				continue
			}
			obj, _, _ := types.LookupFieldOrMethod(at, false, m.Pkg(), m.Name())
			fn, ok := obj.(*types.Func)
			if !ok {
				continue
			}
			sig, ok := fn.Type().(*types.Signature)
			if !ok || sig.Recv() == nil {
				continue
			}
			if _, ptr := sig.Recv().Type().(*types.Pointer); ptr {
				needsPtr = true
			}
		}
		if _, isIface := want.Underlying().(*types.Interface); isIface && isFmtStringer(want) {
			if isTextish(at) {
				return &ast.CallExpr{Fun: em.runSel("AsStringer"), Args: []ast.Expr{e}}
			}
			if b, ok := at.Underlying().(*types.Basic); ok {
				if fn := stringerFor(b.Kind()); fn != "" {
					return &ast.CallExpr{Fun: em.runSel(fn), Args: []ast.Expr{e}}
				}
			}
			// Every Moxie type has a String, composites included, and fmt takes Stringers.
			// The generated Go has no method on a slice or a map, so the value is wrapped in
			// the runtime renderer that walks it.
			if multiValueExpr(e, em.info) {
				// Several results, not one value: t.Log(f()) is Go's expansion of the tuple.
				return e
			}
			if w := compositeStringer(em.runSel, e, at); w != nil {
				return w
			}
		}
		if !needsPtr {
			return e
		}
		if id, ok := e.(*ast.Ident); ok {
			return &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(id.Name)}
		}
		// A non-addressable expression (a call result) needs a temp for the
		// address to have a stable home.
		wantExpr := typeToExpr(want, file.Name.Name, false)
		if wantExpr == nil {
			return e
		}
		tmp := ast.NewIdent("__moxie_iface_tmp")
		return &ast.CallExpr{Fun: &ast.FuncLit{
			Type: &ast.FuncType{Params: &ast.FieldList{}, Results: &ast.FieldList{List: []*ast.Field{{Type: wantExpr}}}},
			Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent(tmp.Name)}, Tok: token.DEFINE, Rhs: []ast.Expr{e}},
				&ast.ReturnStmt{Results: []ast.Expr{&ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(tmp.Name)}}},
			}},
		}}
	}
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		call, ok := c.Node().(*ast.CallExpr)
		if !ok {
			return true
		}
		sig := sigOf(info.TypeOf(call.Fun))
		if sig == nil {
			var obj types.Object
			switch fn := call.Fun.(type) {
			case *ast.Ident:
				obj = info.ObjectOf(fn)
			case *ast.SelectorExpr:
				obj = info.ObjectOf(fn.Sel)
			}
			if obj != nil {
				sig = sigOf(obj.Type())
			}
		}
		if sig == nil {
			return true
		}
		// The fmt shim takes ...any, so a numeric argument must stay a number
		// for a %d verb; Moxie's fmt takes ...Stringer only because it has no
		// any.
		if sel, ok := callFun(call.Fun).(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "fmt" {
				switch sel.Sel.Name {
				case "Printf", "Sprintf", "Fprintf", "Errorf", "Appendf":
					return true
				}
			}
		}
		params := sig.Params()
		for i := range call.Args {
			if call.Ellipsis.IsValid() && i == len(call.Args)-1 {
				// A spread passes the elements themselves, not one value to coerce.
				continue
			}
			var want types.Type
			if sig.Variadic() && i >= params.Len()-1 {
				slice, ok := params.At(params.Len() - 1).Type().(*types.Slice)
				if !ok {
					continue
				}
				want = slice.Elem()
			} else if i < params.Len() {
				want = params.At(i).Type()
			}
			call.Args[i] = takeAddr(call.Args[i], want)
		}
		return true
	})
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		as, ok := c.Node().(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i := range as.Lhs {
			want := info.TypeOf(as.Lhs[i])
			as.Rhs[i] = takeAddr(as.Rhs[i], want)

		}
		return true
	})

	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Type.Results == nil {
			continue
		}
		var results []types.Type
		for _, f := range fd.Type.Results.List {
			n := len(f.Names)
			if n == 0 {
				n = 1
			}
			for i := 0; i < n; i++ {
				results = append(results, info.TypeOf(f.Type))
			}
		}
		astutil.Apply(fd.Body, nil, func(c *astutil.Cursor) bool {
			ret, ok := c.Node().(*ast.ReturnStmt)
			if !ok || len(ret.Results) != len(results) {
				return true
			}
			for i := range ret.Results {
				ret.Results[i] = takeAddr(ret.Results[i], results[i])
				ret.Results[i] = namedBasicConv(info, ret.Results[i], results[i], file.Name.Name)
			}
			return true
		})
	}
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		cl, ok := c.Node().(*ast.CompositeLit)
		if !ok {
			return true
		}
		t := info.TypeOf(cl)
		if t == nil {
			return true
		}
		if ptr, ok := t.Underlying().(*types.Pointer); ok {
			t = ptr.Elem()
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			return true
		}
		for i, elt := range cl.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				name, ok := kv.Key.(*ast.Ident)
				if !ok {
					continue
				}
				for j := 0; j < st.NumFields(); j++ {
					if st.Field(j).Name() == name.Name {
						kv.Value = takeAddr(kv.Value, st.Field(j).Type())
						break
					}
				}
			} else if i < st.NumFields() {
				cl.Elts[i] = takeAddr(elt, st.Field(i).Type())
			}
		}
		return true
	})
}

func typeToExpr(t types.Type, curPkg string, keepString bool) ast.Expr {
	if b, ok := t.(*types.Basic); ok && b.Kind() == types.String && !keepString {
		return &ast.ArrayType{Elt: ast.NewIdent("byte")}
	}
	// A map Go cannot key is the runtime map, and this path builds its type after
	// rewriteCustomMapTypes has run over the file's own map types: a declaration
	// synthesised here has to use the same spelling.
	if _, custom := customMap(t); custom {
		if mt, ok := t.Underlying().(*types.Map); ok {
			return &ast.StarExpr{X: &ast.IndexListExpr{
				X:       &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Map")},
				Indices: []ast.Expr{typeToExpr(mt.Key(), curPkg, false), typeToExpr(mt.Elem(), curPkg, false)},
			}}
		}
	}
	s := types.TypeString(t, func(p *types.Package) string {
		if p.Name() == curPkg {
			return ""
		}
		return p.Name()
	})
	e, err := parser.ParseExpr(s)
	if err != nil {
		return nil
	}
	return e
}

func addressableExpr(e ast.Expr, info *types.Info) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return true
	case *ast.StarExpr:
		return true
	case *ast.ParenExpr:
		return addressableExpr(x.X, info)
	case *ast.IndexExpr:
		t := info.TypeOf(x.X)
		if t == nil {
			return false
		}
		switch t.Underlying().(type) {
		case *types.Slice, *types.Array:
			return true
		}
		return false
	case *ast.SelectorExpr:
		if t := info.TypeOf(x.X); t != nil {
			if _, pkg := t.(*types.Pointer); !pkg {
				if _, named := t.(*types.Named); named {
					return addressableExpr(x.X, info)
				}
			}
		}
		return true
	}
	return false
}

// dropExterns removes bodyless declarations. Their Go bodies are generated
// into the package's host.go.
func dropExterns(file *ast.File) {
	kept := file.Decls[:0]
	for _, decl := range file.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body == nil {
			continue
		}
		kept = append(kept, decl)
	}
	file.Decls = kept
}

func emitFile(fset *token.FileSet, info *types.Info, file *ast.File, outDir string, targets map[string]bool, pTarget string, emitted map[string]bool, natives map[*types.Func]bool, pkgStringers map[string]bool, pkgKeep map[string]bool, rewriteImport func(string) (string, error)) error {
	fixEmbedDirectives(fset, file)
	needRun := fillBodylessFuncs(file)
	dropExterns(file)
	stripRuntimeDirectives(file)
	dropImpossibleTypeCases(file, info)
	pointerTypeSwitchCases(file, info)

	if bad := checkGlobalWrites(fset, file, info); len(bad) > 0 {
		return errors.New(strings.Join(bad, "; "))
	}
	rewriteCustomMapTypes(file, info)
	lower(file, info, targets)
	e := &emitter{fset: fset, info: info, targets: targets, target: pTarget, emitted: emitted, natives: natives, stringVars: map[*types.Var]bool{}, goStringVar: map[*types.Var]bool{}, keepTypes: pkgKeep, forLabel: map[ast.Node]string{}, usedLabel: map[string]bool{}, file: file}
	normaliseText(file, e)
	if pTarget != "host" {
		e.rewriteChanOps(file)
	}

	// A mutator used as a statement is an assignment to its first argument, and it has to be
	// rewritten before the walk: the walk folds the call first, after which its first argument
	// is no longer the slice to assign to.
	mutatorStatements(file)
	res := astutil.Apply(file, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.FuncDecl:
			e.fnStack = append(e.fnStack, n)
		case *ast.FuncLit:
			// A literal's bare return belongs to the literal, not to the
			// enclosing declaration; nil marks the scope.
			e.fnStack = append(e.fnStack, nil)
		case *ast.SelectorExpr:
			if e.fmtFuncValue(c, n) {
				return true
			}
		case *ast.ForStmt:
			e.pushLoop(n)
		case *ast.RangeStmt:
			e.pushLoop(n)
			// A range over a map with text keys: the emitted map is a Go map
			// with string keys, so the range variable is a Go string.
			if id, ok := n.Key.(*ast.Ident); ok && id.Name != "_" {
				if t := e.info.TypeOf(n.X); t != nil {
					if m, ok := t.Underlying().(*types.Map); ok {
						if b, ok := m.Key().Underlying().(*types.Basic); ok && b.Kind() == types.String {
							if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
								e.goStringVar[v] = true
							}
						}
					}
				}
			}
			// A range over moxierun.SortedKeys yields Go strings: the emitted
			// map has string keys, and an assignment to the variable must keep
			// that type.
			if call, ok := n.X.(*ast.CallExpr); ok && len(call.Args) == 1 {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "SortedKeys" {
					for _, kv := range []ast.Expr{n.Key, n.Value} {
						if id, ok := kv.(*ast.Ident); ok && id.Name != "_" {
							if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
								e.goStringVar[v] = true
							}
						}
					}
				}
			}
			// A range over a map with text keys: the emitted map is a Go map
			// with string keys, so the range variable is a Go string.
			if id, ok := n.Key.(*ast.Ident); ok && id.Name != "_" {
				if t := e.info.TypeOf(n.X); t != nil {
					if m, ok := t.Underlying().(*types.Map); ok {
						if b, ok := m.Key().Underlying().(*types.Basic); ok && b.Kind() == types.String {
							if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
								e.goStringVar[v] = true
							}
						}
					}
				}
			}
		case *ast.SelectStmt:
			if e.target != "host" {
				e.rewriteSelectBreaks(n)
				for _, st := range n.Body.List {
					cl := st.(*ast.CommClause)
					if cl.Comm != nil {
						astutil.Apply(cl.Comm, nil, func(c *astutil.Cursor) bool { e.rewrite(c); return true })
					}
					astutil.Apply(&ast.BlockStmt{List: cl.Body}, nil, func(c *astutil.Cursor) bool { e.rewrite(c); return true })
				}
				e.chanSeq++
				c.Replace(e.chanSelect(n, e.chanSeq))
				return false
			}
		}
		return true
	}, func(c *astutil.Cursor) bool {
		e.rewrite(c)
		switch n := c.Node().(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			e.fnStack = e.fnStack[:len(e.fnStack)-1]
		case *ast.ForStmt, *ast.RangeStmt:
			e.popLoop(c, n)
		}
		return true
	})
	if len(e.errs) > 0 {
		return errors.New(strings.Join(e.errs, "; "))
	}
	// Statements the rewrite generated (range lowering, statement-form mutations) are only
	// visible to a pass that runs after it, so these follow the walk - once per file. They
	// were inside the callback above, so each ran on every node while the outer walk was
	// still going: quadratic, and on a comparison whose type it kept re-wrapping, endless.
	// Order matters, and once each is not enough on its own: the range pass synthesises
	// assignments whose operand needs converting, so the conversion pass runs after it. Each
	// pass is idempotent, so running the pair twice costs little and catches what the other
	// introduced.
	namedBasicRange(info, file)
	namedBasicConvPass(info, file)
	namedBasicCompare(info, file)
	wrapStringerElements(info, file)
	node, ok := res.(*ast.File)
	if !ok {
		return errors.New("rewrite did not produce a file")
	}
	if pTarget != "host" && pkgIsMain(node) {
		renameMain(node)
	}
	fixGoKeywords(node, info)
	fixPointerMethodCalls(node, info)
	e.pointerAsserts(node)
	rewriteRawTypeCasts(node)
	wrapDescriptorArgs(node, info, e)
	fixUnsafePointerArgs(node, info)
	addUnusedGuards(node, info)
	addAssignGuards(node)
	addStringers(node, pkgStringers)
	valueReceivers(node, info)
	e.fixInterfaceValues(node, info)
	pointerInterfaceReturns(node, info)
	wrapInterfaceReturns(node)
	addFatalReturn(node)
	// Last, because the pass synthesises nodes the type checker never saw and
	// every type-directed pass above reads info.TypeOf on what it finds.
	e.refParams(node)
	if len(e.deferredSelects) > 0 {
		astutil.Apply(node, nil, func(c *astutil.Cursor) bool {
			if n, ok := c.Node().(*ast.SelectStmt); ok && e.deferredSelects[n] {
				e.lowerSelect(c, n)
			}
			return true
		})
		e.deferredSelects = nil
	}
	if e.usesRun || usesRuntime(node) {
		astutil.AddImport(fset, node, outputModule+"/moxierun")
	}
	if needRun {
		astutil.AddImport(fset, node, outputModule+"/moxierun")
	}
	if e.usesReflect {
		astutil.AddImport(fset, node, "reflect")
	}
	pruneUnusedImports(fset, node, info)
	for _, spec := range node.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return fmt.Errorf("import %s: %w", spec.Path.Value, err)
		}
		if path == outputModule+"/moxierun" {
			continue
		}
		np, err := rewriteImport(path)
		if err != nil {
			return err
		}
		spec.Path.Value = strconv.Quote(np)
	}

	var buf bytes.Buffer
	// printer.SourcePos writes a //line directive wherever the emitted position stops following
	// the source, which is the only accurate way to map the output: the emitter collapses
	// one-line blocks, drops blank lines and expands declarations, so the emitted line numbers
	// drift from the source by an amount that differs per function and per statement. A single
	// directive per function (what mapSourceLines did) left everything after the first statement
	// reporting a line that the drift decided - runtime.Caller said 73 for a call at 69.
	cfg := printer.Config{
		Mode:     printer.UseSpaces | printer.TabIndent | printer.SourcePos,
		Tabwidth: 8,
	}
	if err := cfg.Fprint(&buf, fset, node); err != nil {
		return err
	}
	out := buf.Bytes()
	base := filepath.Base(fset.Position(file.Pos()).Filename)
	// Go treats a _test.go file as test-only and leaves it out of the build; a
	// Moxie _test.mx file is ordinary source that the test mode merges into the
	// package, so the emitted name must not collide with that convention.
	if strings.HasSuffix(base, "_test.mx") {
		base = strings.TrimSuffix(base, "_test.mx") + "_test_mx.go"
	} else {
		base = strings.TrimSuffix(base, ".mx") + ".go"
	}
	return os.WriteFile(filepath.Join(outDir, base), out, 0o644)
}

type emitter struct {
	fset        *token.FileSet
	info        *types.Info
	keep        map[*ast.BasicLit]bool
	targets     map[string]bool
	target      string
	emitted     map[string]bool
	natives     map[*types.Func]bool
	stringVars  map[*types.Var]bool
	goStringVar map[*types.Var]bool
	keepTypes   map[string]bool
	fnStack     []*ast.FuncDecl
	forStack    []ast.Node
	forLabel    map[ast.Node]string
	tupleSeq    int
	// deferredSelects are the select statements whose lowering runs after the
	// reference pass, so no pass rewrites a shared arm body afterwards.
	deferredSelects map[*ast.SelectStmt]bool
	usedLabel       map[string]bool
	file            *ast.File
	usesReflect     bool
	labelSeq        int
	usesRun         bool
	chanSeq         int
	errs            []string
}

func (e *emitter) err(pos token.Pos, format string, args ...any) {
	e.errs = append(e.errs, fmt.Sprintf("%s: %s", e.fset.Position(pos), fmt.Sprintf(format, args...)))
}

func (e *emitter) rewrite(c *astutil.Cursor) {
	switch n := c.Node().(type) {
	case *ast.SliceExpr:
		e.reslice(c, n)
		return
	case *ast.ExprStmt:
		call, ok := n.X.(*ast.CallExpr)
		if !ok {
			return
		}
		if e.expandTuple(c, call) {
			return
		}
		if name, ok := identName(call.Fun); ok && name == "__edgealloc" {
			e.edge(c, call)
			return
		}
		fn, ok := e.sliceCall(call)
		if !ok {
			return
		}
		if len(call.Args) < 2 {
			e.err(call.Pos(), "%s takes a slice and a value", fn)
			return
		}
		e.usesRun = true
		c.Replace(&ast.AssignStmt{
			Lhs: []ast.Expr{call.Args[0]},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{call},
		})

	case *ast.CallExpr:
		e.call(c, n)

	case *ast.BinaryExpr:
		if e.typeParamCompare(c, n) {
			return
		}
		e.binary(c, n)

	case *ast.SendStmt:
		e.send(n)

	case *ast.ReturnStmt:
		e.returns(n)

	case *ast.AssignStmt:
		if e.customMapAssign(c, n) {
			return
		}
		e.assign(c, n)

	case *ast.IncDecStmt:
		e.customMapIncDec(c, n)

	case *ast.CompositeLit:
		e.customMapLit(c, n)
		e.compositeText(n)

	case *ast.SelectStmt:
		e.selectStmt(c, n)

	case *ast.RangeStmt:
		e.rangeStmt(c, n)

	case *ast.IndexExpr:
		if e.customMapIndex(c, n) {
			return
		}
		e.mapIndex(n)

	case *ast.SelectorExpr:
		if id, ok := n.X.(*ast.Ident); ok && id.Name == "runtime" && n.Sel.Name == "printRawStackWords" {
			n.Sel = ast.NewIdent("PrintRawStackWords")
		}
		e.methodExpr(n)
	}
}

// tupleAssign converts the results of a multi-result call whose targets are
// text. A function that returns a Go string - a String() or Error() result -
// hands back a string wherever it is used, and only the single-value assignment
// converted it.
//
// Only a statement in a plain block is rewritten: an init statement has no
// slice to insert into and replacing the control statement with a block puts the
// declared names out of the scope that uses them.
func (e *emitter) tupleAssign(c *astutil.Cursor, n *ast.AssignStmt) {
	switch c.Parent().(type) {
	case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
	default:
		// An init statement has no slice to insert into, and a block replacement
		// would put the declared names out of the scope that uses them.
		return
	}
	tup, ok := e.info.TypeOf(n.Rhs[0]).(*types.Tuple)
	if !ok || tup.Len() != len(n.Lhs) {
		return
	}
	need := false
	for i := 0; i < tup.Len(); i++ {
		if b, ok := tup.At(i).Type().Underlying().(*types.Basic); !ok || b.Kind() != types.String {
			continue
		}
		if lt := e.info.TypeOf(n.Lhs[i]); lt != nil && isByteSlice(lt) {
			need = true
		}
	}
	if !need {
		return
	}
	e.tupleSeq++
	names := make([]ast.Expr, len(n.Lhs))
	decls := make([]ast.Expr, len(n.Lhs))
	for i := range n.Lhs {
		name := fmt.Sprintf("__moxie_tup%d_%d", e.tupleSeq, i)
		names[i] = ast.NewIdent(name)
		decls[i] = ast.NewIdent(name)
	}
	c.InsertBefore(&ast.AssignStmt{Lhs: decls, Tok: token.DEFINE, Rhs: []ast.Expr{n.Rhs[0]}})
	out := make([]ast.Expr, len(names))
	for i := range names {
		b, isBasic := tup.At(i).Type().Underlying().(*types.Basic)
		lt := e.info.TypeOf(n.Lhs[i])
		if isBasic && b.Kind() == types.String && lt != nil && isByteSlice(lt) {
			name := fmt.Sprintf("__moxie_tupc%d_%d", e.tupleSeq, i)
			c.InsertBefore(&ast.AssignStmt{
				Lhs: []ast.Expr{ast.NewIdent(name)},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{&ast.CallExpr{
					Fun:  &ast.ArrayType{Elt: ast.NewIdent("byte")},
					Args: []ast.Expr{names[i]},
				}},
			})
			out[i] = ast.NewIdent(name)
			continue
		}
		out[i] = names[i]
	}
	n.Rhs = out
}

// compositeText converts Go-string values in a struct literal to text where
// the field is []byte.
// fieldTextKind reports whether a struct field is emitted as []byte (1),
// Go string (-1), or unknown (0), by reading the declaration in the file being
// emitted. The declaration has already been through text rewriting, so it is
// the authoritative emitted type.
func (e *emitter) fieldTextKind(typeName, fieldName string) int {
	if e.file == nil || typeName == "" {
		return 0
	}
	for _, decl := range e.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != typeName {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return 0
			}
			for _, f := range st.Fields.List {
				for _, n := range f.Names {
					if n.Name != fieldName {
						continue
					}
					if at, ok := f.Type.(*ast.ArrayType); ok {
						if id, ok := at.Elt.(*ast.Ident); ok && id.Name == "byte" {
							return 1
						}
					}
					if id, ok := f.Type.(*ast.Ident); ok && id.Name == "string" {
						return -1
					}
					return 0
				}
				if len(f.Names) == 0 {
					if at, ok := f.Type.(*ast.ArrayType); ok {
						if id, ok := at.Elt.(*ast.Ident); ok && id.Name == "byte" {
							return 1
						}
					}
				}
			}
		}
	}
	return 0
}

func (e *emitter) compositeText(n *ast.CompositeLit) {
	t := e.info.TypeOf(n)
	if t == nil {
		return
	}
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		t = ptr.Elem()
	}
	generic := false
	typeName := ""
	if named, ok := t.(*types.Named); ok {
		typeName = named.Obj().Name()
		if named.TypeArgs() != nil && named.TypeArgs().Len() > 0 {
			generic = true
		}
	}
	if mp, ok := t.Underlying().(*types.Map); ok {
		// A Go map key is a string; a Moxie text key is []byte.
		if b, ok := mp.Key().Underlying().(*types.Basic); ok && b.Kind() == types.String {
			for i, elt := range n.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if kt := e.info.TypeOf(kv.Key); kt != nil && isByteSlice(kt) {
					kv.Key = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{kv.Key}}
				}
				n.Elts[i] = kv
			}
			return
		}
	}
	if sl, ok := t.Underlying().(*types.Slice); ok {
		// An element that implements the interface only through a pointer is
		// stored as its address, exactly as a call argument is.
		if iface, ok := sl.Elem().Underlying().(*types.Interface); ok && iface.NumMethods() > 0 {
			for i, elt := range n.Elts {
				et := e.info.TypeOf(elt)
				if et == nil || goImplements(et, iface) {
					continue
				}
				if _, isPtr := et.Underlying().(*types.Pointer); !isPtr && goImplements(types.NewPointer(et), iface) {
					if _, isLit := elt.(*ast.CompositeLit); isLit {
						n.Elts[i] = &ast.UnaryExpr{Op: token.AND, X: elt}
					}
				}
			}
		}
		_ = sl
		elemText := false
		if at, ok := n.Type.(*ast.ArrayType); ok {
			if id, ok := at.Elt.(*ast.Ident); ok && id.Name == "byte" {
				elemText = true
			}
			if inner, ok := at.Elt.(*ast.ArrayType); ok {
				if id, ok := inner.Elt.(*ast.Ident); ok && id.Name == "byte" {
					elemText = true
				}
			}
		}
		if elemText {
			for i, elt := range n.Elts {
				n.Elts[i] = e.asBytes(elt)
			}
		}
		return
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return
	}
	for i, elt := range n.Elts {
		kv, isKV := elt.(*ast.KeyValueExpr)
		var ft types.Type
		if isKV {
			name, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			for j := 0; j < st.NumFields(); j++ {
				if st.Field(j).Name() == name.Name {
					ft = st.Field(j).Type()
					break
				}
			}
		} else if i < st.NumFields() {
			ft = st.Field(i).Type()
		}
		if ft == nil {
			continue
		}
		text := false
		if sl, ok := ft.Underlying().(*types.Slice); ok {
			if eb, ok := sl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.Uint8 {
				text = true
			}
		}
		if b, ok := ft.Underlying().(*types.Basic); ok && b.Kind() == types.String && e.keepTypes[typeName] {
			// A kept struct field is a Go string; the value is Moxie text.
			if isKV {
				kv.Value = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{kv.Value}}
			} else {
				n.Elts[i] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Elts[i]}}
			}
			continue
		}
		if named, ok := ft.(*types.Named); ok {
			if b, ok := named.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				val := elt
				if isKV {
					val = kv.Value
				}
				conv := &ast.CallExpr{Fun: ast.NewIdent(named.Obj().Name()), Args: []ast.Expr{
					&ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{val}},
				}}
				if isKV {
					kv.Value = conv
				} else {
					n.Elts[i] = conv
				}
				continue
			}
		}
		if !text && !generic {
			if b, ok := ft.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				if _, isParam := ft.(*types.TypeParam); !isParam {
					fieldName := ""
					if isKV {
						if id, ok := kv.Key.(*ast.Ident); ok {
							fieldName = id.Name
						}
					}
					switch e.fieldTextKind(typeName, fieldName) {
					case 1:
						text = true
					case -1:
						text = false
					default:
						text = true
					}
				}
			}
		}
		if text {
			if isKV {
				kv.Value = e.asBytes(kv.Value)
			} else {
				n.Elts[i] = e.asBytes(elt)
			}
		}
	}
}

// send copies a reference-bearing value into the channel, as the codec does.
func (e *emitter) send(n *ast.SendStmt) {
	if !needsClone(e.info.TypeOf(n.Value)) {
		return
	}
	n.Value = &ast.CallExpr{Fun: e.runSel("Clone"), Args: []ast.Expr{n.Value}}
}

// typeParamCompare rewrites == and != on a type parameter to Moxie equality.
// Go's == does not accept a slice type parameter, and Moxie compares slices by
// content.
func (e *emitter) typeParamCompare(c *astutil.Cursor, n *ast.BinaryExpr) bool {
	if n.Op != token.EQL && n.Op != token.NEQ {
		return false
	}
	if _, ok := e.info.TypeOf(n.X).(*types.TypeParam); !ok {
		if _, ok := e.info.TypeOf(n.Y).(*types.TypeParam); !ok {
			return false
		}
	}
	var out ast.Expr = &ast.CallExpr{Fun: e.runSel("Equal"), Args: []ast.Expr{n.X, n.Y}}
	if n.Op == token.NEQ {
		out = &ast.UnaryExpr{Op: token.NOT, X: out}
	}
	c.Replace(out)
	return true
}

// textArgs converts text arguments at a call to an emitted Moxie function.
// The callee's parameter is []byte in the output even though go/types calls it
// string, so a Go string such as the result of Error() or String() needs the
// conversion at the boundary.
func (e *emitter) textArgs(n *ast.CallExpr) {
	// `t.Log(f())` where f returns several values is Go's expansion, not one argument that
	// needs converting: wrapping it in AsStringer* turned a call with three results into a call
	// with three arguments, and the wrapper takes one.
	if multiValueArg(n, e.info) {
		return
	}
	var obj types.Object
	switch fn := callFun(n.Fun).(type) {
	case *ast.Ident:
		obj = e.info.ObjectOf(fn)
	case *ast.SelectorExpr:
		obj = e.info.ObjectOf(fn.Sel)
	}
	// The fmt shim takes ...any, so a %d verb needs the number itself, not its
	// String() rendering. Moxie's own fmt takes ...Stringer because it has no
	// any; the shim does not share that constraint. Matched on the callee's
	// spelling as well as its package, because the shim's objects come from the
	// Moxie fmt package.
	if sel, ok := callFun(n.Fun).(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "fmt" {
			switch sel.Sel.Name {
			case "Printf", "Sprintf", "Fprintf", "Errorf", "Appendf":
				// The fmt shim takes ...any so a %d verb gets the number itself, but a
				// composite still has to arrive as something printable: Moxie has no
				// reflection to walk one, so it is rendered here.
				e.wrapFmtComposites(n)
				return
			}
		}
	}
	if fn, ok := obj.(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == "fmt" {
		switch fn.Name() {
		case "Printf", "Sprintf", "Fprintf", "Errorf", "Appendf":
			e.wrapFmtComposites(n)
			return
		}
	}
	var sig *types.Signature
	if fn, ok := obj.(*types.Func); ok && fn.Pkg() != nil {
		if !e.emitted[fn.Pkg().Path()] && fn.Pkg().Path() != "." && fn.Pkg().Name() != "main" {
			return
		}
		sig, _ = fn.Type().(*types.Signature)
	} else {
		if _, builtin := obj.(*types.Builtin); builtin {
			// Builtins have their own lowering; their parameters are not text.
			return
		}
		// A function-typed variable: its signature comes from the expression,
		// and the callee is emitted code, so text arguments need converting.
		sig = sigOf(e.info.TypeOf(callFun(n.Fun)))
	}
	if sig == nil {
		// A call through a function value - a struct field, a variable, an element of a
		// slice - often has no recorded type for the callee expression, but the object it
		// names still carries the signature.
		switch fn := callFun(n.Fun).(type) {
		case *ast.Ident:
			if obj := e.info.ObjectOf(fn); obj != nil {
				sig = sigOf(obj.Type())
			}
		case *ast.SelectorExpr:
			if obj := e.info.ObjectOf(fn.Sel); obj != nil {
				sig = sigOf(obj.Type())
			}
		}
	}
	if sig == nil {
		return
	}
	for i, a := range n.Args {
		if n.Ellipsis.IsValid() && i == len(n.Args)-1 {
			// A spread passes the elements themselves, so no per-value conversion applies to
			// it: the slice is already the parameter's element type.
			continue
		}
		if sig.Variadic() && i >= sig.Params().Len()-1 && !(n.Ellipsis.IsValid() && i == len(n.Args)-1) {
			// The tail element type is what the argument must satisfy. A spread already
			// carries the elements, so it is never rendered as one value.
			if sl, ok := sig.Params().At(sig.Params().Len() - 1).Type().(*types.Slice); ok {
				et := sl.Elem()
				if iface, ok := et.Underlying().(*types.Interface); ok && iface.NumMethods() == 1 {
					if m := iface.Method(0); m.Name() == "String" && m.Type().(*types.Signature).Params().Len() == 0 {
						at := e.info.TypeOf(a)
						if at == nil {
							if id, ok := a.(*ast.Ident); ok {
								if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
									at = v.Type()
								}
							}
						}
						if at != nil {
							errType := types.Universe.Lookup("error").Type()
							if types.Identical(at, errType) || at.String() == "error" {
								n.Args[i] = &ast.CallExpr{Fun: e.runSel("AsErrorStringer"), Args: []ast.Expr{a}}
								e.usesRun = true
								// continue, not return: the remaining arguments still
								// need their own wrapper, and an error in the first
								// position used to leave every later one bare.
								continue
							}
						}
						if isLitCall(a) || (at != nil && (isTextType(at) || isByteSlice(at))) {
							n.Args[i] = &ast.CallExpr{Fun: e.runSel("AsStringer"), Args: []ast.Expr{a}}
							e.usesRun = true
							continue
						}
						if kind, ok := conversionKind(a); ok {
							if fn := stringerFor(kind); fn != "" {
								n.Args[i] = &ast.CallExpr{Fun: e.runSel(fn), Args: []ast.Expr{a}}
								e.usesRun = true
							}
						}
						if w := e.stringerWrap(a, at); w != nil {
							n.Args[i] = w
							e.usesRun = true
						}
					}
				}
			}
			continue
		}
		if i >= sig.Params().Len() {
			return
		}
		pt := sig.Params().At(i).Type()
		at := e.info.TypeOf(a)
		if named, ok := pt.(*types.Named); ok {
			if b, ok := named.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				// A named text type is emitted as a named Go string type; the
				// argument must be converted to that type, not to []byte.
				n.Args[i] = &ast.CallExpr{Fun: ast.NewIdent(named.Obj().Name()), Args: []ast.Expr{
					&ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{a}},
				}}
				continue
			}
		}
		if iface, ok := pt.Underlying().(*types.Interface); ok && iface.NumMethods() == 1 && at != nil {
			// An error has Error() in the Go build; Moxie's fmt takes Stringer
			// and its error type has String too.
			if errType := types.Universe.Lookup("error").Type(); types.Identical(at, errType) || at.String() == "error" {
				n.Args[i] = &ast.CallExpr{Fun: e.runSel("AsErrorStringer"), Args: []ast.Expr{a}}
				e.usesRun = true
				continue
			}
		}
		if iface, ok := pt.Underlying().(*types.Interface); ok && iface.NumMethods() == 1 {
			if m := iface.Method(0); m.Name() == "String" && m.Type().(*types.Signature).Params().Len() == 0 && (isLitCall(a) || (at != nil && (isTextType(at) || isByteSlice(at)))) {
				n.Args[i] = &ast.CallExpr{Fun: e.runSel("AsStringer"), Args: []ast.Expr{a}}
				e.usesRun = true
				continue
			}
			if m := iface.Method(0); m.Name() == "String" && m.Type().(*types.Signature).Params().Len() == 0 {
				if w := e.stringerWrap(a, at); w != nil {
					n.Args[i] = w
					e.usesRun = true
					continue
				}
			}
		}
		if isTextType(pt) || isByteSlice(pt) {
			// A Moxie byte-slice parameter may receive text the emitter kept as
			// a Go string (a String result or a converted binding).
			n.Args[i] = e.asBytes(a)
		}
	}
}

// mixedWidth reports the int/int32 and uint/uint32 pairs: Moxie integers are
// 32-bit and shim APIs written for Go use the platform int.
func mixedWidth(a, b types.BasicKind) bool {
	switch {
	case a == types.Int && b == types.Int32, a == types.Int32 && b == types.Int:
		return true
	case a == types.Uint && b == types.Uint32, a == types.Uint32 && b == types.Uint:
		return true
	}
	return false
}

// goKeywords are reserved in Go and not all of them are reserved in Moxie (a
// spawn target's parameter is called `go` in the test suite). A Moxie identifier
// that Go spells as a keyword is renamed consistently: the object is the key, so
// every use in every file gets the same name.
var goKeywords = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true,
	"for": true, "func": true, "go": true, "goto": true, "if": true,
	"import": true, "interface": true, "map": true, "package": true,
	"range": true, "return": true, "select": true, "struct": true,
	"switch": true, "type": true, "var": true,
}

// reslice lowers s[a:b] to a clamped copy. Moxie emits no bounds check and a
// subslice does not alias its parent, so Go's own slicing is wrong in both
// directions: it panics past the end and it hands back a view.
func (e *emitter) reslice(c *astutil.Cursor, n *ast.SliceExpr) {
	t := e.info.TypeOf(n.X)
	if t == nil {
		return
	}
	if _, ok := t.Underlying().(*types.Slice); !ok {
		return
	}
	lit := func(v int64) ast.Expr { return &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(v, 10)} }
	low := n.Low
	if low == nil {
		low = lit(0)
	}
	// A Go len() is an int; Moxie's is an int32, and so is every index.
	to32 := func(x ast.Expr) ast.Expr { return &ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{x}} }
	high := n.High
	if high == nil {
		high = &ast.CallExpr{Fun: ast.NewIdent("len"), Args: []ast.Expr{n.X}}
	}
	// Reslice is generic over []T, so it hands back the unnamed slice. A slice
	// expression over a named slice keeps the name (`IP` stays `IP`), and the
	// conversion is what preserves it for every later pass.
	finish := func(call ast.Expr) ast.Expr {
		e.info.Types[call] = types.TypeAndValue{Type: t}
		named, ok := types.Unalias(t).(*types.Named)
		if !ok {
			return call
		}
		if _, isSl := named.Underlying().(*types.Slice); !isSl {
			return call
		}
		conv := &ast.CallExpr{Fun: rewriteTypeExpr(e.typeExprIn(t, false)), Args: []ast.Expr{call}}
		e.info.Types[conv] = types.TypeAndValue{Type: t}
		return conv
	}
	if n.Slice3 {
		max := n.Max
		if max == nil {
			max = &ast.CallExpr{Fun: ast.NewIdent("cap"), Args: []ast.Expr{n.X}}
		}
		c.Replace(finish(&ast.CallExpr{Fun: e.runSel("Reslice3"), Args: []ast.Expr{n.X, to32(low), to32(high), to32(max)}}))
		return
	}
	c.Replace(finish(&ast.CallExpr{Fun: e.runSel("Reslice"), Args: []ast.Expr{n.X, to32(low), to32(high)}}))
}

func fixGoKeywords(file *ast.File, info *types.Info) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok || !goKeywords[id.Name] {
			return true
		}
		obj := info.ObjectOf(id)
		if obj == nil || obj.Parent() == nil || obj.Parent() == types.Universe {
			return true
		}
		id.Name = "mx_" + obj.Name()
		return true
	})
}

// fixUnsafePointerArgs addresses a float operand of unsafe.Pointer. Moxie's
// codec reads a float's bits through a pointer; the conversion is a real Go
// mismatch, and a synthetic closure built after the walk never saw the call.
func fixUnsafePointerArgs(file *ast.File, info *types.Info) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		call, ok := c.Node().(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Pointer" {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != "unsafe" {
			return true
		}
		t := info.TypeOf(call.Args[0])
		if t == nil {
			return true
		}
		if b, ok := t.Underlying().(*types.Basic); ok {
			if b.Kind() == types.Float32 || b.Kind() == types.Float64 {
				call.Args[0] = &ast.UnaryExpr{Op: token.AND, X: call.Args[0]}
			}
		}
		return true
	})
}

// wrapDescriptorArgs boxes a descriptor that is passed into an unsafe.Pointer
// parameter. Moxie models a type descriptor as unsafe.Pointer; in Go it is a
// reflect.Type, so the boundary carries a box.
func wrapDescriptorArgs(file *ast.File, info *types.Info, e *emitter) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		call, ok := c.Node().(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		sig, ok := info.TypeOf(call.Fun).(*types.Signature)
		if !ok {
			return true
		}
		for i, a := range call.Args {
			if i >= sig.Params().Len() {
				break
			}
			if bt, ok := sig.Params().At(i).Type().(*types.Basic); !ok || bt.Kind() != types.UnsafePointer {
				continue
			}
			ce, ok := a.(*ast.CallExpr)
			if !ok {
				continue
			}
			sel, ok := ce.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Name != "reflect" || sel.Sel.Name != "TypeOf" {
				continue
			}
			call.Args[i] = &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("TypeDesc")},
				Args: []ast.Expr{a},
			}
			e.usesRun = true
		}
		return true
	})
}

// rewriteRawTypeCasts turns the Moxie descriptor cast `(*_rawType)(x)` into the
// Go helper, which wraps a reflect.Type. Only encoding/asn1 names _rawType.
func rewriteRawTypeCasts(file *ast.File) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		call, ok := c.Node().(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		pe, ok := call.Fun.(*ast.ParenExpr)
		if !ok {
			return true
		}
		star, ok := pe.X.(*ast.StarExpr)
		if !ok {
			return true
		}
		arg := call.Args[0]
		if ce, ok := arg.(*ast.CallExpr); ok {
			if sel, ok := ce.Fun.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "reflect" && sel.Sel.Name == "TypeOf" {
					arg = &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("TypeDesc")},
						Args: []ast.Expr{arg},
					}
				}
			}
		}
		if id, ok := star.X.(*ast.Ident); ok && id.Name == "_rawType" {
			c.Replace(&ast.CallExpr{Fun: ast.NewIdent("_rawTypeOf"), Args: []ast.Expr{arg}})
			return true
		}
		// Any other descriptor cast, e.g. (*runtime.RawType)(unsafe.TypeOf(x)),
		// takes the boxed form of the same value.
		call.Args[0] = arg
		return true
	})
}

// pointerAsserts rewrites an assertion to a value type whose interface methods
// are declared on a pointer receiver. The emitter stores such values as
// pointers, so the assertion has to accept both forms; moxierun.Assert/AssertOK
// do that at run time.
func (e *emitter) pointerAsserts(file *ast.File) {
	cur := file.Name.Name
	needs := func(ta *ast.TypeAssertExpr) (ast.Expr, bool) {
		if ta.Type == nil {
			return nil, false
		}
		t := e.info.TypeOf(ta.Type)
		if t == nil {
			return nil, false
		}
		if _, ptr := t.Underlying().(*types.Pointer); ptr {
			return nil, false
		}
		if _, iface := t.Underlying().(*types.Interface); iface {
			return nil, false
		}
		xt := e.info.TypeOf(ta.X)
		if xt == nil {
			return nil, false
		}
		iface, ok := xt.Underlying().(*types.Interface)
		if !ok || iface.NumMethods() == 0 {
			return nil, false
		}
		// Moxie's checker accepts a value whose interface method is declared on
		// a pointer receiver; Go's does not. Decide on the emitted receiver
		// form, exactly as the argument path does.
		pointerRecv := false
		for i := 0; i < iface.NumMethods(); i++ {
			m := iface.Method(i)
			obj, _, _ := types.LookupFieldOrMethod(t, false, m.Pkg(), m.Name())
			fn, ok := obj.(*types.Func)
			if !ok {
				continue
			}
			sig, ok := fn.Type().(*types.Signature)
			if !ok || sig.Recv() == nil {
				continue
			}
			if _, ptr := sig.Recv().Type().(*types.Pointer); ptr {
				pointerRecv = true
			}
		}
		if !pointerRecv {
			return nil, false
		}
		return typeToExpr(t, cur, false), true
	}
	// The comma-ok form has to be rewritten before the child assertion is
	// visited, so assignments run in a pre-order pass and plain assertions in a
	// post-order one.
	astutil.Apply(file, func(c *astutil.Cursor) bool {
		n, ok := c.Node().(*ast.AssignStmt)
		if !ok || len(n.Lhs) != 2 || len(n.Rhs) != 1 {
			return true
		}
		ta, ok := n.Rhs[0].(*ast.TypeAssertExpr)
		if !ok {
			return true
		}
		texpr, ok := needs(ta)
		if !ok {
			return true
		}
		n.Rhs[0] = &ast.CallExpr{Fun: &ast.IndexExpr{X: e.runSel("AssertOK"), Index: texpr}, Args: []ast.Expr{ta.X}}
		return true
	}, nil)
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		n, ok := c.Node().(*ast.TypeAssertExpr)
		if !ok {
			return true
		}
		texpr, ok := needs(n)
		if !ok {
			return true
		}
		c.Replace(&ast.CallExpr{Fun: &ast.IndexExpr{X: e.runSel("Assert"), Index: texpr}, Args: []ast.Expr{n.X}})
		return true
	})
}

// interfaceElements converts pushed values to a slice's interface element type.
// The generic Push infers T from the slice, so a concrete argument has to be
// converted (or addressed, when the interface method has a pointer receiver).
func (e *emitter) interfaceElements(n *ast.CallExpr, sliceArg int) {
	if sliceArg >= len(n.Args) {
		return
	}
	t := e.info.TypeOf(n.Args[sliceArg])
	if t == nil {
		return
	}
	sl, ok := t.Underlying().(*types.Slice)
	if !ok {
		return
	}
	iface, ok := sl.Elem().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() == 0 {
		return
	}
	for i := sliceArg + 1; i < len(n.Args); i++ {
		if n.Ellipsis.IsValid() && i == len(n.Args)-1 {
			// A spread already has the element type.
			continue
		}
		at := e.info.TypeOf(n.Args[i])
		if at == nil || types.Identical(at, sl.Elem()) {
			continue
		}
		needPtr := false
		for j := 0; j < iface.NumMethods(); j++ {
			m := iface.Method(j)
			obj, _, _ := types.LookupFieldOrMethod(at, false, m.Pkg(), m.Name())
			fn, ok := obj.(*types.Func)
			if !ok {
				continue
			}
			sig, ok := fn.Type().(*types.Signature)
			if !ok || sig.Recv() == nil {
				continue
			}
			if _, ptr := sig.Recv().Type().(*types.Pointer); ptr {
				needPtr = true
			}
		}
		if _, isPtr := at.Underlying().(*types.Pointer); needPtr && !isPtr {
			var wrapped ast.Expr
			switch a := n.Args[i].(type) {
			case *ast.Ident:
				wrapped = &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(a.Name)}
			case *ast.CompositeLit:
				wrapped = &ast.UnaryExpr{Op: token.AND, X: a}
			}
			if wrapped != nil {
				// Name the interface so Push infers its element type from the
				// slice alone; the pointer form is not the inferred T.
				if conv := typeToExpr(sl.Elem(), e.file.Name.Name, false); conv != nil {
					wrapped = &ast.CallExpr{Fun: conv, Args: []ast.Expr{wrapped}}
				}
				n.Args[i] = wrapped
			}
			continue
		}
		cur := ""
		if e.file != nil {
			cur = e.file.Name.Name
		}
		expr := types.TypeString(sl.Elem(), func(p *types.Package) string {
			if p.Name() == cur {
				return ""
			}
			return p.Name()
		})
		te, err := parser.ParseExpr(expr)
		if err != nil {
			continue
		}
		n.Args[i] = &ast.CallExpr{Fun: te, Args: []ast.Expr{n.Args[i]}}
	}
}

// numericArgs converts between a named numeric type and its underlying basic
// type where the callee parameter asks for one and the argument has the other.
func (e *emitter) numericArgs(n *ast.CallExpr) {
	// The fmt shim takes ...any, so its arguments keep their numeric shape.
	if sel, ok := callFun(n.Fun).(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "fmt" {
			switch sel.Sel.Name {
			case "Printf", "Sprintf", "Fprintf", "Errorf", "Appendf":
				return
			}
		}
	}
	sig := sigOf(e.info.TypeOf(n.Fun))
	if sig == nil {
		var obj types.Object
		switch fn := callFun(n.Fun).(type) {
		case *ast.Ident:
			obj = e.info.ObjectOf(fn)
		case *ast.SelectorExpr:
			obj = e.info.ObjectOf(fn.Sel)
		}
		if obj != nil {
			sig = sigOf(obj.Type())
		}
	}
	if sig == nil {
		return
	}
	for i, a := range n.Args {
		if n.Ellipsis.IsValid() && i == len(n.Args)-1 {
			// A spread passes the elements themselves, so no per-value conversion applies to
			// it: the slice is already the parameter's element type.
			continue
		}
		if sig.Variadic() && i >= sig.Params().Len()-1 && !(n.Ellipsis.IsValid() && i == len(n.Args)-1) {
			// The tail element type is what the argument must satisfy.
			if sl, ok := sig.Params().At(sig.Params().Len() - 1).Type().(*types.Slice); ok {
				et := sl.Elem()
				if iface, ok := et.Underlying().(*types.Interface); ok && iface.NumMethods() == 1 {
					if m := iface.Method(0); m.Name() == "String" && m.Type().(*types.Signature).Params().Len() == 0 {
						at := e.info.TypeOf(a)
						if at == nil {
							if id, ok := a.(*ast.Ident); ok {
								if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
									at = v.Type()
								}
							}
						}
						if at != nil {
							errType := types.Universe.Lookup("error").Type()
							if types.Identical(at, errType) || at.String() == "error" {
								n.Args[i] = &ast.CallExpr{Fun: e.runSel("AsErrorStringer"), Args: []ast.Expr{a}}
								e.usesRun = true
								// continue, not return: the remaining arguments still
								// need their own wrapper, and an error in the first
								// position used to leave every later one bare.
								continue
							}
						}
						if isLitCall(a) || (at != nil && (isTextType(at) || isByteSlice(at))) {
							n.Args[i] = &ast.CallExpr{Fun: e.runSel("AsStringer"), Args: []ast.Expr{a}}
							e.usesRun = true
							continue
						}
						if kind, ok := conversionKind(a); ok {
							if fn := stringerFor(kind); fn != "" {
								n.Args[i] = &ast.CallExpr{Fun: e.runSel(fn), Args: []ast.Expr{a}}
								e.usesRun = true
							}
						}
						if w := e.stringerWrap(a, at); w != nil {
							n.Args[i] = w
							e.usesRun = true
						}
					}
				}
			}
			continue
		}
		if i >= sig.Params().Len() {
			return
		}
		want := sig.Params().At(i).Type()
		got := e.info.TypeOf(a)
		if want == nil || got == nil || types.Identical(want, got) {
			continue
		}
		wb, ok := want.Underlying().(*types.Basic)
		if !ok || wb.Info()&(types.IsInteger|types.IsFloat) == 0 {
			continue
		}
		gb, ok := got.Underlying().(*types.Basic)
		if !ok || gb.Info()&(types.IsInteger|types.IsFloat) == 0 {
			continue
		}
		if gb.Kind() != wb.Kind() && !mixedWidth(gb.Kind(), wb.Kind()) {
			continue
		}
		if named, ok := want.(*types.Named); ok {
			n.Args[i] = &ast.CallExpr{Fun: ast.NewIdent(named.Obj().Name()), Args: []ast.Expr{a}}
		} else {
			n.Args[i] = &ast.CallExpr{Fun: ast.NewIdent(wb.Name()), Args: []ast.Expr{a}}
		}
	}
}

func callFun(e ast.Expr) ast.Expr {
	if p, ok := e.(*ast.ParenExpr); ok {
		return p.X
	}
	return e
}

// assign converts a text expression assigned to a named result that is kept as
// a Go string, which is how Error and String are spelled.
func (e *emitter) assign(c *astutil.Cursor, n *ast.AssignStmt) {
	if len(n.Rhs) == 1 && len(n.Lhs) > 1 {
		e.tupleAssign(c, n)
		return
	}
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return
	}
	// A field of a kept struct is a Go string; storing text into it converts.
	if n.Tok == token.ASSIGN {
		if sel, ok := n.Lhs[0].(*ast.SelectorExpr); ok {
			xt := e.info.TypeOf(sel.X)
			if ptr, ok := xt.(*types.Pointer); ok {
				xt = ptr.Elem()
			}
			if named, ok := xt.(*types.Named); ok && e.keepTypes[named.Obj().Name()] {
				if rt := e.info.TypeOf(n.Rhs[0]); rt != nil && isTextType(rt) {
					if b, ok := rt.Underlying().(*types.Basic); !ok || b.Kind() != types.String {
						n.Rhs[0] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Rhs[0]}}
					}
				}
			}
		}
	}
	// A range variable over a custom map's keys is a Go string, and so is an
	// assignment target that the text rewrite left as string.
	if id, ok := n.Lhs[0].(*ast.Ident); ok && (e.goStringVar[e.varOf(id)] || e.stringVars[e.varOf(id)]) {
		// The variable is a Go string whatever the Moxie type says, and
		// string(x) is legal for both []byte and string.
		n.Rhs[0] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Rhs[0]}}
		return
	}
	id, ok := n.Lhs[0].(*ast.Ident)
	if !ok {
		// A selector or index target still needs the text conversion.
		if rt := e.info.TypeOf(n.Rhs[0]); rt != nil {
			if b, ok := rt.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				if lt := e.info.TypeOf(n.Lhs[0]); lt != nil {
					toBytes := false
					if sl, ok := lt.Underlying().(*types.Slice); ok {
						if eb, ok := sl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.Uint8 {
							toBytes = true
						}
					}
					// A text field also reads as a basic string; it is emitted
					// as []byte unless its struct is a kept-string type.
					if lb, ok := lt.Underlying().(*types.Basic); ok && lb.Kind() == types.String {
						if sel, ok := n.Lhs[0].(*ast.SelectorExpr); ok {
							xt := e.info.TypeOf(sel.X)
							if ptr, ok := xt.(*types.Pointer); ok {
								xt = ptr.Elem()
							}
							named, isNamed := xt.(*types.Named)
							if !isNamed || !e.keepTypes[named.Obj().Name()] {
								toBytes = true
							}
						}
					}
					if toBytes {
						n.Rhs[0] = &ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{n.Rhs[0]}}
					}
				}
			}
		}
		return
	}
	if rt := e.info.TypeOf(n.Rhs[0]); rt != nil {
		if b, ok := rt.Underlying().(*types.Basic); ok && b.Kind() == types.String {
			if lt := e.info.TypeOf(n.Lhs[0]); lt != nil {
				if sl, ok := lt.Underlying().(*types.Slice); ok {
					if eb, ok := sl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.Uint8 {
						n.Rhs[0] = &ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{n.Rhs[0]}}
					}
				}
			}
		}
	}

	// `s := x.String()` keeps bytes here. Marking the variable a Go string made
	// every later `resize(s, n)` or `push(s, ...)` a *string where the shim wants
	// *[]byte, and the conversion belongs at the call that needs a Go string, not
	// at the assignment. It was the only place the text form was introduced by a
	// declaration rather than by a boundary.
	if !e.keptResult(id.Name) && !e.stringVars[e.varOf(id)] {
		if rt := e.info.TypeOf(n.Rhs[0]); rt != nil {
			if b, ok := rt.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				if lt := e.info.TypeOf(id); lt != nil {
					if _, named := lt.(*types.Named); named {
						return
					}
					convert := false
					if sl, ok := lt.Underlying().(*types.Slice); ok {
						if eb, ok := sl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.Uint8 {
							convert = true
						}
					}
					if lb, ok := lt.Underlying().(*types.Basic); ok && lb.Kind() == types.String {
						convert = true
					}
					if convert {
						n.Rhs[0] = &ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{n.Rhs[0]}}
					}
				}
			}
		}
		e.namedTextAssign(n, id)
		return
	}
	// A value assigned to an interface whose method is on a pointer receiver
	// is stored as its address, matching what the return path does.
	if lt := e.info.TypeOf(n.Lhs[0]); lt != nil {
		if iface, ok := lt.Underlying().(*types.Interface); ok && iface.NumMethods() > 0 {
			if rt := e.info.TypeOf(n.Rhs[0]); rt != nil && !goImplements(rt, iface) {
				if _, isPtr := rt.Underlying().(*types.Pointer); !isPtr && goImplements(types.NewPointer(rt), iface) {
					tmp := ast.NewIdent("__moxie_iface")
					n.Rhs[0] = &ast.CallExpr{Fun: &ast.FuncLit{
						Type: &ast.FuncType{Results: &ast.FieldList{List: []*ast.Field{{Type: typeToExpr(lt, e.file.Name.Name, false)}}}},
						Body: &ast.BlockStmt{List: []ast.Stmt{
							&ast.AssignStmt{Lhs: []ast.Expr{tmp}, Tok: token.DEFINE, Rhs: []ast.Expr{n.Rhs[0]}},
							&ast.ReturnStmt{Results: []ast.Expr{&ast.UnaryExpr{Op: token.AND, X: ast.NewIdent(tmp.Name)}}},
						}},
					}}
					return
				}
			}
		}
	}
	if e.keptResult(id.Name) {
		// The destination is a Go string by construction, so the value needs
		// the conversion whatever its own type reads as.
		n.Rhs[0] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Rhs[0]}}
		return
	}
	if isTextExpr(n.Rhs[0]) {
		n.Rhs[0] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Rhs[0]}}
	}
}

// varOf returns the object a local identifier denotes, so per-variable state
// is not shared between same-named locals in different functions.
func (e *emitter) varOf(id *ast.Ident) *types.Var {
	if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
		return v
	}
	return nil
}

func (e *emitter) keptResult(name string) bool {
	if len(e.fnStack) == 0 {
		return false
	}
	fd := e.fnStack[len(e.fnStack)-1]
	if fd == nil || !isInterfaceMandated(fd) {
		return false
	}
	for _, n := range resultNames(fd.Type.Results) {
		if n == name {
			return true
		}
	}
	return false
}

// namedTextAssign converts a text value assigned to a variable of a named
// string type. The name itself stays a Go string, so the value is converted
// through string first.
func (e *emitter) namedTextAssign(n *ast.AssignStmt, id *ast.Ident) {
	if !isTextExpr(n.Rhs[0]) {
		return
	}
	t := e.info.TypeOf(id)
	if t == nil {
		return
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return
	}
	b, ok := named.Underlying().(*types.Basic)
	if !ok || b.Kind() != types.String {
		return
	}
	n.Rhs[0] = &ast.CallExpr{
		Fun:  ast.NewIdent(named.Obj().Name()),
		Args: []ast.Expr{&ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Rhs[0]}}},
	}
}

func isLiteralText(x ast.Expr) bool {
	switch v := x.(type) {
	case *ast.BasicLit:
		return v.Kind == token.STRING
	case *ast.CallExpr:
		if isByteConversion(v.Fun) && len(v.Args) == 1 {
			lit, ok := v.Args[0].(*ast.BasicLit)
			return ok && lit.Kind == token.STRING
		}
		if sel, ok := v.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Lit" {
			return true
		}
	}
	return false
}

func isByteSliceTypeExpr(x ast.Expr) bool {
	at, ok := x.(*ast.ArrayType)
	if !ok || at.Len != nil {
		return false
	}
	id, ok := at.Elt.(*ast.Ident)
	return ok && id.Name == "byte"
}

func isTextExpr(x ast.Expr) bool {
	switch v := x.(type) {
	case *ast.BasicLit:
		return v.Kind == token.STRING
	case *ast.CallExpr:
		sel, ok := v.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		switch sel.Sel.Name {
		case "Concat", "ConcatN", "Lit", "Text":
			// Text is the emitter's own text conversion, so a call to it is text
			// even though go/types has no entry for the rewritten node.
			return true
		}
	}
	return false
}

// genericInts pins an untyped integer literal to int32 when the generic's
// inferred type argument is Moxie's int. Go would infer int, which is not in
// cmp.Ordered and is not Moxie's width.
func (e *emitter) genericInts(n *ast.CallExpr) {
	inst, ok := e.instance(n.Fun)
	if !ok {
		return
	}
	want := false
	for i := 0; i < inst.TypeArgs.Len(); i++ {
		if isPatchedInt(inst.TypeArgs.At(i)) {
			want = true
		}
	}
	if !want {
		return
	}
	for i, a := range n.Args {
		if lit, ok := a.(*ast.BasicLit); ok && lit.Kind == token.INT {
			n.Args[i] = &ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{lit}}
		}
	}
}

func (e *emitter) instance(fun ast.Expr) (types.Instance, bool) {
	switch f := fun.(type) {
	case *ast.Ident:
		inst, ok := e.info.Instances[f]
		return inst, ok
	case *ast.SelectorExpr:
		inst, ok := e.info.Instances[f.Sel]
		return inst, ok
	}
	return types.Instance{}, false
}

// returns clones each result of a multi-result function separately. Moxie
// encodes each named result on its own, so two results that name one object in
// the callee name two objects in the caller.
func (e *emitter) returns(n *ast.ReturnStmt) {
	if len(e.fnStack) == 0 {
		return
	}
	fd := e.fnStack[len(e.fnStack)-1]
	if fd == nil {
		// A return inside a function literal has no named results of its own.
		return
	}
	names := resultNames(fd.Type.Results)
	// A result declared as text but produced as a Go string needs the
	// conversion, unless the result is a kept string (Error/String).
	if rt := resultTypeExprs(fd.Type.Results); rt != nil && !isInterfaceMandated(fd) {
		for i, r := range n.Results {
			if i >= len(rt) {
				break
			}
			if !isByteSliceTypeExpr(rt[i]) {
				continue
			}
			if t := e.info.TypeOf(r); t != nil && isGoString(t) {
				n.Results[i] = &ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{r}}
			}
		}
	}
	if len(n.Results) == 1 && fd.Type.Results != nil && len(fd.Type.Results.List) == 1 && isByteSliceTypeExpr(fd.Type.Results.List[0].Type) {
		if isTextType(e.info.TypeOf(n.Results[0])) && !isByteSlice(e.info.TypeOf(n.Results[0])) {
			n.Results[0] = e.asBytes(n.Results[0])
		}
	}
	if len(names) < 2 {
		return
	}
	for _, name := range names {
		if name == "_" {
			return
		}
	}
	if len(n.Results) > 1 {
		rtypes := resultTypeExprs(fd.Type.Results)
		for i, r := range n.Results {
			if i < len(rtypes) && isByteSliceTypeExpr(rtypes[i]) {
				if isTextType(e.info.TypeOf(r)) && !isByteSlice(e.info.TypeOf(r)) {
					r = e.asBytes(r)
					n.Results[i] = r
				}
			}
			if needsClone(e.info.TypeOf(r)) {
				n.Results[i] = &ast.CallExpr{Fun: e.runSel("Clone"), Args: []ast.Expr{r}}
			}
		}
		return
	}
	if len(n.Results) == 0 {
		out := make([]ast.Expr, 0, len(names))
		for _, name := range names {
			var x ast.Expr = ast.NewIdent(name)
			if obj := e.info.ObjectOf(ast.NewIdent(name)); obj != nil && needsClone(obj.Type()) {
				x = &ast.CallExpr{Fun: e.runSel("Clone"), Args: []ast.Expr{x}}
			}
			out = append(out, x)
		}
		n.Results = out
	}
}

func resultTypeExprs(fl *ast.FieldList) []ast.Expr {
	if fl == nil {
		return nil
	}
	var out []ast.Expr
	for _, f := range fl.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			out = append(out, f.Type)
		}
	}
	return out
}

func resultNames(fl *ast.FieldList) []string {
	if fl == nil {
		return nil
	}
	var names []string
	for _, f := range fl.List {
		for _, n := range f.Names {
			names = append(names, n.Name)
		}
	}
	return names
}

// spawn lowers spawn(fn, args...) to a goroutine with a breaker. The target
// signature was already rewritten to take the breaker as its last parameter.
func (e *emitter) spawn(c *astutil.Cursor, n *ast.CallExpr) {
	args := n.Args
	if len(args) > 0 {
		if lit, ok := args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
			args = args[1:]
		}
	}
	if len(args) == 0 {
		e.err(n.Pos(), "spawn needs a function")
		return
	}
	fn, rest := args[0], args[1:]
	if e.target != "host" {
		name := ""
		switch v := fn.(type) {
		case *ast.Ident:
			name = v.Name
		case *ast.SelectorExpr:
			name = v.Sel.Name
		}
		if name == "" {
			e.err(n.Pos(), "spawn target is not a function name")
			return
		}
		callArgs := []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(name)}}
		for _, a := range rest {
			fn := "ValueArg"
			if _, ok := chanTypeOf(e.info.TypeOf(a)); ok {
				fn = "ChanArg"
			}
			callArgs = append(callArgs, &ast.CallExpr{Fun: e.runSel(fn), Args: []ast.Expr{a}})
		}
		c.Replace(&ast.CallExpr{Fun: e.runSel("SpawnDomain"), Args: callArgs})
		return
	}
	for i, a := range rest {
		if needsClone(e.info.TypeOf(a)) {
			rest[i] = &ast.CallExpr{Fun: e.runSel("Clone"), Args: []ast.Expr{a}}
		}
	}
	call := &ast.CallExpr{Fun: fn, Args: append(append([]ast.Expr{}, rest...), ast.NewIdent("closed"))}
	c.Replace(&ast.CallExpr{
		Fun: e.runSel("Spawn"),
		Args: []ast.Expr{&ast.FuncLit{
			Type: &ast.FuncType{Params: &ast.FieldList{List: []*ast.Field{{
				Names: []*ast.Ident{ast.NewIdent("closed")},
				Type:  closedChanType(),
			}}}},
			Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: call}}},
		}},
	})
}

func closedChanType() ast.Expr {
	return &ast.ChanType{
		Dir:   ast.SEND | ast.RECV,
		Value: &ast.StructType{Fields: &ast.FieldList{}},
	}
}

// edge lowers __edgealloc(&parent, &child, Edge[In, Out]{}, depth).
func (e *emitter) edge(c *astutil.Cursor, n *ast.CallExpr) {
	if len(n.Args) != 4 {
		e.err(n.Pos(), "__edgealloc takes (&parent, &child, Edge[In, Out]{}, depth)")
		return
	}
	lhs := make([]ast.Expr, 2)
	for i := 0; i < 2; i++ {
		u, ok := n.Args[i].(*ast.UnaryExpr)
		if !ok || u.Op != token.AND {
			e.err(n.Args[i].Pos(), "edge declaration needs an addressable variable")
			return
		}
		lhs[i] = u.X
	}
	cl, ok := n.Args[2].(*ast.CompositeLit)
	if !ok {
		e.err(n.Pos(), "edge type is not a composite literal")
		return
	}
	idx, ok := cl.Type.(*ast.IndexListExpr)
	if !ok || len(idx.Indices) != 2 {
		e.err(n.Pos(), "edge type needs two type arguments")
		return
	}
	call := &ast.CallExpr{
		Fun: &ast.IndexListExpr{
			X:       e.runSel("NewEdge"),
			Indices: []ast.Expr{idx.Indices[0], idx.Indices[1]},
		},
		Args: []ast.Expr{n.Args[3]},
	}
	c.Replace(&ast.AssignStmt{Lhs: lhs, Tok: token.ASSIGN, Rhs: []ast.Expr{call}})
}

// wrapInterfaceReturns makes Error and String return a Go string. Their
// signature is kept as string (it satisfies error and fmt.Stringer) while the
// body produces Moxie text.
func wrapInterfaceReturns(file *ast.File) {
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || !isInterfaceMandated(fd) || fd.Body == nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			ret, ok := n.(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				return true
			}
			if isStringConv(ret.Results[0]) {
				return true
			}
			ret.Results[0] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{ret.Results[0]}}
			return true
		})
	}
}

// pointerTypeSwitchCases rewrites a case whose type implements the switched
// interface only through a pointer. A value returned for such an interface is a
// pointer in the Go build, so the case must name the pointer type or the case
// can never match.
func pointerTypeSwitchCases(file *ast.File, info *types.Info) {
	ast.Inspect(file, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSwitchStmt)
		if !ok {
			return true
		}
		var ta *ast.TypeAssertExpr
		var as *ast.AssignStmt
		if a, ok := ts.Assign.(*ast.AssignStmt); ok && len(a.Rhs) == 1 {
			as = a
			ta, _ = a.Rhs[0].(*ast.TypeAssertExpr)
		} else if es, ok := ts.Assign.(*ast.ExprStmt); ok {
			ta, _ = es.X.(*ast.TypeAssertExpr)
		}
		if ta == nil {
			return true
		}
		xt := info.TypeOf(ta.X)
		if xt == nil {
			return true
		}
		iface, ok := xt.Underlying().(*types.Interface)
		if !ok {
			return true
		}
		var bind string
		if as != nil && len(as.Lhs) == 1 {
			if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name != "_" {
				bind = id.Name
			}
		}
		for _, st := range ts.Body.List {
			cl, ok := st.(*ast.CaseClause)
			if !ok {
				continue
			}
			changed := false
			for i, ce := range cl.List {
				if ce == nil {
					continue
				}
				t := info.TypeOf(ce)
				if t == nil || goImplements(t, iface) {
					continue
				}
				if _, isPtr := t.Underlying().(*types.Pointer); isPtr || !goImplements(types.NewPointer(t), iface) {
					continue
				}
				cl.List[i] = &ast.StarExpr{X: ce}
				changed = true
			}
			// The binding now holds a pointer, so the case body reads through
			// it: every use of the name becomes (*name).
			if changed && bind != "" && len(cl.List) == 1 {
				ast.Inspect(&ast.BlockStmt{List: cl.Body}, func(n ast.Node) bool {
					id, ok := n.(*ast.Ident)
					if !ok || id.Name != bind || id.Obj != nil {
						return true
					}
					return true
				})
				wrapUses(cl.Body, bind)
			}
		}
		return true
	})
}

// wrapUses replaces every reference to name in the statement list with
// (*name). A declaration of the same name is not a reference.
func wrapUses(list []ast.Stmt, name string) {
	for _, st := range list {
		ast.Inspect(st, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || id.Name != name || id.Obj != nil {
				return true
			}
			return true
		})
	}
	astutil.Apply(&ast.BlockStmt{List: list}, nil, func(c *astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok || id.Name != name || id.Obj != nil {
			return true
		}
		if _, isSel := c.Parent().(*ast.SelectorExpr); isSel {
			// A field or method name is not the binding.
			if sel, ok := c.Parent().(*ast.SelectorExpr); ok && sel.Sel == id {
				return true
			}
		}
		c.Replace(&ast.ParenExpr{X: &ast.StarExpr{X: ast.NewIdent(name)}})
		return true
	})
}

// dropImpossibleTypeCases removes a case whose type cannot implement the
// switched interface. Moxie gives byte and uintptr a String method; Go's
// builtins do not, and a type switch case that cannot occur is a compile
// error in Go.
func dropImpossibleTypeCases(file *ast.File, info *types.Info) {
	ast.Inspect(file, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSwitchStmt)
		if !ok {
			return true
		}
		as, ok := ts.Assign.(*ast.AssignStmt)
		if !ok || len(as.Rhs) != 1 {
			return true
		}
		ta, ok := as.Rhs[0].(*ast.TypeAssertExpr)
		if !ok {
			return true
		}
		it := info.TypeOf(ta.X)
		if it == nil {
			return true
		}
		iface, ok := it.Underlying().(*types.Interface)
		if !ok {
			return true
		}
		var kept []ast.Stmt
		for _, stmt := range ts.Body.List {
			cl := stmt.(*ast.CaseClause)
			var typesKept []ast.Expr
			for _, te := range cl.List {
				t := info.TypeOf(te)
				if t == nil {
					typesKept = append(typesKept, te)
					continue
				}
				if _, basic := t.(*types.Basic); basic && iface.NumMethods() > 0 {
					// The Moxie checker gives every builtin a String
					// method; Go's builtins have none.
					continue
				}
				if types.Implements(t, iface) {
					typesKept = append(typesKept, te)
				}
			}
			if len(typesKept) == 0 && len(cl.List) > 0 {
				continue
			}
			cl.List = typesKept
			kept = append(kept, cl)
		}
		ts.Body.List = kept
		typed := false
		for _, stmt := range kept {
			if len(stmt.(*ast.CaseClause).List) > 0 {
				typed = true
			}
		}
		if !typed && len(kept) > 0 {
			if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name != "_" {
				cl := kept[0].(*ast.CaseClause)
				cl.Body = append([]ast.Stmt{guardOf(id.Name)}, cl.Body...)
			}
		}
		return true
	})
}

// addUnusedGuards marks a local that Moxie allows to go unused. Go rejects
// "declared and not used"; the guard has no effect on the value.
func addUnusedGuards(file *ast.File, info *types.Info) {
	used := map[types.Object]bool{}
	for _, obj := range info.Uses {
		used[obj] = true
	}
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if ok && fd.Body != nil {
			guardBlock(fd.Body, info, used)
		}
	}
}

// addAssignGuards handles locals defined with := that the rewrite passes left
// without a use. Go rejects those; Moxie does not. The scan is syntactic
// because the type info still sees the original uses.
func addAssignGuards(file *ast.File) {
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		defs := map[*ast.Ident]bool{}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.AssignStmt:
				if s.Tok == token.DEFINE {
					for _, l := range s.Lhs {
						if id, ok := l.(*ast.Ident); ok {
							defs[id] = true
						}
					}
				}
			case *ast.ValueSpec:
				for _, id := range s.Names {
					defs[id] = true
				}
			case *ast.RangeStmt:
				if s.Tok == token.DEFINE {
					if id, ok := s.Key.(*ast.Ident); ok {
						defs[id] = true
					}
					if id, ok := s.Value.(*ast.Ident); ok {
						defs[id] = true
					}
				}
			}
			return true
		})
		used := map[string]bool{}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && !defs[id] {
				used[id.Name] = true
			}
			return true
		})
		guardAssignBlock(fd.Body, used)
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if fl, ok := n.(*ast.FuncLit); ok {
				guardAssignBlock(fl.Body, used)
				return false
			}
			return true
		})
	}
}

func guardAssignBlock(b *ast.BlockStmt, used map[string]bool) {
	b.List = guardAssignList(b.List, used)
}

func usesName(list []ast.Stmt, name string) bool {
	sels := map[*ast.Ident]bool{}
	for _, st := range list {
		ast.Inspect(st, func(n ast.Node) bool {
			if se, ok := n.(*ast.SelectorExpr); ok {
				sels[se.Sel] = true
			}
			return true
		})
	}
	defs := map[*ast.Ident]bool{}
	for _, st := range list {
		ast.Inspect(st, func(n ast.Node) bool {
			if as, ok := n.(*ast.AssignStmt); ok && as.Tok == token.DEFINE {
				for _, l := range as.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						defs[id] = true
					}
				}
			}
			return true
		})
	}
	found := false
	for _, st := range list {
		ast.Inspect(st, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == name && !sels[id] && !defs[id] {
				found = true
			}
			return true
		})
	}
	return found
}

func guardAssignList(list []ast.Stmt, used map[string]bool) []ast.Stmt {
	out := make([]ast.Stmt, 0, len(list))
	for _, st := range list {
		out = append(out, st)
		var names []string
		switch s := st.(type) {
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				for _, l := range s.Lhs {
					if id, ok := l.(*ast.Ident); ok && id.Name != "_" {
						names = append(names, id.Name)
					}
				}
			}
		case *ast.DeclStmt:
			if gd, ok := s.Decl.(*ast.GenDecl); ok {
				for _, spec := range gd.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for _, id := range vs.Names {
							if id.Name != "_" {
								names = append(names, id.Name)
							}
						}
					}
				}
			}
		}
		for _, name := range names {
			if true {
				out = append(out, &ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent("_")},
					Tok: token.ASSIGN,
					Rhs: []ast.Expr{ast.NewIdent(name)},
				})
			}
		}
		if rs, ok := st.(*ast.RangeStmt); ok && rs.Tok == token.DEFINE {
			var names []string
			if id, ok := rs.Key.(*ast.Ident); ok && id.Name != "_" {
				names = append(names, id.Name)
			}
			if id, ok := rs.Value.(*ast.Ident); ok && id.Name != "_" {
				names = append(names, id.Name)
			}
			var guards []ast.Stmt
			for _, name := range names {
				if true {
					guards = append(guards, &ast.AssignStmt{
						Lhs: []ast.Expr{ast.NewIdent("_")},
						Tok: token.ASSIGN,
						Rhs: []ast.Expr{ast.NewIdent(name)},
					})
				}
			}
			if len(guards) > 0 {
				rs.Body.List = append(guards, rs.Body.List...)
			}
		}
		switch s := st.(type) {
		case *ast.LabeledStmt:
			switch inner := s.Stmt.(type) {
			case *ast.ForStmt:
				guardAssignBlock(inner.Body, used)
			case *ast.RangeStmt:
				guardAssignBlock(inner.Body, used)
			case *ast.BlockStmt:
				guardAssignBlock(inner, used)
			case *ast.SwitchStmt:
				for _, cc := range inner.Body.List {
					if cl, ok := cc.(*ast.CaseClause); ok {
						guardAssignList(cl.Body, used)
					}
				}
			}
		case *ast.BlockStmt:
			guardAssignBlock(s, used)
		case *ast.IfStmt:
			guardIfAssign(s, used)
		case *ast.ForStmt:
			if s.Body != nil {
				guardAssignBlock(s.Body, used)
			}
		case *ast.RangeStmt:
			if s.Body != nil {
				guardAssignBlock(s.Body, used)
			}
		case *ast.SwitchStmt:
			if s.Body != nil {
				for _, cc := range s.Body.List {
					if cl, ok := cc.(*ast.CaseClause); ok {
						guardAssignList(cl.Body, used)
					}
				}
			}
		case *ast.TypeSwitchStmt:
			if s.Body != nil {
				for _, cc := range s.Body.List {
					if cl, ok := cc.(*ast.CaseClause); ok {
						guardAssignList(cl.Body, used)
					}
				}
			}
		case *ast.SelectStmt:
			if s.Body != nil {
				for _, cc := range s.Body.List {
					if cl, ok := cc.(*ast.CommClause); ok {
						guardAssignList(cl.Body, used)
					}
				}
			}
		case *ast.CaseClause:
			s.Body = guardAssignList(s.Body, used)
		case *ast.CommClause:
			s.Body = guardAssignList(s.Body, used)
		}
	}
	return out
}

func guardBlock(b *ast.BlockStmt, info *types.Info, used map[types.Object]bool) {
	out := make([]ast.Stmt, 0, len(b.List))
	for _, st := range b.List {
		out = append(out, st)
		switch s := st.(type) {
		case *ast.DeclStmt:
			gd, ok := s.Decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, id := range vs.Names {
					obj := info.Defs[id]
					if obj != nil && !used[obj] && id.Name != "_" {
						out = append(out, guardOf(id.Name))
					}
				}
			}
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				for _, lhs := range s.Lhs {
					id, ok := lhs.(*ast.Ident)
					if !ok || id.Name == "_" {
						continue
					}
					obj := info.Defs[id]
					if obj != nil && !used[obj] {
						out = append(out, guardOf(id.Name))
					}
				}
			}
		case *ast.IfStmt:
			guardBlock(s.Body, info, used)
			if e, ok := s.Else.(*ast.BlockStmt); ok {
				guardBlock(e, info, used)
			}
		case *ast.ForStmt:
			guardBlock(s.Body, info, used)
		case *ast.RangeStmt:
			guardBlock(s.Body, info, used)
		case *ast.SwitchStmt:
			for _, c := range s.Body.List {
				guardBlock(&ast.BlockStmt{List: c.(*ast.CaseClause).Body}, info, used)
				c.(*ast.CaseClause).Body = guardBlockList(c.(*ast.CaseClause).Body, info, used)
			}
		case *ast.SelectStmt:
			for _, c := range s.Body.List {
				cl := c.(*ast.CommClause)
				cl.Body = guardBlockList(cl.Body, info, used)
			}
		case *ast.BlockStmt:
			guardBlock(s, info, used)
		}
	}
	b.List = out
}

func guardBlockList(list []ast.Stmt, info *types.Info, used map[types.Object]bool) []ast.Stmt {
	b := &ast.BlockStmt{List: list}
	guardBlock(b, info, used)
	return b.List
}

func guardIfAssign(s *ast.IfStmt, used map[string]bool) {
	if s.Body != nil {
		guardAssignBlock(s.Body, used)
	}
	switch e := s.Else.(type) {
	case *ast.BlockStmt:
		guardAssignBlock(e, used)
	case *ast.IfStmt:
		guardIfAssign(e, used)
	}
}

func guardOf(name string) ast.Stmt {
	return &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{ast.NewIdent(name)}}
}

// addFatalReturn gives a function ending in panic a return. Moxie treats panic
// as terminal; Go's reachability analysis does not know moxierun.Fatal never
// returns, so a named result would be reported missing.
// valueReceivers makes Error and String methods value receivers where the
// body does not depend on pointer semantics. Moxie receivers are pointers, but
// a value must satisfy error/Stringer in Go and pointer methods are not in a
// value's method set. The compiler-generated nil prologue is ignored for this
// decision and removed on conversion; a nil test written by the source keeps
// the pointer receiver.
// methodExpr writes a method expression on a named slice or map with the
// pointer receiver. A value receiver is a reference here and the emitted method
// takes the pointer (valueReceivers), so `Names.Add` in the source has to be
// written `(*Names).Add` in Go: the emitted selector would otherwise name a
// method that is not in the value type's method set
// (invalid method expression Names.Add (needs pointer receiver (*Names).Add)).
func (e *emitter) methodExpr(n *ast.SelectorExpr) {
	sel, ok := e.info.Selections[n]
	if !ok || sel.Kind() != types.MethodExpr {
		return
	}
	var id *ast.Ident
	switch x := n.X.(type) {
	case *ast.Ident:
		id = x
	case *ast.ParenExpr:
		if st, ok := x.X.(*ast.StarExpr); ok {
			// Already (*T).M.
			_ = st
			return
		}
		if i, ok := x.X.(*ast.Ident); ok {
			id = i
		}
	}
	if id == nil {
		return
	}
	tn, ok := e.info.ObjectOf(id).(*types.TypeName)
	if !ok {
		return
	}
	switch tn.Type().Underlying().(type) {
	case *types.Slice, *types.Map:
	default:
		return
	}
	n.X = &ast.ParenExpr{X: &ast.StarExpr{X: n.X}}
}

func valueReceivers(file *ast.File, info *types.Info) {
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || len(fd.Recv.List) != 1 || fd.Body == nil {
			continue
		}
		star, ok := fd.Recv.List[0].Type.(*ast.StarExpr)
		if !ok || len(fd.Recv.List[0].Names) != 1 {
			continue
		}
		// A named slice or map is a header the caller owns, so a method that
		// writes through it needs the pointer. A named basic type has no fields
		// to write: its methods are value methods, and a constant of that type
		// is only usable as a receiver in value form. Anything else keeps the
		// pointer unless it is one of the interface spellings.
		recvType := info.TypeOf(star.X)
		valueShaped := false
		if recvType != nil {
			if _, ok := recvType.Underlying().(*types.Basic); ok {
				valueShaped = true
			}
			// A struct with no fields has no state for a value receiver to
			// lose, and Go only counts value-receiver methods in the value's
			// method set.
			if st, ok := recvType.Underlying().(*types.Struct); ok && st.NumFields() == 0 {
				valueShaped = true
			}
			if _, ok := recvType.Underlying().(*types.Struct); !ok {
				if _, isBasic := recvType.Underlying().(*types.Basic); isBasic {
					valueShaped = true
				}
			}
		}
		if !valueShaped && fd.Name.Name != "Error" && fd.Name.Name != "String" && fd.Name.Name != "Equal" {
			continue
		}
		name := fd.Recv.List[0].Names[0].Name
		stmts := fd.Body.List
		if len(stmts) > 0 && isNilPrologue(stmts[0], name) {
			stmts = stmts[1:]
		}
		// A named basic type has no fields to write and is copied by value
		// everywhere in Moxie anyway, so none of the pointer-shaped scans apply.
		basicShaped := false
		if recvType != nil {
			if _, ok := recvType.Underlying().(*types.Basic); ok {
				basicShaped = true
			}
		}
		pointerShaped := false
		for _, st := range stmts {
			ast.Inspect(st, func(n ast.Node) bool {
				if be, ok := n.(*ast.BinaryExpr); ok && (be.Op == token.EQL || be.Op == token.NEQ) {
					if isNilIdent(be.X) && identIs(be.Y, name) || isNilIdent(be.Y) && identIs(be.X, name) {
						pointerShaped = true
					}
				}
				// Returning the receiver, or its address, needs the pointer.
				if ue, ok := n.(*ast.UnaryExpr); ok && ue.Op == token.AND && identIs(ue.X, name) {
					pointerShaped = true
				}
				if as, ok := n.(*ast.AssignStmt); ok {
					for _, l := range as.Lhs {
						if identIs(l, name) {
							pointerShaped = true
						}
					}
				}
				if rs, ok := n.(*ast.ReturnStmt); ok {
					for _, r := range rs.Results {
						if identIs(r, name) {
							pointerShaped = true
						}
					}
				}
				// A store through the receiver needs the pointer.
				if as, ok := n.(*ast.AssignStmt); ok {
					for _, l := range as.Lhs {
						switch lv := l.(type) {
						case *ast.SelectorExpr:
							if identIs(lv.X, name) {
								pointerShaped = true
							}
						case *ast.IndexExpr:
							if identIs(lv.X, name) {
								pointerShaped = true
							}
						}
					}
				}
				// Passing the receiver on as a value changes what the callee
				// sees; keep the pointer receiver in that case. A basic-typed
				// receiver is copied harmlessly, except when its address is
				// taken for a bit reinterpretation.
				if call, ok := n.(*ast.CallExpr); ok {
					unsafePtr := false
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Pointer" {
						if id, ok := sel.X.(*ast.Ident); ok && id.Name == "unsafe" {
							unsafePtr = true
						}
					}
					for _, a := range call.Args {
						if identIs(a, name) && (!basicShaped || unsafePtr) {
							pointerShaped = true
						}
					}
				}
				return true
			})
		}
		if pointerShaped {
			continue
		}
		fd.Recv.List[0].Type = star.X
		fd.Body.List = stmts
		astutil.Apply(fd.Body, func(c *astutil.Cursor) bool {
			star, ok := c.Node().(*ast.StarExpr)
			if !ok {
				return true
			}
			id, ok := star.X.(*ast.Ident)
			if !ok || id.Name != name {
				return true
			}
			c.Replace(ast.NewIdent(name))
			return false
		}, nil)
	}
}

func isNilPrologue(st ast.Stmt, name string) bool {
	ifs, ok := st.(*ast.IfStmt)
	if !ok || len(ifs.Body.List) != 1 {
		return false
	}
	be, ok := ifs.Cond.(*ast.BinaryExpr)
	if !ok || be.Op != token.EQL || !isNilIdent(be.Y) || !identIs(be.X, name) {
		return false
	}
	es, ok := ifs.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Fatal"
}

func identIs(e ast.Expr, name string) bool {
	for {
		pe, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = pe.X
	}
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

func addFatalReturn(file *ast.File) {
	// A function literal needs the same tail: its body ends with a switch whose
	// default calls Fatal, and Go still asks for a return because Fatal is an
	// ordinary call.
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.FuncLit)
		if !ok || lit.Body == nil || lit.Type.Results == nil || len(lit.Type.Results.List) == 0 {
			return true
		}
		if len(lit.Body.List) > 0 {
			if _, ok := lit.Body.List[len(lit.Body.List)-1].(*ast.ReturnStmt); ok {
				return true
			}
		}
		lit.Body.List = append(lit.Body.List, &ast.ExprStmt{X: &ast.CallExpr{
			Fun:  ast.NewIdent("panic"),
			Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: `"moxie: unreachable"`}},
		}})
		return true
	})
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Type.Results == nil || len(fd.Type.Results.List) == 0 {
			continue
		}
		if len(fd.Body.List) > 0 {
			if _, ok := fd.Body.List[len(fd.Body.List)-1].(*ast.ReturnStmt); ok {
				continue
			}
		}
		fd.Body.List = append(fd.Body.List, &ast.ExprStmt{X: &ast.CallExpr{
			Fun:  ast.NewIdent("panic"),
			Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: `"moxie: unreachable"`}},
		}})
	}
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Type.Results == nil || len(fd.Body.List) == 0 {
			continue
		}
		last, ok := fd.Body.List[len(fd.Body.List)-1].(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := last.X.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Fatal" {
			continue
		}
		fd.Body.List = append(fd.Body.List, &ast.ReturnStmt{})
	}
}

func usesRuntime(file *ast.File) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "moxierun" {
			found = true
			return false
		}
		return true
	})
	return found
}

func isTextType(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.String
	case *types.Slice:
		e, ok := u.Elem().Underlying().(*types.Basic)
		return ok && e.Kind() == types.Uint8
	}
	return false
}

func needsClone(t types.Type) bool {
	if t != nil {
		if errType := types.Universe.Lookup("error").Type(); types.Identical(t, errType) {
			return false
		}
	}
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Map, *types.Slice, *types.Interface:
		return true
	case *types.Pointer:
		// Moxie returns stable pointers as themselves; the compiler's AsX
		// accessors are unsafe view casts and a deep copy corrupts them.
		return false
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if needsClone(u.Field(i).Type()) {
				return true
			}
		}
	case *types.Array:
		return needsClone(u.Elem())
	}
	return false
}

func (e *emitter) pushLoop(n ast.Node) {
	e.labelSeq++
	e.forLabel[n] = "__moxie_for_" + itoa(e.labelSeq)
	e.forStack = append(e.forStack, n)
}

func (e *emitter) popLoop(c *astutil.Cursor, n ast.Node) {
	e.forStack = e.forStack[:len(e.forStack)-1]
	label := e.forLabel[n]
	if label == "" || !e.usedLabel[label] {
		return
	}
	if cur := c.Node(); cur != nil {
		c.Replace(&ast.LabeledStmt{Label: ast.NewIdent(label), Stmt: cur.(ast.Stmt)})
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// selectStmt emits Moxie's ordered select: arms are tried in source order and
// the first ready arm wins. Go's select chooses uniformly among ready arms, so
// each arm gets a non-blocking probe first; a blocking select is the fallback
// when none is ready. Bodies that contain break or continue are left as a Go
// select, because those branches would leave the probe rather than the select.
// selectStmt is the walk-time half: it points a bare break at the enclosing loop,
// which needs the loop stack, and records the statement for the lowering.
func (e *emitter) selectStmt(c *astutil.Cursor, n *ast.SelectStmt) {
	e.rewriteSelectBreaks(n)
	if e.deferredSelects == nil {
		e.deferredSelects = map[*ast.SelectStmt]bool{}
	}
	e.deferredSelects[n] = true
}

// lowerSelect is the lowering, run after the reference pass. It prints each arm
// twice - once in a non-blocking probe, once in the blocking fallback - and the
// copies share statement nodes. Run before the reference pass, that pass rewrote
// the shared node once and declared its temporary in only one of the copies.
func (e *emitter) lowerSelect(c *astutil.Cursor, n *ast.SelectStmt) {
	if len(n.Body.List) == 0 {
		return
	}
	// A select reached here on a bounded target (inside another select's clause
	// body, which is walked with the post-order pass alone) still has raw
	// receives in its arms; a moxierun.Chan is a struct, so it has to go
	// through the same Poll/TrySend lowering the pre-order path uses.
	if e.target != "host" {
		e.chanSeq++
		c.Replace(e.chanSelect(n, e.chanSeq))
		return
	}
	var clauses []*ast.CommClause
	var def []ast.Stmt
	hasDefault := false
	for _, stmt := range n.Body.List {
		cl := stmt.(*ast.CommClause)
		if cl.Comm == nil {
			def = cl.Body
			hasDefault = true
			continue
		}
		clauses = append(clauses, cl)
	}
	if len(clauses) == 0 {
		return
	}
	fired := ast.NewIdent("__moxie_fired")
	setFired := &ast.AssignStmt{
		Lhs: []ast.Expr{fired},
		Tok: token.ASSIGN,
		Rhs: []ast.Expr{ast.NewIdent("true")},
	}
	notFired := func() ast.Expr {
		return &ast.UnaryExpr{Op: token.NOT, X: ast.NewIdent(fired.Name)}
	}
	var block []ast.Stmt
	block = append(block, &ast.AssignStmt{
		Lhs: []ast.Expr{fired},
		Tok: token.DEFINE,
		Rhs: []ast.Expr{ast.NewIdent("false")},
	})

	var chain func(i int) ast.Stmt
	chain = func(i int) ast.Stmt {
		if i == len(clauses) {
			if hasDefault {
				return &ast.BlockStmt{List: def}
			}
			return blockingSelect(clauses, nil)
		}
		body := append(append([]ast.Stmt{}, clauses[i].Body...), setFired)
		probe := &ast.SelectStmt{Body: &ast.BlockStmt{List: []ast.Stmt{
			&ast.CommClause{Comm: clauses[i].Comm, Colon: clauses[i].Colon, Body: body},
			&ast.CommClause{Body: nil},
		}}}
		rest := chain(i + 1)
		return &ast.BlockStmt{List: []ast.Stmt{
			probe,
			&ast.IfStmt{Cond: notFired(), Body: &ast.BlockStmt{List: []ast.Stmt{rest}}},
		}}
	}
	block = append(block, chain(0))
	terminal := !hasDefault
	for _, cl := range clauses {
		if !endsTerminal(cl.Body) {
			terminal = false
			break
		}
	}
	if terminal {
		block = append(block, &ast.ExprStmt{X: &ast.CallExpr{
			Fun:  ast.NewIdent("panic"),
			Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: `"unreachable"`}},
		}})
	}
	c.Replace(&ast.BlockStmt{List: block})
}

func endsTerminal(body []ast.Stmt) bool {
	if len(body) == 0 {
		return false
	}
	switch st := body[len(body)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		call, ok := st.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "panic" {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Fatal" {
			return true
		}
	}
	return false
}

func blockingSelect(clauses []*ast.CommClause, _ []ast.Stmt) ast.Stmt {
	list := make([]ast.Stmt, 0, len(clauses))
	for _, cl := range clauses {
		list = append(list, &ast.CommClause{Comm: cl.Comm, Colon: cl.Colon, Body: cl.Body})
	}
	return &ast.SelectStmt{Body: &ast.BlockStmt{List: list}}
}

// rewriteSelectBreaks points a bare break at the enclosing loop. Moxie has no
// breakable select, so a break in an arm belongs to the for around it; Go
// would break the select.
func (e *emitter) rewriteSelectBreaks(n *ast.SelectStmt) {
	if len(e.forStack) == 0 {
		return
	}
	label := e.forLabel[e.forStack[len(e.forStack)-1]]
	if label == "" {
		return
	}
	for _, stmt := range n.Body.List {
		cl := stmt.(*ast.CommClause)
		for _, s := range cl.Body {
			if rewriteBreaks(s, label) {
				e.usedLabel[label] = true
			}
		}
	}
}

func rewriteBreaks(n ast.Node, label string) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			// A break here belongs to this construct, not to the loop
			// around the select.
			return false
		case *ast.BranchStmt:
			if v.Tok == token.BREAK && v.Label == nil {
				v.Label = ast.NewIdent(label)
				found = true
			}
		}
		return true
	})
	return found
}

// rangeStmt dispatches range lowering: maps get sorted keys, integers and
// slice/string indexes get Moxie's int32 index, channels are left alone.
func (e *emitter) rangeStmt(c *astutil.Cursor, n *ast.RangeStmt) {
	t := e.info.TypeOf(n.X)
	if t == nil {
		return
	}
	// A string is a []byte, so its range index is Moxie's int32 just as a slice's is. Without
	// this the loop kept Go's int and the body's comparisons against int32(len(...)) failed at
	// build time - in code the checker had already accepted.
	if isSliceLike(t) || isStringLike(t) {
		e.indexRange(c, n)
		return
	}
	if e.customMapRange(c, n) {
		return
	}
	switch u := t.Underlying().(type) {
	case *types.Map:
		e.mapRange(c, n)
	case *types.Basic:
		if u.Info()&types.IsInteger != 0 {
			e.intRange(c, n)
		}
	}
}

// isSliceLike reports a slice, an array, or a type parameter constrained to
// one. Moxie's generic code ranges over ~[]E.
func isSliceLike(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Slice, *types.Array:
		return true
	case *types.Interface:
		for i := 0; i < u.NumEmbeddeds(); i++ {
			if termSliceLike(u.EmbeddedType(i)) {
				return true
			}
		}
	}
	return false
}

func termSliceLike(t types.Type) bool {
	switch u := t.(type) {
	case *types.Union:
		for i := 0; i < u.Len(); i++ {
			if termSliceLike(u.Term(i).Type()) {
				return true
			}
		}
	case *types.Interface:
		return isSliceLike(u)
	default:
		u2 := t.Underlying()
		switch u2.(type) {
		case *types.Slice, *types.Array:
			return true
		}
	}
	return false
}

// indexRange converts the index of a slice or string range to int32. Go's
// index is int; Moxie's is int32.
func (e *emitter) indexRange(c *astutil.Cursor, n *ast.RangeStmt) {
	if n.Key == nil {
		return
	}
	if id, ok := n.Key.(*ast.Ident); ok && id.Name == "_" {
		return
	}
	tmp := ast.NewIdent("__moxie_i")
	var decl ast.Stmt
	if n.Tok == token.DEFINE {
		key, ok := n.Key.(*ast.Ident)
		if !ok {
			return
		}
		decl = &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{
			Names:  []*ast.Ident{key},
			Type:   ast.NewIdent("int32"),
			Values: []ast.Expr{&ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{tmp}}},
		}}}}
		n.Key = tmp
	} else {
		decl = &ast.AssignStmt{
			Lhs: []ast.Expr{n.Key},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{&ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{tmp}}},
		}
		n.Key = tmp
		n.Body.List = append([]ast.Stmt{decl}, n.Body.List...)
		c.Replace(&ast.BlockStmt{List: []ast.Stmt{
			&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{
				&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("__moxie_i")}, Type: ast.NewIdent("int")},
			}}},
			n,
		}})
		return
	}
	n.Body.List = append([]ast.Stmt{decl}, n.Body.List...)
}

// intRange lowers range-over-integer to a counted int32 loop.
func (e *emitter) intRange(c *astutil.Cursor, n *ast.RangeStmt) {
	key := ast.NewIdent("__moxie_i")
	if id, ok := n.Key.(*ast.Ident); ok && id.Name != "_" {
		key = id
	}
	init := &ast.AssignStmt{Lhs: []ast.Expr{key}, Tok: token.DEFINE, Rhs: []ast.Expr{ast.NewIdent("int32(0)")}}
	if n.Tok == token.ASSIGN {
		init.Tok = token.ASSIGN
	}
	c.Replace(&ast.ForStmt{
		Init: init,
		Cond: &ast.BinaryExpr{
			X:  key,
			Op: token.LSS,
			Y:  &ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{n.X}},
		},
		Post: &ast.IncDecStmt{X: key, Tok: token.INC},
		Body: n.Body,
	})
}

// mapRange replaces `for k, v := range m` over a map with a deterministic walk
// over sorted keys. Go randomises map iteration; Moxie orders it.
func (e *emitter) mapRange(c *astutil.Cursor, n *ast.RangeStmt) {
	t := e.info.TypeOf(n.X)
	if t == nil {
		return
	}
	if _, ok := t.Underlying().(*types.Map); !ok {
		return
	}
	keyName := "__moxie_key"
	if id, ok := n.Key.(*ast.Ident); ok && id.Name != "_" {
		keyName = id.Name
		// The emitted map has Go string keys, so the range variable is a Go
		// string even though the Moxie type reads as text.
		if m, ok := t.Underlying().(*types.Map); ok {
			if b, ok := m.Key().Underlying().(*types.Basic); ok && b.Kind() == types.String {
				if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
					e.goStringVar[v] = true
				}
			}
		}
	}
	key := ast.NewIdent(keyName)
	body := make([]ast.Stmt, 0, len(n.Body.List)+1)
	if v, ok := n.Value.(*ast.Ident); ok && v.Name != "_" {
		body = append(body, &ast.AssignStmt{
			Lhs: []ast.Expr{v},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{&ast.IndexExpr{X: n.X, Index: key}},
		})
	}
	body = append(body, n.Body.List...)
	c.Replace(&ast.RangeStmt{
		Key:   ast.NewIdent("_"),
		Value: key,
		Tok:   token.DEFINE,
		X:     &ast.CallExpr{Fun: e.runSel("SortedKeys"), Args: []ast.Expr{n.X}},
		Body:  &ast.BlockStmt{List: body},
	})
}

// sliceAddrArg takes the address of a slice argument. A named slice type is
// converted to its element slice first: Resize is generic over []T and a
// *chunkList is not a *[]T, so inference would fail.
func (e *emitter) sliceAddrArg(arg ast.Expr, t types.Type) ast.Expr {
	addr := &ast.UnaryExpr{Op: token.AND, X: arg}
	if t == nil || e.file == nil {
		return addr
	}
	if isTextType(t) {
		// Text is []byte, and the emitter keeps some of it as a Go string; the
		// conversion makes the pointer match whichever spelling the variable has.
		return &ast.CallExpr{
			Fun:  &ast.ParenExpr{X: &ast.StarExpr{X: &ast.ArrayType{Elt: ast.NewIdent("byte")}}},
			Args: []ast.Expr{addr},
		}
	}
	if _, named := t.(*types.Named); !named {
		return addr
	}
	sl, ok := t.Underlying().(*types.Slice)
	if !ok {
		return addr
	}
	elem := typeToExpr(sl.Elem(), e.file.Name.Name, false)
	if elem == nil {
		return addr
	}
	return &ast.CallExpr{
		Fun:  &ast.ParenExpr{X: &ast.StarExpr{X: &ast.ArrayType{Elt: elem}}},
		Args: []ast.Expr{addr},
	}
}

// sliceCall returns the runtime slice helper name when call is Push or Put,
// whether it is still the builtin or already rewritten. Those return the grown
// or advanced header and the statement form has to store it back; resize writes
// the caller's header through its own pointer argument, so it is not a
// store-back statement.
func (e *emitter) sliceCall(call *ast.CallExpr) (string, bool) {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		switch fun.Name {
		case "push":
			return "Push", true
		case "put":
			return "Put", true
		}
	case *ast.SelectorExpr:
		if id, ok := fun.X.(*ast.Ident); ok && id.Name == "moxierun" {
			switch fun.Sel.Name {
			case "Push", "Put":
				return fun.Sel.Name, true
			}
		}
	}
	return "", false
}

func (e *emitter) call(c *astutil.Cursor, n *ast.CallExpr) {
	if e.binaryRead(n) {
		return
	}
	e.spreadAny(n)
	e.fmtShimSpread(n)
	e.textArgs(n)
	e.numericArgs(n)
	e.genericInts(n)
	if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "unsafe" {
			switch sel.Sel.Name {
			case "String":
				c.Replace(&ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{n}})
				return
			case "TypeOf":
				// The declaration yields unsafe.Pointer and the token is the type
				// descriptor, not a reflect.Type: the value is compared and handed
				// to runtime.RawType conversions.
				n.Fun = e.runSel("TypeOf")
				e.usesRun = true
				return
			case "StringData":
				if len(n.Args) == 1 {
					n.Args[0] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Args[0]}}
				}
			}
		}
	}
	// string(x) is an identity on Moxie text; the output type is already
	// []byte. string(rune) is a real conversion and stays.
	if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "string" && len(n.Args) == 1 {
		if isTextType(e.info.TypeOf(n.Args[0])) {
			c.Replace(n.Args[0])
			return
		}
	}
	// cmp.Compare / cmp.Less on text: Go's cmp.Ordered does not include []byte.
	if sel, ok := n.Fun.(*ast.SelectorExpr); ok && len(n.Args) == 2 {
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "cmp" {
			if t := e.info.TypeOf(n.Args[0]); t != nil && isTextType(t) {
				switch sel.Sel.Name {
				case "Compare":
					c.Replace(&ast.CallExpr{Fun: e.runSel("CompareText"), Args: n.Args})
					return
				case "Less":
					c.Replace(&ast.CallExpr{Fun: e.runSel("LessText"), Args: n.Args})
					return
				}
			}
		}
	}
	// unsafe.Pointer(x) needs a pointer operand in Go.
	if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Pointer" && len(n.Args) == 1 {
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "unsafe" {
			// A float's bits are read through a pointer in Moxie's codec; a
			// uintptr is already pointer-shaped and must not be addressed.
			if t := e.info.TypeOf(n.Args[0]); t != nil {
				if b, ok := t.Underlying().(*types.Basic); ok {
					if b.Kind() == types.Float32 || b.Kind() == types.Float64 {
						n.Args[0] = &ast.UnaryExpr{Op: token.AND, X: n.Args[0]}
					}
				}
			}
		}
	}
	// slices.Sort on text entries orders by bytes: Go's sort needs
	// cmp.Ordered and []byte is not in it.
	if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Sort" && len(n.Args) == 1 {
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "slices" {
			if t := e.info.TypeOf(n.Args[0]); t != nil {
				if sl, ok := t.Underlying().(*types.Slice); ok {
					if eb, ok := sl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.Uint8 {
						n.Fun = e.runSel("SortBytes")
						e.usesRun = true
						return
					}
					if eb, ok := sl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.String {
						n.Fun = e.runSel("SortText")
						e.usesRun = true
						return
					}
					if isByteSlice(sl.Elem()) {
						n.Fun = e.runSel("SortText")
						e.usesRun = true
						return
					}
				}
			}
		}
	}
	// []rune(text) has no Go conversion from []byte.
	if at, ok := n.Fun.(*ast.ArrayType); ok && len(n.Args) == 1 {
		if id, ok := at.Elt.(*ast.Ident); ok && id.Name == "rune" && isTextType(e.info.TypeOf(n.Args[0])) {
			c.Replace(&ast.CallExpr{Fun: e.runSel("Runify"), Args: []ast.Expr{n.Args[0]}})
			e.usesRun = true
			return
		}
	}
	// A text literal: []byte("x") becomes one fresh object per occurrence.
	if isByteConversion(n.Fun) && len(n.Args) == 1 {
		if lit, ok := n.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if e.keep[lit] {
				c.Replace(lit)
			} else if e.isMapKey(c, n) {
				// A map key is a Go string, not text.
				c.Replace(lit)
			} else {
				c.Replace(&ast.CallExpr{Fun: e.runSel("Lit"), Args: []ast.Expr{lit}})
			}
			return
		}
	}
	// error has Error() in Go; Moxie gives it String() as well.
	if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "String" && len(n.Args) == 0 {
		if t := e.info.TypeOf(sel.X); t != nil {
			if errType := types.Universe.Lookup("error").Type(); types.Identical(t, errType) {
				sel.Sel = ast.NewIdent("Error")
				return
			}
		}
	}
	// A builtin type's String() method has no Go method; format it.
	if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "String" && len(n.Args) == 0 {
		if fn, ok := e.info.ObjectOf(sel.Sel).(*types.Func); ok && fn.Pkg() != nil {
			// A user-declared String method on a named basic type must be
			// called, not formatted numerically. Builtin basic types keep the
			// numeric formatting.
			if _, named := e.info.TypeOf(sel.X).(*types.Named); named {
				return
			}
		}
		if t := e.info.TypeOf(sel.X); t != nil {
			if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat) != 0 {
				c.Replace(&ast.CallExpr{Fun: e.runSel("Text"), Args: []ast.Expr{sel.X}})
				return
			}
		}
	}
	name, ok := identName(n.Fun)
	if !ok {
		return
	}
	switch name {
	case "push":
		// A string is a []byte, so push onto a string takes another string: the element
		// type is byte, and the generic Push would infer byte and reject the whole string.
		if isTextish(e.info.TypeOf(n.Args[0])) && textishAll(e.info, n.Args[1:]) {
			// `push(s, tail...)` means "append these bytes"; the runtime takes the bytes, so
			// the spread goes away with the ellipsis that expressed it.
			n.Ellipsis = token.NoPos
			for i := 1; i < len(n.Args); i++ {
				n.Args[i] = e.asBytes(n.Args[i])
			}
			// A push statement appends into the variable. The generic path gets its
			// reassignment from the statement rewrite; this one is emitted as a store through
			// the variable's address so it needs no rewrite and no result.
			if _, isStmt := c.Parent().(*ast.ExprStmt); isStmt {
				n.Fun = e.runSel("PushTextIn")
				n.Args[0] = &ast.UnaryExpr{Op: token.AND, X: n.Args[0]}
			} else {
				n.Fun = e.runSel("PushText")
			}
			return
		}
		// Each argument is EITHER one element OR a whole slice of the same type:
		// `push(b, '"', k)` appends a byte and then every byte of k, and there is
		// no ellipsis to write. The destination decides per argument, so a caller
		// never has to know which of its values are long. Go's variadic call
		// cannot mix the two, so a call that does is folded into one call per
		// argument: Push(Push(s, a), b...).
		dest := exprTypeOf(n.Args[0], e.info)
		if _, isParam := dest.(*types.TypeParam); isParam {
			// The destination's own type is a type parameter constrained to a
			// slice. Go cannot convert *S to *[]E, so the pointer keeps its type
			// and the runtime helper dereferences it and stores the grown header
			// back through it.
			n.Fun = e.runSel("PushG")
			for i := 1; i < len(n.Args); i++ {
				n.Args[i] = e.asBytes(n.Args[i])
			}
			e.interfaceElements(n, 0)
			break
		}
		spread := make([]bool, len(n.Args))
		anySpread := false
		for i := 1; i < len(n.Args); i++ {
			t := exprTypeOf(n.Args[i], e.info)
			if dest != nil && t != nil && types.AssignableTo(t, dest) {
				spread[i] = true
				anySpread = true
				continue
			}
			// A text element in a text destination is a slice of bytes, whatever
			// go/types says about string-to-[]byte assignment: it is spread, not
			// one element. Without this the element was coerced to a single byte
			// and `push(dst, x.String(), ',')` handed Push a []byte where it had
			// already inferred byte.
			if isTextish(dest) && (isTextish(t) || e.argIsText(n.Args[i])) {
				spread[i] = true
				anySpread = true
			}
		}
		if !anySpread {
			n.Fun = e.runSel("Push")
			for i := 1; i < len(n.Args); i++ {
				n.Args[i] = e.asBytes(n.Args[i])
				n.Args[i] = e.toByteElem(n.Args[0], n.Args[i])
			}
			e.interfaceElements(n, 0)
			break
		}
		var acc ast.Expr = n.Args[0]
		for i := 1; i < len(n.Args); i++ {
			arg := e.asBytes(n.Args[i])
			if !spread[i] {
				arg = e.toByteElem(n.Args[0], arg)
			}
			call := &ast.CallExpr{Fun: e.runSel("Push"), Args: []ast.Expr{acc, arg}}
			if spread[i] {
				// The argument may have been replaced by a converted node with no
				// position, and go/printer only writes "..." when Ellipsis is valid.
				call.Ellipsis = n.Lparen
				if !call.Ellipsis.IsValid() {
					call.Ellipsis = token.Pos(1)
				}
			}
			acc = call
		}
		e.usesRun = true
		c.Replace(acc)
		return
	case "put":
		n.Fun = e.runSel("Put")
		for i := 2; i < len(n.Args); i++ {
			n.Args[i] = e.asBytes(n.Args[i])
			n.Args[i] = e.toByteElem(n.Args[0], n.Args[i])
		}
		e.interfaceElements(n, 1)
	case "resize":
		// resize writes the caller's header and returns it, so the argument goes
		// by address. An argument with no variable (a call result, a composite
		// literal) has nothing to write, and takes the value form.
		// A type parameter has no address to take: *S is not *[]E, so a generic
		// keeps the value form, the same exclusion the reference-parameter rule
		// has for generic functions.
		_, isTypeParam := e.info.TypeOf(n.Args[0]).(*types.TypeParam)
		if isTypeParam {
			// Same reason as push: the header lives in a variable of type S, and
			// *S can be dereferenced and stored back but never converted to
			// *[]E.
			n.Fun = e.runSel("ResizeG")
			break
		}
		if e.info != nil && len(n.Args) > 0 && !isTypeParam && addressable(n.Args[0], e.info) {
			n.Fun = e.runSel("Resize")
			n.Args[0] = e.sliceAddrArg(n.Args[0], e.info.TypeOf(n.Args[0]))
		} else {
			n.Fun = e.runSel("ResizeTmp")
		}
		if len(n.Args) > 1 {
			if t := e.info.TypeOf(n.Args[1]); t != nil {
				if b, ok := t.Underlying().(*types.Basic); !ok || b.Kind() != types.Int32 {
					n.Args[1] = &ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{n.Args[1]}}
				}
			}
		}
		kept := isKeptStringExpr(n.Args[0])
		if !kept && len(n.Args) == 2 {
			if id, ok := n.Args[0].(*ast.Ident); ok && e.stringVars[e.varOf(id)] {
				kept = true
			}
		}
		if len(n.Args) == 2 && kept {
			if t := e.info.TypeOf(n.Args[0]); t != nil {
				if b, ok := t.Underlying().(*types.Basic); ok && b.Kind() == types.String {
					// The destination is a Go string (a kept String method
					// result); resize its bytes and convert back so the
					// assignment keeps its type.
					inner := &ast.CallExpr{Fun: e.runSel("Resize"), Args: []ast.Expr{
						&ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{n.Args[0]}},
						n.Args[1],
					}}
					c.Replace(&ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{inner}})
					return
				}
			}
		}
	case "println":
		n.Fun = e.runSel("Println")
	case "print":
		n.Fun = e.runSel("Print")
	case "len", "cap", "copy":
		if _, ok := c.Parent().(*ast.ExprStmt); ok {
			return
		}
		if len(n.Args) == 1 {
			if _, ok := e.customMapOf(n.Args[0]); ok {
				c.Replace(&ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{
					&ast.CallExpr{Fun: &ast.SelectorExpr{X: n.Args[0], Sel: ast.NewIdent("Len")}},
				}})
				return
			}
		}
		c.Replace(&ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{n}})
	case "panic":
		n.Fun = e.runSel("Fatal")
	case "__shutdown":
		name := "Shutdown"
		if e.target != "host" {
			name = "ShutdownChan"
		}
		c.Replace(&ast.CallExpr{Fun: e.runSel(name)})
	case "clear":
		if len(n.Args) == 1 {
			if _, ok := e.customMapOf(n.Args[0]); ok {
				c.Replace(&ast.CallExpr{
					Fun: &ast.SelectorExpr{X: n.Args[0], Sel: ast.NewIdent("Clear")},
				})
				return
			}
		}
	case "delete":
		if len(n.Args) == 2 {
			if _, ok := e.customMapOf(n.Args[0]); ok {
				c.Replace(&ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: n.Args[0], Sel: ast.NewIdent("Delete")},
					Args: []ast.Expr{n.Args[1]},
				})
				return
			}
		}
		e.deleteKey(n)
	case "spawn":
		e.spawn(c, n)
	case "__slicealloc":
		e.sliceAlloc(c, n)
	case "__moxie_concat", "__moxie_concat_move":
		e.toRun(n, "Concat")
	case "__moxie_concat_n":
		e.toRun(n, "ConcatN")
	case "__moxie_eq":
		e.toRun(n, "BytesEqual")
	case "__moxie_lt":
		e.toRun(n, "BytesLess")
	}
}

func isSliceType(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Slice)
	return ok
}

func (e *emitter) binary(c *astutil.Cursor, n *ast.BinaryExpr) {
	if n.Op == token.OR {
		tx, ty := e.info.TypeOf(n.X), e.info.TypeOf(n.Y)
		if isSliceType(tx) && isSliceType(ty) && !isTextType(tx) && !isTextType(ty) {
			c.Replace(&ast.CallExpr{Fun: e.runSel("ConcatSlice"), Args: []ast.Expr{n.X, n.Y}})
			return
		}
	}
	if n.Op == token.ADD && !isLiteralText(n.X) && !isLiteralText(n.Y) {
		// '+' on text is a compile error in Moxie; only the loader's
		// literal-folding form survives to this point.
	} else if (n.Op == token.ADD || n.Op == token.OR) && (isTextType(e.info.TypeOf(n.X)) && isTextType(e.info.TypeOf(n.Y)) || isTextExpr(n.X) && isTextExpr(n.Y)) {
		c.Replace(&ast.CallExpr{Fun: e.runSel("Concat"), Args: []ast.Expr{e.asBytes(n.X), e.asBytes(n.Y)}})
		return
	}
	switch n.Op {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR,
		token.SHL, token.SHR, token.AND_NOT, token.LSS, token.GTR, token.LEQ, token.GEQ, token.EQL, token.NEQ:
		tx, ty := e.info.TypeOf(n.X), e.info.TypeOf(n.Y)
		if tx != nil && ty != nil {
			bx, okx := tx.Underlying().(*types.Basic)
			by, oky := ty.Underlying().(*types.Basic)
			if okx && oky && mixedWidth(bx.Kind(), by.Kind()) {
				switch {
				case bx.Kind() == types.Int:
					n.X = &ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{n.X}}
				case by.Kind() == types.Int:
					n.Y = &ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{n.Y}}
				case bx.Kind() == types.Uint:
					n.X = &ast.CallExpr{Fun: ast.NewIdent("uint32"), Args: []ast.Expr{n.X}}
				case by.Kind() == types.Uint:
					n.Y = &ast.CallExpr{Fun: ast.NewIdent("uint32"), Args: []ast.Expr{n.Y}}
				}
			}
		}
	}
	if n.Op != token.EQL && n.Op != token.NEQ {
		return
	}
	if isLitCall(n.X) || isLitCall(n.Y) {
		// A literal already wrapped in moxierun.Lit has no type info, but its
		// left-hand side is text: the comparison is by bytes.
		other := n.Y
		if isLitCall(n.Y) {
			other = n.X
		}
		if t := e.info.TypeOf(other); t != nil && isTextType(t) {
			fn := "BytesEqual"
			if n.Op == token.NEQ {
				fn = "BytesNotEqual"
			}
			c.Replace(&ast.CallExpr{Fun: e.runSel(fn), Args: []ast.Expr{e.asBytes(n.X), e.asBytes(n.Y)}})
			return
		}
	}
	if isNilIdent(n.X) || isNilIdent(n.Y) {
		return
	}
	tx, ty := e.info.TypeOf(n.X), e.info.TypeOf(n.Y)
	if tx == nil || ty == nil {
		return
	}
	// A Moxie struct or array that contains text is still comparable; Go
	// rejects the comparison, so compare structurally.
	if types.Identical(tx, ty) && !comparableInGo(tx) {
		switch tx.Underlying().(type) {
		case *types.Struct, *types.Array:
			eq := &ast.CallExpr{Fun: e.runSel("Equal"), Args: []ast.Expr{n.X, n.Y}}
			var expr ast.Expr = eq
			if n.Op == token.NEQ {
				expr = &ast.UnaryExpr{Op: token.NOT, X: eq}
			}
			c.Replace(expr)
			return
		}
	}
	if _, ok := tx.Underlying().(*types.Slice); !ok {
		return
	}
	if _, ok := ty.Underlying().(*types.Slice); !ok {
		return
	}
	eq := &ast.CallExpr{Fun: e.runSel("SliceEqual"), Args: []ast.Expr{n.X, n.Y}}
	var expr ast.Expr = eq
	if n.Op == token.NEQ {
		expr = &ast.UnaryExpr{Op: token.NOT, X: eq}
	}
	c.Replace(expr)
}

// comparableInGo reports whether a Moxie type stays comparable after emission.
// Moxie text is a basic string to go/types but becomes []byte, so a struct or
// array carrying text is not comparable in the emitted Go.
func comparableInGo(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.String && u.Kind() != types.UntypedString
	case *types.Slice, *types.Map, *types.Interface:
		return false
	case *types.Pointer:
		return true
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if !comparableInGo(u.Field(i).Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return comparableInGo(u.Elem())
	}
	return true
}

// isMapKey reports whether the conversion is used as a map key.
func (e *emitter) isMapKey(c *astutil.Cursor, n *ast.CallExpr) bool {
	switch p := c.Parent().(type) {
	case *ast.KeyValueExpr:
		return p.Key == n
	case *ast.IndexExpr:
		if p.Index != n {
			return false
		}
		if t := e.info.TypeOf(p.X); t != nil {
			if _, custom := customMap(t); custom {
				return false
			}
			_, ok := t.Underlying().(*types.Map)
			return ok
		}
	}
	return false
}

// mapIndex converts a []byte key to the Go string a map key uses.
func (e *emitter) mapIndex(n *ast.IndexExpr) {
	xt := e.info.TypeOf(n.X)
	if xt == nil {
		return
	}
	mt, ok := xt.Underlying().(*types.Map)
	if !ok {
		return
	}
	if !isGoString(mt.Key()) || isStringConv(n.Index) {
		return
	}
	n.Index = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Index}}
}

func isGoString(t types.Type) bool {
	// Only the predeclared string: a named string type is a different type in
	// Go, and wrapping its key in string(...) would change the map's key type.
	return types.Identical(t, types.Typ[types.String])
}

func isByteSlice(t types.Type) bool {
	if t == nil {
		return false
	}
	sl, ok := t.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := sl.Elem().Underlying().(*types.Basic)
	return ok && b.Kind() == types.Uint8
}

func (e *emitter) deleteKey(n *ast.CallExpr) {
	if len(n.Args) != 2 {
		return
	}
	mt, ok := e.info.TypeOf(n.Args[0]).Underlying().(*types.Map)
	if !ok {
		return
	}
	if isGoString(mt.Key()) && !isStringConv(n.Args[1]) {
		n.Args[1] = &ast.CallExpr{Fun: ast.NewIdent("string"), Args: []ast.Expr{n.Args[1]}}
	}
}

func (e *emitter) sliceAlloc(c *astutil.Cursor, n *ast.CallExpr) {
	if len(n.Args) < 2 {
		e.err(n.Pos(), "__slicealloc needs a type and a size")
		return
	}
	args := n.Args
	if _, isChan := n.Args[0].(*ast.ChanType); isChan && len(args) > 2 {
		args = args[:2]
	}
	c.Replace(&ast.CallExpr{Fun: ast.NewIdent("make"), Args: args})
}

// binaryRead rewrites Moxie's binary.Read(r, order, unsafe.TypeOf(x),
// unsafe.Pointer(&x)) into the pointer-typed form, which needs no descriptor.
func (e *emitter) binaryRead(n *ast.CallExpr) bool {
	sel, ok := callFun(n.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Read" || len(n.Args) != 4 {
		return false
	}
	if id, ok := sel.X.(*ast.Ident); !ok || id.Name != "binary" {
		return false
	}
	typ, ok := n.Args[2].(*ast.CallExpr)
	// The traversal is post-order, so the descriptor call may already have been
	// rewritten to moxierun.TypeOf by the time the enclosing Read is seen.
	if !ok || (!isSelectorFunc(typ.Fun, "unsafe", "TypeOf") &&
		!isSelectorFunc(typ.Fun, "reflect", "TypeOf") &&
		!isSelectorFunc(typ.Fun, "moxierun", "TypeOf")) {
		return false
	}
	ptr, ok := n.Args[3].(*ast.CallExpr)
	if !ok || !isSelectorFunc(ptr.Fun, "unsafe", "Pointer") || len(ptr.Args) != 1 {
		return false
	}
	n.Fun = e.runSel("BinaryReadAs")
	// The byte order goes across as its integer value.
	order := ast.Expr(&ast.CallExpr{Fun: ast.NewIdent("int32"), Args: []ast.Expr{n.Args[1]}})
	n.Args = []ast.Expr{n.Args[0], order, ptr.Args[0]}
	return true
}

func isSelectorFunc(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// spreadAny widens a typed spread into a variadic ...any parameter. Go has no
// slice covariance, so fmt.Fprintf(w, s...) with []Stringer does not compile.
func (e *emitter) spreadAny(n *ast.CallExpr) {
	if !n.Ellipsis.IsValid() || len(n.Args) == 0 {
		return
	}
	shimF := false
	if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "fmt" {
			switch sel.Sel.Name {
			case "Fprint", "Fprintf", "Fprintln", "Print", "Println", "Printf", "Append", "Appendf", "Appendln", "Sprint", "Sprintln", "Sprintf", "Sprintsp":
				shimF = true
			}
		}
	}
	if !shimF {
		sig, ok := e.info.TypeOf(n.Fun).(*types.Signature)
		if !ok || !sig.Variadic() {
			return
		}
		last := sig.Params().At(sig.Params().Len() - 1).Type()
		sl, ok := last.(*types.Slice)
		if !ok {
			return
		}
		iface, ok := sl.Elem().Underlying().(*types.Interface)
		if !ok || iface.NumMethods() != 0 {
			return
		}
	}
	arg := n.Args[len(n.Args)-1]
	at := e.info.TypeOf(arg)
	if at == nil {
		return
	}
	as, ok := at.Underlying().(*types.Slice)
	if !ok {
		return
	}
	if ei, ok := as.Elem().Underlying().(*types.Interface); ok && ei.NumMethods() == 0 {
		return
	}
	n.Args[len(n.Args)-1] = &ast.CallExpr{Fun: e.runSel("AnySlice"), Args: []ast.Expr{arg}}
}

func (e *emitter) toRun(n *ast.CallExpr, name string) {
	for i, a := range n.Args {
		n.Args[i] = e.asBytes(a)
	}
	n.Fun = e.runSel(name)
}

// asBytes converts a Go string expression to text where a runtime helper takes
// []byte. The front end keeps string() conversions in a few boundary places.
func (e *emitter) asBytes(x ast.Expr) ast.Expr {
	if el, ok := x.(*ast.Ellipsis); ok {
		el.Elt = e.asBytes(el.Elt)
		return el
	}
	t := e.info.TypeOf(x)
	if t == nil {
		if sel, ok := x.(*ast.SelectorExpr); ok {
			if c, ok := e.info.ObjectOf(sel.Sel).(*types.Const); ok {
				t = c.Type()
			}
		}
	}
	if t == nil {
		return x
	}
	b, ok := t.Underlying().(*types.Basic)
	if !ok || (b.Kind() != types.String && b.Kind() != types.UntypedString) {
		return x
	}
	return &ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{x}}
}

// isLitCall reports a text literal the emitter already wrapped: the syntactic
// form carries the type the type checker no longer has for the new node.
func isLitCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "moxierun" && sel.Sel.Name == "Lit"
}

// toByteElem converts an element of a named byte-slice type to plain []byte when
// the destination slice holds []byte. Go keeps `cryptobyte.String` and `[]byte`
// distinct while Moxie's string is one type.
func (e *emitter) toByteElem(slice, arg ast.Expr) ast.Expr {
	st := e.info.TypeOf(slice)
	if st == nil {
		return arg
	}
	sl, ok := st.Underlying().(*types.Slice)
	if !ok {
		return arg
	}
	elemText := false
	if eb, ok := sl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.Uint8 {
		elemText = true
	}
	if esl, ok := sl.Elem().Underlying().(*types.Slice); ok {
		if eb, ok := esl.Elem().Underlying().(*types.Basic); ok && eb.Kind() == types.Uint8 {
			elemText = true
		}
	}
	if !elemText {
		return arg
	}
	at := e.info.TypeOf(arg)
	if at == nil {
		return arg
	}
	named, ok := at.(*types.Named)
	if !ok {
		return arg
	}
	if _, isSlice := named.Underlying().(*types.Slice); !isSlice {
		return arg
	}
	if types.Identical(named, sl.Elem()) {
		return arg
	}
	return &ast.CallExpr{Fun: &ast.ArrayType{Elt: ast.NewIdent("byte")}, Args: []ast.Expr{arg}}
}

func (e *emitter) runSel(name string) *ast.SelectorExpr {
	e.usesRun = true
	return &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent(name)}
}

// isKeptStringExpr reports whether an expression is emitted as a Go string
// rather than Moxie text: a call to a String/Error method, whose named result
// is kept as a Go string so it can satisfy the Go interfaces.
// conversionKind reports the basic kind when expr is `T(x)` for a predeclared
// basic T. The emitter adds those casts itself, so the node has no type info
// and the Stringer conversion for a variadic must still see a number.
func conversionKind(expr ast.Expr) (types.BasicKind, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return 0, false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return 0, false
	}
	switch id.Name {
	case "int8":
		return types.Int8, true
	case "int16":
		return types.Int16, true
	case "int32":
		return types.Int32, true
	case "int64":
		return types.Int64, true
	case "uint8", "byte":
		return types.Uint8, true
	case "uint16":
		return types.Uint16, true
	case "uint32":
		return types.Uint32, true
	case "uint64":
		return types.Uint64, true
	case "uintptr":
		return types.Uintptr, true
	case "float32":
		return types.Float32, true
	case "float64":
		return types.Float64, true
	case "bool":
		return types.Bool, true
	}
	return 0, false
}

// stringerFor names the runtime adapter for a basic kind, whose Moxie form has
// a String method and whose Go form does not.
func stringerFor(k types.BasicKind) string {
	switch k {
	case types.Int32, types.Int16, types.Int8:
		return "AsStringerInt32"
	case types.Int64, types.Int:
		return "AsStringerInt64"
	case types.Uint32, types.Uint16, types.Uint8:
		return "AsStringerUint32"
	case types.Uint64, types.Uint, types.Uintptr:
		return "AsStringerUint64"
	case types.Float32:
		return "AsStringerFloat32"
	case types.Float64:
		return "AsStringerFloat64"
	case types.Bool:
		return "AsStringerBool"
	}
	return ""
}

// isTextish reports whether t is Moxie text: a basic string or a byte slice.
// argIsText reports whether an argument is text by its syntax when go/types has
// no entry for it. A slice literal lowered to make([]byte, n) has no recorded
// type by this point, and treating it as one BYTE made Push take a []byte where
// it had already inferred byte.
func (e *emitter) argIsText(x ast.Expr) bool {
	if isTextish(exprTypeOf(x, e.info)) || isTextExpr(x) {
		return true
	}
	switch v := x.(type) {
	case *ast.CompositeLit:
		return isByteSliceTypeExpr(v.Type)
	case *ast.CallExpr:
		if id, ok := v.Fun.(*ast.Ident); ok && (id.Name == "make" || id.Name == "__slicealloc") && len(v.Args) > 0 {
			return isByteSliceTypeExpr(v.Args[0])
		}
	}
	return false
}

func isTextish(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.String
	case *types.Slice:
		if b, ok := u.Elem().Underlying().(*types.Basic); ok {
			return b.Kind() == types.Uint8
		}
	}
	return false
}

// isFmtStringer reports whether t is fmt.Stringer in Moxie terms.
func isFmtStringer(t types.Type) bool {
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == "fmt" && named.Obj().Name() == "Stringer"
}

func isKeptStringExpr(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return sel.Sel.Name == "String" || sel.Sel.Name == "Error"
}

func identName(e ast.Expr) (string, bool) {
	id, ok := e.(*ast.Ident)
	if !ok {
		return "", false
	}
	return id.Name, true
}

func isStringConv(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "string"
}

func isNilIdent(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "nil"
}

// compositeStringer wraps a slice, array or map argument in the runtime renderer when the
// parameter wants a fmt.Stringer. Every Moxie type prints, but the generated Go has no method
// on a composite and fmt cannot walk one without reflection.
func compositeStringer(sel func(string) *ast.SelectorExpr, e ast.Expr, at types.Type) ast.Expr {
	if at == nil {
		return nil
	}
	if b, ok := at.(*types.Basic); ok && b.Kind() == types.UntypedNil {
		// An untyped nil has no value to render, and AsStringerAny's type
		// parameter cannot be inferred from one.
		return nil
	}
	switch u := at.Underlying().(type) {
	case *types.Slice:
		if isTextType(at) || isByteSlice(at) {
			return nil
		}
		return &ast.CallExpr{Fun: sel("AsStringerSlice"), Args: []ast.Expr{e}}
	case *types.Array:
		return &ast.CallExpr{Fun: sel("AsStringerSlice"), Args: []ast.Expr{e}}
	case *types.Map:
		return &ast.CallExpr{Fun: sel("AsStringerMap"), Args: []ast.Expr{e}}
	case *types.Interface:
		// Already a Stringer or some other interface: nothing to render.
		_ = u
		return nil
	}
	return &ast.CallExpr{Fun: sel("AsStringerAny"), Args: []ast.Expr{e}}
}

// wrapFmtComposites renders the composite arguments of a fmt call, skipping the format
// string. A slice of text, a slice of anything and a map all print through Stringer in Moxie,
// and the generated Go has no method on either.
func (e *emitter) wrapFmtComposites(n *ast.CallExpr) {
	if n.Ellipsis.IsValid() {
		// `f(a...)` passes the elements themselves; there is nothing to render.
		return
	}
	for i := 1; i < len(n.Args); i++ {
		at := e.info.TypeOf(n.Args[i])
		if at == nil {
			// The synthetic test main and generated declarations have no entry for every
			// expression; a variable still names its own type.
			if id, ok := n.Args[i].(*ast.Ident); ok {
				if v, ok := e.info.ObjectOf(id).(*types.Var); ok {
					at = v.Type()
				}
			}
		}
		if at == nil {
			continue
		}
		switch at.Underlying().(type) {
		case *types.Slice, *types.Array, *types.Map:
		default:
			continue
		}
		if w := e.stringerWrap(n.Args[i], at); w != nil {
			n.Args[i] = w
			e.usesRun = true
		}
	}
}

// textishAll reports whether every expression is Moxie text.
func textishAll(info *types.Info, exprs []ast.Expr) bool {
	for _, e := range exprs {
		// A string literal is often rewritten to moxierun.Lit before the push is lowered, and
		// a call expression has no recorded type; it is still text.
		if !isTextish(info.TypeOf(e)) && !isLitCall(e) {
			return false
		}
	}
	return true
}

// fmtFuncValue replaces a fmt print function used as a value - not called - with an adapter
// carrying the Moxie signature.
//
// The fmt shim takes ...any so a verb call can pass a number through to Go's formatter. A
// Moxie function value of fmt.Sprint is func(a ...fmt.Stringer) []byte, which does not match
// that, so `S: fmt.Sprint` in a struct literal would not compile.
func (e *emitter) fmtFuncValue(c *astutil.Cursor, n *ast.SelectorExpr) bool {
	id, ok := n.X.(*ast.Ident)
	if !ok || id.Name != "fmt" {
		return false
	}
	if call, ok := c.Parent().(*ast.CallExpr); ok && call.Fun == n {
		return false
	}
	fn, ok := e.info.ObjectOf(n.Sel).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" {
		return false
	}
	src, ok := fmtAdapterSource(n.Sel.Name)
	if !ok {
		return false
	}
	expr, err := parser.ParseExpr(src)
	if err != nil {
		return false
	}
	c.Replace(expr)
	return true
}

// fmtAdapterSource returns a closure with the Moxie signature of one fmt function, boxed for
// the shim. Only the functions a program can sensibly store are covered: the rest would be a
// signature the emitter has to learn anyway, and failing to compile is louder than guessing.
func fmtAdapterSource(name string) (string, bool) {
	body := func(call, params, results, pre string, boxed bool) string {
		conv := ""
		if boxed {
			conv = " __a := make([]any, len(a)); for __i := range a { __a[__i] = a[__i].String() };"
			call = strings.Replace(call, "a...", "__a...", 1)
		}
		return "func(" + params + ") " + results + " {" + conv + " " + pre + "return fmt." + call + " }"
	}
	switch name {
	case "Sprint":
		return body("Sprint(a...)", "a ...fmt.Stringer", "[]byte", "", true), true
	case "Sprintln":
		return body("Sprintln(a...)", "a ...fmt.Stringer", "[]byte", "", true), true
	case "Sprintf":
		return body("Sprintf(string(format), a...)", "format []byte, a ...fmt.Stringer", "[]byte", "", true), true
	case "Print":
		return body("Print(a...)", "a ...fmt.Stringer", "(int32, error)", "", true), true
	case "Println":
		return body("Println(a...)", "a ...fmt.Stringer", "(int32, error)", "", true), true
	case "Printf":
		return body("Printf(format, a...)", "format []byte, a ...fmt.Stringer", "(int32, error)", "", true), true
	}
	return "", false
}

// namedBasicConv converts a value to a named type over the same basic kind. Moxie treats such
// a name as transparent - it is a width, not an invariant - so the checker accepts the
// assignment; the generated Go needs the conversion spelled out.
func namedBasicConv(info *types.Info, e ast.Expr, want types.Type, curPkg string) ast.Expr {
	if want == nil || e == nil {
		return e
	}
	if _, named := want.(*types.Named); !named {
		return e
	}
	wb, ok := want.Underlying().(*types.Basic)
	if !ok {
		return e
	}
	got := info.TypeOf(e)
	if got == nil {
		// A node the range pass synthesised is not in the type information, so ask the
		// expression: `int32(x)` has type int32 whatever x is. Without this a converted
		// range key was invisible here and the assignment kept its int32.
		got = conversionType(e)
	}
	if got == nil || types.Identical(got, want) {
		return e
	}
	gb, ok := got.Underlying().(*types.Basic)
	if !ok || gb.Kind() != wb.Kind() {
		return e
	}
	t := typeToExpr(want, curPkg, false)
	if t == nil {
		return e
	}
	return &ast.CallExpr{Fun: t, Args: []ast.Expr{e}}
}

// fmtShimSpread boxes a spread argument to the fmt shim. The shim takes ...any, and Go will
// not spread a []Stringer into []any, so the slice is converted.
func (e *emitter) fmtShimSpread(n *ast.CallExpr) {
	if !n.Ellipsis.IsValid() || len(n.Args) == 0 {
		return
	}
	sel, ok := n.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	obj, ok := e.info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || obj.Pkg() == nil || obj.Pkg().Path() != "fmt" {
		return
	}
	last := len(n.Args) - 1
	t := e.info.TypeOf(n.Args[last])
	if t == nil {
		return
	}
	sl, ok := t.Underlying().(*types.Slice)
	if !ok {
		return
	}
	if i, isIface := sl.Elem().Underlying().(*types.Interface); isIface && i.NumMethods() == 0 {
		return
	}
	n.Args[last] = &ast.CallExpr{Fun: e.runSel("AnySlice"), Args: []ast.Expr{n.Args[last]}}
	e.usesRun = true
}

// namedBasicCompare converts one operand of a comparison between a named type over a basic
// and its underlying type. Moxie treats the name as transparent; Go requires identical types.
func namedBasicCompare(info *types.Info, file *ast.File) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		be, ok := c.Node().(*ast.BinaryExpr)
		if !ok {
			return true
		}
		switch be.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		default:
			return true
		}
		x, y := info.TypeOf(be.X), info.TypeOf(be.Y)
		if x == nil || y == nil || types.Identical(x, y) {
			return true
		}
		xb, okx := x.Underlying().(*types.Basic)
		yb, oky := y.Underlying().(*types.Basic)
		if !okx || !oky || xb.Kind() != yb.Kind() {
			return true
		}
		// The named side is authoritative: the other operand is converted to it.
		if _, named := x.(*types.Named); named {
			if t := typeToExpr(x, file.Name.Name, false); t != nil {
				be.Y = &ast.CallExpr{Fun: t, Args: []ast.Expr{be.Y}}
			}
			return true
		}
		if _, named := y.(*types.Named); named {
			if t := typeToExpr(y, file.Name.Name, false); t != nil {
				be.X = &ast.CallExpr{Fun: t, Args: []ast.Expr{be.X}}
			}
		}
		return true
	})
}

// wrapStringerElements renders text elements of a []fmt.Stringer literal. The generated Go has
// no String method on []byte, so a literal built from strings would not compile.
func wrapStringerElements(info *types.Info, file *ast.File) {
	emit := func(e ast.Expr) ast.Expr {
		t := info.TypeOf(e)
		if t == nil {
			if isLitCall(e) {
				return &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("AsStringer")},
					Args: []ast.Expr{e},
				}
			}
			return e
		}
		if _, isIface := t.Underlying().(*types.Interface); isIface {
			return e
		}
		if b, ok := t.Underlying().(*types.Basic); ok {
			if b.Info()&types.IsString != 0 {
				return &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("AsStringer")},
					Args: []ast.Expr{e},
				}
			}
			if fn := stringerFor(b.Kind()); fn != "" {
				return &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent(fn)},
					Args: []ast.Expr{e},
				}
			}
		}
		return e
	}
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		cl, ok := c.Node().(*ast.CompositeLit)
		if !ok {
			return true
		}
		// A synthesised literal has no entry in the type info: "no type" is a
		// defined state here, not a failure, and there is nothing to check.
		t := info.TypeOf(cl)
		if t == nil {
			return true
		}
		sl, ok := t.Underlying().(*types.Slice)
		if !ok {
			return true
		}
		iface, ok := sl.Elem().Underlying().(*types.Interface)
		if !ok || iface.NumMethods() != 1 {
			return true
		}
		if m := iface.Method(0); m.Name() != "String" {
			return true
		}
		for i, elt := range cl.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				kv.Value = emit(kv.Value)
				cl.Elts[i] = kv
				continue
			}
			cl.Elts[i] = emit(elt)
		}
		return true
	})
}

// namedBasicRange converts a range key assigned into a named type over a basic.
//
// `for lvl = range names` assigns an int32 key into the named type, which Moxie allows and Go
// does not. An assignment target cannot carry a conversion, so the key lands in a temp and the
// converted value is assigned at the top of the body. This runs after the main rewrite: adding
// a statement to a body mid-walk disturbs the traversal that is rewriting the body's other
// statements.
func namedBasicRange(info *types.Info, file *ast.File) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		rs, ok := c.Node().(*ast.RangeStmt)
		if !ok || rs.Tok != token.ASSIGN || rs.Key == nil || rs.Value != nil || rs.Body == nil {
			return true
		}
		kt := info.TypeOf(rs.Key)
		if kt == nil {
			return true
		}
		if _, named := kt.(*types.Named); !named {
			return true
		}
		if b, ok := kt.Underlying().(*types.Basic); !ok || b.Info()&types.IsOrdered == 0 {
			return true
		}
		t := typeToExpr(kt, file.Name.Name, false)
		if t == nil {
			return true
		}
		tmp := ast.NewIdent("__moxie_rk")
		conv := &ast.CallExpr{Fun: t, Args: []ast.Expr{tmp}}
		assign := &ast.AssignStmt{Lhs: []ast.Expr{rs.Key}, Tok: token.ASSIGN, Rhs: []ast.Expr{conv}}
		rs.Body.List = append([]ast.Stmt{assign}, rs.Body.List...)
		rs.Key = tmp
		rs.Tok = token.DEFINE
		return true
	})
}

// sigOf returns the signature under a type, unwrapping a named function type. A Moxie
// function type declared with a name (type S func(...)) is a *Named, and a bare assertion to
// *types.Signature misses every call made through one.
func sigOf(t types.Type) *types.Signature {
	if t == nil {
		return nil
	}
	s, _ := t.Underlying().(*types.Signature)
	return s
}

// namedBasicConvPass applies the named-basic conversion over the finished tree, including the
// statements the rewrite generated.
func namedBasicConvPass(info *types.Info, file *ast.File) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		as, ok := c.Node().(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i := range as.Lhs {
			as.Rhs[i] = namedBasicConv(info, as.Rhs[i], info.TypeOf(as.Lhs[i]), file.Name.Name)
		}
		return true
	})
}

// mapSourceLines inserts a //line directive before the first real statement of each emitted
// function, naming the Moxie file and line it was written at.
//
// The program runs from the transpiled tree, so without this a stack trace, a panic or
// runtime.Caller all name a path inside the build cache - .../work/<hash>/pkg/log.go - which is
// not a file the reader wrote and not one they can open.
//
// The directive sits at the first statement rather than at the declaration because the emitter
// prepends a preamble - a nil-receiver guard is three lines - and a directive at the declaration
// would report every statement in the function as three lines past its true line. Frames report
// statements, so the statement is the position worth being exact about.
func mapSourceLines(fset *token.FileSet, file *ast.File, src []byte) []byte {
	type funcSpot struct {
		srcLine int // the first statement's source line
	}
	var spots []funcSpot
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || len(fd.Body.List) == 0 {
			continue
		}
		line := 0
		for _, stmt := range fd.Body.List {
			p := fset.Position(stmt.Pos())
			if !strings.HasSuffix(p.Filename, ".mx") {
				continue
			}
			line = p.Line
			break
		}
		if line == 0 {
			continue
		}
		spots = append(spots, funcSpot{srcLine: line})
	}
	if len(spots) == 0 {
		return src
	}
	name := fset.Position(file.Pos()).Filename
	lines := strings.SplitAfter(string(src), "\n")
	out := make([]string, 0, len(lines)+len(spots))
	next := 0
	pending := false // saw a "func " line, waiting for the body's first real line
	guard := 0       // brace depth inside a skipped nil-receiver guard
	for _, line := range lines {
		if pending {
			trimmed := strings.TrimSpace(line)
			if guard > 0 {
				guard += strings.Count(line, "{") - strings.Count(line, "}")
				out = append(out, line)
				continue
			}
			if trimmed == "" {
				out = append(out, line)
				continue
			}
			if strings.HasPrefix(trimmed, "if ") && strings.Contains(trimmed, "== nil {") {
				guard = strings.Count(line, "{") - strings.Count(line, "}")
				out = append(out, line)
				continue
			}
			out = append(out, "//line "+name+":"+strconv.Itoa(spots[next].srcLine)+"\n")
			next++
			pending = false
			out = append(out, line)
			continue
		}
		if next < len(spots) && strings.HasPrefix(line, "func ") {
			pending = true
			out = append(out, line)
			continue
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, ""))
}

// conversionType names the type of a conversion expression the emitter synthesised.
//
// The type information covers the source, not the nodes the emitter builds, so a pass that
// looks at a rewritten expression by type has to be able to read the conversion the previous
// pass wrote.
func conversionType(e ast.Expr) types.Type {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return nil
	}
	tn, ok := types.Universe.Lookup(id.Name).(*types.TypeName)
	if !ok {
		return nil
	}
	return tn.Type()
}

// multiValueArg reports whether a call's single argument expands to more than one value.
func multiValueArg(n *ast.CallExpr, info *types.Info) bool {
	if len(n.Args) != 1 {
		return false
	}
	call, ok := n.Args[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	sig, ok := info.TypeOf(call.Fun).(*types.Signature)
	if !ok {
		return false
	}
	return sig.Results().Len() > 1
}

// stringerWrap is compositeStringer with one exclusion: an expression that expands to several
// values is not one value to render. `t.Log(f())` with three results is Go's expansion of the
// result tuple, and wrapping it produced "too many arguments in call to
// moxierun.AsStringerAny".
func (e *emitter) stringerWrap(a ast.Expr, at types.Type) ast.Expr {
	if multiValueExpr(a, e.info) {
		return nil
	}
	return compositeStringer(e.runSel, a, at)
}

// multiValueExpr reports whether an expression is a call with more than one result.
func multiValueExpr(e ast.Expr, info *types.Info) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sig, ok := info.TypeOf(call.Fun).(*types.Signature)
	if !ok {
		return false
	}
	return sig.Results().Len() > 1
}

// expandTuple hoists a call whose single argument returns several values into temporaries, when
// the parameters those results land in are not those types.
//
// `t.Log(f())` is Go's expansion of f's results into Log's parameters. In Moxie every builtin has
// a String and Log takes ...fmt.Stringer, so each result needs the conversion the argument passes
// apply - and a conversion needs a node per value. The statement becomes
//
//	__moxie_v0, __moxie_v1, __moxie_v2 := f()
//	t.Log(<converted v0>, <converted v1>, <converted v2>)
//
// with the conversions applied by the ordinary argument pass to the identifiers.
func (e *emitter) expandTuple(c *astutil.Cursor, call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	inner, ok := call.Args[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	sig, ok := e.info.TypeOf(inner.Fun).(*types.Signature)
	if !ok || sig.Results().Len() < 2 {
		return false
	}
	outer, ok := e.info.TypeOf(call.Fun).(*types.Signature)
	if !ok {
		return false
	}
	need := false
	for i := 0; i < sig.Results().Len(); i++ {
		p := paramTypeAt(outer, i)
		if p == nil || !types.Identical(sig.Results().At(i).Type(), p) {
			need = true
			break
		}
	}
	if !need {
		return false
	}
	e.tupleSeq++
	n := sig.Results().Len()
	lhs := make([]ast.Expr, 0, n)
	args := make([]ast.Expr, 0, n)
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("__moxie_t%d_%d", e.tupleSeq, i)
		lhs = append(lhs, ast.NewIdent(name))
		// The argument pass cannot help here: it reads the type of each argument from the
		// type information, and a temporary the emitter just invented has no entry there.
		// The result types are known, so the conversion is chosen from them.
		args = append(args, e.renderArg(ast.NewIdent(name), sig.Results().At(i).Type()))
	}
	newCall := &ast.CallExpr{Fun: call.Fun, Args: args}
	c.Replace(&ast.BlockStmt{List: []ast.Stmt{
		&ast.AssignStmt{Lhs: lhs, Tok: token.DEFINE, Rhs: []ast.Expr{inner}},
		&ast.ExprStmt{X: newCall},
	}})
	return true
}

// paramTypeAt is the parameter a result at index i expands into, variadic unwrapped.
func paramTypeAt(sig *types.Signature, i int) types.Type {
	n := sig.Params().Len()
	if n == 0 {
		return nil
	}
	if sig.Variadic() && i >= n-1 {
		if s, ok := sig.Params().At(n - 1).Type().(*types.Slice); ok {
			return s.Elem()
		}
		return sig.Params().At(n - 1).Type()
	}
	if i < n {
		return sig.Params().At(i).Type()
	}
	return nil
}

// renderArg converts one value to the fmt.Stringer its parameter expects, choosing the wrapper
// from the value's own type. It is what the argument pass would do with the type information in
// hand, for a node that pass cannot see.
func (e *emitter) renderArg(ex ast.Expr, at types.Type) ast.Expr {
	if at == nil {
		return ex
	}
	// error carries Error and String here, so it is found by the method, not by counting them.
	if iface, ok := at.Underlying().(*types.Interface); ok {
		for i := 0; i < iface.NumMethods(); i++ {
			m := iface.Method(i)
			if sig, ok := m.Type().(*types.Signature); ok && m.Name() == "Error" && sig.Params().Len() == 0 {
				e.usesRun = true
				return &ast.CallExpr{Fun: e.runSel("AsErrorStringer"), Args: []ast.Expr{ex}}
			}
		}
	}
	if isTextish(at) || isByteSlice(at) {
		e.usesRun = true
		return &ast.CallExpr{Fun: e.runSel("AsStringer"), Args: []ast.Expr{ex}}
	}
	if b, ok := at.Underlying().(*types.Basic); ok {
		if fn := stringerFor(b.Kind()); fn != "" {
			e.usesRun = true
			return &ast.CallExpr{Fun: e.runSel(fn), Args: []ast.Expr{ex}}
		}
	}
	if w := compositeStringer(e.runSel, ex, at); w != nil {
		e.usesRun = true
		return w
	}
	return ex
}

// isStringLike reports a string or a named type over one.
func isStringLike(t types.Type) (yes bool) {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

// mutatorStatements turns a bare `push(s, v)` statement into `s = push(s, v)` before the walk.
//
// The walk visits a call before the statement containing it, so by the time the statement is
// reached the call has been folded into nested Push calls and its first argument is no longer the
// slice to assign to. The statement rewrite then produced `Push(Push(s, v)) = ...`, which the Go
// compiler rejects as an assignment to a call.
func mutatorStatements(file *ast.File) {
	astutil.Apply(file, nil, func(c *astutil.Cursor) bool {
		stmt, ok := c.Node().(*ast.ExprStmt)
		if !ok {
			return true
		}
		call, ok := stmt.X.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok {
			return true
		}
		switch id.Name {
		case "push", "put":
		default:
			return true
		}
		if len(call.Args) < 2 {
			return true
		}
		c.Replace(&ast.AssignStmt{
			Lhs: []ast.Expr{call.Args[0]},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{call},
		})
		return true
	})
}

// typeExprIn spells t the way the file's own imports name it. typeToExpr uses
// package names, but a file that imports two packages of the same name aliases
// one of them (cryptobyte/asn1.mx imports encoding/asn1 as encoding_asn1), and a
// synthesised type expression has to use the alias or it names nothing.
func (e *emitter) typeExprIn(t types.Type, keepString bool) ast.Expr {
	// A map Go cannot key is emitted as the runtime map, and a declaration this
	// pass synthesises has to use that spelling: rewriteCustomMapTypes only
	// reaches the map types the file itself writes.
	if _, custom := customMap(t); custom {
		if mt, ok := t.Underlying().(*types.Map); ok {
			return &ast.StarExpr{X: &ast.IndexListExpr{
				X:       &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Map")},
				Indices: []ast.Expr{e.typeExprIn(mt.Key(), false), e.typeExprIn(mt.Elem(), false)},
			}}
		}
	}
	if e.file == nil {
		return typeToExpr(t, "", keepString)
	}
	names := map[string]string{}
	for _, decl := range e.file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		for _, spec := range gd.Specs {
			is, ok := spec.(*ast.ImportSpec)
			if !ok {
				continue
			}
			path := strings.Trim(is.Path.Value, "\"")
			short := strings.TrimPrefix(path, outputModule+"/")
			name := short[strings.LastIndex(short, "/")+1:]
			if is.Name != nil {
				name = is.Name.Name
			}
			names[short] = name
		}
	}
	if b, ok := t.(*types.Basic); ok && b.Kind() == types.String && !keepString {
		return &ast.ArrayType{Elt: ast.NewIdent("byte")}
	}
	s := types.TypeString(t, func(p *types.Package) string {
		if p.Name() == e.file.Name.Name {
			return ""
		}
		if n, ok := names[p.Path()]; ok {
			return n
		}
		return p.Name()
	})
	expr, err := parser.ParseExpr(s)
	if err != nil {
		return typeToExpr(t, "", keepString)
	}
	// A type the source never named can belong to a package the file does not
	// import (a method result typed cryptobyte.String in a file that only calls
	// the method). The qualifier above came from the import table when there was
	// one, so the import is added when there is not.
	addNamedImports(t, e)
	return expr
}

// ensureImport adds an import for path unless the file already has it.
func (e *emitter) ensureImport(path string) {
	if e.file == nil || path == "" {
		return
	}
	for _, spec := range e.file.Imports {
		if v, err := strconv.Unquote(spec.Path.Value); err == nil && v == path {
			return
		}
	}
	astutil.AddImport(e.fset, e.file, path)
}

// addNamedImports walks a type and imports every package it names.
func addNamedImports(t types.Type, e *emitter) {
	switch u := t.(type) {
	case *types.Named:
		if p := u.Obj().Pkg(); p != nil && e.file != nil && p.Name() != e.file.Name.Name {
			// The file's own package needs no import; naming it would be a
			// cycle (a package importing itself).
			e.ensureImport(p.Path())
		}
		addNamedImports(u.Underlying(), e)
	case *types.Pointer:
		addNamedImports(u.Elem(), e)
	case *types.Slice:
		addNamedImports(u.Elem(), e)
	case *types.Array:
		addNamedImports(u.Elem(), e)
	case *types.Map:
		addNamedImports(u.Key(), e)
		addNamedImports(u.Elem(), e)
	case *types.Chan:
		addNamedImports(u.Elem(), e)
	case *types.Signature:
		for i := 0; i < u.Params().Len(); i++ {
			addNamedImports(u.Params().At(i).Type(), e)
		}
		for i := 0; i < u.Results().Len(); i++ {
			addNamedImports(u.Results().At(i).Type(), e)
		}
	}
}
