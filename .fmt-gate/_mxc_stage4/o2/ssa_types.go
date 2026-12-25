package main

import (
	"moxieout/moxierun"
	"unsafe"

	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxielang.dev/pkg/types"
)

type SelectDir int32

var SelectDirRecv SelectDir = 0

var SelectDirSend SelectDir = 1

type SSAOp int32

const (
	OpIllegal SSAOp = 0
	OpAdd           = SSAOp(1)
	OpSub           = SSAOp(2)
	OpMul           = SSAOp(3)
	OpQuo           = SSAOp(4)
	OpRem           = SSAOp(5)
	OpAnd           = SSAOp(6)
	OpXor           = SSAOp(7)
	OpShl           = SSAOp(8)
	OpShr           = SSAOp(9)
	OpOr            = SSAOp(10)
	OpAndNot        = SSAOp(11)
	OpLand          = SSAOp(12)
	OpLor           = SSAOp(13)
	OpArrow         = SSAOp(14)
	OpNot           = SSAOp(15)
	OpEql           = SSAOp(16)
	OpNeq           = SSAOp(17)
	OpLss           = SSAOp(18)
	OpLeq           = SSAOp(19)
	OpGtr           = SSAOp(20)
	OpGeq           = SSAOp(21)
)

func (op SSAOp) String() (s string) {
	switch op {
	case OpAdd:
		return string(moxierun.Lit("+"))
	case OpSub:
		return string(moxierun.Lit("-"))
	case OpMul:
		return string(moxierun.Lit("*"))
	case OpQuo:
		return string(moxierun.Lit("/"))
	case OpRem:
		return string(moxierun.Lit("%"))
	case OpAnd:
		return string(moxierun.Lit("&"))
	case OpXor:
		return string(moxierun.Lit("^"))
	case OpOr:
		return string(moxierun.Lit("|"))
	case OpShl:
		return string(moxierun.Lit("<<"))
	case OpShr:
		return string(moxierun.Lit(">>"))
	case OpAndNot:
		return string(moxierun.Lit("&^"))
	case OpLand:
		return string(moxierun.Lit("&&"))
	case OpLor:
		return string(moxierun.Lit("||"))
	case OpArrow:
		return string(moxierun.Lit("<-"))
	case OpNot:
		return string(moxierun.Lit("!"))
	case OpEql:
		return string(moxierun.Lit("=="))
	case OpNeq:
		return string(moxierun.Lit("!="))
	case OpLss:
		return string(moxierun.Lit("<"))
	case OpLeq:
		return string(moxierun.Lit("<="))
	case OpGtr:
		return string(moxierun.Lit(">"))
	case OpGeq:
		return string(moxierun.Lit(">="))
	}
	return string(moxierun.Lit("?"))
}

func ssaConstString(val types.ConstVal) (s []byte) {
	if val == nil {
		return moxierun.Lit("nil")
	}
	return []byte(types.ConstText(val))
}

const (
	ValKindNone    int32 = 1000 + 0
	ValKindConst         = int32(1000 + 1)
	ValKindBuiltin       = int32(1000 + 2)
	ValKindParam         = int32(1000 + 3)
	ValKindGlobal        = int32(1000 + 4)
	ValKindFreeVar       = int32(1000 + 5)
	ValKindFunc          = int32(1000 + 6)
)

type SSAValue struct {
	p unsafe.Pointer
}

func ssaMake(p unsafe.Pointer) (v SSAValue) { return SSAValue{p: p} }

func ssaTag(p unsafe.Pointer, kind int32) (v SSAValue) {
	(*ssaInstr)(p).kind = kind
	return SSAValue{p: p}
}

func ssaIsNil(v SSAValue) (ok bool) { return v.p == nil }

func ssaKind(v SSAValue) (k int32) {
	if v.p == nil {
		return ValKindNone
	}
	return *(*int32)(v.p)
}

func ssaIsVal(v SSAValue, k int32) (ok bool) {
	return v.p != nil && *(*int32)(v.p) == k
}

func asSSAConst(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, ValKindConst) {
		return v.p
	}
	return nil
}

func asSSABuiltin(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, ValKindBuiltin) {
		return v.p
	}
	return nil
}

func asSSAParameter(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, ValKindParam) {
		return v.p
	}
	return nil
}

func asSSAGlobal(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, ValKindGlobal) {
		return v.p
	}
	return nil
}

func asSSAFreeVar(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, ValKindFreeVar) {
		return v.p
	}
	return nil
}

func asSSAFunction(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, ValKindFunc) {
		return v.p
	}
	return nil
}

func asSSAAlloc(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrAlloc) {
		return v.p
	}
	return nil
}

func asSSAPhi(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrPhi) {
		return v.p
	}
	return nil
}

func asSSACall(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrCall) {
		return v.p
	}
	return nil
}

func asSSABinOp(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrBinOp) {
		return v.p
	}
	return nil
}

func asSSAUnOp(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrUnOp) {
		return v.p
	}
	return nil
}

func asSSAChangeType(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrChangeType) {
		return v.p
	}
	return nil
}

func asSSAConvert(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrConvert) {
		return v.p
	}
	return nil
}

func asSSAFieldAddr(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrFieldAddr) {
		return v.p
	}
	return nil
}

func asSSAIndexAddr(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrIndexAddr) {
		return v.p
	}
	return nil
}

func asSSARange(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrRange) {
		return v.p
	}
	return nil
}

func asSSANext(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrNext) {
		return v.p
	}
	return nil
}

func asSSASlice(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrSlice) {
		return v.p
	}
	return nil
}

func asSSAMakeSlice(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrMakeSlice) {
		return v.p
	}
	return nil
}

func asSSAMakeInterface(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrMakeInterface) {
		return v.p
	}
	return nil
}

func asSSAMakeClosure(v SSAValue) (p unsafe.Pointer) {
	if ssaIsVal(v, instrMakeClosure) {
		return v.p
	}
	return nil
}

func instrCarriesType(k int32) (ok bool) {
	switch k {
	case instrJump, instrIf, instrReturn, instrRunDefers, instrPanic, instrDefer, instrSend, instrCoverHit, instrConstMemCpy, instrStore, instrMapUpdate:
		return false
	}
	return true
}

func ssaTypeOf(v SSAValue) (t types.Type) {
	switch ssaKind(v) {
	case ValKindConst:
		return (*SSAConst)(v.p).typ
	case ValKindBuiltin:
		return nil
	case ValKindParam:
		return (*SSAParameter)(v.p).typ
	case ValKindGlobal:
		return (*SSAGlobal)(v.p).typ
	case ValKindFreeVar:
		return (*SSAFreeVar)(v.p).typ
	case ValKindFunc:
		return func() types.Type {
			__moxie_recv := (*SSAFunction)(v.p)
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()
	}
	if v.p == nil {
		return nil
	}
	return (*ssaRegister)(v.p).typ
}

func ssaNameOf(v SSAValue) (s []byte) {
	switch ssaKind(v) {
	case ValKindConst:
		return []byte(ssaConstString((*SSAConst)(v.p).val))
	case ValKindBuiltin:
		return []byte((*SSABuiltin)(v.p).name)
	case ValKindParam:
		return []byte((*SSAParameter)(v.p).name)
	case ValKindGlobal:
		return []byte((*SSAGlobal)(v.p).name)
	case ValKindFreeVar:
		return []byte((*SSAFreeVar)(v.p).name)
	case ValKindFunc:
		return []byte((*SSAFunction)(v.p).name)
	}
	if v.p == nil {
		return moxierun.Lit("")
	}
	return []byte((*ssaRegister)(v.p).name)
}

func ssaStringOf(v SSAValue) (s []byte) {
	switch ssaKind(v) {
	case ValKindConst:
		return []byte(ssaConstString((*SSAConst)(v.p).val))
	case ValKindBuiltin:
		return []byte((*SSABuiltin)(v.p).name)
	case ValKindParam:
		return []byte((*SSAParameter)(v.p).name)
	case ValKindGlobal:
		g := (*SSAGlobal)(v.p)
		return []byte(moxierun.ConcatN([][]byte{[]byte(g.pkg.Pkg.Path), moxierun.Lit("."), []byte(g.name)}))
	case ValKindFreeVar:
		return []byte((*SSAFreeVar)(v.p).name)
	case ValKindFunc:
		return []byte((*SSAFunction)(v.p).name)
	}
	if v.p == nil {
		return moxierun.Lit("")
	}
	return []byte((*ssaRegister)(v.p).name)
}

func (v *SSAValue) SSAType() (t types.Type) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAValue).SSAType called on nil"))
	}
	return ssaTypeOf(v.self())
}

func (v *SSAValue) SSAName() (s []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAValue).SSAName called on nil"))
	}
	return []byte(ssaNameOf(v.self()))
}

func (v SSAValue) String() (s string) { return string(ssaStringOf(v.self())) }

func (v *SSAValue) self() (x SSAValue) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAValue).self called on nil"))
	}
	if v == nil {
		return SSAValue{}
	}
	return *v
}

type SSAInstruction struct {
	kind int32
	ptr  unsafe.Pointer
}

const (
	instrNone          int32 = 0
	instrAlloc               = int32(1)
	instrPhi                 = int32(2)
	instrCall                = int32(3)
	instrBinOp               = int32(4)
	instrUnOp                = int32(5)
	instrChangeType          = int32(6)
	instrTypeDesc            = int32(7)
	instrConvert             = int32(8)
	instrMakeInterface       = int32(9)
	instrInvoke              = int32(10)
	instrMakeClosure         = int32(11)
	instrMakeMap             = int32(12)
	instrMakeEdge            = int32(13)
	instrMakeChan            = int32(14)
	instrMakeSlice           = int32(15)
	instrConstMemCpy         = int32(16)
	instrSlice               = int32(17)
	instrFieldAddr           = int32(18)
	instrIndexAddr           = int32(19)
	instrLookup              = int32(20)
	instrRange               = int32(21)
	instrNext                = int32(22)
	instrTypeAssert          = int32(23)
	instrExtract             = int32(24)
	instrCoverHit            = int32(25)
	instrJump                = int32(26)
	instrIf                  = int32(27)
	instrReturn              = int32(28)
	instrRunDefers           = int32(29)
	instrPanic               = int32(30)
	instrDefer               = int32(31)
	instrSend                = int32(32)
	instrStore               = int32(33)
	instrMapUpdate           = int32(34)
	instrRootLoad            = int32(35)
	instrSelect              = int32(36)
)

func (v *SSAAlloc) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAAlloc).toInstr called on nil"))
	}
	out.kind = instrAlloc
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAPhi) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPhi).toInstr called on nil"))
	}
	out.kind = instrPhi
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSACall) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSACall).toInstr called on nil"))
	}
	out.kind = instrCall
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSABinOp) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSABinOp).toInstr called on nil"))
	}
	out.kind = instrBinOp
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAUnOp) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAUnOp).toInstr called on nil"))
	}
	out.kind = instrUnOp
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAChangeType) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAChangeType).toInstr called on nil"))
	}
	out.kind = instrChangeType
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSATypeDesc) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSATypeDesc).toInstr called on nil"))
	}
	out.kind = instrTypeDesc
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAConvert) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAConvert).toInstr called on nil"))
	}
	out.kind = instrConvert
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAMakeInterface) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAMakeInterface).toInstr called on nil"))
	}
	out.kind = instrMakeInterface
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAInvoke) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAInvoke).toInstr called on nil"))
	}
	out.kind = instrInvoke
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAMakeClosure) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAMakeClosure).toInstr called on nil"))
	}
	out.kind = instrMakeClosure
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAMakeMap) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAMakeMap).toInstr called on nil"))
	}
	out.kind = instrMakeMap
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAMakeEdge) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAMakeEdge).toInstr called on nil"))
	}
	out.kind = instrMakeEdge
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAMakeChan) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAMakeChan).toInstr called on nil"))
	}
	out.kind = instrMakeChan
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAMakeSlice) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAMakeSlice).toInstr called on nil"))
	}
	out.kind = instrMakeSlice
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAConstMemCpy) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAConstMemCpy).toInstr called on nil"))
	}
	out.kind = instrConstMemCpy
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSASlice) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSASlice).toInstr called on nil"))
	}
	out.kind = instrSlice
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAFieldAddr) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFieldAddr).toInstr called on nil"))
	}
	out.kind = instrFieldAddr
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAIndexAddr) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAIndexAddr).toInstr called on nil"))
	}
	out.kind = instrIndexAddr
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSALookup) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSALookup).toInstr called on nil"))
	}
	out.kind = instrLookup
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSARange) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSARange).toInstr called on nil"))
	}
	out.kind = instrRange
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSANext) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSANext).toInstr called on nil"))
	}
	out.kind = instrNext
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSATypeAssert) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSATypeAssert).toInstr called on nil"))
	}
	out.kind = instrTypeAssert
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAExtract) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAExtract).toInstr called on nil"))
	}
	out.kind = instrExtract
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSACoverHit) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSACoverHit).toInstr called on nil"))
	}
	out.kind = instrCoverHit
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAJump) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAJump).toInstr called on nil"))
	}
	out.kind = instrJump
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAIf) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAIf).toInstr called on nil"))
	}
	out.kind = instrIf
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAReturn) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAReturn).toInstr called on nil"))
	}
	out.kind = instrReturn
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSARunDefers) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSARunDefers).toInstr called on nil"))
	}
	out.kind = instrRunDefers
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAPanic) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPanic).toInstr called on nil"))
	}
	out.kind = instrPanic
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSADefer) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSADefer).toInstr called on nil"))
	}
	out.kind = instrDefer
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSASend) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSASend).toInstr called on nil"))
	}
	out.kind = instrSend
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAStore) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAStore).toInstr called on nil"))
	}
	out.kind = instrStore
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSAMapUpdate) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAMapUpdate).toInstr called on nil"))
	}
	out.kind = instrMapUpdate
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSARootLoad) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSARootLoad).toInstr called on nil"))
	}
	out.kind = instrRootLoad
	out.ptr = unsafe.Pointer(v)
	return
}

func (v *SSASelect) toInstr() (out SSAInstruction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSASelect).toInstr called on nil"))
	}
	out.kind = instrSelect
	out.ptr = unsafe.Pointer(v)
	return
}

func asAlloc(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrAlloc {
		return nil
	}
	return i.ptr
}

func asPhi(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrPhi {
		return nil
	}
	return i.ptr
}

func asCall(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrCall {
		return nil
	}
	return i.ptr
}

func asBinOp(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrBinOp {
		return nil
	}
	return i.ptr
}

func asUnOp(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrUnOp {
		return nil
	}
	return i.ptr
}

func asChangeType(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrChangeType {
		return nil
	}
	return i.ptr
}

func asTypeDesc(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrTypeDesc {
		return nil
	}
	return i.ptr
}

func asConvert(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrConvert {
		return nil
	}
	return i.ptr
}

func asMakeInterface(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrMakeInterface {
		return nil
	}
	return i.ptr
}

func asInvoke(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrInvoke {
		return nil
	}
	return i.ptr
}

func asMakeClosure(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrMakeClosure {
		return nil
	}
	return i.ptr
}

func asMakeMap(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrMakeMap {
		return nil
	}
	return i.ptr
}

func asMakeEdge(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrMakeEdge {
		return nil
	}
	return i.ptr
}

func asMakeChan(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrMakeChan {
		return nil
	}
	return i.ptr
}

func asMakeSlice(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrMakeSlice {
		return nil
	}
	return i.ptr
}

func asConstMemCpy(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrConstMemCpy {
		return nil
	}
	return i.ptr
}

func asSlice(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrSlice {
		return nil
	}
	return i.ptr
}

func asFieldAddr(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrFieldAddr {
		return nil
	}
	return i.ptr
}

func asIndexAddr(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrIndexAddr {
		return nil
	}
	return i.ptr
}

func asLookup(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrLookup {
		return nil
	}
	return i.ptr
}

func asRange(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrRange {
		return nil
	}
	return i.ptr
}

func asNext(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrNext {
		return nil
	}
	return i.ptr
}

func asTypeAssert(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrTypeAssert {
		return nil
	}
	return i.ptr
}

func asExtract(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrExtract {
		return nil
	}
	return i.ptr
}

func asCoverHit(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrCoverHit {
		return nil
	}
	return i.ptr
}

func asJump(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrJump {
		return nil
	}
	return i.ptr
}

func asIf(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrIf {
		return nil
	}
	return i.ptr
}

func asReturn(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrReturn {
		return nil
	}
	return i.ptr
}

func asRunDefers(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrRunDefers {
		return nil
	}
	return i.ptr
}

func asPanic(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrPanic {
		return nil
	}
	return i.ptr
}

func asDefer(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrDefer {
		return nil
	}
	return i.ptr
}

func asSend(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrSend {
		return nil
	}
	return i.ptr
}

func asStore(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrStore {
		return nil
	}
	return i.ptr
}

func asMapUpdate(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrMapUpdate {
		return nil
	}
	return i.ptr
}

func asRootLoad(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrRootLoad {
		return nil
	}
	return i.ptr
}

func asSelect(i SSAInstruction) (x unsafe.Pointer) {
	if i.kind != instrSelect {
		return nil
	}
	return i.ptr
}

type SSAMember struct {
	kind int32
	fn   *SSAFunction
	glob *SSAGlobal
	typ  *SSAType_
	cst  *SSANamedConst
}

const (
	memNone   int32 = 0
	memFunc         = int32(1)
	memGlobal       = int32(2)
	memType         = int32(3)
	memConst        = int32(4)
)

func newMemberFunc(f *SSAFunction) (m SSAMember) {
	m.kind = memFunc
	m.fn = f
	return
}

func newMemberGlobal(g *SSAGlobal) (m SSAMember) {
	m.kind = memGlobal
	m.glob = g
	return
}

func newMemberType(t *SSAType_) (m SSAMember) {
	m.kind = memType
	m.typ = t
	return
}

func newMemberConst(c *SSANamedConst) (m SSAMember) {
	m.kind = memConst
	m.cst = c
	return
}

func memberIsNone(m SSAMember) (ok bool) { return m.kind == memNone }

func memberFunc(m SSAMember) (p unsafe.Pointer) {
	if m.kind == memFunc {
		return unsafe.Pointer(m.fn)
	}
	return nil
}

func memberGlobal(m SSAMember) (p unsafe.Pointer) {
	if m.kind == memGlobal {
		return unsafe.Pointer(m.glob)
	}
	return nil
}

func memberConst(m SSAMember) (c *SSANamedConst) {
	if m.kind == memConst {
		return m.cst
	}
	return nil
}

type SSAProgram struct {
	imported pkgByStr
}

func NewSSAProgram() (s *SSAProgram) {
	return &SSAProgram{imported: pkgByStr{}}
}

func (prog *SSAProgram) ImportedPackage(path []byte) (s unsafe.Pointer) {
	if prog == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAProgram).ImportedPackage called on nil"))
	}
	return unsafe.Pointer(prog.imported.get([]byte(path)))
}

func (prog *SSAProgram) release() {
	if prog == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAProgram).release called on nil"))
	}
	prog.imported.clear()
}

type memberByStr struct {
	idx  mxutil.StrTab
	keys [][]byte
	vals []SSAMember
	n    int32
}

func (t *memberByStr) slotOf(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).slotOf called on nil"))
	}
	if v, ok := t.idx.Get([]byte(k)); ok {
		return v
	}
	return -1
}

func (t *memberByStr) set(k []byte, m SSAMember) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growMembers(&t.vals, m)
			growStrings(&t.keys, []byte(k))
		} else {
			t.vals[t.n] = m
			t.keys[t.n] = k
		}
		t.n++
		return
	}
	t.vals[slot] = m
	t.keys[slot] = k
}

func (t *memberByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).len called on nil"))
	}
	return t.idx.Len()
}

func (t *memberByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.keys = nil
	t.vals = nil
	t.n = 0
}

func (t *memberByStr) funcOf(k []byte) (p unsafe.Pointer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).funcOf called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		return memberFunc(t.vals[slot])
	}
	return nil
}

func (t *memberByStr) globalOf(k []byte) (p unsafe.Pointer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).globalOf called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		return memberGlobal(t.vals[slot])
	}
	return nil
}

func (t *memberByStr) constOf(k []byte) (c *SSANamedConst) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).constOf called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		return memberConst(t.vals[slot])
	}
	return nil
}

func (t *memberByStr) isNone(k []byte) (none bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*memberByStr).isNone called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		return memberIsNone(t.vals[slot])
	}
	return true
}

type SSAPackage struct {
	Prog             *SSAProgram
	Pkg              *types.TCPackage
	Members          memberByStr
	ImportNames      [][]byte
	wasmSpawnTargets []*wasmSpawnTarget
	wasmSpawnIndex   mxutil.StrTab
	b                *ssaPkgBuilder
}

func (p *SSAPackage) HasBody(name []byte) (ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPackage).HasBody called on nil"))
	}
	if f := (*SSAFunction)(p.Func([]byte(name))); f != nil && f.Blocks != nil {
		return true
	}
	if p.b == nil {
		return false
	}
	if p.b.funcDecls.get([]byte(name)) != nil {
		return true
	}
	return p.b.hasBody.has([]byte(name))
}

func (p *SSAPackage) BuildBody(name []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPackage).BuildBody called on nil"))
	}
	if p.b != nil {

		types.SetTypeArena(cctx.compileArena)
		defer types.SetTypeArena(nil)
		p.b.buildBody([]byte(name))
	}
}

func badMemberName(name []byte) (bad bool) {
	for i := int32(0); i < int32(int32(len(name))); i++ {
		if name[i] < 0x20 || name[i] == 0x7f {
			return true
		}
	}
	return false
}

var durableMemberNames = true

func (p *SSAPackage) SetMember(name []byte, m SSAMember) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPackage).SetMember called on nil"))
	}
	if badMemberName([]byte(name)) {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("BADNAME pkg="), []byte(p.Pkg.Path), moxierun.Lit(" len="), []byte(mxutil.SimpleItoa(int32(int32(len(name))))), moxierun.Lit(" v="), []byte(name), moxierun.Lit("\n")}))
	}

	if !durableMemberNames || cctx == nil || cctx.compileArena == nil {
		p.Members.set([]byte(name), m)
		return
	}
	saveNm := durableBegin()
	_ = saveNm
	dn := []byte(copyStr([]byte(name)))
	_ = dn
	p.Members.set([]byte(dn), m)

	if mf := (*SSAFunction)(memberFunc(m)); mf != nil {
		mf.name = []byte(dn)
	} else if mg := (*SSAGlobal)(memberGlobal(m)); mg != nil {
		mg.name = []byte(dn)
	}
	durableEnd(saveNm)
}

func (p *SSAPackage) Func(name []byte) (s unsafe.Pointer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPackage).Func called on nil"))
	}
	return p.Members.funcOf([]byte(name))
}

func (p *SSAPackage) ExternalFunc(name []byte, sig *types.Signature) (s unsafe.Pointer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPackage).ExternalFunc called on nil"))
	}
	if existing := (*SSAFunction)(p.Func([]byte(name))); existing != nil {
		return unsafe.Pointer(existing)
	}

	saveDurable := durableBegin()
	_ = saveDurable
	fn := &SSAFunction{kind: ValKindFunc, name: []byte(name), Signature: sig, Pkg: p, Prog: p.Prog}
	_ = fn
	p.SetMember([]byte(name), newMemberFunc(fn))
	durableEnd(saveDurable)
	return unsafe.Pointer(fn)
}

func (p *SSAPackage) release() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAPackage).release called on nil"))
	}
	for msi := int32(0); msi < p.Members.n; msi++ {
		m := p.Members.vals[msi]
		_ = m
		if fn := (*SSAFunction)(memberFunc(m)); fn != nil {

			for _, b := range fn.Blocks {
				_ = b
				for _, instr := range b.Instrs {
					_ = instr
				}
			}
			for _, l := range fn.Locals {
				_ = l
			}
			for _, a := range fn.AnonFuncs {
				_ = a
			}
			for _, pm := range fn.Params {
				_ = pm
			}
			for _, fv := range fn.FreeVars {
				_ = fv
			}
		}
	}
}

type SSAFunction struct {
	kind           int32
	name           []byte
	object         *types.TCFunc
	Signature      *types.Signature
	pos            int32
	Synthetic      []byte
	externalSymbol []byte
	isExternC      bool
	Pkg            *SSAPackage
	Prog           *SSAProgram
	Params         []*SSAParameter
	FreeVars       []*SSAFreeVar
	Locals         []*SSAAlloc
	Blocks         []*SSABasicBlock
	AnonFuncs      []*SSAFunction
	NamedResults   []*SSAAlloc
	Recover        *SSABasicBlock
	parent         *SSAFunction
}

func (f *SSAFunction) SSAName() (s []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFunction).SSAName called on nil"))
	}
	return []byte(f.name)
}

func (f SSAFunction) String() (s string) { return string(f.name) }

func (f *SSAFunction) SSAType() (t types.Type) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFunction).SSAType called on nil"))
	}
	if f == nil || f.Signature == nil {
		return nil
	}
	return f.Signature.Type()
}

func (f *SSAFunction) SSAParent() (s *SSAFunction) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFunction).SSAParent called on nil"))
	}
	return f.parent
}

func (f *SSAFunction) SSAPos() (n int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFunction).SSAPos called on nil"))
	}
	return f.pos
}

type SSABasicBlock struct {
	Index   int32
	Comment []byte
	Line    int32
	parent  *SSAFunction
	Instrs  []SSAInstruction
	Preds   []*SSABasicBlock
	Succs   []*SSABasicBlock
}

func (b *SSABasicBlock) Parent() (s *SSAFunction) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSABasicBlock).Parent called on nil"))
	}
	return b.parent
}

func NewSSABasicBlock(parent *SSAFunction, comment []byte) (s unsafe.Pointer) {
	b := &SSABasicBlock{Index: int32(len(parent.Blocks)), Comment: []byte(comment), parent: parent}
	_ = b
	growBlocks(&parent.Blocks, b)
	return unsafe.Pointer(b)
}

type ssaRegister struct {
	ssaInstr
	name []byte
	typ  types.Type
	pos  int32
}

func (r *ssaRegister) SSAName() (s []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaRegister).SSAName called on nil"))
	}
	return []byte(r.name)
}

func (r *ssaRegister) SSAType() (t types.Type) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaRegister).SSAType called on nil"))
	}
	if r == nil {
		return nil
	}
	return r.typ
}

func (r *ssaRegister) SSAPos() (n int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaRegister).SSAPos called on nil"))
	}
	return r.pos
}

func (r *ssaRegister) SSAParent() (s *SSAFunction) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaRegister).SSAParent called on nil"))
	}
	if r.block != nil {
		return r.block.parent
	}
	return nil
}

func (r ssaRegister) String() (s string) { return string(r.name) }

type ssaInstr struct {
	kind  int32
	block *SSABasicBlock
}

func asHead(i SSAInstruction) (x unsafe.Pointer) { return i.ptr }

func setInstrBlock(instr SSAInstruction, b *SSABasicBlock) {
	n := (*ssaInstr)(asHead(instr))
	_ = n
	n.block = b
}

type SSAGlobal struct {
	kind   int32
	name   []byte
	object *types.TCVar
	typ    types.Type
	pos    int32
	pkg    *SSAPackage
}

func (g *SSAGlobal) SSAName() (s []byte) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAGlobal).SSAName called on nil"))
	}
	return []byte(g.name)
}

func (g SSAGlobal) String() (s string) {
	return string(moxierun.ConcatN([][]byte{[]byte(g.pkg.Pkg.Path), moxierun.Lit("."), []byte(g.name)}))
}

func (g *SSAGlobal) SSAType() (t types.Type) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAGlobal).SSAType called on nil"))
	}
	if g == nil {
		return nil
	}
	return g.typ
}

func (g *SSAGlobal) SSAParent() (s *SSAFunction) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAGlobal).SSAParent called on nil"))
	}
	return nil
}

func (g *SSAGlobal) SSAPos() (n int32) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAGlobal).SSAPos called on nil"))
	}
	return g.pos
}

type SSAType_ struct {
	object *types.TypeName
	pkg    *SSAPackage
}

type SSANamedConst struct {
	object *types.TCConst
	Value  *SSAConst
	pkg    *SSAPackage
}

type SSAParameter struct {
	kind   int32
	name   []byte
	object *types.TCVar
	typ    types.Type
	pos    int32
	parent *SSAFunction
}

func (p *SSAParameter) SSAName() (s []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAParameter).SSAName called on nil"))
	}
	return []byte(p.name)
}

func (p SSAParameter) String() (s string) { return string(p.name) }

func (p *SSAParameter) SSAType() (t types.Type) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAParameter).SSAType called on nil"))
	}
	if p == nil {
		return nil
	}
	return p.typ
}

func (p *SSAParameter) SSAParent() (s *SSAFunction) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAParameter).SSAParent called on nil"))
	}
	return p.parent
}

func (p *SSAParameter) SSAPos() (n int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAParameter).SSAPos called on nil"))
	}
	return p.pos
}

type SSAFreeVar struct {
	kind   int32
	name   []byte
	typ    types.Type
	pos    int32
	parent *SSAFunction
}

func (v *SSAFreeVar) SSAName() (s []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFreeVar).SSAName called on nil"))
	}
	return []byte(v.name)
}

func (v SSAFreeVar) String() (s string) { return string(v.name) }

func (v *SSAFreeVar) SSAType() (t types.Type) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFreeVar).SSAType called on nil"))
	}
	if v == nil {
		return nil
	}
	return v.typ
}

func (v *SSAFreeVar) SSAParent() (s *SSAFunction) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFreeVar).SSAParent called on nil"))
	}
	return v.parent
}

func (v *SSAFreeVar) SSAPos() (n int32) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAFreeVar).SSAPos called on nil"))
	}
	return v.pos
}

type SSAConst struct {
	kind int32
	typ  types.Type
	val  types.ConstVal
}

func NewSSAConst(val types.ConstVal, typ types.Type) (s *SSAConst) {
	return &SSAConst{kind: ValKindConst, typ: typ, val: val}
}

func (c *SSAConst) SSAName() (s []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAConst).SSAName called on nil"))
	}
	return []byte(ssaConstString(c.val))
}

func (c SSAConst) String() (s string) { return string(ssaConstString(c.val)) }

func (c *SSAConst) SSAType() (t types.Type) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAConst).SSAType called on nil"))
	}
	if c == nil {
		return nil
	}
	return c.typ
}

func (c *SSAConst) SSAParent() (s *SSAFunction) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAConst).SSAParent called on nil"))
	}
	return nil
}

func (c *SSAConst) SSAPos() (n int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAConst).SSAPos called on nil"))
	}
	return 0
}

func (c *SSAConst) Value() (cv types.ConstVal) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAConst).Value called on nil"))
	}
	return c.val
}

type SSABuiltin struct {
	kind int32
	id   types.BuiltinID
	name []byte
}

func (b *SSABuiltin) SSAName() (s []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSABuiltin).SSAName called on nil"))
	}
	return []byte(b.name)
}

func (b SSABuiltin) String() (s string) { return string(b.name) }

func (b *SSABuiltin) SSAType() (t types.Type) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSABuiltin).SSAType called on nil"))
	}
	if b == nil {
		return nil
	}
	return nil
}

func (b *SSABuiltin) SSAParent() (s *SSAFunction) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSABuiltin).SSAParent called on nil"))
	}
	return nil
}

func (b *SSABuiltin) SSAPos() (n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSABuiltin).SSAPos called on nil"))
	}
	return 0
}

type SSACallCommon struct {
	Value   SSAValue
	Args    []SSAValue
	pos     int32
	HasDots bool
}

type SSAAlloc struct {
	ssaRegister
	Heap    bool
	NoZero  bool
	Comment []byte
}

type SSAPhi struct {
	ssaRegister
	Comment []byte
	Edges   []SSAValue
}

type SSACall struct {
	ssaRegister
	Call SSACallCommon
}

type SSABinOp struct {
	ssaRegister
	Op           SSAOp
	X            SSAValue
	Y            SSAValue
	untypedShift bool
	absorbed     bool
}

type SSAUnOp struct {
	ssaRegister
	Op      SSAOp
	X       SSAValue
	CommaOk bool
}

type SSAChangeType struct {
	ssaRegister
	X SSAValue
}

type SSATypeDesc struct {
	ssaRegister
	t types.Type
}

type SSAConvert struct {
	ssaRegister
	X SSAValue
}

type SSAMakeInterface struct {
	ssaRegister
	X     SSAValue
	IType types.Type
}

type SSAInvoke struct {
	ssaRegister
	X          SSAValue
	MethodName []byte
	IfaceType  *types.TCInterface
	Args       []SSAValue
}

type SSAMakeClosure struct {
	ssaRegister
	Fn       SSAValue
	Bindings []SSAValue
}

type SSAMakeMap struct {
	ssaRegister
	Reserve SSAValue
}

type SSAMakeEdge struct {
	ssaRegister
	Parent SSAValue
	Child  SSAValue
	Edges  types.Type
	Size   SSAValue
}

type SSAMakeChan struct {
	ssaRegister
	Size   SSAValue
	Budget SSAValue
}

type SSAMakeSlice struct {
	ssaRegister
	Len  SSAValue
	Cap  SSAValue
	Data SSAValue
}

type SSAConstMemCpy struct {
	ssaInstr
	Dst       SSAValue
	ConstText []byte
	Bytes     int64
	pos       int32
}

type SSASlice struct {
	ssaRegister
	X    SSAValue
	Low  SSAValue
	High SSAValue
	Max  SSAValue
}

type SSAFieldAddr struct {
	ssaRegister
	X     SSAValue
	Field int32
}

type SSAIndexAddr struct {
	ssaRegister
	X        SSAValue
	Index    SSAValue
	accessed bool
	byteStep bool
}

type SSALookup struct {
	ssaRegister
	X       SSAValue
	Index   SSAValue
	CommaOk bool
}

type SSARange struct {
	ssaRegister
	X SSAValue
}

type SSANext struct {
	ssaRegister
	Iter     SSAValue
	IsString bool
}

type SSATypeAssert struct {
	ssaRegister
	X            SSAValue
	AssertedType types.Type
	CommaOk      bool
}

type SSAExtract struct {
	ssaRegister
	Tuple SSAValue
	Index int32
}

type SSACoverHit struct {
	ssaInstr
	Line int32
}

type SSAJump struct {
	ssaInstr
	Comment []byte
}

type SSAIf struct {
	ssaInstr
	Cond SSAValue
}

type SSAReturn struct {
	ssaInstr
	Results []SSAValue
	pos     int32
}

type SSARunDefers struct {
	ssaInstr
}

type SSAPanic struct {
	ssaInstr
	X   SSAValue
	pos int32
}

type SSADefer struct {
	ssaInstr
	Call SSACallCommon
	pos  int32
}

type SSASend struct {
	ssaInstr
	Chan SSAValue
	X    SSAValue
	pos  int32
}

type SSAStore struct {
	ssaInstr
	Addr SSAValue
	Val  SSAValue
	pos  int32
}

type SSAMapUpdate struct {
	ssaInstr
	Map   SSAValue
	Key   SSAValue
	Value SSAValue
	pos   int32
}

type SSASelectState struct {
	Dir  SelectDir
	Chan SSAValue
	Send SSAValue
}

type SSARoot struct {
	Obj   types.Object
	Val   SSAValue
	Typ   types.Type
	Kind  int32
	Off   int32
	Words int32
}

type SSARootLoad struct {
	ssaRegister
	Sel *SSASelect
	Idx int32
}

type SSASelect struct {
	ssaRegister
	States    []*SSASelectState
	Blocking  bool
	Roots     []*SSARoot
	RootArr   []byte
	RootTotal int32
}

func syntaxOpToSSAOp(op token.Operator, unary bool) (s SSAOp) {
	if unary {
		switch op {
		case token.Not:
			return OpNot
		case token.Recv:
			return OpArrow
		case token.And:
			return OpAnd
		case token.Mul:
			return OpMul
		case token.Sub:
			return OpSub
		case token.Xor:
			return OpXor
		}
	}
	switch op {
	case token.Add:
		return OpAdd
	case token.Or:
		return OpOr
	case token.Sub:
		return OpSub
	case token.Mul:
		return OpMul
	case token.Div:
		return OpQuo
	case token.Rem:
		return OpRem
	case token.And:
		return OpAnd
	case token.Xor:
		return OpXor
	case token.Shl:
		return OpShl
	case token.Shr:
		return OpShr
	case token.AndNot:
		return OpAndNot
	case token.OrOr:
		return OpLor
	case token.AndAnd:
		return OpLand
	case token.Eql:
		return OpEql
	case token.Neq:
		return OpNeq
	case token.Lss:
		return OpLss
	case token.Leq:
		return OpLeq
	case token.Gtr:
		return OpGtr
	case token.Geq:
		return OpGeq
	}
	return OpIllegal
}

func compoundOp(op token.Operator) (s SSAOp) {
	switch op {
	case token.Add:
		return OpAdd
	case token.Or:
		return OpOr
	case token.Sub:
		return OpSub
	case token.Mul:
		return OpMul
	case token.Div:
		return OpQuo
	case token.Rem:
		return OpRem
	case token.And:
		return OpAnd
	case token.Xor:
		return OpXor
	case token.Shl:
		return OpShl
	case token.Shr:
		return OpShr
	case token.AndNot:
		return OpAndNot
	}
	return OpIllegal
}

func ssaBuiltinID(name []byte) (id types.BuiltinID, found bool) {
	switch {
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("cap")):
		return types.BuiltinCap, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("clear")):
		return types.BuiltinClear, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("close")):
		return types.BuiltinClose, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("copy")):
		return types.BuiltinCopy, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("delete")):
		return types.BuiltinDelete, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("len")):
		return types.BuiltinLen, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("__slicealloc")):
		return types.BuiltinMake, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("__edgealloc")):
		return types.BuiltinEdgeAlloc, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("max")):
		return types.BuiltinMax, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("min")):
		return types.BuiltinMin, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("__ptralloc")):
		return types.BuiltinNew, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("panic")):
		return types.BuiltinPanic, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("print")):
		return types.BuiltinPrint, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("println")):
		return types.BuiltinPrintln, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("recover")):
		return types.BuiltinRecover, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("spawn")):
		return types.BuiltinSpawn, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("push")), moxierun.BytesEqual([]byte(name), moxierun.Lit("put")):
		return types.BuiltinPush, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("pop")):
		return types.BuiltinPop, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("resize")):
		return types.BuiltinResize, true
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("__shutdown")):
		return types.BuiltinShutdown, true
	}
	return 0, false
}

func ssaItoa(n int32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	buf := make(bytesBuf, 0, 20)
	_ = buf
	for n > 0 {
		buf.add(byte('0' + n%10))
		n /= 10
	}
	if neg {
		buf.add('-')
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return buf
}

func ssaElemType(t types.Type) (tv types.Type) {
	if t == nil {
		return nil
	}

	if u := types.AsSlice(types.SafeUnderlying(instantiatedUnder(t))); u != nil {
		return u.Elem
	}
	if u := types.AsArray(types.SafeUnderlying(instantiatedUnder(t))); u != nil {
		return u.Elem
	}
	if u := types.AsTCMap(types.SafeUnderlying(instantiatedUnder(t))); u != nil {
		return u.Elem
	}
	if u := types.AsPointer(types.SafeUnderlying(instantiatedUnder(t))); u != nil {
		return u.Base
	}
	if u := types.AsBasic(types.SafeUnderlying(instantiatedUnder(t))); u != nil {
		if u.Info&types.IsString != 0 {
			return types.Typ[types.Uint8].Type()
		}
	}
	return nil
}

func ssaIndexElemType(t types.Type) (tv types.Type) {
	if t == nil {
		return nil
	}
	if p := types.AsPointer(types.SafeUnderlying(instantiatedUnder(t))); p != nil {
		if u := types.AsArray(types.SafeUnderlying(instantiatedUnder(p.Base))); u != nil {
			return u.Elem
		}
		if u := types.AsSlice(types.SafeUnderlying(instantiatedUnder(p.Base))); u != nil {
			return u.Elem
		}
	}
	return ssaElemType(t)
}

func ssaChanElemType(t types.Type) (tv types.Type) {
	if t == nil {
		return nil
	}
	if ch := types.AsTCChan(types.SafeUnderlying(instantiatedUnder(t))); ch != nil {
		return ch.Elem
	}
	return nil
}

func ssaIsStringType(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	if b := types.AsBasic(types.SafeUnderlying(t)); b != nil {
		return b.Info&types.IsString != 0
	}
	return false
}

func ssaSliceOf(t types.Type) (tv types.Type) {
	if t == nil {
		return nil
	}
	if b := types.AsBasic(types.SafeUnderlying(instantiatedUnder(t))); b != nil && (b.Info&types.IsString != 0) {
		return t
	}
	if u := types.AsSlice(types.SafeUnderlying(instantiatedUnder(t))); u != nil {

		return t
	}
	if u := types.AsArray(types.SafeUnderlying(instantiatedUnder(t))); u != nil {
		if b := types.AsBasic(u.Elem); b != nil && b.Kind == types.Uint8 {
			return types.Typ[types.TCString].Type()
		}
		return func() types.Type {
			__moxie_recv := types.NewSlice(u.Elem)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if u := types.AsPointer(types.SafeUnderlying(instantiatedUnder(t))); u != nil {
		if u.Base != nil {
			return ssaSliceOf(u.Base)
		}
	}
	return types.Typ[types.TCString].Type()
}

func ssaTupleElemType(t types.Type, i int32) (tv types.Type) {
	if t == nil {
		return nil
	}
	if tup := types.AsTuple(t); tup != nil && (i < tup.Len()) {
		return tup.At(i).Typ
	}
	return nil
}

func ssaParseInt64(s []byte) (n int64) {
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int64(c-'0')
	}
	return n
}

//mxtogo:generated stringer
func (v SSAInstruction) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMember) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAProgram) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v memberByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAPackage) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSABasicBlock) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ssaInstr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAType_) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSANamedConst) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSACallCommon) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAAlloc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAPhi) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSACall) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSABinOp) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAUnOp) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAChangeType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSATypeDesc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAConvert) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMakeInterface) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAInvoke) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMakeClosure) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMakeMap) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMakeEdge) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMakeChan) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMakeSlice) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAConstMemCpy) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSASlice) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAFieldAddr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAIndexAddr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSALookup) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSARange) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSANext) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSATypeAssert) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAExtract) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSACoverHit) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAJump) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAIf) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAReturn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSARunDefers) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAPanic) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSADefer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSASend) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAStore) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSAMapUpdate) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSASelectState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSARoot) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSARootLoad) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SSASelect) String() string {
	return string(moxierun.Render(v))
}
