package compiler

import (
	"debug/dwarf"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math/bits"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/types/typeutil"
	"moxie/compiler/llvmutil"
	"moxie/loader"
	"moxie/src/moxie"
	"tinygo.org/x/go-llvm"
)

func init() {
	llvm.InitializeAllTargets()
	llvm.InitializeAllTargetMCs()
	llvm.InitializeAllTargetInfos()
	llvm.InitializeAllAsmParsers()
	llvm.InitializeAllAsmPrinters()
}

// createBuiltinCall handles builtin function calls that are not handled

// Config is the configuration for the compiler. Most settings should be copied
// directly from compileopts.Config, it recreated here to decouple the compiler
// package a bit and because it makes caching easier.
//
// This struct can be used for caching: if one of the flags here changes the
// code must be recompiled.
type Config struct {
	// Target and output information.
	Triple          string
	CPU             string
	Features        string
	ABI             string
	GOOS            string
	GOARCH          string
	BuildMode       string
	CodeModel       string
	RelocationModel string
	SizeLevel       int
	MoxieVersion    string // for llvm.ident

	// Various compiler options that determine how code is generated.
	Scheduler          string
	AutomaticStackSize bool
	DefaultStackSize   uint64
	MaxStackAlloc      uint64
	Debug              bool // Whether to emit debug information in the LLVM module.
	Nobounds           bool // Whether to skip bounds checks
	Cover              bool // Whether to emit per-block coverage hits (-cover)
	PanicStrategy      string
	StandaloneRuntime  bool // keep symbols external for cross-module linking
	NoMainArena        bool // -no-main-arena: package main gets no arena or return encode
	NoSovNotes         bool // -no-sov-notes: no sovereign arena note for mutating methods
	NoSov              bool // -no-sov: package main gets no sovereign arena (bootstrap only)
}

// compilerContext contains function-independent data that should still be
// available while compiling every function. It is not strictly read-only, but
// must not contain function-dependent data such as an IR builder.
type compilerContext struct {
	*Config
	DumpSSA          bool
	PrintAllocs      *regexp.Regexp // set when -print-allocs active; kept off Config to avoid cache key churn
	mod              llvm.Module
	ctx              llvm.Context
	builder          llvm.Builder // only used for constant operations
	dibuilder        *llvm.DIBuilder
	cu               llvm.Metadata
	difiles          map[string]llvm.Metadata
	ditypes          map[types.Type]llvm.Metadata
	llvmTypes        typeutil.Map
	interfaceTypes   typeutil.Map
	machine          llvm.TargetMachine
	targetData       llvm.TargetData
	intType          llvm.Type
	dataPtrType      llvm.Type // pointer in address space 0
	funcPtrType      llvm.Type // pointer in function address space (1 for AVR, 0 elsewhere)
	funcPtrAddrSpace int
	uintptrType      llvm.Type
	program          *ssa.Program
	diagnostics      []error
	functionInfos    map[*ssa.Function]functionInfo
	astComments      map[string]*ast.CommentGroup
	// stringConsts maps a string constant VALUE to the one global object that
	// holds it. See createConst: without it every use of one constant named a
	// different object, so a mutable literal was copied at every mention.
	stringConsts  map[*ssa.Const]llvm.Value
	embedGlobals  map[string][]*loader.EmbedFile
	pkg           *types.Package
	loaderPkg     *loader.Package // the loader's package, for its go/types info
	packageDir    string          // directory for this package
	pkgModulePath string          // module path of the package being compiled
	runtimePkg    *types.Package

	// Wasm spawn dispatch table. Populated by scanWasmSpawnTargets before
	// package compilation; consumed by emitWasmSpawnEntry after.
	wasmSpawnTargets []*wasmSpawnTarget
	wasmSpawnIndex   map[*ssa.Function]int32

	// Native spawn target table. Populated by scanNativeSpawnTargets;
	// consumed by setupNativeSpawnTargetChannels at child-target entry
	// to mark channel params pipe-bound to ChildPipeFd.
	nativeSpawnTargets []*nativeSpawnTarget
	nativeSpawnIndex   map[*ssa.Function]*nativeSpawnTarget

	// Sovereign arena: named struct types whose methods mutate the receiver.
	// Their LLVM struct type gets a trailing _arena pointer field, and their
	// methods borrow the receiver's arena in the prologue. Lazily computed.
	sovereignCache typeutil.Map // types.Type -> bool
}

// newCompilerContext returns a new compiler context ready for use, most
// importantly with a newly created LLVM context and module.
func newCompilerContext(moduleName string, machine llvm.TargetMachine, config *Config, dumpSSA bool, printAllocs *regexp.Regexp) *compilerContext {
	c := &compilerContext{
		Config:        config,
		DumpSSA:       dumpSSA,
		PrintAllocs:   printAllocs,
		difiles:       make(map[string]llvm.Metadata),
		ditypes:       make(map[types.Type]llvm.Metadata),
		machine:       machine,
		targetData:    machine.CreateTargetData(),
		functionInfos: map[*ssa.Function]functionInfo{},
		astComments:   map[string]*ast.CommentGroup{},
		stringConsts:  map[*ssa.Const]llvm.Value{},
	}

	c.ctx = llvm.NewContext()
	c.builder = c.ctx.NewBuilder()
	c.mod = c.ctx.NewModule(moduleName)
	c.mod.SetTarget(config.Triple)
	c.mod.SetDataLayout(c.targetData.String())
	if c.Debug {
		c.dibuilder = llvm.NewDIBuilder(c.mod)
	}

	c.uintptrType = c.ctx.IntType(c.targetData.PointerSize() * 8)
	// Moxie: int is always 32 bits on all targets. Slice headers still use
	// uintptr-sized len/cap; trunc/ext happens at the int boundary.
	c.intType = c.ctx.Int32Type()
	c.dataPtrType = llvm.PointerType(c.ctx.Int8Type(), 0)

	dummyFuncType := llvm.FunctionType(c.ctx.VoidType(), nil, false)
	dummyFunc := llvm.AddFunction(c.mod, "moxie.dummy", dummyFuncType)
	c.funcPtrAddrSpace = dummyFunc.Type().PointerAddressSpace()
	c.funcPtrType = dummyFunc.Type()
	dummyFunc.EraseFromParentAsFunction()

	return c
}

// Dispose everything related to the context, _except_ for the IR module (and
// the associated context).
func (c *compilerContext) dispose() {
	c.builder.Dispose()
}

// builder contains all information relevant to build a single function.
type builder struct {
	*compilerContext
	llvm.Builder
	fn                *ssa.Function
	llvmFnType        llvm.Type
	llvmFn            llvm.Value
	info              functionInfo
	coverThisFunc     bool                     // -cover and this function's package is user code
	locals            map[ssa.Value]llvm.Value // local variables
	tailBody          llvm.BasicBlock
	tailPhis          []llvm.Value
	tailCalls         map[*ssa.Call]bool
	blockInfo         []blockInfo
	currentBlock      *ssa.BasicBlock
	currentBlockInfo  *blockInfo
	tarjanStack       []uint
	tarjanIndex       uint
	phis              []phiNode
	deferPtr          llvm.Value
	deferFrame        llvm.Value
	landingpad        llvm.BasicBlock
	difunc            llvm.Metadata
	dilocals          map[*types.Var]llvm.Metadata
	initInlinedAt     llvm.Metadata            // fake inlinedAt position
	initPseudoFuncs   map[string]llvm.Metadata // fake "inlined" functions for proper init debug locations
	allDeferFuncs     []interface{}
	deferFuncs        map[*ssa.Function]int
	deferInvokeFuncs  map[string]int
	deferClosureFuncs map[*ssa.Function]int
	deferExprFuncs    map[ssa.Value]int
	selectRecvBuf     map[*ssa.Select]llvm.Value
	deferBuiltinFuncs map[ssa.Value]deferBuiltin
	runDefersBlock    []llvm.BasicBlock
	afterDefersBlock  []llvm.BasicBlock

	// pipeChannels tracks SSA channel values that route through a fork+
	// socketpair pipe (native spawn boundary). Presence in the map means
	// chan send/recv on this value should emit PipeChanSendCodec /
	// PipeChanRecvCodec (Codec-based serialization) instead of the
	// in-runtime queue path. Populated by createSpawn (parent) and
	// setupNativeSpawnTargetChannels (child).
	pipeChannels map[ssa.Value]bool

	// Arena prologue/epilogue state.
	fnArenaVal        llvm.Value // per-function arena (freed on return)
	parentArenaVal    llvm.Value // caller's arena, saved by a sovereign borrow
	arenaActive       bool       // true after emitArenaPrologue
	initArenaSave     llvm.Value // saved current arena of an initialiser (see createFunctionStart)
	arenaBorrowed     bool       // true when the arena is the receiver's sovereign arena
	stableRegistered  bool       // true when the receiver's arena is registered as stable for this frame
	sovereignActive   bool       // true inside a mutating sovereign method
	sovereignGroupVal llvm.Value // the receiver's sovGroup (for alloc redirection)
}

func newBuilder(c *compilerContext, irbuilder llvm.Builder, f *ssa.Function) *builder {
	fnType, fn := c.getFunction(f)
	return &builder{
		compilerContext: c,
		Builder:         irbuilder,
		fn:              f,
		llvmFnType:      fnType,
		llvmFn:          fn,
		info:            c.getFunctionInfo(f),
		locals:          make(map[ssa.Value]llvm.Value),
		dilocals:        make(map[*types.Var]llvm.Metadata),
	}
}

type blockInfo struct {
	// entry is the LLVM basic block corresponding to the start of this *ssa.Block.
	entry llvm.BasicBlock

	// exit is the LLVM basic block corresponding to the end of this *ssa.Block.
	// It will be different than entry if any of the block's instructions contain internal branches.
	exit llvm.BasicBlock

	// tarjan holds state for applying Tarjan's strongly connected components algorithm to the CFG.
	// This is used by defer.go to determine whether to stack- or heap-allocate defer data.
	tarjan tarjanNode
}

type deferBuiltin struct {
	callName string
	pos      token.Pos
	argTypes []types.Type
	callback int
}

type phiNode struct {
	ssa  *ssa.Phi
	llvm llvm.Value
}

// NewTargetMachine returns a new llvm.TargetMachine based on the passed-in
// configuration. It is used by the compiler and is needed for machine code
// emission.
func NewTargetMachine(config *Config) (llvm.TargetMachine, error) {
	target, err := llvm.GetTargetFromTriple(config.Triple)
	if err != nil {
		return llvm.TargetMachine{}, err
	}

	var codeModel llvm.CodeModel
	var relocationModel llvm.RelocMode

	switch config.CodeModel {
	case "default":
		codeModel = llvm.CodeModelDefault
	case "tiny":
		codeModel = llvm.CodeModelTiny
	case "small":
		codeModel = llvm.CodeModelSmall
	case "kernel":
		codeModel = llvm.CodeModelKernel
	case "medium":
		codeModel = llvm.CodeModelMedium
	case "large":
		codeModel = llvm.CodeModelLarge
	}

	switch config.RelocationModel {
	case "static":
		relocationModel = llvm.RelocStatic
	case "pic":
		relocationModel = llvm.RelocPIC
	case "dynamicnopic":
		relocationModel = llvm.RelocDynamicNoPic
	}

	machine := target.CreateTargetMachine(config.Triple, config.CPU, config.Features, llvm.CodeGenLevelDefault, relocationModel, codeModel)
	return machine, nil
}

// Sizes returns a types.Sizes appropriate for the given target machine. It
// includes the correct int size and alignment as is necessary for the Go
// typechecker.
func Sizes(machine llvm.TargetMachine) types.Sizes {
	targetData := machine.CreateTargetData()
	defer targetData.Dispose()

	// Moxie: int is always 32 bits on all targets.
	intWidth := 32

	// Construct a complex128 type because that's likely the type with the
	// biggest alignment on most/all ABIs.
	ctx := llvm.NewContext()
	defer ctx.Dispose()
	complex128Type := ctx.StructType([]llvm.Type{ctx.DoubleType(), ctx.DoubleType()}, false)
	return &stdSizes{
		IntSize:  int64(intWidth / 8),
		PtrSize:  int64(targetData.PointerSize()),
		MaxAlign: int64(targetData.ABITypeAlignment(complex128Type)),
	}
}

// CompilePackage compiles a single package to a LLVM module.
func CompilePackage(moduleName string, pkg *loader.Package, ssaPkg *ssa.Package, machine llvm.TargetMachine, config *Config, dumpSSA bool, printAllocs *regexp.Regexp) (llvm.Module, []error) {
	c := newCompilerContext(moduleName, machine, config, dumpSSA, printAllocs)
	defer c.dispose()
	c.loaderPkg = pkg
	c.packageDir = pkg.OriginalDir()
	c.pkgModulePath = pkg.Module.Path
	c.embedGlobals = pkg.EmbedGlobals
	c.pkg = pkg.Pkg
	rtSSAPkg := ssaPkg.Prog.ImportedPackage("runtime")
	if rtSSAPkg != nil {
		c.runtimePkg = rtSSAPkg.Pkg
	} else {
		// Standalone runtime compilation: runtime isn't "imported" but IS
		// in the program's package set.
		for _, p := range ssaPkg.Prog.AllPackages() {
			if p.Pkg != nil && p.Pkg.Path() == "runtime" {
				c.runtimePkg = p.Pkg
				rtSSAPkg = p
				break
			}
		}
		if c.runtimePkg == nil {
			fmt.Fprintf(os.Stderr, "[debug] runtimePkg not found. compiling=%s allPkgs=%d\n", pkg.Pkg.Path(), len(ssaPkg.Prog.AllPackages()))
			for _, p := range ssaPkg.Prog.AllPackages() {
				if p.Pkg != nil {
					fmt.Fprintf(os.Stderr, "  pkg: %s\n", p.Pkg.Path())
				}
			}
		}
	}
	c.program = ssaPkg.Prog

	// Convert AST to SSA.
	ssaPkg.Build()

	// Package-level Moxie restrictions (steps 8, 9, 10).
	c.checkPackageRestrictions(pkg)
	// API stability enforcement (step 11b).
	c.checkAPIStability(pkg)

	// Pre-scan for wasm spawn targets before any function compilation.
	c.scanWasmSpawnTargets(ssaPkg)
	// Pre-scan for native spawn targets so child-side prologue can wire ChildPipeFd.
	c.scanNativeSpawnTargets(ssaPkg)

	// Initialize debug information.
	if c.Debug {
		c.cu = c.dibuilder.CreateCompileUnit(llvm.DICompileUnit{
			Language:  0xb, // DW_LANG_C99 (0xc, off-by-one?)
			File:      "<unknown>",
			Dir:       "",
			Producer:  "Moxie",
			Optimized: true,
		})
	}

	// Load comments such as //go:extern on globals.
	c.loadASTComments(pkg)

	// Predeclare the runtime.alloc function, which is used by the wordpack
	// functionality.
	var allocPkg *ssa.Package
	if rtSSAPkg != nil {
		allocPkg = rtSSAPkg
	} else if pkg.Pkg.Path() == "runtime" {
		allocPkg = ssaPkg
	}
	if allocPkg != nil {
		if allocMember, ok := allocPkg.Members["alloc"]; ok {
			if allocFn, ok2 := allocMember.(*ssa.Function); ok2 {
				c.getFunction(allocFn)
			}
		}
	}

	// Compile all functions, methods, and global variables in this package.
	irbuilder := c.ctx.NewBuilder()
	defer irbuilder.Dispose()
	c.createPackage(irbuilder, ssaPkg)

	// Emit __spawn_entry export for wasm target after all spawn targets compiled.
	c.emitWasmSpawnEntry(irbuilder)

	// see: https://reviews.llvm.org/D18355
	if c.Debug {
		c.mod.AddNamedMetadataOperand("llvm.module.flags",
			c.ctx.MDNode([]llvm.Metadata{
				llvm.ConstInt(c.ctx.Int32Type(), 2, false).ConstantAsMetadata(), // Warning on mismatch
				c.ctx.MDString("Debug Info Version"),
				llvm.ConstInt(c.ctx.Int32Type(), 3, false).ConstantAsMetadata(), // DWARF version
			}),
		)
		c.mod.AddNamedMetadataOperand("llvm.module.flags",
			c.ctx.MDNode([]llvm.Metadata{
				llvm.ConstInt(c.ctx.Int32Type(), 7, false).ConstantAsMetadata(), // Max on mismatch
				c.ctx.MDString("Dwarf Version"),
				llvm.ConstInt(c.ctx.Int32Type(), 4, false).ConstantAsMetadata(),
			}),
		)
		if c.MoxieVersion != "" {
			// It is necessary to set llvm.ident, otherwise debugging on MacOS
			// won't work.
			c.mod.AddNamedMetadataOperand("llvm.ident",
				c.ctx.MDNode(([]llvm.Metadata{
					c.ctx.MDString("Moxie version " + c.MoxieVersion),
				})))
		}
		c.dibuilder.Finalize()
		c.dibuilder.Destroy()
	}

	// Add the "target-abi" flag, which is necessary on RISC-V otherwise it will
	// pick one that doesn't match the -mabi Clang flag.
	if c.ABI != "" {
		c.mod.AddNamedMetadataOperand("llvm.module.flags",
			c.ctx.MDNode([]llvm.Metadata{
				llvm.ConstInt(c.ctx.Int32Type(), 1, false).ConstantAsMetadata(), // Error on mismatch
				c.ctx.MDString("target-abi"),
				c.ctx.MDString(c.ABI),
			}),
		)
	}

	return c.mod, c.diagnostics
}

func (c *compilerContext) getRuntimeType(name string) types.Type {
	obj := c.runtimePkg.Scope().Lookup(name)
	if obj == nil {
		panic(fmt.Sprintf("runtime type %q not found in scope (pkg=%s, scope has %d names)", name, c.runtimePkg.Path(), c.runtimePkg.Scope().Len()))
	}
	return obj.(*types.TypeName).Type()
}

// emitLogAlloc emits runtime.logAlloc(siteID, size) at an allocation site
// when the function name matches the -print-allocs pattern. The runtime
// supplies the counter tables only when the alloc_trace build tag is set;
// without it logAlloc is a no-op and the site still gets a name in
// <output>.alloc_sites.json, so the emitted code is identical either way.
func (b *builder) emitLogAlloc(pos token.Pos, size llvm.Value) {
	if !b.PrintAllocs.MatchString(b.fn.RelString(nil)) {
		return
	}
	position := b.program.Fset.Position(pos)
	siteName := b.fn.RelString(nil) + "@" + position.Filename + ":" + strconv.Itoa(position.Line)
	siteIDVal := llvm.ConstInt(b.ctx.Int32Type(), uint64(nextAllocSite(siteName)), false)
	b.createRuntimeCall("logAlloc", []llvm.Value{siteIDVal, size}, "")
}

// coverPkg reports whether -cover instruments a package: the module being built
// and any main package. This is deliberately not isUserPackage: that rule also
// exempts anything under a "/pkg/" segment, which is the compiler's own layout,
// while a user module may well have one (smesh's relay lives in pkg/).
func (b *builder) coverPkg(pkg *ssa.Package) bool {
	if pkg == nil || pkg.Pkg == nil {
		return false
	}
	path := pkg.Pkg.Path()
	if path == "main" || path == "command-line-arguments" {
		return true
	}
	mp := b.pkgModulePath
	if mp == "" {
		return false
	}
	return path == mp || strings.HasPrefix(path, mp+"/")
}

// emitCoverHit emits runtime.coverHit(siteID) at the start of a basic block
// when -cover is active. The runtime's counter table exists only with the cover
// build tag, which -cover also sets; the site table is written beside the
// output as <output>.cover_sites.json, so a reporter can turn the counters back
// into covered and uncovered source lines.
//
// Only user packages are instrumented: stdlib and runtime code is not what a
// coverage run is measuring, and instrumenting the runtime's own coverHit would
// make it call itself while being compiled.
func (b *builder) emitCoverHit(block *ssa.BasicBlock) {
	if !b.Cover || !b.coverThisFunc {
		return
	}
	pos := b.fn.Pos()
	if len(block.Instrs) > 0 {
		if p := block.Instrs[0].Pos(); p != token.NoPos {
			pos = p
		}
	}
	position := b.program.Fset.Position(pos)
	// Compiler-synthesised helpers (__moxie_concat and friends) carry a
	// synthetic position such as <moxie:builtins>. Coverage is about source
	// lines, and a made-up file name in the report is noise, so they get no
	// site. stage4 never builds those helpers from statements, so it has none
	// to skip.
	if strings.HasPrefix(position.Filename, "<") {
		return
	}
	siteName := b.fn.RelString(nil) + "@" + b.coverReportFile(b.fn.Pkg.Pkg.Path(), position.Filename) + ":" + strconv.Itoa(position.Line)
	siteIDVal := llvm.ConstInt(b.ctx.Int32Type(), uint64(nextCoverSite(siteName)), false)
	b.createRuntimeCall("coverHit", []llvm.Value{siteIDVal}, "")
}

// coverReportFile qualifies a coverage site's file with its package path. The
// source positions are absolute paths, so the base name alone would merge files
// of different packages that share a name (a/hex.mx and b/hex.mx) into one row
// of a per-file report. The main package is the module root, so it takes the
// module path; that also keeps every site of a build under one prefix, which is
// how the report selects the module out of the link set. stage4 names the same
// site the same way.
func (b *builder) coverReportFile(pkgPath, file string) string {
	if file == "" {
		return file
	}
	if pkgPath == "" || pkgPath == "main" {
		pkgPath = b.pkgModulePath
	}
	if pkgPath == "" {
		return path.Base(file)
	}
	return pkgPath + "/" + path.Base(file)
}

// getLLVMRuntimeType obtains a named type from the runtime package and returns
// it as a LLVM type, creating it if necessary. It is a shorthand for
// getLLVMType(getRuntimeType(name)).
func (c *compilerContext) getLLVMRuntimeType(name string) llvm.Type {
	return c.getLLVMType(c.getRuntimeType(name))
}

// getLLVMType returns a LLVM type for a Go type. It doesn't recreate already
// created types. This is somewhat important for performance, but especially
// important for named struct types (which should only be created once).
func (c *compilerContext) getLLVMType(goType types.Type) llvm.Type {
	// Try to load the LLVM type from the cache.
	// Note: *types.Named isn't unique when working with generics.
	// See https://github.com/golang/go/issues/53914
	// This is the reason for using typeutil.Map to lookup LLVM types for Go types.
	ival := c.llvmTypes.At(goType)
	if ival != nil {
		return ival.(llvm.Type)
	}
	// Not already created, so adding this type to the cache.
	llvmType := c.makeLLVMType(goType)
	c.llvmTypes.Set(goType, llvmType)
	return llvmType
}

// makeLLVMType creates a LLVM type for a Go type. Don't call this, use
// getLLVMType instead.
func (c *compilerContext) makeLLVMType(goType types.Type) llvm.Type {
	switch typ := types.Unalias(goType).(type) {
	case *types.Array:
		elemType := c.getLLVMType(typ.Elem())
		return llvm.ArrayType(elemType, int(typ.Len()))
	case *types.Basic:
		switch typ.Kind() {
		case types.Bool, types.UntypedBool:
			return c.ctx.Int1Type()
		case types.Int8, types.Uint8:
			return c.ctx.Int8Type()
		case types.Int16, types.Uint16:
			return c.ctx.Int16Type()
		case types.Int32, types.Uint32:
			return c.ctx.Int32Type()
		case types.Int, types.Uint:
			return c.intType
		case types.Int64, types.Uint64:
			return c.ctx.Int64Type()
		case types.Float32:
			return c.ctx.FloatType()
		case types.Float64:
			return c.ctx.DoubleType()
		case types.Complex64:
			return c.ctx.StructType([]llvm.Type{c.ctx.FloatType(), c.ctx.FloatType()}, false)
		case types.Complex128:
			return c.ctx.StructType([]llvm.Type{c.ctx.DoubleType(), c.ctx.DoubleType()}, false)
		case types.String, types.UntypedString:
			return c.getLLVMRuntimeType("_string")
		case types.Uintptr:
			return c.uintptrType
		case types.UnsafePointer:
			return c.dataPtrType
		default:
			panic("unknown basic type: " + typ.String())
		}
	case *types.Chan, *types.Map, *types.Pointer:
		return c.dataPtrType // all pointers are the same
	case *types.Interface:
		return c.getLLVMRuntimeType("_interface")
	case *types.Named:
		if st, ok := typ.Underlying().(*types.Struct); ok {
			// Structs are a special case. While other named types are ignored
			// in LLVM IR, named structs are implemented as named structs in
			// LLVM. This is because it is otherwise impossible to create
			// self-referencing types such as linked lists.
			llvmName := typ.String()
			llvmType := c.ctx.StructCreateNamed(llvmName)
			c.llvmTypes.Set(goType, llvmType) // avoid infinite recursion
			underlying := c.getLLVMType(st)
			llvmType.StructSetBody(underlying.StructElementTypes(), false)
			return llvmType
		}
		return c.getLLVMType(typ.Underlying())
	case *types.Signature: // function value
		return c.getFuncType(typ)
	case *types.Slice:
		// Moxie: []byte uses the named _string type (string=[]byte unification).
		if basic, ok := typ.Elem().(*types.Basic); ok && basic.Kind() == types.Byte {
			return c.getLLVMRuntimeType("_string")
		}
		members := []llvm.Type{
			c.dataPtrType,
			c.uintptrType, // len
			c.uintptrType, // cap
		}
		return c.ctx.StructType(members, false)
	case *types.Struct:
		members := make([]llvm.Type, typ.NumFields())
		for i := 0; i < typ.NumFields(); i++ {
			members[i] = c.getLLVMType(typ.Field(i).Type())
		}
		return c.ctx.StructType(members, false)
	case *types.TypeParam:
		return c.getLLVMType(typ.Underlying())
	case *types.Tuple:
		members := make([]llvm.Type, typ.Len())
		for i := 0; i < typ.Len(); i++ {
			members[i] = c.getLLVMType(typ.At(i).Type())
		}
		return c.ctx.StructType(members, false)
	default:
		panic("unknown type: " + goType.String())
	}
}

// Is this a pointer type of some sort? Can be unsafe.Pointer or any *T pointer.
func isPointer(typ types.Type) bool {
	if _, ok := typ.(*types.Pointer); ok {
		return true
	} else if typ, ok := typ.(*types.Basic); ok && typ.Kind() == types.UnsafePointer {
		return true
	} else {
		return false
	}
}

// Get the DWARF type for this Go type.
func (c *compilerContext) getDIType(typ types.Type) llvm.Metadata {
	if md, ok := c.ditypes[typ]; ok {
		return md
	}
	md := c.createDIType(typ)
	c.ditypes[typ] = md
	return md
}

// createDIType creates a new DWARF type. Don't call this function directly,
// call getDIType instead.
func (c *compilerContext) createDIType(typ types.Type) llvm.Metadata {
	llvmType := c.getLLVMType(typ)
	sizeInBytes := c.targetData.TypeAllocSize(llvmType)
	switch typ := typ.(type) {
	case *types.Alias:
		// Implement types.Alias just like types.Named: by treating them like a
		// C typedef.
		temporaryMDNode := c.dibuilder.CreateReplaceableCompositeType(llvm.Metadata{}, llvm.DIReplaceableCompositeType{
			Tag:         dwarf.TagTypedef,
			SizeInBits:  sizeInBytes * 8,
			AlignInBits: uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
		})
		c.ditypes[typ] = temporaryMDNode
		md := c.dibuilder.CreateTypedef(llvm.DITypedef{
			Type: c.getDIType(types.Unalias(typ)), // TODO: use typ.Rhs in Go 1.23
			Name: typ.String(),
		})
		temporaryMDNode.ReplaceAllUsesWith(md)
		return md
	case *types.Array:
		return c.dibuilder.CreateArrayType(llvm.DIArrayType{
			SizeInBits:  sizeInBytes * 8,
			AlignInBits: uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
			ElementType: c.getDIType(typ.Elem()),
			Subscripts: []llvm.DISubrange{
				{
					Lo:    0,
					Count: typ.Len(),
				},
			},
		})
	case *types.Basic:
		var encoding llvm.DwarfTypeEncoding
		if typ.Info()&types.IsBoolean != 0 {
			encoding = llvm.DW_ATE_boolean
		} else if typ.Info()&types.IsFloat != 0 {
			encoding = llvm.DW_ATE_float
		} else if typ.Info()&types.IsComplex != 0 {
			encoding = llvm.DW_ATE_complex_float
		} else if typ.Info()&types.IsUnsigned != 0 {
			encoding = llvm.DW_ATE_unsigned
		} else if typ.Info()&types.IsInteger != 0 {
			encoding = llvm.DW_ATE_signed
		} else if typ.Kind() == types.UnsafePointer {
			return c.dibuilder.CreatePointerType(llvm.DIPointerType{
				Name:         "unsafe.Pointer",
				SizeInBits:   c.targetData.TypeAllocSize(llvmType) * 8,
				AlignInBits:  uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
				AddressSpace: 0,
			})
		} else if typ.Info()&types.IsString != 0 {
			return c.dibuilder.CreateStructType(llvm.Metadata{}, llvm.DIStructType{
				Name:        "string",
				SizeInBits:  sizeInBytes * 8,
				AlignInBits: uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
				Elements: []llvm.Metadata{
					c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
						Name:         "ptr",
						SizeInBits:   c.targetData.TypeAllocSize(c.dataPtrType) * 8,
						AlignInBits:  uint32(c.targetData.ABITypeAlignment(c.dataPtrType)) * 8,
						OffsetInBits: 0,
						Type:         c.getDIType(types.NewPointer(types.Typ[types.Byte])),
					}),
					c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
						Name:         "len",
						SizeInBits:   c.targetData.TypeAllocSize(c.uintptrType) * 8,
						AlignInBits:  uint32(c.targetData.ABITypeAlignment(c.uintptrType)) * 8,
						OffsetInBits: c.targetData.ElementOffset(llvmType, 1) * 8,
						Type:         c.getDIType(types.Typ[types.Uintptr]),
					}),
					c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
						Name:         "cap",
						SizeInBits:   c.targetData.TypeAllocSize(c.uintptrType) * 8,
						AlignInBits:  uint32(c.targetData.ABITypeAlignment(c.uintptrType)) * 8,
						OffsetInBits: c.targetData.ElementOffset(llvmType, 2) * 8,
						Type:         c.getDIType(types.Typ[types.Uintptr]),
					}),
				},
			})
		} else {
			panic("unknown basic type")
		}
		return c.dibuilder.CreateBasicType(llvm.DIBasicType{
			Name:       typ.String(),
			SizeInBits: sizeInBytes * 8,
			Encoding:   encoding,
		})
	case *types.Chan:
		return c.getDIType(types.NewPointer(c.program.ImportedPackage("runtime").Members["channel"].(*ssa.Type).Type()))
	case *types.Interface:
		return c.getDIType(c.program.ImportedPackage("runtime").Members["_interface"].(*ssa.Type).Type())
	case *types.Map:
		return c.getDIType(types.NewPointer(c.program.ImportedPackage("runtime").Members["hashmap"].(*ssa.Type).Type()))
	case *types.Named:
		// Placeholder metadata node, to be replaced afterwards.
		temporaryMDNode := c.dibuilder.CreateReplaceableCompositeType(llvm.Metadata{}, llvm.DIReplaceableCompositeType{
			Tag:         dwarf.TagTypedef,
			SizeInBits:  sizeInBytes * 8,
			AlignInBits: uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
		})
		c.ditypes[typ] = temporaryMDNode
		md := c.dibuilder.CreateTypedef(llvm.DITypedef{
			Type: c.getDIType(typ.Underlying()),
			Name: typ.String(),
		})
		temporaryMDNode.ReplaceAllUsesWith(md)
		return md
	case *types.Pointer:
		return c.dibuilder.CreatePointerType(llvm.DIPointerType{
			Pointee:      c.getDIType(typ.Elem()),
			SizeInBits:   c.targetData.TypeAllocSize(llvmType) * 8,
			AlignInBits:  uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
			AddressSpace: 0,
		})
	case *types.Signature:
		// actually a closure
		fields := llvmType.StructElementTypes()
		return c.dibuilder.CreateStructType(llvm.Metadata{}, llvm.DIStructType{
			SizeInBits:  sizeInBytes * 8,
			AlignInBits: uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
			Elements: []llvm.Metadata{
				c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
					Name:         "context",
					SizeInBits:   c.targetData.TypeAllocSize(fields[1]) * 8,
					AlignInBits:  uint32(c.targetData.ABITypeAlignment(fields[1])) * 8,
					OffsetInBits: 0,
					Type:         c.getDIType(types.Typ[types.UnsafePointer]),
				}),
				c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
					Name:         "fn",
					SizeInBits:   c.targetData.TypeAllocSize(fields[0]) * 8,
					AlignInBits:  uint32(c.targetData.ABITypeAlignment(fields[0])) * 8,
					OffsetInBits: c.targetData.ElementOffset(llvmType, 1) * 8,
					Type:         c.getDIType(types.Typ[types.UnsafePointer]),
				}),
			},
		})
	case *types.Slice:
		fields := llvmType.StructElementTypes()
		return c.dibuilder.CreateStructType(llvm.Metadata{}, llvm.DIStructType{
			Name:        typ.String(),
			SizeInBits:  sizeInBytes * 8,
			AlignInBits: uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
			Elements: []llvm.Metadata{
				c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
					Name:         "ptr",
					SizeInBits:   c.targetData.TypeAllocSize(fields[0]) * 8,
					AlignInBits:  uint32(c.targetData.ABITypeAlignment(fields[0])) * 8,
					OffsetInBits: 0,
					Type:         c.getDIType(types.NewPointer(typ.Elem())),
				}),
				c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
					Name:         "len",
					SizeInBits:   c.targetData.TypeAllocSize(c.uintptrType) * 8,
					AlignInBits:  uint32(c.targetData.ABITypeAlignment(c.uintptrType)) * 8,
					OffsetInBits: c.targetData.ElementOffset(llvmType, 1) * 8,
					Type:         c.getDIType(types.Typ[types.Uintptr]),
				}),
				c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
					Name:         "cap",
					SizeInBits:   c.targetData.TypeAllocSize(c.uintptrType) * 8,
					AlignInBits:  uint32(c.targetData.ABITypeAlignment(c.uintptrType)) * 8,
					OffsetInBits: c.targetData.ElementOffset(llvmType, 2) * 8,
					Type:         c.getDIType(types.Typ[types.Uintptr]),
				}),
			},
		})
	case *types.Struct:
		elements := make([]llvm.Metadata, typ.NumFields())
		for i := range elements {
			field := typ.Field(i)
			fieldType := field.Type()
			llvmField := c.getLLVMType(fieldType)
			elements[i] = c.dibuilder.CreateMemberType(llvm.Metadata{}, llvm.DIMemberType{
				Name:         field.Name(),
				SizeInBits:   c.targetData.TypeAllocSize(llvmField) * 8,
				AlignInBits:  uint32(c.targetData.ABITypeAlignment(llvmField)) * 8,
				OffsetInBits: c.targetData.ElementOffset(llvmType, i) * 8,
				Type:         c.getDIType(fieldType),
			})
		}
		md := c.dibuilder.CreateStructType(llvm.Metadata{}, llvm.DIStructType{
			SizeInBits:  sizeInBytes * 8,
			AlignInBits: uint32(c.targetData.ABITypeAlignment(llvmType)) * 8,
			Elements:    elements,
		})
		return md
	case *types.TypeParam:
		return c.getDIType(typ.Underlying())
	default:
		panic("unknown type while generating DWARF debug type: " + typ.String())
	}
}

// setDebugLocation sets the current debug location for the builder.
func (b *builder) setDebugLocation(pos token.Pos) {
	if pos == token.NoPos {
		// No debug information available for this instruction.
		b.SetCurrentDebugLocation(0, 0, b.difunc, llvm.Metadata{})
		return
	}

	position := b.program.Fset.Position(pos)
	if b.fn.Synthetic == "package initializer" {
		// Package initializers are treated specially, because while individual
		// Go SSA instructions have file/line/col information, the parent
		// function does not. LLVM doesn't store filename information per
		// instruction, only per function. We work around this difference by
		// creating a fake DIFunction for each Go file and say that the
		// instruction really came from that (fake) function but was inlined in
		// the package initializer function.
		position := b.program.Fset.Position(pos)
		name := filepath.Base(position.Filename)
		difunc, ok := b.initPseudoFuncs[name]
		if !ok {
			diFuncType := b.dibuilder.CreateSubroutineType(llvm.DISubroutineType{
				File: b.getDIFile(position.Filename),
			})
			difunc = b.dibuilder.CreateFunction(b.getDIFile(position.Filename), llvm.DIFunction{
				Name:         b.fn.RelString(nil) + "#" + name,
				File:         b.getDIFile(position.Filename),
				Line:         0,
				Type:         diFuncType,
				LocalToUnit:  true,
				IsDefinition: true,
				ScopeLine:    0,
				Flags:        llvm.FlagPrototyped,
				Optimized:    true,
			})
			b.initPseudoFuncs[name] = difunc
		}
		b.SetCurrentDebugLocation(uint(position.Line), uint(position.Column), difunc, b.initInlinedAt)
		return
	}

	// Regular debug information.
	b.SetCurrentDebugLocation(uint(position.Line), uint(position.Column), b.difunc, llvm.Metadata{})
}

// getLocalVariable returns a debug info entry for a local variable, which may
// either be a parameter or a regular variable. It will create a new metadata
// entry if there isn't one for the variable yet.
func (b *builder) getLocalVariable(variable *types.Var) llvm.Metadata {
	if dilocal, ok := b.dilocals[variable]; ok {
		// DILocalVariable was already created, return it directly.
		return dilocal
	}

	pos := b.program.Fset.Position(variable.Pos())

	// Check whether this is a function parameter.
	for i, param := range b.fn.Params {
		if param.Object().(*types.Var) == variable {
			// Yes it is, create it as a function parameter.
			dilocal := b.dibuilder.CreateParameterVariable(b.difunc, llvm.DIParameterVariable{
				Name:           param.Name(),
				File:           b.getDIFile(pos.Filename),
				Line:           pos.Line,
				Type:           b.getDIType(param.Type()),
				AlwaysPreserve: true,
				ArgNo:          i + 1,
			})
			b.dilocals[variable] = dilocal
			return dilocal
		}
	}

	// No, it's not a parameter. Create a regular (auto) variable.
	dilocal := b.dibuilder.CreateAutoVariable(b.difunc, llvm.DIAutoVariable{
		Name:           variable.Name(),
		File:           b.getDIFile(pos.Filename),
		Line:           pos.Line,
		Type:           b.getDIType(variable.Type()),
		AlwaysPreserve: true,
	})
	b.dilocals[variable] = dilocal
	return dilocal
}

// attachDebugInfo adds debug info to a function declaration. It returns the
// DISubprogram metadata node.
func (c *compilerContext) attachDebugInfo(f *ssa.Function) llvm.Metadata {
	pos := c.program.Fset.Position(f.Syntax().Pos())
	_, fn := c.getFunction(f)
	return c.attachDebugInfoRaw(f, fn, "", pos.Filename, pos.Line)
}

// attachDebugInfo adds debug info to a function declaration. It returns the
// DISubprogram metadata node. This method allows some more control over how
// debug info is added to the function.
func (c *compilerContext) attachDebugInfoRaw(f *ssa.Function, llvmFn llvm.Value, suffix, filename string, line int) llvm.Metadata {
	// Debug info for this function.
	params := getParams(f.Signature)
	diparams := make([]llvm.Metadata, 0, len(params))
	for _, param := range params {
		diparams = append(diparams, c.getDIType(param.Type()))
	}
	diFuncType := c.dibuilder.CreateSubroutineType(llvm.DISubroutineType{
		File:       c.getDIFile(filename),
		Parameters: diparams,
		Flags:      0, // ?
	})
	difunc := c.dibuilder.CreateFunction(c.getDIFile(filename), llvm.DIFunction{
		Name:         f.RelString(nil) + suffix,
		LinkageName:  c.getFunctionInfo(f).linkName + suffix,
		File:         c.getDIFile(filename),
		Line:         line,
		Type:         diFuncType,
		LocalToUnit:  true,
		IsDefinition: true,
		ScopeLine:    0,
		Flags:        llvm.FlagPrototyped,
		Optimized:    true,
	})
	llvmFn.SetSubprogram(difunc)
	return difunc
}

// getDIFile returns a DIFile metadata node for the given filename. It tries to
// use one that was already created, otherwise it falls back to creating a new
// one.
func (c *compilerContext) getDIFile(filename string) llvm.Metadata {
	if _, ok := c.difiles[filename]; !ok {
		dir, file := filepath.Split(filename)
		if dir != "" {
			dir = dir[:len(dir)-1]
		}
		c.difiles[filename] = c.dibuilder.CreateFile(file, dir)
	}
	return c.difiles[filename]
}

// createPackage builds the LLVM IR for all types, methods, and global variables
// in the given package.
func (c *compilerContext) createPackage(irbuilder llvm.Builder, pkg *ssa.Package) {
	// Sort by position, so that the order of the functions in the IR matches
	// the order of functions in the source file. This is useful for testing,
	// for example.
	var members []string
	for name := range pkg.Members {
		members = append(members, name)
	}
	sort.Slice(members, func(i, j int) bool {
		iPos := pkg.Members[members[i]].Pos()
		jPos := pkg.Members[members[j]].Pos()
		if i == j {
			// Cannot sort by pos, so do it by name.
			return members[i] < members[j]
		}
		return iPos < jPos
	})

	// Define all functions.
	for _, name := range members {
		member := pkg.Members[name]
		switch member := member.(type) {
		case *ssa.Function:
			if member.TypeParams() != nil {
				// Do not try to build generic (non-instantiated) functions.
				continue
			}
			// Create the function definition.
			b := newBuilder(c, irbuilder, member)
			if _, ok := mathToLLVMMapping[member.RelString(nil)]; ok && !strings.HasPrefix(c.Triple, "wasm") {
				// wasm has no libm: an LLVM math intrinsic LLVM cannot lower
				// inline becomes an `env.log`/`env.exp` import that the page
				// stubs to zero, so math.Lgamma(3) came out 0. Let the Moxie
				// body compile there; keep the intrinsic on targets with libm.
				// The body of this function (if there is one) is ignored and
				// replaced with a LLVM intrinsic call.
				b.defineMathOp()
				continue
			}
			if ok := b.defineMathBitsIntrinsic(); ok {
				// Like a math intrinsic, the body of this function was replaced
				// with a LLVM intrinsic.
				continue
			}
			if member.Blocks == nil {
				// Try to define this as an intrinsic function.
				b.defineIntrinsicFunction()
				// It might not be an intrinsic function but simply an external
				// function (defined via //go:linkname). Leave it undefined in
				// that case.
				continue
			}
			b.createFunction()
		case *ssa.Type:
			if types.IsInterface(member.Type()) {
				// Interfaces don't have concrete methods.
				continue
			}
			if _, isalias := member.Type().(*types.Alias); isalias {
				// Aliases don't need to be redefined, since they just refer to
				// an already existing type whose methods will be defined.
				continue
			}

			// Named type. We should make sure all methods are created.
			// This includes both functions with pointer receivers and those
			// without.
			methods := getAllMethods(pkg.Prog, member.Type())
			methods = append(methods, getAllMethods(pkg.Prog, types.NewPointer(member.Type()))...)
			// Moxie keeps a pointer-receiver method in the value type's method
			// set as well as *T's (a value boxes to a copy and dispatches on a
			// pointer to it), and MethodValue maps the value selection and the
			// pointer selection of that method to the same *ssa.Function.
			// Emit each function once: a second createFunction is a
			// redeclaration.
			seen := make(map[*ssa.Function]bool)
			for _, method := range methods {
				// Parse this method.
				fn := pkg.Prog.MethodValue(method)
				if fn == nil {
					continue // probably a generic method
				}
				if seen[fn] {
					continue
				}
				seen[fn] = true
				// A named type over a builtin inherits that builtin's String()
				// (moxie's method-set rule, mirrored in go/types). The inherited
				// function belongs to the builtin's declaring package; emitting
				// it here would define the same symbol in a second module.
				if obj, ok := method.Obj().(*types.Func); ok {
					memberT := member.Type()
					if p, isPtr := memberT.(*types.Pointer); isPtr {
						memberT = p.Elem()
					}
					if recvT := obj.Type().(*types.Signature).Recv().Type(); !types.Identical(recvT, memberT) {
						if p, isPtr := recvT.(*types.Pointer); isPtr {
							recvT = p.Elem()
						}
						if !types.Identical(recvT, memberT) {
							continue
						}
					}
				}
				if member.Type().String() != member.String() {
					// This is a member on a type alias. Do not build such a
					// function.
					continue
				}
				if fn.Blocks == nil {
					continue // external function
				}
				if fn.Synthetic != "" && fn.Synthetic != "package initializer" {
					// This function is a kind of wrapper function (created by
					// the ssa package, not appearing in the source code) that
					// is created by the getFunction method as needed.
					// Therefore, don't build it here to avoid "function
					// redeclared" errors.
					continue
				}
				// Create the function definition.
				b := newBuilder(c, irbuilder, fn)
				b.createFunction()
			}
		case *ssa.Global:
			// Global variable.
			info := c.getGlobalInfo(member)
			global := c.getGlobal(member)
			if info.linkData != nil {
				c.createLinkDataGlobal(member, global, info.linkData)
			} else if files, ok := c.embedGlobals[member.Name()]; ok {
				c.createEmbedGlobal(member, global, files)
			} else if !info.extern {
				global.SetInitializer(llvm.ConstNull(global.GlobalValueType()))
				global.SetVisibility(llvm.HiddenVisibility)
				if info.section != "" {
					global.SetSection(info.section)
				}
			}
		}
	}

	// Methods declared on a builtin type (src/runtime/stringer.mx) have no
	// *ssa.Type member to hang off: the receiver base is a universe type, not
	// a package-level type name. Emit the ones this package declares.
	c.createBuiltinMethods(irbuilder, pkg)

	// Add forwarding functions for functions that would otherwise be
	// implemented in assembly.
	for _, name := range members {
		member := pkg.Members[name]
		switch member := member.(type) {
		case *ssa.Function:
			if member.Blocks != nil {
				continue // external function
			}
			info := c.getFunctionInfo(member)
			if aliasName, ok := stdlibAliases[info.linkName]; ok {
				alias := c.mod.NamedFunction(aliasName)
				if alias.IsNil() {
					// Shouldn't happen, but perhaps best to just ignore.
					// The error will be a link error, if there is an error.
					continue
				}
				b := newBuilder(c, irbuilder, member)
				b.createAlias(alias)
			}
		}
	}
}

// builtinMethodReceivers are the builtin types the runtime declares methods
// on. Keep in step with src/runtime/stringer.mx.
var builtinMethodReceivers = []types.BasicKind{
	types.Bool,
	types.Int8, types.Int16, types.Int32, types.Int64,
	types.Uint8, types.Uint16, types.Uint32, types.Uint64,
	types.Float32, types.Float64,
	types.String,
	types.Uintptr,
}

// createBuiltinMethods creates the definitions of the methods this package
// declares on a builtin receiver. createPackage finds a named type's methods
// through its *ssa.Type member; a builtin receiver has none, so without this
// the declared function exists in the SSA program with a body but is never
// emitted, and every call to it is an undefined symbol.
func (c *compilerContext) createBuiltinMethods(irbuilder llvm.Builder, pkg *ssa.Package) {
	for _, kind := range builtinMethodReceivers {
		bt := types.Typ[kind]
		if bt == nil {
			continue
		}
		for _, typ := range []types.Type{bt, types.NewPointer(bt)} {
			for _, sel := range getAllMethods(c.program, typ) {
				obj, ok := sel.Obj().(*types.Func)
				if !ok || obj.Pkg() == nil || obj.Pkg() != pkg.Pkg {
					continue
				}
				fn := c.program.FuncValue(obj)
				if fn == nil || fn.Blocks == nil || fn.Synthetic != "" {
					continue
				}
				// A declaration may already exist: the interface invoke
				// wrapper in this same module references the method before
				// its body is emitted.
				if llvmFn := c.mod.NamedFunction(c.getFunctionInfo(fn).linkName); !llvmFn.IsNil() && !llvmFn.IsDeclaration() {
					continue
				}
				b := newBuilder(c, irbuilder, fn)
				b.createFunction()
			}
		}
	}
}

// createLinkDataGlobal binds a package-level byte slice to an external symbol.
// The header is a normal slice - len and cap are the declared length - and the
// data pointer is the symbol itself, declared extern_weak so that a build with
// no producer of it still links (and leaves the pointer null). Mirrors stage4's
// emitLinkDataGlobal.
func (c *compilerContext) createLinkDataGlobal(member *ssa.Global, global llvm.Value, ld *linkData) {
	typ, ok := member.Type().(*types.Pointer).Elem().Underlying().(*types.Slice)
	if !ok || typ.Elem().Underlying().(*types.Basic).Kind() != types.Byte {
		c.addError(member.Pos(), "//:linkdata must apply to a byte slice")
		return
	}
	blobType := llvm.ArrayType(c.ctx.Int8Type(), ld.length)
	blob := c.mod.NamedGlobal(ld.target)
	if blob.IsNil() {
		blob = llvm.AddGlobal(c.mod, blobType, ld.target)
		blob.SetLinkage(llvm.ExternalWeakLinkage)
		blob.SetAlignment(1)
	}
	length := llvm.ConstInt(c.uintptrType, uint64(ld.length), false)
	// len is the imported length; cap is all-ones (-1 when read as a signed
	// int32), which marks storage that is not ours to grow. push compares len
	// against cap and fails loud, so a write that would need room beyond the
	// imported blob dies instead of scribbling past the symbol.
	noCap := llvm.ConstInt(c.uintptrType, ^uint64(0), false)
	sliceObj := llvm.ConstNamedStruct(c.getLLVMRuntimeType("_string"), []llvm.Value{blob, length, noCap})
	global.SetInitializer(sliceObj)
	global.SetVisibility(llvm.HiddenVisibility)
}

// createEmbedGlobal creates an initializer for a //go:embed global variable.
func (c *compilerContext) createEmbedGlobal(member *ssa.Global, global llvm.Value, files []*loader.EmbedFile) {
	switch typ := member.Type().(*types.Pointer).Elem().Underlying().(type) {
	case *types.Basic:
		// String type.
		if typ.Kind() != types.String {
			// This is checked at the AST level, so should be unreachable.
			panic("expected a string type")
		}
		if len(files) != 1 {
			c.addError(member.Pos(), fmt.Sprintf("//go:embed for a string should be given exactly one file, got %d", len(files)))
			return
		}
		strObj := c.getEmbedFileString(files[0])
		global.SetInitializer(strObj)
		global.SetVisibility(llvm.HiddenVisibility)

	case *types.Slice:
		if typ.Elem().Underlying().(*types.Basic).Kind() != types.Byte {
			// This is checked at the AST level, so should be unreachable.
			panic("expected a byte slice")
		}
		if len(files) != 1 {
			c.addError(member.Pos(), fmt.Sprintf("//go:embed for a string should be given exactly one file, got %d", len(files)))
			return
		}
		file := files[0]
		bufferValue := c.ctx.ConstString(string(file.Data), false)
		bufferGlobal := llvm.AddGlobal(c.mod, bufferValue.Type(), c.pkg.Path()+"$embedslice")
		bufferGlobal.SetInitializer(bufferValue)
		bufferGlobal.SetLinkage(llvm.InternalLinkage)
		bufferGlobal.SetAlignment(1)
		slicePtr := llvm.ConstInBoundsGEP(bufferValue.Type(), bufferGlobal, []llvm.Value{
			llvm.ConstInt(c.uintptrType, 0, false),
			llvm.ConstInt(c.uintptrType, 0, false),
		})
		sliceLen := llvm.ConstInt(c.uintptrType, file.Size, false)
		sliceObj := llvm.ConstNamedStruct(c.getLLVMRuntimeType("_string"), []llvm.Value{slicePtr, sliceLen, sliceLen})
		global.SetInitializer(sliceObj)
		global.SetVisibility(llvm.HiddenVisibility)

		if c.Debug {
			// Add debug info to the slice backing array.
			position := c.program.Fset.Position(member.Pos())
			diglobal := c.dibuilder.CreateGlobalVariableExpression(llvm.Metadata{}, llvm.DIGlobalVariableExpression{
				File:        c.getDIFile(position.Filename),
				Line:        position.Line,
				Type:        c.getDIType(types.NewArray(types.Typ[types.Byte], int64(len(file.Data)))),
				LocalToUnit: true,
				Expr:        c.dibuilder.CreateExpression(nil),
			})
			bufferGlobal.AddMetadata(0, diglobal)
		}

	case *types.Struct:
		// Assume this is an embed.FS struct:
		// https://cs.opensource.google/go/go/+/refs/tags/go1.18.2:src/embed/embed.go;l=148
		// It looks like this:
		//   type FS struct {
		//       files *file
		//   }

		// Make a slice of the files, as they will appear in the binary. They
		// are sorted in a special way to allow for binary searches, see
		// src/embed/embed.go for details.
		dirset := map[string]struct{}{}
		var allFiles []*loader.EmbedFile
		for _, file := range files {
			allFiles = append(allFiles, file)
			dirname := file.Name
			for {
				dirname, _ = path.Split(path.Clean(dirname))
				if dirname == "" {
					break
				}
				if _, ok := dirset[dirname]; ok {
					break
				}
				dirset[dirname] = struct{}{}
				allFiles = append(allFiles, &loader.EmbedFile{
					Name: dirname,
				})
			}
		}
		sort.Slice(allFiles, func(i, j int) bool {
			dir1, name1 := path.Split(path.Clean(allFiles[i].Name))
			dir2, name2 := path.Split(path.Clean(allFiles[j].Name))
			if dir1 != dir2 {
				return dir1 < dir2
			}
			return name1 < name2
		})

		// Make the backing array for the []files slice. This is a LLVM global.
		embedFileStructType := typ.Field(0).Type().(*types.Pointer).Elem().(*types.Slice).Elem()
		llvmEmbedFileStructType := c.getLLVMType(embedFileStructType)
		var fileStructs []llvm.Value
		for _, file := range allFiles {
			fileStruct := llvm.ConstNull(llvmEmbedFileStructType)
			name := c.createConst(ssa.NewConst(constant.MakeString(file.Name), types.Typ[types.String]), getPos(member))
			fileStruct = c.builder.CreateInsertValue(fileStruct, name, 0, "") // "name" field
			if file.Hash != "" {
				data := c.getEmbedFileString(file)
				fileStruct = c.builder.CreateInsertValue(fileStruct, data, 1, "") // "data" field
			}
			fileStructs = append(fileStructs, fileStruct)
		}
		sliceDataInitializer := llvm.ConstArray(llvmEmbedFileStructType, fileStructs)
		sliceDataGlobal := llvm.AddGlobal(c.mod, sliceDataInitializer.Type(), c.pkg.Path()+"$embedfsfiles")
		sliceDataGlobal.SetInitializer(sliceDataInitializer)
		sliceDataGlobal.SetLinkage(llvm.InternalLinkage)
		sliceDataGlobal.SetGlobalConstant(true)
		sliceDataGlobal.SetUnnamedAddr(true)
		sliceDataGlobal.SetAlignment(c.targetData.ABITypeAlignment(sliceDataInitializer.Type()))
		if c.Debug {
			// Add debug information for code size attribution (among others).
			position := c.program.Fset.Position(member.Pos())
			diglobal := c.dibuilder.CreateGlobalVariableExpression(llvm.Metadata{}, llvm.DIGlobalVariableExpression{
				File:        c.getDIFile(position.Filename),
				Line:        position.Line,
				Type:        c.getDIType(types.NewArray(embedFileStructType, int64(len(allFiles)))),
				LocalToUnit: true,
				Expr:        c.dibuilder.CreateExpression(nil),
			})
			sliceDataGlobal.AddMetadata(0, diglobal)
		}

		// Create the slice object itself.
		// Because embed.FS refers to it as *[]embed.file instead of a plain
		// []embed.file, we have to store this as a global.
		slicePtr := llvm.ConstInBoundsGEP(sliceDataInitializer.Type(), sliceDataGlobal, []llvm.Value{
			llvm.ConstInt(c.uintptrType, 0, false),
			llvm.ConstInt(c.uintptrType, 0, false),
		})
		sliceLen := llvm.ConstInt(c.uintptrType, uint64(len(fileStructs)), false)
		sliceInitializer := c.ctx.ConstStruct([]llvm.Value{slicePtr, sliceLen, sliceLen}, false)
		sliceGlobal := llvm.AddGlobal(c.mod, sliceInitializer.Type(), c.pkg.Path()+"$embedfsslice")
		sliceGlobal.SetInitializer(sliceInitializer)
		sliceGlobal.SetLinkage(llvm.InternalLinkage)
		sliceGlobal.SetGlobalConstant(true)
		sliceGlobal.SetUnnamedAddr(true)
		sliceGlobal.SetAlignment(c.targetData.ABITypeAlignment(sliceInitializer.Type()))
		if c.Debug {
			position := c.program.Fset.Position(member.Pos())
			diglobal := c.dibuilder.CreateGlobalVariableExpression(llvm.Metadata{}, llvm.DIGlobalVariableExpression{
				File:        c.getDIFile(position.Filename),
				Line:        position.Line,
				Type:        c.getDIType(types.NewSlice(embedFileStructType)),
				LocalToUnit: true,
				Expr:        c.dibuilder.CreateExpression(nil),
			})
			sliceGlobal.AddMetadata(0, diglobal)
		}

		// Define the embed.FS struct. It has only one field: the files (as a
		// *[]embed.file).
		globalInitializer := llvm.ConstNull(c.getLLVMType(member.Type().(*types.Pointer).Elem()))
		globalInitializer = c.builder.CreateInsertValue(globalInitializer, sliceGlobal, 0, "")
		global.SetInitializer(globalInitializer)
		global.SetVisibility(llvm.HiddenVisibility)
		global.SetAlignment(c.targetData.ABITypeAlignment(globalInitializer.Type()))
	}
}

// getEmbedFileString returns the (constant) string object with the contents of
// the given file. This is a llvm.Value of a regular Go string.
func (c *compilerContext) getEmbedFileString(file *loader.EmbedFile) llvm.Value {
	dataGlobalName := "embed/file_" + file.Hash
	dataGlobal := c.mod.NamedGlobal(dataGlobalName)
	dataGlobalType := llvm.ArrayType(c.ctx.Int8Type(), int(file.Size))
	if dataGlobal.IsNil() {
		dataGlobal = llvm.AddGlobal(c.mod, dataGlobalType, dataGlobalName)
	}
	strPtr := llvm.ConstInBoundsGEP(dataGlobalType, dataGlobal, []llvm.Value{
		llvm.ConstInt(c.uintptrType, 0, false),
		llvm.ConstInt(c.uintptrType, 0, false),
	})
	strLen := llvm.ConstInt(c.uintptrType, file.Size, false)
	return llvm.ConstNamedStruct(c.getLLVMRuntimeType("_string"), []llvm.Value{strPtr, strLen, strLen})
}

// Start defining a function so that it can be filled with instructions: load
// parameters, create basic blocks, and set up debug information.
// This is separated out from createFunction() so that it is also usable to
// define compiler intrinsics like the atomic operations in sync/atomic.
func (b *builder) createFunctionStart(intrinsic bool) {
	// Per-frame arena state. The prologue emitters set these and the epilogue
	// reads them, so they must be cleared here for every function: leaking a
	// set flag into the next function makes it pop a stable-arena
	// registration (or restore a borrowed arena) that it never entered. A
	// free helper emitted after a sovereign method did exactly that - the
	// Ensure instantiation for []*K emitted SovereignRegRestore with no
	// matching SovereignRegStable, clearing the receiver's registration on
	// the first call so every later element relocation fell back to a deep
	// copy.
	b.arenaActive = false
	b.arenaBorrowed = false
	b.sovereignActive = false
	b.stableRegistered = false
	if b.DumpSSA {
		fmt.Printf("\nfunc %s:\n", b.fn)
	}
	if !b.llvmFn.IsDeclaration() {
		errValue := b.llvmFn.Name() + " redeclared in this program"
		fnPos := getPosition(b.llvmFn)
		if fnPos.IsValid() {
			errValue += "\n\tprevious declaration at " + fnPos.String()
		}
		b.addError(b.fn.Pos(), errValue)
		return
	}

	b.addStandardDefinedAttributes(b.llvmFn)
	if !b.info.exported && !b.StandaloneRuntime {
		// Do not set visibility for local linkage (internal or private).
		// Otherwise a "local linkage requires default visibility"
		// assertion error in llvm-project/llvm/include/llvm/IR/GlobalValue.h:236
		// is thrown.
		if b.llvmFn.Linkage() != llvm.InternalLinkage &&
			b.llvmFn.Linkage() != llvm.PrivateLinkage {
			b.llvmFn.SetVisibility(llvm.HiddenVisibility)
		}
		b.llvmFn.SetUnnamedAddr(true)
	}
	if b.info.section != "" {
		b.llvmFn.SetSection(b.info.section)
	}
	if b.info.exported {
		if strings.HasPrefix(b.Triple, "wasm") {
			// Set the exported name. This is necessary for WebAssembly because
			// otherwise the function is not exported.
			functionAttr := b.ctx.CreateStringAttribute("wasm-export-name", b.info.linkName)
			b.llvmFn.AddFunctionAttr(functionAttr)
		}
		if strings.HasPrefix(b.Triple, "wasm") || b.BuildMode == "c-shared" {
			// LTO generally optimizes away functions not called from within
			// the module. Exported functions must be explicitly marked as used.
			llvmutil.AppendToGlobal(b.mod, "llvm.used", b.llvmFn)
		}
	}

	// Some functions have a pragma controlling the inlining level.
	switch b.info.inline {
	case inlineHint:
		// Add LLVM inline hint to functions with //go:inline pragma.
		inline := b.ctx.CreateEnumAttribute(llvm.AttributeKindID("inlinehint"), 0)
		b.llvmFn.AddFunctionAttr(inline)
	case inlineNone:
		// Add LLVM attribute to always avoid inlining this function.
		noinline := b.ctx.CreateEnumAttribute(llvm.AttributeKindID("noinline"), 0)
		b.llvmFn.AddFunctionAttr(noinline)
	}

	if b.info.interrupt {
		// Mark this function as an interrupt.
		// This is necessary on MCUs that don't push caller saved registers when
		// entering an interrupt, such as on AVR.
		if strings.HasPrefix(b.Triple, "avr") {
			b.llvmFn.AddFunctionAttr(b.ctx.CreateStringAttribute("signal", ""))
		} else {
			b.addError(b.fn.Pos(), "//go:interrupt not supported on this architecture")
		}
	}

	// Add debug info, if needed.
	if b.Debug {
		if b.fn.Synthetic == "package initializer" {
			// Package initializer functions have no debug info. Create some
			// fake debug info to at least have *something*.
			b.difunc = b.attachDebugInfoRaw(b.fn, b.llvmFn, "", b.packageDir, 0)
		} else if b.fn.Syntax() != nil {
			// Create debug info file if needed.
			b.difunc = b.attachDebugInfo(b.fn)
		}
		b.setDebugLocation(b.fn.Pos())
	}

	// Pre-create all basic blocks in the function.
	var entryBlock llvm.BasicBlock
	if intrinsic {
		// This function isn't defined in Go SSA. It is probably a compiler
		// intrinsic (like an atomic operation). Create the entry block
		// manually.
		entryBlock = b.ctx.AddBasicBlock(b.llvmFn, "entry")
		// Intrinsics may create internal branches (e.g. nil checks).
		// They will attempt to access b.currentBlockInfo to update the exit block.
		// Create some fake block info for them to access.
		blockInfo := []blockInfo{
			{
				entry: entryBlock,
				exit:  entryBlock,
			},
		}
		b.blockInfo = blockInfo
		b.currentBlockInfo = &blockInfo[0]
	} else {
		blocks := b.fn.Blocks
		blockInfo := make([]blockInfo, len(blocks))
		for _, block := range b.fn.DomPreorder() {
			info := &blockInfo[block.Index]
			llvmBlock := b.ctx.AddBasicBlock(b.llvmFn, block.Comment)
			info.entry = llvmBlock
			info.exit = llvmBlock
		}
		b.blockInfo = blockInfo
		// Normal functions have an entry block.
		entryBlock = blockInfo[0].entry
	}
	b.SetInsertPointAtEnd(entryBlock)

	if b.fn.Synthetic == "package initializer" {
		b.initPseudoFuncs = make(map[string]llvm.Metadata)

		// Create a fake 'inlined at' metadata node.
		// See setDebugLocation for details.
		alloca := b.CreateAlloca(b.uintptrType, "")
		b.initInlinedAt = alloca.InstructionDebugLoc()
		alloca.EraseFromParentAsInstruction()
	}

	// Load function parameters
	llvmParamIndex := 0
	for _, param := range b.fn.Params {
		llvmType := b.getLLVMType(param.Type())
		fields := make([]llvm.Value, 0, 1)
		for _, info := range b.expandFormalParamType(llvmType, param.Name(), param.Type()) {
			param := b.llvmFn.Param(llvmParamIndex)
			param.SetName(info.name)
			fields = append(fields, param)
			llvmParamIndex++
		}
		b.locals[param] = b.collapseFormalParam(llvmType, fields)

		// Add debug information to this parameter (if available)
		if b.Debug && b.fn.Syntax() != nil {
			dbgParam := b.getLocalVariable(param.Object().(*types.Var))
			loc := b.GetCurrentDebugLocation()
			if len(fields) == 1 {
				expr := b.dibuilder.CreateExpression(nil)
				b.dibuilder.InsertValueAtEnd(fields[0], dbgParam, expr, loc, entryBlock)
			} else {
				fieldOffsets := b.expandFormalParamOffsets(llvmType)
				for i, field := range fields {
					expr := b.dibuilder.CreateExpression([]uint64{
						0x1000,              // DW_OP_LLVM_fragment
						fieldOffsets[i] * 8, // offset in bits
						b.targetData.TypeAllocSize(field.Type()) * 8, // size in bits
					})
					b.dibuilder.InsertValueAtEnd(field, dbgParam, expr, loc, entryBlock)
				}
			}
		}
	}

	if b.tailCalls = selfTailCalls(b.fn); len(b.tailCalls) > 0 {
		b.tailBlock()
	}

	// For native spawn targets, mark channel params as pipe-bound to ChildPipeFd.
	b.setupNativeSpawnTargetChannels()

	// Load free variables from the context. This is a closure (or bound
	// method).
	var context llvm.Value
	if !b.info.exported {
		context = b.llvmFn.LastParam()
		context.SetName("context")
	}
	if len(b.fn.FreeVars) != 0 {
		// Get a list of all variable types in the context.
		freeVarTypes := make([]llvm.Type, len(b.fn.FreeVars))
		for i, freeVar := range b.fn.FreeVars {
			freeVarTypes[i] = b.getLLVMType(freeVar.Type())
		}

		// Load each free variable from the context pointer.
		// A free variable is always a pointer when this is a closure, but it
		// can be another type when it is a wrapper for a bound method (these
		// wrappers are generated by the ssa package).
		for i, val := range b.emitPointerUnpack(context, freeVarTypes) {
			b.locals[b.fn.FreeVars[i]] = val
		}
	}

	if b.fn.Recover != nil {
		// This function has deferred function calls. Set some things up for
		// them.
		b.deferInitFunc()
	}

	// A call through a nil receiver is a named fault, emitted in the CALLEE so
	// a direct call, an interface dispatch and a deferred replay all reach it,
	// and before the arena prologue so a nil receiver never borrows an arena it
	// does not have. Without it the first field load from the null receiver is
	// undefined behaviour and the optimiser folds the tail to `unreachable`: the
	// program dies on the linker's int3 padding as SIGTRAP, exit 133, with
	// nothing on stderr (R34). Matches stage4 emitNilReceiverCheck.
	//
	// A pointer to a ZERO-SIZE object is left alone: it carries no address
	// information, there is nothing to dereference, and a method on an empty
	// handle (os.unixFilesystem) never reads its receiver. The check names a
	// fault; it does not invent one.
	if b.hasReceiver() {
		if ptr, ok := b.fn.Signature.Recv().Type().(*types.Pointer); ok {
			if b.targetData.TypeAllocSize(b.getLLVMType(ptr.Elem())) > 0 {
				recvPtr := b.CreateBitCast(b.locals[b.fn.Params[0]], b.dataPtrType, "nr.recv")
				msg := b.makeStringValue("nil receiver: " + b.getFunctionInfo(b.fn).linkName + " called on nil")
				b.createRuntimeCall("nilReceiverPanic", []llvm.Value{recvPtr, msg}, "")
			}
		}
	}

	// Arena prologue. Only methods that actually write to receiver fields
	// borrow the receiver's sovereign arena, so receiver writes land directly
	// in the object's stable arena (no relocation table needed). Every other
	// method - read-only methods included - uses a regular per-function arena
	// so its scratch is cleared at return. Matches stage4 ir_deepcopy.
	if b.hasReceiver() {
		recvType := b.fn.Signature.Recv().Type()
		if ptr, ok := recvType.(*types.Pointer); ok {
			elem := ptr.Elem()
			if named, ok := elem.(*types.Named); ok && b.runtimePkg != nil && b.isSovereignNamedType(named) {
				if ssaFuncWritesReceiver(b.fn) {
					b.noteSovereignMutating(named)
					b.emitSovereignPrologue(named)
					return
				}
				// Read-only method: keep the regular fn arena for scratch, but
				// register the receiver's arena as stable so returned views into
				// receiver data stay views.
				b.emitSovereignStableRegister()
			}
		}
	}
	needsArena := funcNeedsArenaCopy(b.fn, b.NoMainArena)
	if b.runtimePkg != nil && needsArena {
		b.fnArenaVal = b.createRuntimeCall("FnArenaPush", []llvm.Value{
			llvm.ConstInt(b.uintptrType, 65536, false),
		}, "fn_arena")
		b.arenaActive = true
	}
	// Initialisation code that writes a package global allocates in the ROOT
	// arena, not in whatever frame happens to be current. The restriction pass
	// permits global stores in any init-named function, but a lazy `initFoo`
	// called from deep inside a frame allocated into that frame's arena: the
	// global then dangled as soon as the caller returned, and the next reader
	// saw a recycled block. ecdsa's `_p256Cached` was built by initP256 lazily
	// during GenerateKey (whose arena is then reused) and read as garbage during
	// Sign. The package's real init() has always run this way - it pushes no
	// frame arena, so the current arena is the root - and the switch gives every
	// initialiser the same target. Restored at every return, before the return
	// encode, so the encode buffer still lands in the frame arena.
	if b.runtimePkg != nil && isInitFunc(b.fn) && funcStoresGlobal(b.fn) {
		b.initArenaSave = b.createRuntimeCall("CurrentArena", nil, "init.save")
		rootArena := b.createRuntimeCall("RootArena", nil, "init.root")
		b.createRuntimeCall("SetCurrentArena", []llvm.Value{rootArena}, "")
	}
}

// funcStoresGlobal reports whether fn stores into a package-level global,
// directly or through a field or index path rooted at one. Such a store is
// only legal in initialisation code (checkGlobalStore enforces that), and the
// memory it stores must outlive every frame.
func funcStoresGlobal(fn *ssa.Function) bool {
	if fn == nil || fn.Blocks == nil {
		return false
	}
	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			if store, ok := instr.(*ssa.Store); ok && globalName(store.Addr) != "" {
				return true
			}
		}
	}
	return false
}

// noteSovereignMutating reports that fn is a MUTATING method of a sovereign
// receiver, which is the same decision that emits the borrow in the prologue.
// The classification is invisible in the source: a method that looks read-only
// but calls a method on a receiver field borrows the receiver's arena, and
// every allocation it makes lives there until compaction instead of dying at
// return - the loop-scratch leak the relay kept rediscovering. One line on
// stderr per method, for user code only (the stdlib's own methods are not the
// subject of the note), silenced by -no-sov-notes. Not an error, not in
// diagnostics, and it changes no generated code.
func (b *builder) noteSovereignMutating(named *types.Named) {
	if b.NoSovNotes || b.fn == nil || b.fn.Pkg == nil || !b.isUserPackage(b.fn.Pkg) {
		return
	}
	if p := b.fn.Pkg.Pkg.Path(); p == "moxielang.dev/pkg" || strings.HasPrefix(p, "moxielang.dev/pkg/") {
		// The toolchain's own infrastructure packages (mxutil, mxregexp,
		// mxcover, ...) are not the stdlib, but every program pulls them in and
		// they are not the subject of the note: a hello-world would otherwise
		// report a dozen methods it never calls. The rest of the toolchain
		// exempts them by the same rule.
		return
	}
	recv := named.Obj()
	if recv == nil || recv.Pkg() == nil {
		return
	}
	name := b.fn.Name()
	if name == "init" || strings.HasPrefix(name, "init$") {
		// A package initialiser is not a method anybody calls.
		return
	}
	msg := fmt.Sprintf("note: method (*%s.%s).%s is mutating: its allocations land in the receiver's sovereign arena (they persist until compaction; put scratch in a free helper function), silence with -no-sov-notes\n",
		recv.Pkg().Name(), recv.Name(), name)
	if pos := b.fn.Pos(); pos.IsValid() && b.program != nil && b.program.Fset != nil {
		msg = b.program.Fset.Position(pos).String() + ": " + msg
	}
	os.Stderr.WriteString(msg)
}

// emitSovereignPrologue sets up a mutating method on a sovereign receiver:
// a scratch fn arena becomes the current arena, the receiver's group is
// acquired (lazily created), its data arena is registered stable, and a
// new allocation batch is started. All scratch data reachable from the
// receiver is relocated into the data arena at return (see the epilogue).
func (b *builder) emitSovereignPrologue(named *types.Named) {
	b.parentArenaVal = b.createRuntimeCall("CurrentArena", nil, "sov.parent")
	recv := b.fn.Params[0]
	recvVal := b.locals[recv]
	recvPtr := b.CreateBitCast(recvVal, b.dataPtrType, "sov.recv")
	recvType := b.fn.Signature.Recv().Type()
	if ptr, ok := recvType.(*types.Pointer); ok {
		recvType = ptr.Elem()
	}
	typeDesc := b.getTypeCode(recvType)
	group := b.createRuntimeCall("codecSovereignArena", []llvm.Value{recvPtr, typeDesc}, "sov.group")
	b.sovereignGroupVal = group
	b.sovereignActive = true
	dataArena := b.createRuntimeCall("sovDataArena", []llvm.Value{group}, "sov.data")
	b.createRuntimeCall("SovereignRegStable", []llvm.Value{dataArena}, "")
	b.createRuntimeCall("codecSovereignEnter", []llvm.Value{group}, "")
	// Borrow the receiver's data arena as this method's working arena: every
	// allocation lands there and is recorded by the arena's owner map, and
	// codecSovereignEndCall at return reclaims the call's batch. No scratch,
	// no relocation - maps and other arena-owning structures stay put.
	b.createRuntimeCall("SovereignSetArena", []llvm.Value{dataArena}, "")
	b.arenaActive = true
	b.arenaBorrowed = true
	b.stableRegistered = true
}

// emitSovereignStableRegister registers the receiver's sovereign arena (if it
// already exists) as the frame's stable arena - no allocation, no arena
// switch. Used by read-only methods of sovereign types so returned views into
// receiver data stay views while the method's own scratch lives in a regular
// fn arena.
func (b *builder) emitSovereignStableRegister() {
	recv := b.fn.Params[0]
	recvVal := b.locals[recv]
	var recvPtr llvm.Value
	if recvVal.Type().TypeKind() == llvm.PointerTypeKind {
		recvPtr = recvVal
	} else {
		// Value receiver: copy into an alloca so we can take its address.
		tmp := b.CreateAlloca(recvVal.Type(), "sov.recv.copy")
		b.CreateStore(recvVal, tmp)
		recvPtr = tmp
	}
	recvPtr = b.CreateBitCast(recvPtr, b.dataPtrType, "sov.stable.recv")
	b.createRuntimeCall("codecRegStable", []llvm.Value{recvPtr}, "")
	b.stableRegistered = true
}

// createFunction builds the LLVM IR implementation for this function. The
// function must not yet be defined, otherwise this function will create a
// diagnostic.
func (b *builder) createFunction() {
	b.createFunctionStart(false)

	// Check Moxie language restrictions on user code.
	b.checkMoxieRestrictions()

	// The program entry has to handle termination, and the spawn targets it
	// starts have to handle their own: the first is checked here, the second at
	// each spawn call.
	b.checkEntrySelect()

	// -cover instruments the module's own code only; decided once per function
	// so the per-block emission does not repeat the package walk.
	b.coverThisFunc = b.Cover && b.coverPkg(b.fn.Pkg)

	// Fill blocks with instructions.
	for _, block := range b.fn.DomPreorder() {
		if b.DumpSSA {
			fmt.Printf("%d: %s:\n", block.Index, block.Comment)
		}
		b.currentBlock = block
		b.currentBlockInfo = &b.blockInfo[block.Index]
		b.SetInsertPointAtEnd(b.currentBlockInfo.entry)
		if block.Index == 0 && !b.tailBody.IsNil() {
			b.tailEnter(b.currentBlockInfo.entry)
		}
		coverHitEmitted := false
		for _, instr := range block.Instrs {
			// The coverage hit goes after the block's PHI nodes and debug
			// records: LLVM requires PHIs to be grouped at the top, and this
			// position is the first instruction that is neither.
			if !coverHitEmitted {
				switch instr.(type) {
				case *ssa.Phi, *ssa.DebugRef:
				default:
					b.emitCoverHit(block)
					coverHitEmitted = true
				}
			}
			if instr, ok := instr.(*ssa.DebugRef); ok {
				if !b.Debug {
					continue
				}
				object := instr.Object()
				variable, ok := object.(*types.Var)
				if !ok {
					// Not a local variable.
					continue
				}
				if instr.IsAddr {
					// TODO, this may happen for *ssa.Alloc and *ssa.FieldAddr
					// for example.
					continue
				}
				dbgVar := b.getLocalVariable(variable)
				if dbgVar.IsNil() {
					// No DWARF record was created for this variable (the
					// type map did not cover it). Binding a location needs a
					// real DILocalVariable: passing a nil metadata handle
					// dereferences NULL inside the LLVM C API and the whole
					// compiler dies with SIGSEGV during createFunction - which
					// is what morly's tree did. Debug info for one variable is
					// optional; the program is not.
					continue
				}
				pos := b.program.Fset.Position(instr.Pos())
				dbgVal := b.getValue(instr.X, getPos(instr))
				if dbgVal.IsNil() {
					// The SSA value has no LLVM value yet: b.locals holds a zero
					// entry for a variable that was only declared (a named
					// result nothing ever stores, for instance). A dbg.value
					// needs a real value; handing the C API a zero handle
					// dereferences NULL and the compiler dies with SIGSEGV
					// during createFunction. That is what morly's `done`
					// variable did, on every build of the relay.
					//
					// Debug info is best effort per variable - the program is
					// not - so the record is skipped rather than fabricated.
					continue
				}
				b.dibuilder.InsertValueAtEnd(dbgVal, dbgVar, b.dibuilder.CreateExpression(nil), llvm.DebugLoc{
					Line:  uint(pos.Line),
					Col:   uint(pos.Column),
					Scope: b.difunc,
				}, b.GetInsertBlock())
				continue
			}
			if b.DumpSSA {
				if val, ok := instr.(ssa.Value); ok && val.Name() != "" {
					fmt.Printf("\t%s = %s\n", val.Name(), val.String())
				} else {
					fmt.Printf("\t%s\n", instr.String())
				}
			}
			if call, isCall := instr.(*ssa.Call); isCall && b.tailCalls[call] {
				b.tailJump(call)
				b.currentBlockInfo.exit = b.GetInsertBlock()
				break
			}
			b.createInstruction(instr)
			if alloc, isAlloc := instr.(*ssa.Alloc); isAlloc && alloc.Comment == "closed" && isSpawnTargetSig(b.fn.Signature) {
				// The target's breaker: the same channel spawn returned to the
				// parent. Asserting it here turns a direct call (not spawned,
				// so no breaker exists) into an immediate panic instead of a
				// select whose closed arm is nil and a loop that never ends.
				ch := b.createRuntimeCall("ClosedBreakerChan", nil, "")
				ch = b.createRuntimeCall("AssertBreaker", []llvm.Value{ch}, "")
				b.CreateStore(ch, b.locals[alloc])
			}
		}
		if b.fn.Name() == "init" && len(block.Instrs) == 0 {
			b.CreateRetVoid()
		}
	}

	// The rundefers instruction needs to be created after all defer
	// instructions have been created. Otherwise it won't handle all defer
	// cases.
	for i, bb := range b.runDefersBlock {
		b.SetInsertPointAtEnd(bb)
		b.createRunDefers()
		b.CreateBr(b.afterDefersBlock[i])
	}

	if b.hasDeferFrame() {
		// Create the landing pad block, where execution continues after a
		// panic.
		b.createLandingPad()
	}

	// Resolve phi nodes
	for _, phi := range b.phis {
		block := phi.ssa.Block()
		for i, edge := range phi.ssa.Edges {
			llvmVal := b.getValue(edge, getPos(phi.ssa))
			predIdx := block.Preds[i].Index
			llvmBlock := b.blockInfo[predIdx].exit
			phi.llvm.AddIncoming([]llvm.Value{llvmVal}, []llvm.BasicBlock{llvmBlock})
		}
	}

	// Create anonymous functions (closures etc.).
	for _, sub := range b.fn.AnonFuncs {
		b := newBuilder(b.compilerContext, b.Builder, sub)
		b.llvmFn.SetLinkage(llvm.InternalLinkage)
		b.createFunction()
	}

	// Create wrapper function that can be called externally.
	if b.info.wasmExport != "" {
		b.createWasmExport()
	}
}

// posser is an interface that's implemented by both ssa.Value and
// ssa.Instruction. It is implemented by everything that has a Pos() method,
// which is all that getPos() needs.
type posser interface {
	Pos() token.Pos
}

// getPos returns position information for a ssa.Value or ssa.Instruction.
//
// Not all instructions have position information, especially when they're
// implicit (such as implicit casts or implicit returns at the end of a
// function). In these cases, it makes sense to try a bit harder to guess what
// the position really should be.
func getPos(val posser) token.Pos {
	pos := val.Pos()
	if pos != token.NoPos {
		// Easy: position is known.
		return pos
	}

	// No position information is known.
	switch val := val.(type) {
	case *ssa.MakeInterface:
		return getPos(val.X)
	case *ssa.MakeClosure:
		return val.Fn.(*ssa.Function).Pos()
	case *ssa.Return:
		syntax := val.Parent().Syntax()
		if syntax != nil {
			// non-synthetic
			return syntax.End()
		}
		return token.NoPos
	case *ssa.FieldAddr:
		return getPos(val.X)
	case *ssa.IndexAddr:
		return getPos(val.X)
	case *ssa.Slice:
		return getPos(val.X)
	case *ssa.Store:
		return getPos(val.Addr)
	case *ssa.Extract:
		return getPos(val.Tuple)
	default:
		// This is reachable, for example with *ssa.Const, *ssa.If, and
		// *ssa.Jump. They might be implemented in some way in the future.
		return token.NoPos
	}
}

// hasReceiver returns true if this function is a method (has a receiver).
func (b *builder) hasReceiver() bool {
	sig := b.fn.Signature
	return sig != nil && sig.Recv() != nil
}

// isVoidSSAValue reports whether an instruction legitimately produces no LLVM
// value: a call to a function with no results (close, print, a void runtime
// helper). Those leave b.locals holding a zero handle by design, and every
// reader ignores the entry.
func isVoidSSAValue(instr ssa.Value) bool {
	t := instr.Type()
	if t == nil {
		return true
	}
	if tup, ok := t.(*types.Tuple); ok {
		return tup.Len() == 0
	}
	return false
}

// createInstruction builds the LLVM IR equivalent instructions for the
// particular Go SSA instruction.
func (b *builder) createInstruction(instr ssa.Instruction) {
	if b.Debug {
		b.setDebugLocation(getPos(instr))
	}

	switch instr := instr.(type) {
	case ssa.Value:
		if value, err := b.createExpr(instr); err != nil {
			// This expression could not be parsed. Add the error to the list
			// of diagnostics and continue with an undef value.
			// The resulting IR will be incorrect (but valid). However,
			// compilation can proceed which is useful because there may be
			// more compilation errors which can then all be shown together to
			// the user.
			b.diagnostics = append(b.diagnostics, err)
			b.locals[instr] = llvm.Undef(b.getLLVMType(instr.Type()))
		} else if value.IsNil() && !isVoidSSAValue(instr) {
			// createExpr answered (nil, nil) for a value that has one. Storing
			// a zero handle and carrying on turns the first reader into a
			// SIGSEGV inside the LLVM C API with no clue which value it was -
			// morly's spawn result did exactly that. Name it and substitute an
			// undef so the rest of the package is still compiled and every
			// other diagnostic is reported too.
			b.addError(instr.Pos(), fmt.Sprintf("internal: no LLVM value for %s (%T, type %s)", instr.Name(), instr, instr.Type()))
			b.locals[instr] = llvm.Undef(b.getLLVMType(instr.Type()))
		} else {
			b.locals[instr] = value
		}
	case *ssa.DebugRef:
		// ignore
	case *ssa.Defer:
		b.createDefer(instr)
	case *ssa.Go:
		// Moxie: go keyword banned in user code. Runtime/internal exempt.
		if b.isUserPackage(b.fn.Pkg) {
			b.addError(instr.Pos(), "moxie: the go keyword is not supported (there are no goroutines)")
		} else {
			b.createGo(instr)
		}
	case *ssa.If:
		cond := b.getValue(instr.Cond, getPos(instr))
		blockThen := b.blockInfo[instr.Block().Succs[0].Index].entry
		blockElse := b.blockInfo[instr.Block().Succs[1].Index].entry
		b.CreateCondBr(cond, blockThen, blockElse)
	case *ssa.Jump:
		blockJump := b.blockInfo[instr.Block().Succs[0].Index].entry
		b.CreateBr(blockJump)
	case *ssa.MapUpdate:
		m := b.getValue(instr.Map, getPos(instr))
		key := b.getValue(instr.Key, getPos(instr))
		value := b.getValue(instr.Value, getPos(instr))
		mapType := instr.Map.Type().Underlying().(*types.Map)
		b.createMapUpdate(mapType.Key(), m, key, value, instr.Pos())
	case *ssa.Panic:
		value := b.getValue(instr.X, getPos(instr))
		if types.IsInterface(instr.X.Type()) {
			// A panic operand the checker boxed into the empty interface (it
			// does that for a deferred builtin call, whose arguments are
			// checked against `func(any)`) is two pointers, not a string.
			tc := b.CreateExtractValue(value, 0, "panic.typecode")
			v := b.CreateExtractValue(value, 1, "panic.value")
			b.createRuntimeInvoke("_panicIface", []llvm.Value{tc, v}, "")
		} else {
			b.createRuntimeInvoke("_panic", []llvm.Value{value}, "")
		}
		b.CreateUnreachable()
	case *ssa.Return:
		if b.hasDeferFrame() {
			b.createRuntimeCall("destroyDeferFrame", []llvm.Value{b.deferFrame}, "")
		}
		if !b.initArenaSave.IsNil() {
			// Hand the caller's arena back before the return encode: the
			// initialiser ran with the root as its allocation target, and the
			// encode buffer must still be allocated in this frame's arena so it
			// dies with the frame.
			b.createRuntimeCall("InitArenaRestore", []llvm.Value{b.initArenaSave}, "")
		}
		if !b.arenaActive {
			// Read-only sovereign methods register the receiver's arena as
			// stable without pushing an fn arena; restore that registration
			// here since emitArenaEpilogue (which does the restore) is only
			// reached when arenaActive.
			if b.stableRegistered {
				b.createRuntimeCall("SovereignRegRestore", nil, "")
			}
			if len(instr.Results) == 0 {
				b.CreateRetVoid()
			} else if len(instr.Results) == 1 {
				b.CreateRet(b.getValue(instr.Results[0], getPos(instr)))
			} else {
				llvmType := b.llvmFn.GlobalValueType().ReturnType()
				retVal := llvm.ConstNull(llvmType)
				for i, result := range instr.Results {
					retVal = b.CreateInsertValue(retVal, b.getValue(result, getPos(instr)), i, "")
				}
				b.CreateRet(retVal)
			}
			break
		}
		b.emitArenaEpilogue(instr)
	case *ssa.RunDefers:
		// Note where we're going to put the rundefers block
		run := b.insertBasicBlock("rundefers.block")
		b.CreateBr(run)
		b.runDefersBlock = append(b.runDefersBlock, run)

		after := b.insertBasicBlock("rundefers.after")
		b.SetInsertPointAtEnd(after)
		b.afterDefersBlock = append(b.afterDefersBlock, after)
	case *ssa.Send:
		b.createChanSend(instr)
	case *ssa.Store:
		llvmAddr := b.getValue(instr.Addr, getPos(instr))
		llvmVal := b.getValue(instr.Val, getPos(instr))
		if llvmVal.IsNil() || llvmAddr.IsNil() {
			// createExpr returned a zero handle without an error, so there is
			// nothing to store INTO. Handing it to Builder.CreateStore
			// dereferences NULL inside the C API and takes the whole compiler
			// down with SIGSEGV - which is what morly's tree did on a
			// `*chan struct{} = <chan struct{} value>` store (the value's
			// handle comes back nil). Name the instruction and stop building
			// this function: a diagnostic the caller can act on beats a crash,
			// and the underlying missing createExpr case is recorded in
			// the work log.
			b.addError(instr.Pos(), "internal: no LLVM value for this store (value type "+instr.Val.Type().String()+", address type "+instr.Addr.Type().String()+")")
			return
		}
		b.createNilCheck(instr.Addr, llvmAddr, "store")
		if b.targetData.TypeAllocSize(b.getLLVMType(instr.Val.Type())) == 0 {
			return
		}
		b.CreateStore(llvmVal, llvmAddr)
	default:
		b.addError(instr.Pos(), "unknown instruction: "+instr.String())
	}
}

// sliceAllocType returns the slice/string underlying type for an Alloc,
// or nil if the alloc is not for a slice/string.
func (b *builder) sliceAllocType(expr *ssa.Alloc) types.Type {
	pt, ok := expr.Type().(*types.Pointer)
	if !ok {
		return nil
	}
	u := pt.Elem().Underlying()
	switch u.(type) {
	case *types.Slice:
		return u
	case *types.Basic:
		bb := u.(*types.Basic)
		if bb.Kind() == types.String || bb.Kind() == types.UntypedString {
			return u
		}
	}
	return nil
}

// makeDefaultSlice creates a {alloc(4096*elemSize), 0, 4096} slice value.
func (b *builder) makeDefaultSlice(sl *types.Slice, pos token.Pos) llvm.Value {
	capVal := uint64(4096)
	et := b.getLLVMType(sl.Elem())
	elemSize := b.targetData.TypeAllocSize(et)
	sizeVal := llvm.ConstInt(b.uintptrType, capVal*elemSize, false)
	layoutVal := b.createObjectLayout(et, pos)
	dataBuf := b.createRuntimeCall("alloc", []llvm.Value{sizeVal, layoutVal, llvm.ConstNull(b.dataPtrType)}, "slice.cap4k")
	typ := b.getLLVMType(sl)
	sliceVal := llvm.Undef(typ)
	sliceVal = b.CreateInsertValue(sliceVal, dataBuf, 0, "")
	sliceVal = b.CreateInsertValue(sliceVal, llvm.ConstInt(b.uintptrType, 0, false), 1, "")
	sliceVal = b.CreateInsertValue(sliceVal, llvm.ConstInt(b.uintptrType, capVal, false), 2, "")
	return sliceVal
}

func (b *builder) makeDefaultStringSlice(pos token.Pos) llvm.Value {
	capVal := uint64(4096)
	sizeVal := llvm.ConstInt(b.uintptrType, capVal, false)
	layoutVal := llvm.ConstNull(b.dataPtrType)
	dataBuf := b.createRuntimeCall("alloc", []llvm.Value{sizeVal, layoutVal, llvm.ConstNull(b.dataPtrType)}, "str.cap4k")
	typ := b.getLLVMRuntimeType("_string")
	sliceVal := llvm.Undef(typ)
	sliceVal = b.CreateInsertValue(sliceVal, dataBuf, 0, "")
	sliceVal = b.CreateInsertValue(sliceVal, llvm.ConstInt(b.uintptrType, 0, false), 1, "")
	sliceVal = b.CreateInsertValue(sliceVal, llvm.ConstInt(b.uintptrType, capVal, false), 2, "")
	return sliceVal
}

// createBuiltin lowers a builtin Go function (close, delete, etc.) to
// LLVM IR. It uses runtime calls for some builtins.
func (b *builder) createBuiltin(argTypes []types.Type, argValues []llvm.Value, callName string, pos token.Pos) (llvm.Value, error) {
	switch callName {
	case "cap":
		value := argValues[0]
		var llvmCap llvm.Value
		switch argTypes[0].Underlying().(type) {
		case *types.Chan:
			llvmCap = b.createRuntimeCall("chanCap", []llvm.Value{value}, "cap")
		case *types.Slice:
			// cap() must never show the linkdata sentinel: every consumer
			// assumes 0 <= len <= cap, and s[:cap(s)] on a -1 capacity traps
			// like corruption. push/pop/resize still read the raw capacity
			// word and refuse the binding.
			llvmLen := b.CreateExtractValue(value, 1, "cap.len")
			llvmCap = b.CreateExtractValue(value, 2, "cap")
			ext := b.CreateICmp(llvm.IntEQ, llvmCap,
				llvm.ConstInt(llvmCap.Type(), ^uint64(0), false), "cap.external")
			llvmCap = b.CreateSelect(ext, llvmLen, llvmCap, "cap.visible")
		default:
			return llvm.Value{}, b.makeError(pos, "todo: cap: unknown type")
		}
		capSize := b.targetData.TypeAllocSize(llvmCap.Type())
		intSize := b.targetData.TypeAllocSize(b.intType)
		if capSize < intSize {
			llvmCap = b.CreateZExt(llvmCap, b.intType, "cap.int")
		} else if capSize > intSize {
			llvmCap = b.CreateTrunc(llvmCap, b.intType, "cap.int")
		}
		return llvmCap, nil
	case "close":
		b.createChanClose(argValues[0])
		return llvm.Value{}, nil
	case "complex":
		r := argValues[0]
		i := argValues[1]
		t := argTypes[0].Underlying().(*types.Basic)
		var cplx llvm.Value
		switch t.Kind() {
		case types.Float32:
			cplx = llvm.Undef(b.ctx.StructType([]llvm.Type{b.ctx.FloatType(), b.ctx.FloatType()}, false))
		case types.Float64:
			cplx = llvm.Undef(b.ctx.StructType([]llvm.Type{b.ctx.DoubleType(), b.ctx.DoubleType()}, false))
		default:
			return llvm.Value{}, b.makeError(pos, "unsupported type in complex builtin: "+t.String())
		}
		cplx = b.CreateInsertValue(cplx, r, 0, "")
		cplx = b.CreateInsertValue(cplx, i, 1, "")
		return cplx, nil
	case "clear":
		value := argValues[0]
		switch typ := argTypes[0].Underlying().(type) {
		case *types.Slice:
			elementType := b.getLLVMType(typ.Elem())
			elementSize := b.targetData.TypeAllocSize(elementType)
			elementAlign := b.targetData.ABITypeAlignment(elementType)

			// The pointer to the data to be cleared.
			llvmBuf := b.CreateExtractValue(value, 0, "buf")

			// The length (in bytes) to be cleared.
			llvmLen := b.CreateExtractValue(value, 1, "len")
			llvmLen = b.CreateMul(llvmLen, llvm.ConstInt(llvmLen.Type(), elementSize, false), "")

			// Do the clear operation using the LLVM memset builtin.
			// This is also correct for nil slices: in those cases, len will be
			// 0 which means the memset call is a no-op (according to the LLVM
			// LangRef).
			memset := b.getMemsetFunc()
			call := b.createCall(memset.GlobalValueType(), memset, []llvm.Value{
				llvmBuf, // dest
				llvm.ConstInt(b.ctx.Int8Type(), 0, false), // val
				llvmLen, // len
				llvm.ConstInt(b.ctx.Int1Type(), 0, false), // isVolatile
			}, "")
			call.AddCallSiteAttribute(1, b.ctx.CreateEnumAttribute(llvm.AttributeKindID("align"), uint64(elementAlign)))

			return llvm.Value{}, nil
		case *types.Map:
			m := argValues[0]
			b.createMapClear(m)
			return llvm.Value{}, nil
		default:
			return llvm.Value{}, b.makeError(pos, "unsupported type in clear builtin: "+typ.String())
		}
	case "copy":
		dst := argValues[0]
		src := argValues[1]
		dstLen := b.CreateExtractValue(dst, 1, "copy.dstLen")
		srcLen := b.CreateExtractValue(src, 1, "copy.srcLen")
		dstBuf := b.CreateExtractValue(dst, 0, "copy.dstArray")
		srcBuf := b.CreateExtractValue(src, 0, "copy.srcArray")
		elemType := b.getLLVMType(argTypes[0].Underlying().(*types.Slice).Elem())
		elemSize := llvm.ConstInt(b.uintptrType, b.targetData.TypeAllocSize(elemType), false)
		return b.createRuntimeCall("sliceCopy", []llvm.Value{dstBuf, srcBuf, dstLen, srcLen, elemSize}, "copy.n"), nil
	case "delete":
		m := argValues[0]
		key := argValues[1]
		return llvm.Value{}, b.createMapDelete(argTypes[1], m, key, pos)
	case "imag":
		cplx := argValues[0]
		return b.CreateExtractValue(cplx, 1, "imag"), nil
	case "len":
		value := argValues[0]
		var llvmLen llvm.Value
		switch argTypes[0].Underlying().(type) {
		case *types.Basic, *types.Slice:
			// string or slice
			llvmLen = b.CreateExtractValue(value, 1, "len")
		case *types.Chan:
			llvmLen = b.createRuntimeCall("chanLen", []llvm.Value{value}, "len")
		case *types.Map:
			llvmLen = b.createRuntimeCall("hashmapLen", []llvm.Value{value}, "len")
		default:
			return llvm.Value{}, b.makeError(pos, "todo: len: unknown type")
		}
		lenSize := b.targetData.TypeAllocSize(llvmLen.Type())
		intSize := b.targetData.TypeAllocSize(b.intType)
		if lenSize < intSize {
			llvmLen = b.CreateZExt(llvmLen, b.intType, "len.int")
		} else if lenSize > intSize {
			llvmLen = b.CreateTrunc(llvmLen, b.intType, "len.int")
		}
		return llvmLen, nil
	case "min", "max":
		// min and max builtins, added in Go 1.21.
		// We can simply reuse the existing binop comparison code, which has all
		// the edge cases figured out already.
		tok := token.LSS
		if callName == "max" {
			tok = token.GTR
		}
		result := argValues[0]
		typ := argTypes[0]
		for _, arg := range argValues[1:] {
			cmp, err := b.createBinOp(tok, typ, typ, result, arg, pos)
			if err != nil {
				return result, err
			}
			result = b.CreateSelect(cmp, result, arg, "")
		}
		return result, nil
	case "push", "put":
		rtFn := "slicePush"
		if callName == "put" {
			rtFn = "slicePut"
		}
		// then individual element stores via GEP. Elements are passed
		// individually; push(s, e...) with a spread slice is recognized
		// as a bulk copy of e's elements.
		src := argValues[0]
		var elemType llvm.Type
		switch ut := argTypes[0].Underlying().(type) {
		case *types.Slice:
			elemType = b.getLLVMType(ut.Elem())
		case *types.Basic:
			elemType = b.ctx.Int8Type()
		default:
			return llvm.Value{}, b.makeError(pos, "push on non-slice type")
		}
		elemSize := llvm.ConstInt(b.uintptrType, b.targetData.TypeAllocSize(elemType), false)
		numElems := llvm.ConstInt(b.uintptrType, uint64(len(argValues)-1), false)

		var sliceElemGoType types.Type
		switch ut := argTypes[0].Underlying().(type) {
		case *types.Slice:
			sliceElemGoType = ut.Elem()
		case *types.Basic:
			// A string IS a []byte (Moxie unifies them), and the type checker
			// types `[]byte("")` as the basic string. Its element type is the
			// byte, which is what makes a spread into it append semantics; with
			// this left nil the call below took the single-element path, stored
			// the whole 12-byte string header into a ONE-byte allocation, and
			// `push([]byte(""), s...)` handed back len 1 of garbage
			// (bytes.ToLower([]byte("text/plain")) returned "\xef\xbf\xbd",
			// so mime.ParseMediaType rejected every media type).
			if ut.Info()&types.IsString != 0 {
				sliceElemGoType = types.Typ[types.Byte]
			}
		}

		// Spread form: push(s, elems...) where elems is a slice whose
		// element type matches the destination slice's element type.
		// string=[]byte unification: a string arg into a []byte also
		// spreads (append semantics).
		spread := false
		if len(argValues) == 2 {
			if s2, ok := argTypes[1].Underlying().(*types.Slice); ok && sliceElemGoType != nil &&
				types.Identical(s2.Elem(), sliceElemGoType) {
				spread = true
			}
			if b2, ok := argTypes[1].Underlying().(*types.Basic); ok &&
				b2.Info()&types.IsString != 0 && sliceElemGoType != nil {
				if eb, ok := sliceElemGoType.Underlying().(*types.Basic); ok && eb.Kind() == types.Byte {
					spread = true
				}
			}
		}

		srcPtr := b.CreateExtractValue(src, 0, "push.ptr")
		srcLen := b.CreateExtractValue(src, 1, "push.len")
		srcCap := b.CreateExtractValue(src, 2, "push.cap")
		if spread {
			// n = len(elems); slicePush grows/initializes to fit, then
			// memmove the whole element block in.
			elemSlice := argValues[1]
			numElems = b.CreateExtractValue(elemSlice, 1, "push.spread.len")
			result := b.createRuntimeCall(rtFn, []llvm.Value{
				srcPtr, srcLen, srcCap, numElems, elemSize,
			}, "push.hdr")
			newPtr := b.CreateExtractValue(result, 0, "push.newptr")
			newLen := b.CreateExtractValue(result, 1, "push.newlen")
			newCap := b.CreateExtractValue(result, 2, "push.newcap")
			srcElemArr := b.CreateExtractValue(elemSlice, 0, "push.spread.ptr")
			if b.targetData.TypeAllocSize(b.getLLVMType(argTypes[0])) > 0 {
				dst := b.CreateInBoundsGEP(elemType, newPtr, []llvm.Value{srcLen}, "push.spread.dst")
				b.createRuntimeCall("memmove", []llvm.Value{dst, srcElemArr, b.CreateMul(numElems, elemSize, "push.bytes")}, "")
			}
			newSlice := llvm.Undef(src.Type())
			newSlice = b.CreateInsertValue(newSlice, newPtr, 0, "")
			newSlice = b.CreateInsertValue(newSlice, newLen, 1, "")
			newSlice = b.CreateInsertValue(newSlice, newCap, 2, "")
			return newSlice, nil
		}
		// slicePush: nil-init + bounds check. Returns {ptr, newLen, cap}.
		result := b.createRuntimeCall(rtFn, []llvm.Value{
			srcPtr, srcLen, srcCap, numElems, elemSize,
		}, "push.hdr")
		newPtr := b.CreateExtractValue(result, 0, "push.newptr")
		newLen := b.CreateExtractValue(result, 1, "push.newlen")
		newCap := b.CreateExtractValue(result, 2, "push.newcap")
		// Store each element at ptr[oldLen + i].
		// If the slice element is an interface and the value is a concrete
		// type, emit MakeInterface to create the proper {typecode, data} pair.
		for i := 1; i < len(argValues); i++ {
			val := argValues[i]
			if sliceElemGoType != nil && types.IsInterface(sliceElemGoType) && !types.IsInterface(argTypes[i]) {
				val = b.createMakeInterface(val, argTypes[i], pos)
			}
			idx := b.CreateAdd(srcLen, llvm.ConstInt(srcLen.Type(), uint64(i-1), false), "")
			ep := b.CreateGEP(elemType, newPtr, []llvm.Value{idx}, "push.ep")
			b.CreateStore(val, ep)
		}
		newSlice := llvm.Undef(src.Type())
		newSlice = b.CreateInsertValue(newSlice, newPtr, 0, "")
		newSlice = b.CreateInsertValue(newSlice, newLen, 1, "")
		newSlice = b.CreateInsertValue(newSlice, newCap, 2, "")
		return newSlice, nil
	case "pop":
		// pop(s) - return last element. Panics if len == 0.
		// The store-back of the modified slice (len-1) is handled by
		// the SSA builder's ExprStmt desugaring using resize.
		src := argValues[0]
		srcPtr := b.CreateExtractValue(src, 0, "pop.ptr")
		srcLen := b.CreateExtractValue(src, 1, "pop.len")
		srcCap := b.CreateExtractValue(src, 2, "pop.cap")
		// External storage (a //:linkdata binding) has a fixed length: its
		// capacity is the all-ones sentinel, so cap() reads as -1 and a pop
		// must not shorten it.
		ext := b.CreateICmp(llvm.IntEQ, srcCap, llvm.ConstInt(srcCap.Type(), ^uint64(0), false), "pop.external")
		b.createRuntimeAssert(ext, "pop", "sliceFixedPanic")
		zero := llvm.ConstInt(srcLen.Type(), 0, false)
		empty := b.CreateICmp(llvm.IntEQ, srcLen, zero, "pop.empty")
		b.createRuntimeAssert(empty, "pop", "slicePanic")
		one := llvm.ConstInt(srcLen.Type(), 1, false)
		lastIdx := b.CreateSub(srcLen, one, "pop.lastidx")
		var elemType llvm.Type
		switch ut := argTypes[0].Underlying().(type) {
		case *types.Slice:
			elemType = b.getLLVMType(ut.Elem())
		case *types.Basic:
			elemType = b.ctx.Int8Type()
		default:
			return llvm.Value{}, b.makeError(pos, "pop on non-slice type")
		}
		ep := b.CreateGEP(elemType, srcPtr, []llvm.Value{lastIdx}, "pop.ep")
		elem := b.CreateLoad(elemType, ep, "pop.elem")
		return elem, nil
	case "resize":
		// resize(s, n) - set len to n. Panics if n > cap or n < 0.
		src := argValues[0]
		srcCap := b.CreateExtractValue(src, 2, "resize.cap")
		ext := b.CreateICmp(llvm.IntEQ, srcCap, llvm.ConstInt(srcCap.Type(), ^uint64(0), false), "resize.external")
		b.createRuntimeAssert(ext, "resize", "sliceFixedPanic")
		newLen := argValues[1]
		// The slice length/cap fields are uintptr-width; widen the int32
		// resize argument before comparing and inserting.
		if newLen.Type().IntTypeWidth() < srcCap.Type().IntTypeWidth() {
			newLen = b.CreateZExt(newLen, srcCap.Type(), "resize.widen")
		} else if newLen.Type().IntTypeWidth() > srcCap.Type().IntTypeWidth() {
			// A 64-bit length on a 32-bit target has to be narrowed, and a
			// narrowing is a trunc: the widen-only version emitted an i64 into
			// an i32 field, which LLVM rejects outright.
			newLen = b.CreateTrunc(newLen, srcCap.Type(), "resize.narrow")
		}
		// Bounds check: newLen <= cap (unsigned comparison catches n < 0).
		overflow := b.CreateICmp(llvm.IntUGT, newLen, srcCap, "resize.overflow")
		b.createRuntimeAssert(overflow, "resize", "slicePanic")
		result := b.CreateInsertValue(src, newLen, 1, "resize.result")
		return result, nil
	case "panic":
		// This is rare, but happens in "defer panic()", where the operand is
		// boxed into the empty interface (see the ssa.Panic case).
		if len(argTypes) == 1 && types.IsInterface(argTypes[0]) && len(argValues) == 1 {
			tc := b.CreateExtractValue(argValues[0], 0, "panic.typecode")
			v := b.CreateExtractValue(argValues[0], 1, "panic.value")
			b.createRuntimeInvoke("_panicIface", []llvm.Value{tc, v}, "")
			return llvm.Value{}, nil
		}
		b.createRuntimeInvoke("_panic", argValues, "")
		return llvm.Value{}, nil
	case "print", "println":
		b.createRuntimeCall("printlock", nil, "")
		for i, value := range argValues {
			if i >= 1 && callName == "println" {
				b.createRuntimeCall("printspace", nil, "")
			}
			typ := argTypes[i].Underlying()
			switch typ := typ.(type) {
			case *types.Basic:
				switch typ.Kind() {
				case types.String, types.UntypedString:
					b.createRuntimeCall("printstring", []llvm.Value{value}, "")
				case types.Uintptr:
					b.createRuntimeCall("printptr", []llvm.Value{value}, "")
				case types.UnsafePointer:
					ptrValue := b.CreatePtrToInt(value, b.uintptrType, "")
					b.createRuntimeCall("printptr", []llvm.Value{ptrValue}, "")
				default:
					// runtime.print{int,uint}{8,16,32,64}
					if typ.Info()&types.IsInteger != 0 {
						name := "print"
						if typ.Info()&types.IsUnsigned != 0 {
							name += "uint"
						} else {
							name += "int"
						}
						name += strconv.FormatUint(b.targetData.TypeAllocSize(value.Type())*8, 10)
						b.createRuntimeCall(name, []llvm.Value{value}, "")
					} else if typ.Kind() == types.Bool {
						b.createRuntimeCall("printbool", []llvm.Value{value}, "")
					} else if typ.Kind() == types.Float32 {
						b.createRuntimeCall("printfloat32", []llvm.Value{value}, "")
					} else if typ.Kind() == types.Float64 {
						b.createRuntimeCall("printfloat64", []llvm.Value{value}, "")
					} else if typ.Kind() == types.Complex64 {
						b.createRuntimeCall("printcomplex64", []llvm.Value{value}, "")
					} else if typ.Kind() == types.Complex128 {
						b.createRuntimeCall("printcomplex128", []llvm.Value{value}, "")
					} else {
						return llvm.Value{}, b.makeError(pos, "unknown basic arg type: "+typ.String())
					}
				}
			case *types.Interface:
				b.createRuntimeCall("printitf", []llvm.Value{value}, "")
			case *types.Map:
				b.createRuntimeCall("printmap", []llvm.Value{value}, "")
			case *types.Pointer:
				ptrValue := b.CreatePtrToInt(value, b.uintptrType, "")
				b.createRuntimeCall("printptr", []llvm.Value{ptrValue}, "")
			case *types.Slice:
				// []byte prints as text; other slices print the header.
				if basic, ok := typ.Elem().(*types.Basic); ok && basic.Kind() == types.Byte {
					b.createRuntimeCall("printbytes", []llvm.Value{value}, "")
				} else {
					bufptr := b.CreateExtractValue(value, 0, "")
					buflen := b.CreateExtractValue(value, 1, "")
					bufcap := b.CreateExtractValue(value, 2, "")
					ptrValue := b.CreatePtrToInt(bufptr, b.uintptrType, "")
					b.createRuntimeCall("printslice", []llvm.Value{ptrValue, buflen, bufcap}, "")
				}
			default:
				return llvm.Value{}, b.makeError(pos, "unknown arg type: "+typ.String())
			}
		}
		if callName == "println" {
			b.createRuntimeCall("printnl", nil, "")
		}
		b.createRuntimeCall("printunlock", nil, "")
		return llvm.Value{}, nil // print() or println() returns void
	case "real":
		cplx := argValues[0]
		return b.CreateExtractValue(cplx, 0, "real"), nil
	case "recover":
		// recover() is REMOVED from Moxie: a panic is fatal, no way back.
		// Bilateral with stage4's BuiltinRecover case, which reports the same
		// message. The defer frames and landing pads stay (ordinary deferred
		// calls need them) but nothing jumps back into them any more.
		b.addError(pos, "recover() is not available in Moxie: a panic is fatal")
		return llvm.Value{}, nil
	case "ssa:wrapnilchk":
		// TODO: do an actual nil check?
		return argValues[0], nil

	// Builtins from the unsafe package.
	case "Add": // unsafe.Add
		// This is basically just a GEP operation.
		// Note: the pointer is always of type *i8.
		ptr := argValues[0]
		len := argValues[1]
		return b.CreateGEP(b.ctx.Int8Type(), ptr, []llvm.Value{len}, ""), nil
	case "Alignof": // unsafe.Alignof
		align := b.targetData.ABITypeAlignment(argValues[0].Type())
		return llvm.ConstInt(b.uintptrType, uint64(align), false), nil
	case "Offsetof": // unsafe.Offsetof
		// This builtin is a bit harder to implement and may need a bit of
		// refactoring to work (it may be easier to implement if we have access
		// to the underlying Go SSA instruction). It is also rarely used: it
		// only applies in generic code and unsafe.Offsetof isn't very commonly
		// used anyway.
		// In other words, postpone it to some other day.
		return llvm.Value{}, b.makeError(pos, "todo: unsafe.Offsetof")
	case "Sizeof": // unsafe.Sizeof
		size := b.targetData.TypeAllocSize(argValues[0].Type())
		return llvm.ConstInt(b.uintptrType, size, false), nil
	case "TypeOf": // unsafe.TypeOf - descriptor pointer for the arg's static type
		return b.getTypeCode(argTypes[0]), nil
	case "Slice", "String": // unsafe.Slice, unsafe.String
		// This creates a slice or string from a pointer and a length.
		// Note that the exception mentioned in the documentation (if the
		// pointer and length are nil, the slice is also nil) is trivially
		// already the case.
		ptr := argValues[0]
		len := argValues[1]
		var elementType llvm.Type
		if callName == "Slice" {
			elementType = b.getLLVMType(argTypes[0].Underlying().(*types.Pointer).Elem())
		} else {
			elementType = b.ctx.Int8Type()
		}
		b.createUnsafeSliceStringCheck("unsafe."+callName, ptr, len, elementType, argTypes[1].Underlying().(*types.Basic))
		if len.Type().IntTypeWidth() < b.uintptrType.IntTypeWidth() {
			// Too small, zero-extend len.
			len = b.CreateZExt(len, b.uintptrType, "")
		} else if len.Type().IntTypeWidth() > b.uintptrType.IntTypeWidth() {
			// Too big, truncate len.
			len = b.CreateTrunc(len, b.uintptrType, "")
		}
		if callName == "Slice" {
			// Moxie: detect []byte to use named _string type.
			var sliceType llvm.Type
			if elementType == b.ctx.Int8Type() {
				sliceType = b.getLLVMRuntimeType("_string")
			} else {
				sliceType = b.ctx.StructType([]llvm.Type{
					ptr.Type(),
					b.uintptrType,
					b.uintptrType,
				}, false)
			}
			slice := llvm.Undef(sliceType)
			slice = b.CreateInsertValue(slice, ptr, 0, "")
			slice = b.CreateInsertValue(slice, len, 1, "")
			slice = b.CreateInsertValue(slice, len, 2, "")
			return slice, nil
		} else {
			str := llvm.Undef(b.getLLVMRuntimeType("_string"))
			str = b.CreateInsertValue(str, argValues[0], 0, "")
			str = b.CreateInsertValue(str, len, 1, "")
			str = b.CreateInsertValue(str, len, 2, "") // cap = len for strings
			return str, nil
		}
	case "SliceData", "StringData": // unsafe.SliceData, unsafe.StringData
		return b.CreateExtractValue(argValues[0], 0, "slice.data"), nil
	default:
		return llvm.Value{}, b.makeError(pos, "todo: builtin: "+callName)
	}
}

// createFunctionCall lowers a Go SSA call instruction (to a simple function,
// closure, function pointer, builtin, method, etc.) to LLVM IR, usually a call
// instruction.
//
// This is also where compiler intrinsics are implemented.
func (b *builder) createFunctionCall(instr *ssa.CallCommon, callInstr *ssa.Call) (llvm.Value, error) {
	// See if this is an intrinsic function that is handled specially.
	if fn := instr.StaticCallee(); fn != nil {
		// Direct function call, either to a named or anonymous (directly
		// applied) function call. If it is anonymous, it may be a closure.
		name := fn.RelString(nil)
		switch {
		case name == "device.Asm" || name == "device/arm.Asm" || name == "device/arm64.Asm" || name == "device/avr.Asm" || name == "device/riscv.Asm":
			return b.createInlineAsm(instr.Args)
		case name == "device.AsmFull" || name == "device/arm.AsmFull" || name == "device/arm64.AsmFull" || name == "device/avr.AsmFull" || name == "device/riscv.AsmFull":
			return b.createInlineAsmFull(instr)
		case strings.HasPrefix(name, "device/arm.SVCall"):
			return b.emitSVCall(instr.Args, getPos(instr))
		case strings.HasPrefix(name, "device/arm64.SVCall"):
			return b.emitSV64Call(instr.Args, getPos(instr))
		case strings.HasPrefix(name, "(device/riscv.CSR)."):
			return b.emitCSROperation(instr)
		case strings.HasPrefix(name, "syscall.Syscall") || strings.HasPrefix(name, "syscall.RawSyscall") || strings.HasPrefix(name, "golang.org/x/sys/unix.Syscall") || strings.HasPrefix(name, "golang.org/x/sys/unix.RawSyscall"):
			if b.GOOS != "darwin" {
				return b.createSyscall(instr)
			}
		case strings.HasPrefix(name, "syscall.rawSyscallNoError") || strings.HasPrefix(name, "golang.org/x/sys/unix.RawSyscallNoError"):
			return b.createRawSyscallNoError(instr)
		case name == "runtime.supportsRecover":
			supportsRecover := uint64(0)
			if b.supportsRecover() {
				supportsRecover = 1
			}
			return llvm.ConstInt(b.ctx.Int1Type(), supportsRecover, false), nil
		case name == "runtime.panicStrategy":
			panicStrategy := map[string]uint64{
				"print": moxie.PanicStrategyPrint,
				"trap":  moxie.PanicStrategyTrap,
			}[b.Config.PanicStrategy]
			return llvm.ConstInt(b.ctx.Int8Type(), panicStrategy, false), nil
		case name == "runtime/interrupt.New":
			return b.createInterruptGlobal(instr)
		case name == "runtime.exportedFuncPtr":
			_, ptr := b.getFunction(instr.Args[0].(*ssa.Function))
			return b.CreatePtrToInt(ptr, b.uintptrType, ""), nil
		case name == "(*runtime/interrupt.Checkpoint).Save":
			return b.createInterruptCheckpoint(instr.Args[0]), nil
		case name == "internal/abi.FuncPCABI0":
			retval := b.createDarwinFuncPCABI0Call(instr)
			if !retval.IsNil() {
				return retval, nil
			}
		case strings.HasPrefix(fn.Name(), "__moxie_concat_n"):
			return b.createMoxieConcatN(instr), nil
		case strings.HasPrefix(fn.Name(), "__moxie_concat_move"):
			return b.createMoxieConcatMove(instr), nil
		case strings.HasPrefix(fn.Name(), "__moxie_concat"):
			return b.createMoxieConcat(instr, callInstr), nil
		case strings.HasPrefix(fn.Name(), "__moxie_eq"):
			return b.createMoxieEq(instr), nil
		case strings.HasPrefix(fn.Name(), "__moxie_lt"):
			return b.createMoxieLt(instr), nil
		case strings.HasPrefix(fn.Name(), "__moxie_secalloc"):
			return b.createMoxieSecalloc(instr), nil
		}
	}

	// Dispatch builtins that need SSA-level analysis before generic arg lowering.
	if call, ok := instr.Value.(*ssa.Builtin); ok {
		switch call.Name() {
		case "spawn":
			return b.createSpawn(instr)
		case "__edgealloc":
			return b.createEdgeAlloc(callInstr)
		case "__shutdown":
			// The termination channel is the runtime's, created in the root
			// arena at startup; the word only names it.
			return b.createRuntimeCall("ShutdownChan", nil, "shutdown"), nil
		case "Sizeof", "Alignof":
			// unsafe.Sizeof/Alignof inspect the static type of the operand;
			// the operand is not evaluated (Go spec). Building params first
			// would emit dead IR (e.g. an alloc for a composite literal) that
			// can survive whole-program optimization and recurse through the
			// arena allocation recorder.
			if len(instr.Args) == 1 {
				llvmType := b.getLLVMType(instr.Args[0].Type())
				if call.Name() == "Sizeof" {
					return llvm.ConstInt(b.uintptrType, b.targetData.TypeAllocSize(llvmType), false), nil
				}
				return llvm.ConstInt(b.uintptrType, uint64(b.targetData.ABITypeAlignment(llvmType)), false), nil
			}
		}
	}

	var params []llvm.Value
	for _, param := range instr.Args {
		params = append(params, b.getValue(param, getPos(instr)))
	}

	// Try to call the function directly for trivially static calls.
	var callee, context llvm.Value
	var calleeType llvm.Type
	exported := false
	if fn := instr.StaticCallee(); fn != nil {
		calleeType, callee = b.getFunction(fn)
		info := b.getFunctionInfo(fn)
		if callee.IsNil() {
			return llvm.Value{}, b.makeError(instr.Pos(), "undefined function: "+info.linkName)
		}
		switch value := instr.Value.(type) {
		case *ssa.Function:
			// Regular function call. No context is necessary.
			context = llvm.Undef(b.dataPtrType)
			if info.variadic && len(fn.Params) == 0 {
				// This matches Clang, see: https://godbolt.org/z/Gqv49xKMq
				// Eventually we might be able to eliminate this special case
				// entirely. For details, see:
				// https://discourse.llvm.org/t/rfc-enabling-wstrict-prototypes-by-default-in-c/60521
				calleeType = llvm.FunctionType(callee.GlobalValueType().ReturnType(), nil, false)
			}
		case *ssa.MakeClosure:
			// A call on a func value, but the callee is trivial to find. For
			// example: immediately applied functions.
			funcValue := b.getValue(value, getPos(value))
			context = b.extractFuncContext(funcValue)
		default:
			panic("StaticCallee returned an unexpected value")
		}
		exported = info.exported || strings.HasPrefix(info.linkName, "llvm.")
	} else if call, ok := instr.Value.(*ssa.Builtin); ok {
		// Builtin function (append, close, delete, etc.).)
		var argTypes []types.Type
		for _, arg := range instr.Args {
			argTypes = append(argTypes, arg.Type())
		}
		return b.createBuiltin(argTypes, params, call.Name(), instr.Pos())
	} else if instr.IsInvoke() {
		// Interface method call (aka invoke call).
		itf := b.getValue(instr.Value, getPos(instr)) // interface value (runtime._interface)
		typecode := b.CreateExtractValue(itf, 0, "invoke.func.typecode")
		value := b.CreateExtractValue(itf, 1, "invoke.func.value") // receiver
		// Prefix the params with receiver value and suffix with typecode.
		params = append([]llvm.Value{value}, params...)
		params = append(params, typecode)
		callee = b.getInvokeFunction(instr)
		calleeType = callee.GlobalValueType()
		context = llvm.Undef(b.dataPtrType)
	} else {
		// Function pointer.
		value := b.getValue(instr.Value, getPos(instr))
		// This is a func value, which cannot be called directly. We have to
		// extract the function pointer and context first from the func value.
		callee, context = b.decodeFuncValue(value)
		calleeType = b.getLLVMFunctionType(instr.Value.Type().Underlying().(*types.Signature))
		b.createNilCheck(instr.Value, callee, "fpcall")
	}

	if !exported {
		// This function takes a context parameter.
		// Add it to the end of the parameter list.
		params = append(params, context)
	}

	return b.createInvoke(calleeType, callee, params, ""), nil
}

// getValue returns the LLVM value of a constant, function value, global, or
// already processed SSA expression.
func (b *builder) getValue(expr ssa.Value, pos token.Pos) llvm.Value {
	switch expr := expr.(type) {
	case *ssa.Const:
		if pos == token.NoPos {
			file := b.program.Fset.File(b.fn.Pos())
			if file != nil {
				pos = file.Pos(0)
			}
		}
		return b.createConst(expr, pos)
	case *ssa.Function:
		if b.getFunctionInfo(expr).exported {
			b.addError(expr.Pos(), "cannot use an exported function as value: "+expr.String())
			return llvm.Undef(b.getLLVMType(expr.Type()))
		}
		_, fn := b.getFunction(expr)
		return b.createFuncValue(fn, llvm.ConstPointerNull(b.dataPtrType), expr.Signature)
	case *ssa.Global:
		value := b.getGlobal(expr)
		if value.IsNil() {
			b.addError(expr.Pos(), "global not found: "+expr.RelString(nil))
			return llvm.Undef(b.getLLVMType(expr.Type()))
		}
		return value
	default:
		// other (local) SSA value
		if value, ok := b.locals[expr]; ok {
			return value
		} else {
			// indicates a compiler bug
			panic("SSA value not previously found in function: " + expr.String())
		}
	}
}

// maxSliceSize determines the maximum size a slice of the given element type
// can be.
func (c *compilerContext) maxSliceSize(elementType llvm.Type) uint64 {
	// Calculate ^uintptr(0), which is the max value that fits in uintptr.
	maxPointerValue := llvm.ConstNot(llvm.ConstInt(c.uintptrType, 0, false)).ZExtValue()
	// Calculate (^uint(0))/2, which is the max value that fits in an int.
	maxIntegerValue := llvm.ConstNot(llvm.ConstInt(c.intType, 0, false)).ZExtValue() / 2

	// Determine the maximum allowed size for a slice. The biggest possible
	// pointer (starting from 0) would be maxPointerValue*sizeof(elementType) so
	// divide by the element type to get the real maximum size.
	elementSize := c.targetData.TypeAllocSize(elementType)
	if elementSize == 0 {
		elementSize = 1
	}
	maxSize := maxPointerValue / elementSize

	// len(slice) is an int. Make sure the length remains small enough to fit in
	// an int.
	if maxSize > maxIntegerValue {
		maxSize = maxIntegerValue
	}

	return maxSize
}

// createExpr translates a Go SSA expression to LLVM IR. This can be zero, one,
// or multiple LLVM IR instructions and/or runtime calls.
func (b *builder) createExpr(expr ssa.Value) (llvm.Value, error) {
	if _, ok := b.locals[expr]; ok {
		// sanity check
		panic("instruction has already been created: " + expr.String())
	}

	switch expr := expr.(type) {
	case *ssa.Alloc:
		typ := b.getLLVMType(expr.Type().Underlying().(*types.Pointer).Elem())
		size := b.targetData.TypeAllocSize(typ)
		// Move all "large" allocations to the heap.
		if expr.Heap || size > b.MaxStackAlloc {
			// Calculate ^uintptr(0)
			maxSize := llvm.ConstNot(llvm.ConstInt(b.uintptrType, 0, false)).ZExtValue()
			if size > maxSize {
				// Size would be truncated if truncated to uintptr.
				return llvm.Value{}, b.makeError(expr.Pos(), fmt.Sprintf("value is too big (%v bytes)", size))
			}
			sizeValue := llvm.ConstInt(b.uintptrType, size, false)
			// Two descriptors, two consumers. The layout is what the compile-time
			// interpreter uses to type its shadow copy; the runtime never reads it.
			// The type descriptor is recorded with the block so a sovereign
			// compaction can walk its interior - stage4 passes the same one
			// (allocBlockTypeDesc), and passing the layout here instead left
			// legacy-built groups with a descriptor the walker could not read.
			elemType := expr.Type().Underlying().(*types.Pointer).Elem()
			layoutValue := b.createObjectLayout(typ, expr.Pos())
			typeCodeValue := b.getTypeCode(elemType)
			buf := b.createRuntimeCall("alloc", []llvm.Value{sizeValue, layoutValue, typeCodeValue}, expr.Comment)
			align := b.targetData.ABITypeAlignment(typ)
			buf.AddCallSiteAttribute(0, b.ctx.CreateEnumAttribute(llvm.AttributeKindID("align"), uint64(align)))
			if b.PrintAllocs != nil {
				b.emitLogAlloc(expr.Pos(), sizeValue)
			}

			return buf, nil
		} else {
			buf := llvmutil.CreateEntryBlockAlloca(b.Builder, typ, expr.Comment)
			if b.targetData.TypeAllocSize(typ) != 0 {
				b.CreateStore(llvm.ConstNull(typ), buf)
			}
			return buf, nil
		}
	case *ssa.BinOp:
		x := b.getValue(expr.X, getPos(expr))
		y := b.getValue(expr.Y, getPos(expr))
		xt := expr.X.Type()
		// A shift whose left operand is an untyped constant takes the shift's
		// own type: Go converts the constant to the type it would have if the
		// shift expression were replaced by the left operand alone, which is
		// the expression's context type. `var i byte = 0xff >> n` is a uint8
		// shift and must use lshr; reading the operand's untyped type made it
		// a signed shift (stage4 measured: ashr i8 255 = -1, which reached
		// PSS's mask and broke every signature).
		if (expr.Op == token.SHL || expr.Op == token.SHR) && isUntypedType(xt) {
			xt = expr.Type()
		}
		return b.createBinOp(expr.Op, xt, expr.Y.Type(), x, y, expr.Pos())
	case *ssa.Call:
		return b.createFunctionCall(expr.Common(), expr)
	case *ssa.ChangeInterface:
		// Do not change between interface types: always use the underlying
		// (concrete) type in the type number of the interface. Every method
		// call on an interface will do a lookup which method to call.
		// This is different from how the official Go compiler works, because of
		// heap allocation and because it's easier to implement, see:
		// https://research.swtch.com/interfaces
		return b.getValue(expr.X, getPos(expr)), nil
	case *ssa.ChangeType:
		// This instruction changes the type, but the underlying value remains
		// the same. This is often a no-op, but sometimes we have to change the
		// LLVM type as well.
		x := b.getValue(expr.X, getPos(expr))
		llvmType := b.getLLVMType(expr.Type())
		if x.Type() == llvmType {
			// Different Go type but same LLVM type (for example, named int).
			// This is the common case.
			return x, nil
		}
		// Figure out what kind of type we need to cast.
		switch llvmType.TypeKind() {
		case llvm.StructTypeKind:
			// Unfortunately, we can't just bitcast structs. We have to
			// actually create a new struct of the correct type and insert the
			// values from the previous struct in there.
			value := llvm.Undef(llvmType)
			for i := 0; i < llvmType.StructElementTypesCount(); i++ {
				field := b.CreateExtractValue(x, i, "changetype.field")
				value = b.CreateInsertValue(value, field, i, "changetype.struct")
			}
			return value, nil
		default:
			return llvm.Value{}, errors.New("todo: unknown ChangeType type: " + expr.X.Type().String())
		}
	case *ssa.Const:
		panic("const is not an expression")
	case *ssa.Convert:
		x := b.getValue(expr.X, getPos(expr))
		return b.createConvert(expr.X.Type(), expr.Type(), x, expr.Pos())
	case *ssa.Extract:
		if _, ok := expr.Tuple.(*ssa.Select); ok {
			return b.getChanSelectResult(expr), nil
		}
		value := b.getValue(expr.Tuple, getPos(expr))
		return b.CreateExtractValue(value, expr.Index, ""), nil
	case *ssa.Field:
		value := b.getValue(expr.X, getPos(expr))
		result := b.CreateExtractValue(value, expr.Field, "")
		return result, nil
	case *ssa.FieldAddr:
		val := b.getValue(expr.X, getPos(expr))
		// Check for nil pointer before calculating the address, from the spec:
		// > For an operand x of type T, the address operation &x generates a
		// > pointer of type *T to x. [...] If the evaluation of x would cause a
		// > run-time panic, then the evaluation of &x does too.
		b.createNilCheck(expr.X, val, "gep")
		// Do a GEP on the pointer to get the field address.
		indices := []llvm.Value{
			llvm.ConstInt(b.ctx.Int32Type(), 0, false),
			llvm.ConstInt(b.ctx.Int32Type(), uint64(expr.Field), false),
		}
		elementType := b.getLLVMType(expr.X.Type().Underlying().(*types.Pointer).Elem())
		return b.CreateInBoundsGEP(elementType, val, indices, ""), nil
	case *ssa.Function:
		panic("function is not an expression")
	case *ssa.Global:
		panic("global is not an expression")
	case *ssa.Index:
		collection := b.getValue(expr.X, getPos(expr))
		index := b.getValue(expr.Index, getPos(expr))

		switch xType := expr.X.Type().Underlying().(type) {
		case *types.Basic: // extract byte from string
			// Value type must be a string, which is a basic type.
			if xType.Info()&types.IsString == 0 {
				panic("lookup on non-string?")
			}

			// Sometimes, the index can be e.g. an uint8 or int8, and we have to
			// correctly extend that type for two reasons:
			//  1. The lookup bounds check expects an index of at least uintptr
			//     size.
			//  2. getelementptr has signed operands, and therefore s[uint8(x)]
			//     can be lowered as s[int8(x)]. That would be a bug.
			index = b.extendInteger(index, expr.Index.Type(), b.uintptrType)

			// Bounds check.
			length := b.CreateExtractValue(collection, 1, "len")
			b.createLookupBoundsCheck(length, index)

			// Lookup byte
			buf := b.CreateExtractValue(collection, 0, "")
			bufElemType := b.ctx.Int8Type()
			bufPtr := b.CreateInBoundsGEP(bufElemType, buf, []llvm.Value{index}, "")
			return b.CreateLoad(bufElemType, bufPtr, ""), nil
		case *types.Slice: // Moxie: []byte index (string=[]byte unification)
			if basic, ok := xType.Elem().(*types.Basic); ok && basic.Kind() == types.Byte {
				index = b.extendInteger(index, expr.Index.Type(), b.uintptrType)
				length := b.CreateExtractValue(collection, 1, "len")
				b.createLookupBoundsCheck(length, index)
				buf := b.CreateExtractValue(collection, 0, "")
				bufElemType := b.ctx.Int8Type()
				bufPtr := b.CreateInBoundsGEP(bufElemType, buf, []llvm.Value{index}, "")
				return b.CreateLoad(bufElemType, bufPtr, ""), nil
			}
			panic("unexpected slice type in *ssa.Index")
		case *types.Array: // extract element from array
			// Extend index to at least uintptr size, because getelementptr
			// assumes index is a signed integer.
			index = b.extendInteger(index, expr.Index.Type(), b.uintptrType)

			// Moxie has no arrays: an array type is only a Go slice
			// bypass, so there is no index check to make here.

			// Can't load directly from array (as index is non-constant), so
			// have to do it using an alloca+gep+load.
			arrayType := collection.Type()
			alloca, allocaSize := b.createTemporaryAlloca(arrayType, "index.alloca")
			b.CreateStore(collection, alloca)
			zero := llvm.ConstInt(b.ctx.Int32Type(), 0, false)
			ptr := b.CreateInBoundsGEP(arrayType, alloca, []llvm.Value{zero, index}, "index.gep")
			result := b.CreateLoad(arrayType.ElementType(), ptr, "index.load")
			b.emitLifetimeEnd(alloca, allocaSize)
			return result, nil
		default:
			panic("unknown *ssa.Index type")
		}
	case *ssa.IndexAddr:
		val := b.getValue(expr.X, getPos(expr))
		index := b.getValue(expr.Index, getPos(expr))

		// Get buffer pointer and length
		var bufptr, buflen llvm.Value
		var bufType llvm.Type
		switch ptrTyp := expr.X.Type().Underlying().(type) {
		case *types.Pointer:
			typ := ptrTyp.Elem().Underlying()
			switch typ := typ.(type) {
			case *types.Array:
				bufptr = val
				buflen = llvm.ConstInt(b.uintptrType, uint64(typ.Len()), false)
				bufType = b.getLLVMType(typ)
				// Check for nil pointer before calculating the address, from
				// the spec:
				// > For an operand x of type T, the address operation &x
				// > generates a pointer of type *T to x. [...] If the
				// > evaluation of x would cause a run-time panic, then the
				// > evaluation of &x does too.
				b.createNilCheck(expr.X, bufptr, "gep")
			default:
				return llvm.Value{}, b.makeError(expr.Pos(), "todo: indexaddr: "+typ.String())
			}
		case *types.Slice:
			bufptr = b.CreateExtractValue(val, 0, "indexaddr.ptr")
			buflen = b.CreateExtractValue(val, 1, "indexaddr.len")
			bufType = b.getLLVMType(ptrTyp.Elem())
		case *types.Basic: // Moxie: string=[]byte, addressable indexing
			bufptr = b.CreateExtractValue(val, 0, "indexaddr.ptr")
			buflen = b.CreateExtractValue(val, 1, "indexaddr.len")
			bufType = b.ctx.Int8Type()
		default:
			return llvm.Value{}, b.makeError(expr.Pos(), "todo: indexaddr: "+ptrTyp.String())
		}

		// Make sure index is at least the size of uintptr because getelementptr
		// assumes index is a signed integer.
		index = b.extendInteger(index, expr.Index.Type(), b.uintptrType)

		// Bounds check. Only an element load or store is checked: forming an
		// address (unsafe.Pointer(&s[i]), passing &s[i] on) is pointer
		// arithmetic, and the runtime's buffer cursors sit one past the end
		// of a full buffer by design. An out-of-bounds *store* used to write
		// into spare capacity and leave len unchanged, so the value silently
		// vanished at the next push.
		if addressIsElementAccess(expr) {
			b.createLookupBoundsCheck(buflen, index)
		}

		switch expr.X.Type().Underlying().(type) {
		case *types.Pointer:
			indices := []llvm.Value{
				llvm.ConstInt(b.ctx.Int32Type(), 0, false),
				index,
			}
			return b.CreateInBoundsGEP(bufType, bufptr, indices, ""), nil
		case *types.Slice:
			return b.CreateInBoundsGEP(bufType, bufptr, []llvm.Value{index}, ""), nil
		case *types.Basic: // Moxie: string=[]byte, addressable
			return b.CreateInBoundsGEP(bufType, bufptr, []llvm.Value{index}, ""), nil
		default:
			panic("unreachable")
		}
	case *ssa.Lookup: // map lookup
		value := b.getValue(expr.X, getPos(expr))
		index := b.getValue(expr.Index, getPos(expr))
		valueType := expr.Type()
		if expr.CommaOk {
			valueType = valueType.(*types.Tuple).At(0).Type()
		}
		return b.createMapLookup(expr.X.Type().Underlying().(*types.Map).Key(), valueType, value, index, expr.CommaOk, expr.Pos())
	case *ssa.MakeChan:
		return b.createMakeChan(expr), nil
	case *ssa.MakeClosure:
		return b.parseMakeClosure(expr)
	case *ssa.MakeInterface:
		val := b.getValue(expr.X, getPos(expr))
		return b.createMakeInterface(val, expr.X.Type(), expr.Pos()), nil
	case *ssa.MakeMap:
		return b.createMakeMap(expr)
	case *ssa.MakeSlice:
		sliceLen := b.getValue(expr.Len, getPos(expr))
		sliceCap := b.getValue(expr.Cap, getPos(expr))
		sliceType := expr.Type().Underlying().(*types.Slice)
		llvmElemType := b.getLLVMType(sliceType.Elem())
		elemSize := b.targetData.TypeAllocSize(llvmElemType)
		elemAlign := b.targetData.ABITypeAlignment(llvmElemType)
		elemSizeValue := llvm.ConstInt(b.uintptrType, elemSize, false)

		maxSize := b.maxSliceSize(llvmElemType)
		if elemSize > maxSize {
			// This seems to be checked by the typechecker already, but let's
			// check it again just to be sure.
			return llvm.Value{}, b.makeError(expr.Pos(), fmt.Sprintf("slice element type is too big (%v bytes)", elemSize))
		}

		// Bounds checking.
		lenType := expr.Len.Type().Underlying().(*types.Basic)
		capType := expr.Cap.Type().Underlying().(*types.Basic)
		maxSizeValue := llvm.ConstInt(b.uintptrType, maxSize, false)
		b.createSliceBoundsCheck(maxSizeValue, sliceLen, sliceCap, sliceCap, lenType, capType, capType)

		// Allocate the backing array.
		sliceCapCast, err := b.createConvert(expr.Cap.Type(), types.Typ[types.Uintptr], sliceCap, expr.Pos())
		if err != nil {
			return llvm.Value{}, err
		}
		sliceSize := b.CreateBinOp(llvm.Mul, elemSizeValue, sliceCapCast, "makeslice.cap")
		layoutValue := b.createObjectLayout(llvmElemType, expr.Pos())
		slicePtr := b.createRuntimeCall("alloc", []llvm.Value{sliceSize, layoutValue, llvm.ConstNull(b.dataPtrType)}, "makeslice.buf")
		slicePtr.AddCallSiteAttribute(0, b.ctx.CreateEnumAttribute(llvm.AttributeKindID("align"), uint64(elemAlign)))
		if b.PrintAllocs != nil {
			b.emitLogAlloc(expr.Pos(), sliceSize)
		}

		// Extend or truncate if necessary. This is safe as we've already done
		// the bounds check.
		sliceLen, err = b.createConvert(expr.Len.Type(), types.Typ[types.Uintptr], sliceLen, expr.Pos())
		if err != nil {
			return llvm.Value{}, err
		}
		sliceCap, err = b.createConvert(expr.Cap.Type(), types.Typ[types.Uintptr], sliceCap, expr.Pos())
		if err != nil {
			return llvm.Value{}, err
		}

		// Create the slice.
		// Moxie: use getLLVMType to get named type for []byte.
		slice := llvm.Undef(b.getLLVMType(sliceType))
		slice = b.CreateInsertValue(slice, slicePtr, 0, "")
		slice = b.CreateInsertValue(slice, sliceLen, 1, "")
		slice = b.CreateInsertValue(slice, sliceCap, 2, "")
		return slice, nil
	case *ssa.Next:
		rangeVal := expr.Iter.(*ssa.Range).X
		llvmRangeVal := b.getValue(rangeVal, getPos(expr))
		it := b.getValue(expr.Iter, getPos(expr))
		if expr.IsString {
			return b.createRuntimeCall("stringNext", []llvm.Value{llvmRangeVal, it}, "range.next"), nil
		} else { // map
			return b.createMapIteratorNext(rangeVal, llvmRangeVal, it), nil
		}
	case *ssa.Phi:
		phi := b.CreatePHI(b.getLLVMType(expr.Type()), "")
		b.phis = append(b.phis, phiNode{expr, phi})
		return phi, nil
	case *ssa.Range:
		var iteratorType llvm.Type
		switch typ := expr.X.Type().Underlying().(type) {
		case *types.Basic: // string range (yields runes via UTF-8 decode)
			iteratorType = b.getLLVMRuntimeType("stringIterator")
		case *types.Map:
			iteratorType = b.getLLVMRuntimeType("hashmapIterator")
		default:
			panic("unknown type in range: " + typ.String())
		}
		it, _ := b.createTemporaryAlloca(iteratorType, "range.it")
		b.CreateStore(llvm.ConstNull(iteratorType), it)
		return it, nil
	case *ssa.Select:
		return b.createSelect(expr), nil
	case *ssa.Slice:
		value := b.getValue(expr.X, getPos(expr))

		var lowType, highType, maxType *types.Basic
		var low, high, max llvm.Value

		if expr.Low != nil {
			lowType = expr.Low.Type().Underlying().(*types.Basic)
			low = b.getValue(expr.Low, getPos(expr))
			low = b.extendInteger(low, lowType, b.uintptrType)
		} else {
			lowType = types.Typ[types.Uintptr]
			low = llvm.ConstInt(b.uintptrType, 0, false)
		}

		if expr.High != nil {
			highType = expr.High.Type().Underlying().(*types.Basic)
			high = b.getValue(expr.High, getPos(expr))
			high = b.extendInteger(high, highType, b.uintptrType)
		} else {
			highType = types.Typ[types.Uintptr]
		}

		if expr.Max != nil {
			maxType = expr.Max.Type().Underlying().(*types.Basic)
			max = b.getValue(expr.Max, getPos(expr))
			max = b.extendInteger(max, maxType, b.uintptrType)
		} else {
			maxType = types.Typ[types.Uintptr]
		}

		switch typ := expr.X.Type().Underlying().(type) {
		case *types.Pointer: // pointer to array
			// slice an array
			arrayType := typ.Elem().Underlying().(*types.Array)
			length := arrayType.Len()
			llvmLen := llvm.ConstInt(b.uintptrType, uint64(length), false)
			if high.IsNil() {
				high = llvmLen
			}
			if max.IsNil() {
				max = llvmLen
			}
			indices := []llvm.Value{
				llvm.ConstInt(b.ctx.Int32Type(), 0, false),
				low,
			}

			b.createNilCheck(expr.X, value, "slice")
			b.createSliceBoundsCheck(llvmLen, low, high, max, lowType, highType, maxType)
			low = b.clampSliceLow(low, high, llvmLen)

			// Truncate ints bigger than uintptr. This is after the bounds
			// check so it's safe.
			if b.targetData.TypeAllocSize(low.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				low = b.CreateTrunc(low, b.uintptrType, "")
			}
			if b.targetData.TypeAllocSize(high.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				high = b.CreateTrunc(high, b.uintptrType, "")
			}
			if b.targetData.TypeAllocSize(max.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				max = b.CreateTrunc(max, b.uintptrType, "")
			}

			// One rule: a sub-slice allocates hi-lo elements and copies them,
			// for every base type. This branch used to return a VIEW of the
			// array, so ownership depended on the type of the expression left of
			// [:]: `p := &arr; s := p[1:3]; p[1] = 9` changed s[1]. One thread
			// removes concurrent clobbering, not the sequential kind.
			//
			// No fast path returns a view when the base is an address: the only
			// way to build an alias is unsafe pointer arithmetic, which is a
			// visibly different operation with a visibly different cost.
			sliceLen := b.CreateSub(high, low, "slice.len")
			srcPtr := b.CreateInBoundsGEP(b.getLLVMType(arrayType), value, indices, "slice.ptr")
			ptrElemType := b.getLLVMType(arrayType.Elem())
			elemSize := llvm.ConstInt(b.uintptrType, b.targetData.TypeAllocSize(ptrElemType), false)
			byteLen := b.CreateMul(sliceLen, elemSize, "slice.bytes")
			layoutValue := llvm.ConstNull(b.dataPtrType)
			newPtr := b.createRuntimeCall("alloc", []llvm.Value{byteLen, layoutValue, llvm.ConstNull(b.dataPtrType)}, "slice.copy.buf")
			b.createRuntimeCall("memcpy", []llvm.Value{newPtr, srcPtr, byteLen}, "")
			isEmpty := b.CreateICmp(llvm.IntEQ, sliceLen, llvm.ConstInt(b.uintptrType, 0, false), "slice.empty")
			buf := b.CreateSelect(isEmpty, llvm.ConstNull(b.dataPtrType), newPtr, "")
			slice := llvm.Undef(b.getLLVMType(expr.Type()))
			slice = b.CreateInsertValue(slice, buf, 0, "")
			slice = b.CreateInsertValue(slice, sliceLen, 1, "")
			slice = b.CreateInsertValue(slice, sliceLen, 2, "")
			return slice, nil

		case *types.Slice:
			// slice a slice
			oldPtr := b.CreateExtractValue(value, 0, "")
			oldLen := b.CreateExtractValue(value, 1, "")
			oldCap := b.CreateExtractValue(value, 2, "")
			if high.IsNil() {
				high = oldLen
			}
			if max.IsNil() {
				max = oldCap
			}

			b.createSliceBoundsCheck(oldCap, low, high, max, lowType, highType, maxType)
			low = b.clampSliceLow(low, high, oldLen)

			if b.targetData.TypeAllocSize(low.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				low = b.CreateTrunc(low, b.uintptrType, "")
			}
			if b.targetData.TypeAllocSize(high.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				high = b.CreateTrunc(high, b.uintptrType, "")
			}
			if b.targetData.TypeAllocSize(max.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				max = b.CreateTrunc(max, b.uintptrType, "")
			}

			ptrElemType := b.getLLVMType(typ.Elem())
			newLen := b.CreateSub(high, low, "")

			// Copy rule: a sub-slice allocates len elements, copies them, and
			// takes cap = len. Moxie has no shared memory, so a sub-slice that
			// aliased its parent was the only aliasing in the language; a write
			// through it must not reach the parent, and a nil empty slice is
			// the empty value.
			srcPtr := b.CreateInBoundsGEP(ptrElemType, oldPtr, []llvm.Value{low}, "")
			elemSize := llvm.ConstInt(b.uintptrType, b.targetData.TypeAllocSize(ptrElemType), false)
			byteLen := b.CreateMul(newLen, elemSize, "slice.bytes")
			layoutValue := llvm.ConstNull(b.dataPtrType)
			newPtr := b.createRuntimeCall("alloc", []llvm.Value{byteLen, layoutValue, llvm.ConstNull(b.dataPtrType)}, "slice.copy.buf")
			b.createRuntimeCall("memcpy", []llvm.Value{newPtr, srcPtr, byteLen}, "")
			isEmpty := b.CreateICmp(llvm.IntEQ, newLen, llvm.ConstInt(b.uintptrType, 0, false), "slice.empty")
			buf := b.CreateSelect(isEmpty, llvm.ConstNull(b.dataPtrType), newPtr, "")
			slice := llvm.Undef(b.getLLVMType(typ))
			slice = b.CreateInsertValue(slice, buf, 0, "")
			slice = b.CreateInsertValue(slice, newLen, 1, "")
			slice = b.CreateInsertValue(slice, newLen, 2, "")
			return slice, nil

		case *types.Basic:
			if typ.Info()&types.IsString == 0 {
				return llvm.Value{}, b.makeError(expr.Pos(), "unknown slice type: "+typ.String())
			}
			// slice a string
			if expr.Max != nil {
				// This might as well be a panic, as the frontend should have
				// handled this already.
				return llvm.Value{}, b.makeError(expr.Pos(), "slicing a string with a max parameter is not allowed by the spec")
			}
			oldPtr := b.CreateExtractValue(value, 0, "")
			oldLen := b.CreateExtractValue(value, 1, "")
			if high.IsNil() {
				high = oldLen
			}

			b.createSliceBoundsCheck(oldLen, low, high, high, lowType, highType, maxType)
			low = b.clampSliceLow(low, high, oldLen)

			// Truncate ints bigger than uintptr. This is after the bounds
			// check so it's safe.
			if b.targetData.TypeAllocSize(low.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				low = b.CreateTrunc(low, b.uintptrType, "")
			}
			if b.targetData.TypeAllocSize(high.Type()) > b.targetData.TypeAllocSize(b.uintptrType) {
				high = b.CreateTrunc(high, b.uintptrType, "")
			}

			srcPtr := b.CreateInBoundsGEP(b.ctx.Int8Type(), oldPtr, []llvm.Value{low}, "")
			newLen := b.CreateSub(high, low, "")
			// Moxie: subslice copies to break aliasing.
			layoutValue := llvm.ConstNull(b.dataPtrType)
			newPtr := b.createRuntimeCall("alloc", []llvm.Value{newLen, layoutValue, llvm.ConstNull(b.dataPtrType)}, "str.copy.buf")
			b.createRuntimeCall("memcpy", []llvm.Value{newPtr, srcPtr, newLen}, "")
			str := llvm.Undef(b.getLLVMRuntimeType("_string"))
			str = b.CreateInsertValue(str, newPtr, 0, "")
			str = b.CreateInsertValue(str, newLen, 1, "")
			str = b.CreateInsertValue(str, newLen, 2, "") // cap = len for copies
			return str, nil

		default:
			return llvm.Value{}, b.makeError(expr.Pos(), "unknown slice type: "+typ.String())
		}
	case *ssa.SliceToArrayPointer:
		// Conversion from a slice to an array pointer, as the name clearly
		// says. This requires a runtime check to make sure the slice is at
		// least as big as the array.
		slice := b.getValue(expr.X, getPos(expr))
		sliceLen := b.CreateExtractValue(slice, 1, "")
		arrayLen := expr.Type().Underlying().(*types.Pointer).Elem().Underlying().(*types.Array).Len()
		b.createSliceToArrayPointerCheck(sliceLen, arrayLen)
		ptr := b.CreateExtractValue(slice, 0, "")
		return ptr, nil
	case *ssa.TypeAssert:
		return b.createTypeAssert(expr), nil
	case *ssa.UnOp:
		return b.createUnOp(expr)
	default:
		return llvm.Value{}, b.makeError(expr.Pos(), "todo: unknown expression: "+expr.String())
	}
}

// isUntypedType reports whether t is an untyped basic type.
func isUntypedType(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsUntyped != 0
}

// createBinOp creates a LLVM binary operation (add, sub, mul, etc) for a Go
// binary operation. This is almost a direct mapping, but there are some subtle
// differences such as the requirement in LLVM IR that both sides must have the
// same type, even for bitshifts. Also, signedness in Go is encoded in the type
// and is encoded in the operation in LLVM IR: this is important for some
// operations such as divide.
func (b *builder) createBinOp(op token.Token, typ, ytyp types.Type, x, y llvm.Value, pos token.Pos) (llvm.Value, error) {
	switch typ := typ.Underlying().(type) {
	case *types.Basic:
		if typ.Info()&types.IsInteger != 0 {
			// Operations on integers
			signed := typ.Info()&types.IsUnsigned == 0
			switch op {
			case token.ADD: // +
				return b.CreateAdd(x, y, ""), nil
			case token.SUB: // -
				return b.CreateSub(x, y, ""), nil
			case token.MUL: // *
				return b.CreateMul(x, y, ""), nil
			case token.QUO, token.REM: // /, %
				// Check for a divide by zero. If y is zero, the Go
				// specification says that a runtime error must be triggered.
				b.createDivideByZeroCheck(y)

				if signed {
					// Deal with signed division overflow.
					// The LLVM LangRef says:
					//
					//   Overflow also leads to undefined behavior; this is a
					//   rare case, but can occur, for example, by doing a
					//   32-bit division of -2147483648 by -1.
					//
					// The Go specification however says this about division:
					//
					//   The one exception to this rule is that if the dividend
					//   x is the most negative value for the int type of x, the
					//   quotient q = x / -1 is equal to x (and r = 0) due to
					//   two's-complement integer overflow.
					//
					// In other words, in the special case that the lowest
					// possible signed integer is divided by -1, the result of
					// the division is the same as x (the dividend).
					// This is implemented by checking for this condition and
					// changing y to 1 if it occurs, for example for 32-bit
					// ints:
					//
					//   if x == -2147483648 && y == -1 {
					//       y = 1
					//   }
					//
					// Dividing x by 1 obviously returns x, therefore satisfying
					// the Go specification without a branch.
					llvmType := x.Type()
					minusOne := llvm.ConstSub(llvm.ConstInt(llvmType, 0, false), llvm.ConstInt(llvmType, 1, false))
					lowestInteger := llvm.ConstInt(x.Type(), 1<<(llvmType.IntTypeWidth()-1), false)
					yIsMinusOne := b.CreateICmp(llvm.IntEQ, y, minusOne, "")
					xIsLowestInteger := b.CreateICmp(llvm.IntEQ, x, lowestInteger, "")
					hasOverflow := b.CreateAnd(yIsMinusOne, xIsLowestInteger, "")
					y = b.CreateSelect(hasOverflow, llvm.ConstInt(llvmType, 1, true), y, "")

					if op == token.QUO {
						return b.CreateSDiv(x, y, ""), nil
					} else {
						return b.CreateSRem(x, y, ""), nil
					}
				} else {
					if op == token.QUO {
						return b.CreateUDiv(x, y, ""), nil
					} else {
						return b.CreateURem(x, y, ""), nil
					}
				}
			case token.AND: // &
				return b.CreateAnd(x, y, ""), nil
			case token.OR: // |
				return b.CreateOr(x, y, ""), nil
			case token.XOR: // ^
				return b.CreateXor(x, y, ""), nil
			case token.SHL, token.SHR:
				if ytyp.Underlying().(*types.Basic).Info()&types.IsUnsigned == 0 {
					// Ensure that y is not negative.
					b.createNegativeShiftCheck(y)
				}

				sizeX := b.targetData.TypeAllocSize(x.Type())
				sizeY := b.targetData.TypeAllocSize(y.Type())

				// Check if the shift is bigger than the bit-width of the shifted value.
				// This is UB in LLVM, so it needs to be handled separately.
				// The Go spec indirectly defines the result as 0.
				// Negative shifts are handled earlier, so we can treat y as unsigned.
				overshifted := b.CreateICmp(llvm.IntUGE, y, llvm.ConstInt(y.Type(), 8*sizeX, false), "shift.overflow")

				// Adjust the size of y to match x.
				switch {
				case sizeX > sizeY:
					y = b.CreateZExt(y, x.Type(), "")
				case sizeX < sizeY:
					// If it gets truncated, overshifted will be true and it will not matter.
					y = b.CreateTrunc(y, x.Type(), "")
				}

				// Create a shift operation.
				var val llvm.Value
				switch op {
				case token.SHL: // <<
					val = b.CreateShl(x, y, "")
				case token.SHR: // >>
					if signed {
						// Arithmetic right shifts work differently, since shifting a negative number right yields -1.
						// Cap the shift input rather than selecting the output.
						y = b.CreateSelect(overshifted, llvm.ConstInt(y.Type(), 8*sizeX-1, false), y, "shift.offset")
						return b.CreateAShr(x, y, ""), nil
					} else {
						val = b.CreateLShr(x, y, "")
					}
				default:
					panic("unreachable")
				}

				// Select between the shift result and zero depending on whether there was an overshift.
				return b.CreateSelect(overshifted, llvm.ConstInt(val.Type(), 0, false), val, "shift.result"), nil
			case token.EQL: // ==
				return b.CreateICmp(llvm.IntEQ, x, y, ""), nil
			case token.NEQ: // !=
				return b.CreateICmp(llvm.IntNE, x, y, ""), nil
			case token.AND_NOT: // &^
				// Go specific. Calculate "and not" with x & (~y)
				inv := b.CreateNot(y, "") // ~y
				return b.CreateAnd(x, inv, ""), nil
			case token.LSS: // <
				if signed {
					return b.CreateICmp(llvm.IntSLT, x, y, ""), nil
				} else {
					return b.CreateICmp(llvm.IntULT, x, y, ""), nil
				}
			case token.LEQ: // <=
				if signed {
					return b.CreateICmp(llvm.IntSLE, x, y, ""), nil
				} else {
					return b.CreateICmp(llvm.IntULE, x, y, ""), nil
				}
			case token.GTR: // >
				if signed {
					return b.CreateICmp(llvm.IntSGT, x, y, ""), nil
				} else {
					return b.CreateICmp(llvm.IntUGT, x, y, ""), nil
				}
			case token.GEQ: // >=
				if signed {
					return b.CreateICmp(llvm.IntSGE, x, y, ""), nil
				} else {
					return b.CreateICmp(llvm.IntUGE, x, y, ""), nil
				}
			default:
				panic("binop on integer: " + op.String())
			}
		} else if typ.Info()&types.IsFloat != 0 {
			// Operations on floats
			switch op {
			case token.ADD: // +
				return b.CreateFAdd(x, y, ""), nil
			case token.SUB: // -
				return b.CreateFSub(x, y, ""), nil
			case token.MUL: // *
				return b.CreateFMul(x, y, ""), nil
			case token.QUO: // /
				return b.CreateFDiv(x, y, ""), nil
			case token.EQL: // ==
				return b.CreateFCmp(llvm.FloatOEQ, x, y, ""), nil
			case token.NEQ: // !=
				return b.CreateFCmp(llvm.FloatUNE, x, y, ""), nil
			case token.LSS: // <
				return b.CreateFCmp(llvm.FloatOLT, x, y, ""), nil
			case token.LEQ: // <=
				return b.CreateFCmp(llvm.FloatOLE, x, y, ""), nil
			case token.GTR: // >
				return b.CreateFCmp(llvm.FloatOGT, x, y, ""), nil
			case token.GEQ: // >=
				return b.CreateFCmp(llvm.FloatOGE, x, y, ""), nil
			default:
				panic("binop on float: " + op.String())
			}
		} else if typ.Info()&types.IsComplex != 0 {
			r1 := b.CreateExtractValue(x, 0, "r1")
			r2 := b.CreateExtractValue(y, 0, "r2")
			i1 := b.CreateExtractValue(x, 1, "i1")
			i2 := b.CreateExtractValue(y, 1, "i2")
			switch op {
			case token.EQL: // ==
				req := b.CreateFCmp(llvm.FloatOEQ, r1, r2, "")
				ieq := b.CreateFCmp(llvm.FloatOEQ, i1, i2, "")
				return b.CreateAnd(req, ieq, ""), nil
			case token.NEQ: // !=
				req := b.CreateFCmp(llvm.FloatOEQ, r1, r2, "")
				ieq := b.CreateFCmp(llvm.FloatOEQ, i1, i2, "")
				neq := b.CreateAnd(req, ieq, "")
				return b.CreateNot(neq, ""), nil
			case token.ADD, token.SUB:
				var r, i llvm.Value
				switch op {
				case token.ADD:
					r = b.CreateFAdd(r1, r2, "")
					i = b.CreateFAdd(i1, i2, "")
				case token.SUB:
					r = b.CreateFSub(r1, r2, "")
					i = b.CreateFSub(i1, i2, "")
				default:
					panic("unreachable")
				}
				cplx := llvm.Undef(b.ctx.StructType([]llvm.Type{r.Type(), i.Type()}, false))
				cplx = b.CreateInsertValue(cplx, r, 0, "")
				cplx = b.CreateInsertValue(cplx, i, 1, "")
				return cplx, nil
			case token.MUL:
				// Complex multiplication follows the current implementation in
				// the Go compiler, with the difference that complex64
				// components are not first scaled up to float64 for increased
				// precision.
				// https://github.com/golang/go/blob/170b8b4b12be50eeccbcdadb8523fb4fc670ca72/src/cmd/compile/internal/gc/ssa.go#L2089-L2127
				// The implementation is as follows:
				//   r := real(a) * real(b) - imag(a) * imag(b)
				//   i := real(a) * imag(b) + imag(a) * real(b)
				// Note: this does NOT follow the C11 specification (annex G):
				// http://www.open-std.org/jtc1/sc22/wg14/www/docs/n1548.pdf#page=549
				// See https://github.com/golang/go/issues/29846 for a related
				// discussion.
				r := b.CreateFSub(b.CreateFMul(r1, r2, ""), b.CreateFMul(i1, i2, ""), "")
				i := b.CreateFAdd(b.CreateFMul(r1, i2, ""), b.CreateFMul(i1, r2, ""), "")
				cplx := llvm.Undef(b.ctx.StructType([]llvm.Type{r.Type(), i.Type()}, false))
				cplx = b.CreateInsertValue(cplx, r, 0, "")
				cplx = b.CreateInsertValue(cplx, i, 1, "")
				return cplx, nil
			case token.QUO:
				// Complex division.
				// Do this in a library call because it's too difficult to do
				// inline.
				switch r1.Type().TypeKind() {
				case llvm.FloatTypeKind:
					return b.createRuntimeCall("complex64div", []llvm.Value{x, y}, ""), nil
				case llvm.DoubleTypeKind:
					return b.createRuntimeCall("complex128div", []llvm.Value{x, y}, ""), nil
				default:
					panic("unexpected complex type")
				}
			default:
				panic("binop on complex: " + op.String())
			}
		} else if typ.Info()&types.IsBoolean != 0 {
			// Operations on booleans
			switch op {
			case token.EQL: // ==
				return b.CreateICmp(llvm.IntEQ, x, y, ""), nil
			case token.NEQ: // !=
				return b.CreateICmp(llvm.IntNE, x, y, ""), nil
			default:
				panic("binop on bool: " + op.String())
			}
		} else if typ.Kind() == types.UnsafePointer {
			// Operations on pointers
			switch op {
			case token.EQL: // ==
				return b.CreateICmp(llvm.IntEQ, x, y, ""), nil
			case token.NEQ: // !=
				return b.CreateICmp(llvm.IntNE, x, y, ""), nil
			default:
				panic("binop on pointer: " + op.String())
			}
		} else if typ.Info()&types.IsString != 0 {
			// Operations on native string (exempt packages only).
			// + is Go's string concat; | is Moxie's. Both lower to stringConcat.
			switch op {
			case token.ADD, token.OR:
				return b.createRuntimeCall("stringConcat", []llvm.Value{x, y}, ""), nil
			case token.EQL: // ==
				return b.createRuntimeCall("stringEqual", []llvm.Value{x, y}, ""), nil
			case token.NEQ: // !=
				result := b.createRuntimeCall("stringEqual", []llvm.Value{x, y}, "")
				return b.CreateNot(result, ""), nil
			case token.LSS: // x < y
				return b.createRuntimeCall("stringLess", []llvm.Value{x, y}, ""), nil
			case token.LEQ: // x <= y becomes NOT (y < x)
				result := b.createRuntimeCall("stringLess", []llvm.Value{y, x}, "")
				return b.CreateNot(result, ""), nil
			case token.GTR: // x > y becomes y < x
				return b.createRuntimeCall("stringLess", []llvm.Value{y, x}, ""), nil
			case token.GEQ: // x >= y becomes NOT (x < y)
				result := b.createRuntimeCall("stringLess", []llvm.Value{x, y}, "")
				return b.CreateNot(result, ""), nil
			default:
				panic("binop on string: " + op.String())
			}
		} else {
			return llvm.Value{}, b.makeError(pos, "todo: unknown basic type in binop: "+typ.String())
		}
	case *types.Signature:
		// Get raw scalars from the function value and compare those.
		// Function values may be implemented in multiple ways, but they all
		// have some way of getting a scalar value identifying the function.
		// This is safe: function pointers are generally not comparable
		// against each other, only against nil. So one of these has to be nil.
		x = b.extractFuncScalar(x)
		y = b.extractFuncScalar(y)
		switch op {
		case token.EQL: // ==
			return b.CreateICmp(llvm.IntEQ, x, y, ""), nil
		case token.NEQ: // !=
			return b.CreateICmp(llvm.IntNE, x, y, ""), nil
		default:
			return llvm.Value{}, b.makeError(pos, "binop on signature: "+op.String())
		}
	case *types.Interface:
		switch op {
		case token.EQL, token.NEQ: // ==, !=
			nilInterface := llvm.ConstNull(x.Type())
			var result llvm.Value
			if x == nilInterface || y == nilInterface {
				// An interface value is compared against nil.
				// This is a very common case and is easy to optimize: simply
				// compare the typecodes (of which one is nil).
				typecodeX := b.CreateExtractValue(x, 0, "")
				typecodeY := b.CreateExtractValue(y, 0, "")
				result = b.CreateICmp(llvm.IntEQ, typecodeX, typecodeY, "")
			} else {
				// Fall back to a full interface comparison.
				result = b.createRuntimeCall("interfaceEqual", []llvm.Value{x, y}, "")
			}
			if op == token.NEQ {
				result = b.CreateNot(result, "")
			}
			return result, nil
		default:
			return llvm.Value{}, b.makeError(pos, "binop on interface: "+op.String())
		}
	case *types.Chan, *types.Map, *types.Pointer:
		// Maps are in general not comparable, but can be compared against nil
		// (which is a nil pointer). This means they can be trivially compared
		// by treating them as a pointer.
		// Channels behave as pointers in that they are equal as long as they
		// are created with the same call to make or if both are nil.
		switch op {
		case token.EQL: // ==
			return b.CreateICmp(llvm.IntEQ, x, y, ""), nil
		case token.NEQ: // !=
			return b.CreateICmp(llvm.IntNE, x, y, ""), nil
		default:
			return llvm.Value{}, b.makeError(pos, "todo: binop on pointer: "+op.String())
		}
	case *types.Slice:
		// Moxie: []byte is the text type (replaces string) and supports
		// full comparison (==, !=, <, <=, >, >=) via runtime string functions.
		// Other slice types only support nil comparison.
		if basic, ok := typ.Elem().(*types.Basic); ok && basic.Kind() == types.Byte {
			switch op {
			case token.OR: // Moxie: | is the only text concat operator
				return b.createRuntimeCall("stringConcat", []llvm.Value{x, y}, ""), nil
			case token.EQL:
				return b.createRuntimeCall("stringEqual", []llvm.Value{x, y}, ""), nil
			case token.NEQ:
				result := b.createRuntimeCall("stringEqual", []llvm.Value{x, y}, "")
				return b.CreateNot(result, ""), nil
			case token.LSS:
				return b.createRuntimeCall("stringLess", []llvm.Value{x, y}, ""), nil
			case token.LEQ:
				result := b.createRuntimeCall("stringLess", []llvm.Value{y, x}, "")
				return b.CreateNot(result, ""), nil
			case token.GTR:
				return b.createRuntimeCall("stringLess", []llvm.Value{y, x}, ""), nil
			case token.GEQ:
				result := b.createRuntimeCall("stringLess", []llvm.Value{x, y}, "")
				return b.CreateNot(result, ""), nil
			default:
				return llvm.Value{}, b.makeError(pos, "todo: binop on []byte: "+op.String())
			}
		}
		// Moxie: | on any slice type is concatenation.
		// Reuses x's spare capacity when available; otherwise allocates
		// a fresh buffer of exactly len(x)+len(y), copies both.
		if op == token.OR {
			xPtr := b.CreateExtractValue(x, 0, "concat.xPtr")
			xLen := b.CreateExtractValue(x, 1, "concat.xLen")
			xCap := b.CreateExtractValue(x, 2, "concat.xCap")
			yPtr := b.CreateExtractValue(y, 0, "concat.yPtr")
			yLen := b.CreateExtractValue(y, 1, "concat.yLen")
			elemType := b.getLLVMType(typ.Elem())
			elemSize := llvm.ConstInt(b.uintptrType, b.targetData.TypeAllocSize(elemType), false)
			result := b.createRuntimeCall("sliceConcat", []llvm.Value{xPtr, yPtr, xLen, yLen, xCap, elemSize}, "concat.new")
			newPtr := b.CreateExtractValue(result, 0, "concat.ptr")
			newLen := b.CreateExtractValue(result, 1, "concat.len")
			newCap := b.CreateExtractValue(result, 2, "concat.cap")
			newSlice := llvm.Undef(x.Type())
			newSlice = b.CreateInsertValue(newSlice, newPtr, 0, "")
			newSlice = b.CreateInsertValue(newSlice, newLen, 1, "")
			newSlice = b.CreateInsertValue(newSlice, newCap, 2, "")
			return newSlice, nil
		}
		// Moxie: slices of comparable types support == and !=.
		// Compare lengths first, then data byte-by-byte via runtime.
		if op != token.EQL && op != token.NEQ {
			return llvm.Value{}, b.makeError(pos, "todo: binop on slice: "+op.String())
		}
		xPtr := b.CreateExtractValue(x, 0, "")
		xLen := b.CreateExtractValue(x, 1, "")
		yPtr := b.CreateExtractValue(y, 0, "")
		yLen := b.CreateExtractValue(y, 1, "")
		elemSize := b.targetData.TypeAllocSize(b.getLLVMType(typ.Elem()))
		elemSizeVal := llvm.ConstInt(b.uintptrType, elemSize, false)
		result := b.createRuntimeCall("sliceEqual", []llvm.Value{xPtr, yPtr, xLen, yLen, elemSizeVal}, "")
		switch op {
		case token.EQL:
			return result, nil
		case token.NEQ:
			return b.CreateNot(result, ""), nil
		default:
			panic("unreachable")
		}
	case *types.Array:
		// Compare each array element and combine the result. From the spec:
		//     Array values are comparable if values of the array element type
		//     are comparable. Two array values are equal if their corresponding
		//     elements are equal.
		result := llvm.ConstInt(b.ctx.Int1Type(), 1, true)
		for i := 0; i < int(typ.Len()); i++ {
			xField := b.CreateExtractValue(x, i, "")
			yField := b.CreateExtractValue(y, i, "")
			fieldEqual, err := b.createBinOp(token.EQL, typ.Elem(), typ.Elem(), xField, yField, pos)
			if err != nil {
				return llvm.Value{}, err
			}
			result = b.CreateAnd(result, fieldEqual, "")
		}
		switch op {
		case token.EQL: // ==
			return result, nil
		case token.NEQ: // !=
			return b.CreateNot(result, ""), nil
		default:
			return llvm.Value{}, b.makeError(pos, "unknown: binop on struct: "+op.String())
		}
	case *types.Struct:
		// Compare each struct field and combine the result. From the spec:
		//     Struct values are comparable if all their fields are comparable.
		//     Two struct values are equal if their corresponding non-blank
		//     fields are equal.
		result := llvm.ConstInt(b.ctx.Int1Type(), 1, true)
		for i := 0; i < typ.NumFields(); i++ {
			if typ.Field(i).Name() == "_" {
				// skip blank fields
				continue
			}
			fieldType := typ.Field(i).Type()
			xField := b.CreateExtractValue(x, i, "")
			yField := b.CreateExtractValue(y, i, "")
			fieldEqual, err := b.createBinOp(token.EQL, fieldType, fieldType, xField, yField, pos)
			if err != nil {
				return llvm.Value{}, err
			}
			result = b.CreateAnd(result, fieldEqual, "")
		}
		switch op {
		case token.EQL: // ==
			return result, nil
		case token.NEQ: // !=
			return b.CreateNot(result, ""), nil
		default:
			return llvm.Value{}, b.makeError(pos, "unknown: binop on struct: "+op.String())
		}
	default:
		return llvm.Value{}, b.makeError(pos, "todo: binop type: "+typ.String())
	}
}

// createConst creates a LLVM constant value from a Go constant.
func (c *compilerContext) createConst(expr *ssa.Const, pos token.Pos) llvm.Value {
	switch typ := expr.Type().Underlying().(type) {
	case *types.Basic:
		if typ.Kind() == types.UntypedNil {
			return llvm.ConstNull(c.dataPtrType)
		}
		// An untyped constant has no LLVM type; it is materialised at its
		// fixed-width default (int32/float64/string - int and uint are not in
		// the universe). `(42).String()` reaches here with an untyped operand.
		basic := typ
		switch typ.Kind() {
		case types.UntypedBool:
			basic = types.Typ[types.Bool]
		case types.UntypedInt, types.UntypedRune:
			basic = types.Typ[types.Int32]
		case types.UntypedFloat:
			basic = types.Typ[types.Float64]
		case types.UntypedString:
			basic = types.Typ[types.String]
		}
		llvmType := c.getLLVMType(basic)
		if typ.Info()&types.IsBoolean != 0 {
			n := uint64(0)
			if constant.BoolVal(expr.Value) {
				n = 1
			}
			return llvm.ConstInt(llvmType, n, false)
		} else if typ.Info()&types.IsString != 0 {
			// A string constant is ONE object. AddGlobal mints a fresh global on
			// every call (LLVM renames the duplicates $string.1, $string.2, ...)
			// and createConst runs once per USE, so every mention of the same
			// constant named a different object: `b := []byte("caller"); p := b;
			// b[0] = 'X'` wrote one copy and read another, and a slice handed to
			// a callee was not the slice the caller inspected afterwards - a
			// parameter assigned to a return value came back detached from the
			// caller's own buffer. Cache by constant VALUE, so every use of one
			// expression shares its object while two distinct occurrences of the
			// same text stay two objects.
			if cached, ok := c.stringConsts[expr]; ok {
				return cached
			}
			str := constant.StringVal(expr.Value)
			strLen := llvm.ConstInt(c.uintptrType, uint64(len(str)), false)
			var strPtr llvm.Value
			if str != "" {
				objname := c.pkg.Path() + "$string"
				globalType := llvm.ArrayType(c.ctx.Int8Type(), len(str))
				global := llvm.AddGlobal(c.mod, globalType, objname)
				global.SetInitializer(c.ctx.ConstString(str, false))
				global.SetLinkage(llvm.InternalLinkage)
				// Moxie: string=[]byte means string literals are mutable;
				// keep them in .data, not .rodata, so slice writes work.
				global.SetGlobalConstant(false)
				global.SetUnnamedAddr(true)
				global.SetAlignment(1)
				if c.Debug {
					// Unfortunately, expr.Pos() is always token.NoPos.
					position := c.program.Fset.Position(pos)
					diglobal := c.dibuilder.CreateGlobalVariableExpression(llvm.Metadata{}, llvm.DIGlobalVariableExpression{
						File:        c.getDIFile(position.Filename),
						Line:        position.Line,
						Type:        c.getDIType(types.NewArray(types.Typ[types.Byte], int64(len(str)))),
						LocalToUnit: true,
						Expr:        c.dibuilder.CreateExpression(nil),
					})
					global.AddMetadata(0, diglobal)
				}
				zero := llvm.ConstInt(c.ctx.Int32Type(), 0, false)
				strPtr = llvm.ConstInBoundsGEP(globalType, global, []llvm.Value{zero, zero})
			} else {
				strPtr = llvm.ConstNull(c.dataPtrType)
			}
			strObj := llvm.ConstNamedStruct(c.getLLVMRuntimeType("_string"), []llvm.Value{strPtr, strLen, strLen})
			c.stringConsts[expr] = strObj
			return strObj
		} else if typ.Kind() == types.UnsafePointer {
			if !expr.IsNil() {
				value, _ := constant.Uint64Val(constant.ToInt(expr.Value))
				return llvm.ConstIntToPtr(llvm.ConstInt(c.uintptrType, value, false), c.dataPtrType)
			}
			return llvm.ConstNull(c.dataPtrType)
		} else if typ.Info()&types.IsUnsigned != 0 {
			n, _ := constant.Uint64Val(constant.ToInt(expr.Value))
			return llvm.ConstInt(llvmType, n, false)
		} else if typ.Info()&types.IsInteger != 0 { // signed
			n, _ := constant.Int64Val(constant.ToInt(expr.Value))
			return llvm.ConstInt(llvmType, uint64(n), true)
		} else if typ.Info()&types.IsFloat != 0 {
			n, _ := constant.Float64Val(expr.Value)
			return llvm.ConstFloat(llvmType, n)
		} else if typ.Kind() == types.Complex64 {
			r := c.createConst(ssa.NewConst(constant.Real(expr.Value), types.Typ[types.Float32]), pos)
			i := c.createConst(ssa.NewConst(constant.Imag(expr.Value), types.Typ[types.Float32]), pos)
			cplx := llvm.Undef(c.ctx.StructType([]llvm.Type{c.ctx.FloatType(), c.ctx.FloatType()}, false))
			cplx = c.builder.CreateInsertValue(cplx, r, 0, "")
			cplx = c.builder.CreateInsertValue(cplx, i, 1, "")
			return cplx
		} else if typ.Kind() == types.Complex128 {
			r := c.createConst(ssa.NewConst(constant.Real(expr.Value), types.Typ[types.Float64]), pos)
			i := c.createConst(ssa.NewConst(constant.Imag(expr.Value), types.Typ[types.Float64]), pos)
			cplx := llvm.Undef(c.ctx.StructType([]llvm.Type{c.ctx.DoubleType(), c.ctx.DoubleType()}, false))
			cplx = c.builder.CreateInsertValue(cplx, r, 0, "")
			cplx = c.builder.CreateInsertValue(cplx, i, 1, "")
			return cplx
		} else {
			panic("unknown constant of basic type: " + expr.String())
		}
	case *types.Chan:
		if expr.Value != nil {
			panic("expected nil chan constant")
		}
		return llvm.ConstNull(c.getLLVMType(expr.Type()))
	case *types.Signature:
		if expr.Value != nil {
			panic("expected nil signature constant")
		}
		return llvm.ConstNull(c.getLLVMType(expr.Type()))
	case *types.Interface:
		if expr.Value != nil {
			panic("expected nil interface constant")
		}
		// Create a generic nil interface with no dynamic type (typecode=0).
		fields := []llvm.Value{
			llvm.ConstInt(c.uintptrType, 0, false),
			llvm.ConstPointerNull(c.dataPtrType),
		}
		return llvm.ConstNamedStruct(c.getLLVMRuntimeType("_interface"), fields)
	case *types.Pointer:
		if expr.Value != nil {
			panic("expected nil pointer constant")
		}
		return llvm.ConstPointerNull(c.getLLVMType(typ))
	case *types.Array:
		if expr.Value != nil {
			panic("expected nil array constant")
		}
		return llvm.ConstNull(c.getLLVMType(expr.Type()))
	case *types.Slice:
		if expr.Value != nil {
			panic("expected nil slice constant")
		}
		// Moxie: use ConstNull with correct type (named for []byte).
		return llvm.ConstNull(c.getLLVMType(expr.Type()))
	case *types.Struct:
		if expr.Value != nil {
			panic("expected nil struct constant")
		}
		return llvm.ConstNull(c.getLLVMType(expr.Type()))
	case *types.Map:
		if !expr.IsNil() {
			// I believe this is not allowed by the Go spec.
			panic("non-nil map constant")
		}
		llvmType := c.getLLVMType(typ)
		return llvm.ConstNull(llvmType)
	default:
		panic("unknown constant: " + expr.String())
	}
}

// createConvert creates a Go type conversion instruction.
func (b *builder) createConvert(typeFrom, typeTo types.Type, value llvm.Value, pos token.Pos) (llvm.Value, error) {
	llvmTypeFrom := value.Type()
	llvmTypeTo := b.getLLVMType(typeTo)

	// Conversion between unsafe.Pointer and uintptr.
	isPtrFrom := isPointer(typeFrom.Underlying())
	isPtrTo := isPointer(typeTo.Underlying())
	if isPtrFrom && !isPtrTo {
		return b.CreatePtrToInt(value, llvmTypeTo, ""), nil
	} else if !isPtrFrom && isPtrTo {
		return b.CreateIntToPtr(value, llvmTypeTo, ""), nil
	}

	// Conversion between pointers and unsafe.Pointer.
	if isPtrFrom && isPtrTo {
		return value, nil
	}

	switch typeTo := typeTo.Underlying().(type) {
	case *types.Basic:
		sizeFrom := b.targetData.TypeAllocSize(llvmTypeFrom)

		if typeTo.Info()&types.IsString != 0 {
			switch typeFrom := typeFrom.Underlying().(type) {
			case *types.Basic:
				// Assume a Unicode code point, as that is the only possible
				// value here.
				// Cast to an i32 value as expected by
				// runtime.stringFromUnicode.
				if sizeFrom > 4 {
					value = b.CreateTrunc(value, b.ctx.Int32Type(), "")
				} else if sizeFrom < 4 && typeTo.Info()&types.IsUnsigned != 0 {
					value = b.CreateZExt(value, b.ctx.Int32Type(), "")
				} else if sizeFrom < 4 {
					value = b.CreateSExt(value, b.ctx.Int32Type(), "")
				}
				return b.createRuntimeCall("stringFromUnicode", []llvm.Value{value}, ""), nil
			case *types.Slice:
				switch typeFrom.Elem().(*types.Basic).Kind() {
				case types.Byte:
					// Moxie: string and []byte have identical 3-word layout.
					// No allocation or copy — just repack fields for LLVM type compatibility.
					ptr := b.CreateExtractValue(value, 0, "")
					ln := b.CreateExtractValue(value, 1, "")
					cp := b.CreateExtractValue(value, 2, "")
					str := llvm.Undef(b.getLLVMRuntimeType("_string"))
					str = b.CreateInsertValue(str, ptr, 0, "")
					str = b.CreateInsertValue(str, ln, 1, "")
					str = b.CreateInsertValue(str, cp, 2, "")
					return str, nil
				case types.Rune:
					return b.createRuntimeCall("stringFromRunes", []llvm.Value{value}, ""), nil
				default:
					return llvm.Value{}, b.makeError(pos, "todo: convert to string: "+typeFrom.String())
				}
			default:
				return llvm.Value{}, b.makeError(pos, "todo: convert to string: "+typeFrom.String())
			}
		}

		typeFrom := typeFrom.Underlying().(*types.Basic)
		sizeTo := b.targetData.TypeAllocSize(llvmTypeTo)

		if typeFrom.Info()&types.IsInteger != 0 && typeTo.Info()&types.IsInteger != 0 {
			// Conversion between two integers.
			if sizeFrom > sizeTo {
				return b.CreateTrunc(value, llvmTypeTo, ""), nil
			} else if typeFrom.Info()&types.IsUnsigned != 0 { // if unsigned
				return b.CreateZExt(value, llvmTypeTo, ""), nil
			} else { // if signed
				return b.CreateSExt(value, llvmTypeTo, ""), nil
			}
		}

		if typeFrom.Info()&types.IsFloat != 0 && typeTo.Info()&types.IsFloat != 0 {
			// Conversion between two floats.
			if sizeFrom > sizeTo {
				return b.CreateFPTrunc(value, llvmTypeTo, ""), nil
			} else if sizeFrom < sizeTo {
				return b.CreateFPExt(value, llvmTypeTo, ""), nil
			} else {
				return value, nil
			}
		}

		if typeFrom.Info()&types.IsFloat != 0 && typeTo.Info()&types.IsInteger != 0 {
			// Conversion from float to int.
			// Passing an out-of-bounds float to LLVM would cause UB, so that UB is trapped by select instructions.
			// The Go specification says that this should be implementation-defined behavior.
			// This implements saturating behavior, except that NaN is mapped to the minimum value.
			var significandBits int
			switch typeFrom.Kind() {
			case types.Float32:
				significandBits = 23
			case types.Float64:
				significandBits = 52
			}
			if typeTo.Info()&types.IsUnsigned != 0 { // if unsigned
				// Select the maximum value for this unsigned integer type.
				max := ^(^uint64(0) << uint(llvmTypeTo.IntTypeWidth()))
				maxFloat := float64(max)
				if bits.Len64(max) > significandBits {
					// Round the max down to fit within the significand.
					maxFloat = float64(max & (^uint64(0) << uint(bits.Len64(max)-significandBits)))
				}

				// Check if the value is in-bounds (0 <= value <= max).
				positive := b.CreateFCmp(llvm.FloatOLE, llvm.ConstNull(llvmTypeFrom), value, "positive")
				withinMax := b.CreateFCmp(llvm.FloatOLE, value, llvm.ConstFloat(llvmTypeFrom, maxFloat), "withinmax")
				inBounds := b.CreateAnd(positive, withinMax, "inbounds")

				// Assuming that the value is out-of-bounds, select a saturated value.
				saturated := b.CreateSelect(positive,
					llvm.ConstInt(llvmTypeTo, max, false), // value > max
					llvm.ConstNull(llvmTypeTo),            // value < 0 (or NaN)
					"saturated",
				)

				// Do a normal conversion.
				normal := b.CreateFPToUI(value, llvmTypeTo, "normal")

				return b.CreateSelect(inBounds, normal, saturated, ""), nil
			} else { // if signed
				// Select the minimum value for this signed integer type.
				min := uint64(1) << uint(llvmTypeTo.IntTypeWidth()-1)
				minFloat := -float64(min)

				// Select the maximum value for this signed integer type.
				max := ^(^uint64(0) << uint(llvmTypeTo.IntTypeWidth()-1))
				maxFloat := float64(max)
				if bits.Len64(max) > significandBits {
					// Round the max down to fit within the significand.
					maxFloat = float64(max & (^uint64(0) << uint(bits.Len64(max)-significandBits)))
				}

				// Check if the value is in-bounds (min <= value <= max).
				aboveMin := b.CreateFCmp(llvm.FloatOLE, llvm.ConstFloat(llvmTypeFrom, minFloat), value, "abovemin")
				belowMax := b.CreateFCmp(llvm.FloatOLE, value, llvm.ConstFloat(llvmTypeFrom, maxFloat), "belowmax")
				inBounds := b.CreateAnd(aboveMin, belowMax, "inbounds")

				// Assuming that the value is out-of-bounds, select a saturated value.
				saturated := b.CreateSelect(aboveMin,
					llvm.ConstInt(llvmTypeTo, max, false), // value > max
					llvm.ConstInt(llvmTypeTo, min, false), // value < min
					"saturated",
				)

				// Map NaN to 0.
				saturated = b.CreateSelect(b.CreateFCmp(llvm.FloatUNO, value, value, "isnan"),
					llvm.ConstNull(llvmTypeTo),
					saturated,
					"remapped",
				)

				// Do a normal conversion.
				normal := b.CreateFPToSI(value, llvmTypeTo, "normal")

				return b.CreateSelect(inBounds, normal, saturated, ""), nil
			}
		}

		if typeFrom.Info()&types.IsInteger != 0 && typeTo.Info()&types.IsFloat != 0 {
			// Conversion from int to float.
			if typeFrom.Info()&types.IsUnsigned != 0 { // if unsigned
				return b.CreateUIToFP(value, llvmTypeTo, ""), nil
			} else { // if signed
				return b.CreateSIToFP(value, llvmTypeTo, ""), nil
			}
		}

		if typeFrom.Kind() == types.Complex128 && typeTo.Kind() == types.Complex64 {
			// Conversion from complex128 to complex64.
			r := b.CreateExtractValue(value, 0, "real.f64")
			i := b.CreateExtractValue(value, 1, "imag.f64")
			r = b.CreateFPTrunc(r, b.ctx.FloatType(), "real.f32")
			i = b.CreateFPTrunc(i, b.ctx.FloatType(), "imag.f32")
			cplx := llvm.Undef(b.ctx.StructType([]llvm.Type{b.ctx.FloatType(), b.ctx.FloatType()}, false))
			cplx = b.CreateInsertValue(cplx, r, 0, "")
			cplx = b.CreateInsertValue(cplx, i, 1, "")
			return cplx, nil
		}

		if typeFrom.Kind() == types.Complex64 && typeTo.Kind() == types.Complex128 {
			// Conversion from complex64 to complex128.
			r := b.CreateExtractValue(value, 0, "real.f32")
			i := b.CreateExtractValue(value, 1, "imag.f32")
			r = b.CreateFPExt(r, b.ctx.DoubleType(), "real.f64")
			i = b.CreateFPExt(i, b.ctx.DoubleType(), "imag.f64")
			cplx := llvm.Undef(b.ctx.StructType([]llvm.Type{b.ctx.DoubleType(), b.ctx.DoubleType()}, false))
			cplx = b.CreateInsertValue(cplx, r, 0, "")
			cplx = b.CreateInsertValue(cplx, i, 1, "")
			return cplx, nil
		}

		return llvm.Value{}, b.makeError(pos, "todo: convert: basic non-integer type: "+typeFrom.String()+" -> "+typeTo.String())

	case *types.Slice:
		// Moxie: allow conversion from string or []byte (string=[]byte).
		if !isStringLike(typeFrom.Underlying()) {
			return llvm.Value{}, b.makeError(pos, fmt.Sprintf("cannot convert %s to %s (not string-like)", typeFrom, typeTo))
		}

		elemType := typeTo.Elem().Underlying().(*types.Basic) // must be byte or rune
		switch elemType.Kind() {
		case types.Byte:
			// Moxie: string and []byte have identical 3-word layout.
			// No allocation or copy — just repack fields for LLVM type compatibility.
			ptr := b.CreateExtractValue(value, 0, "")
			ln := b.CreateExtractValue(value, 1, "")
			cp := b.CreateExtractValue(value, 2, "")
			slice := llvm.Undef(b.getLLVMType(typeTo))
			slice = b.CreateInsertValue(slice, ptr, 0, "")
			slice = b.CreateInsertValue(slice, ln, 1, "")
			slice = b.CreateInsertValue(slice, cp, 2, "")
			return slice, nil
		case types.Rune:
			return b.createRuntimeCall("stringToRunes", []llvm.Value{value}, ""), nil
		default:
			panic("unexpected type in string to slice conversion")
		}

	default:
		return llvm.Value{}, b.makeError(pos, "todo: convert "+typeTo.String()+" <- "+typeFrom.String())
	}
}

// createUnOp creates LLVM IR for a given Go unary operation.
// Most unary operators are pretty simple, such as the not and minus operator
// which can all be directly lowered to IR. However, there is also the channel
// receive operator which is handled in the runtime directly.
func (b *builder) createUnOp(unop *ssa.UnOp) (llvm.Value, error) {
	x := b.getValue(unop.X, getPos(unop))
	switch unop.Op {
	case token.NOT: // !x
		return b.CreateNot(x, ""), nil
	case token.SUB: // -x
		if typ, ok := unop.X.Type().Underlying().(*types.Basic); ok {
			if typ.Info()&types.IsInteger != 0 {
				return b.CreateSub(llvm.ConstInt(x.Type(), 0, false), x, ""), nil
			} else if typ.Info()&types.IsFloat != 0 {
				return b.CreateFNeg(x, ""), nil
			} else if typ.Info()&types.IsComplex != 0 {
				// Negate both components of the complex number.
				r := b.CreateExtractValue(x, 0, "r")
				i := b.CreateExtractValue(x, 1, "i")
				r = b.CreateFNeg(r, "")
				i = b.CreateFNeg(i, "")
				cplx := llvm.Undef(x.Type())
				cplx = b.CreateInsertValue(cplx, r, 0, "")
				cplx = b.CreateInsertValue(cplx, i, 1, "")
				return cplx, nil
			} else {
				return llvm.Value{}, b.makeError(unop.Pos(), "todo: unknown basic type for negate: "+typ.String())
			}
		} else {
			return llvm.Value{}, b.makeError(unop.Pos(), "todo: unknown type for negate: "+unop.X.Type().Underlying().String())
		}
	case token.MUL: // *x, dereference pointer
		valueType := b.getLLVMType(unop.X.Type().Underlying().(*types.Pointer).Elem())
		if b.targetData.TypeAllocSize(valueType) == 0 {
			return llvm.ConstNull(valueType), nil
		} else {
			b.createNilCheck(unop.X, x, "deref")
			load := b.CreateLoad(valueType, x, "")
			return load, nil
		}
	case token.XOR: // ^x, toggle all bits in integer
		return b.CreateXor(x, llvm.ConstInt(x.Type(), ^uint64(0), false), ""), nil
	case token.ARROW: // <-x, receive from channel
		return b.createChanRecv(unop), nil
	default:
		return llvm.Value{}, b.makeError(unop.Pos(), "todo: unknown unop")
	}
}

// typeNeedsCopy reports whether a value of type t may contain pointers to
// arena-allocated data that would need relocation across an arena boundary.
// Matches stage4 ir_deepcopy.mx typeNeedsCopy exactly.
// typeNeedsCopy reports whether the return protocol must relocate a value of
// type t: it names memory that can move, or it is a handle whose word is
// carried through the codec unchanged.
func typeNeedsCopy(t types.Type) bool {
	raw, handle, known := typeAccess(t)
	if !known {
		return false
	}
	return raw || handle
}

// isSovereignNamedType reports whether t is a named struct type with at
// least one method that writes to receiver fields. Such types get a
// trailing _arena pointer field and their methods borrow the receiver's
// arena in the prologue. Matches stage4 ir_deepcopy.mx isSovereignNamedType.
func (c *compilerContext) isSovereignNamedType(t types.Type) bool {
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	if !typeNeedsCopy(named) {
		return false
	}
	// The syntax package's Scanner and Parser overwrite receiver fields
	// (token literals, positions) as scratch rather than accumulating
	// state. Treating them as sovereign store-backs each token string into
	// a data arena whose compaction then drops the older strings that the
	// AST still references. Keep them out of the sovereign arena model.
	// Likewise the compiler's own main package (irEmitter, SSA builders)
	// accumulates transient IR/SSA scratch that must live in the compile
	// arena, not a per-receiver sovereign data arena.
	// All other packages, including pkg/types, stay sovereign: the sovGroup
	// lifecycle is bound to the receiver's arena (ArenaFree/ArenaRelease
	// sweep), so per-package scratch receivers get fresh groups each
	// package and dead groups die with their arena - no exemption needed.
	if obj := named.Obj(); obj != nil && obj.Pkg() != nil {
		p := obj.Pkg().Path()
		// -no-main-arena excludes package main here too: the compiler's own
		// main accumulates transient IR/SSA scratch that must live in the
		// compile arena, not in a per-receiver sovereign data arena. Every
		// other build - user programs and test binaries (which compile the
		// package under test as "main") - owns its types like any other
		// package.
		if (c.NoMainArena || c.NoSov) && p == "main" {
			return false
		}
		if p == "moxielang.dev/pkg/syntax" || p == "syntax" {
			return false
		}
	}
	if v := c.sovereignCache.At(named); v != nil {
		return v.(bool)
	}
	// Scan all program methods for a receiver-rooted field store. This runs
	// once per type and the cache holds the result.
	// The cache put is deferred until the scan completes (recursion guard:
	// method bodies reference their own type).
	c.sovereignCache.Set(named, false) // provisional
	found := false
	if c.program != nil {
		ms := c.program.MethodSets.MethodSet(types.NewPointer(named))
		for i := 0; i < ms.Len() && !found; i++ {
			obj := ms.At(i).Obj()
			sel, ok2 := obj.(*types.Func)
			if !ok2 || sel == nil {
				continue
			}
			fn := c.program.FuncValue(sel)
			if fn == nil || fn.Blocks == nil {
				continue
			}
			if ssaFuncWritesReceiver(fn) {
				found = true
			}
		}
		// Also scan package members: methods may be defined only in the
		// current package before MethodSets resolves them.
		if !found {
			for _, pkg := range c.program.AllPackages() {
				for _, memb := range pkg.Members {
					fn, ok3 := memb.(*ssa.Function)
					if !ok3 || fn == nil || fn.Signature == nil || fn.Signature.Recv() == nil || fn.Blocks == nil {
						continue
					}
					if fn.Signature.Recv().Type() != named &&
						!c.receiverMatches(fn.Signature.Recv().Type(), named) {
						continue
					}
					if ssaFuncWritesReceiver(fn) {
						found = true
						break
					}
				}
				if found {
					break
				}
			}
		}
	}
	c.sovereignCache.Set(named, found)
	return found
}

// receiverMatches reports whether the receiver type rt is *named or named.
func (c *compilerContext) receiverMatches(rt types.Type, named *types.Named) bool {
	if p, ok := rt.(*types.Pointer); ok {
		rt = p.Elem()
	}
	return rt == types.Type(named)
}

// ssaFuncWritesReceiver reports whether fn mutates its own receiver: a field
// store, a map update reached through it, or a call to a method on it that
// does either. It decides whether the method borrows the receiver's arena and
// stores back at return.
func ssaFuncWritesReceiver(fn *ssa.Function) bool {
	return ssaFuncWritesReceiverSeen(fn, map[*ssa.Function]bool{}, 0)
}

// ssaFuncWritesReceiverDirectly is the direct-only query: field stores and map
// updates, with no look through method calls.
//
// The loop-scratch restriction still asks THIS question, not the transitive one
// the prologue asks. Seeing delegation would put every method that mutates by
// calling g.advance(...) under the restriction, and each one then has to be
// rewritten to move its loop scratch into a helper. That port is a pass of its
// own: the sites found so far are bufio's collectFragments, cryptobyte's
// readBase128Int, dnsmessage's four All* readers, net.Buffers, x509's
// AppendCertsFromPEM, tls's writeRecordLocked and loadSession, filter.F.Marshal
// and store/sorted's File.Get/GetPrefix/Last/lowerBound, which index and
// subslice records inside their loops (a subslice is a copy, so each one is a
// per-iteration allocation). Those are fixed; the port continues from there.
func ssaFuncWritesReceiverDirectly(fn *ssa.Function) bool {
	return ssaFuncWritesReceiverDirect(fn)
}

// ssaFuncWritesReceiverDirect is the direct-only scan ssaFuncWritesReceiverSeen
// performs at each level.
func ssaFuncWritesReceiverDirect(fn *ssa.Function) bool {
	if fn == nil || fn.Signature == nil || fn.Signature.Recv() == nil || len(fn.Params) == 0 {
		return false
	}
	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			if mu, okMU := instr.(*ssa.MapUpdate); okMU {
				if mu.Map != nil && ssaValueRootedIn(mu.Map, fn.Params[0]) {
					return true
				}
				continue
			}
			store, ok := instr.(*ssa.Store)
			if !ok {
				continue
			}
			if ssaValueRootedIn(store.Addr, fn.Params[0]) {
				return true
			}
		}
	}
	return false
}

// ssaFuncWritesReceiverSeen is ssaFuncWritesReceiver with the call chain that
// reached fn. A cycle (a method calling another method of the same type that
// calls back) is cut by the seen set: the inner visit answers false, which is
// conservative for the cycle and exact for every acyclic path.
func ssaFuncWritesReceiverSeen(fn *ssa.Function, seen map[*ssa.Function]bool, depth int) bool {
	if fn == nil || fn.Signature == nil || fn.Signature.Recv() == nil || len(fn.Params) == 0 || depth > 8 {
		return false
	}
	if seen[fn] {
		return false
	}
	seen[fn] = true
	for _, block := range fn.Blocks {
		for _, instr := range block.Instrs {
			if call, okC := instr.(*ssa.Call); okC {
				if ssaCallWritesReceiver(call, fn, seen, depth) {
					return true
				}
				continue
			}
			// A map update through the receiver mutates the map's storage and
			// can reallocate the backing of one of its values, so it is a
			// receiver write even though no Store instruction carries it.
			// Missing this classified a method whose only mutation is a map
			// update as read-only, and its allocations landed in a frame that
			// died at return. Mirrors stage4 ir_deepcopy.mx
			// ssaFuncHasReceiverWrite.
			if mu, okMU := instr.(*ssa.MapUpdate); okMU {
				if mu.Map != nil && ssaValueRootedIn(mu.Map, fn.Params[0]) {
					return true
				}
				continue
			}
			store, ok := instr.(*ssa.Store)
			if !ok {
				continue
			}
			if ssaValueRootedIn(store.Addr, fn.Params[0]) {
				return true
			}
		}
	}
	return false
}

// ssaCallWritesReceiver reports whether a call in fn mutates fn's receiver by
// calling a method on it. A call `g.advance(...)` writes exactly what a field
// store writes: the callee borrows the same object and stores through it.
//
// Missing this classified a method whose only mutation is such a call as
// READ-ONLY, so it got a regular frame arena instead of borrowing the
// receiver's, and the callee's store-back left the receiver's fields pointing
// into the caller's frame. Measured on mls.(*Group).CreateWelcome, whose only
// mutation is g.advanceAfterOwnCommit: the group context hash and confirmed
// transcript hash dangled as soon as it returned, and the next Marshal
// dereferenced a released arena.
func ssaCallWritesReceiver(call *ssa.Call, fn *ssa.Function, seen map[*ssa.Function]bool, depth int) bool {
	if call == nil || fn == nil {
		return false
	}
	common := call.Common()
	if common == nil || len(common.Args) == 0 {
		return false
	}
	if !ssaValueRootedIn(common.Args[0], fn.Params[0]) {
		return false
	}
	callee := common.StaticCallee()
	if callee == nil || callee.Signature == nil || callee.Signature.Recv() == nil {
		return false
	}
	if !sameReceiverType(fn.Signature.Recv().Type(), callee.Signature.Recv().Type()) {
		return false
	}
	return ssaFuncWritesReceiverSeen(callee, seen, depth+1)
}

// sameReceiverType reports whether two receiver types name the same object type,
// ignoring the pointer.
func sameReceiverType(a, b types.Type) bool {
	if pa, ok := a.(*types.Pointer); ok {
		a = pa.Elem()
	}
	if pb, ok := b.(*types.Pointer); ok {
		b = pb.Elem()
	}
	return a == b
}

// ssaValueRootedIn reports whether the SSA value v derives from target
// through field/index/slice operations.
func ssaValueRootedIn(v, target ssa.Value) bool {
	seen := map[ssa.Value]bool{}
	var walk func(x ssa.Value) bool
	walk = func(x ssa.Value) bool {
		if seen[x] {
			return false
		}
		seen[x] = true
		switch xv := x.(type) {
		case *ssa.FieldAddr:
			return walk(xv.X)
		case *ssa.IndexAddr:
			return walk(xv.X)
		case *ssa.Slice:
			return walk(xv.X)
		case *ssa.UnOp:
			return walk(xv.X)
		case *ssa.MakeInterface:
			return walk(xv.X)
		default:
			return x == target
		}
	}
	return walk(v)
}

// typeAccess classifies how a value of type t is named, which is what decides
// whether it can move and what it costs (D29).
//
//	raw    - the value names memory inside an arena: a pointer, a slice or
//	         string header, an interface, a map. It must be relocated by the
//	         codec at a boundary and patched by the sweep when its arena moves.
//	handle - the bytes ARE the handle: a channel's ring pair, a function's
//	         code pointer. It is never relocated, only copied as a word.
//	neither - a static type: an immediate at base + offset.
//
// A struct or array is the union of its fields, so it can carry both and the
// walker must descend rather than treat the value as one or the other.
//
// known is false when the type cannot be classified (nil, no underlying, an
// unrecognised kind, nesting past 20). The two boundaries answer that
// differently and each says so at its own call site rather than here: the
// return path treats it as nothing to relocate, the channel path as something
// that must be. That divergence is deliberate and predates this function; what
// this removes is the second switch, which disagreed about chan and func.
// Matches stage4 ir_deepcopy.mx typeAccess.
func typeAccess(t types.Type) (raw, handle, known bool) {
	return typeAccessDepth(t, 0)
}

func typeAccessDepth(t types.Type, depth int) (raw, handle, known bool) {
	if t == nil || depth > 20 {
		return false, false, false
	}
	u := t.Underlying()
	if u == nil {
		return false, false, false
	}
	switch tt := u.(type) {
	case *types.Pointer:
		return true, false, true
	case *types.Slice:
		return true, false, true
	case *types.Basic:
		return tt.Info()&types.IsString != 0, false, true
	case *types.Map:
		return true, false, true
	case *types.Chan:
		return false, true, true
	case *types.Signature:
		return false, true, true
	case *types.Interface:
		return true, false, true
	case *types.Struct:
		r, h := false, false
		for i := 0; i < tt.NumFields(); i++ {
			fr, fh, fk := typeAccessDepth(tt.Field(i).Type(), depth+1)
			if !fk {
				return false, false, false
			}
			r = r || fr
			h = h || fh
		}
		return r, h, true
	case *types.Array:
		return typeAccessDepth(tt.Elem(), depth+1)
	}
	return false, false, false
}

// funcNeedsArenaCopy returns true if the function returns pointer-containing
// types and should get per-function arena FnArenaPush/FnArenaPop lifecycle.
// Matches stage4 ir_deepcopy.mx funcNeedsArenaCopy.
func funcNeedsArenaCopy(fn *ssa.Function, excludeMain bool) bool {
	if fn == nil || fn.Blocks == nil {
		return false
	}
	if fn.Pkg == nil || fn.Pkg.Pkg == nil {
		return false
	}
	path := fn.Pkg.Pkg.Path()
	// ONLY runtime and unsafe are exempt, and that is not a policy exemption:
	// they ARE the arena system, so an FnArenaPush at their entry would recurse
	// through alloc into itself. Every other package - the toolchain's own
	// infrastructure packages (mxutil, mxregexp, ...) included, package main
	// included, os and syscall included - gets the frame arena and the return
	// relocation exactly like user code. The old list here skipped
	// moxielang.dev/pkg/ entirely, which is why a string returned from
	// mxutil.JoinPath arrived in a caller that then wrote past the arena it had
	// been built in.
	if path == "runtime" || path == "unsafe" {
		return false
	}
	sig := fn.Signature
	if sig == nil || sig.Results() == nil || sig.Results().Len() == 0 {
		return false
	}
	for i := 0; i < sig.Results().Len(); i++ {
		if typeNeedsCopy(sig.Results().At(i).Type()) {
			return true
		}
	}
	return false
}

// emitArenaEpilogue encodes return values to CodecBuf in fn_arena, pops
// the arena, then decodes into the caller's arena. For a sovereign (mutating)
// method the arena is the borrowed receiver arena; restore the caller's
// arena and relocate pointer returns out of it.
func (b *builder) emitArenaEpilogue(instr *ssa.Return) {
	llvmType := b.llvmFn.GlobalValueType().ReturnType()

	var retVal llvm.Value
	if len(instr.Results) == 1 {
		retVal = b.getValue(instr.Results[0], getPos(instr))
	} else if len(instr.Results) > 1 {
		retVal = llvm.ConstNull(llvmType)
		for i, result := range instr.Results {
			retVal = b.CreateInsertValue(retVal, b.getValue(result, getPos(instr)), i, "")
		}
	}

	if b.sovereignActive {
		// Mark this call's batch dead; the receiver-rooted mark-compact at
		// region exhaustion reclaims the dead blocks.
		b.createRuntimeCall("codecSovereignEndCall", []llvm.Value{b.sovereignGroupVal}, "")
	}

	sig := b.fn.Signature
	if len(instr.Results) == 0 {
		if b.stableRegistered {
			b.createRuntimeCall("SovereignRegRestore", nil, "")
		}
		if b.sovereignActive {
			b.createRuntimeCall("SovereignRestoreArena", []llvm.Value{b.parentArenaVal}, "")
		} else {
			b.createRuntimeCall("FnArenaPopFree", nil, "")
		}
		if llvmType.TypeKind() == llvm.VoidTypeKind {
			b.CreateRetVoid()
		} else {
			// A function whose declared result is non-void but whose return
			// carries no SSA values: the recover block of a function without
			// named results, reached because a panic unwound out of this frame.
			// A bare ret void is invalid IR for a function returning a value,
			// so return a zero of the result type. The arena was still handed
			// back above, which is the point: a mutating method on a sovereign
			// receiver must restore its borrowed data arena on this path or the
			// borrow leaks for the life of the process and the group can never
			// be compacted. Mirrors stage4 ir_emit.emitArenaExit.
			b.CreateRet(llvm.ConstNull(llvmType))
		}
		return
	}

	needsCodec := funcNeedsArenaCopy(b.fn, b.NoMainArena)
	if needsCodec && sig != nil && sig.Results() != nil {
		hasPtrReturn := false
		for i := 0; i < sig.Results().Len(); i++ {
			if typeNeedsCopy(sig.Results().At(i).Type()) {
				hasPtrReturn = true
				break
			}
		}
		if !hasPtrReturn {
			needsCodec = false
		}
	}
	if !needsCodec {
		if b.stableRegistered {
			b.createRuntimeCall("SovereignRegRestore", nil, "")
		}
		if b.sovereignActive {
			b.createRuntimeCall("SovereignRestoreArena", []llvm.Value{b.parentArenaVal}, "")
		} else {
			b.createRuntimeCall("FnArenaPopFree", nil, "")
		}
		b.CreateRet(retVal)
		return
	}

	// Fast path. The protocol below exists to copy data out of this frame before
	// it is released; when the result holds only nil or stable pointers there is
	// nothing to copy, and the protocol costs ten runtime calls per site -
	// measured at 640ns for a bare stable pointer and several microseconds for a
	// struct that holds one (round 275). codecRetStable mirrors the encode's own
	// per-field decisions in return mode, so answering true means encode+decode
	// would write each pointer raw and hand the same address back.
	//
	// Single result only: a multi-value return would need one check per result
	// and an AND, and nothing on the measured hot paths returns a
	// pointer-containing tuple. Mirrors stage4 ir_deepcopy.emitRetWithCodec.
	if !b.sovereignActive && sig.Results().Len() == 1 && typeNeedsCopy(sig.Results().At(0).Type()) {
		ffrt := sig.Results().At(0).Type()
		fffType := b.getLLVMType(ffrt)
		ffHold := b.CreateAlloca(fffType, "ffh")
		b.CreateStore(retVal, ffHold)
		ffTD := b.getTypeCode(ffrt)
		ffRes := b.createRuntimeCall("codecRetStable", []llvm.Value{ffHold, ffTD}, "ffr")
		ffFast := b.ctx.AddBasicBlock(b.llvmFn, "ff.fast")
		ffSlow := b.ctx.AddBasicBlock(b.llvmFn, "ff.slow")
		b.CreateCondBr(ffRes, ffFast, ffSlow)
		b.SetInsertPointAtEnd(ffFast)
		if b.stableRegistered {
			b.createRuntimeCall("SovereignRegRestore", nil, "")
		}
		b.createRuntimeCall("FnArenaPopFree", nil, "")
		b.CreateRet(retVal)
		b.SetInsertPointAtEnd(ffSlow)
	}

	// Codec encode: store to alloca, call codecEncodeValue with type descriptor.
	cbType := b.getLLVMRuntimeType("CodecBuf")
	ssType := b.getLLVMRuntimeType("codecSeenSet")
	dsType := b.getLLVMRuntimeType("codecDecodeSeen")
	sliceType := b.getLLVMRuntimeType("_string")

	cb := b.CreateAlloca(cbType, "cb")
	b.CreateStore(llvm.ConstNull(cbType), cb)
	ss := b.CreateAlloca(ssType, "ss")
	b.CreateStore(llvm.ConstNull(ssType), ss)
	b.createRuntimeCall("codecBufInit", []llvm.Value{cb}, "")
	rtPkg := b.program.ImportedPackage("runtime")
	if ssInit, ok := rtPkg.Members["codecSeenInit"].(*ssa.Function); ok {
		ssInitType, ssInitFn := b.getFunction(ssInit)
		b.CreateCall(ssInitType, ssInitFn, []llvm.Value{ss, llvm.Undef(b.dataPtrType)}, "")
	}
	// Return-value encode: only the callee's own fn arena is transient so
	// pointers into ancestor arenas (e.g. the caller's locals used as
	// chained method receivers) keep identity instead of being copied.
	b.createRuntimeCall("codecSetRetTransient", []llvm.Value{
		llvm.ConstInt(b.ctx.Int1Type(), 1, false),
	}, "")
	for i := 0; i < sig.Results().Len(); i++ {
		rt := sig.Results().At(i).Type()
		if !typeNeedsCopy(rt) {
			continue
		}
		var rootReg llvm.Value
		if sig.Results().Len() == 1 {
			rootReg = retVal
		} else {
			rootReg = b.CreateExtractValue(retVal, i, "cext")
		}
		b.emitCodecEncodeReturn(rootReg, rt, cb, ss)
	}
	b.createRuntimeCall("codecSetRetTransient", []llvm.Value{
		llvm.ConstInt(b.ctx.Int1Type(), 0, false),
	}, "")

	// Save CodecBuf data pointer and length (scalars survive FnArenaPop)
	cbLoad := b.CreateLoad(cbType, cb, "")
	cbData := b.CreateExtractValue(cbLoad, 0, "csd")      // data: _string
	dataPtr := b.CreateExtractValue(cbData, 0, "csd.ptr") // backing array ptr
	dataLen := b.CreateExtractValue(cbData, 1, "csd.len") // total bytes (uintptr)
	var popped llvm.Value
	if b.sovereignActive {
		// Restore the caller's arena for the decode phase. The data arena is
		// borrowed, not freed.
		b.createRuntimeCall("SovereignRestoreArena", []llvm.Value{b.parentArenaVal}, "")
	} else {
		popped = b.createRuntimeCall("FnArenaPop", nil, "cfn")
	}

	// Decode phase: rebuild CodecBuf from saved data ptr + len.
	// cb2.data = {dataPtr, dataLen, dataLen}, cb2.pos = 0
	cb2 := b.CreateAlloca(cbType, "cb2")
	sliceVal := llvm.Undef(sliceType)
	sliceVal = b.CreateInsertValue(sliceVal, dataPtr, 0, "")
	sliceVal = b.CreateInsertValue(sliceVal, dataLen, 1, "")
	sliceVal = b.CreateInsertValue(sliceVal, dataLen, 2, "")
	cb2Val := llvm.Undef(cbType)
	cb2Val = b.CreateInsertValue(cb2Val, sliceVal, 0, "")
	cb2Val = b.CreateInsertValue(cb2Val, llvm.ConstInt(b.ctx.Int32Type(), 0, false), 1, "")
	b.CreateStore(cb2Val, cb2)

	ds := b.CreateAlloca(dsType, "cds")
	b.CreateStore(llvm.ConstNull(dsType), ds)
	if dsInit, ok := rtPkg.Members["codecDecodeSeenInit"].(*ssa.Function); ok {
		dsInitType, dsInitFn := b.getFunction(dsInit)
		b.CreateCall(dsInitType, dsInitFn, []llvm.Value{ds, llvm.Undef(b.dataPtrType)}, "")
	}

	cur := retVal
	for i := 0; i < sig.Results().Len(); i++ {
		rt := sig.Results().At(i).Type()
		if !typeNeedsCopy(rt) {
			continue
		}
		decodedVal := b.emitCodecDecodeReturn(retVal, rt, cb2, ds)
		if sig.Results().Len() > 1 {
			cur = b.CreateInsertValue(cur, decodedVal, i, "cdins")
		} else {
			cur = decodedVal
		}
	}

	if !b.sovereignActive {
		// If a basic-typed pointer escaped into the fn arena, the pointee's
		// memory must stay alive for the caller: leak the arena instead of
		// releasing it to the pool.
		escaped := b.createRuntimeCall("codecEscapeOccurred", nil, "cesc")
		joinBlock := b.ctx.AddBasicBlock(b.llvmFn, "rel.join")
		relBlock := b.ctx.AddBasicBlock(b.llvmFn, "rel.release")
		leakBlock := b.ctx.AddBasicBlock(b.llvmFn, "rel.leak")
		escCmp := b.CreateICmp(llvm.IntEQ, escaped, llvm.ConstInt(escaped.Type(), 0, false), "cesc.cmp")
		b.CreateCondBr(escCmp, relBlock, leakBlock)
		b.SetInsertPointAtEnd(relBlock)
		b.createRuntimeCall("ArenaRelease", []llvm.Value{popped}, "")
		b.CreateBr(joinBlock)
		b.SetInsertPointAtEnd(leakBlock)
		b.CreateBr(joinBlock)
		b.SetInsertPointAtEnd(joinBlock)
	}
	if b.stableRegistered {
		b.createRuntimeCall("SovereignRegRestore", nil, "")
	}
	if len(instr.Results) == 0 {
		b.CreateRetVoid()
		return
	}
	b.CreateRet(cur)
}

func (b *builder) uintptrConst(val uint64) llvm.Value {
	return llvm.ConstInt(b.uintptrType, val, false)
}

// emitCodecEncodeReturn encodes one return value, walking structs to handle
// maps via codecEncodeMap (avoiding raw-byte copy of hashmap.buckets pointer).
func (b *builder) emitCodecEncodeReturn(val llvm.Value, t types.Type, cb, ss llvm.Value) {
	rtPkg := b.program.ImportedPackage("runtime")
	switch u := t.Underlying().(type) {
	case *types.Struct:
		// Encode the whole struct via the runtime codec (stage4-symmetric).
		// The decode side allocates in the caller's arena; encoding the
		// full struct keeps the wire format in lockstep with codecDecodeValue.
		slt := b.getLLVMType(t)
		tmp := b.CreateAlloca(slt, "cestmp")
		b.CreateStore(val, tmp)
		typeDesc := b.getTypeCode(t)
		if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
			encType, encFnVal := b.getFunction(encFn)
			b.CreateCall(encType, encFnVal, []llvm.Value{
				cb, ss, tmp, typeDesc, llvm.Undef(b.dataPtrType),
			}, "")
		}

	case *types.Basic:
		if u.Kind() == types.String {
			// string=[]byte: encode structurally via the type
			// descriptor so the decode side (also descriptor-keyed)
			// reads a symmetric wire format.
			slt := b.getLLVMType(t)
			tmp := b.CreateAlloca(slt, "cetmp")
			b.CreateStore(val, tmp)
			typeDesc := b.getTypeCode(t)
			if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
				encType, encFnVal := b.getFunction(encFn)
				b.CreateCall(encType, encFnVal, []llvm.Value{
					cb, ss, tmp, typeDesc, llvm.Undef(b.dataPtrType),
				}, "")
			}
		} else {
			slt := b.getLLVMType(t)
			tmp := b.CreateAlloca(slt, "cetmp")
			b.CreateStore(val, tmp)
			typeDesc := b.getTypeCode(t)
			if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
				encType, encFnVal := b.getFunction(encFn)
				b.CreateCall(encType, encFnVal, []llvm.Value{
					cb, ss, tmp, typeDesc, llvm.Undef(b.dataPtrType),
				}, "")
			}
		}

	case *types.Slice:
		// Encode structurally via the type descriptor (symmetric with
		// codecDecodeValue on the decode side).
		slt := b.getLLVMType(t)
		tmp := b.CreateAlloca(slt, "cetmp")
		b.CreateStore(val, tmp)
		typeDesc := b.getTypeCode(t)
		if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
			encType, encFnVal := b.getFunction(encFn)
			b.CreateCall(encType, encFnVal, []llvm.Value{
				cb, ss, tmp, typeDesc, llvm.Undef(b.dataPtrType),
			}, "")
		}

	case *types.Pointer:
		// Match stage4: alloca+store then codecEncodeValue with full pointer type.
		slp := b.getLLVMType(t)
		tp := b.CreateAlloca(slp, "ceptmp")
		b.CreateStore(val, tp)
		typeDesc := b.getTypeCode(t)
		if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
			encType, encFnVal := b.getFunction(encFn)
			b.CreateCall(encType, encFnVal, []llvm.Value{
				cb, ss, tp, typeDesc, llvm.Undef(b.dataPtrType),
			}, "")
		}

	case *types.Interface:
		typecode := b.CreateExtractValue(val, 0, "")
		ifaceVal := b.CreateExtractValue(val, 1, "")
		typeDesc := b.getTypeCode(t)
		if encFn, ok := rtPkg.Members["codecEncodeIfaceValue"].(*ssa.Function); ok {
			encType, encFnVal := b.getFunction(encFn)
			b.CreateCall(encType, encFnVal, []llvm.Value{
				cb, ss, typecode, ifaceVal, typeDesc, llvm.Undef(b.dataPtrType),
			}, "")
		}

	case *types.Array:
		length := u.Len()
		for i := int64(0); i < length; i++ {
			el := b.CreateExtractValue(val, int(i), "")
			b.emitCodecEncodeReturn(el, u.Elem(), cb, ss)
		}

	case *types.Map:
		// codecEncodeValue, not the removed codecEncodeMapValue. The runtime
		// deleted that helper when the map branch of codecEncodeValue took over
		// the wire format (it registers the map in the seen set so a repeated
		// map is a backref); a map return that encoded through the old name
		// emitted nothing at all, and the caller's codecDecodeValue read the
		// next field as a cursor. Measured as a legacy-built compiler dying in
		// codecReadVarint with cb=0x2 on the first package it compiled.
		slt := b.getLLVMType(t)
		tmp := b.CreateAlloca(slt, "cemap")
		b.CreateStore(val, tmp)
		typeDesc := b.getTypeCode(t)
		if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
			encType, encFnVal := b.getFunction(encFn)
			b.CreateCall(encType, encFnVal, []llvm.Value{
				cb, ss, tmp, typeDesc, llvm.Undef(b.dataPtrType),
			}, "")
		}

	case *types.Signature, *types.Chan:
		slt := b.getLLVMType(t)
		tmp := b.CreateAlloca(slt, "cetmp")
		b.CreateStore(val, tmp)
		typeDesc := b.getTypeCode(t)
		if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
			encType, encFnVal := b.getFunction(encFn)
			b.CreateCall(encType, encFnVal, []llvm.Value{
				cb, ss, tmp, typeDesc, llvm.Undef(b.dataPtrType),
			}, "")
		}

	default:
		slt := b.getLLVMType(t)
		tmp := b.CreateAlloca(slt, "cetmp")
		b.CreateStore(val, tmp)
		typeDesc := b.getTypeCode(t)
		if encFn, ok := rtPkg.Members["codecEncodeValue"].(*ssa.Function); ok {
			encType, encFnVal := b.getFunction(encFn)
			b.CreateCall(encType, encFnVal, []llvm.Value{
				cb, ss, tmp, typeDesc, llvm.Undef(b.dataPtrType),
			}, "")
		}
	}
}

// emitCodecDecodeReturn decodes one return value from the buffer.
func (b *builder) emitCodecDecodeReturn(val llvm.Value, t types.Type, cb, ds llvm.Value) llvm.Value {
	switch t.Underlying().(type) {
	case *types.Map:
		slt := b.getLLVMType(t)
		tmp := b.CreateAlloca(slt, "cdmaptmp")
		typeDesc := b.getTypeCode(t)
		rtPkg := b.program.ImportedPackage("runtime")
		if decFn, ok := rtPkg.Members["codecDecodeValue"].(*ssa.Function); ok {
			decType, decFnVal := b.getFunction(decFn)
			decodedPtr := b.CreateCall(decType, decFnVal, []llvm.Value{
				cb, ds, typeDesc, llvm.Undef(b.dataPtrType),
			}, "cdmap")
			decoded := b.CreateLoad(b.dataPtrType, decodedPtr, "cdmapv")
			b.CreateStore(decoded, tmp)
			return b.CreateLoad(b.dataPtrType, tmp, "cdmapl")
		}
		return val

	case *types.Struct:
		// Decode the whole struct via the runtime codec: codecDecodeValue
		// allocates in the caller's CURRENT arena (decode runs after
		// FnArenaPop), so the returned struct survives the callee's stack
		// frame. Decoding into a stack alloca (the old behavior) pointed
		// the caller at dead memory that the next call reclaimed.
		slt := b.getLLVMType(t)
		typeDesc := b.getTypeCode(t)
		rtPkg := b.program.ImportedPackage("runtime")
		if decFn, ok := rtPkg.Members["codecDecodeValue"].(*ssa.Function); ok {
			decType, decFnVal := b.getFunction(decFn)
			decodedPtr := b.CreateCall(decType, decFnVal, []llvm.Value{
				cb, ds, typeDesc, llvm.Undef(b.dataPtrType),
			}, "cdres")
			return b.CreateLoad(slt, decodedPtr, "cdst")
		}
		return val

	default:
		// Non-map, non-struct: decode via codecDecodeValue
		rtPkg := b.program.ImportedPackage("runtime")
		typeDesc := b.getTypeCode(t)
		if decFn, ok := rtPkg.Members["codecDecodeValue"].(*ssa.Function); ok {
			decType, decFnVal := b.getFunction(decFn)
			decodedPtr := b.CreateCall(decType, decFnVal, []llvm.Value{
				cb, ds, typeDesc, llvm.Undef(b.dataPtrType),
			}, "cdres")
			decoded := b.CreateLoad(b.getLLVMType(t), decodedPtr, "cdval")
			return decoded
		}
		return val
	}
}

func (b *builder) emitFixupMaps(ptr llvm.Value, t types.Type) llvm.Value {
	return b.emitFixupMapsDepth(ptr, t, 0)
}

func (b *builder) emitFixupMapsDepth(ptr llvm.Value, t types.Type, depth int32) llvm.Value {
	st, ok := t.Underlying().(*types.Struct)
	if !ok || st == nil || depth > 10 {
		return ptr
	}
	slt := b.getLLVMType(t)
	ld := b.CreateLoad(slt, ptr, "fxld")
	tmp := b.CreateAlloca(slt, "fxtmp")
	b.CreateStore(ld, tmp)
	for i := 0; i < st.NumFields(); i++ {
		ft := st.Field(i).Type()
		if !typeNeedsCopy(ft) {
			continue
		}
		gep := b.CreateStructGEP(slt, tmp, i, "fxfg")
		switch fu := ft.Underlying().(type) {
		case *types.Map:
			oldMap := b.CreateLoad(b.dataPtrType, gep, "fxmap")
			newMap := b.createRuntimeCall("hashmapCopy", []llvm.Value{oldMap}, "fxhmc")
			b.CreateStore(newMap, gep)
		case *types.Struct:
			innerSlt := b.getLLVMType(ft)
			innerTmp := b.CreateAlloca(innerSlt, "fxit")
			innerVal := b.CreateLoad(innerSlt, gep, "fxst")
			b.CreateStore(innerVal, innerTmp)
			b.emitFixupMapsInlineDepth(innerTmp, ft, depth+1)
			b.CreateStore(b.CreateLoad(innerSlt, innerTmp, "fxis"), gep)
		case *types.Pointer:
			if innerSt, ok := fu.Elem().Underlying().(*types.Struct); ok && innerSt.NumFields() > 0 {
				ptrVal := b.CreateLoad(b.dataPtrType, gep, "fxpp")
				isNil := b.CreateICmp(llvm.IntEQ, ptrVal, llvm.ConstNull(b.dataPtrType), "fxnil")
				fn := b.GetInsertBlock().Parent()
				doBB := b.ctx.AddBasicBlock(fn, "fxdo")
				skBB := b.ctx.AddBasicBlock(fn, "fxsk")
				b.CreateCondBr(isNil, skBB, doBB)
				b.SetInsertPointAtEnd(doBB)
				b.emitFixupMapsDepth(ptrVal, fu.Elem(), depth+1)
				b.CreateBr(skBB)
				b.SetInsertPointAtEnd(skBB)
			}
		}
	}
	fixed := b.CreateLoad(slt, tmp, "fxld")
	b.CreateStore(fixed, ptr)
	return ptr
}

// emitFixupMapsInline fixes map fields in a struct stored at an alloca.
func (b *builder) emitFixupMapsInline(gep llvm.Value, t types.Type) {
	b.emitFixupMapsInlineDepth(gep, t, 0)
}

func (b *builder) emitFixupMapsInlineDepth(gep llvm.Value, t types.Type, depth int32) {
	st, ok := t.Underlying().(*types.Struct)
	if !ok || st == nil || depth > 10 {
		return
	}
	slt := b.getLLVMType(t)
	for i := 0; i < st.NumFields(); i++ {
		ft := st.Field(i).Type()
		if !typeNeedsCopy(ft) {
			continue
		}
		fgep := b.CreateStructGEP(slt, gep, i, "fxig")
		switch fu := ft.Underlying().(type) {
		case *types.Map:
			oldMap := b.CreateLoad(b.dataPtrType, fgep, "fxim")
			newMap := b.createRuntimeCall("hashmapCopy", []llvm.Value{oldMap}, "fxihc")
			b.CreateStore(newMap, fgep)
		case *types.Struct:
			b.emitFixupMapsInlineDepth(fgep, ft, depth+1)
		case *types.Pointer:
			if innerSt, ok := fu.Elem().Underlying().(*types.Struct); ok && innerSt.NumFields() > 0 {
				ptrVal := b.CreateLoad(b.dataPtrType, fgep, "fxip")
				isNil := b.CreateICmp(llvm.IntEQ, ptrVal, llvm.ConstNull(b.dataPtrType), "fxin")
				fn := b.GetInsertBlock().Parent()
				doBB := b.ctx.AddBasicBlock(fn, "fxid")
				skBB := b.ctx.AddBasicBlock(fn, "fxik")
				b.CreateCondBr(isNil, skBB, doBB)
				b.SetInsertPointAtEnd(doBB)
				b.emitFixupMapsDepth(ptrVal, fu.Elem(), depth+1)
				b.CreateBr(skBB)
				b.SetInsertPointAtEnd(skBB)
			}
		}
	}
}
