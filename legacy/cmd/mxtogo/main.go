// mxtogo is the Moxie to Go transpiler.
//
//	mxtogo ast <dir>     print the loaded package graph and the main package files
//	mxtogo emit <dir>    transpile the package in <dir> to Go under -o
//	mxtogo build [dir]   transpile and compile, like `go build`
//	mxtogo run [dir]     transpile, compile and run, like `go run`
//	mxtogo test [dir]    compile the package with its tests and run them
//
// build and run keep a transpiled-source cache: emission is deterministic, so
// unchanged inputs reuse the Go tree from a previous run and only `go build`
// runs. See cache.go.
package main

import (
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"moxie/goenv"
	"moxie/loader"
	"moxie/mxtogo"
)

// patchedGOROOT is stamped in by build.sh. The front end needs the go/types
// universe of the patched toolchain - push, pop, put, resize and spawn are
// predeclared there - and a binary built against a stock GOROOT fails much later
// with "undefined: push" in whichever dependency it reaches first. That message
// names the wrong thing, so the binary refuses to start instead.
var patchedGOROOT string

func checkToolchain() {
	if patchedGOROOT == "" {
		fmt.Fprintf(os.Stderr, "mxtogo: built without the patched GOROOT (no -ldflags stamp)\n")
		fmt.Fprintf(os.Stderr, "mxtogo: predeclared names (push, pop, resize, spawn) come from it, so a stock build cannot load any package\n")
		fmt.Fprintf(os.Stderr, "mxtogo: build it with legacy/cmd/mxtogo/build.sh\n")
		os.Exit(2)
	}
	if _, err := os.Stat(filepath.Join(patchedGOROOT, ".stamp")); err != nil {
		fmt.Fprintf(os.Stderr, "mxtogo: patched GOROOT %s is missing its .stamp: %v\n", patchedGOROOT, err)
		fmt.Fprintf(os.Stderr, "mxtogo: run legacy/build.sh once to create it\n")
		os.Exit(2)
	}
	// The runtime GOROOT is NOT compared with the build one: the binary carries its own
	// patched go/types, and a GOROOT in the environment only matters to code that invokes
	// the go command, which is not this process. Refusing here made a shell with GOROOT set
	// unable to run a perfectly good mxtogo.
	_ = runtime.GOROOT
}

func usage() {
	fmt.Fprintf(os.Stderr, `usage: %[1]s <command> [flags] <dir>

  setroot  print the toolchain root, or write it as the default when given a path
  check  load the package in <dir> and print every diagnostic, generating nothing
  symbols  print where each identifier in the package is declared, one use per line
  ast    load the package in <dir> and print its files, or with -src its rewritten source
  emit   transpile the package in <dir> to Go under -o
  build  transpile and compile, like go build: -o names the binary
  run    transpile, compile and run: the arguments after <dir> go to the program
  test   compile <dir> with its _test.mx files and run the result, like go test

common flags:
  -v            print every loaded package
  -x            print the commands as they run
  -target t     host (default), wasm, or a tinygo target name
  -goos, -goarch
  -test         include _test.mx files and the generated test main (implied by test)
  -all          emit every loaded package (stdlib sweep)

build, run and test:
  -o file       binary path (build, test); default is the directory name in the cwd,
                or <workdir>/pkg.test for test
  -cache dir    transpiled-source cache (default: $MOXIE_MXTOGO_CACHE, else
                $XDG_CACHE_HOME/mxtogo, else ~/.cache/mxtogo)
  -a            ignore the cache and transpile everything again

`, os.Args[0])
	os.Exit(2)
}

func main() {
	checkToolchain()
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	if cmd == "-h" || cmd == "--help" || cmd == "help" {
		usage()
	}
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	out := fs.String("o", "", "output directory (emit) or binary path (build)")
	verbose := fs.Bool("v", false, "print every loaded package")
	src := fs.Bool("src", false, "print the rewritten source of the main package")
	goos := fs.String("goos", "linux", "target GOOS")
	goarch := fs.String("goarch", "amd64", "target GOARCH")
	target := fs.String("target", "host", "output target: host, wasm, or a tinygo target name")
	test := fs.Bool("test", false, "include _test.mx files and the generated test main")
	all := fs.Bool("all", false, "emit every loaded package (stdlib sweep)")
	cacheFlag := fs.String("cache", "", "transpiled-source cache directory")
	force := fs.Bool("a", false, "ignore the transpiled-source cache")
	ex := fs.Bool("x", false, "print the commands as they run")
	fileOnly := fs.String("file", "", "symbols: restrict to one source file")
	fs.Parse(os.Args[2:])

	if *target == "wasm" && *goos == "linux" && *goarch == "amd64" {
		*goos, *goarch = "js", "wasm"
	}

	switch cmd {
	case "setroot":
		if fs.NArg() != 1 {
			fmt.Println(goenv.Get("MOXIEROOT"))
			return
		}
		root, err := filepath.Abs(fs.Arg(0))
		if err != nil {
			fatal(err)
		}
		if !goenv.IsSourceRoot(root) {
			fatal(errors.New(root + " is not a moxie source tree (no src/runtime/internal/sys/zversion.mx)"))
		}
		file, err := goenv.ConfigFile()
		if err != nil {
			fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			fatal(err)
		}
		if err := os.WriteFile(file, []byte(root+"\n"), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println(root)
	case "check":
		if fs.NArg() != 1 {
			usage()
		}
		_, err := load(fs.Arg(0), *goos, *goarch, *target, *test)
		if err == nil {
			return
		}
		// The loader carries the whole list, wrapped by load() in its own context:
		// unwrap to find it, so a package with several errors reports all of them.
		var list loader.Errors
		if errors.As(err, &list) {
			for _, e := range list.Errs {
				fmt.Println(e.Error())
			}
			os.Exit(1)
		}
		fmt.Println(err.Error())
		os.Exit(1)
	case "symbols":
		if fs.NArg() != 1 {
			usage()
		}
		p, err := load(fs.Arg(0), *goos, *goarch, *target, *test)
		if err != nil {
			fatal(err)
		}
		if err := printSymbols(p, *fileOnly, os.Stdout); err != nil {
			fatal(err)
		}
	case "ast", "emit":
		if fs.NArg() != 1 {
			usage()
		}
		dir := fs.Arg(0)
		p, err := load(dir, *goos, *goarch, *target, *test)
		if err != nil {
			fatal(err)
		}
		p.EmitAll = *all
		if cmd == "ast" {
			printAST(p, *verbose, *src)
			return
		}
		if *out == "" {
			fatal(errors.New("mxtogo emit: -o is required"))
		}
		if err := mxtogo.Emit(p, *out); err != nil {
			fatal(err)
		}
	case "build", "run", "test":
		if cmd == "test" {
			// A test command that needed -test as well would be a command that silently
			// tests nothing when the flag is forgotten.
			*test = true
		}
		// `mxtogo test ./src/...` runs every package under the tree that has
		// tests. Anything else is the single-package path below.
		if pat := fs.Arg(0); cmd == "test" && strings.HasSuffix(pat, "...") {
			runTree(cmd, pat)
			return
		}
		runBuild(cmd, fs, *out, *verbose, *test, *all, *target, *goos, *goarch, *cacheFlag, *force, *ex)
	default:
		usage()
	}
}

func load(dir, goos, goarch, target string, test bool) (*mxtogo.Program, error) {
	if test {
		return mxtogo.LoadTargetTest(dir, goos, goarch, target)
	}
	return mxtogo.LoadTargetNamed(dir, goos, goarch, target)
}

func printAST(p *mxtogo.Program, verbose, src bool) {
	for _, pkg := range p.Packages() {
		if pkg != p.Main && !verbose {
			continue
		}
		fmt.Printf("package %s (%s) %s\n", pkg.Name, pkg.ImportPath, pkg.Dir)
		for _, f := range pkg.Files {
			fmt.Printf("  %s\n", p.Fset.Position(f.Pos()).Filename)
			if src {
				if err := format.Node(os.Stdout, p.Fset, f); err != nil {
					fmt.Fprintf(os.Stderr, "print: %v\n", err)
				}
			}
		}
	}
}

// runBuild is `build` and `run`: transpile (through the cache), compile, and for
// run also execute. The transpiled tree lives in the cache's work directory so
// two builds of the same target share it; `go build` then sees unchanged inputs
// and reuses its own build cache.
// runTree runs cmd once per package under a pattern that ends in "...". Each
// child is this binary with the pattern replaced by the package directory, so
// the per-package path is the one that is already exercised; the aggregate is
// the exit code and the counts.
func runTree(cmd, pattern string) {
	base := strings.TrimSuffix(pattern, "...")
	base = strings.TrimSuffix(base, "/")
	if base == "" {
		base = "."
	}
	var dirs []string
	err := filepath.WalkDir(base, func(p string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if !d.IsDir() {
			return nil
		}
		entries, rerr := os.ReadDir(p)
		if rerr != nil {
			return rerr
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), "_test.mx") {
				dirs = append(dirs, p)
				break
			}
		}
		return nil
	})
	if err != nil {
		fatal(err)
	}
	if len(dirs) == 0 {
		fatal(fmt.Errorf("mxtogo: no package under %s has tests", base))
	}
	fmt.Printf("mxtogo: %d packages under %s\n", len(dirs), base)
	pass, fail := 0, 0
	for _, dir := range dirs {
		args := append([]string{}, os.Args...)
		replaced := false
		for i := len(args) - 1; i >= 0; i-- {
			if args[i] == pattern {
				args[i] = dir
				replaced = true
				break
			}
		}
		if !replaced {
			fatal(errors.New("mxtogo: the package pattern is not among the arguments"))
		}
		c := exec.Command(args[0], args[1:]...)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		c.Stdin = os.Stdin
		if rerr := c.Run(); rerr != nil {
			fmt.Printf("FAIL %s\n", dir)
			fail++
			continue
		}
		pass++
	}
	fmt.Printf("pass %d fail %d\n", pass, fail)
	if fail > 0 {
		os.Exit(1)
	}
}

func runBuild(cmd string, fs *flag.FlagSet, outFlag string, verbose, test, all bool,
	target, goos, goarch, cacheFlag string, force, ex bool) {
	dir := "."
	args := fs.Args()
	if len(args) > 0 && args[0] != "--" {
		dir = args[0]
		args = args[1:]
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		fatal(err)
	}

	root := os.Getenv("MOXIEROOT")
	path := os.Getenv("MOXIEPATH")
	tool := mxtogo.ToolFingerprint()
	scope := mxtogo.Scope(absDir, target, goos, goarch, test, all)

	cacheRoot, err := mxtogo.CacheRoot(cacheFlag)
	if err != nil {
		fatal(err)
	}
	cache := &mxtogo.Cache{Root: cacheRoot}
	workDir := filepath.Join(cacheRoot, "work", scope)

	hit := false
	if !force {
		if in, err := cache.LoadState(scope); err == nil && in != nil {
			if why := in.Mismatch(tool, absDir, target, goos, goarch, root, path, test, all); why == "" {
				if key, kerr := in.Key(); kerr == nil {
					written, rerr := cache.RestoreTree(key, workDir)
					if rerr == nil {
						hit = true
						say(verbose, "mxtogo: cache hit %s (%d files restored)", key[:12], written)
					}
				}
			} else {
				say(verbose, "mxtogo: cache miss: %s", why)
			}
		}
	}

	if !hit {
		// A cold transpile of the standard library is minutes of silence, which is
		// indistinguishable from a hang. Say what is happening.
		fmt.Fprintf(os.Stderr, "mxtogo: transpiling %s\n", absDir)
		p, lerr := load(absDir, goos, goarch, target, test)
		if lerr != nil {
			// `go test` on a package with nothing to run is a success, not an error, and a
			// directory of packages should not fail because one of them has no tests.
			if errors.Is(lerr, mxtogo.ErrShimmed) {
				// Nothing to transpile: the host provides this package.
				fmt.Printf("?   %s [%v]\n", absDir, lerr)
				return
			}
			var noTests loader.NoTestFilesError
			if cmd == "test" && errors.As(lerr, &noTests) {
				fmt.Printf("?   %s [no test files]\n", absDir)
				return
			}
			fatal(lerr)
		}
		p.EmitAll = all
		if err := os.RemoveAll(workDir); err != nil {
			fatal(err)
		}
		// -a means "transpile everything again"; a package cache that served hits anyway
		// would make the flag a no-op in the one case it exists for.
		var pc *mxtogo.PackageCache
		if !force {
			pc = mxtogo.NewPackageCache(filepath.Join(cacheRoot, "pkg"), tool,
				fmt.Sprintf("%s/%s/%s/%v/%v", target, goos, goarch, test, all))
		}
		if err := mxtogo.EmitWithCache(p, workDir, pc); err != nil {
			fatal(err)
		}
		if pc != nil {
			say(verbose, "mxtogo: %d packages from cache, %d emitted", pc.Restored, pc.Emitted)
		}
		in, rerr := mxtogo.Record(p, tool, absDir, target, goos, goarch, root, path, test, all)
		if rerr != nil {
			fatal(rerr)
		}
		if key, kerr := in.Key(); kerr == nil {
			if serr := cache.StoreTree(key, workDir); serr != nil {
				fmt.Fprintf(os.Stderr, "mxtogo: cache store failed: %v\n", serr)
			}
			if serr := cache.SaveState(scope, in); serr != nil {
				fmt.Fprintf(os.Stderr, "mxtogo: cache state failed: %v\n", serr)
			}
		}
	}

	bin := outFlag
	if cmd == "run" {
		if bin == "" {
			bin = filepath.Join(workDir, "prog")
		}
	} else if cmd == "test" {
		if bin == "" {
			bin = filepath.Join(workDir, "pkg.test")
		}
	} else if bin == "" {
		bin = filepath.Base(absDir)
	}
	if abs, aerr := filepath.Abs(bin); aerr == nil {
		bin = abs
	}
	// `go build -o <dir>` writes the binary INSIDE that directory. A default
	// output name that collides with a directory is therefore not a warning: it
	// would drop the binary into the source tree, where it changes the source
	// directory's listing and evicts the transpiled-source cache every run.
	if cmd == "build" {
		if fi, serr := os.Stat(bin); serr == nil && fi.IsDir() {
			fatal(fmt.Errorf("mxtogo build: output %q is a directory: pass -o to name the binary", bin))
		}
		// `go build -o` will not create the parent, and an IDE configuration
		// points -o at a directory that does not exist yet.
		if merr := os.MkdirAll(filepath.Dir(bin), 0o755); merr != nil {
			fatal(merr)
		}
	}

	goTool := os.Getenv("MOXIE_GO")
	if goTool == "" {
		goTool = "go"
	}
	// A library target is emitted at its own import path; only a program sits at
	// the module root. The emitted tree says which: a directory for this
	// package's import path is a library target.
	pkgTarget := "."
	if cmd == "build" {
		if root := os.Getenv("MOXIEROOT"); root != "" {
			if rel, rerr := filepath.Rel(filepath.Join(root, "src"), absDir); rerr == nil &&
				rel != ".." && !strings.HasPrefix(rel, "../") {
				ip := filepath.ToSlash(rel)
				if fi, serr := os.Stat(filepath.Join(workDir, filepath.FromSlash(ip))); serr == nil && fi.IsDir() {
					pkgTarget = "./" + ip
				}
			}
		}
	}
	// A package that declares nothing for this platform - every file excluded by a
	// build tag - has no program to produce and no archive to write. Reported as a
	// skip, so a sweep over a source tree names what it did not build rather than
	// failing on it.
	if gos, gerr := filepath.Glob(filepath.Join(workDir, filepath.FromSlash(pkgTarget), "*.go")); gerr == nil && len(gos) == 0 {
		fmt.Printf("?   %s [no buildable files for %s/%s]\n", absDir, goos, goarch)
		return
	}
	buildArgs := []string{"build", "-o", bin, pkgTarget}
	if cmd == "build" && pkgTarget != "." {
		// A library has no program to write, and `-o` would leave a package
		// archive named after the directory in the working directory. Compiling it
		// is the whole job. A test writes a program at the package's own path, so
		// it keeps -o.
		buildArgs = []string{"build", pkgTarget}
	}
	if ex {
		fmt.Fprintf(os.Stderr, "+ (cd %s && %s %s)\n", workDir, goTool, strings.Join(buildArgs, " "))
	}
	if (cmd == "run" || cmd == "test") && goos != "linux" && goos != "darwin" && goos != "windows" {
		fatal(fmt.Errorf("mxtogo run: a %s/%s build cannot be executed here: use build and run it on its own host, or the wasm dev server", goos, goarch))
	}
	if !hit {
		fmt.Fprintf(os.Stderr, "mxtogo: compiling %s\n", bin)
	}
	build := exec.Command(goTool, buildArgs...)
	build.Dir = workDir
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	// The emitted tree is target-specific: build constraints select different
	// files per GOOS/GOARCH, so the compiler has to be told the target too.
	build.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
	if err := build.Run(); err != nil {
		fatal(fmt.Errorf("mxtogo %s: go build: %w", cmd, err))
	}

	if cmd == "build" {
		if verbose {
			fmt.Fprintf(os.Stderr, "mxtogo: wrote %s\n", bin)
		}
		return
	}
	if verbose && cmd == "test" {
		fmt.Fprintf(os.Stderr, "mxtogo: test binary %s\n", bin)
	}

	if ex {
		fmt.Fprintf(os.Stderr, "+ %s %s\n", bin, strings.Join(args, " "))
	}
	prog := exec.Command(bin, args...)
	prog.Stdin = os.Stdin
	prog.Stdout = os.Stdout
	prog.Stderr = os.Stderr
	if err := prog.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		fatal(fmt.Errorf("mxtogo run: %w", err))
	}
}

func say(verbose bool, format string, args ...any) {
	if verbose {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// printSymbols prints one line per identifier use in the package, naming the declaration it
// refers to.
//
// The columns are: use offset, use length, kind, declaration file, declaration offset, name -
// tab separated, offsets in bytes. This is what an editor needs for go-to-declaration and for
// deciding whether a name is a function, and it comes from the type checker rather than from an
// index of names, so a member, a local and a field are all answered the same way.
func printSymbols(p *mxtogo.Program, onlyFile string, w io.Writer) error {
	if p == nil {
		return errors.New("symbols: no program loaded")
	}
	for _, pkg := range p.Packages() {
		info := pkg.TypeInfo()
		if info == nil {
			continue
		}
		for _, f := range pkg.Files {
			name := p.Fset.Position(f.Pos()).Filename
			if !strings.HasSuffix(name, ".mx") || (onlyFile != "" && name != onlyFile) {
				continue
			}
			var outErr error
			ast.Inspect(f, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok || outErr != nil {
					return outErr == nil
				}
				obj := info.ObjectOf(id)
				if obj == nil || obj.Pkg() == nil || !obj.Pos().IsValid() {
					return true
				}
				use := p.Fset.Position(id.Pos())
				decl := p.Fset.Position(obj.Pos())
				if use.Filename == "" || decl.Filename == "" {
					return true
				}
				// Line and name, not byte offsets: the loader rewrites the
				// source before parsing (a package binding becomes `var Name Type`), so
				// every offset after a rewrite is displaced from the file the editor
				// shows. Line numbers survive that, and the name is the identity.
				_, outErr = fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%d\t%s\n",
					use.Line, id.Name, symbolKind(obj), decl.Filename, decl.Line, obj.Name())
				return true
			})
			if outErr != nil {
				return outErr
			}
		}
	}
	return nil
}

// symbolKind names what kind of object a use refers to. A field whose type is a function is
// its own kind because that is the distinction an editor colours on.
func symbolKind(obj types.Object) string {
	switch o := obj.(type) {
	case *types.Func:
		if o.Type() != nil {
			if sig, ok := o.Type().(*types.Signature); ok && sig.Recv() != nil {
				return "method"
			}
		}
		return "func"
	case *types.Var:
		if o.IsField() {
			if _, ok := o.Type().Underlying().(*types.Signature); ok {
				return "fieldfunc"
			}
			return "field"
		}
		return "var"
	case *types.TypeName:
		return "type"
	case *types.Const:
		return "const"
	}
	return "other"
}
