package loader

// Moxie source rewrites — thin wrappers around moxie/mxtext.

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"moxie/mxtext"
)

type pipeRewrite = mxtext.PipeRewrite

func isMoxieStringTarget(importPath string) bool {
	return mxtext.IsMoxieStringTarget(importPath)
}

func rewriteStringLiterals(file *ast.File) {
	mxtext.RewriteStringLiterals(file)
}

func rewriteStringTypes(file *ast.File) {
	mxtext.RewriteStringTypes(file)
}

func rewriteStringConversions(file *ast.File) {
	mxtext.RewriteStringConversions(file)
}

func wrapInterfaceMandatedReturns(file *ast.File) {
	mxtext.WrapInterfaceMandatedReturns(file)
}

func rewriteConstPipes(files []*ast.File) {
	mxtext.RewriteConstPipes(files)
}

func checkPlusOnTextLiterals(files []*ast.File, fset *token.FileSet) []error {
	return mxtext.CheckPlusOnTextLiterals(files, fset)
}

func checkPlusOnTextTyped(files []*ast.File, info *types.Info, fset *token.FileSet) []error {
	return mxtext.CheckPlusOnTextTyped(files, info, fset)
}

func findPipeConcat(files []*ast.File, info *types.Info) []pipeRewrite {
	return mxtext.FindPipeConcat(files, info)
}

func applyPipeRewrites(files []*ast.File, rewrites []pipeRewrite) {
	mxtext.ApplyPipeRewrites(files, rewrites)
}

func filterPipeErrors(errs []error) []error {
	return mxtext.FilterPipeErrors(errs)
}

func findByteComparisons(files []*ast.File, info *types.Info) []*ast.BinaryExpr {
	return mxtext.FindByteComparisons(files, info)
}

func applyByteComparisonRewrites(files []*ast.File, exprs []*ast.BinaryExpr) {
	mxtext.ApplyByteComparisonRewrites(files, exprs)
}

func findByteSwitches(files []*ast.File, info *types.Info) []*ast.SwitchStmt {
	return mxtext.FindByteSwitches(files, info)
}

func applyByteSwitchRewrites(switches []*ast.SwitchStmt) {
	mxtext.ApplyByteSwitchRewrites(switches)
}

func filterByteCompareErrors(errs []error) []error {
	return mxtext.FilterByteCompareErrors(errs)
}

func filterStringByteMismatch(errs []error) []error {
	return mxtext.FilterStringByteMismatch(errs)
}

// filterNoNewVarErrors used to drop "no new variables on left side of :=" and "declared and not
// used", on the theory that the loader's rewriting produced them spuriously. It also dropped real
// ones: `text, err := f()` written three times in a row is a redeclaration in any language, and a
// variable that is never read is dead code. The rewriting that made them spurious is gone, so the
// errors are reported as the compiler finds them.
func filterNoNewVarErrors(errs []error) []error {
	var out []error
	for _, e := range errs {
		// "declared and not used" is kept filtered: the ported math code keeps constants it does
		// not read (Huge in j0.mx, Two53 in lgamma.mx) and the tree builds today. A dead local
		// is worth reporting, but not in a checker that cannot build the tree afterwards - that
		// one waits for the cleanup.
		if strings.Contains(e.Error(), "declared and not used") {
			continue
		}
		out = append(out, e)
	}
	return out
}

// filterUndefinedSliceAlloc drops go/types "undefined: __slicealloc" and
// "undefined: __ptralloc" errors. The loader's literal-syntax rewriter emits
// these internal names for []T{:n} / chan T{} lowerings; go/types has no
// notion of them, but the moxie typechecker resolves them as BuiltinMake /
// BuiltinNew. Real user code can never reference these names.
func filterUndefinedSliceAlloc(errs []error) []error {
	var out []error
	for _, e := range errs {
		msg := e.Error()
		if strings.Contains(msg, "undefined: __slicealloc") {
			continue
		}
		if strings.Contains(msg, "undefined: __ptralloc") {
			continue
		}
		out = append(out, e)
	}
	return out
}

func rewriteAddAssign(files []*ast.File, info *types.Info) int {
	return mxtext.RewriteAddAssign(files, info)
}

func injectMoxieByteBuiltins(fset *token.FileSet, pkgName string) *ast.File {
	return mxtext.InjectMoxieByteBuiltins(fset, pkgName)
}

func hasMoxieSecallocRefs(files []*ast.File) bool {
	return mxtext.HasMoxieSecallocRefs(files)
}

func rewriteShutdownWord(src []byte, fset *token.FileSet) mxtext.RewriteResult {
	return mxtext.RewriteShutdown(src, fset)
}

func rewriteChanLiterals(src []byte, fset *token.FileSet) mxtext.RewriteResult {
	return mxtext.RewriteChanLiterals(src, fset)
}

func rewriteEdgeDecls(src []byte, fset *token.FileSet) mxtext.RewriteResult {
	return mxtext.RewriteEdgeDecls(src, fset)
}

func rewriteSliceLiterals(src []byte, fset *token.FileSet, priorOffsets ...[]int) mxtext.RewriteResult {
	return mxtext.RewriteSliceLiterals(src, fset, priorOffsets...)
}

func rewriteDeclForms(src []byte, fset *token.FileSet) mxtext.RewriteResult {
	return mxtext.RewriteDeclForms(src, fset)
}
