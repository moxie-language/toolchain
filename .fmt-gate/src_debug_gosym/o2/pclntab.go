package gosym

import (
	"moxieout/encoding/binary"
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
)

type version int32

const (
	verUnknown version = 0
	ver11              = version(1)
	ver12              = version(2)
	ver116             = version(3)
	ver118             = version(4)
	ver120             = version(5)
)

type LineTable struct {
	Data        []byte
	PC          uint64
	Line        int32
	version     version
	binary      binary.ByteOrder
	quantum     uint32
	ptrsize     uint32
	textStart   uint64
	funcnametab []byte
	cutab       []byte
	funcdata    []byte
	functab     []byte
	nfunctab    uint32
	filetab     []byte
	pctab       []byte
	nfiletab    uint32
	funcNames   map[uint32][]byte
	strings     map[uint32][]byte
	fileMap     map[string]uint32
}

var oldQuantum uint64 = 1

func (t *LineTable) parse(targetPC uint64, targetLine int32) (b []byte, pc uint64, line int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).parse called on nil"))
	}

	b, pc, line = t.Data, t.PC, t.Line

	pos := int32(0)
	_ = pos
	for pc <= targetPC && line != targetLine && int32(len(b))-pos > 0 {
		code := b[pos]
		_ = code
		pos++
		switch {
		case code == 0:
			if int32(len(b))-pos < 4 {
				pos = int32(len(b))
				break
			}
			val := func() uint32 {
				__moxie_recv := binary.BigEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint32(moxierun.Reslice(b, int32(pos), int32(pos+4)))
			}()
			pos += 4
			line += int32(val)
		case code <= 64:
			line += int32(code)
		case code <= 128:
			line -= int32(code - 64)
		default:
			pc += oldQuantum * uint64(code-128)
			continue
		}
		pc += oldQuantum
	}
	return []byte(moxierun.Reslice(b, int32(pos), int32(len(b)))), pc, line
}

func (t *LineTable) slice(pc uint64) (out *LineTable) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).slice called on nil"))
	}
	data, pc, line := t.parse(pc, -1)
	_ = data
	_ = pc
	_ = line
	return &LineTable{Data: data, PC: pc, Line: line}
}

func (t *LineTable) PCToLine(pc uint64) (line int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).PCToLine called on nil"))
	}
	if t.isGo12() {
		return t.go12PCToLine(pc)
	}
	_, _, line = t.parse(pc, -1)
	return line
}

func (t *LineTable) LineToPC(line int32, maxpc uint64) (out uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).LineToPC called on nil"))
	}
	if t.isGo12() {
		return 0
	}
	_, pc, line1 := t.parse(maxpc, line)
	_ = pc
	_ = line1
	if line1 != line {
		return 0
	}

	return pc - oldQuantum
}

func NewLineTable(data []byte, text uint64) (out *LineTable) {
	return &LineTable{Data: data, PC: text, Line: 0, funcNames: map[uint32][]byte{}, strings: map[uint32][]byte{}}
}

func (t *LineTable) isGo12() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).isGo12 called on nil"))
	}
	t.parsePclnTab()
	return t.version >= ver12
}

var go12magic uint32 = 0xfffffffb

var go116magic uint32 = 0xfffffffa

var go118magic uint32 = 0xfffffff0

var go120magic uint32 = 0xfffffff1

func (t *LineTable) uintptr(b []byte) (out uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).uintptr called on nil"))
	}
	return t.uintptrAt(b, 0)
}

func (t *LineTable) uintptrAt(b []byte, off int32) (out uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).uintptrAt called on nil"))
	}
	if t.ptrsize == 4 {
		return uint64(t.binary.Uint32At(b, off))
	}
	return t.binary.Uint64At(b, off)
}

func (t *LineTable) pclnOffset(word uint32) (out uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).pclnOffset called on nil"))
	}
	return t.uintptrAt(t.Data, int32(8+word*t.ptrsize))
}

func (t *LineTable) pclnData(word uint32) (out []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).pclnData called on nil"))
	}
	return []byte(moxierun.Reslice(t.Data, int32(t.pclnOffset(word)), int32(len(t.Data))))
}

func (t *LineTable) parsePclnTab() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).parsePclnTab called on nil"))
	}
	if t.version != verUnknown {
		return
	}

	t.version = ver11

	if int32(len(t.Data)) < 16 || t.Data[4] != 0 || t.Data[5] != 0 || (t.Data[6] != 1 && t.Data[6] != 2 && t.Data[6] != 4) || (t.Data[7] != 4 && t.Data[7] != 8) {

		return
	}
	var possibleVersion version
	_ = possibleVersion
	leMagic := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(t.Data)
	}()
	_ = leMagic
	beMagic := func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(t.Data)
	}()
	_ = beMagic
	switch {
	case leMagic == go12magic:
		t.binary, possibleVersion = binary.LittleEndian(), ver12
	case beMagic == go12magic:
		t.binary, possibleVersion = binary.BigEndian(), ver12
	case leMagic == go116magic:
		t.binary, possibleVersion = binary.LittleEndian(), ver116
	case beMagic == go116magic:
		t.binary, possibleVersion = binary.BigEndian(), ver116
	case leMagic == go118magic:
		t.binary, possibleVersion = binary.LittleEndian(), ver118
	case beMagic == go118magic:
		t.binary, possibleVersion = binary.BigEndian(), ver118
	case leMagic == go120magic:
		t.binary, possibleVersion = binary.LittleEndian(), ver120
	case beMagic == go120magic:
		t.binary, possibleVersion = binary.BigEndian(), ver120
	default:
		return
	}
	t.version = possibleVersion

	t.quantum = uint32(t.Data[6])
	t.ptrsize = uint32(t.Data[7])
	switch possibleVersion {
	case ver118, ver120:
		t.nfunctab = uint32(t.pclnOffset(0))
		t.nfiletab = uint32(t.pclnOffset(1))
		t.textStart = t.PC
		t.funcnametab = t.pclnData(3)
		t.cutab = t.pclnData(4)
		t.filetab = t.pclnData(5)
		t.pctab = t.pclnData(6)
		t.funcdata = t.pclnData(7)
		t.functab = t.pclnData(7)
		functabsize := (int32(t.nfunctab)*2 + 1) * t.functabFieldSize()
		t.functab = moxierun.Resize(t.functab, functabsize)
	case ver116:
		t.nfunctab = uint32(t.pclnOffset(0))
		t.nfiletab = uint32(t.pclnOffset(1))
		t.funcnametab = t.pclnData(2)
		t.cutab = t.pclnData(3)
		t.filetab = t.pclnData(4)
		t.pctab = t.pclnData(5)
		t.funcdata = t.pclnData(6)
		t.functab = t.pclnData(6)
		functabsize := (int32(t.nfunctab)*2 + 1) * t.functabFieldSize()
		t.functab = moxierun.Resize(t.functab, functabsize)
	case ver12:
		t.nfunctab = uint32(t.uintptr(moxierun.Reslice(t.Data, int32(8), int32(len(t.Data)))))
		t.funcdata = t.Data
		t.funcnametab = t.Data
		t.functab = moxierun.Reslice(t.Data, int32(8+t.ptrsize), int32(len(t.Data)))
		t.pctab = t.Data
		functabsize := (int32(t.nfunctab)*2 + 1) * t.functabFieldSize()
		fileoff := t.binary.Uint32At(t.functab, functabsize)
		t.functab = moxierun.Resize(t.functab, functabsize)
		t.filetab = moxierun.Reslice(t.Data, int32(fileoff), int32(len(t.Data)))
		t.nfiletab = t.binary.Uint32(t.filetab)
		t.filetab = moxierun.Resize(t.filetab, int32(t.nfiletab*4))
	default:
		moxierun.Fatal(moxierun.Lit("unreachable"))
	}
}

func (t *LineTable) go12Funcs() (out []Func) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).go12Funcs called on nil"))
	}

	ft := t.funcTab()
	_ = ft
	funcs := make([]Func, ft.Count())
	_ = funcs
	syms := make([]Sym, int32(len(funcs)))
	_ = syms

	var f *Func
	_ = f
	var info funcData
	_ = info
	for __moxie_i := range funcs {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		f = &funcs[i]
		f.Entry = ft.pc(i)
		f.End = ft.pc(i + 1)
		info = t.funcData(uint32(i))
		f.LineTable = t
		f.FrameSize = int32(info.deferreturn())
		syms[i] = Sym{Value: f.Entry, Type: 'T', Name: []byte(t.funcName(info.nameOff())), GoType: 0, Func: f, goVersion: t.version}
		f.Sym = &syms[i]
	}
	return funcs
}

func (t *LineTable) findFunc(pc uint64) (out funcData) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).findFunc called on nil"))
	}
	ft := t.funcTab()
	_ = ft
	if pc < ft.pc(0) || pc >= ft.pc(ft.Count()) {
		return funcData{}
	}

	lo := int32(0)
	_ = lo
	hi := int32(t.nfunctab)
	_ = hi
	for lo < hi {
		mid := lo + (hi-lo)/2
		_ = mid
		if ft.pc(mid) > pc {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	idx := lo - 1
	_ = idx
	return t.funcData(uint32(idx))
}

func (t *LineTable) readvarint(p []byte, pos *int32) (out uint32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).readvarint called on nil"))
	}
	var v, shift uint32
	_ = v
	_ = shift
	for shift = 0; ; shift += 7 {
		b := p[*pos]
		_ = b
		*pos++
		v |= (uint32(b) & 0x7F) << shift
		if b&0x80 == 0 {
			break
		}
	}
	return v
}

func (t *LineTable) funcName(off uint32) (name []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).funcName called on nil"))
	}
	if s, ok := t.funcNames[off]; ok {
		return []byte(s)
	}

	i := bytealg.IndexByteFrom(t.funcnametab, int32(off), 0)
	_ = i
	name = moxierun.Reslice(t.funcnametab, int32(off), int32(i))
	t.funcNames[off] = name
	return []byte(name)
}

func (t *LineTable) stringFrom(arr []byte, off uint32) (name []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).stringFrom called on nil"))
	}
	if s, ok := t.strings[off]; ok {
		return []byte(s)
	}

	i := bytealg.IndexByteFrom(arr, int32(off), 0)
	_ = i
	name = moxierun.Reslice(arr, int32(off), int32(i))
	t.strings[off] = name
	return []byte(name)
}

func (t *LineTable) string(off uint32) (out []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).string called on nil"))
	}
	return []byte(t.stringFrom(t.funcdata, off))
}

func (t *LineTable) functabFieldSize() (out int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).functabFieldSize called on nil"))
	}
	if t.version >= ver118 {
		return 4
	}
	return int32(t.ptrsize)
}

func (t *LineTable) funcTab() (out funcTab) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).funcTab called on nil"))
	}
	return funcTab{LineTable: t, sz: t.functabFieldSize()}
}

type funcTab struct {
	*LineTable
	sz int32
}

func (f *funcTab) Count() (out int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcTab).Count called on nil"))
	}
	return int32(f.nfunctab)
}

func (f *funcTab) pc(i int32) (out uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcTab).pc called on nil"))
	}
	u := f.uint32(moxierun.Reslice(f.functab, int32(2*i*f.sz), int32(len(f.functab))))
	_ = u
	if f.version >= ver118 {
		u += f.textStart
	}
	return u
}

func (f *funcTab) funcOff(i int32) (out uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcTab).funcOff called on nil"))
	}
	return f.fieldAt((2*i + 1) * f.sz)
}

func (f *funcTab) uint32(b []byte) (out uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcTab).uint32 called on nil"))
	}
	return f.fieldAt0(b, 0)
}

func (f *funcTab) fieldAt(off int32) (out uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcTab).fieldAt called on nil"))
	}
	return f.fieldAt0(f.functab, off)
}

func (f *funcTab) fieldAt0(b []byte, off int32) (out uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcTab).fieldAt0 called on nil"))
	}
	if f.sz == 4 {
		return uint64(f.binary.Uint32At(b, off))
	}
	return f.binary.Uint64At(b, off)
}

type funcData struct {
	t   *LineTable
	off int32
}

func (t *LineTable) funcData(i uint32) (out funcData) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).funcData called on nil"))
	}
	return funcData{t: t, off: int32(func() uint64 {
		__moxie_recv := t.funcTab()
		_ = __moxie_recv
		return __moxie_recv.funcOff(int32(i))
	}())}
}

func (f *funcData) IsZero() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).IsZero called on nil"))
	}
	return f.t == nil
}

func (f *funcData) entryPC() (out uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).entryPC called on nil"))
	}

	if f.t.version >= ver118 {

		return uint64(f.t.binary.Uint32At(f.t.funcdata, f.off)) + f.t.textStart
	}
	return f.t.uintptrAt(f.t.funcdata, f.off)
}

func (f *funcData) nameOff() (out uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).nameOff called on nil"))
	}
	return f.field(1)
}

func (f *funcData) deferreturn() (out uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).deferreturn called on nil"))
	}
	return f.field(3)
}

func (f *funcData) pcfile() (out uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).pcfile called on nil"))
	}
	return f.field(5)
}

func (f *funcData) pcln() (out uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).pcln called on nil"))
	}
	return f.field(6)
}

func (f *funcData) cuOffset() (out uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).cuOffset called on nil"))
	}
	return f.field(8)
}

func (f *funcData) field(n uint32) (out uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*funcData).field called on nil"))
	}
	if n == 0 || n > 9 {
		moxierun.Fatal(moxierun.Lit("bad funcdata field"))
	}

	sz0 := f.t.ptrsize
	_ = sz0
	if f.t.version >= ver118 {
		sz0 = 4
	}
	off := int32(sz0) + int32(n-1)*4
	_ = off
	return f.t.binary.Uint32At(f.t.funcdata, f.off+off)
}

func (t *LineTable) step(p []byte, pos *int32, pc *uint64, val *int32, first bool) (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).step called on nil"))
	}
	uvdelta := t.readvarint(p, pos)
	_ = uvdelta
	if uvdelta == 0 && !first {
		return false
	}
	if uvdelta&1 != 0 {
		uvdelta = ^(uvdelta >> 1)
	} else {
		uvdelta >>= 1
	}
	vdelta := int32(uvdelta)
	_ = vdelta
	pcdelta := t.readvarint(p, pos) * t.quantum
	_ = pcdelta
	*pc += uint64(pcdelta)
	*val += vdelta
	return true
}

func (t *LineTable) pcvalue(off uint32, entry uint64, targetpc uint64) (out int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).pcvalue called on nil"))
	}
	pos := int32(off)
	_ = pos
	val := int32(-1)
	_ = val
	pc := entry
	_ = pc
	for t.step(t.pctab, &pos, &pc, &val, pc == entry) {
		if targetpc < pc {
			return val
		}
	}
	return -1
}

func (t *LineTable) findFileLine(entry uint64, filetab uint32, linetab uint32, filenum int32, line int32, cutab []byte) (out uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).findFileLine called on nil"))
	}
	if filetab == 0 || linetab == 0 {
		return 0
	}
	fpos := int32(filetab)
	_ = fpos
	lpos := int32(linetab)
	_ = lpos
	fileVal := int32(-1)
	_ = fileVal
	filePC := entry
	_ = filePC
	lineVal := int32(-1)
	_ = lineVal
	linePC := entry
	_ = linePC
	fileStartPC := filePC
	_ = fileStartPC
	for t.step(t.pctab, &fpos, &filePC, &fileVal, filePC == entry) {
		fileIndex := fileVal
		_ = fileIndex
		if t.version == ver116 || t.version == ver118 || t.version == ver120 {
			fileIndex = int32(t.binary.Uint32(moxierun.Reslice(cutab, int32(fileVal*4), int32(len(cutab)))))
		}
		if fileIndex == filenum && fileStartPC < filePC {

			lineStartPC := linePC
			_ = lineStartPC
			for linePC < filePC && t.step(t.pctab, &lpos, &linePC, &lineVal, linePC == entry) {

				if lineVal == line {
					if fileStartPC <= lineStartPC {
						return lineStartPC
					}
					if fileStartPC < linePC {
						return fileStartPC
					}
				}
				lineStartPC = linePC
			}
		}
		fileStartPC = filePC
	}
	return 0
}

func (t *LineTable) go12PCToLine(pc uint64) (line int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).go12PCToLine called on nil"))
	}
	f := t.findFunc(pc)
	_ = f
	if f.IsZero() {
		return -1
	}
	entry := f.entryPC()
	_ = entry
	linetab := f.pcln()
	_ = linetab
	return int32(t.pcvalue(linetab, entry, pc))
}

func (t *LineTable) go12PCToFile(pc uint64) (file []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).go12PCToFile called on nil"))
	}
	f := t.findFunc(pc)
	_ = f
	if f.IsZero() {
		return moxierun.Lit("")
	}
	entry := f.entryPC()
	_ = entry
	filetab := f.pcfile()
	_ = filetab
	fno := t.pcvalue(filetab, entry, pc)
	_ = fno
	if t.version == ver12 {
		if fno <= 0 {
			return moxierun.Lit("")
		}
		return []byte(t.string(t.binary.Uint32At(t.filetab, 4*fno)))
	}

	if fno < 0 {

		return moxierun.Lit("")
	}
	cuoff := f.cuOffset()
	_ = cuoff
	if fnoff := t.binary.Uint32At(t.cutab, int32(cuoff+uint32(fno))*4); fnoff != ^uint32(0) {
		return []byte(t.stringFrom(t.filetab, fnoff))
	}
	return moxierun.Lit("")
}

func (t *LineTable) go12LineToPC(file []byte, line int32) (pc uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).go12LineToPC called on nil"))
	}
	t.initFileMap()
	filenum, ok := t.fileMap[string(file)]
	_ = filenum
	_ = ok
	if !ok {
		return 0
	}

	var cutab []byte
	_ = cutab

	var f funcData
	_ = f
	var entry uint64
	_ = entry
	var filetab, linetab uint32
	_ = filetab
	_ = linetab
	var found uint64
	_ = found
	for i := uint32(0); i < t.nfunctab; i++ {
		f = t.funcData(i)
		entry = f.entryPC()
		filetab = f.pcfile()
		linetab = f.pcln()
		if t.version == ver116 || t.version == ver118 || t.version == ver120 {
			if f.cuOffset() == ^uint32(0) {

				continue
			}
			cutab = moxierun.Reslice(t.cutab, int32(f.cuOffset()*4), int32(len(t.cutab)))
		}
		found = t.findFileLine(entry, filetab, linetab, int32(filenum), int32(line), cutab)
		if found != 0 {
			return found
		}
	}
	return 0
}

func (t *LineTable) initFileMap() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).initFileMap called on nil"))
	}
	if t.fileMap != nil {
		return
	}
	m := map[string]uint32{}
	_ = m

	var s []byte
	_ = s
	if t.version == ver12 {
		for i := uint32(1); i < t.nfiletab; i++ {
			s = []byte(t.string(t.binary.Uint32At(t.filetab, int32(4*i))))
			m[string(s)] = i
		}
	} else {
		var pos uint32
		_ = pos
		for i := uint32(0); i < t.nfiletab; i++ {
			s = []byte(t.stringFrom(t.filetab, pos))
			m[string(s)] = pos
			pos += uint32(int32(len(s)) + 1)
		}
	}
	t.fileMap = m
}

func (t *LineTable) go12MapFiles(m map[string]*Obj, obj *Obj) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gosym.(*LineTable).go12MapFiles called on nil"))
	}
	t.initFileMap()
	for _, file := range moxierun.SortedKeys(t.fileMap) {
		_ = file
		m[string(file)] = obj
	}
}

//mxtogo:generated stringer
func (v LineTable) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v funcTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v funcData) String() string {
	return string(moxierun.Render(v))
}
