package gosym

import (
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Sym struct {
	Value     uint64
	Type      byte
	Name      []byte
	GoType    uint64
	Func      *Func
	goVersion version
}

func (s *Sym) Static() (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Sym).Static called on nil"))
	}
	return s.Type >= 'a'
}

func (s *Sym) nameWithoutInst() (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Sym).nameWithoutInst called on nil"))
	}
	start := bytes.Index([]byte(s.Name), moxierun.Lit("["))
	_ = start
	if start < 0 {
		return []byte(s.Name)
	}
	end := bytes.LastIndex([]byte(s.Name), moxierun.Lit("]"))
	_ = end
	if end < 0 {

		return []byte(s.Name)
	}
	return []byte(moxierun.Concat([]byte(s.Name[0:start]), []byte(s.Name[end+1:])))
}

func (s *Sym) PackageName() (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Sym).PackageName called on nil"))
	}
	name := []byte(s.nameWithoutInst())
	_ = name

	if s.goVersion >= ver120 && (bytes.HasPrefix([]byte(name), moxierun.Lit("go:")) || bytes.HasPrefix([]byte(name), moxierun.Lit("type:"))) {
		return moxierun.Lit("")
	}

	if s.goVersion <= ver118 && (bytes.HasPrefix([]byte(name), moxierun.Lit("go.")) || bytes.HasPrefix([]byte(name), moxierun.Lit("type."))) {
		return moxierun.Lit("")
	}
	pathend := bytes.LastIndex([]byte(name), moxierun.Lit("/"))
	_ = pathend
	if pathend < 0 {
		pathend = 0
	}
	if i := bytes.Index([]byte(name[pathend:]), moxierun.Lit(".")); i != -1 {
		return []byte(name[:pathend+i])
	}
	return moxierun.Lit("")
}

func (s *Sym) ReceiverName() (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Sym).ReceiverName called on nil"))
	}
	name := []byte(s.nameWithoutInst())
	_ = name

	pathend := bytes.LastIndex([]byte(name), moxierun.Lit("/"))
	_ = pathend
	if pathend < 0 {
		pathend = 0
	}

	l := bytes.Index([]byte(name[pathend:]), moxierun.Lit("."))
	_ = l

	r := bytes.LastIndex([]byte(name[pathend:]), moxierun.Lit("."))
	_ = r
	if l == -1 || r == -1 || l == r {

		return moxierun.Lit("")
	}

	r = bytes.LastIndex([]byte(s.Name[pathend:]), moxierun.Lit("."))
	return []byte(s.Name[pathend+l+1 : pathend+r])
}

func (s *Sym) BaseName() (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Sym).BaseName called on nil"))
	}
	name := []byte(s.nameWithoutInst())
	_ = name
	if i := bytes.LastIndex([]byte(name), moxierun.Lit(".")); i != -1 {
		if !moxierun.BytesEqual([]byte(s.Name), []byte(name)) {
			brack := bytes.Index([]byte(s.Name), moxierun.Lit("["))
			_ = brack
			if i > brack {

				i = bytes.LastIndex([]byte(s.Name), moxierun.Lit("."))
			}
		}
		return []byte(s.Name[i+1:])
	}
	return []byte(s.Name)
}

type Func struct {
	Entry uint64
	*Sym
	End       uint64
	Params    []*Sym
	Locals    []*Sym
	FrameSize int32
	LineTable *LineTable
	Obj       *Obj
}

type Obj struct {
	Funcs []Func
	Paths []Sym
}

type Table struct {
	Syms     []Sym
	Funcs    []Func
	Files    map[string]*Obj
	Objs     []Obj
	go12line *LineTable
}

type sym struct {
	value  uint64
	gotype uint64
	typ    byte
	name   []byte
}

func littleEndianSymtab() (out []byte) {
	return []byte([]byte{0xFD, 0xFF, 0xFF, 0xFF, 0x00, 0x00, 0x00})
}

func bigEndianSymtab() (out []byte) {
	return []byte([]byte{0xFF, 0xFF, 0xFF, 0xFD, 0x00, 0x00, 0x00})
}

func oldLittleEndianSymtab() (out []byte) {
	return []byte([]byte{0xFE, 0xFF, 0xFF, 0xFF, 0x00, 0x00})
}

func readSymtab(data []byte) (out []sym, err error) {
	if int32(len(data)) == 0 {

		return nil, nil
	}
	var order binary.ByteOrder = binary.BigEndian()
	_ = order
	newTable := false
	_ = newTable

	pos := int32(0)
	_ = pos
	switch {
	case bytes.HasPrefix(data, oldLittleEndianSymtab()):

		pos = 6
		order = binary.LittleEndian()
	case bytes.HasPrefix(data, bigEndianSymtab()):
		newTable = true
	case bytes.HasPrefix(data, littleEndianSymtab()):
		newTable = true
		order = binary.LittleEndian()
	}
	var ptrsz int32
	_ = ptrsz
	if newTable {
		if int32(len(data))-pos < 8 {
			return nil, &DecodingError{int32(len(data)), moxierun.Lit("unexpected EOF"), nil}
		}
		ptrsz = int32(data[pos+7])
		if ptrsz != 4 && ptrsz != 8 {
			return nil, &DecodingError{7, moxierun.Lit("invalid pointer size"), moxierun.AsStringerInt32(ptrsz)}
		}
		pos += 8
	}
	var s sym
	_ = s
	for int32(len(data))-pos >= 4 {
		var typ byte
		_ = typ
		if newTable {

			typ = data[pos] & 0x3F
			wideValue := data[pos]&0x40 != 0
			_ = wideValue
			goType := data[pos]&0x80 != 0
			_ = goType
			if typ < 26 {
				typ += 'A'
			} else {
				typ += 'a' - 26
			}
			s.typ = typ
			pos++
			if wideValue {
				if int32(len(data))-pos < ptrsz {
					return nil, &DecodingError{int32(len(data)), moxierun.Lit("unexpected EOF"), nil}
				}

				if ptrsz == 8 {
					s.value = order.Uint64(moxierun.Reslice(data, int32(pos), int32(pos+8)))
					pos += 8
				} else {
					s.value = uint64(order.Uint32(moxierun.Reslice(data, int32(pos), int32(pos+4))))
					pos += 4
				}
			} else {

				s.value = 0
				shift := uint32(0)
				_ = shift
				for int32(len(data))-pos > 0 && data[pos]&0x80 != 0 {
					s.value |= uint64(data[pos]&0x7F) << shift
					shift += 7
					pos++
				}
				if int32(len(data))-pos == 0 {
					return nil, &DecodingError{int32(len(data)), moxierun.Lit("unexpected EOF"), nil}
				}
				s.value |= uint64(data[pos]) << shift
				pos++
			}
			if goType {
				if int32(len(data))-pos < ptrsz {
					return nil, &DecodingError{int32(len(data)), moxierun.Lit("unexpected EOF"), nil}
				}

				if ptrsz == 8 {
					s.gotype = order.Uint64(moxierun.Reslice(data, int32(pos), int32(pos+8)))
					pos += 8
				} else {
					s.gotype = uint64(order.Uint32(moxierun.Reslice(data, int32(pos), int32(pos+4))))
					pos += 4
				}
			}
		} else {

			s.value = uint64(order.Uint32(moxierun.Reslice(data, int32(pos), int32(pos+4))))
			if int32(len(data))-pos < 5 {
				return nil, &DecodingError{int32(len(data)), moxierun.Lit("unexpected EOF"), nil}
			}
			typ = data[pos+4]
			if typ&0x80 == 0 {
				return nil, &DecodingError{int32(len(data)) - pos + 4, moxierun.Lit("bad symbol type"), moxierun.AsStringerUint32(typ)}
			}
			typ &^= 0x80
			s.typ = typ
			pos += 5
		}

		var i int32
		_ = i
		var nnul int32
		_ = nnul
		for i = 0; i < int32(len(data))-pos; i++ {
			if data[pos+i] == 0 {
				nnul = 1
				break
			}
		}
		switch typ {
		case 'z', 'Z':
			pos += i + nnul
			for i = 0; i+2 <= int32(len(data))-pos; i += 2 {
				if data[pos+i] == 0 && data[pos+i+1] == 0 {
					nnul = 2
					break
				}
			}
		}
		if int32(len(data))-pos < i+nnul {
			return nil, &DecodingError{int32(len(data)), moxierun.Lit("unexpected EOF"), nil}
		}
		s.name = moxierun.Reslice(data, int32(pos), int32(pos+i))
		i += nnul
		pos += i
		if !newTable {
			if int32(len(data))-pos < 4 {
				return nil, &DecodingError{int32(len(data)), moxierun.Lit("unexpected EOF"), nil}
			}

			s.gotype = uint64(order.Uint32(moxierun.Reslice(data, int32(pos), int32(pos+4))))
			pos += 4
		}
		out = moxierun.Push(out, s)
	}
	return moxierun.Clone(out), nil
}

func NewTable(symtab []byte, pcln *LineTable) (out *Table, err error) {
	syms, err := readSymtab(symtab)
	_ = syms
	_ = err
	if err != nil {
		return nil, err
	}
	var t Table
	_ = t
	if pcln.isGo12() {
		t.go12line = pcln
	}
	fname := map[uint16][]byte{}
	_ = fname
	t.Syms = make([]Sym, 0, int32(len(syms)))
	var nf int32 = 0
	_ = nf
	var nz int32 = 0
	_ = nz
	lasttyp := uint8(0)
	_ = lasttyp
	for __moxie_i := range syms {
		_ = __moxie_i
		var si int32 = int32(__moxie_i)
		_ = si
		s := syms[si]
		_ = s
		var ns int32 = int32(len(t.Syms))
		_ = ns
		t.Syms = moxierun.Reslice(t.Syms, int32(0), int32(ns+1))
		ts := &t.Syms[ns]
		_ = ts
		ts.Type = s.typ
		ts.Value = s.value
		ts.GoType = s.gotype
		ts.goVersion = pcln.version
		switch s.typ {
		default:
			var w int32 = 0
			b := s.name
			for i := int32(0); i < int32(len(b)); i++ {
				if b[i] == 0xc2 && i+1 < int32(len(b)) && b[i+1] == 0xb7 {
					i++
					b[i] = '.'
				}
				b[w] = b[i]
				w++
			}
			ts.Name = moxierun.Reslice(s.name, int32(0), int32(w))
		case 'z', 'Z':
			if lasttyp != 'z' && lasttyp != 'Z' {
				nz++
			}
			for i := int32(0); i < int32(len(s.name)); i += 2 {
				eltIdx := func() uint16 {
					__moxie_recv := binary.BigEndian()
					_ = __moxie_recv
					return __moxie_recv.Uint16(moxierun.Reslice(s.name, int32(i), int32(i+2)))
				}()
				_ = eltIdx
				elt, ok := fname[eltIdx]
				_ = elt
				_ = ok
				if !ok {
					return nil, &DecodingError{-1, moxierun.Lit("bad filename code"), moxierun.AsStringerUint32(eltIdx)}
				}
				var nameLen int32 = int32(len(ts.Name))
				_ = nameLen
				if nameLen > 0 && ts.Name[nameLen-1] != '/' {
					ts.Name = moxierun.Concat([]byte(ts.Name), moxierun.Lit("/"))
				}
				ts.Name = moxierun.Concat([]byte(ts.Name), []byte(elt))
			}
		}
		switch s.typ {
		case 'T', 't', 'L', 'l':
			nf++
		case 'f':
			fname[uint16(s.value)] = ts.Name
		}
		lasttyp = s.typ
	}
	t.Funcs = make([]Func, 0, nf)
	t.Files = map[string]*Obj{}
	var obj *Obj
	_ = obj
	if t.go12line != nil {

		t.Objs = make([]Obj, 1)
		obj = &t.Objs[0]
		t.go12line.go12MapFiles(t.Files, obj)
	} else {
		t.Objs = make([]Obj, 0, nz)
	}
	var lastf int32 = 0
	_ = lastf

	pline := pcln
	_ = pline
	for i := int32(0); i < int32(len(t.Syms)); i++ {
		psym := &t.Syms[i]
		_ = psym
		switch psym.Type {
		case 'Z', 'z':
			if t.go12line != nil {

				break
			}

			if obj != nil {
				obj.Funcs = moxierun.Reslice(t.Funcs, int32(lastf), int32(len(t.Funcs)))
			}
			lastf = int32(len(t.Funcs))
			var objIdx int32 = int32(len(t.Objs))
			t.Objs = moxierun.Reslice(t.Objs, int32(0), int32(objIdx+1))
			obj = &t.Objs[objIdx]

			var end int32
			for end = i + 1; end < int32(len(t.Syms)); end++ {
				if c := t.Syms[end].Type; c != 'Z' && c != 'z' {
					break
				}
			}
			obj.Paths = moxierun.Reslice(t.Syms, int32(i), int32(end))
			i = end - 1
			var depth int32 = 0
			for __moxie_i := range obj.Paths {
				_ = __moxie_i
				var j int32 = int32(__moxie_i)
				_ = j
				s := &obj.Paths[j]
				_ = s
				if int32(len(s.Name)) == 0 {
					depth--
				} else {
					if depth == 0 {
						t.Files[string(s.Name)] = obj
					}
					depth++
				}
			}
		case 'T', 't', 'L', 'l':
			var funcCount int32 = int32(len(t.Funcs))
			if funcCount > 0 {
				t.Funcs[funcCount-1].End = psym.Value
			}
			if moxierun.BytesEqual([]byte(psym.Name), moxierun.Lit("runtime.etext")) || moxierun.BytesEqual([]byte(psym.Name), moxierun.Lit("etext")) {
				continue
			}

			var np, na int32
			var end int32
		countloop:
			for end = i + 1; end < int32(len(t.Syms)); end++ {
				switch t.Syms[end].Type {
				case 'T', 't', 'L', 'l', 'Z', 'z':
					break countloop
				case 'p':
					np++
				case 'a':
					na++
				}
			}
			var fnIdx int32 = int32(len(t.Funcs))
			t.Funcs = moxierun.Reslice(t.Funcs, int32(0), int32(fnIdx+1))
			fn := &t.Funcs[fnIdx]
			psym.Func = fn
			fn.Params = make([]*Sym, 0, np)
			fn.Locals = make([]*Sym, 0, na)
			fn.Sym = psym
			fn.Entry = psym.Value
			fn.Obj = obj
			if t.go12line != nil {

				fn.LineTable = t.go12line
			} else if pline != nil {
				fn.LineTable = pline.slice(fn.Entry)
				pline = fn.LineTable
			}
			for j := int32(i); j < end; j++ {
				s := &t.Syms[j]
				_ = s
				switch s.Type {
				case 'm':
					fn.FrameSize = int32(s.Value)
				case 'p':
					var pn int32 = int32(len(fn.Params))
					fn.Params = moxierun.Reslice(fn.Params, int32(0), int32(pn+1))
					fn.Params[pn] = s
				case 'a':
					var ln int32 = int32(len(fn.Locals))
					fn.Locals = moxierun.Reslice(fn.Locals, int32(0), int32(ln+1))
					fn.Locals[ln] = s
				}
			}
			i = end - 1
		}
	}
	if t.go12line != nil && nf == 0 {
		t.Funcs = t.go12line.go12Funcs()
	}
	if obj != nil {
		obj.Funcs = moxierun.Reslice(t.Funcs, int32(lastf), int32(len(t.Funcs)))
	}
	return &t, nil
}

func (t *Table) PCToFunc(pc uint64) (out *Func) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Table).PCToFunc called on nil"))
	}
	funcs := t.Funcs
	_ = funcs
	for int32(len(funcs)) > 0 {
		var m int32 = int32(len(funcs)) / 2
		_ = m
		fn := &funcs[m]
		_ = fn
		switch {
		case pc < fn.Entry:
			funcs = moxierun.Reslice(funcs, int32(0), int32(m))
		case fn.Entry <= pc && pc < fn.End:
			return fn
		default:
			funcs = moxierun.Reslice(funcs, int32(m+1), int32(len(funcs)))
		}
	}
	return nil
}

func (t *Table) PCToLine(pc uint64) (file []byte, line int32, fn *Func) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Table).PCToLine called on nil"))
	}
	if fn = t.PCToFunc(pc); fn == nil {
		return file, line, fn
	}
	if t.go12line != nil {
		file = []byte(t.go12line.go12PCToFile(pc))
		line = t.go12line.go12PCToLine(pc)
	} else {
		file, line = fn.Obj.lineFromAline(fn.LineTable.PCToLine(pc))
	}
	return file, line, fn
}

func (t *Table) LineToPC(file []byte, line int32) (pc uint64, fn *Func, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Table).LineToPC called on nil"))
	}
	obj, ok := t.Files[string(file)]
	_ = obj
	_ = ok
	if !ok {
		return 0, nil, func() error {
			__moxie_iface := UnknownFileError(file)
			return &__moxie_iface
		}()
	}
	if t.go12line != nil {
		found := t.go12line.go12LineToPC(file, line)
		_ = found
		if found == 0 {
			return 0, nil, &UnknownLineError{[]byte(file), line}
		}
		return found, t.PCToFunc(found), nil
	}
	abs, err := obj.alineFromLine(file, line)
	_ = abs
	_ = err
	if err != nil {
		return pc, fn, err
	}
	for __moxie_i := range obj.Funcs {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		f := &obj.Funcs[i]
		_ = f
		found := f.LineTable.LineToPC(abs, f.End)
		_ = found
		if found != 0 {
			return found, f, nil
		}
	}
	return 0, nil, &UnknownLineError{[]byte(file), line}
}

func (t *Table) LookupSym(name []byte) (out *Sym) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Table).LookupSym called on nil"))
	}

	for __moxie_i := range t.Syms {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s := &t.Syms[i]
		_ = s
		switch s.Type {
		case 'T', 't', 'L', 'l', 'D', 'd', 'B', 'b':
			if moxierun.BytesEqual([]byte(s.Name), []byte(name)) {
				return s
			}
		}
	}
	return nil
}

func (t *Table) LookupFunc(name []byte) (out *Func) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Table).LookupFunc called on nil"))
	}
	for __moxie_i := range t.Funcs {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		f := &t.Funcs[i]
		_ = f
		if moxierun.BytesEqual([]byte(f.Sym.Name), []byte(name)) {
			return f
		}
	}
	return nil
}

func (t *Table) SymByAddr(addr uint64) (out *Sym) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Table).SymByAddr called on nil"))
	}
	for __moxie_i := range t.Syms {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s := &t.Syms[i]
		_ = s
		switch s.Type {
		case 'T', 't', 'L', 'l', 'D', 'd', 'B', 'b':
			if s.Value == addr {
				return s
			}
		}
	}
	return nil
}

type stackEnt struct {
	path   []byte
	start  int32
	offset int32
	prev   *stackEnt
}

func (o *Obj) lineFromAline(aline int32) (path []byte, line int32) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Obj).lineFromAline called on nil"))
	}
	noPath := &stackEnt{moxierun.Lit(""), 0, 0, nil}
	_ = noPath
	tos := noPath
	_ = tos
pathloop:
	for _, s := range o.Paths {
		val := int32(s.Value)
		_ = val
		switch {
		case val > aline:
			break pathloop
		case val == 1:

			tos = &stackEnt{[]byte(s.Name), val, 0, noPath}
		case moxierun.BytesEqual([]byte(s.Name), moxierun.Lit("")):

			if tos == noPath {
				return moxierun.Lit("<malformed symbol table>"), 0
			}
			tos.prev.offset += val - tos.start
			tos = tos.prev
		default:

			tos = &stackEnt{[]byte(s.Name), val, 0, tos}
		}
	}
	if tos == noPath {
		return moxierun.Lit(""), 0
	}
	return []byte(tos.path), aline - tos.start - tos.offset + 1
}

func (o *Obj) alineFromLine(path []byte, line int32) (aline int32, err error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*Obj).alineFromLine called on nil"))
	}
	if line < 1 {
		return 0, &UnknownLineError{[]byte(path), line}
	}
	for __moxie_i, s := range o.Paths {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i

		if !moxierun.BytesEqual([]byte(s.Name), []byte(path)) {
			continue
		}
		var depth int32 = 0
		_ = depth
		var incstart int32
		_ = incstart
		line += int32(s.Value)
	pathloop:
		for _, p := range moxierun.Reslice(o.Paths, int32(i), int32(len(o.Paths))) {
			val := int32(p.Value)
			_ = val
			switch {
			case depth == 1 && val >= line:
				return line - 1, nil
			case moxierun.BytesEqual([]byte(p.Name), moxierun.Lit("")):
				depth--
				if depth == 0 {
					break pathloop
				} else if depth == 1 {
					line += val - incstart
				}
			default:
				if depth == 1 {
					incstart = val
				}
				depth++
			}
		}
		return 0, &UnknownLineError{[]byte(path), line}
	}
	return 0, func() error {
		__moxie_iface := UnknownFileError(path)
		return &__moxie_iface
	}()
}

type UnknownFileError []byte

func (e UnknownFileError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("unknown file: "), []byte(e)))
}

func (e UnknownFileError) String() (rs string) { return string(e.Error()) }

type UnknownLineError struct {
	File []byte
	Line int32
}

func (e UnknownLineError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("no code at "), []byte(e.File), moxierun.Lit(":"), []byte(strconv.Itoa(e.Line))}))
}

func (e UnknownLineError) String() (rs string) { return string(e.Error()) }

type DecodingError struct {
	off int32
	msg []byte
	val fmt.Stringer
}

func (e DecodingError) Error() (rs string) {
	if e.val != nil {
		return string(moxierun.Concat([]byte(e.msg), []byte(fmt.Sprintf(moxierun.Lit(" '%v' at byte %#x"), e.val, e.off))))
	}
	return string(moxierun.Concat([]byte(e.msg), []byte(fmt.Sprintf(moxierun.Lit(" at byte %#x"), e.off))))
}

func (e DecodingError) String() (rs string) { return string(e.Error()) }

//mxtogo:generated stringer
func (v Sym) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Func) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Obj) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Table) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sym) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v stackEnt) String() string {
	return string(moxierun.Render(v))
}
