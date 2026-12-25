package dwarf

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/path"
)

type LineReader struct {
	buf                  buf
	section              []byte
	str                  []byte
	lineStr              []byte
	version              uint16
	addrsize             int32
	segmentSelectorSize  int32
	minInstructionLength int32
	maxOpsPerInstruction int32
	defaultIsStmt        bool
	lineBase             int32
	lineRange            int32
	opcodeBase           int32
	opcodeLengths        []int32
	directories          [][]byte
	fileEntries          []*LineFile
	programOffset        Offset
	endOffset            Offset
	initialFileEntries   int32
	state                LineEntry
	fileIndex            int32
}

type LineEntry struct {
	Address       uint64
	OpIndex       int32
	File          *LineFile
	Line          int32
	Column        int32
	IsStmt        bool
	BasicBlock    bool
	PrologueEnd   bool
	EpilogueBegin bool
	ISA           int32
	Discriminator int32
	EndSequence   bool
}

type LineFile struct {
	Name   []byte
	Mtime  uint64
	Length int32
}

func (d *Data) LineReader(cu *Entry) (_r0 *LineReader, _r1 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).LineReader called on nil"))
	}
	if moxierun.BytesEqual(d.line, nil) {

		return nil, nil
	}

	off, ok := cu.Val(AttrStmtList).(*valInt64)
	_ = off
	_ = ok
	if !ok {

		return nil, nil
	}
	if int64(*off) < 0 || int64(*off) > int64(int32(len(d.line))) {
		return nil, errors.New(moxierun.Lit("AttrStmtList value out of range"))
	}

	var compDir []byte
	_ = compDir
	if okv, okok := valString(cu.Val(AttrCompDir)); okok {
		compDir = okv
	}

	u := &d.unit[d.offsetToUnit(cu.Offset)]
	_ = u
	lbuf := makeBuf(d, u, moxierun.Lit("line"), Offset(*off), moxierun.Reslice(d.line, int32(int32(*off)), int32(len(d.line))))
	_ = lbuf

	r := LineReader{buf: lbuf, section: d.line, str: d.str, lineStr: d.lineStr}
	_ = r

	if err := r.readHeader([]byte(compDir)); err != nil {
		return nil, err
	}

	r.Reset()
	return &r, nil
}

func (r *LineReader) readHeader(compDir []byte) (_r0 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).readHeader called on nil"))
	}
	b := &r.buf
	_ = b

	hdrOffset := b.off
	_ = hdrOffset
	unitLength, dwarf64 := b.unitLength()
	_ = unitLength
	_ = dwarf64
	r.endOffset = b.off + unitLength
	if r.endOffset > b.off+Offset(int32(len(b.data))) {
		return &DecodeError{moxierun.Lit("line"), hdrOffset, fmt.Sprintf(moxierun.Lit("line table end %d exceeds section size %d"), r.endOffset, b.off+Offset(int32(len(b.data))))}
	}
	r.version = b.uint16()
	if b.err == nil && (r.version < 2 || r.version > 5) {

		return &DecodeError{moxierun.Lit("line"), hdrOffset, fmt.Sprintf(moxierun.Lit("unknown line table version %d"), r.version)}
	}
	if r.version >= 5 {
		r.addrsize = int32(b.uint8())
		r.segmentSelectorSize = int32(b.uint8())
	} else {
		r.addrsize = b.format.addrsize()
		r.segmentSelectorSize = 0
	}
	var headerLength Offset
	_ = headerLength
	if dwarf64 {
		headerLength = Offset(b.uint64())
	} else {
		headerLength = Offset(b.uint32())
	}
	programOffset := b.off + headerLength
	_ = programOffset
	if programOffset > r.endOffset {
		return &DecodeError{moxierun.Lit("line"), hdrOffset, fmt.Sprintf(moxierun.Lit("malformed line table: program offset %d exceeds end offset %d"), programOffset, r.endOffset)}
	}
	r.programOffset = programOffset
	r.minInstructionLength = int32(b.uint8())
	if r.version >= 4 {

		r.maxOpsPerInstruction = int32(b.uint8())
	} else {
		r.maxOpsPerInstruction = 1
	}
	r.defaultIsStmt = b.uint8() != 0
	r.lineBase = int32(int8(b.uint8()))
	r.lineRange = int32(b.uint8())

	if b.err != nil {
		return b.err
	}
	if r.maxOpsPerInstruction == 0 {
		return &DecodeError{moxierun.Lit("line"), hdrOffset, moxierun.Lit("invalid maximum operations per instruction: 0")}
	}
	if r.lineRange == 0 {
		return &DecodeError{moxierun.Lit("line"), hdrOffset, moxierun.Lit("invalid line range: 0")}
	}

	r.opcodeBase = int32(b.uint8())
	r.opcodeLengths = make([]int32, r.opcodeBase)
	for i := int32(1); i < r.opcodeBase; i++ {
		r.opcodeLengths[i] = int32(b.uint8())
	}

	if b.err != nil {
		return b.err
	}
	kol := _knownOpcodeLengths()
	_ = kol
	for __moxie_i, length := range r.opcodeLengths {
		_ = __moxie_i
		_ = length
		var i int32 = int32(__moxie_i)
		_ = i
		if known, ok := kol[i]; ok && known != length {
			return &DecodeError{moxierun.Lit("line"), hdrOffset, fmt.Sprintf(moxierun.Lit("opcode %d expected to have length %d, but has length %d"), i, known, length)}
		}
	}

	var directory []byte
	_ = directory
	var dir []byte
	_ = dir
	var rerr error
	_ = rerr
	var name []byte
	_ = name
	var mtime uint64
	_ = mtime
	var size uint64
	_ = size
	if r.version < 5 {

		r.directories = [][]byte{[]byte(compDir)}
		for {
			directory = b.string()
			if b.err != nil {
				return b.err
			}
			if int32(len(directory)) == 0 {
				break
			}
			if !pathIsAbs(directory) {

				directory = []byte(pathJoin([]byte(compDir), directory))
			}
			r.directories = moxierun.Push(r.directories, directory)
		}

		r.fileEntries = make([]*LineFile, 1)
		for {
			if done, err := r.readFileEntry(); err != nil {
				return err
			} else if done {
				break
			}
		}
	} else {
		dirFormat := r.readLNCTFormat()
		_ = dirFormat
		c := b.uintVar()
		_ = c
		r.directories = make([][]byte, c)
		for __moxie_i := range r.directories {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			dir, _, _, rerr = r.readLNCT(dirFormat, dwarf64)
			if rerr != nil {
				return rerr
			}
			r.directories[i] = []byte(dir)
		}
		fileFormat := r.readLNCTFormat()
		_ = fileFormat
		c = b.uintVar()
		r.fileEntries = make([]*LineFile, c)
		for __moxie_i := range r.fileEntries {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			name, mtime, size, rerr = r.readLNCT(fileFormat, dwarf64)
			if rerr != nil {
				return rerr
			}
			r.fileEntries[i] = &LineFile{[]byte(name), mtime, int32(size)}
		}
	}
	r.initialFileEntries = int32(len(r.fileEntries))
	return b.err
}

type lnctForm struct {
	lnct int32
	form format
}

func (r *LineReader) readLNCTFormat() (_r0 []lnctForm) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).readLNCTFormat called on nil"))
	}
	c := r.buf.uint8()
	_ = c
	ret := make([]lnctForm, c)
	_ = ret
	for __moxie_i := range ret {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		ret[i].lnct = int32(r.buf.uintVar())
		ret[i].form = format(r.buf.uintVar())
	}
	return ret
}

func (r *LineReader) readLNCT(s []lnctForm, dwarf64 bool) (fpath []byte, mtime uint64, size uint64, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).readLNCT called on nil"))
	}
	var dir []byte
	_ = dir
	for _, lf := range s {
		_ = lf
		var str []byte
		_ = str
		var val uint64
		_ = val
		switch lf.form {
		case formString:
			str = r.buf.string()
		case formStrp, formLineStrp:
			var off uint64
			if dwarf64 {
				off = r.buf.uint64()
			} else {
				off = r.buf.uintVar()
			}
			if uint64(int32(off)) != off {
				return moxierun.Lit(""), 0, 0, &DecodeError{moxierun.Lit("line"), r.buf.off, moxierun.Lit("strp/line_strp offset out of range")}
			}
			var b1 buf
			if lf.form == formStrp {
				b1 = makeBuf(r.buf.dwarf, r.buf.format, moxierun.Lit("str"), 0, r.str)
			} else {
				b1 = makeBuf(r.buf.dwarf, r.buf.format, moxierun.Lit("line_str"), 0, r.lineStr)
			}
			b1.skip(int32(off))
			str = b1.string()
			if b1.err != nil {
				return moxierun.Lit(""), 0, 0, &DecodeError{moxierun.Lit("line"), r.buf.off, []byte(b1.err.Error())}
			}
		case formStrpSup:

			if dwarf64 {
				r.buf.uint64()
			} else {
				r.buf.uintVar()
			}
		case formStrx:

			r.buf.uintVar()
		case formStrx1:
			r.buf.uint8()
		case formStrx2:
			r.buf.uint16()
		case formStrx3:
			r.buf.uint24()
		case formStrx4:
			r.buf.uintVar()
		case formData1:
			val = uint64(r.buf.uint8())
		case formData2:
			val = uint64(r.buf.uint16())
		case formData4:
			val = r.buf.uintVar()
		case formData8:
			val = r.buf.uint64()
		case formData16:
			r.buf.bytes(16)
		case formDwarfBlock:
			r.buf.bytes(int32(r.buf.uint32()))
		case formUdata:
			val = r.buf.uintVar()
		}
		switch lf.lnct {
		case lnctPath:
			fpath = []byte(str)
		case lnctDirectoryIndex:
			if val >= uint64(int32(len(r.directories))) {
				return moxierun.Lit(""), 0, 0, &DecodeError{moxierun.Lit("line"), r.buf.off, moxierun.Lit("directory index out of range")}
			}
			dir = r.directories[val]
		case lnctTimestamp:
			mtime = val
		case lnctSize:
			size = val
		case lnctMD5:
		}

	}
	if int32(len(dir)) != 0 && int32(len(fpath)) != 0 {
		fpath = []byte(pathJoin([]byte(dir), []byte(fpath)))
	}
	return []byte(fpath), mtime, size, nil
}

func (r *LineReader) readFileEntry() (_r0 bool, _r1 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).readFileEntry called on nil"))
	}
	name := r.buf.string()
	_ = name
	if r.buf.err != nil {
		return false, r.buf.err
	}
	if int32(len(name)) == 0 {
		return true, nil
	}
	off := r.buf.off
	_ = off
	dirIndex := int32(r.buf.uint32())
	_ = dirIndex
	if !pathIsAbs(name) {
		if dirIndex >= int32(len(r.directories)) {
			return false, &DecodeError{moxierun.Lit("line"), off, moxierun.Lit("directory index too large")}
		}
		name = []byte(pathJoin(r.directories[dirIndex], name))
	}
	mtime := uint64(r.buf.uint32())
	_ = mtime
	length := int32(r.buf.uint32())
	_ = length

	if int32(len(r.fileEntries)) < int32(cap(r.fileEntries)) {
		fe := moxierun.Reslice(r.fileEntries, int32(0), int32(int32(len(r.fileEntries))+1))
		_ = fe
		if fe[int32(len(fe))-1] != nil {

			r.fileEntries = fe
			return false, nil
		}
	}
	r.fileEntries = moxierun.Push(r.fileEntries, &LineFile{name, mtime, length})
	return false, nil
}

func (r *LineReader) updateFile() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).updateFile called on nil"))
	}
	if r.fileIndex < int32(len(r.fileEntries)) {
		r.state.File = r.fileEntries[r.fileIndex]
	} else {
		r.state.File = nil
	}
}

func (r *LineReader) Next(entry *LineEntry) (_r0 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).Next called on nil"))
	}
	if r.buf.err != nil {
		return r.buf.err
	}

	for {
		if int32(len(r.buf.data)) == 0 {
			return io.EOF
		}
		emit := r.step(entry)
		_ = emit
		if r.buf.err != nil {
			return r.buf.err
		}
		if emit {
			return nil
		}
	}
	panic("moxie: unreachable")
}

func _knownOpcodeLengths() (_r0 map[int32]int32) {
	return map[int32]int32{1: 0, 2: 1, 3: 1, 4: 1, 6: 0, 7: 0, 8: 0, 10: 0, 11: 0, 12: 1}

}

func (r *LineReader) step(entry *LineEntry) (_r0 bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).step called on nil"))
	}
	opcode := int32(r.buf.uint8())
	_ = opcode
	if opcode >= r.opcodeBase {

		adjustedOpcode := opcode - r.opcodeBase
		_ = adjustedOpcode
		r.advancePC(adjustedOpcode / r.lineRange)
		lineDelta := r.lineBase + adjustedOpcode%r.lineRange
		_ = lineDelta
		r.state.Line += lineDelta
		goto emit
	}
	switch opcode {
	case 0:

		length := Offset(r.buf.uint32())
		startOff := r.buf.off
		extOp := int32(r.buf.uint8())
		switch extOp {
		case lneEndSequence:
			r.state.EndSequence = true
			*entry = r.state
			r.resetState()
		case lneSetAddress:
			switch r.addrsize {
			case 1:
				r.state.Address = uint64(r.buf.uint8())
			case 2:
				r.state.Address = uint64(r.buf.uint16())
			case 4:
				r.state.Address = uint64(r.buf.uint32())
			case 8:
				r.state.Address = r.buf.uint64()
			default:
				r.buf.error(moxierun.Lit("unknown address size"))
			}
		case lneDefineFile:
			if done, err := r.readFileEntry(); err != nil {
				r.buf.err = err
				return false
			} else if done {
				r.buf.err = &DecodeError{moxierun.Lit("line"), startOff, moxierun.Lit("malformed DW_LNE_define_file operation")}
				return false
			}
			r.updateFile()
		case lneSetDiscriminator:

			r.state.Discriminator = int32(r.buf.uint32())
		}
		r.buf.skip(int32(startOff + length - r.buf.off))
		if extOp == lneEndSequence {
			return true
		}

	case lnsCopy:
		goto emit
	case lnsAdvancePC:
		r.advancePC(int32(r.buf.uint32()))
	case lnsAdvanceLine:
		r.state.Line += int32(r.buf.int32())
	case lnsSetFile:
		r.fileIndex = int32(r.buf.uint32())
		r.updateFile()
	case lnsSetColumn:
		r.state.Column = int32(r.buf.uint32())
	case lnsNegateStmt:
		r.state.IsStmt = !r.state.IsStmt
	case lnsSetBasicBlock:
		r.state.BasicBlock = true
	case lnsConstAddPC:
		r.advancePC((255 - r.opcodeBase) / r.lineRange)
	case lnsFixedAdvancePC:
		r.state.Address += uint64(r.buf.uint16())

	case lnsSetPrologueEnd:
		r.state.PrologueEnd = true
	case lnsSetEpilogueBegin:
		r.state.EpilogueBegin = true
	case lnsSetISA:
		r.state.ISA = int32(r.buf.uint32())
	default:

		for i := int32(0); i < r.opcodeLengths[opcode]; i++ {
			r.buf.uintVar()
		}
	}
	return false
emit:
	*entry = r.state
	r.state.BasicBlock = false
	r.state.PrologueEnd = false
	r.state.EpilogueBegin = false
	r.state.Discriminator = 0
	return true
}

func (r *LineReader) advancePC(opAdvance int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).advancePC called on nil"))
	}
	opIndex := r.state.OpIndex + opAdvance
	_ = opIndex
	r.state.Address += uint64(r.minInstructionLength * (opIndex / r.maxOpsPerInstruction))
	r.state.OpIndex = opIndex % r.maxOpsPerInstruction
}

type LineReaderPos struct {
	off            Offset
	numFileEntries int32
	state          LineEntry
	fileIndex      int32
}

func (r *LineReader) Tell() (_r0 LineReaderPos) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).Tell called on nil"))
	}
	return LineReaderPos{r.buf.off, int32(len(r.fileEntries)), r.state, r.fileIndex}
}

func (r *LineReader) Seek(pos LineReaderPos) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).Seek called on nil"))
	}
	r.buf.off = pos.off
	r.buf.data = moxierun.Reslice(r.section, int32(r.buf.off), int32(r.endOffset))
	r.fileEntries = moxierun.Resize(r.fileEntries, pos.numFileEntries)
	r.state = pos.state
	r.fileIndex = pos.fileIndex
}

func (r *LineReader) Reset() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).Reset called on nil"))
	}

	r.buf.off = r.programOffset
	r.buf.data = moxierun.Reslice(r.section, int32(r.buf.off), int32(r.endOffset))

	r.fileEntries = moxierun.Resize(r.fileEntries, r.initialFileEntries)

	r.resetState()
}

func (r *LineReader) resetState() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).resetState called on nil"))
	}

	r.state = LineEntry{Address: 0, OpIndex: 0, File: nil, Line: 1, Column: 0, IsStmt: r.defaultIsStmt, BasicBlock: false, PrologueEnd: false, EpilogueBegin: false, ISA: 0, Discriminator: 0}
	r.fileIndex = 1
	r.updateFile()
}

func (r *LineReader) Files() (_r0 []*LineFile) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).Files called on nil"))
	}
	return r.fileEntries
}

var ErrUnknownPC error

func (r *LineReader) SeekPC(pc uint64, entry *LineEntry) (_r0 error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*LineReader).SeekPC called on nil"))
	}
	if err := r.Next(entry); err != nil {
		return err
	}
	if entry.Address > pc {

		r.Reset()
		if err := r.Next(entry); err != nil {
			return err
		}
		if entry.Address > pc {

			r.Reset()
			return ErrUnknownPC
		}
	}

	for {
		var next LineEntry
		_ = next
		pos := r.Tell()
		_ = pos
		if err := r.Next(&next); err != nil {
			if err == io.EOF {
				return ErrUnknownPC
			}
			return err
		}
		if next.Address > pc {
			if entry.EndSequence {

				return ErrUnknownPC
			}

			r.Seek(pos)
			return nil
		}
		*entry = next
	}
	panic("moxie: unreachable")
}

func pathIsAbs(p []byte) (_r0 bool) {
	_, p = splitDrive([]byte(p))
	return int32(len(p)) > 0 && (p[0] == '/' || p[0] == '\\')
}

func pathJoin(dirname []byte, filename []byte) (_r0 []byte) {
	if int32(len(dirname)) == 0 {
		return []byte(filename)
	}

	drive, dirname := splitDrive([]byte(dirname))
	_ = drive
	_ = dirname
	if int32(len(drive)) == 0 {

		return []byte(path.Join(dirname, filename))
	}

	drive2, filename := splitDrive([]byte(filename))
	_ = drive2
	_ = filename
	if int32(len(drive2)) != 0 {
		if !bytes.EqualFold([]byte(drive), []byte(drive2)) {

			return []byte(moxierun.Concat([]byte(drive2), []byte(filename)))
		}

	}
	if !(bytes.HasSuffix([]byte(dirname), moxierun.Lit("/")) || bytes.HasSuffix([]byte(dirname), moxierun.Lit(`\`))) && int32(len(dirname)) != 0 {
		sep := moxierun.Lit(`\`)
		_ = sep
		if bytes.HasPrefix([]byte(dirname), moxierun.Lit("/")) {
			sep = moxierun.Lit(`/`)
		}
		dirname = moxierun.Concat([]byte(dirname), []byte(sep))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(drive), []byte(dirname), []byte(filename)}))
}

func splitDrive(p []byte) (drive []byte, rest []byte) {
	if int32(len(p)) >= 2 && p[1] == ':' {
		if c := p[0]; 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' {
			return []byte(p[:2]), []byte(p[2:])
		}
	}
	if int32(len(p)) > 3 && (p[0] == '\\' || p[0] == '/') && (p[1] == '\\' || p[1] == '/') {

		npath := bytes.ReplaceAll([]byte(p), moxierun.Lit("/"), moxierun.Lit(`\`))
		_ = npath

		slash1 := bytes.IndexByte(moxierun.Reslice(npath, int32(2), int32(len(npath))), '\\') + 2
		_ = slash1
		if slash1 > 2 {

			slash2 := bytes.IndexByte(moxierun.Reslice(npath, int32(slash1+1), int32(len(npath))), '\\') + slash1 + 1
			_ = slash2
			if slash2 > slash1 {
				return []byte(p[:slash2]), []byte(p[slash2:])
			}
		}
	}
	return moxierun.Lit(""), []byte(p)
}

//mxtogo:generated stringer
func (v LineReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LineEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LineFile) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v lnctForm) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LineReaderPos) String() string {
	return string(moxierun.Render(v))
}
