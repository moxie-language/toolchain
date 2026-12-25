package main

import "moxieout/moxierun"

var tkVoid = int32(0)

var tkInt = int32(1)

var tkPtr = int32(2)

var tkFloat = int32(3)

var tkDouble = int32(4)

var tkStruct = int32(5)

var tkArray = int32(6)

var tkLabel = int32(7)

var okNone = int32(0)

var okLocal = int32(1)

var okGlobal = int32(2)

var okInt = int32(3)

var okFloat = int32(4)

var okLabel = int32(5)

var okAgg = int32(6)

var okExpr = int32(7)

var opUnsupported = int32(0)

var opAlloca = int32(1)

var opLoad = int32(2)

var opStore = int32(3)

var opGep = int32(4)

var opAdd = int32(5)

var opSub = int32(6)

var opMul = int32(7)

var opUDiv = int32(8)

var opSDiv = int32(9)

var opURem = int32(10)

var opSRem = int32(11)

var opShl = int32(12)

var opLshr = int32(13)

var opAshr = int32(14)

var opAnd = int32(15)

var opOr = int32(16)

var opXor = int32(17)

var opIcmp = int32(18)

var opTrunc = int32(19)

var opZext = int32(20)

var opSext = int32(21)

var opBitcast = int32(22)

var opPtrToInt = int32(23)

var opIntToPtr = int32(24)

var opSelect = int32(25)

var opPhi = int32(26)

var opBr = int32(27)

var opRet = int32(28)

var opUnreachable = int32(29)

var opCall = int32(30)

var opExtractVal = int32(31)

var opInsertVal = int32(32)

var opFAdd = int32(33)

var opFSub = int32(34)

var opFMul = int32(35)

var opFDiv = int32(36)

var opFcmp = int32(37)

var opFpToSi = int32(38)

var opSiToFp = int32(39)

var opUiToFp = int32(40)

var opFpExt = int32(41)

var opFpTrunc = int32(42)

var opFNeg = int32(43)

var opFpToUi = int32(44)

var fcmpFalse = int32(0)

var fcmpOeq = int32(1)

var fcmpOgt = int32(2)

var fcmpOge = int32(3)

var fcmpOlt = int32(4)

var fcmpOle = int32(5)

var fcmpOne = int32(6)

var fcmpOrd = int32(7)

var fcmpUno = int32(8)

var fcmpUeq = int32(9)

var fcmpUgt = int32(10)

var fcmpUge = int32(11)

var fcmpUlt = int32(12)

var fcmpUle = int32(13)

var fcmpUne = int32(14)

var fcmpTrue = int32(15)

var icmpEq = int32(0)

var icmpNe = int32(1)

var icmpSlt = int32(2)

var icmpSle = int32(3)

var icmpSgt = int32(4)

var icmpSge = int32(5)

var icmpUlt = int32(6)

var icmpUle = int32(7)

var icmpUgt = int32(8)

var icmpUge = int32(9)

var regRAX = int32(0)

var regRCX = int32(1)

var regRDX = int32(2)

var regRBX = int32(3)

var regRSP = int32(4)

var regRBP = int32(5)

var regRSI = int32(6)

var regRDI = int32(7)

var regR8 = int32(8)

var regR9 = int32(9)

var regR10 = int32(10)

var regR11 = int32(11)

var regR12 = int32(12)

var regR13 = int32(13)

var regR14 = int32(14)

var regR15 = int32(15)

var intArgReg = []int32{regRDI, regRSI, regRDX, regRCX, regR8, regR9}

type TypeRec struct {
	kind  int32
	bits  int32
	n     int32
	elem  int32
	first int32
	count int32
	size  int32
	align int32
}

type TypeTab struct {
	src      []byte
	recs     []TypeRec
	n        int32
	fields   []int32
	nFields  int32
	fstack   []int32
	fTop     int32
	voidID   int32
	ptrID    int32
	i1ID     int32
	i8ID     int32
	i16ID    int32
	i32ID    int32
	i64ID    int32
	floatID  int32
	doubleID int32
	nameOff  []int32
	nameLen  []int32
	bodyOff  []int32
	bodyTy   []int32
	state    []uint8
	nNamed   int32
}

func (t *TypeTab) add(kind int32, bits int32, n int32, elem int32, first int32, count int32, size int32, align int32) (id int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).add called on nil"))
	}
	id = t.n
	r := TypeRec{kind: kind, bits: bits, n: n, elem: elem, first: first, count: count, size: size, align: align}
	_ = r

	if id < int32(int32(len(t.recs))) {
		t.recs[id] = r
	} else {
		t.recs = moxierun.Push(t.recs, r)
	}
	t.n++
	return id
}

func (t *TypeTab) initScalars() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).initScalars called on nil"))
	}
	t.voidID = t.add(tkVoid, 0, 0, 0, 0, 0, 0, 1)
	t.ptrID = t.add(tkPtr, 64, 0, 0, 0, 0, 8, 8)
	t.i1ID = t.add(tkInt, 1, 0, 0, 0, 0, 1, 1)
	t.i8ID = t.add(tkInt, 8, 0, 0, 0, 0, 1, 1)
	t.i16ID = t.add(tkInt, 16, 0, 0, 0, 0, 2, 2)
	t.i32ID = t.add(tkInt, 32, 0, 0, 0, 0, 4, 4)
	t.i64ID = t.add(tkInt, 64, 0, 0, 0, 0, 8, 8)
	t.floatID = t.add(tkFloat, 32, 0, 0, 0, 0, 4, 4)
	t.doubleID = t.add(tkDouble, 64, 0, 0, 0, 0, 8, 8)
}

func (t *TypeTab) size(id int32) (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).size called on nil"))
	}
	if id < 0 || id >= t.n {
		return 0
	}
	return t.recs[id].size
}

func (t *TypeTab) align(id int32) (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).align called on nil"))
	}
	if id < 0 || id >= t.n {
		return 1
	}
	a := t.recs[id].align
	_ = a
	if a <= 0 {
		return 1
	}
	return a
}

func (t *TypeTab) kind(id int32) (k int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).kind called on nil"))
	}
	if id < 0 || id >= t.n {
		return tkVoid
	}
	return t.recs[id].kind
}

func (t *TypeTab) bits(id int32) (b int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).bits called on nil"))
	}
	if id < 0 || id >= t.n {
		return 0
	}
	return t.recs[id].bits
}

func (t *TypeTab) arrayType(n int32, elem int32) (id int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).arrayType called on nil"))
	}
	sz := n * t.size(elem)
	_ = sz
	al := t.align(elem)
	_ = al
	if n == 0 {
		sz = 0
	}
	return t.add(tkArray, 0, n, elem, 0, 0, sz, al)
}

func (t *TypeTab) structFromStack(base int32) (id int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).structFromStack called on nil"))
	}
	off := int32(0)
	_ = off
	al := int32(1)
	_ = al
	first := t.nFields
	_ = first
	for i := base; i < t.fTop; i++ {
		fid := t.fstack[i]
		_ = fid
		fs := t.size(fid)
		_ = fs
		fa := t.align(fid)
		_ = fa
		off = roundUp(off, fa) + fs
		if fa > al {
			al = fa
		}

		if t.nFields < int32(int32(len(t.fields))) {
			t.fields[t.nFields] = fid
		} else {
			t.fields = moxierun.Push(t.fields, fid)
		}
		t.nFields++
	}
	count := t.nFields - first
	_ = count
	size := roundUp(off, al)
	_ = size
	if count == 0 {
		size = 0
		al = 1
	}
	return t.add(tkStruct, 0, 0, 0, first, count, size, al)
}

func (t *TypeTab) fieldOffset(sid int32, i int32) (off int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).fieldOffset called on nil"))
	}
	off = 0
	for j := int32(0); j < i; j++ {
		f := t.fieldAt(sid, j)
		_ = f
		off = roundUp(off, t.align(f)) + t.size(f)
	}
	return roundUp(off, t.align(t.fieldAt(sid, i)))
}

func (t *TypeTab) fieldAt(sid int32, i int32) (fid int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*TypeTab).fieldAt called on nil"))
	}
	if sid < 0 || sid >= t.n {
		return t.voidID
	}
	r := t.recs[sid]
	_ = r
	if r.kind != tkStruct || i < 0 || i >= r.count {
		return t.voidID
	}
	return t.fields[r.first+i]
}

type SpanTab struct {
	off   []int32
	len   []int32
	val   []int32
	used  []int32
	mask  int32
	count int32
	gen   int32
}

func (t *SpanTab) init(n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SpanTab).init called on nil"))
	}
	size := int32(16)
	_ = size
	for size < n*2 {
		size = size * 2
	}
	t.off = make([]int32, size)
	t.len = make([]int32, size)
	t.val = make([]int32, size)
	t.used = make([]int32, size)
	t.mask = size - 1
	t.count = 0
	t.gen = 1
}

func (t *SpanTab) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SpanTab).clear called on nil"))
	}
	t.gen++
	if t.gen < 0 {
		for i := int32(0); i < int32(int32(len(t.used))); i++ {
			t.used[i] = 0
		}
		t.gen = 1
	}
	t.count = 0
}

func spanHash(src []byte, off int32, n int32) (h uint32) {
	h = 2166136261
	for i := off; i < off+n; i++ {
		h = h ^ uint32(src[i])
		h = h * 16777619
	}
	return h
}

func spanEqSpan(src []byte, o1 int32, n1 int32, o2 int32, n2 int32) (ok bool) {
	if n1 != n2 {
		return false
	}
	for i := int32(0); i < n1; i++ {
		if src[o1+i] != src[o2+i] {
			return false
		}
	}
	return true
}

func (t *SpanTab) set(src []byte, off int32, n int32, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SpanTab).set called on nil"))
	}
	if int32(len(t.off)) == 0 {
		return
	}
	if (t.count+1)*4 > int32(int32(len(t.off)))*3 {
		return
	}
	i := int32(spanHash(src, off, n) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		if t.used[i] != t.gen {
			t.off[i] = off
			t.len[i] = n
			t.val[i] = v
			t.used[i] = t.gen
			t.count++
			return
		}
		if t.len[i] == n && spanEqSpan(src, t.off[i], t.len[i], off, n) {
			t.val[i] = v
			return
		}
		i = (i + 1) & t.mask
	}
}

func (t *SpanTab) get(src []byte, off int32, n int32) (v int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SpanTab).get called on nil"))
	}
	if int32(len(t.off)) == 0 {
		return 0, false
	}
	i := int32(spanHash(src, off, n) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		if t.used[i] != t.gen {
			return 0, false
		}
		if t.len[i] == n && spanEqSpan(src, t.off[i], t.len[i], off, n) {
			return t.val[i], true
		}
		i = (i + 1) & t.mask
	}
	return 0, false
}

type Operand struct {
	kind int32
	ty   int32
	off  int32
	len  int32
	val  int64
	fval float64
	aux  int32
}

type Val struct {
	off      int32
	len      int32
	ty       int32
	slot     int32
	objSlot  int32
	isArg    int32
	argIndex int32
}

type Instr struct {
	op    int32
	ty    int32
	res   int32
	first int32
	n     int32
	line  int32
	pred  int32
}

type Block struct {
	off   int32
	len   int32
	first int32
	n     int32
	id    int32
	label int32
}

type Func struct {
	nameOff  int32
	nameLen  int32
	retTy    int32
	firstVal int32
	nVal     int32
	firstBlk int32
	nBlk     int32
	firstIns int32
	nIns     int32
	hasBody  int32
	linkage  int32
	hidden   int32
}

var gkZero = int32(0)

var gkBytes = int32(1)

var gkAgg = int32(2)

var gkAlias = int32(3)

var gsRodata = int32(0)

var gsData = int32(1)

var gsBss = int32(2)

var gsTbss = int32(3)

var gsTdata = int32(4)

type Global struct {
	nameOff  int32
	nameLen  int32
	ty       int32
	kind     int32
	sec      int32
	local    int32
	hidden   int32
	tls      int32
	weak     int32
	align    int32
	initOff  int32
	initLen  int32
	aliasTy  int32
	aliasOff int32
	aliasLen int32
}

var symUndef = int32(0)

var symFunc = int32(1)

var symGlobal = int32(2)

type Sym2 struct {
	kind    int32
	funcIdx int32
	weak    int32
	tls     int32
}

type Mod struct {
	src      []byte
	tt       *TypeTab
	vals     []Val
	nVals    int32
	instrs   []Instr
	nInstrs  int32
	ops      []Operand
	nOps     int32
	blocks   []Block
	nBlocks  int32
	funcs    []Func
	nFuncs   int32
	globals  []Global
	nGlobals int32
	syms     SpanTab
	symRecs  []Sym2
	nSymRecs int32
}

func (m *Mod) addSym(kind int32, funcIdx int32, weak int32) (idx int32) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Mod).addSym called on nil"))
	}
	idx = m.nSymRecs
	if idx >= int32(int32(len(m.symRecs))) {
		return -1
	}
	m.symRecs[idx] = Sym2{kind: kind, funcIdx: funcIdx, weak: weak}
	m.nSymRecs++
	return idx
}

func fmtReg(r int32) (s []byte) {
	names := [][]byte{moxierun.Lit("rax"), moxierun.Lit("rcx"), moxierun.Lit("rdx"), moxierun.Lit("rbx"), moxierun.Lit("rsp"), moxierun.Lit("rbp"), moxierun.Lit("rsi"), moxierun.Lit("rdi"), moxierun.Lit("r8"), moxierun.Lit("r9"), moxierun.Lit("r10"), moxierun.Lit("r11"), moxierun.Lit("r12"), moxierun.Lit("r13"), moxierun.Lit("r14"), moxierun.Lit("r15")}
	_ = names
	if r < 0 || r >= 16 {
		return moxierun.Lit("?")
	}
	return []byte(names[r])
}
//mxtogo:generated stringer
func (v TypeRec) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v TypeTab) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v SpanTab) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Operand) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Val) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Instr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Block) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Func) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Global) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Sym2) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Mod) String() string {
	return string(moxierun.Render(v))
}
