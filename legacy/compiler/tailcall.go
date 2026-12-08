// Self-tail calls: `return f(args)` where f is the enclosing function.
//
// The call is not a call. The argument values are bound to the parameters and
// control jumps back to the top of the body, so the stack depth does not grow
// with the recursion. Nothing else is rewritten: the named results are
// untouched, because the loop's terminating return writes them in the ordinary
// way.
//
// The frame is not released at the jump. Everything one iteration allocates
// lives until the function returns for real, so a body that allocates per
// iteration turns the stack saving into arena growth - a Schlemiel loop. That
// is the author's rule, stated in docs/language.md.
//
// The rewrite needs a jump target that is NOT the entry block, because the
// entry block binds the parameters from the caller's arguments. So the function
// gets one extra block ("tail") whose PHIs are the parameters: the entry block
// feeds the caller's values, each tail site feeds the new arguments. LLVM's
// -O2 merges the block away when nothing else branches to it.

package compiler

import (
	"golang.org/x/tools/go/ssa"
	"tinygo.org/x/go-llvm"
)

// selfTailCalls returns the calls in fn that are the whole operand of the
// return that follows them, where the callee is fn itself. It returns nil when
// the rewrite must not apply: a defer registers per iteration, and a jump would
// either run it repeatedly or never.
func selfTailCalls(fn *ssa.Function) map[*ssa.Call]bool {
	if fn == nil || len(fn.Blocks) == 0 {
		return nil
	}
	for _, blk := range fn.Blocks {
		for _, instr := range blk.Instrs {
			if _, isDefer := instr.(*ssa.Defer); isDefer {
				return nil
			}
		}
	}
	var out map[*ssa.Call]bool
	for _, blk := range fn.Blocks {
		n := len(blk.Instrs)
		if n < 2 {
			continue
		}
		ret, isRet := blk.Instrs[n-1].(*ssa.Return)
		if !isRet || len(ret.Results) == 0 {
			continue
		}
		// The call is the last instruction that is not a store of its own
		// result: `return f(x)` lifts to `t = call f(x); r = t; return r` when
		// the named result is addressable, and to `t = call f(x); return t`
		// when it is not. Both are tail calls.
		j := n - 2
		for j >= 0 {
			if _, isStore := blk.Instrs[j].(*ssa.Store); isStore {
				j--
				continue
			}
			if _, isDbg := blk.Instrs[j].(*ssa.DebugRef); isDbg {
				j--
				continue
			}
			break
		}
		if j < 0 {
			continue
		}
		call, isCall := blk.Instrs[j].(*ssa.Call)
		if !isCall {
			continue
		}
		if call.Common().StaticCallee() != fn {
			continue
		}
		// Every instruction between the call and the return must store the
		// call's own value, and the return must hand back the call or the
		// slots those stores filled.
		stored := make(map[ssa.Value]bool)
		ok := true
		for k := j + 1; k < n-1; k++ {
			if _, isDbg := blk.Instrs[k].(*ssa.DebugRef); isDbg {
				continue
			}
			st, isStore := blk.Instrs[k].(*ssa.Store)
			if !isStore || st.Val != ssa.Value(call) {
				ok = false
				break
			}
			stored[st.Addr] = true
		}
		if !ok {
			continue
		}
		for _, r := range ret.Results {
			if r != ssa.Value(call) && !stored[r] {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		if out == nil {
			out = make(map[*ssa.Call]bool)
		}
		out[call] = true
	}
	return out
}

// tailBlock creates the jump target. The parameter PHIs cannot be made here:
// the prologue still has to run, and it USES the parameters (the sovereign
// arena acquisition takes the receiver), so a PHI installed before it would be
// used from the entry block, which it does not dominate. tailEnter installs
// them once the prologue is complete.
func (b *builder) tailBlock() {
	b.tailBody = b.ctx.AddBasicBlock(b.llvmFn, "tail")
}

// tailEnter closes the prologue with a branch to the jump target and turns the
// parameters into PHIs there: the entry block feeds the values the prologue
// left, and each tail site feeds the new arguments.
func (b *builder) tailEnter(entryBlock llvm.BasicBlock) {
	b.CreateBr(b.tailBody)
	b.SetInsertPointAtEnd(b.tailBody)
	b.tailPhis = make([]llvm.Value, len(b.fn.Params))
	for i, param := range b.fn.Params {
		v := b.locals[param]
		if v.IsNil() {
			b.tailPhis[i] = llvm.Value{}
			continue
		}
		phi := b.CreatePHI(v.Type(), param.Name())
		phi.AddIncoming([]llvm.Value{v}, []llvm.BasicBlock{entryBlock})
		b.locals[param] = phi
		b.tailPhis[i] = phi
	}
}

// tailJump binds the call's arguments to the parameter PHIs and branches to the
// body. The return that follows the call emits nothing: the loop's terminating
// return is the one that produces the results.
func (b *builder) tailJump(call *ssa.Call) {
	from := b.GetInsertBlock()
	for i, arg := range call.Common().Args {
		if i >= len(b.tailPhis) {
			break
		}
		v := b.getValue(arg, getPos(arg))
		if v.IsNil() {
			continue
		}
		b.tailPhis[i].AddIncoming([]llvm.Value{v}, []llvm.BasicBlock{from})
	}
	b.CreateBr(b.tailBody)
}
