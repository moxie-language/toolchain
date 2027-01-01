package loader

import (
	"regexp"
	"crypto/sha512"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"moxie/compileopts"
	"moxie/goenv"
	"moxie/syntax"
)

var initFileVersions = func(info *types.Info) {}

// Program holds all packages and some metadata about the program as a whole.
type Program struct {
	config      *compileopts.Config
	typeChecker types.Config
	goroot      string // synthetic GOROOT
	workingDir  string

	Packages        map[string]*Package
	sorted          []*Package
	fset            *token.FileSet
	keepSyntaxFiles bool // set by EnableSyntaxFiles; only mxcheck needs this

	// SkipMainNameCheck disables the "main package must be named main" check.
	// Used by moxie header which extracts types from non-main packages.
	SkipMainNameCheck bool

	// Information obtained during parsing.
	LDFlags []string
}

// EnableSyntaxFiles instructs the loader to retain *syntax.File ASTs in
// Package.SyntaxFiles. Off by default to avoid doubling AST memory during
// normal builds (the compiler does not use syntax files today).
func (p *Program) EnableSyntaxFiles() { p.keepSyntaxFiles = true }

// PackageJSON is a subset of the JSON struct returned from `moxie list`.
type PackageJSON struct {
	Dir        string
	ImportPath string
	Name       string
	ForTest    string
	Root       string
	Module     struct {
		Path      string
		Main      bool
		Dir       string
		GoMod     string
		GoVersion string
	}

	// Source files
	GoFiles  []string // TODO: rename to MxFiles when moxie list is implemented
	CgoFiles []string
	CFiles   []string

	// Embedded files
	EmbedFiles []string

	// Dependency information
	Imports   []string
	ImportMap map[string]string

	// Error information
	Error *struct {
		ImportStack []string
		Pos         string
		Err         string
	}
}

// Package holds a loaded package, its imports, and its parsed files.
type Package struct {
	PackageJSON

	program      *Program
	Files        []*ast.File
	SyntaxFiles  []*syntax.File // bootstrap-parser AST, used by the native type checker (B1)
	FileHashes   map[string][]byte
	CFlags       []string
	EmbedGlobals map[string][]*EmbedFile
	Pkg          *types.Package
	info         types.Info
	hasBuiltins  bool
}

type EmbedFile struct {
	Name      string
	Size      uint64
	Hash      string // hash of the file (as a hex string)
	NeedsData bool   // true if this file is embedded as a byte slice
	Data      []byte // contents of this file (only if NeedsData is set)
}

// Load loads the given package with all dependencies (including the runtime
// package). Call .Parse() afterwards to parse all Go files (including CGo
// processing, if necessary).
func Load(config *compileopts.Config, inputPkg string, typeChecker types.Config) (*Program, error) {
	// Make int≡int32 and uint≡uint32 on all targets.
	patchIntTypes()

	goroot, err := GetCachedGoroot(config)
	if err != nil {
		return nil, err
	}
	var wd string
	if config.Options.Directory != "" {
		wd = config.Options.Directory
	} else {
		wd, err = os.Getwd()
		if err != nil {
			return nil, err
		}
	}
	p := &Program{
		config:      config,
		typeChecker: typeChecker,
		goroot:      goroot,
		workingDir:  wd,
		Packages:    make(map[string]*Package),
		fset:        token.NewFileSet(),
	}

	// Discover packages and dependencies using the internal mxlist
	// package scanner. This replaces the external `go list` command and
	// natively understands .mx source files.
	var pkgJSONs []*PackageJSON
	if config.TestConfig.CompileTestBinary {
		pkgJSONs, err = mxListPackagesTest(config, goroot, inputPkg)
	} else {
		pkgJSONs, err = mxListPackages(config, goroot, inputPkg)
	}
	if err != nil {
		return nil, fmt.Errorf("mxlist: %w", err)
	}

	for _, pj := range pkgJSONs {
		pkg := &Package{
			PackageJSON:  *pj,
			program:      p,
			FileHashes:   make(map[string][]byte),
			EmbedGlobals: make(map[string][]*EmbedFile),
			info: types.Info{
				Types:      make(map[ast.Expr]types.TypeAndValue),
				Instances:  make(map[*ast.Ident]types.Instance),
				Defs:       make(map[*ast.Ident]types.Object),
				Uses:       make(map[*ast.Ident]types.Object),
				Implicits:  make(map[ast.Node]types.Object),
				Scopes:     make(map[ast.Node]*types.Scope),
				Selections: make(map[*ast.SelectorExpr]*types.Selection),
			},
		}
		p.sorted = append(p.sorted, pkg)
		p.Packages[pkg.ImportPath] = pkg
	}

	return p, nil
}

// getOriginalPath looks whether this path is in the generated GOROOT and if so,
// replaces the path with the original path (in GOROOT or MOXIEROOT). Otherwise
// the input path is returned.
func (p *Program) getOriginalPath(path string) string {
	originalPath := path
	if strings.HasPrefix(path, p.goroot+string(filepath.Separator)) {
		// If this file is part of the synthetic GOROOT, try to infer the
		// original path.
		relpath := path[len(filepath.Join(p.goroot, "src"))+1:]
		realgorootPath := filepath.Join(goenv.Get("GOROOT"), "src", relpath)
		if _, err := os.Stat(realgorootPath); err == nil {
			originalPath = realgorootPath
		}
		maybeInMoxieRoot := false
		for prefix := range pathsToOverride(p.config.GoMinorVersion, needsSyscallPackage(p.config.BuildTags())) {
			if runtime.GOOS == "windows" {
				prefix = strings.ReplaceAll(prefix, "/", "\\")
			}
			if !strings.HasPrefix(relpath, prefix) {
				continue
			}
			maybeInMoxieRoot = true
		}
		if maybeInMoxieRoot {
			moxiePath := filepath.Join(goenv.Get("MOXIEROOT"), "src", relpath)
			if _, err := os.Stat(moxiePath); err == nil {
				originalPath = moxiePath
			}
		}
	}
	return originalPath
}

// FileSet returns the token.FileSet used across all packages.
func (p *Program) FileSet() *token.FileSet {
	return p.fset
}

// Sorted returns a list of all packages, sorted in a way that no packages come
// before the packages they depend upon.
func (p *Program) Sorted() []*Package {
	return p.sorted
}

// MainPkg returns the last package in the Sorted() slice. This is the main
// package of the program.
func (p *Program) MainPkg() *Package {
	return p.sorted[len(p.sorted)-1]
}

// Parse parses all packages and typechecks them.
//
// The returned error may be an Errors error, which contains a list of errors.
//
// Idempotent.
func (p *Program) Parse() error {
	// Parse all packages.
	// TODO: do this in parallel.
	for _, pkg := range p.sorted {
		err := pkg.Parse()
		if err != nil {
			return err
		}
	}

	// spawn is a true builtin (patched into go/types universe scope),
	// no injection needed — available in all packages like make/append.

	// '+' on text is a type error everywhere, and this is the only point where
	// the operator is still the one the programmer wrote: the rewrites below
	// turn literal `|` chains into '+' so go/types can fold them. Checked for
	// every package - the old rule was gated on Module.Main, which is what let
	// src/net/url keep a `+` chain through the migration.
	for _, pkg := range p.sorted {
		if !isMoxieStringTarget(pkg.ImportPath) {
			continue
		}
		if errs := checkPlusOnTextLiterals(pkg.Files, p.fset); len(errs) > 0 {
			return Errors{pkg, errs}
		}
	}

	// Moxie AST rewrite: string literals -> []byte() in user and moxie-pure packages.
	for _, pkg := range p.sorted {
		if isMoxieStringTarget(pkg.ImportPath) {
			for _, file := range pkg.Files {
				rewriteStringLiterals(file)
			}
		}
	}

	// Pre-typecheck: constant-pipe and secalloc rewrites need no type info.
	// Injecting builtins here lets the first checker.Check() resolve
	// __moxie_secalloc without a re-typecheck pass for packages that use
	// secure allocation but no pipe/byte-compare rewrites.
	for _, pkg := range p.sorted {
		if isMoxieStringTarget(pkg.ImportPath) {
			// A literal-only pair joined by | must reach the checker as +:
			// go/types folds untyped string constants with a constant.BinaryOp
			// that panics on OR, and the pipe lowering runs after typecheck.
			rewriteConstPipes(pkg.Files)
			if !pkg.hasBuiltins && hasMoxieSecallocRefs(pkg.Files) {
				if f := injectMoxieByteBuiltins(p.fset, pkg.Name); f != nil {
					pkg.Files = append(pkg.Files, f)
					pkg.hasBuiltins = true
				}
			}
		}
	}

	// Typecheck all packages.
	for _, pkg := range p.sorted {
		err := pkg.Check()
		if err != nil {
			return err
		}
	}

	return nil
}

// OriginalDir returns the real directory name. It is the same as p.Dir except
// that if it is part of the cached GOROOT, its real location is returned.
func (p *Package) OriginalDir() string {
	return strings.TrimSuffix(p.program.getOriginalPath(p.Dir+string(os.PathSeparator)), string(os.PathSeparator))
}

// TypeInfo returns the go/types type-checking info for this package.
func (p *Package) TypeInfo() *types.Info {
	return &p.info
}

// parseFile parses a source file using the bootstrap parser (syntax package)
// and converts the result to go/ast.File for downstream compatibility.
// The *syntax.File is stored in p.SyntaxFiles for the native type checker (B1).
// data is the raw file contents, already read and hashed by parseFiles.


func (p *Package) parseFile(path string, data []byte, mode parser.Mode) (*ast.File, error) {
	originalPath := p.program.getOriginalPath(path)

	// Rewrite Moxie pragmas (//:linkname, //:inline, etc) to //go: form
	// so the Go parser associates them correctly with function declarations.
	data = rewriteMoxiePragmas(data)
	data = rewritePkgMainToInit(data)

	// The declaration forms go first: a package-scope binding has no keyword
	// in the language, and every pass below wants source Go's parser accepts.
	declResult := rewriteDeclForms(data, p.program.fset)
	if declResult.Err != nil {
		// The rewrite reports line:col, because it has the token positions and
		// no idea which file it was handed.
		return nil, fmt.Errorf("%s:%s", originalPath, declResult.Err)
	}
	data = declResult.Src

	// The termination word goes next: shutdown becomes __shutdown(), and the
	// channel/slice passes below parse that output as their input.
	shutdownResult := rewriteShutdownWord(data, p.program.fset)
	if shutdownResult.Err != nil {
		return nil, shutdownResult.Err
	}

	chanResult := rewriteChanLiterals(shutdownResult.Src, p.program.fset)
	if chanResult.Err != nil {
		return nil, chanResult.Err
	}
	sliceResult := rewriteSliceLiterals(chanResult.Src, p.program.fset, chanResult.MakeOffsets)
	if sliceResult.Err != nil {
		return nil, sliceResult.Err
	}
	// `parent, child := edge[In, Out]{depth}` lowers to the __edgealloc call
	// after the slice pass, so the Edge type names it emits are already in
	// their final spelling.
	edgeResult := rewriteEdgeDecls(sliceResult.Src, p.program.fset)
	if edgeResult.Err != nil {
		return nil, edgeResult.Err
	}
	data = edgeResult.Src

	if p.program.keepSyntaxFiles {
		af, sf, err := syntax.ConvertAndKeep(p.program.fset, originalPath, data)
		if err != nil {
			return nil, err
		}
		if sf != nil {
			p.SyntaxFiles = append(p.SyntaxFiles, sf)
		}
		return af, nil
	}
	af, err := syntax.Convert(p.program.fset, originalPath, data)
	if err != nil {
		return nil, err
	}
	return af, nil
}

// Parse parses and typechecks this package.
//
// Idempotent.
func (p *Package) Parse() error {
	if len(p.Files) != 0 {
		return nil // nothing to do (?)
	}

	// Load the AST.
	if p.ImportPath == "unsafe" {
		// Special case for the unsafe package, which is defined internally by
		// the types package.
		p.Pkg = types.Unsafe
		return nil
	}

	files, err := p.parseFiles()
	if err != nil {
		return err
	}
	files, err = p.injectBuiltinStrings(files)
	if err != nil {
		return err
	}
	p.Files = files

	return nil
}

// Check runs the package through the typechecker. The package must already be
// loaded and all dependencies must have been checked already.
//
// Idempotent.
func (p *Package) Check() error {
	if p.Pkg != nil {
		return nil // already typechecked
	}

	// Prepare some state used during type checking.
	var typeErrors []error
	checker := p.program.typeChecker // make a copy, because it will be modified
	checker.Error = func(err error) {
		typeErrors = append(typeErrors, err)
	}
	checker.Importer = p
	if p.Module.GoVersion != "" {
		// Setting the Go version for a module makes sure the type checker
		// errors out on language features not supported in that particular
		// version.
		//
		// Clamped to the version this binary's go/types was built with: a tree that
		// declares go1.27 cannot be checked by a checker built with go1.25 - go/types
		// refuses the version outright and returns nothing else, so one version line
		// hides every real diagnostic in the package. The features that binary does not
		// know are still reported; what is lost is the refusal itself.
		// The bound is the version THIS BINARY's go/types was built with, which is
		// runtime.Version(). The GOROOT on disk can be newer (the patched cache is a
		// copy of whatever source tree it was made from), and clamping to that would
		// leave the refusal in place.
		major, minor := runtimeVersion()
		var declaredMajor, declaredMinor int
		fmt.Sscanf(p.Module.GoVersion, "%d.%d", &declaredMajor, &declaredMinor)
		newer := declaredMajor > major || (declaredMajor == major && declaredMinor > minor)
		if newer {
			checker.GoVersion = fmt.Sprintf("go%d.%d", major, minor)
		} else {
			checker.GoVersion = "go" + p.Module.GoVersion
		}
	} else {
		// Version is not known, so use the currently installed Go version.
		// This is needed for `moxie run` for example.
		// Normally we'd use goenv.GorootVersionString(), but for compatibility
		// with Go 1.20 and below we need a version in the form of "go1.12" (no
		// patch version).
		// The GOROOT on disk can be newer than the go/types inside this binary (the
		// patched cache is a copy of the source tree it was built from), and a version
		// above the binary's own makes the checker refuse every package with
		// "requires newer Go version" instead of type-checking it.
		major, minor := runtimeVersion()
		checker.GoVersion = fmt.Sprintf("go%d.%d", major, minor)
	}
	initFileVersions(&p.info)
	// go/types records a node's scope only when the map exists before the check,
	// and the shadow rule below reads them: without this the first pass has no
	// scopes and every shadow goes unreported.
	if p.info.Scopes == nil {
		p.info.Scopes = make(map[ast.Node]*types.Scope)
	}

	// Do typechecking of the package.
	packageName := "main"
	if !p.program.SkipMainNameCheck {
		if p == p.program.MainPkg() {
			packageName = "main"
		} else {
			packageName = p.ImportPath
		}
	} else {
		packageName = p.ImportPath
	}
	// Statement-position pop becomes an explicit resize assignment before the
	// first type-check (pop(s) => s = resize(s, len(s)-1), pop(s, xs...) =>
	// s = resize(s, len(s)-len(xs))). Stage4's front end shrinks in place; this
	// keeps the legacy pipeline on the same semantics with no builtin special
	// case in the checker or the SSA builder.
	// pop is a function: the statement form becomes an explicit resize, and the
	// value form is hoisted into a read followed by that same resize.
	rewritePopStatements(p.Files)
	_, badPops := rewritePopExpressions(p.Files)
	if len(badPops) > 0 {
		return fmt.Errorf("%s: pop takes one element and a slice it can shorten; pop(s, xs...) is a statement", p.program.fset.Position(badPops[0]))
	}
	injectEmbedUses(p.Files)
	resolveBindingKeys(p.Files)
	typesPkg, err := checker.Check(packageName, p.program.fset, p.Files, &p.info)

	// Filter Moxie-specific type errors from the first pass.
	// string/[]byte unification: these are the same type in Moxie.
	// no-new-var errors: string==[]byte makes some := seem redundant.
	typeErrors = filterStringByteMismatch(typeErrors)
	typeErrors = filterNoNewVarErrors(typeErrors)
	typeErrors = filterUndefinedSliceAlloc(typeErrors)
	if err != nil && len(typeErrors) == 0 {
		err = nil
	}

	// A slice cannot be a map key. go/types accepts one because Moxie makes
	// slices comparable by content; the map stores the header, so m[k2] and
	// k == k2 would disagree. See firstSliceMapKey.
	if err == nil {
		if kpos, ktext := firstSliceMapKey(p.Files, &p.info); ktext != "" {
			return fmt.Errorf("%s: invalid map key type %s", p.program.fset.Position(kpos), ktext)
		}
	}

	// A fixed-extent array is not a type. Stdlib packages are exempt and still
	// hold arrays; user code gets the substitute in the message.
	if err == nil && (p == p.program.MainPkg() || userImportPath(p.ImportPath)) {
		if apos, isArray := firstArrayType(p.Files); isArray {
			return fmt.Errorf("%s: fixed-size arrays are not a type: write a slice with its length and capacity", p.program.fset.Position(apos))
		}
	}

	// A local declaration may not reuse a name visible from an enclosing scope:
	// the outer binding would be overwritten and the body would resolve the name
	// to the wrong object. This reads the FIRST type-check's object info, before
	// the rewrites below replace it.
	if err == nil {
		if spos, sname := firstShadowing(p.Files, &p.info); sname != "" {
			return fmt.Errorf("%s: '%s' shadows declaration in enclosing scope",
				p.program.fset.Position(spos), sname)
		}
	}

	// A channel, slice or map type cannot be named: its API is its spelling, and
	// a name hides it. See firstNamedAggregate. The builtin package is where
	// string itself is defined as []byte.
	if err == nil && p.ImportPath != "builtin" {
		if apos, aname := firstNamedAggregate(p.Files, &p.info); aname != "" {
			return fmt.Errorf("%s: type %s cannot be named over a channel, slice or map: its API is its spelling, so write it out or wrap it in a struct",
				p.program.fset.Position(apos), aname)
		}
	}

	// A value receiver over a named slice/map is a reference receiver: rewrite
	// it to a pointer receiver with (*name) uses, exactly as stage4 treats it.
	// This runs on the FIRST type-check's object info, so shadowing is exact;
	// the recheck below rebuilds that info for the rewritten AST.
	recvRewrites := rewriteValueReceiverRefs(p.Files, &p.info)

	// Two-pass Moxie rewrite: pipe concat (|), byte comparisons, switches.
	needsRecheck := recvRewrites > 0
	if isMoxieStringTarget(p.ImportPath) {
		// The typed half of the '+ on text' rule. It has to run here: the
		// rewrites below turn a text '+' into a __moxie_concat call, so the
		// SSA restriction sees no BinOp and the operator is gone. The constant
		// half (a fold hides the operator from the checker's operand types)
		// ran before any rewrite, in Program.Parse.
		if plusErrs := checkPlusOnTextTyped(p.Files, &p.info, p.program.fset); len(plusErrs) > 0 {
			return Errors{p, plusErrs}
		}
		pipeRewrites := findPipeConcat(p.Files, &p.info)
		cmpExprs := findByteComparisons(p.Files, &p.info)
		byteSwitches := findByteSwitches(p.Files, &p.info)
		addAssignCount := rewriteAddAssign(p.Files, &p.info)

		if len(pipeRewrites) > 0 || len(cmpExprs) > 0 || len(byteSwitches) > 0 || addAssignCount > 0 {
			applyPipeRewrites(p.Files, pipeRewrites)
			applyByteComparisonRewrites(p.Files, cmpExprs)
			applyByteSwitchRewrites(byteSwitches)
			typeErrors = filterPipeErrors(typeErrors)
			typeErrors = filterByteCompareErrors(typeErrors)

			if !p.hasBuiltins {
				if f := injectMoxieByteBuiltins(p.program.fset, p.Name); f != nil {
					p.Files = append(p.Files, f)
				}
			}
			needsRecheck = true
		}
	}

	// Re-typecheck after AST rewrites (pipe concat, byte comparisons,
	// switches, builtins injection). The rewrites modify the AST, so
	// the first pass type info is stale. Only needed when rewrites occurred.
	if needsRecheck {
		p.info = types.Info{
			Types:      make(map[ast.Expr]types.TypeAndValue),
			Instances:  make(map[*ast.Ident]types.Instance),
			Defs:       make(map[*ast.Ident]types.Object),
			Uses:       make(map[*ast.Ident]types.Object),
			Implicits:  make(map[ast.Node]types.Object),
			Scopes:     make(map[ast.Node]*types.Scope),
			Selections: make(map[*ast.SelectorExpr]*types.Selection),
		}
		initFileVersions(&p.info)
		typeErrors = nil
		checker2 := p.program.typeChecker
		checker2.Error = func(e error) {
			typeErrors = append(typeErrors, e)
		}
		checker2.Importer = p
		if p.Module.GoVersion != "" {
			checker2.GoVersion = "go" + p.Module.GoVersion
		} else {
			major, minor, verr := goenv.GetGorootVersion()
			if verr != nil {
				return verr
			}
			checker2.GoVersion = fmt.Sprintf("go%d.%d", major, minor)
		}
		typesPkg, err = checker2.Check(packageName, p.program.fset, p.Files, &p.info)
		typeErrors = filterPipeErrors(typeErrors)
		typeErrors = filterByteCompareErrors(typeErrors)
		typeErrors = filterNoNewVarErrors(typeErrors)
		typeErrors = filterStringByteMismatch(typeErrors)
		typeErrors = filterUndefinedSliceAlloc(typeErrors)
		// `f := ...` inside a function whose result is named f is shadowing, which the tree is
		// written with (pkg/syntax does it in every parser method). The named result is not a
		// redeclaration, so those messages are dropped; any other repeated name still reports.
		typeErrors = dropNamedResultShadows(p.program.fset, p.Files, typeErrors)
		if err != nil && len(typeErrors) == 0 {
			err = nil
		}
	}

	if err != nil {
		if err, ok := err.(Errors); ok {
			return err
		}
		if len(typeErrors) != 0 {
			return Errors{p, typeErrors}
		}
		// This can happen in some weird cases.
		// The only case I know is when compiling a Go 1.23 program, with a
		// Moxie version that supports Go 1.23 but is compiled using Go 1.22.
		// So this should be pretty rare.
		return Errors{p, []error{err}}
	}
	p.Pkg = typesPkg

	p.extractEmbedLines(checker.Error)
	if len(typeErrors) != 0 {
		return Errors{p, typeErrors}
	}

	// The declared pair is affine (docs/memory-model.md section 4, D19 rule 4):
	// one owner, one move. Checked on the final type information, after every
	// rewrite, because the declaration's lowered form is what the uses see.
	if errs := checkEdgeAffinity(p.Files, &p.info, p.program.fset); len(errs) != 0 {
		return Errors{p, errs}
	}

	return nil
}

// parseFiles parses the loaded list of files and returns this list.
func (p *Package) parseFiles() ([]*ast.File, error) {
	// Read every file before parsing any of them: a const declared in one
	// file is routinely referenced in another, so the dead-const scan is
	// package-wide, exactly as stage4 scans its concatenated package source.
	paths := make([]string, 0, len(p.GoFiles))
	datas := make([][]byte, 0, len(p.GoFiles))
	var fileErrs []error
	for _, file := range p.GoFiles {
		if !filepath.IsAbs(file) {
			file = filepath.Join(p.Dir, file)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			fileErrs = append(fileErrs, err)
			continue
		}
		paths = append(paths, file)
		datas = append(datas, data)
	}

	refs := make(map[string]bool)
	for _, data := range datas {
		collectConstRefs(data, refs)
	}

	var files []*ast.File
	for i, file := range paths {
		// Hash the raw bytes, not the stripped source: the action ID must
		// change whenever the file on disk changes.
		sum := sha512.Sum512_224(datas[i])
		p.FileHashes[p.program.getOriginalPath(file)] = sum[:]

		f, err := p.parseFile(file, stripUnusedConsts(datas[i], refs), parser.ParseComments)
		if err != nil {
			fileErrs = append(fileErrs, err)
			continue
		}
		// Blank imports are removed from Moxie: a blank import is a side-effect
		// import with no Moxie purpose (axiom 1: no hidden state). Dot imports
		// are kept for the toolchain (the compiler and stdlib are too large to
		// qualify every reference; the migration out is recorded in
		// docs/plan-manual-arena-recursion.md §0.3). go/types handles dot
		// imports natively; stage4 enforces the toolchain-only restriction.
		for _, spec := range f.Imports {
			if spec.Name != nil && spec.Name.Name == "_" {
				fileErrs = append(fileErrs, fmt.Errorf("%s: blank imports are not supported: import %s",
					p.program.fset.Position(spec.Pos()), spec.Path.Value))
			}
		}
		// Moxie requires a named result. Without the check an unnamed one is accepted and the
		// first bare `return` in the body is reported as "not enough return values" - a
		// message about the return rather than about the signature that made it impossible.
		//
		// User packages only, for now: src/runtime and its neighbours have not been brought
		// into line, and rejecting the standard library would make the compiler unable to
		// build itself over a rule it is being taught.
		fileErrs = append(fileErrs, unnamedResults(p.program.fset, f)...)
		// A statement after a return never runs. Nothing else says so: go/types checks what a
		// program means, not what it reaches, and the emitted Go compiles the dead statement
		// without a word.
		fileErrs = append(fileErrs, unreachableCode(p.program.fset, f)...)
		files = append(files, f)
	}

	if len(fileErrs) != 0 {
		return nil, Errors{p, fileErrs}
	}

	return files, nil
}


// resolveBindingKeys substitutes a package binding's VALUE where the binding is
// used as a keyed composite-literal index. A binding is a variable, immutable
// outside init(), so go/types will not accept it in a constant position; the
// value is what the language means, and stage4 already evaluates it. Measured on
// the tracev2 enum: with the substitution the `index NoExperiment must be integer
// constant` error goes, and a spurious `cannot use iota outside constant
// declaration` in the same file goes with it.
//
// Only an integer literal value is substituted, so a struct-literal field key
// that happens to share a name is not rewritten; if it did, the type checker
// reports an unknown field rather than the code silently changing meaning.
// substBindingInLen rewrites every package binding whose value is an integer
// literal, inside an array length expression. An array length must be constant,
// so a name that resolves to a literal binding stands for that literal; whole
// expressions like k*n need the rewrite inside the tree, not only when the
// length is the bare name.
func substBindingInLen(e ast.Expr, vals map[string]*ast.BasicLit) ast.Expr {
	switch v := e.(type) {
	case *ast.Ident:
		if lit, found := vals[v.Name]; found {
			return &ast.BasicLit{ValuePos: v.Pos(), Kind: token.INT, Value: lit.Value}
		}
	case *ast.BinaryExpr:
		v.X = substBindingInLen(v.X, vals)
		v.Y = substBindingInLen(v.Y, vals)
	case *ast.ParenExpr:
		v.X = substBindingInLen(v.X, vals)
	case *ast.UnaryExpr:
		v.X = substBindingInLen(v.X, vals)
	}
	return e
}

func resolveBindingKeys(files []*ast.File) {
	vals := map[string]*ast.BasicLit{}
	for _, f := range files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || (gd.Tok != token.VAR && gd.Tok != token.CONST) {
				continue
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 {
					continue
				}
				if bl, ok := vs.Values[0].(*ast.BasicLit); ok && bl.Kind == token.INT {
					vals[vs.Names[0].Name] = bl
				}
			}
		}
	}
	if len(vals) == 0 {
		return
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			// An array length must be a constant, and a package binding whose
			// value is an integer literal is that constant. The binding is a var
			// in the language, so the compiler cannot type-check the name; it
			// substitutes the value it was initialised with.
			if at, ok := n.(*ast.ArrayType); ok && at.Len != nil {
				at.Len = substBindingInLen(at.Len, vals)
			}
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, el := range cl.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				id, ok := kv.Key.(*ast.Ident)
				if !ok {
					continue
				}
				if v, found := vals[id.Name]; found {
					// A fresh node, not the declaration's: one node cannot have
					// two parents.
					kv.Key = &ast.BasicLit{ValuePos: id.Pos(), Kind: token.INT, Value: v.Value}
				}
			}
			return true
		})
	}
}

// injectEmbedUses marks the embed import used when a file carries a
// //go:embed directive but no other reference to the package. Go's compiler
// suppresses the unused-import check for such files; the type checker used
// here does not.
func injectEmbedUses(files []*ast.File) {
	for _, f := range files {
		hasEmbed := false
		for _, imp := range f.Imports {
			if imp.Path.Value == `"embed"` {
				hasEmbed = true
			}
		}
		if !hasEmbed {
			continue
		}
		hasDirective := false
		for _, cg := range f.Comments {
			if hasEmbedDirective(cg) {
				hasDirective = true
				break
			}
		}
		if !hasDirective {
			continue
		}
		f.Decls = append(f.Decls, &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{
			&ast.ValueSpec{
				Names: []*ast.Ident{ast.NewIdent("_")},
				Type: &ast.SelectorExpr{X: ast.NewIdent("embed"), Sel: ast.NewIdent("FS")},
			},
		}})
	}
}

func hasEmbedDirective(cg *ast.CommentGroup) bool {
	if cg == nil {
		return false
	}
	for _, c := range cg.List {
		if c.Text == "//go:embed" || strings.HasPrefix(c.Text, "//go:embed ") ||
			c.Text == "//:embed" || strings.HasPrefix(c.Text, "//:embed ") {
			return true
		}
	}
	return false
}

// nearestComment returns the comment group ending on the line immediately
// above pos.
func nearestComment(file *ast.File, pos token.Pos, fset *token.FileSet) *ast.CommentGroup {
	var best *ast.CommentGroup
	for _, cg := range file.Comments {
		if cg.End() < pos && (best == nil || cg.End() > best.End()) {
			best = cg
		}
	}
	if best == nil {
		return nil
	}
	if fset.Position(pos).Line-fset.Position(best.End()).Line <= 1 {
		return best
	}
	return nil
}

// extractEmbedLines finds all //go:embed lines in the package and matches them
// against EmbedFiles from `moxie list`.
func (p *Package) extractEmbedLines(addError func(error)) {
	for _, file := range p.Files {
		// Check for an `import "embed"` line at the start of the file.
		// //go:embed lines are only valid if the given file itself imports the
		// embed package. It is not valid if it is only imported in a separate
		// Go file.
		hasEmbed := false
		for _, importSpec := range file.Imports {
			if importSpec.Path.Value == `"embed"` {
				hasEmbed = true
			}
		}

		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.GenDecl:
				if decl.Tok != token.VAR {
					continue
				}
				for _, spec := range decl.Specs {
					spec := spec.(*ast.ValueSpec)
					var doc *ast.CommentGroup
					if decl.Lparen == token.NoPos {
						// Plain 'var' declaration, like:
						//   //go:embed hello.txt
						//   var hello string
						doc = decl.Doc
					} else {
						// Bigger 'var' declaration like:
						//   var (
						//       //go:embed hello.txt
						//       hello string
						//   )
						doc = spec.Doc
					}
					if doc == nil || !hasEmbedDirective(doc) {
						// The Moxie declaration form attaches the doc comment
						// to the spec even without a 'var (...)' group.
						doc = spec.Doc
					}
					if doc == nil || !hasEmbedDirective(doc) {
						doc = nearestComment(file, decl.Pos(), p.program.fset)
					}
					if doc == nil {
						// Some parse paths leave the comment in file.Comments
						// only. Take the nearest group ending on the line
						// immediately above the declaration.
						var best *ast.CommentGroup
						for _, cg := range file.Comments {
							if cg.End() < decl.Pos() && (best == nil || cg.End() > best.End()) {
								best = cg
							}
						}
						if best != nil {
							endLine := p.program.fset.Position(best.End()).Line
							declLine := p.program.fset.Position(decl.Pos()).Line
							if declLine-endLine <= 1 {
								doc = best
							}
						}
					}
					if doc == nil {
						continue
					}

					// Look for //go:embed comments.
					var allPatterns []string
					for _, comment := range doc.List {
						isGoEmbed := comment.Text == "//go:embed" || strings.HasPrefix(comment.Text, "//go:embed ")
						isMoxEmbed := comment.Text == "//:embed" || strings.HasPrefix(comment.Text, "//:embed ")
						if !isGoEmbed && !isMoxEmbed {
							continue
						}
						if isGoEmbed && !hasEmbed {
							addError(types.Error{
								Fset: p.program.fset,
								Pos:  comment.Pos() + 2,
								Msg:  "//go:embed only allowed in Go files that import \"embed\"",
							})
							// Continue, because otherwise we might run into
							// issues below.
							continue
						}
						directive := "//go:embed"
						if isMoxEmbed {
							directive = "//:embed"
						}
						patterns, err := p.parseGoEmbed(comment.Text[len(directive):], comment.Slash)
						if err != nil {
							addError(err)
							continue
						}
						if len(patterns) == 0 {
							addError(types.Error{
								Fset: p.program.fset,
								Pos:  comment.Pos() + 2,
								Msg:  "usage: //go:embed pattern...",
							})
							continue
						}
						for _, pattern := range patterns {
							// Check that the pattern is well-formed.
							// It must be valid: the Go toolchain has already
							// checked for invalid patterns. But let's check
							// anyway to be sure.
							if _, err := path.Match(pattern, ""); err != nil {
								addError(types.Error{
									Fset: p.program.fset,
									Pos:  comment.Pos(),
									Msg:  "invalid pattern syntax",
								})
								continue
							}
							allPatterns = append(allPatterns, pattern)
						}
					}

					if len(allPatterns) != 0 {
						// This is a //go:embed global. Do a few more checks.
						if len(spec.Names) != 1 {
							addError(types.Error{
								Fset: p.program.fset,
								Pos:  spec.Names[1].NamePos,
								Msg:  "//go:embed cannot apply to multiple vars",
							})
						}
						if spec.Values != nil {
							addError(types.Error{
								Fset: p.program.fset,
								Pos:  spec.Values[0].Pos(),
								Msg:  "//go:embed cannot apply to var with initializer",
							})
						}
						globalName := spec.Names[0].Name
						globalType := p.Pkg.Scope().Lookup(globalName).Type()
						valid, byteSlice := isValidEmbedType(globalType)
						if !valid {
							addError(types.Error{
								Fset: p.program.fset,
								Pos:  spec.Type.Pos(),
								Msg:  "//go:embed cannot apply to var of type " + globalType.String(),
							})
						}

						// Match all //go:embed patterns against the embed files
						// provided by `go list`, or against the package
						// directory when the list step did not report any.
						names := p.EmbedFiles
						if len(names) == 0 {
							dir := filepath.Dir(p.program.fset.Position(file.Pos()).Filename)
							seen := map[string]bool{}
							for _, pattern := range allPatterns {
								matches, _ := filepath.Glob(filepath.Join(dir, pattern))
								for _, m := range matches {
									rel, err := filepath.Rel(dir, m)
									if err != nil || seen[rel] {
										continue
									}
									seen[rel] = true
									names = append(names, filepath.ToSlash(rel))
								}
							}
						}
						for _, name := range names {
							for _, pattern := range allPatterns {
								if matchPattern(pattern, name) {
									p.EmbedGlobals[globalName] = append(p.EmbedGlobals[globalName], &EmbedFile{
										Name:      name,
										NeedsData: byteSlice,
									})
									break
								}
							}
						}
					}
				}
			}
		}
	}
}

// matchPattern returns true if (and only if) the given pattern would match the
// filename. The pattern could also match a parent directory of name, in which
// case hidden files do not match.
func matchPattern(pattern, name string) bool {
	// Match this file.
	matched, _ := path.Match(pattern, name)
	if matched {
		return true
	}

	// Match parent directories.
	dir := name
	for {
		dir, _ = path.Split(dir)
		if dir == "" {
			return false
		}
		dir = path.Clean(dir)
		if matched, _ := path.Match(pattern, dir); matched {
			// Pattern matches the directory.
			suffix := name[len(dir):]
			if strings.Contains(suffix, "/_") || strings.Contains(suffix, "/.") {
				// Pattern matches a hidden file.
				// Hidden files are included when listed directly as a
				// pattern, but not when they are part of a directory tree.
				// Source:
				// > If a pattern names a directory, all files in the
				// > subtree rooted at that directory are embedded
				// > (recursively), except that files with names beginning
				// > with ‘.’ or ‘_’ are excluded.
				return false
			}
			return true
		}
	}
}

// parseGoEmbed is like strings.Fields but for a //go:embed line. It parses
// regular fields and quoted fields (that may contain spaces).
func (p *Package) parseGoEmbed(args string, pos token.Pos) (patterns []string, err error) {
	args = strings.TrimSpace(args)
	initialLen := len(args)
	for args != "" {
		patternPos := pos + token.Pos(initialLen-len(args))
		switch args[0] {
		case '`', '"', '\\':
			// Parse the next pattern using the Go scanner.
			// This is perhaps a bit overkill, but it does correctly implement
			// parsing of the various Go strings.
			var sc scanner.Scanner
			fset := &token.FileSet{}
			file := fset.AddFile("", 0, len(args))
			sc.Init(file, []byte(args), nil, 0)
			_, tok, lit := sc.Scan()
			if tok != token.STRING || sc.ErrorCount != 0 {
				// Calculate start of token
				return nil, types.Error{
					Fset: p.program.fset,
					Pos:  patternPos,
					Msg:  "invalid quoted string in //go:embed",
				}
			}
			pattern := constant.StringVal(constant.MakeFromLiteral(lit, tok, 0))
			patterns = append(patterns, pattern)
			args = strings.TrimLeftFunc(args[len(lit):], unicode.IsSpace)
		default:
			// The value is just a regular value.
			// Split it at the first white space.
			index := strings.IndexFunc(args, unicode.IsSpace)
			if index < 0 {
				index = len(args)
			}
			pattern := args[:index]
			patterns = append(patterns, pattern)
			args = strings.TrimLeftFunc(args[len(pattern):], unicode.IsSpace)
		}
		if _, err := path.Match(patterns[len(patterns)-1], ""); err != nil {
			return nil, types.Error{
				Fset: p.program.fset,
				Pos:  patternPos,
				Msg:  "invalid pattern syntax",
			}
		}
	}
	return patterns, nil
}

// isValidEmbedType returns whether the given Go type can be used as a
// //go:embed type. This is only true for embed.FS, strings, and byte slices.
// The second return value indicates that this is a byte slice, and therefore
// the contents of the file needs to be passed to the compiler.
func isValidEmbedType(typ types.Type) (valid, byteSlice bool) {
	if typ.Underlying() == types.Typ[types.String] {
		// string type
		return true, false
	}
	if sliceType, ok := typ.Underlying().(*types.Slice); ok {
		if elemType, ok := sliceType.Elem().Underlying().(*types.Basic); ok && elemType.Kind() == types.Byte {
			// byte slice type
			return true, true
		}
	}
	if namedType, ok := typ.(*types.Named); ok && namedType.String() == "embed.FS" {
		// embed.FS type
		return true, false
	}
	return false, false
}

// Import implements types.Importer. It loads and parses packages it encounters
// along the way, if needed.
func (p *Package) Import(to string) (*types.Package, error) {
	if to == "unsafe" {
		return types.Unsafe, nil
	}
	if newTo, ok := p.ImportMap[to]; ok && !strings.HasSuffix(newTo, ".test]") {
		to = newTo
	}
	if imported, ok := p.program.Packages[to]; ok {
		return imported.Pkg, nil
	} else {
		return nil, errors.New("package not imported: " + to)
	}
}

// runtimeVersion is the Go release this binary's go/types belongs to.
func runtimeVersion() (major, minor int) {
	v := runtime.Version()
	v = strings.TrimPrefix(v, "go")
	v = v[:strings.IndexByte(v+"-", '-')]
	fmt.Sscanf(v, "%d.%d", &major, &minor)
	return major, minor
}

// unnamedResults reports every function declaration and function literal whose results are not
// named. A result name is what a bare `return` assigns to, so the rule is not style: without a
// name the body has nowhere to put the value.
func unnamedResults(fset *token.FileSet, file *ast.File) []error {
	var errs []error
	check := func(ft *ast.FuncType, what string) {
		if ft == nil || ft.Results == nil {
			return
		}
		for _, field := range ft.Results.List {
			if len(field.Names) > 0 {
				continue
			}
			errs = append(errs, fmt.Errorf(
				"%s: %s has an unnamed result: Moxie requires a named result, as in func() (n int32)",
				fset.Position(field.Pos()), what))
		}
	}
	for _, decl := range file.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok {
			check(fd.Type, "func "+fd.Name.Name)
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if fl, ok := n.(*ast.FuncLit); ok {
			check(fl.Type, "function literal")
		}
		return true
	})
	return errs
}


// unreachableCode reports a statement that follows one which never falls through.
//
// The scope is the statement list of a block, a case clause and a communication clause, which is
// where Go's own notion of a terminating statement applies. A label makes the following statement
// reachable again - `goto` can land on it - so a labelled statement is not reported.
func unreachableCode(fset *token.FileSet, file *ast.File) []error {
	var errs []error
	check := func(list []ast.Stmt) {
		for i := 0; i+1 < len(list); i++ {
			if !terminates(list[i]) {
				continue
			}
			if _, labelled := list[i+1].(*ast.LabeledStmt); labelled {
				continue
			}
			errs = append(errs, fmt.Errorf("%s: unreachable code", fset.Position(list[i+1].Pos())))
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.BlockStmt:
			check(v.List)
		case *ast.CaseClause:
			check(v.Body)
		case *ast.CommClause:
			check(v.Body)
		}
		return true
	})
	return errs
}

// terminates reports a statement after which the next statement in the same list cannot be
// reached: a return, or an unconditional branch out of the list.
func terminates(s ast.Stmt) (ok bool) {
	switch v := s.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return v.Tok == token.BREAK || v.Tok == token.CONTINUE || v.Tok == token.GOTO
	}
	return false
}


// dropNamedResultShadows removes the redeclaration reports for names that are the enclosing
// function's own named results.
//
// Moxie requires named results, so a body that begins `f := ...` shadows one every time a value is
// built for a result. Go's scope rules make that legal - the result is in the function scope, the
// body is a block inside it - and the tree is written that way, so reporting it would reject code
// that compiles today while saying nothing about the shadowing the language intends to forbid.
func dropNamedResultShadows(fset *token.FileSet, files []*ast.File, errs []error) []error {
	type span struct {
		from, to int
		results  map[string]bool
	}
	byFile := map[string][]span{}
	for _, f := range files {
		name := fset.Position(f.Pos()).Filename
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Type.Results == nil {
				continue
			}
			results := map[string]bool{}
			for _, field := range fn.Type.Results.List {
				for _, id := range field.Names {
					if id.Name != "_" {
						results[id.Name] = true
					}
				}
			}
			if len(results) == 0 {
				continue
			}
			byFile[name] = append(byFile[name], span{
				from:    fset.Position(fn.Body.Pos()).Line,
				to:      fset.Position(fn.Body.End()).Line,
				results: results,
			})
		}
	}
	var out []error
	for _, e := range errs {
		msg := e.Error()
		name, ok := repeatedName(msg)
		if !ok {
			out = append(out, e)
			continue
		}
		file := ""
		line := 0
		if m := positionIn(msg); m != nil {
			file = m[1]
			line = atoi(m[2])
		}
		shadow := false
		for _, sp := range byFile[file] {
			if line < sp.from || line > sp.to {
				continue
			}
			if sp.results[name] {
				shadow = true
				break
			}
		}
		if !shadow {
			out = append(out, e)
		}
	}
	return out
}

// repeatedName extracts the name from a redeclaration message.
func repeatedName(msg string) (name string, ok bool) {
	const suffix = " already declared; use = to assign"
	i := strings.Index(msg, suffix)
	if i < 0 {
		return "", false
	}
	head := msg[:i]
	if j := strings.LastIndexAny(head, ": "); j >= 0 {
		head = head[j+1:]
	}
	return strings.TrimSpace(head), head != ""
}

// positionIn finds the file, line and column a diagnostic names. The loader builds its errors
// from fset.Position, so the position is text, not a token.Pos.
var positionPattern = regexp.MustCompile(`^([^:]+):(\d+):(\d+): `)

func positionIn(msg string) []string {
	return positionPattern.FindStringSubmatch(msg)
}

// atoi converts a decimal field of a diagnostic, or 0.
func atoi(s string) (n int) {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return n
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}
