package main

import "moxieout/moxierun"

type Reloc struct {
	at      int32
	nameOff int32
	nameLen int32
	addend  int32
	sym     int32
	typ     uint32
	name    []byte
}

type EmitResult struct {
	code   []byte
	relocs []Reloc
	ok     bool
	err    []byte
	line   int32
}

type Fix struct {
	at    int32
	label int32
}

type Emitter struct {
	src        []byte
	m          *Mod
	tt         *TypeTab
	fn         *Func
	code       []byte
	fix        []Fix
	labels     []int32
	nBlk       int32
	frame      int32
	phiTmp     []int32
	constTmp   int32
	sretSlot   int32
	canarySlot int32
	extra      int32
	ok         bool
	err        []byte
	line       int32
	rel        []Reloc
}

func (e *Emitter) bad(msg []byte, line int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).bad called on nil"))
	}
	if !e.ok {
		return
	}
	e.ok = false
	e.err = []byte(msg)
	e.line = line
}

func (e *Emitter) b(x byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).b called on nil"))
	}
	e.code = moxierun.Push(e.code, x)
}

func (e *Emitter) u32(v uint32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).u32 called on nil"))
	}
	e.b(byte(v))
	e.b(byte(v >> 8))
	e.b(byte(v >> 16))
	e.b(byte(v >> 24))
}

func (e *Emitter) i32(v int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).i32 called on nil"))
	}
	e.u32(uint32(v))
}

func (e *Emitter) u64(v uint64) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).u64 called on nil"))
	}
	e.u32(uint32(v))
	e.u32(uint32(v >> 32))
}

func rexByte(w int32, reg int32, rm int32) (r byte) {
	r = 0x40
	if w != 0 {
		r = r | 8
	}
	if reg >= 8 {
		r = r | 4
	}
	if rm >= 8 {
		r = r | 1
	}
	return r
}

func (e *Emitter) rex(w int32, reg int32, rm int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).rex called on nil"))
	}
	r := rexByte(w, reg, rm)
	_ = r
	if r != 0x40 {
		e.b(r)
	}
}

func (e *Emitter) rexForced(w int32, reg int32, rm int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).rexForced called on nil"))
	}
	e.b(rexByte(w, reg, rm))
}

func modrmReg(reg int32, rm int32) (b byte) {
	return 0xc0 | byte((reg&7)<<3) | byte(rm&7)
}

func (e *Emitter) modrmMem32(reg int32, base int32, disp int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).modrmMem32 called on nil"))
	}
	e.b(0x80 | byte((reg&7)<<3) | byte(base&7))
	if (base & 7) == 4 {

		e.b(0x24 | byte(base&7))
	}
	e.i32(disp)
}

func (e *Emitter) movRegReg(dst int32, src int32, w int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).movRegReg called on nil"))
	}
	e.rex(w, src, dst)
	e.b(0x89)
	e.b(modrmReg(src, dst))
}

func (e *Emitter) movRegImm32(reg int32, v int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).movRegImm32 called on nil"))
	}
	e.rex(1, 0, reg)
	e.b(byte(0xb8 + (reg & 7)))
	e.i32(v)
}

func (e *Emitter) movRegImm64(reg int32, v int64) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).movRegImm64 called on nil"))
	}
	e.rex(1, 0, reg)
	e.b(byte(0xb8 + (reg & 7)))
	e.u64(uint64(v))
}

func (e *Emitter) alu(opcode byte, dst int32, src int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).alu called on nil"))
	}
	e.rex(1, src, dst)
	e.b(opcode)
	e.b(modrmReg(src, dst))
}

func (e *Emitter) addRaxImm(v int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).addRaxImm called on nil"))
	}
	e.rex(1, 0, regRAX)
	e.b(0x05)
	e.i32(v)
}

func (e *Emitter) leaRaxDisp(disp int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).leaRaxDisp called on nil"))
	}
	e.rex(1, regRAX, regRBP)
	e.b(0x8d)
	e.modrmMem32(regRAX, regRBP, disp)
}

func (e *Emitter) leaRegDisp(reg int32, base int32, disp int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).leaRegDisp called on nil"))
	}
	e.rex(1, reg, base)
	e.b(0x8d)
	e.modrmMem32(reg, base, disp)
}

func (e *Emitter) loadReg(reg int32, base int32, disp int32, size int32, signed bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).loadReg called on nil"))
	}
	if size == 8 {
		e.rex(1, reg, base)
		e.b(0x8b)
		e.modrmMem32(reg, base, disp)
		return
	}
	if size == 4 {
		if signed {
			e.rex(1, reg, base)
			e.b(0x63)
			e.modrmMem32(reg, base, disp)
			return
		}
		e.rex(0, reg, base)
		e.b(0x8b)
		e.modrmMem32(reg, base, disp)
		return
	}
	if size == 2 {
		e.rex(1, reg, base)
		e.b(0x0f)
		if signed {
			e.b(0xbf)
		} else {
			e.b(0xb7)
		}
		e.modrmMem32(reg, base, disp)
		return
	}
	e.rex(1, reg, base)
	e.b(0x0f)
	if signed {
		e.b(0xbe)
	} else {
		e.b(0xb6)
	}
	e.modrmMem32(reg, base, disp)
}

func (e *Emitter) storeReg(base int32, disp int32, reg int32, size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).storeReg called on nil"))
	}

	if emitOpts.check && base == regRBP && (disp >= 0 || disp <= -e.frame) {
		e.bad(moxierun.ConcatN([][]byte{moxierun.Lit("store at rbp"), []byte(itoa32(disp)), moxierun.Lit(" is outside the frame ("), []byte(itoa32(-e.frame)), moxierun.Lit(")")}), 0)
	}
	if size == 8 {
		e.rex(1, reg, base)
		e.b(0x89)
		e.modrmMem32(reg, base, disp)
		return
	}
	if size == 4 {
		e.rex(0, reg, base)
		e.b(0x89)
		e.modrmMem32(reg, base, disp)
		return
	}
	if size == 2 {
		e.b(0x66)
		e.rex(0, reg, base)
		e.b(0x89)
		e.modrmMem32(reg, base, disp)
		return
	}
	e.rexForced(0, reg, base)
	e.b(0x88)
	e.modrmMem32(reg, base, disp)
}

func (e *Emitter) movsXmmMem(xmm int32, base int32, disp int32, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).movsXmmMem called on nil"))
	}
	if double {
		e.b(0xf2)
	} else {
		e.b(0xf3)
	}
	e.rex(0, xmm, base)
	e.b(0x0f)
	e.b(0x10)
	e.modrmMem32(xmm, base, disp)
}

func (e *Emitter) movsMemXmm(base int32, disp int32, xmm int32, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).movsMemXmm called on nil"))
	}
	if double {
		e.b(0xf2)
	} else {
		e.b(0xf3)
	}
	e.rex(0, xmm, base)
	e.b(0x0f)
	e.b(0x11)
	e.modrmMem32(xmm, base, disp)
}

func (e *Emitter) movqXmmGpr(xmm int32, gpr int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).movqXmmGpr called on nil"))
	}
	e.b(0x66)
	e.rex(1, xmm, gpr)
	e.b(0x0f)
	e.b(0x6e)
	e.b(modrmReg(xmm, gpr))
}

func (e *Emitter) movqGprXmm(gpr int32, xmm int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).movqGprXmm called on nil"))
	}
	e.b(0x66)
	e.rex(1, gpr, xmm)
	e.b(0x0f)
	e.b(0x7e)
	e.b(modrmReg(gpr, xmm))
}

func (e *Emitter) xmmArith(opcode byte, xmm int32, base int32, disp int32, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).xmmArith called on nil"))
	}
	if double {
		e.b(0xf2)
	} else {
		e.b(0xf3)
	}
	e.rex(0, xmm, base)
	e.b(0x0f)
	e.b(opcode)
	e.modrmMem32(xmm, base, disp)
}

func (e *Emitter) loadOpF(o Operand, xmm int32, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).loadOpF called on nil"))
	}
	m := e.m
	_ = m
	size := int32(4)
	_ = size
	if double {
		size = 8
	}
	switch o.kind {
	case okLocal:
		e.movsXmmMem(xmm, regRBP, -m.vals[int32(o.val)].slot, double)
	case okFloat:
		e.movRegImm64(regRAX, o.val)
		e.movqXmmGpr(xmm, regRAX)
	default:
		e.bad(moxierun.Lit("expected a floating value operand"), e.line)
	}
	_ = size
}

func (e *Emitter) storeResF(in *Instr, xmm int32, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).storeResF called on nil"))
	}
	if in.res < 0 {
		e.bad(moxierun.Lit("floating result has no slot"), in.line)
		return
	}
	e.movsMemXmm(regRBP, -e.m.vals[in.res].slot, xmm, double)
}

func (e *Emitter) ucomis(xmm int32, base int32, disp int32, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).ucomis called on nil"))
	}
	if double {
		e.b(0x66)
	}
	e.rex(0, xmm, base)
	e.b(0x0f)
	e.b(0x2e)
	e.modrmMem32(xmm, base, disp)
}

func (e *Emitter) setccAl(cc byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).setccAl called on nil"))
	}
	e.b(0x0f)
	e.b(0x90 | cc)
	e.b(0xc0)
}

func (e *Emitter) cvtXmmGpr(xmm int32, gpr int32, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).cvtXmmGpr called on nil"))
	}
	if double {
		e.b(0xf2)
	} else {
		e.b(0xf3)
	}
	e.rex(1, xmm, gpr)
	e.b(0x0f)
	e.b(0x2a)
	e.b(modrmReg(xmm, gpr))
}

func (e *Emitter) cvtGprXmm(gpr int32, xmm int32, wide bool, double bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).cvtGprXmm called on nil"))
	}
	if double {
		e.b(0xf2)
	} else {
		e.b(0xf3)
	}
	if wide {
		e.rex(1, gpr, xmm)
	} else {
		e.rex(0, gpr, xmm)
	}
	e.b(0x0f)
	e.b(0x2c)
	e.b(modrmReg(gpr, xmm))
}

func (e *Emitter) cvtFpWidth(xmm int32, base int32, disp int32, toDouble bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).cvtFpWidth called on nil"))
	}
	if toDouble {
		e.b(0xf3)
	} else {
		e.b(0xf2)
	}
	e.rex(0, xmm, base)
	e.b(0x0f)
	e.b(0x5a)
	e.modrmMem32(xmm, base, disp)
}

func (e *Emitter) fldlMem(base int32, disp int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).fldlMem called on nil"))
	}
	e.b(0xdd)
	e.modrmMem32(0, base, disp)
}

func (e *Emitter) fstplMem(base int32, disp int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).fstplMem called on nil"))
	}
	e.b(0xdd)
	e.modrmMem32(3, base, disp)
}

func (e *Emitter) isDouble(ty int32) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).isDouble called on nil"))
	}
	return e.tt.kind(ty) == tkDouble
}

func (e *Emitter) newLabel() (l int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).newLabel called on nil"))
	}
	l = int32(int32(len(e.labels)))
	e.labels = moxierun.Push(e.labels, -1)
	return l
}

func (e *Emitter) bind(l int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).bind called on nil"))
	}
	if l >= 0 && l < int32(int32(len(e.labels))) {
		e.labels[l] = int32(int32(len(e.code)))
	}
}

func (e *Emitter) addFix(at int32, label int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).addFix called on nil"))
	}
	e.fix = moxierun.Push(e.fix, Fix{at: at, label: label})
}

func (e *Emitter) jmp(label int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).jmp called on nil"))
	}
	e.b(0xe9)
	at := int32(int32(len(e.code)))
	_ = at
	e.i32(0)
	e.addFix(at, label)
}

func (e *Emitter) jcc(cc byte, label int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).jcc called on nil"))
	}
	e.b(0x0f)
	e.b(byte(0x80 + (cc & 0x0f)))
	at := int32(int32(len(e.code)))
	_ = at
	e.i32(0)
	e.addFix(at, label)
}

func (e *Emitter) localLabel(bid int32) (i int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).localLabel called on nil"))
	}
	return bid - e.fn.firstBlk
}

func (e *Emitter) allocSlot(size int32, align int32) (slot int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).allocSlot called on nil"))
	}
	if align < 1 {
		align = 1
	}
	e.frame = roundUp(e.frame+size, align)
	return e.frame
}

func (e *Emitter) layoutFrame() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).layoutFrame called on nil"))
	}
	m := e.m
	_ = m
	tt := e.tt
	_ = tt
	fn := e.fn
	_ = fn
	e.frame = 0

	for i := fn.firstIns; i < fn.firstIns+fn.nIns; i++ {
		in := m.instrs[i]
		_ = in
		if in.op != opAlloca || in.res < 0 {
			continue
		}
		if in.n > 0 {

			continue
		}
		sz := tt.size(in.ty)
		_ = sz
		al := tt.align(in.ty)
		_ = al
		if sz <= 0 {
			sz = 1
		}
		m.vals[in.res].objSlot = e.allocSlot(sz, al)
	}

	for i := fn.firstVal; i < fn.firstVal+fn.nVal; i++ {
		v := m.vals[i]
		_ = v
		sz := int32(8)
		_ = sz
		al := int32(8)
		_ = al
		if v.ty >= 0 {
			s := tt.size(v.ty)
			_ = s
			if s > sz {
				sz = roundUp(s, 8)
			}
			a := tt.align(v.ty)
			_ = a
			if a > al {
				al = a
			}
		}
		m.vals[i].slot = e.allocSlot(sz, al)
	}

	nPhi := int32(0)
	_ = nPhi
	for i := fn.firstIns; i < fn.firstIns+fn.nIns; i++ {
		if m.instrs[i].op == opPhi {
			nPhi++
		}
	}
	e.phiTmp = make([]int32, nPhi)
	pi := int32(0)
	_ = pi
	for i := fn.firstIns; i < fn.firstIns+fn.nIns; i++ {
		in := m.instrs[i]
		_ = in
		if in.op != opPhi {
			continue
		}
		sz := tt.size(in.ty)
		_ = sz
		if sz < 8 {
			sz = 8
		}
		al := tt.align(in.ty)
		_ = al
		if al < 8 {
			al = 8
		}
		e.phiTmp[pi] = e.allocSlot(sz, al)
		pi++
	}

	maxConst := int32(0)
	_ = maxConst
	for i := fn.firstIns; i < fn.firstIns+fn.nIns; i++ {
		in := m.instrs[i]
		_ = in
		for k := int32(0); k < in.n; k++ {
			o := m.ops[in.first+k]
			_ = o
			k0 := tt.kind(o.ty)
			_ = k0
			if o.kind == okAgg || (o.kind == okInt && (k0 == tkStruct || k0 == tkArray)) {
				sz := tt.size(o.ty)
				_ = sz
				if sz > maxConst {
					maxConst = sz
				}
			}
		}
	}
	if maxConst > 0 {
		e.constTmp = e.allocSlot(maxConst, 8)
	}
	if e.tt.kind(fn.retTy) != tkVoid && e.isMemReturn(fn.retTy) {
		e.sretSlot = e.allocSlot(8, 8)
	}
	e.frame = roundUp(e.frame, 16)

	if emitOpts.canary {
		e.frame += 16
		e.canarySlot = e.frame
	}
}

func (e *Emitter) valSize(ty int32) (size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).valSize called on nil"))
	}
	tt := e.tt
	_ = tt
	k := tt.kind(ty)
	_ = k
	if k == tkPtr {
		return 8
	}
	if k == tkInt {
		b := tt.bits(ty)
		_ = b
		if b <= 8 {
			return 1
		}
		if b <= 16 {
			return 2
		}
		if b <= 32 {
			return 4
		}
		return 8
	}
	if k == tkFloat {
		return 4
	}
	if k == tkDouble {
		return 8
	}
	return tt.size(ty)
}

func (e *Emitter) loadVal(vid int32, reg int32, signed bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).loadVal called on nil"))
	}
	m := e.m
	_ = m
	if vid < 0 || vid >= m.nVals {
		e.bad(moxierun.Lit("bad value id"), e.line)
		return
	}
	v := m.vals[vid]
	_ = v
	if v.ty < 0 {
		e.bad(moxierun.ConcatN([][]byte{moxierun.Lit("value %"), []byte(spanText(e.src, v.off, v.len)), moxierun.Lit(" has no type")}), e.line)
		return
	}
	k := e.tt.kind(v.ty)
	_ = k
	if k == tkStruct || k == tkArray {
		e.bad(moxierun.ConcatN([][]byte{moxierun.Lit("value %"), []byte(spanText(e.src, v.off, v.len)), moxierun.Lit(": aggregate values move by memory, not through a register")}), e.line)
		return
	}

	e.loadReg(reg, regRBP, -v.slot, e.valSize(v.ty), signed)
}

func (e *Emitter) storeVal2(vid int32, off int32, reg int32, size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).storeVal2 called on nil"))
	}
	m := e.m
	_ = m
	if vid < 0 || vid >= m.nVals {
		e.bad(moxierun.Lit("bad value id"), e.line)
		return
	}
	e.storeReg(regRBP, -m.vals[vid].slot+off, reg, size)
}

func (e *Emitter) storeVal(vid int32, reg int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).storeVal called on nil"))
	}
	m := e.m
	_ = m
	if vid < 0 || vid >= m.nVals {
		e.bad(moxierun.Lit("bad value id"), e.line)
		return
	}
	v := m.vals[vid]
	_ = v
	e.storeReg(regRBP, -v.slot, reg, e.valSize(v.ty))
}

func (e *Emitter) evalConstExpr(o Operand) (v int64, ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).evalConstExpr called on nil"))
	}
	if o.off <= 0 || o.len <= 0 {
		return 0, false
	}
	c := Ctx{src: e.src, tt: e.tt, mod: e.m}
	_ = c
	sp := P{ok: true, ctx: &c}
	_ = sp
	sp.lx.src = e.src
	sp.lx.n = int32(int32(len(e.src)))
	sp.lx.pos = o.off
	sp.lx.line = 1
	sp.advance()
	if !sp.atWord(moxierun.Lit("getelementptr")) {
		return 0, false
	}
	sp.advance()
	for sp.tok.kind == kWord && (sp.atWord(moxierun.Lit("inbounds")) || sp.atWord(moxierun.Lit("nuw")) || sp.atWord(moxierun.Lit("nusw")) || sp.atWord(moxierun.Lit("nneg"))) {
		sp.advance()
	}
	if !sp.atPunct('(') {
		return 0, false
	}
	sp.advance()
	ty := sp.parseType()
	_ = ty
	if !sp.ok || !sp.atPunct(',') {
		return 0, false
	}
	sp.advance()
	sp.parseType()
	if !sp.ok || !sp.atWord(moxierun.Lit("null")) {
		return 0, false
	}
	sp.advance()
	off := int64(0)
	_ = off
	cur := ty
	_ = cur
	first := true
	_ = first
	for sp.atPunct(',') {
		sp.advance()
		sp.parseType()
		if !sp.ok || sp.tok.kind != kInt {
			return 0, false
		}
		idx := int32(spanIntSigned(e.src, sp.tok.off, sp.tok.len))
		_ = idx
		sp.advance()
		if first {
			st := e.tt.size(cur)
			_ = st
			if st < 1 {
				st = 1
			}
			off += int64(idx) * int64(st)
			first = false
			continue
		}
		k := e.tt.kind(cur)
		_ = k
		if k == tkStruct {
			off += int64(e.tt.fieldOffset(cur, idx))
			cur = e.tt.fieldAt(cur, idx)
			continue
		}
		if k == tkArray {
			es := e.tt.size(e.tt.recs[cur].elem)
			_ = es
			off += int64(idx) * int64(es)
			cur = e.tt.recs[cur].elem
			continue
		}
		return 0, false
	}
	if !sp.atPunct(')') {
		return 0, false
	}
	return off, true
}

func (e *Emitter) evalConstGlobal(o Operand) (nameOff int32, nameLen int32, ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).evalConstGlobal called on nil"))
	}
	if o.off <= 0 || o.len <= 0 {
		return 0, 0, false
	}
	c := Ctx{src: e.src, tt: e.tt, mod: e.m}
	_ = c
	sp := P{ok: true, ctx: &c}
	_ = sp
	sp.lx.src = e.src
	sp.lx.n = int32(int32(len(e.src)))
	sp.lx.pos = o.off
	sp.lx.line = 1
	sp.advance()
	if !(sp.atWord(moxierun.Lit("ptrtoint")) || sp.atWord(moxierun.Lit("bitcast")) || sp.atWord(moxierun.Lit("inttoptr"))) {
		return 0, 0, false
	}
	sp.advance()
	if !sp.atPunct('(') {
		return 0, 0, false
	}
	sp.advance()
	sp.parseType()
	if !sp.ok || sp.tok.kind != kGlobal {
		return 0, 0, false
	}
	nameOff = sp.tok.off
	nameLen = sp.tok.len
	sp.advance()
	if !sp.atWord(moxierun.Lit("to")) {
		return 0, 0, false
	}
	sp.advance()
	sp.parseType()
	if !sp.ok || !sp.atPunct(')') {
		return 0, 0, false
	}
	return nameOff, nameLen, true
}

func (e *Emitter) isTls(nameOff int32, nameLen int32) (tls bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).isTls called on nil"))
	}
	sidx, ok := e.m.syms.get(e.src, nameOff, nameLen)
	_ = sidx
	_ = ok
	if !ok {
		return false
	}
	if e.m.symRecs[sidx].tls == 1 {
		return true
	}
	if e.m.symRecs[sidx].kind != symGlobal {
		return false
	}
	gi := e.m.symRecs[sidx].funcIdx
	_ = gi
	if gi < 0 || gi >= e.m.nGlobals {
		return false
	}
	return e.m.globals[gi].tls == 1
}

func (e *Emitter) emitGlobalAddr(o Operand, reg int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).emitGlobalAddr called on nil"))
	}
	if e.isTls(o.off, o.len) {

		e.b(0x64)
		e.rex(1, reg, 0)
		e.b(0x8b)
		e.b(0x04 | byte((reg&7)<<3))
		e.b(0x25)
		e.i32(0)

		e.rex(1, reg, reg)
		e.b(0x8d)
		e.b(0x80 | byte((reg&7)<<3) | byte(reg&7))
		if (reg & 7) == 4 {
			e.b(0x24 | byte(reg&7))
		}
		at2 := int32(int32(len(e.code)))
		_ = at2
		e.i32(0)
		e.rel = moxierun.Push(e.rel, Reloc{at: at2, nameOff: o.off, nameLen: o.len, addend: 0, typ: rX86Tpoff32})
		return
	}
	e.rex(1, reg, 0)
	e.b(0x8d)
	e.b(0x05 | byte((reg&7)<<3))
	at := int32(int32(len(e.code)))
	_ = at
	e.i32(0)
	e.rel = moxierun.Push(e.rel, Reloc{at: at, nameOff: o.off, nameLen: o.len, addend: -4, typ: rX86Pc32})
}

func (e *Emitter) loadOp(o Operand, reg int32, signed bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).loadOp called on nil"))
	}
	switch o.kind {
	case okLocal:
		e.loadVal(int32(o.val), reg, signed)
	case okInt:
		e.movRegImm64(reg, o.val)
	case okGlobal:
		e.emitGlobalAddr(o, reg)
	case okAgg:
		e.bad(moxierun.Lit("aggregate constant operand is not supported yet"), e.line)
	case okFloat:
		e.movRegImm64(reg, o.val)
	case okExpr:
		if noff, nlen, gok := e.evalConstGlobal(o); gok {
			e.emitGlobalAddr(Operand{kind: okGlobal, off: noff, len: nlen}, reg)
			return
		}
		if v, vok := e.evalConstExpr(o); vok {
			e.movRegImm64(reg, v)
			return
		}
		e.bad(moxierun.Lit("constant expression operand is not supported yet"), e.line)
	default:
		e.bad(moxierun.Lit("unsupported operand"), e.line)
	}
}

func (e *Emitter) storeRes(in *Instr, reg int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).storeRes called on nil"))
	}
	if in.res >= 0 {
		e.storeVal(in.res, reg)
	}
}

func (e *Emitter) argIsInt(ty int32) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).argIsInt called on nil"))
	}
	k := e.tt.kind(ty)
	_ = k
	return k == tkInt || k == tkPtr
}

func (e *Emitter) phiIndex(inIdx int32) (i int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).phiIndex called on nil"))
	}
	n := int32(0)
	_ = n
	for j := e.fn.firstIns; j < inIdx; j++ {
		if e.m.instrs[j].op == opPhi {
			n++
		}
	}
	return n
}

func (e *Emitter) emitPhiCopies(fromBlk int32, toBlk int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).emitPhiCopies called on nil"))
	}
	m := e.m
	_ = m
	blk := m.blocks[toBlk]
	_ = blk

	for i := blk.first; i < blk.first+blk.n; i++ {
		in := m.instrs[i]
		_ = in
		if in.op != opPhi {
			break
		}
		found := int32(-1)
		_ = found
		for k := int32(0); k+1 < in.n; k += 2 {
			if m.ops[in.first+k+1].aux == fromBlk {
				found = in.first + k
				break
			}
		}
		if found < 0 {
			e.bad(moxierun.Lit("phi has no incoming value for this edge"), in.line)
			return
		}
		o := m.ops[found]
		_ = o
		pi := e.phiIndex(i)
		_ = pi
		size := e.tt.size(in.ty)
		_ = size
		if e.isAgg(in.ty) {
			if o.kind == okAgg {
				e.materializeAgg(o, -e.phiTmp[pi])
				continue
			}
			if o.kind == okInt {

				e.zeroMem(regRBP, -e.phiTmp[pi], size)
				continue
			}
			if o.kind != okLocal {
				e.bad(moxierun.Lit("phi incoming aggregate is not a value"), in.line)
				return
			}
			e.copyMem(regRBP, -e.phiTmp[pi], regRBP, -m.vals[int32(o.val)].slot, size)
			continue
		}
		e.loadOp(o, regRAX, false)
		if !e.ok {
			return
		}
		e.storeReg(regRBP, -e.phiTmp[pi], regRAX, 8)
	}

	for i := blk.first; i < blk.first+blk.n; i++ {
		in := m.instrs[i]
		_ = in
		if in.op != opPhi {
			break
		}
		pi := e.phiIndex(i)
		_ = pi
		if e.isAgg(in.ty) {
			e.copyMem(regRBP, -m.vals[in.res].slot, regRBP, -e.phiTmp[pi], e.tt.size(in.ty))
			continue
		}
		e.loadReg(regRAX, regRBP, -e.phiTmp[pi], 8, false)
		e.storeReg(regRBP, -m.vals[in.res].slot, regRAX, e.valSize(in.ty))
	}
}

func skipWrittenType(lx *Lexer) {
	t := lx.next()
	_ = t
	if t.kind == kLocal || t.kind == kWord {
		return
	}
	if t.kind != kPunct || (t.ch != '{' && t.ch != '[') {
		return
	}
	open := t.ch
	_ = open
	clos := byte('}')
	_ = clos
	if open == '[' {
		clos = ']'
	}
	depth := int32(1)
	_ = depth
	for lx.pos < lx.n && depth > 0 {
		u := lx.next()
		_ = u
		if u.kind == kEOF {
			return
		}
		if u.kind == kPunct {
			if u.ch == open {
				depth++
			} else if u.ch == clos {
				depth--
			}
		}
	}
}

func eatComma(lx *Lexer) {
	save := lx.pos
	_ = save
	t := lx.next()
	_ = t
	if t.kind == kPunct && t.ch == ',' {
		return
	}
	lx.pos = save
}

func (e *Emitter) materializeAgg(o Operand, dstDisp int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).materializeAgg called on nil"))
	}
	lx := Lexer{src: e.src, n: int32(int32(len(e.src))), pos: o.off, line: 1}
	_ = lx
	e.fillAggAt(o.ty, dstDisp, &lx, true)
}

func (e *Emitter) fillAggAt(ty int32, base int32, lx *Lexer, top bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).fillAggAt called on nil"))
	}
	if !e.ok {
		return
	}
	k := e.tt.kind(ty)
	_ = k
	if k == tkStruct || k == tkArray {
		if !top {
			skipWrittenType(lx)
		}
		lx.next()
		if k == tkStruct {
			off := int32(0)
			_ = off
			for i := int32(0); i < e.tt.recs[ty].count; i++ {
				f := e.tt.fieldAt(ty, i)
				_ = f
				off = roundUp(off, e.tt.align(f))
				e.fillAggAt(f, base+off, lx, false)
				eatComma(lx)
				off += e.tt.size(f)
			}
		} else {
			elem := e.tt.recs[ty].elem
			_ = elem
			es := e.tt.size(elem)
			_ = es
			for i := int32(0); i < e.tt.recs[ty].n; i++ {
				e.fillAggAt(elem, base+i*es, lx, false)
				eatComma(lx)
			}
		}
		lx.next()
		return
	}
	if !top {
		skipWrittenType(lx)
	}
	v := lx.next()
	_ = v
	size := e.valSize(ty)
	_ = size
	if v.kind == kGlobal {
		e.emitGlobalAddr(Operand{kind: okGlobal, off: v.off, len: v.len}, regRAX)
		e.storeReg(regRBP, base, regRAX, 8)
		return
	}
	if v.kind == kInt {
		e.movRegImm64(regRAX, spanIntSigned(e.src, v.off, v.len))
		e.storeReg(regRBP, base, regRAX, size)
		return
	}
	if v.kind == kFloat {
		bits, fok := floatBitsOf(e.src, v.off, v.len, e.tt.kind(ty) == tkFloat)
		_ = bits
		_ = fok
		if !fok {
			e.bad(moxierun.Lit("malformed floating literal in an aggregate constant"), e.line)
			return
		}
		e.movRegImm64(regRAX, bits)
		e.storeReg(regRBP, base, regRAX, size)
		return
	}
	if v.kind == kWord && (spanEq(e.src, v.off, v.len, moxierun.Lit("null")) || spanEq(e.src, v.off, v.len, moxierun.Lit("undef")) || spanEq(e.src, v.off, v.len, moxierun.Lit("poison")) || spanEq(e.src, v.off, v.len, moxierun.Lit("zeroinitializer"))) {
		e.movRegImm64(regRAX, 0)
		e.storeReg(regRBP, base, regRAX, size)
		return
	}
	e.bad(moxierun.Lit("unsupported aggregate constant element"), e.line)
}

func (e *Emitter) narrowOp(o Operand, reg int32, signed bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).narrowOp called on nil"))
	}
	if o.kind != okInt || o.ty < 0 {
		e.loadOp(o, reg, signed)
		return
	}
	bits := e.tt.bits(o.ty)
	_ = bits
	if bits <= 0 || bits >= 64 {
		e.loadOp(o, reg, signed)
		return
	}
	mask := (int64(1) << bits) - 1
	_ = mask
	v := o.val & mask
	_ = v
	if signed && v > mask/2 {
		v = v - mask - 1
	}
	e.movRegImm64(reg, v)
}

func (e *Emitter) copyArm(o Operand, dstDisp int32, ty int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).copyArm called on nil"))
	}
	size := e.tt.size(ty)
	_ = size
	switch o.kind {
	case okLocal:
		e.copyMem(regRBP, dstDisp, regRBP, -e.m.vals[int32(o.val)].slot, size)
	case okAgg:
		e.materializeAgg(o, -e.constTmp)
		e.copyMem(regRBP, dstDisp, regRBP, -e.constTmp, size)
	case okInt:
		e.zeroMem(regRBP, dstDisp, size)
	default:
		e.bad(moxierun.Lit("select arm is not a value"), e.line)
	}
}

func (e *Emitter) copyMem(dstBase int32, dstDisp int32, srcBase int32, srcDisp int32, size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).copyMem called on nil"))
	}
	off := int32(0)
	_ = off
	for size-off >= 8 {
		e.loadReg(regRAX, srcBase, srcDisp+off, 8, false)
		e.storeReg(dstBase, dstDisp+off, regRAX, 8)
		off += 8
	}
	if size-off >= 4 {
		e.loadReg(regRAX, srcBase, srcDisp+off, 4, false)
		e.storeReg(dstBase, dstDisp+off, regRAX, 4)
		off += 4
	}
	if size-off >= 2 {
		e.loadReg(regRAX, srcBase, srcDisp+off, 2, false)
		e.storeReg(dstBase, dstDisp+off, regRAX, 2)
		off += 2
	}
	if size-off >= 1 {
		e.loadReg(regRAX, srcBase, srcDisp+off, 1, false)
		e.storeReg(dstBase, dstDisp+off, regRAX, 1)
		off++
	}
}

func (e *Emitter) zeroMem(base int32, disp int32, size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).zeroMem called on nil"))
	}
	e.b(0x31)
	e.b(0xc0)
	off := int32(0)
	_ = off
	for size-off >= 8 {
		e.storeReg(base, disp+off, regRAX, 8)
		off += 8
	}
	if size-off >= 4 {
		e.storeReg(base, disp+off, regRAX, 4)
		off += 4
	}
	if size-off >= 2 {
		e.storeReg(base, disp+off, regRAX, 2)
		off += 2
	}
	if size-off >= 1 {
		e.storeReg(base, disp+off, regRAX, 1)
		off++
	}
}

func (e *Emitter) isAgg(ty int32) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).isAgg called on nil"))
	}
	k := e.tt.kind(ty)
	_ = k
	return k == tkStruct || k == tkArray
}

func (e *Emitter) aggOffset(ty int32, first int32, n int32) (off int32, cur int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).aggOffset called on nil"))
	}
	cur = ty
	for k := int32(0); k < n; k++ {
		o := e.m.ops[first+k]
		_ = o
		if o.kind != okInt {
			e.bad(moxierun.Lit("non-constant aggregate index"), e.line)
			return 0, cur
		}
		idx := int32(o.val)
		_ = idx
		if e.tt.kind(cur) == tkStruct {
			off += e.tt.fieldOffset(cur, idx)
			cur = e.tt.fieldAt(cur, idx)
			continue
		}
		if e.tt.kind(cur) == tkArray {
			off += idx * e.tt.size(e.tt.recs[cur].elem)
			cur = e.tt.recs[cur].elem
			continue
		}
		e.bad(moxierun.Lit("aggregate index on a scalar"), e.line)
		return 0, cur
	}
	return off, cur
}

func (e *Emitter) addScaledIndex(o Operand, stride int32, base int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).addScaledIndex called on nil"))
	}

	signed := o.ty >= 0 && e.tt.bits(o.ty) > 0 && e.tt.bits(o.ty) < 64
	_ = signed
	e.loadOp(o, regRCX, signed)
	if stride != 1 {
		e.movRegImm64(regRDX, int64(stride))
		e.rex(1, regRCX, regRDX)
		e.b(0x0f)
		e.b(0xaf)
		e.b(modrmReg(regRCX, regRDX))
	}
	e.rex(1, regRCX, base)
	e.b(0x01)
	e.b(modrmReg(regRCX, base))
}

func (e *Emitter) emitGep(in *Instr) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).emitGep called on nil"))
	}
	m := e.m
	_ = m
	tt := e.tt
	_ = tt
	if in.n < 2 {
		e.bad(moxierun.Lit("getelementptr with no base"), in.line)
		return
	}
	e.loadOp(m.ops[in.first], regRAX, false)
	ty := in.ty
	_ = ty
	off := int32(0)
	_ = off
	first := true
	_ = first
	for k := int32(1); k < in.n; k++ {
		o := m.ops[in.first+k]
		_ = o
		idx := int32(0)
		_ = idx
		idxKnown := o.kind == okInt
		_ = idxKnown
		if idxKnown {
			idx = int32(o.val)
		}

		if first {

			if tt.kind(ty) == tkVoid {
				e.bad(moxierun.Lit("getelementptr on a void element type"), in.line)
				return
			}
			stride0 := tt.size(ty)
			_ = stride0
			if stride0 < 1 {
				stride0 = 1
			}
			if idxKnown {
				off += idx * stride0
			} else {
				e.addScaledIndex(o, stride0, regRAX)
			}
			first = false
			continue
		}
		k0 := tt.kind(ty)
		_ = k0
		if k0 == tkStruct {
			if !idxKnown {
				e.bad(moxierun.Lit("dynamic struct index"), in.line)
				return
			}
			off += tt.fieldOffset(ty, idx)
			ty = tt.fieldAt(ty, idx)
			continue
		}
		if k0 == tkArray {
			strideA := tt.size(tt.recs[ty].elem)
			_ = strideA
			if strideA < 1 {
				strideA = 1
			}
			if idxKnown {
				off += idx * strideA
			} else {
				e.addScaledIndex(o, strideA, regRAX)
			}
			ty = tt.recs[ty].elem
			continue
		}

		e.bad(moxierun.Lit("getelementptr index into a non-aggregate element type"), in.line)
		return
	}
	if off != 0 {
		e.addRaxImm(off)
	}
	e.storeRes(in, regRAX)
}

type Leaf struct {
	off int32
	ty  int32
}

func (e *Emitter) leaves(ty int32, base int32, out []Leaf) (res []Leaf) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).leaves called on nil"))
	}
	k := e.tt.kind(ty)
	_ = k
	if k == tkStruct {
		off := int32(0)
		_ = off
		for i := int32(0); i < e.tt.recs[ty].count; i++ {
			f := e.tt.fieldAt(ty, i)
			_ = f
			off = roundUp(off, e.tt.align(f))
			out = e.leaves(f, base+off, out)
			off += e.tt.size(f)
		}
		return out
	}
	if k == tkArray {
		elem := e.tt.recs[ty].elem
		_ = elem
		sz := e.tt.size(elem)
		_ = sz
		for i := int32(0); i < e.tt.recs[ty].n; i++ {
			out = e.leaves(elem, base+i*sz, out)
		}
		return out
	}
	out = moxierun.Push(out, Leaf{off: base, ty: ty})
	return out
}

func (e *Emitter) leafIsSse(ty int32) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).leafIsSse called on nil"))
	}
	k := e.tt.kind(ty)
	_ = k
	return k == tkFloat || k == tkDouble
}

func (e *Emitter) isMemReturn(ty int32) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).isMemReturn called on nil"))
	}
	ls := e.leaves(ty, 0, make([]Leaf, 0))
	_ = ls
	ni := int32(0)
	_ = ni
	ns := int32(0)
	_ = ns
	for i := int32(0); i < int32(int32(len(ls))); i++ {
		if e.leafIsSse(ls[i].ty) {
			ns++
		} else {
			ni++
		}
	}
	return ni > 3 || ns > 4
}

var retIntReg = []int32{regRAX, regRDX, regRCX}

func (e *Emitter) emitCall(in *Instr) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).emitCall called on nil"))
	}
	m := e.m
	_ = m
	if in.n < 1 {
		e.bad(moxierun.Lit("call with no callee"), in.line)
		return
	}
	callee := m.ops[in.first]
	_ = callee
	if callee.kind == okExpr {
		e.emitAsm(in, callee)
		return
	}
	indirect := false
	_ = indirect
	if callee.kind == okLocal {
		indirect = true
	} else if callee.kind != okGlobal {
		e.bad(moxierun.Lit("unsupported callee"), in.line)
		return
	}

	if callee.kind == okGlobal {
		nm := []byte(spanText(e.src, callee.off, callee.len))
		_ = nm
		if e.emitIntrinsic(in, []byte(nm)) {
			return
		}
	}
	mem := false
	_ = mem
	if in.ty >= 0 && e.tt.kind(in.ty) != tkVoid {
		mem = e.isMemReturn(in.ty)
	}
	if mem && in.res < 0 {
		e.bad(moxierun.Lit("aggregate call result is unused; no sret buffer"), in.line)
		return
	}

	nStack := int32(0)
	_ = nStack
	intN := int32(0)
	_ = intN
	sseN := int32(0)
	_ = sseN
	if mem {
		intN = 1
	}
	for k := int32(1); k < in.n; k++ {
		o := m.ops[in.first+k]
		_ = o
		ls := e.leaves(o.ty, 0, make([]Leaf, 0))
		_ = ls
		for j := int32(0); j < int32(int32(len(ls))); j++ {
			if e.leafIsSse(ls[j].ty) {
				if sseN < 8 {
					sseN++
				} else {
					nStack++
				}
				continue
			}
			if intN < 6 {
				intN++
			} else {
				nStack++
			}
		}
	}
	stackBytes := roundUp(nStack*8, 16)
	_ = stackBytes
	if stackBytes > 0 {
		e.b(0x48)
		e.b(0x81)
		e.b(0xec)
		e.i32(stackBytes)
	}
	if mem {
		e.leaRegDisp(regRDI, regRBP, -m.vals[in.res].slot)
	}
	intN = 0
	if mem {
		intN = 1
	}
	sseN = 0
	stackK := int32(0)
	_ = stackK
	for k := int32(1); k < in.n; k++ {
		o := m.ops[in.first+k]
		_ = o
		scalar := !e.isAgg(o.ty)
		_ = scalar
		if scalar && o.kind == okFloat {
			dbl := e.isDouble(o.ty)
			_ = dbl
			e.movRegImm64(regRAX, o.val)
			if sseN < 8 {
				e.movqXmmGpr(sseN, regRAX)
				sseN++
			} else {

				e.movqXmmGpr(8, regRAX)
				e.movsMemXmm(regRSP, stackK*8, 8, dbl)
				stackK++
			}
			continue
		}
		if scalar && (o.kind == okInt || o.kind == okGlobal) {
			if intN >= 6 {
				e.loadOp(o, regRAX, false)
				e.storeReg(regRSP, stackK*8, regRAX, 8)
				stackK++
				continue
			}
			e.loadOp(o, intArgReg[intN], false)
			intN++
			continue
		}
		if e.isAgg(o.ty) {
			cbase := int32(0)
			_ = cbase
			if o.kind == okAgg {
				e.materializeAgg(o, -e.constTmp)
				cbase = e.constTmp
			} else if o.kind == okInt {
				e.zeroMem(regRBP, -e.constTmp, e.tt.size(o.ty))
				cbase = e.constTmp
			} else if o.kind == okLocal {
				cbase = m.vals[int32(o.val)].slot
			} else {
				e.bad(moxierun.Lit("call argument is not a value"), in.line)
				return
			}
			cls := e.leaves(o.ty, 0, make([]Leaf, 0))
			_ = cls
			for j := int32(0); j < int32(int32(len(cls))); j++ {
				lf := cls[j]
				_ = lf
				if e.leafIsSse(lf.ty) {
					dbl := e.isDouble(lf.ty)
					_ = dbl
					if sseN < 8 {
						e.movsXmmMem(sseN, regRBP, -cbase+lf.off, dbl)
						sseN++
					} else {
						e.movsXmmMem(0, regRBP, -cbase+lf.off, dbl)
						e.movsMemXmm(regRSP, stackK*8, 0, dbl)
						stackK++
					}
					continue
				}
				if intN < 6 {
					e.loadReg(intArgReg[intN], regRBP, -cbase+lf.off, e.valSize(lf.ty), false)
					intN++
				} else {
					e.loadReg(regRAX, regRBP, -cbase+lf.off, e.valSize(lf.ty), false)
					e.storeReg(regRSP, stackK*8, regRAX, 8)
					stackK++
				}
			}
			continue
		}
		if o.kind != okLocal {
			e.bad(moxierun.Lit("call argument is not a value"), in.line)
			return
		}
		base := m.vals[int32(o.val)].slot
		_ = base
		ls := e.leaves(o.ty, 0, make([]Leaf, 0))
		_ = ls
		for j := int32(0); j < int32(int32(len(ls))); j++ {
			lf := ls[j]
			_ = lf
			if e.leafIsSse(lf.ty) {
				dbl := e.isDouble(lf.ty)
				_ = dbl
				if sseN < 8 {
					e.movsXmmMem(sseN, regRBP, -base+lf.off, dbl)
					sseN++
				} else {

					e.movsXmmMem(8, regRBP, -base+lf.off, dbl)
					e.movsMemXmm(regRSP, stackK*8, 8, dbl)
					stackK++
				}
				continue
			}
			if intN < 6 {
				e.loadReg(intArgReg[intN], regRBP, -base+lf.off, e.valSize(lf.ty), false)
				intN++
			} else {
				e.loadReg(regRAX, regRBP, -base+lf.off, e.valSize(lf.ty), false)
				e.storeReg(regRSP, stackK*8, regRAX, 8)
				stackK++
			}
		}
	}
	_ = sseN
	if indirect {
		e.loadVal(int32(callee.val), regR11, false)
		e.rex(0, 0, regR11)
		e.b(0xff)
		e.b(modrmReg(2, regR11))
	} else {
		e.b(0xe8)
		at := int32(int32(len(e.code)))
		_ = at
		e.i32(0)
		e.rel = moxierun.Push(e.rel, Reloc{at: at, nameOff: callee.off, nameLen: callee.len, addend: -4, typ: rX86Plt32})
	}
	if stackBytes > 0 {
		e.b(0x48)
		e.b(0x81)
		e.b(0xc4)
		e.i32(stackBytes)
	}
	if mem {
		return
	}
	if in.res >= 0 && in.ty >= 0 && e.tt.kind(in.ty) != tkVoid {
		ls := e.leaves(in.ty, 0, make([]Leaf, 0))
		_ = ls
		di := int32(0)
		_ = di
		dxi := int32(0)
		_ = dxi
		for j := int32(0); j < int32(int32(len(ls))); j++ {
			lf := ls[j]
			_ = lf
			if e.leafIsSse(lf.ty) {
				if dxi >= 4 {
					e.bad(moxierun.Lit("too many SSE return leaves"), in.line)
					return
				}
				if dxi < 2 {
					e.movsMemXmm(regRBP, -m.vals[in.res].slot+lf.off, dxi, e.isDouble(lf.ty))
				} else {
					e.fstplMem(regRBP, -m.vals[in.res].slot+lf.off)
				}
				dxi++
				continue
			}
			if di >= 3 {
				e.bad(moxierun.Lit("too many INTEGER return leaves"), in.line)
				return
			}
			e.storeVal2(in.res, lf.off, retIntReg[di], e.valSize(lf.ty))
			di++
		}
	}
}

func (e *Emitter) emitAsm(in *Instr, body Operand) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).emitAsm called on nil"))
	}
	m := e.m
	_ = m
	tmpl := moxierun.Lit("leaq 1f(%rip), %rax\\0Amovq %rax, 8($1)\\0Axorq %rax, %rax\\0A1:")
	_ = tmpl
	if !spanEq(e.src, body.off, body.len, tmpl) {
		e.bad(moxierun.Lit("inline asm template is not the defer-frame one"), in.line)
		return
	}
	if in.n < 2 {
		e.bad(moxierun.Lit("defer asm with no frame argument"), in.line)
		return
	}
	e.loadOp(m.ops[in.first+1], regR10, false)
	if !e.ok {
		return
	}
	end := e.newLabel()
	_ = end
	e.b(0x48)
	e.b(0x8d)
	e.b(0x05)
	at := int32(int32(len(e.code)))
	_ = at
	e.i32(0)
	e.addFix(at, end)
	e.rex(1, regRAX, regR10)
	e.b(0x89)
	e.b(0x42)
	e.b(0x08)
	e.b(0x31)
	e.b(0xc0)
	e.bind(end)
	if in.res >= 0 {
		e.storeRes(in, regRAX)
	}
}

func (e *Emitter) canarySave() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).canarySave called on nil"))
	}
	if !emitOpts.canary {
		return
	}
	e.loadReg(regRAX, regRBP, 8, 8, false)
	e.storeReg(regRBP, -e.canarySlot, regRAX, 8)
}

func (e *Emitter) canaryCheck() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).canaryCheck called on nil"))
	}
	if !emitOpts.canary {
		return
	}
	e.loadReg(regR11, regRBP, 8, 8, false)
	e.rex(1, regR11, regRBP)
	e.b(0x3b)
	e.modrmMem32(regR11, regRBP, -e.canarySlot)
	ok := e.newLabel()
	_ = ok
	e.jcc(0x84, ok)
	e.b(0x0f)
	e.b(0x0b)
	e.bind(ok)
}

func (e *Emitter) emitIntrinsic(in *Instr, nm []byte) (handled bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).emitIntrinsic called on nil"))
	}
	m := e.m
	_ = m
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.memset.p0.i64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.memset.p0.i32")) {
		if in.n < 4 {
			e.bad(moxierun.Lit("memset with too few arguments"), in.line)
			return true
		}
		e.loadOp(m.ops[in.first+1], regRDI, false)
		e.loadOp(m.ops[in.first+2], regRAX, false)
		e.loadOp(m.ops[in.first+3], regRCX, false)
		e.b(0xf3)
		e.b(0xaa)
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.memcpy.p0.p0.i64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.memcpy.p0.p0.i32")) {
		if in.n < 4 {
			e.bad(moxierun.Lit("memcpy with too few arguments"), in.line)
			return true
		}
		e.loadOp(m.ops[in.first+1], regRDI, false)
		e.loadOp(m.ops[in.first+2], regRSI, false)
		e.loadOp(m.ops[in.first+3], regRCX, false)
		e.b(0xf3)
		e.b(0xa4)
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.stacksave.p0")) {

		e.b(0x48)
		e.b(0x89)
		e.b(0xe0)
		if in.res >= 0 {
			e.storeRes(in, regRAX)
		}
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.stackrestore.p0")) {
		if in.n >= 2 {
			e.loadOp(m.ops[in.first+1], regRAX, false)
			e.b(0x48)
			e.b(0x89)
			e.b(0xc4)
		}
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.trap")) {
		e.b(0x0f)
		e.b(0x0b)
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.sqrt.f64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.sqrt.f32")) {
		dbl := moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.sqrt.f64"))
		_ = dbl
		if in.n < 2 {
			e.bad(moxierun.Lit("sqrt with no argument"), in.line)
			return true
		}
		o := m.ops[in.first+1]
		_ = o
		if o.kind == okLocal {
			if dbl {
				e.b(0xf2)
			} else {
				e.b(0xf3)
			}
			e.b(0x0f)
			e.b(0x51)
			e.modrmMem32(0, regRBP, -m.vals[int32(o.val)].slot)
		} else {
			e.loadOpF(o, 0, dbl)
			if dbl {
				e.b(0xf2)
			} else {
				e.b(0xf3)
			}
			e.b(0x0f)
			e.b(0x51)
			e.b(0xc0)
		}
		if in.res >= 0 {
			e.storeResF(in, 0, dbl)
		}
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.fabs.f64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.fabs.f32")) {
		dbl := moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.fabs.f64"))
		_ = dbl
		if in.n < 2 {
			e.bad(moxierun.Lit("fabs with no argument"), in.line)
			return true
		}
		e.loadOpF(m.ops[in.first+1], 0, dbl)
		if dbl {
			e.movRegImm64(regRAX, 9223372036854775807)
		} else {
			e.movRegImm64(regRAX, 0x7fffffff)
		}
		e.movqXmmGpr(1, regRAX)
		if dbl {
			e.b(0x66)
		}
		e.b(0x0f)
		e.b(0x54)
		e.b(0xc1)
		if in.res >= 0 {
			e.storeResF(in, 0, dbl)
		}
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.fma.f64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.fma.f32")) {
		dbl := strHasSuffix([]byte(nm), moxierun.Lit("f64"))
		_ = dbl
		libc := moxierun.Lit("fma")
		_ = libc
		if !dbl {
			libc = moxierun.Lit("fmaf")
		}
		if in.n < 4 {
			e.bad(moxierun.Lit("fma with too few arguments"), in.line)
			return true
		}
		e.loadOpF(m.ops[in.first+1], 0, dbl)
		e.loadOpF(m.ops[in.first+2], 1, dbl)
		e.loadOpF(m.ops[in.first+3], 2, dbl)
		e.b(0xe8)
		at := int32(int32(len(e.code)))
		_ = at
		e.i32(0)
		e.rel = moxierun.Push(e.rel, Reloc{at: at, addend: -4, typ: rX86Plt32, name: libc})
		if in.res >= 0 {
			e.storeResF(in, 0, dbl)
		}
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.minnum.f64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.minnum.f32")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.maxnum.f64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.maxnum.f32")) {
		dbl := strHasSuffix([]byte(nm), moxierun.Lit("f64"))
		_ = dbl
		op := byte(0x5d)
		_ = op
		if strHasPrefix([]byte(nm), moxierun.Lit("llvm.maxnum")) {
			op = 0x5f
		}
		if in.n < 3 {
			e.bad(moxierun.Lit("minnum/maxnum with too few arguments"), in.line)
			return true
		}
		e.loadOpF(m.ops[in.first+1], 0, dbl)
		if m.ops[in.first+2].kind == okLocal {
			e.xmmArith(op, 0, regRBP, -m.vals[int32(m.ops[in.first+2].val)].slot, dbl)
		} else {
			e.loadOpF(m.ops[in.first+2], 1, dbl)
			if dbl {
				e.b(0xf2)
			} else {
				e.b(0xf3)
			}
			e.b(0x0f)
			e.b(op)
			e.b(0xc1)
		}
		if in.res >= 0 {
			e.storeResF(in, 0, dbl)
		}
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.copysign.f64")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.copysign.f32")) {
		dbl := strHasSuffix([]byte(nm), moxierun.Lit("f64"))
		_ = dbl
		if in.n < 3 {
			e.bad(moxierun.Lit("copysign with too few arguments"), in.line)
			return true
		}
		e.loadOpF(m.ops[in.first+2], 1, dbl)
		e.loadOpF(m.ops[in.first+1], 0, dbl)
		if dbl {
			e.movRegImm64(regRAX, 9223372036854775807)
		} else {
			e.movRegImm64(regRAX, 0x7fffffff)
		}
		e.movqXmmGpr(2, regRAX)
		if dbl {
			e.b(0x66)
		}
		e.b(0x0f)
		e.b(0x54)
		e.b(0xc2)
		if dbl {
			e.movRegImm64(regRAX, -9223372036854775808)
		} else {
			e.movRegImm64(regRAX, 0x80000000)
		}
		e.movqXmmGpr(3, regRAX)
		if dbl {
			e.b(0x66)
		}
		e.b(0x0f)
		e.b(0x54)
		e.b(0xd9)
		if dbl {
			e.b(0x66)
		}
		e.b(0x0f)
		e.b(0x56)
		e.b(0xc1)
		if in.res >= 0 {
			e.storeResF(in, 0, dbl)
		}
		return true
	}
	if e.libcFloatCall(in, []byte(nm)) {
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.lifetime.start.p0")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.lifetime.end.p0")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.lifetime.start")) || moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.lifetime.end")) {
		return true
	}
	if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.returnaddress")) {
		e.loadReg(regRAX, regRBP, 8, 8, false)
		if in.res >= 0 {
			e.storeRes(in, regRAX)
		}
		return true
	}
	if strHasPrefix([]byte(nm), moxierun.Lit("llvm.dbg.")) {
		return true
	}
	if strHasPrefix([]byte(nm), moxierun.Lit("llvm.")) {
		e.bad(moxierun.Concat(moxierun.Lit("unsupported intrinsic: "), []byte(nm)), in.line)
		return true
	}
	return false
}

func (e *Emitter) libcFloatCall(in *Instr, nm []byte) (handled bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).libcFloatCall called on nil"))
	}
	base := moxierun.Lit("")
	_ = base
	dbl := false
	_ = dbl
	if strHasPrefix([]byte(nm), moxierun.Lit("llvm.floor.f")) {
		base = moxierun.Lit("floor")
	} else if strHasPrefix([]byte(nm), moxierun.Lit("llvm.ceil.f")) {
		base = moxierun.Lit("ceil")
	} else if strHasPrefix([]byte(nm), moxierun.Lit("llvm.trunc.f")) {
		base = moxierun.Lit("trunc")
	} else if strHasPrefix([]byte(nm), moxierun.Lit("llvm.rint.f")) {
		base = moxierun.Lit("rint")
	} else if strHasPrefix([]byte(nm), moxierun.Lit("llvm.round.f")) {
		base = moxierun.Lit("round")
	} else if strHasPrefix([]byte(nm), moxierun.Lit("llvm.nearbyint.f")) {
		base = moxierun.Lit("nearbyint")
	} else {
		return false
	}
	if strHasSuffix([]byte(nm), moxierun.Lit("f64")) {
		dbl = true
	} else if strHasSuffix([]byte(nm), moxierun.Lit("f32")) {
		base = moxierun.Concat([]byte(base), moxierun.Lit("f"))
	} else {
		return false
	}
	if in.n < 2 {
		e.bad(moxierun.Lit("rounding intrinsic with no argument"), in.line)
		return true
	}
	e.loadOpF(e.m.ops[in.first+1], 0, dbl)
	e.b(0xe8)
	at := int32(int32(len(e.code)))
	_ = at
	e.i32(0)
	e.rel = moxierun.Push(e.rel, Reloc{at: at, addend: -4, typ: rX86Plt32, name: base})
	if in.res >= 0 {
		e.storeResF(in, 0, dbl)
	}
	return true
}

func (e *Emitter) emitInstr(idx int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).emitInstr called on nil"))
	}
	m := e.m
	_ = m
	in := m.instrs[idx]
	_ = in
	e.line = in.line
	switch in.op {
	case opFAdd, opFSub, opFMul, opFDiv:
		dbl := e.isDouble(in.ty)
		e.loadOpF(m.ops[in.first], 0, dbl)
		op := byte(0x58)
		if in.op == opFSub {
			op = 0x5c
		} else if in.op == opFMul {
			op = 0x59
		} else if in.op == opFDiv {
			op = 0x5e
		}
		if m.ops[in.first+1].kind == okLocal {
			e.xmmArith(op, 0, regRBP, -m.vals[int32(m.ops[in.first+1].val)].slot, dbl)
		} else {

			e.loadOpF(m.ops[in.first+1], 1, dbl)
			if dbl {
				e.b(0xf2)
			} else {
				e.b(0xf3)
			}
			e.b(0x0f)
			e.b(op)
			e.b(0xc1)
		}
		e.storeResF(&in, 0, dbl)
	case opFcmp:
		dbl := e.isDouble(in.ty)
		e.loadOpF(m.ops[in.first], 0, dbl)
		if m.ops[in.first+1].kind == okLocal {
			e.ucomis(0, regRBP, -m.vals[int32(m.ops[in.first+1].val)].slot, dbl)
		} else {
			e.loadOpF(m.ops[in.first+1], 1, dbl)
			if dbl {
				e.b(0x66)
			}
			e.b(0x0f)
			e.b(0x2e)
			e.b(0xc1)
		}
		pred := in.pred
		if pred == fcmpFalse {
			e.b(0x31)
			e.b(0xc0)
		} else if pred == fcmpTrue {
			e.b(0xb0)
			e.b(0x01)
		} else {
			cc := byte(0)
			_ = cc
			second := byte(0)
			_ = second
			andOr := byte(0)
			_ = andOr
			if pred == fcmpOeq || pred == fcmpUeq {
				cc = 4
				second = 0x9b
				andOr = 0x20
			} else if pred == fcmpOne || pred == fcmpUne {
				cc = 5
				second = 0x9b
				andOr = 0x20
			} else if pred == fcmpOlt || pred == fcmpUlt {
				cc = 2
				second = 0x9b
				andOr = 0x20
			} else if pred == fcmpOle || pred == fcmpUle {
				cc = 6
				second = 0x9b
				andOr = 0x20
			} else if pred == fcmpOgt || pred == fcmpUgt {
				cc = 7
				second = 0x9b
				andOr = 0x20
			} else if pred == fcmpOge || pred == fcmpUge {
				cc = 3
				second = 0x9b
				andOr = 0x20
			} else if pred == fcmpOrd {
				e.b(0x0f)
				e.b(0x9b)
				e.b(0xc0)
				e.storeRes(&in, regRAX)
				return
			} else if pred == fcmpUno {
				e.b(0x0f)
				e.b(0x9a)
				e.b(0xc0)
				e.storeRes(&in, regRAX)
				return
			}
			if pred == fcmpUeq || pred == fcmpUne || pred == fcmpUlt || pred == fcmpUle || pred == fcmpUgt || pred == fcmpUge {
				second = 0x9a
				andOr = 0x08
			}
			e.setccAl(cc)
			e.b(0x0f)
			e.b(second)
			e.b(0xc1)
			e.b(andOr)
			e.b(0xc8)
		}
		e.storeRes(&in, regRAX)
	case opFpToSi, opFpToUi:
		srcDouble := e.isDouble(m.ops[in.first].ty)
		dstSize := e.valSize(in.ty)
		if in.op == opFpToSi || dstSize < 8 {
			e.loadOpF(m.ops[in.first], 0, srcDouble)
			e.cvtGprXmm(regRAX, 0, dstSize == 8, srcDouble)
			e.storeRes(&in, regRAX)
			return
		}

		e.loadOpF(m.ops[in.first], 0, srcDouble)
		if srcDouble {
			e.movRegImm64(regRAX, 4890909195324358656)
		} else {
			e.movRegImm64(regRAX, 0x5f000000)
		}
		e.movqXmmGpr(1, regRAX)
		if srcDouble {
			e.b(0x66)
		}
		e.b(0x0f)
		e.b(0x2e)
		e.b(0xc1)
		small := e.newLabel()
		done := e.newLabel()
		e.jcc(0x2, small)
		if srcDouble {
			e.b(0xf2)
		} else {
			e.b(0xf3)
		}
		e.b(0x0f)
		e.b(0x5c)
		e.b(0xc1)
		e.cvtGprXmm(regRAX, 0, true, srcDouble)
		e.movRegImm64(regRDX, -9223372036854775808)
		e.rex(1, regRAX, regRDX)
		e.b(0x09)
		e.b(modrmReg(regRAX, regRDX))
		e.jmp(done)
		e.bind(small)
		e.cvtGprXmm(regRAX, 0, true, srcDouble)
		e.bind(done)
		e.storeRes(&in, regRAX)
	case opSiToFp, opUiToFp:
		srcSize := e.valSize(m.ops[in.first].ty)
		signed := in.op == opSiToFp
		o := m.ops[in.first]
		if !signed && srcSize == 8 && o.kind == okLocal {

			e.loadReg(regRAX, regRBP, -m.vals[int32(o.val)].slot, 8, false)
			e.b(0x48)
			e.b(0x85)
			e.b(0xc0)
			high := e.newLabel()
			_ = high
			done := e.newLabel()
			_ = done
			e.jcc(0x8, high)
			e.cvtXmmGpr(0, regRAX, e.isDouble(in.ty))
			e.jmp(done)
			e.bind(high)
			e.rex(1, regRCX, regRAX)
			e.b(0x89)
			e.b(modrmReg(regRCX, regRAX))
			e.b(0x48)
			e.b(0x83)
			e.b(0xe1)
			e.b(0x01)
			e.b(0x48)
			e.b(0xd1)
			e.b(0xe8)
			e.rex(1, regRAX, regRCX)
			e.b(0x09)
			e.b(modrmReg(regRAX, regRCX))
			e.cvtXmmGpr(0, regRAX, e.isDouble(in.ty))
			if e.isDouble(in.ty) {
				e.b(0xf2)
			} else {
				e.b(0xf3)
			}
			e.b(0x0f)
			e.b(0x58)
			e.b(0xc0)
			e.bind(done)
			e.storeResF(&in, 0, e.isDouble(in.ty))
			return
		}
		if o.kind == okInt {
			if signed {
				e.movRegImm64(regRAX, o.val)
			} else {
				e.movRegImm64(regRAX, o.val)
			}
		} else if o.kind == okLocal {
			e.loadReg(regRAX, regRBP, -m.vals[int32(o.val)].slot, srcSize, signed)
		} else {
			e.bad(moxierun.Lit("unsupported integer operand for float conversion"), in.line)
			return
		}
		e.cvtXmmGpr(0, regRAX, e.isDouble(in.ty))
		e.storeResF(&in, 0, e.isDouble(in.ty))
	case opFpExt:

		srcDisp := int32(0)
		if m.ops[in.first].kind == okLocal {
			srcDisp = -m.vals[int32(m.ops[in.first].val)].slot
		} else if m.ops[in.first].kind == okFloat {
			e.movRegImm64(regRAX, m.ops[in.first].val)
			e.storeReg(regRBP, -e.constTmp, regRAX, 4)
			srcDisp = -e.constTmp
		} else {
			e.bad(moxierun.Lit("float extension of an unsupported operand"), in.line)
			return
		}
		e.cvtFpWidth(0, regRBP, srcDisp, true)
		e.storeResF(&in, 0, true)
	case opFpTrunc:
		srcDisp2 := int32(0)
		if m.ops[in.first].kind == okLocal {
			srcDisp2 = -m.vals[int32(m.ops[in.first].val)].slot
		} else if m.ops[in.first].kind == okFloat {
			e.movRegImm64(regRAX, m.ops[in.first].val)
			e.storeReg(regRBP, -e.constTmp, regRAX, 8)
			srcDisp2 = -e.constTmp
		} else {
			e.bad(moxierun.Lit("float truncation of an unsupported operand"), in.line)
			return
		}
		e.cvtFpWidth(0, regRBP, srcDisp2, false)
		e.storeResF(&in, 0, false)
	case opFNeg:
		dbl := e.isDouble(in.ty)
		e.loadOpF(m.ops[in.first], 0, dbl)
		if dbl {
			e.movRegImm64(regRAX, -9223372036854775808)
		} else {
			e.movRegImm64(regRAX, 0x80000000)
		}
		e.movqXmmGpr(1, regRAX)
		if dbl {
			e.b(0x66)
		}
		e.b(0x0f)
		e.b(0x57)
		e.b(0xc1)
		e.storeResF(&in, 0, dbl)
	case opAlloca:
		if in.res < 0 {
			e.bad(moxierun.Lit("alloca without a result"), in.line)
			return
		}
		if in.n > 0 {

			size := e.tt.size(in.ty)
			_ = size
			if size < 1 {
				size = 1
			}
			e.loadOp(m.ops[in.first], regRAX, false)
			if !e.ok {
				return
			}
			if size != 1 {
				e.movRegImm64(regRCX, int64(size))
				e.rex(1, regRAX, regRCX)
				e.b(0x0f)
				e.b(0xaf)
				e.b(modrmReg(regRAX, regRCX))
			}
			e.addRaxImm(15)
			e.b(0x48)
			e.b(0x83)
			e.b(0xe0)
			e.b(0xf0)
			e.b(0x48)
			e.b(0x29)
			e.b(0xc4)
			e.storeReg(regRBP, -m.vals[in.res].slot, regRSP, 8)
			return
		}
		e.leaRegDisp(regRAX, regRBP, -m.vals[in.res].objSlot)
		e.storeRes(&in, regRAX)
	case opLoad:
		if e.isAgg(in.ty) {
			if in.res < 0 {
				e.bad(moxierun.Lit("aggregate load without a result"), in.line)
				return
			}
			e.loadOp(m.ops[in.first], regRAX, false)
			e.movRegReg(regR11, regRAX, 1)
			e.leaRegDisp(regR10, regRBP, -m.vals[in.res].slot)
			e.copyMem(regR10, 0, regR11, 0, e.tt.size(in.ty))
			return
		}
		e.loadOp(m.ops[in.first], regRAX, false)
		size := e.valSize(in.ty)
		if size > 8 {
			e.bad(moxierun.Lit("load of a non-scalar type"), in.line)
			return
		}
		e.loadReg(regRCX, regRAX, 0, size, false)
		e.storeRes(&in, regRCX)
	case opStore:
		if e.isAgg(in.ty) {
			if m.ops[in.first].kind == okAgg {
				e.materializeAgg(m.ops[in.first], -e.constTmp)
				e.loadOp(m.ops[in.first+1], regRAX, false)
				e.movRegReg(regR10, regRAX, 1)
				e.leaRegDisp(regR11, regRBP, -e.constTmp)
				e.copyMem(regR10, 0, regR11, 0, e.tt.size(in.ty))
				return
			}
			if m.ops[in.first].kind == okInt {
				e.loadOp(m.ops[in.first+1], regRAX, false)
				e.movRegReg(regR10, regRAX, 1)
				e.zeroMem(regR10, 0, e.tt.size(in.ty))
				return
			}
			if m.ops[in.first].kind != okLocal {
				e.bad(moxierun.Lit("store of an aggregate constant is not supported yet"), in.line)
				return
			}
			e.loadOp(m.ops[in.first+1], regRAX, false)
			e.movRegReg(regR10, regRAX, 1)
			e.leaRegDisp(regR11, regRBP, -m.vals[int32(m.ops[in.first].val)].slot)
			e.copyMem(regR10, 0, regR11, 0, e.tt.size(in.ty))
			return
		}
		size := e.valSize(in.ty)
		if size > 8 {
			e.bad(moxierun.Lit("store of a non-scalar type"), in.line)
			return
		}
		e.loadOp(m.ops[in.first], regRCX, false)
		e.loadOp(m.ops[in.first+1], regRAX, false)
		e.storeReg(regRAX, 0, regRCX, size)
	case opGep:
		e.emitGep(&in)
	case opAdd, opSub, opAnd, opOr, opXor, opMul:
		e.loadOp(m.ops[in.first], regRAX, false)
		e.loadOp(m.ops[in.first+1], regRCX, false)
		if in.op == opMul {
			e.rex(1, regRAX, regRCX)
			e.b(0x0f)
			e.b(0xaf)
			e.b(modrmReg(regRAX, regRCX))
		} else if in.op == opAdd {
			e.alu(0x01, regRAX, regRCX)
		} else if in.op == opSub {
			e.alu(0x29, regRAX, regRCX)
		} else if in.op == opAnd {
			e.alu(0x21, regRAX, regRCX)
		} else if in.op == opOr {
			e.alu(0x09, regRAX, regRCX)
		} else {
			e.alu(0x31, regRAX, regRCX)
		}
		e.storeRes(&in, regRAX)
	case opShl, opLshr, opAshr:
		e.loadOp(m.ops[in.first], regRAX, in.op == opAshr)
		e.loadOp(m.ops[in.first+1], regRCX, false)
		e.rex(1, 0, regRAX)
		e.b(0xd3)
		sub := byte(0xe0)
		if in.op == opLshr {
			sub = 0xe8
		} else if in.op == opAshr {
			sub = 0xf8
		}
		e.b(sub)
		e.storeRes(&in, regRAX)
	case opUDiv, opURem, opSDiv, opSRem:
		signed := in.op == opSDiv || in.op == opSRem
		e.narrowOp(m.ops[in.first], regRAX, signed)
		e.narrowOp(m.ops[in.first+1], regRCX, signed)
		if signed {
			e.b(0x48)
			e.b(0x99)
			e.rex(1, 0, regRCX)
			e.b(0xf7)
			e.b(0xf9)
		} else {
			e.b(0x31)
			e.b(0xd2)
			e.rex(1, 0, regRCX)
			e.b(0xf7)
			e.b(0xf1)
		}
		if in.op == opURem || in.op == opSRem {
			e.movRegReg(regRAX, regRDX, 1)
		}
		e.storeRes(&in, regRAX)
	case opIcmp:
		signed := in.pred >= icmpSlt && in.pred <= icmpSge
		e.narrowOp(m.ops[in.first], regRAX, signed)
		e.narrowOp(m.ops[in.first+1], regRCX, signed)
		e.alu(0x39, regRAX, regRCX)
		cc := byte(0x94)
		if in.pred == icmpNe {
			cc = 0x95
		} else if in.pred == icmpSlt {
			cc = 0x9c
		} else if in.pred == icmpSle {
			cc = 0x9e
		} else if in.pred == icmpSgt {
			cc = 0x9f
		} else if in.pred == icmpSge {
			cc = 0x9d
		} else if in.pred == icmpUlt {
			cc = 0x92
		} else if in.pred == icmpUle {
			cc = 0x96
		} else if in.pred == icmpUgt {
			cc = 0x97
		} else if in.pred == icmpUge {
			cc = 0x93
		}
		e.b(0x0f)
		e.b(cc)
		e.b(0xc0)
		e.b(0x0f)
		e.b(0xb6)
		e.b(0xc0)
		e.storeRes(&in, regRAX)
	case opTrunc, opZext:
		e.loadOp(m.ops[in.first], regRAX, false)
		e.storeRes(&in, regRAX)
	case opSext:
		e.loadOp(m.ops[in.first], regRAX, true)
		e.storeRes(&in, regRAX)
	case opBitcast, opPtrToInt, opIntToPtr:
		e.loadOp(m.ops[in.first], regRAX, false)
		e.storeRes(&in, regRAX)
	case opExtractVal:
		if in.n < 2 {
			e.bad(moxierun.Lit("extractvalue with no index"), in.line)
			return
		}
		base := m.ops[in.first]
		if in.res < 0 {
			e.bad(moxierun.Lit("extractvalue without a result"), in.line)
			return
		}
		off, fty := e.aggOffset(in.ty, in.first+1, in.n-1)
		if !e.ok {
			return
		}
		baseDisp := int32(0)
		if base.kind == okLocal {
			baseDisp = -m.vals[int32(base.val)].slot + off
		} else if base.kind == okAgg {
			e.materializeAgg(base, -e.constTmp)
			baseDisp = -e.constTmp + off
		} else if base.kind == okInt {
			e.zeroMem(regRBP, -e.constTmp, e.tt.size(in.ty))
			baseDisp = -e.constTmp + off
		} else {
			e.bad(moxierun.Lit("extractvalue base is not a value"), in.line)
			return
		}
		if e.isAgg(fty) {
			e.leaRegDisp(regR10, regRBP, -m.vals[in.res].slot)
			e.leaRegDisp(regR11, regRBP, baseDisp)
			e.copyMem(regR10, 0, regR11, 0, e.tt.size(fty))
			return
		}
		e.loadReg(regRAX, regRBP, baseDisp, e.valSize(fty), false)
		e.storeRes(&in, regRAX)
	case opInsertVal:
		if in.n < 3 {
			e.bad(moxierun.Lit("insertvalue with no index"), in.line)
			return
		}
		if in.res < 0 {
			e.bad(moxierun.Lit("insertvalue without a result"), in.line)
			return
		}
		resDisp := -m.vals[in.res].slot
		base := m.ops[in.first]
		if base.kind == okLocal {
			e.copyMem(regRBP, resDisp, regRBP, -m.vals[int32(base.val)].slot, e.tt.size(in.ty))
		} else if base.kind == okAgg {
			e.materializeAgg(base, -e.constTmp)
			e.copyMem(regRBP, resDisp, regRBP, -e.constTmp, e.tt.size(in.ty))
		} else if base.kind == okInt {
			e.zeroMem(regRBP, resDisp, e.tt.size(in.ty))
		} else {
			e.bad(moxierun.Lit("insertvalue base is not a value"), in.line)
			return
		}
		off, fty := e.aggOffset(in.ty, in.first+2, in.n-2)
		if !e.ok {
			return
		}
		elt := m.ops[in.first+1]
		if e.isAgg(fty) {
			if elt.kind == okLocal {
				e.copyMem(regRBP, resDisp+off, regRBP, -m.vals[int32(elt.val)].slot, e.tt.size(fty))
			} else if elt.kind == okAgg {
				e.materializeAgg(elt, -e.constTmp)
				e.copyMem(regRBP, resDisp+off, regRBP, -e.constTmp, e.tt.size(fty))
			} else if elt.kind == okInt {
				e.zeroMem(regRBP, resDisp+off, e.tt.size(fty))
			} else {
				e.bad(moxierun.Lit("insertvalue element is not a value"), in.line)
			}
			return
		}
		e.loadOp(elt, regRCX, false)
		if !e.ok {
			return
		}
		e.storeReg(regRBP, resDisp+off, regRCX, e.valSize(fty))
	case opSelect:
		if e.isAgg(in.ty) {
			if in.res < 0 {
				e.bad(moxierun.Lit("aggregate select without a result"), in.line)
				return
			}
			e.loadOp(m.ops[in.first], regRAX, false)
			aElse := e.newLabel()
			_ = aElse
			aEnd := e.newLabel()
			_ = aEnd
			e.b(0xa8)
			e.b(0x01)
			e.jcc(0x84, aElse)
			e.copyArm(m.ops[in.first+1], -m.vals[in.res].slot, in.ty)
			e.jmp(aEnd)
			e.bind(aElse)
			e.copyArm(m.ops[in.first+2], -m.vals[in.res].slot, in.ty)
			e.bind(aEnd)
			return
		}
		e.loadOp(m.ops[in.first], regRAX, false)
		elseL := e.newLabel()
		endL := e.newLabel()
		e.b(0xa8)
		e.b(0x01)
		e.jcc(0x84, elseL)
		e.loadOp(m.ops[in.first+1], regRAX, false)
		e.jmp(endL)
		e.bind(elseL)
		e.loadOp(m.ops[in.first+2], regRAX, false)
		e.bind(endL)
		e.storeRes(&in, regRAX)
	case opBr:
		if in.n == 1 {
			from := e.curBlockOf(idx)
			_ = from
			to := int32(m.ops[in.first].aux)
			_ = to
			e.emitPhiCopies(from, to)
			e.jmp(e.localLabel(to))
		} else if in.n == 3 {
			from := e.curBlockOf(idx)
			_ = from
			trueB := int32(m.ops[in.first+1].aux)
			_ = trueB
			falseB := int32(m.ops[in.first+2].aux)
			_ = falseB
			elseL := e.newLabel()
			_ = elseL
			e.loadOp(m.ops[in.first], regRAX, false)
			e.b(0xa8)
			e.b(0x01)
			e.jcc(0x84, elseL)
			e.emitPhiCopies(from, trueB)
			e.jmp(e.localLabel(trueB))
			if int32(int32(len(e.labels))) > elseL {
				e.labels[elseL] = int32(int32(len(e.code)))
			}
			e.emitPhiCopies(from, falseB)
			e.jmp(e.localLabel(falseB))
		} else {
			e.bad(moxierun.Lit("malformed br"), in.line)
		}
	case opRet:
		if in.n > 0 {
			o := m.ops[in.first]
			_ = o
			ty := o.ty
			_ = ty

			if ty >= 0 && e.tt.kind(e.fn.retTy) != tkVoid {
				if e.tt.kind(ty) != e.tt.kind(e.fn.retTy) || e.tt.size(ty) != e.tt.size(e.fn.retTy) {
					e.bad(moxierun.Lit("return operand type does not match the function result type"), in.line)
					return
				}
			}
			if e.isMemReturn(ty) {
				retDisp := int32(0)
				_ = retDisp
				if o.kind == okLocal {
					retDisp = -m.vals[int32(o.val)].slot
				} else if o.kind == okAgg {
					e.materializeAgg(o, -e.constTmp)
					retDisp = -e.constTmp
				} else if o.kind == okInt {
					e.zeroMem(regRBP, -e.constTmp, e.tt.size(ty))
					retDisp = -e.constTmp
				} else {
					e.bad(moxierun.Lit("return value is not a value"), in.line)
					return
				}
				if e.sretSlot > 0 {
					e.loadReg(regRDI, regRBP, -e.sretSlot, 8, false)
				}
				e.copyMem(regRDI, 0, regRBP, retDisp, e.tt.size(ty))
				e.movRegReg(regRAX, regRDI, 1)
				e.canaryCheck()
				e.b(0xc9)
				e.b(0xc3)
				return
			}
			base := int32(0)
			_ = base
			if o.kind == okLocal {
				base = m.vals[int32(o.val)].slot
			} else if e.isAgg(ty) {
				if o.kind == okAgg {
					e.materializeAgg(o, -e.constTmp)
				} else if o.kind == okInt {
					e.zeroMem(regRBP, -e.constTmp, e.tt.size(ty))
				} else {
					e.bad(moxierun.Lit("return value is not a value"), in.line)
					return
				}
				base = e.constTmp
			} else {

				if e.leafIsSse(ty) {
					e.movRegImm64(regRAX, o.val)
					e.movqXmmGpr(0, regRAX)
					e.canaryCheck()
					e.b(0xc9)
					e.b(0xc3)
					return
				}
				e.loadOp(o, regRAX, false)
				e.canaryCheck()
				e.b(0xc9)
				e.b(0xc3)
				return
			}
			ls := e.leaves(ty, 0, make([]Leaf, 0))
			_ = ls
			di := int32(0)
			_ = di
			dxi := int32(0)
			_ = dxi
			for j := int32(0); j < int32(int32(len(ls))); j++ {
				lf := ls[j]
				_ = lf
				if e.leafIsSse(lf.ty) {
					if dxi >= 4 {
						e.bad(moxierun.Lit("too many SSE return leaves"), in.line)
						return
					}
					if dxi < 2 {
						e.movsXmmMem(dxi, regRBP, -base+lf.off, e.isDouble(lf.ty))
					} else {
						e.fldlMem(regRBP, -base+lf.off)
					}
					dxi++
					continue
				}
				if di >= 3 {
					e.bad(moxierun.Lit("too many INTEGER return leaves"), in.line)
					return
				}
				e.loadReg(retIntReg[di], regRBP, -base+lf.off, e.valSize(lf.ty), false)
				di++
			}
		}
		e.canaryCheck()
		e.b(0xc9)
		e.b(0xc3)
	case opPhi:

	case opUnreachable:
		e.b(0x0f)
		e.b(0x0b)
	case opCall:
		e.emitCall(&in)
	default:
		e.bad(moxierun.Lit("instruction not implemented by the selector"), in.line)
	}
}

func (e *Emitter) curBlockOf(idx int32) (bid int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).curBlockOf called on nil"))
	}
	m := e.m
	_ = m
	for b := e.fn.firstBlk; b < e.fn.firstBlk+e.fn.nBlk; b++ {
		blk := m.blocks[b]
		_ = blk
		if idx >= blk.first && idx < blk.first+blk.n {
			return b
		}
	}
	return e.fn.firstBlk
}

type emitOptsT struct {
	poison bool
	check  bool
	canary bool
}

var emitOpts = &emitOptsT{}

func (e *Emitter) prologue() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).prologue called on nil"))
	}
	e.b(0x55)
	e.b(0x48)
	e.b(0x89)
	e.b(0xe5)
	if e.frame > 0 {
		e.b(0x48)
		e.b(0x81)
		e.b(0xec)
		e.i32(e.frame)
	}
	if emitOpts.poison && e.frame > 0 {
		e.b(0x50)
		e.b(0x51)
		e.b(0x57)
		e.leaRegDisp(regRDI, regRBP, -e.frame)
		e.b(0xb9)
		e.i32(e.frame >> 3)
		e.movRegImm64(regRAX, -0x3333333333333334)
		e.b(0xf3)
		e.b(0x48)
		e.b(0xab)
		e.b(0x5f)
		e.b(0x59)
		e.b(0x58)
	}
	fn := e.fn
	_ = fn
	m := e.m
	_ = m
	mem := false
	_ = mem
	if e.tt.kind(fn.retTy) != tkVoid {
		mem = e.isMemReturn(fn.retTy)
	}
	intN := int32(0)
	_ = intN
	if mem {
		intN = 1
		if e.sretSlot > 0 {
			e.storeReg(regRBP, -e.sretSlot, regRDI, 8)
		}
	}
	sseN := int32(0)
	_ = sseN
	stackK := int32(0)
	_ = stackK
	for i := fn.firstVal; i < fn.firstVal+fn.nVal; i++ {
		v := m.vals[i]
		_ = v
		if v.isArg == 0 {
			continue
		}
		ls := e.leaves(v.ty, 0, make([]Leaf, 0))
		_ = ls
		for j := int32(0); j < int32(int32(len(ls))); j++ {
			lf := ls[j]
			_ = lf
			if e.leafIsSse(lf.ty) {
				dbl := e.isDouble(lf.ty)
				_ = dbl
				if sseN < 8 {
					e.movsMemXmm(regRBP, -v.slot+lf.off, sseN, dbl)
					sseN++
				} else {
					e.movsXmmMem(0, regRBP, 16+8*stackK, dbl)
					e.movsMemXmm(regRBP, -v.slot+lf.off, 0, dbl)
					stackK++
				}
				continue
			}
			size := e.valSize(lf.ty)
			_ = size
			if intN < 6 {
				e.storeReg(regRBP, -v.slot+lf.off, intArgReg[intN], size)
				intN++
			} else {
				e.loadReg(regRAX, regRBP, 16+8*stackK, size, false)
				e.storeReg(regRBP, -v.slot+lf.off, regRAX, size)
				stackK++
			}
		}
	}
	e.canarySave()
}

func (e *Emitter) patch() (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*Emitter).patch called on nil"))
	}
	for i := int32(0); i < int32(int32(len(e.fix))); i++ {
		f := e.fix[i]
		_ = f
		if f.label < 0 || f.label >= int32(int32(len(e.labels))) || e.labels[f.label] < 0 {
			e.bad(moxierun.Lit("unresolved branch target"), 0)
			return false
		}
		rel := e.labels[f.label] - (f.at + 4)
		_ = rel
		at := f.at
		_ = at
		e.code[at] = byte(uint32(rel))
		e.code[at+1] = byte(uint32(rel) >> 8)
		e.code[at+2] = byte(uint32(rel) >> 16)
		e.code[at+3] = byte(uint32(rel) >> 24)
	}
	return true
}

func emitFunc(m *Mod, tt *TypeTab, src []byte, fi int32) (r EmitResult) {
	fn := m.funcs[fi]
	_ = fn
	e := Emitter{src: src, m: m, tt: tt, fn: &fn, ok: true, nBlk: fn.nBlk}
	_ = e
	e.labels = make([]int32, fn.nBlk)
	for i := int32(0); i < int32(int32(len(e.labels))); i++ {
		e.labels[i] = -1
	}
	e.layoutFrame()
	if !e.ok {
		r.ok = false
		r.err = []byte(e.err)
		r.line = e.line
		return
	}
	e.prologue()
	if !e.ok {
		r.ok = false
		r.err = []byte(e.err)
		r.line = e.line
		return
	}
	for b := fn.firstBlk; b < fn.firstBlk+fn.nBlk; b++ {
		blk := m.blocks[b]
		_ = blk
		li := e.localLabel(b)
		_ = li
		if li >= 0 && li < int32(int32(len(e.labels))) {
			e.labels[li] = int32(int32(len(e.code)))
		}
		for i := blk.first; i < blk.first+blk.n && e.ok; i++ {
			e.emitInstr(i)
		}
		if !e.ok {
			break
		}
	}
	if !e.ok {
		r.ok = false
		r.err = []byte(e.err)
		r.line = e.line
		return
	}
	if !e.patch() {
		r.ok = false
		r.err = []byte(e.err)
		r.line = e.line
		return
	}
	r.code = e.code
	r.relocs = e.rel
	r.ok = true
	return
}
//mxtogo:generated stringer
func (v Reloc) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v EmitResult) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Fix) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Emitter) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Leaf) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v emitOptsT) String() string {
	return string(moxierun.Render(v))
}
