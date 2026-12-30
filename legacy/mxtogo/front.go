// Package mxtogo transpiles Moxie source into Go source.
//
// The front end is the compiler's own: loader.Load applies the mxtext syntax
// rewrites, the patched int=int32 universe and the Moxie type checker, so the
// AST this package reads is the one the Moxie compiler compiles. Nothing here
// re-parses Moxie or second-guesses the language.
package mxtogo

import (
	"errors"
	"fmt"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"moxie/compileopts"
	"moxie/loader"
)

// ErrShimmed marks a target the Go shim provides, so there is nothing to
// transpile. A caller that was asked to build a directory reports it as a skip
// rather than a failure.
var ErrShimmed = errors.New("provided by the Go shim")

// Program is a loaded Moxie program: every package in dependency order with
// its final rewritten AST and type information.
type Program struct {
	Prog *loader.Program
	Fset *token.FileSet
	Main *loader.Package
	// LibraryTarget is the import path a plain build of a package must keep in
	// the emitted tree: at the module root its own internal imports lose the
	// prefix they require. Only a build of a package under src/ sets it, so the
	// test and run flows are untouched.
	LibraryTarget string
	GOOS          string
	GOARCH        string
	Target        string
	EmitAll       bool
	MainPath      string
	// Test marks a program loaded with the package's _test.mx files: the loader
	// supplies a generated test main and the package being tested is the one at
	// import path ".".
	Test bool
	// TestDir is the package directory whose _test.mx files were merged in.
	TestDir string
	// Extra programs are dependencies the shims need but the Moxie source does
	// not import (the os shim's FileInfo/DirEntry are aliases of io/fs types).
	Extra []*Program
}

// Load loads the package in dir (the directory itself, import path ".") and
// type-checks it and its dependencies. The caller must ensure MOXIEROOT names
// the toolchain tree.
func Load(dir string) (*Program, error) {
	return LoadTarget(dir, "linux", "amd64")
}

// LoadTarget loads dir for a Go target. The target decides which build
// constraints apply to the Moxie packages and which runtime the output uses.
func LoadTarget(dir, goos, goarch string) (*Program, error) {
	return LoadTargetNamed(dir, goos, goarch, "")
}

// LoadTargetNamed loads dir for a Go target and records the output target.
func LoadTargetNamed(dir, goos, goarch, outputTarget string) (*Program, error) {
	return loadTargetNamed(dir, goos, goarch, outputTarget, false)
}

// LoadTargetTest is LoadTargetNamed with the package's _test.mx files merged in
// and the loader's generated test main as the program. That main calls every
// Test function in the package, so the emitted binary is the package's own test
// suite.
func LoadTargetTest(dir, goos, goarch, outputTarget string) (*Program, error) {
	return loadTargetNamed(dir, goos, goarch, outputTarget, true)
}

func loadTargetNamed(dir, goos, goarch, outputTarget string, test bool) (*Program, error) {
	// A shimmed package has no transpiled form. src/runtime uses fixed extents,
	// asm and methods on predeclared types that only the Go shim may carry, and
	// every program imports the shim in its place; emitting it would report
	// checker errors about source the transpiler is never asked to compile.
	if root := os.Getenv("MOXIEROOT"); root != "" {
		abs, aerr := filepath.Abs(dir)
		rel, rerr := filepath.Rel(filepath.Join(root, "src"), abs)
		if aerr == nil && rerr == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
			importPath := filepath.ToSlash(rel)
			if shim, ok := nativeImports[importPath]; ok {
				return nil, fmt.Errorf("%s: %w (%s), not transpiled from Moxie source", importPath, ErrShimmed, shim)
			}
		}
	}
	abs, err := filepath.Abs(dir)
	if err == nil {
		// mxlist selects the stdlib files from the process build context, so
		// the requested target has to be the environment target as well.
		os.Setenv("GOOS", goos)
		os.Setenv("GOARCH", goarch)
	}
	if err != nil {
		return nil, fmt.Errorf("mxtogo: resolve %q: %w", dir, err)
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("mxtogo: %q is not a directory", dir)
	}

	opts := &compileopts.Options{
		GOOS:      goos,
		GOARCH:    goarch,
		Directory: abs,
	}
	target, err := compileopts.LoadTarget(opts)
	if err != nil {
		return nil, fmt.Errorf("mxtogo: target: %w", err)
	}
	cfg := &compileopts.Config{
		Options:        opts,
		Target:         target,
		GoMinorVersion: 25,
	}
	if test {
		cfg.TestConfig.CompileTestBinary = true
	}

	prog, err := loader.Load(cfg, ".", types.Config{})
	if err != nil {
		return nil, fmt.Errorf("mxtogo: load %s: %w", abs, err)
	}
	if err := prog.Parse(); err != nil {
		return nil, fmt.Errorf("mxtogo: parse %s: %w", abs, err)
	}

	p := &Program{
		Prog:   prog,
		Fset:   prog.FileSet(),
		Main:   prog.MainPkg(),
		GOOS:   goos,
		GOARCH: goarch,
		Target: "host",
	}

	if outputTarget != "" {
		p.Target = outputTarget
	}
	if p.Main == nil {
		return nil, fmt.Errorf("mxtogo: %s has no main package", abs)
	}
	p.Test = test
	if test {
		p.TestDir = abs
	}
	if !p.Test {
		// A package under src/ is a library and keeps its import path in the
		// emitted tree; a program stays at the module root.
		p.LibraryTarget = sourcePathOf(dir)
	}
	return p, nil
}

// loadShimDeps loads packages that a native shim or an emitted dependency
// imports but the Moxie source graph did not. The os shim declares FileInfo and
// DirEntry as aliases of the io/fs types, so io/fs (and its closure) has to
// exist in the output whenever os is used.
func (p *Program) loadShimDeps(abs string) error {
	root := os.Getenv("MOXIEROOT")
	if root == "" {
		return nil
	}
	usesOS := false
	for _, pkg := range p.Prog.Packages {
		for _, imp := range importsOf(pkg) {
			if imp == "os" {
				usesOS = true
			}
		}
	}
	if !usesOS {
		return nil
	}
	known := make(map[string]bool)
	for path := range p.Prog.Packages {
		known[path] = true
	}
	var queue []string
	enqueue := func(path string) {
		if known[path] || path == "unsafe" || path == "C" {
			return
		}
		if _, native := nativeImports[path]; native {
			return
		}
		if fi, err := os.Stat(filepath.Join(root, "src", filepath.FromSlash(path))); err != nil || !fi.IsDir() {
			return
		}
		known[path] = true
		queue = append(queue, path)
	}
	enqueue("io/fs")
	for len(queue) > 0 && len(p.Extra) < 64 {
		path := queue[0]
		queue = queue[1:]
		dir := filepath.Join(root, "src", filepath.FromSlash(path))
		extra, err := LoadTargetNamed(dir, p.GOOS, p.GOARCH, p.Target)
		if err != nil {
			return fmt.Errorf("mxtogo: load %s for the os shim: %w", path, err)
		}
		extra.EmitAll = true
		extra.MainPath = path
		p.Extra = append(p.Extra, extra)
		for _, pkg := range extra.Prog.Packages {
			for _, imp := range importsOf(pkg) {
				enqueue(imp)
			}
		}
	}
	return nil
}

// importsOf returns the import paths a loaded package's files name. The
// PackageJSON import list is not authoritative for packages the source scanner
// did not walk, so the AST is read directly.
func importsOf(pkg *loader.Package) []string {
	var out []string
	for _, f := range pkg.Files {
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			out = append(out, path)
		}
	}
	return out
}

func (p *Program) Packages() []*loader.Package {
	return p.Prog.Sorted()
}

// sourcePathOf is the import path of a directory under MOXIEROOT/src, or "" when
// it is outside the tree.
func sourcePathOf(dir string) string {
	root := os.Getenv("MOXIEROOT")
	if root == "" {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	rel, err := filepath.Rel(filepath.Join(root, "src"), abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") || rel == "." {
		return ""
	}
	return filepath.ToSlash(rel)
}
