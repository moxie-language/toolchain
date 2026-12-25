package main

import (
	"moxieout/moxierun"
	"moxieout/os"
)

var shtProgbits = uint32(1)

var shtSymtab = uint32(2)

var shtStrtab = uint32(3)

var shtRela = uint32(4)

var shtNobits = uint32(8)

var shtGroup = uint32(17)

var shfWrite = uint64(1)

var shfAlloc = uint64(2)

var shfExecInstr = uint64(4)

var shfTls = uint64(0x400)

var shfInfoLink = uint64(0x40)

var stbLocal = byte(0)

var stbGlobal = byte(1)

var stbWeak = byte(2)

var sttNotype = byte(0)

var sttObject = byte(1)

var sttFunc = byte(2)

var sttSection = byte(3)

var sttTls = byte(6)

var stvHidden = byte(2)

var rX86Pc32 = uint32(2)

var rX86Plt32 = uint32(4)

var rX8664 = uint32(1)

var rX86Tpoff32 = uint32(23)

type Sec struct {
	nameOff uint32
	name    []byte
	typ     uint32
	flags   uint64
	align   uint64
	off     int64
	size    int64
	link    uint32
	info    uint32
	entsize uint64
	data    []byte
}

type Sym struct {
	nameOff uint32
	info    byte
	other   byte
	shndx   uint16
	value   uint64
	size    uint64
}

type OutFn struct {
	fi      int32
	name    []byte
	code    []byte
	relocs  []Reloc
	textSec int32
	symIdx  int32
}

type OutGlobal struct {
	data   []byte
	relocs []Reloc
	sec    int32
	symIdx int32
	size   int32
}

type ExtraSym struct {
	name []byte
	sym  int32
}

type RelaJob struct {
	sec    int32
	relocs []Reloc
}

func alignTo(v int64, a int64) (r int64) {
	if a <= 1 {
		return v
	}
	return (v + a - 1) / a * a
}

func putU16(b []byte, at int32, v uint16) {
	b[at] = byte(v)
	b[at+1] = byte(v >> 8)
}

func putU32(b []byte, at int32, v uint32) {
	b[at] = byte(v)
	b[at+1] = byte(v >> 8)
	b[at+2] = byte(v >> 16)
	b[at+3] = byte(v >> 24)
}

func putU64(b []byte, at int32, v uint64) {
	putU32(b, at, uint32(v))
	putU32(b, at+4, uint32(v>>32))
}

func hexVal(c byte) (v int32) {
	if c >= '0' && c <= '9' {
		return int32(c - '0')
	}
	if c >= 'a' && c <= 'f' {
		return int32(c-'a') + 10
	}
	if c >= 'A' && c <= 'F' {
		return int32(c-'A') + 10
	}
	return -1
}

func irName(src []byte, off int32, n int32) (s []byte) {
	if n <= 0 {
		return moxierun.Lit("")
	}
	has := false
	_ = has
	for i := off; i < off+n; i++ {
		if src[i] == '\\' {
			has = true
			break
		}
	}
	if !has {
		return []byte(moxierun.Reslice(src, int32(off), int32(off+n)))
	}
	b := make([]byte, n)
	_ = b
	k := int32(0)
	_ = k
	for i := off; i < off+n; i++ {
		c := src[i]
		_ = c
		if c == '\\' && i+2 < off+n {
			h1 := hexVal(src[i+1])
			_ = h1
			h2 := hexVal(src[i+2])
			_ = h2
			if h1 >= 0 && h2 >= 0 {
				b[k] = byte(h1*16 + h2)
				k++
				i += 2
				continue
			}
		}
		b[k] = c
		k++
	}
	return []byte(moxierun.Reslice(b, int32(0), int32(k)))
}

func unescapeBytes(src []byte, off int32, n int32, size int32) (b []byte) {
	b = make([]byte, size)
	k := int32(0)
	_ = k
	for i := off; i < off+n && k < size; i++ {
		c := src[i]
		_ = c
		if c == '\\' && i+2 < off+n {
			if src[i+1] == '\\' || src[i+1] == '"' {
				b[k] = src[i+1]
				k++
				i++
				continue
			}
			h1 := hexVal(src[i+1])
			_ = h1
			h2 := hexVal(src[i+2])
			_ = h2
			if h1 >= 0 && h2 >= 0 {
				b[k] = byte(h1*16 + h2)
				k++
				i += 2
				continue
			}
		}
		b[k] = c
		k++
	}
	return []byte(b)
}

type DataFill struct {
	src    []byte
	n      int32
	lx     Lexer
	tt     *TypeTab
	m      *Mod
	out    []byte
	relocs []Reloc
	ok     bool
	err    []byte
}

func (d *DataFill) fail(msg []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*DataFill).fail called on nil"))
	}
	if d.ok {
		d.ok = false
		d.err = []byte(msg)
	}
}

func (d *DataFill) skipType() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*DataFill).skipType called on nil"))
	}
	t := d.lx.next()
	_ = t
	if t.kind == kLocal {
		return
	}
	if t.kind == kPunct && (t.ch == '{' || t.ch == '[') {
		depth := int32(0)
		_ = depth
		open := t.ch
		_ = open
		clos := byte('}')
		_ = clos
		if open == '[' {
			clos = ']'
		}
		depth = 1
		for d.lx.pos < d.lx.n && depth > 0 {
			u := d.lx.next()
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
		return
	}
	if t.kind == kWord && (spanEq(d.src, t.off, t.len, moxierun.Lit("void")) || spanEq(d.src, t.off, t.len, moxierun.Lit("ptr")) || spanEq(d.src, t.off, t.len, moxierun.Lit("float")) || spanEq(d.src, t.off, t.len, moxierun.Lit("double"))) {
		return
	}

}

func (d *DataFill) eatComma() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*DataFill).eatComma called on nil"))
	}
	save := d.lx.pos
	_ = save
	t := d.lx.next()
	_ = t
	if t.kind == kPunct && t.ch == ',' {
		return
	}
	d.lx.pos = save
}

func (d *DataFill) storeInt(off int32, v int64, ty int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*DataFill).storeInt called on nil"))
	}
	size := d.tt.size(ty)
	_ = size
	if size > int32(int32(len(d.out)))-off {
		size = int32(int32(len(d.out))) - off
	}
	for i := int32(0); i < size && i < 8; i++ {
		d.out[off+i] = byte(uint64(v) >> (uint64(i) * 8))
	}
}

func (d *DataFill) storePtr(off int32, nameOff int32, nameLen int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*DataFill).storePtr called on nil"))
	}
	if off+8 <= int32(int32(len(d.out))) {
		d.relocs = moxierun.Push(d.relocs, Reloc{at: off, nameOff: nameOff, nameLen: nameLen, addend: 0, typ: rX8664})
	}
}

func (d *DataFill) value(ty int32, off int32, typed bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*DataFill).value called on nil"))
	}
	if typed {
		d.skipType()
	}
	t := d.lx.next()
	_ = t
	if t.kind == kGlobal {
		d.storePtr(off, t.off, t.len)
		return
	}
	if t.kind == kInt {
		d.storeInt(off, spanIntSigned(d.src, t.off, t.len), ty)
		return
	}
	if t.kind == kWord {
		if spanEq(d.src, t.off, t.len, moxierun.Lit("null")) || spanEq(d.src, t.off, t.len, moxierun.Lit("undef")) || spanEq(d.src, t.off, t.len, moxierun.Lit("poison")) || spanEq(d.src, t.off, t.len, moxierun.Lit("zeroinitializer")) {
			d.storeInt(off, 0, ty)
			return
		}
		d.fail(moxierun.Lit("unsupported global initialiser value"))
		return
	}
	if t.kind == kFloat {
		isFloat := d.tt.kind(ty) == tkFloat
		_ = isFloat
		bits, fok := floatBitsOf(d.src, t.off, t.len, isFloat)
		_ = bits
		_ = fok
		if !fok {
			d.fail(moxierun.Lit("malformed floating point initialiser"))
			return
		}
		d.storeInt(off, bits, ty)
		return
	}
	d.fail(moxierun.Lit("expected a global initialiser value"))
}

func (d *DataFill) fill(ty int32, off int32, top bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*DataFill).fill called on nil"))
	}
	k := d.tt.kind(ty)
	_ = k
	if k == tkStruct || k == tkArray {
		if !top {
			d.skipType()
		}
		if k == tkArray {

			save := d.lx.pos
			_ = save
			st := d.lx.next()
			_ = st
			if st.kind == kWord && spanEq(d.src, st.off, st.len, moxierun.Lit("c")) {
				st = d.lx.next()
			}
			if st.kind == kStr {
				b := unescapeBytes(d.src, st.off, st.len, d.tt.size(ty))
				_ = b
				for i := int32(0); i < int32(int32(len(b))); i++ {
					if off+i < int32(int32(len(d.out))) {
						d.out[off+i] = b[i]
					}
				}
				return
			}
			d.lx.pos = save
		}
		open := byte('{')
		_ = open
		clos := byte('}')
		_ = clos
		if k == tkArray {
			open = '['
			clos = ']'
		}
		t := d.lx.next()
		_ = t
		if t.kind != kPunct || t.ch != open {
			d.fail(moxierun.Lit("expected an aggregate initialiser"))
			return
		}
		if k == tkStruct {
			foff := int32(0)
			_ = foff
			for i := int32(0); i < d.tt.recs[ty].count; i++ {
				f := d.tt.fieldAt(ty, i)
				_ = f
				foff = roundUp(foff, d.tt.align(f))
				d.fill(f, off+foff, false)
				if !d.ok {
					return
				}
				d.eatComma()
				foff += d.tt.size(f)
			}
		} else {
			elem := d.tt.recs[ty].elem
			_ = elem
			es := d.tt.size(elem)
			_ = es
			for i := int32(0); i < d.tt.recs[ty].n; i++ {
				d.fill(elem, off+i*es, false)
				if !d.ok {
					return
				}
				d.eatComma()
			}
		}
		u := d.lx.next()
		_ = u
		if u.kind != kPunct || u.ch != clos {
			d.fail(moxierun.Lit("unterminated aggregate initialiser"))
		}
		return
	}
	d.value(ty, off, !top)
}

func globalData(m *Mod, tt *TypeTab, src []byte, gi int32) (data []byte, relocs []Reloc, ok bool, err []byte) {
	g := m.globals[gi]
	_ = g
	size := tt.size(g.ty)
	_ = size
	if size < 0 {
		size = 0
	}
	if g.kind == gkBytes {
		return []byte(unescapeBytes(src, g.initOff, g.initLen, size)), moxierun.Clone([]Reloc{}), true, moxierun.Lit("")
	}
	if g.kind == gkZero || g.initOff < 0 || g.initLen <= 0 {
		return make([]byte, size), moxierun.Clone([]Reloc{}), true, moxierun.Lit("")
	}
	d := DataFill{src: src, n: int32(int32(len(src))), tt: tt, m: m, out: make([]byte, size), ok: true}
	_ = d
	d.lx.src = src
	d.lx.n = int32(int32(len(src)))
	d.lx.pos = g.initOff
	d.lx.line = 1
	d.fill(g.ty, 0, true)
	if !d.ok {
		return []byte(data), moxierun.Clone(relocs), false, []byte(d.err)
	}
	return []byte(d.out), moxierun.Clone(d.relocs), true, moxierun.Lit("")
}

func resolveReloc(src []byte, m *Mod, symOf *SpanTab, syms []Sym, nsyms int32, rl *Reloc) (next int32) {
	if idx, found := symOf.get(src, rl.nameOff, rl.nameLen); found {
		rl.sym = idx
		return nsyms
	}
	if nsyms >= int32(int32(len(syms))) {
		return nsyms
	}
	bind := stbGlobal
	_ = bind
	if sidx, sok := m.syms.get(src, rl.nameOff, rl.nameLen); sok {
		if m.symRecs[sidx].weak == 1 {
			bind = stbWeak
		}
	}
	syms[nsyms].info = (bind << 4) | sttNotype
	syms[nsyms].shndx = 0
	rl.sym = nsyms
	symOf.set(src, rl.nameOff, rl.nameLen, nsyms)
	return nsyms + 1
}

var cfiAdvanceLoc = byte(0x40)

var cfiDefCfa = byte(0x0c)

var cfiOffset = byte(0x80)

var dwRsp = uint32(7)

var dwRbp = uint32(6)

var dwRip = uint32(16)

func pushU32(b []byte, v uint32) (out []byte) {
	return []byte(moxierun.Push(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24)))
}

func pushU64(b []byte, v uint64) (out []byte) {
	return []byte(moxierun.Push(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24), byte(v>>32), byte(v>>40), byte(v>>48), byte(v>>56)))
}

func pushUleb(b []byte, v uint32) (out []byte) {
	for {
		c := byte(v & 0x7f)
		_ = c
		v >>= 7
		if v != 0 {
			c |= 0x80
		}
		b = moxierun.Push(b, c)
		if v == 0 {
			return []byte(b)
		}
	}
	panic("moxie: unreachable")
}

func pushSleb(b []byte, v int32) (out []byte) {
	more := true
	_ = more
	for more {
		c := byte(v & 0x7f)
		_ = c
		v >>= 7
		if (v == 0 && c&0x40 == 0) || (v == -1 && c&0x40 != 0) {
			more = false
		} else {
			c |= 0x80
		}
		b = moxierun.Push(b, c)
	}
	return []byte(b)
}

func patchU32(b []byte, at int32, v uint32) {
	b[at] = byte(v)
	b[at+1] = byte(v >> 8)
	b[at+2] = byte(v >> 16)
	b[at+3] = byte(v >> 24)
}

func buildDebugFrame(outs []OutFn, nOut int32) (data []byte, relocs []Reloc) {
	data = pushU32(data, 0)
	data = pushU32(data, 0xffffffff)
	data = moxierun.Push(data, 3)
	data = moxierun.Push(data, 0)
	data = pushUleb(data, 1)
	data = pushSleb(data, -8)
	data = pushUleb(data, dwRip)
	data = moxierun.Push(data, cfiDefCfa)
	data = pushUleb(data, dwRsp)
	data = pushUleb(data, 8)
	data = moxierun.Push(data, cfiOffset|byte(dwRip))
	data = pushUleb(data, 1)
	for (int32(len(data)) & 3) != 0 {
		data = moxierun.Push(data, 0)
	}
	patchU32(data, 0, uint32(int32(len(data))-4))
	cieOff := uint32(0)
	_ = cieOff
	for i := int32(0); i < nOut; i++ {
		fdeAt := int32(int32(len(data)))
		_ = fdeAt
		data = pushU32(data, 0)
		data = pushU32(data, cieOff)
		locAt := int32(int32(len(data)))
		_ = locAt
		data = pushU64(data, 0)
		data = pushU64(data, uint64(int32(len(outs[i].code))))

		data = moxierun.Push(data, cfiAdvanceLoc|1)
		data = moxierun.Push(data, cfiDefCfa)
		data = pushUleb(data, dwRsp)
		data = pushUleb(data, 16)
		data = moxierun.Push(data, cfiOffset|byte(dwRbp))
		data = pushUleb(data, 2)

		data = moxierun.Push(data, cfiAdvanceLoc|3)
		data = moxierun.Push(data, cfiDefCfa)
		data = pushUleb(data, dwRbp)
		data = pushUleb(data, 16)
		for (int32(len(data)) & 3) != 0 {
			data = moxierun.Push(data, 0)
		}
		patchU32(data, fdeAt, uint32(int32(len(data))-(fdeAt+4)))
		relocs = moxierun.Push(relocs, Reloc{at: locAt, sym: outs[i].symIdx, addend: 0, typ: rX8664})
	}
	return data, relocs
}

func writeObject(path []byte, c *Ctx) (ok bool) {
	m := c.mod
	_ = m
	tt := c.tt
	_ = tt
	src := c.src
	_ = src
	outs := make([]OutFn, m.nFuncs)
	_ = outs
	nOut := int32(0)
	_ = nOut
	for fi := int32(0); fi < m.nFuncs; fi++ {
		if m.funcs[fi].hasBody == 0 {
			continue
		}
		r := emitFunc(m, tt, src, fi)
		_ = r
		if !r.ok {
			name := []byte(irName(src, m.funcs[fi].nameOff, m.funcs[fi].nameLen))
			_ = name
			os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("mxc-llc: "), []byte(name), moxierun.Lit(":"), []byte(itoa32(r.line)), moxierun.Lit(": "), []byte(r.err), moxierun.Lit("\n")}))
			return false
		}
		outs[nOut].fi = fi
		outs[nOut].name = []byte(irName(src, m.funcs[fi].nameOff, m.funcs[fi].nameLen))
		outs[nOut].code = r.code
		outs[nOut].relocs = r.relocs
		nOut++
	}
	gouts := make([]OutGlobal, m.nGlobals)
	_ = gouts
	for gi := int32(0); gi < m.nGlobals; gi++ {
		data, relocs, gok, gerr := globalData(m, tt, src, gi)
		_ = data
		_ = relocs
		_ = gok
		_ = gerr
		if !gok {
			name := []byte(irName(src, m.globals[gi].nameOff, m.globals[gi].nameLen))
			_ = name
			os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("mxc-llc: global "), []byte(name), moxierun.Lit(": "), []byte(gerr), moxierun.Lit("\n")}))
			return false
		}
		gouts[gi].data = data
		gouts[gi].relocs = relocs
		gouts[gi].size = tt.size(m.globals[gi].ty)
	}

	secs := make([]Sec, 0)
	_ = secs
	secs = moxierun.Push(secs, Sec{})
	for i := int32(0); i < nOut; i++ {
		e := Sec{name: moxierun.Concat(moxierun.Lit(".text."), []byte(outs[i].name)), typ: shtProgbits, flags: shfAlloc | shfExecInstr, align: 16, data: outs[i].code, size: int64(int32(len(outs[i].code)))}
		_ = e
		outs[i].textSec = int32(int32(len(secs)))
		secs = moxierun.Push(secs, e)
	}
	for gi := int32(0); gi < m.nGlobals; gi++ {
		g := m.globals[gi]
		_ = g
		if g.kind == gkAlias {
			continue
		}
		nm := []byte(irName(src, g.nameOff, g.nameLen))
		_ = nm
		var s Sec
		_ = s
		s.align = uint64(tt.align(g.ty))
		if s.align < 1 {
			s.align = 1
		}
		s.size = int64(gouts[gi].size)
		if g.sec == gsRodata {
			s.name = moxierun.Concat(moxierun.Lit(".rodata."), []byte(nm))
			s.typ = shtProgbits
			s.flags = shfAlloc
			s.data = gouts[gi].data
		} else if g.sec == gsData {
			s.name = moxierun.Concat(moxierun.Lit(".data."), []byte(nm))
			s.typ = shtProgbits
			s.flags = shfAlloc | shfWrite
			s.data = gouts[gi].data
		} else if g.sec == gsBss {
			s.name = moxierun.Concat(moxierun.Lit(".bss."), []byte(nm))
			s.typ = shtNobits
			s.flags = shfAlloc | shfWrite
		} else if g.sec == gsTbss {
			s.name = moxierun.Concat(moxierun.Lit(".tbss."), []byte(nm))
			s.typ = shtNobits
			s.flags = shfAlloc | shfWrite | shfTls
		} else {
			s.name = moxierun.Concat(moxierun.Lit(".tdata."), []byte(nm))
			s.typ = shtProgbits
			s.flags = shfAlloc | shfWrite | shfTls
			s.data = gouts[gi].data
		}
		if moxierun.BytesEqual([]byte(nm), moxierun.Lit("llvm.used")) {
			s.flags |= 0x200000
		}
		gouts[gi].sec = int32(int32(len(secs)))
		secs = moxierun.Push(secs, s)
	}

	totalRelocs := int32(0)
	_ = totalRelocs
	for i := int32(0); i < nOut; i++ {
		totalRelocs += int32(int32(len(outs[i].relocs)))
	}
	for gi := int32(0); gi < m.nGlobals; gi++ {
		totalRelocs += int32(int32(len(gouts[gi].relocs)))
	}
	syms := make([]Sym, nOut+m.nGlobals+totalRelocs+64)
	_ = syms
	nsyms := int32(1)
	_ = nsyms
	symOf := SpanTab{}
	_ = symOf
	symOf.init((nOut+m.nGlobals)*2 + 64)
	for gi := int32(0); gi < m.nGlobals; gi++ {
		g := m.globals[gi]
		_ = g
		if g.local == 0 {
			continue
		}
		syms[nsyms].info = (stbLocal << 4) | sttObject
		if g.tls == 1 {
			syms[nsyms].info = (stbLocal << 4) | sttTls
		}
		syms[nsyms].shndx = uint16(gouts[gi].sec)
		syms[nsyms].size = uint64(gouts[gi].size)
		if g.hidden == 1 {
			syms[nsyms].other = stvHidden
		}
		gouts[gi].symIdx = nsyms
		symOf.set(src, g.nameOff, g.nameLen, nsyms)
		nsyms++
	}
	for i := int32(0); i < nOut; i++ {
		if m.funcs[outs[i].fi].linkage != 1 {
			continue
		}
		syms[nsyms].info = (stbLocal << 4) | sttFunc
		syms[nsyms].shndx = uint16(outs[i].textSec)
		syms[nsyms].size = uint64(int32(len(outs[i].code)))
		if m.funcs[outs[i].fi].hidden == 1 {
			syms[nsyms].other = stvHidden
		}
		outs[i].symIdx = nsyms
		symOf.set(src, m.funcs[outs[i].fi].nameOff, m.funcs[outs[i].fi].nameLen, nsyms)
		nsyms++
	}
	firstGlobal := nsyms
	_ = firstGlobal
	for i := int32(0); i < nOut; i++ {
		if m.funcs[outs[i].fi].linkage == 1 {
			continue
		}
		bind := stbGlobal
		_ = bind
		if m.funcs[outs[i].fi].linkage == 2 {
			bind = stbWeak
		}
		syms[nsyms].info = (bind << 4) | sttFunc
		syms[nsyms].shndx = uint16(outs[i].textSec)
		syms[nsyms].size = uint64(int32(len(outs[i].code)))
		if m.funcs[outs[i].fi].hidden == 1 {
			syms[nsyms].other = stvHidden
		}
		outs[i].symIdx = nsyms
		symOf.set(src, m.funcs[outs[i].fi].nameOff, m.funcs[outs[i].fi].nameLen, nsyms)
		nsyms++
	}
	for gi := int32(0); gi < m.nGlobals; gi++ {
		g := m.globals[gi]
		_ = g
		if g.local == 1 {
			continue
		}
		bind := stbGlobal
		_ = bind
		if g.weak == 1 {
			bind = stbWeak
		}
		syms[nsyms].info = (bind << 4) | sttObject
		if g.tls == 1 {
			syms[nsyms].info = (bind << 4) | sttTls
		}
		syms[nsyms].shndx = uint16(gouts[gi].sec)
		syms[nsyms].size = uint64(gouts[gi].size)
		if g.hidden == 1 {
			syms[nsyms].other = stvHidden
		}
		gouts[gi].symIdx = nsyms
		symOf.set(src, g.nameOff, g.nameLen, nsyms)
		nsyms++
	}

	for gi := int32(0); gi < m.nGlobals; gi++ {
		g := m.globals[gi]
		_ = g
		if g.kind != gkAlias {
			continue
		}
		if ts, tok := symOf.get(src, g.aliasOff, g.aliasLen); tok {
			si := gouts[gi].symIdx
			_ = si
			syms[si].shndx = syms[ts].shndx
			syms[si].value = syms[ts].value
			syms[si].size = syms[ts].size
			syms[si].other = syms[ts].other
		}
	}

	extras := make([]ExtraSym, 32)
	_ = extras
	nExtra := int32(0)
	_ = nExtra
	for i := int32(0); i < nOut; i++ {
		for k := int32(0); k < int32(int32(len(outs[i].relocs))); k++ {
			var rl Reloc = outs[i].relocs[k]
			_ = rl
			if int32(len(rl.name)) != 0 {
				found := int32(-1)
				_ = found
				for j := int32(0); j < nExtra; j++ {
					if moxierun.BytesEqual([]byte(extras[j].name), []byte(rl.name)) {
						found = extras[j].sym
						break
					}
				}
				if found < 0 {
					if nsyms < int32(int32(len(syms))) {
						syms[nsyms].info = (stbGlobal << 4) | sttNotype
						syms[nsyms].shndx = 0
						found = nsyms
						extras[nExtra].name = []byte(rl.name)
						extras[nExtra].sym = nsyms
						nExtra++
						nsyms++
					}
				}
				rl.sym = found
				outs[i].relocs[k] = rl
				continue
			}
			nsyms = resolveReloc(src, m, &symOf, syms, nsyms, &outs[i].relocs[k])
		}
	}
	for gi := int32(0); gi < m.nGlobals; gi++ {
		for k := int32(0); k < int32(int32(len(gouts[gi].relocs))); k++ {
			nsyms = resolveReloc(src, m, &symOf, syms, nsyms, &gouts[gi].relocs[k])
		}
	}

	strtab := make([]byte, 1)
	_ = strtab
	strtab[0] = 0
	slen := int32(1)
	_ = slen
	for i := int32(0); i < nOut; i++ {
		off := slen
		_ = off
		for j := int32(0); j < int32(int32(len(outs[i].name))); j++ {
			strtab = moxierun.Push(strtab, outs[i].name[j])
			slen++
		}
		strtab = moxierun.Push(strtab, 0)
		slen++
		syms[outs[i].symIdx].nameOff = uint32(off)
	}
	for gi := int32(0); gi < m.nGlobals; gi++ {
		nm := []byte(irName(src, m.globals[gi].nameOff, m.globals[gi].nameLen))
		_ = nm
		off := slen
		_ = off
		for j := int32(0); j < int32(int32(len(nm))); j++ {
			strtab = moxierun.Push(strtab, nm[j])
			slen++
		}
		strtab = moxierun.Push(strtab, 0)
		slen++
		syms[gouts[gi].symIdx].nameOff = uint32(off)
	}

	for i := int32(1); i < nsyms; i++ {
		if syms[i].nameOff != 0 {
			continue
		}

		var nm []byte
		_ = nm
		found := false
		_ = found
		for k := int32(0); k < nOut && !found; k++ {
			for j := int32(0); j < int32(int32(len(outs[k].relocs))); j++ {
				if int32(len(outs[k].relocs[j].name)) != 0 {
					continue
				}
				if outs[k].relocs[j].sym == i {
					nm = []byte(irName(src, outs[k].relocs[j].nameOff, outs[k].relocs[j].nameLen))
					found = true
					break
				}
			}
		}
		for k := int32(0); k < m.nGlobals && !found; k++ {
			for j := int32(0); j < int32(int32(len(gouts[k].relocs))); j++ {
				if gouts[k].relocs[j].sym == i {
					nm = []byte(irName(src, gouts[k].relocs[j].nameOff, gouts[k].relocs[j].nameLen))
					found = true
					break
				}
			}
		}
		if !found {
			continue
		}
		off := slen
		_ = off
		for j := int32(0); j < int32(int32(len(nm))); j++ {
			strtab = moxierun.Push(strtab, nm[j])
			slen++
		}
		strtab = moxierun.Push(strtab, 0)
		slen++
		syms[i].nameOff = uint32(off)
	}
	for j := int32(0); j < nExtra; j++ {
		off := slen
		_ = off
		nm := []byte(extras[j].name)
		_ = nm
		for k := int32(0); k < int32(int32(len(nm))); k++ {
			strtab = moxierun.Push(strtab, nm[k])
			slen++
		}
		strtab = moxierun.Push(strtab, 0)
		slen++
		syms[extras[j].sym].nameOff = uint32(off)
	}
	symBytes := make([]byte, nsyms*24)
	_ = symBytes
	for i := int32(0); i < nsyms; i++ {
		at := i * 24
		_ = at
		putU32(symBytes, at, syms[i].nameOff)
		symBytes[at+4] = syms[i].info
		symBytes[at+5] = syms[i].other
		putU16(symBytes, at+6, syms[i].shndx)
		putU64(symBytes, at+8, syms[i].value)
		putU64(symBytes, at+16, syms[i].size)
	}

	jobs := make([]RelaJob, nOut+m.nGlobals)
	_ = jobs
	nJobs := int32(0)
	_ = nJobs
	for i := int32(0); i < nOut; i++ {
		if int32(int32(len(outs[i].relocs))) == 0 {
			continue
		}
		jobs[nJobs] = RelaJob{sec: outs[i].textSec, relocs: outs[i].relocs}
		nJobs++
	}
	for gi := int32(0); gi < m.nGlobals; gi++ {
		if int32(int32(len(gouts[gi].relocs))) == 0 {
			continue
		}
		jobs[nJobs] = RelaJob{sec: gouts[gi].sec, relocs: gouts[gi].relocs}
		nJobs++
	}
	relaSecs := make([]int32, nJobs)
	_ = relaSecs
	for j := int32(0); j < nJobs; j++ {
		target := jobs[j].sec
		_ = target
		nm := moxierun.Concat(moxierun.Lit(".rela"), []byte(secs[target].name))
		_ = nm
		e := Sec{name: nm, typ: shtRela, flags: shfInfoLink, align: 8, entsize: 24}
		_ = e
		relaSecs[j] = int32(int32(len(secs)))
		secs = moxierun.Push(secs, e)
	}

	groupSec := make([]int32, m.nGlobals)
	_ = groupSec
	nGroup := int32(0)
	_ = nGroup
	for gi := int32(0); gi < m.nGlobals; gi++ {
		if m.globals[gi].weak != 1 || m.globals[gi].kind == gkAlias {
			continue
		}
		member := gouts[gi].sec
		_ = member
		if member <= 0 {
			continue
		}
		gb := make([]byte, 8)
		_ = gb
		putU32(gb, 0, 1)
		putU32(gb, 4, uint32(member))
		e := Sec{name: moxierun.Concat(moxierun.Lit(".group."), []byte(secs[member].name[1:])), typ: shtGroup, align: 4, entsize: 4, data: gb, size: 8}
		_ = e
		groupSec[nGroup] = int32(int32(len(secs)))
		nGroup++
		secs = moxierun.Push(secs, e)
	}
	noteIdx := int32(int32(len(secs)))
	_ = noteIdx
	_ = noteIdx
	secs = moxierun.Push(secs, Sec{name: moxierun.Lit(".note.GNU-stack"), typ: shtProgbits, align: 1})
	symIdx := int32(int32(len(secs)))
	_ = symIdx
	secs = moxierun.Push(secs, Sec{name: moxierun.Lit(".symtab"), typ: shtSymtab, align: 8, entsize: 24, info: uint32(firstGlobal), data: symBytes, size: int64(int32(len(symBytes)))})
	strIdx := int32(int32(len(secs)))
	_ = strIdx
	secs = moxierun.Push(secs, Sec{name: moxierun.Lit(".strtab"), typ: shtStrtab, align: 1, data: strtab, size: int64(int32(len(strtab)))})
	shstrIdx := int32(int32(len(secs)))
	_ = shstrIdx
	secs = moxierun.Push(secs, Sec{name: moxierun.Lit(".shstrtab"), typ: shtStrtab, align: 1})
	secs[symIdx].link = uint32(strIdx)

	gi2 := int32(0)
	_ = gi2
	for gi := int32(0); gi < m.nGlobals; gi++ {
		if m.globals[gi].weak != 1 || m.globals[gi].kind == gkAlias {
			continue
		}
		if gouts[gi].sec <= 0 {
			continue
		}
		if gi2 >= nGroup {
			break
		}
		gs := groupSec[gi2]
		_ = gs
		secs[gs].link = uint32(symIdx)
		secs[gs].info = uint32(gouts[gi].symIdx)
		gi2++
	}

	for j := int32(0); j < nJobs; j++ {
		rls := jobs[j].relocs
		_ = rls
		rb := make([]byte, int32(int32(len(rls)))*24)
		_ = rb
		for k := int32(0); k < int32(int32(len(rls))); k++ {
			rl := rls[k]
			_ = rl
			at := k * 24
			_ = at
			putU64(rb, at, uint64(rl.at))
			putU64(rb, at+8, (uint64(uint32(rl.sym))<<32)|uint64(rl.typ))
			putU64(rb, at+16, uint64(int64(rl.addend)))
		}
		si := relaSecs[j]
		_ = si
		secs[si].data = rb
		secs[si].size = int64(int32(len(rb)))
		secs[si].link = uint32(symIdx)
		secs[si].info = uint32(jobs[j].sec)
	}

	{
		dfData, dfRelocs := buildDebugFrame(outs, nOut)
		_ = dfData
		_ = dfRelocs
		dfIdx := int32(int32(len(secs)))
		_ = dfIdx
		secs = moxierun.Push(secs, Sec{name: moxierun.Lit(".debug_frame"), typ: shtProgbits, align: 8, data: dfData, size: int64(int32(len(dfData)))})
		rb := make([]byte, int32(int32(len(dfRelocs)))*24)
		_ = rb
		for k := int32(0); k < int32(int32(len(dfRelocs))); k++ {
			rl := dfRelocs[k]
			_ = rl
			at := k * 24
			_ = at
			putU64(rb, at, uint64(rl.at))
			putU64(rb, at+8, (uint64(uint32(rl.sym))<<32)|uint64(rl.typ))
			putU64(rb, at+16, uint64(int64(rl.addend)))
		}
		secs = moxierun.Push(secs, Sec{name: moxierun.Lit(".rela.debug_frame"), typ: shtRela, align: 8, entsize: 24, data: rb, size: int64(int32(len(rb))), link: uint32(symIdx), info: uint32(dfIdx)})
	}

	shstr := make([]byte, 1)
	_ = shstr
	shstr[0] = 0
	for si := int32(1); si < int32(int32(len(secs))); si++ {
		secs[si].nameOff = uint32(int32(len(shstr)))
		for j := int32(0); j < int32(int32(len(secs[si].name))); j++ {
			shstr = moxierun.Push(shstr, secs[si].name[j])
		}
		shstr = moxierun.Push(shstr, 0)
	}
	secs[shstrIdx].data = shstr
	secs[shstrIdx].size = int64(int32(len(shstr)))
	nsec := int32(int32(len(secs)))
	_ = nsec
	soff := int64(64)
	_ = soff
	for si := int32(1); si < nsec; si++ {
		soff = alignTo(soff, int64(secs[si].align))
		secs[si].off = soff
		soff += secs[si].size
	}
	shoff := alignTo(soff, 8)
	_ = shoff
	total := shoff + int64(nsec)*64
	_ = total
	out := make([]byte, int32(total))
	_ = out
	putU32(out, 0, 0x464c457f)
	out[4] = 2
	out[5] = 1
	out[6] = 1
	out[7] = 0
	putU16(out, 16, 1)
	putU16(out, 18, 62)
	putU32(out, 20, 1)
	putU64(out, 24, 0)
	putU64(out, 32, 0)
	putU64(out, 40, uint64(shoff))
	putU32(out, 48, 0)
	putU16(out, 52, 64)
	putU16(out, 54, 0)
	putU16(out, 56, 0)
	putU16(out, 58, 64)
	putU16(out, 60, uint16(nsec))
	putU16(out, 62, uint16(shstrIdx))
	for si := int32(1); si < nsec; si++ {
		if secs[si].typ == shtNobits {
			continue
		}
		base := int32(secs[si].off)
		_ = base
		for j := int32(0); j < int32(secs[si].size); j++ {
			out[base+j] = secs[si].data[j]
		}
	}
	for si := int32(0); si < nsec; si++ {
		at := int32(shoff) + si*64
		_ = at
		putU32(out, at, secs[si].nameOff)
		putU32(out, at+4, secs[si].typ)
		putU64(out, at+8, secs[si].flags)
		putU64(out, at+16, 0)
		putU64(out, at+24, uint64(secs[si].off))
		putU64(out, at+32, uint64(secs[si].size))
		putU32(out, at+40, secs[si].link)
		putU32(out, at+44, secs[si].info)
		putU64(out, at+48, secs[si].align)
		putU64(out, at+56, secs[si].entsize)
	}
	err := os.WriteFile(path, out, 0644)
	_ = err
	if err != nil {
		os.Stderr.WriteString(moxierun.ConcatN([][]byte{moxierun.Lit("mxc-llc: "), []byte(path), moxierun.Lit(": "), []byte(err.Error()), moxierun.Lit("\n")}))
		return false
	}
	return true
}

func itoa32(n int32) (s []byte) {
	neg := false
	_ = neg
	if n < 0 {
		neg = true
		n = -n
	}
	if n == 0 {
		return moxierun.Lit("0")
	}
	b := make([]byte, 12)
	_ = b
	i := int32(12)
	_ = i
	for n > 0 {
		i--
		b[i] = byte(n%10) + '0'
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return []byte(moxierun.Reslice(b, int32(i), int32(len(b))))
}

//mxtogo:generated stringer
func (v Sec) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Sym) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v OutFn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v OutGlobal) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ExtraSym) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RelaJob) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DataFill) String() string {
	return string(moxierun.Render(v))
}
