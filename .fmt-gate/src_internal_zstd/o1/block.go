package zstd

import (
	"moxieout/io"
	"moxieout/moxierun"
)

var debug = false

func (r *Reader) compressedBlock(blockSize int32) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).compressedBlock called on nil"))
	}
	if int32(len(r.compressedBuf)) >= blockSize {
		r.compressedBuf = moxierun.Resize(r.compressedBuf, blockSize)
	} else {

		need := blockSize - int32(len(r.compressedBuf))
		_ = need
		r.compressedBuf = moxierun.Push(r.compressedBuf, make([]byte, need)...)
	}
	if _, ioerr := io.ReadFull(r.r, r.compressedBuf); ioerr != nil {
		return r.wrapNonEOFError(0, ioerr)
	}
	data := r.compressedBuf
	_ = data
	var off int32 = 0
	_ = off
	r.buffer = moxierun.Resize(r.buffer, 0)

	r.literals = moxierun.Resize(r.literals, 0)
	litoff, litbuf, err := r.readLiterals(data, off, r.literals)
	_ = litoff
	_ = litbuf
	_ = err
	if err != nil {
		return err
	}
	r.literals = litbuf
	off = litoff
	seqCount, off, err := r.initSeqs(data, off)
	_ = seqCount
	_ = off
	_ = err
	if err != nil {
		return err
	}
	if seqCount == 0 {

		if off < int32(len(data)) {
			return r.makeError(off, moxierun.Lit("extraneous data after no sequences"))
		}
		r.buffer = moxierun.Push(r.buffer, litbuf...)
		return nil
	}
	return r.execSeqs(data, off, litbuf, seqCount)
}

type seqCode int32

const (
	seqLiteral seqCode = 0
	seqOffset          = seqCode(1)
	seqMatch           = seqCode(2)
)

type seqCodeInfoData struct {
	predefTable     []fseBaselineEntry
	predefTableBits int32
	maxSym          int32
	maxBits         int32
}

func _seqCodeInfo() (out []seqCodeInfoData) {
	plt := _predefinedLiteralTable()
	_ = plt
	pot := _predefinedOffsetTable()
	_ = pot
	pmt := _predefinedMatchTable()
	_ = pmt
	return []seqCodeInfoData{0: {predefTable: plt, predefTableBits: 6, maxSym: 35, maxBits: 9}, seqCode(1): {predefTable: pot, predefTableBits: 5, maxSym: 31, maxBits: 8}, seqCode(2): {predefTable: pmt, predefTableBits: 6, maxSym: 52, maxBits: 9}}
}

func (r *Reader) initSeqs(data []byte, off int32) (count int32, noff int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).initSeqs called on nil"))
	}
	if off >= int32(len(data)) {
		return 0, 0, r.makeEOFError(off)
	}
	seqHdr := data[off]
	_ = seqHdr
	off++
	if seqHdr == 0 {
		return 0, off, nil
	}
	var seqCount int32
	_ = seqCount
	if seqHdr < 128 {
		seqCount = int32(seqHdr)
	} else if seqHdr < 255 {
		if off >= int32(len(data)) {
			return 0, 0, r.makeEOFError(off)
		}
		seqCount = ((int32(seqHdr) - 128) << 8) + int32(data[off])
		off++
	} else {
		if off+1 >= int32(len(data)) {
			return 0, 0, r.makeEOFError(off)
		}
		seqCount = int32(data[off]) + (int32(data[off+1]) << 8) + 0x7f00
		off += 2
	}

	if off >= int32(len(data)) {
		return 0, 0, r.makeEOFError(off)
	}
	symMode := data[off]
	_ = symMode
	if symMode&3 != 0 {
		return 0, 0, r.makeError(off, moxierun.Lit("invalid symbol compression mode"))
	}
	off++

	var err error
	_ = err
	off, err = r.setSeqTable(data, off, seqLiteral, (symMode>>6)&3)
	if err != nil {
		return 0, 0, err
	}
	off, err = r.setSeqTable(data, off, seqOffset, (symMode>>4)&3)
	if err != nil {
		return 0, 0, err
	}
	off, err = r.setSeqTable(data, off, seqMatch, (symMode>>2)&3)
	if err != nil {
		return 0, 0, err
	}
	return seqCount, off, nil
}

func (r *Reader) setSeqTable(data []byte, off int32, kind seqCode, mode byte) (noff int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).setSeqTable called on nil"))
	}
	sci := _seqCodeInfo()
	_ = sci
	info := &sci[kind]
	_ = info
	switch mode {
	case 0:

		r.seqTables[kind] = info.predefTable
		r.seqTableBits[kind] = uint8(info.predefTableBits)
		return off, nil
	case 1:

		if off >= int32(len(data)) {
			return 0, r.makeEOFError(off)
		}
		rle := data[off]
		off++

		entry := []fseEntry{{sym: rle, bits: 0, base: 0}}
		if int32(cap(r.seqTableBuffers[kind])) == 0 {
			r.seqTableBuffers[kind] = make([]fseBaselineEntry, 1<<info.maxBits)
		}
		r.seqTableBuffers[kind] = moxierun.Resize(r.seqTableBuffers[kind], 1)
		if berr := r.toBaseline(kind, off, entry, r.seqTableBuffers[kind]); berr != nil {
			return 0, berr
		}
		r.seqTables[kind] = r.seqTableBuffers[kind]
		r.seqTableBits[kind] = 0
		return off, nil
	case 2:

		if int32(cap(r.fseScratch)) < 1<<info.maxBits {
			r.fseScratch = make([]fseEntry, 1<<info.maxBits)
		}
		r.fseScratch = moxierun.Resize(r.fseScratch, 1<<info.maxBits)
		tableBits, roff, err := r.readFSE(data, off, info.maxSym, info.maxBits, r.fseScratch)
		if err != nil {
			return 0, err
		}
		r.fseScratch = moxierun.Resize(r.fseScratch, 1<<tableBits)
		if int32(cap(r.seqTableBuffers[kind])) == 0 {
			r.seqTableBuffers[kind] = make([]fseBaselineEntry, 1<<info.maxBits)
		}
		r.seqTableBuffers[kind] = moxierun.Resize(r.seqTableBuffers[kind], 1<<tableBits)
		if ferr := r.toBaseline(kind, roff, r.fseScratch, r.seqTableBuffers[kind]); ferr != nil {
			return 0, ferr
		}
		r.seqTables[kind] = r.seqTableBuffers[kind]
		r.seqTableBits[kind] = uint8(tableBits)
		return roff, nil
	case 3:

		if int32(len(r.seqTables[kind])) == 0 {
			return 0, r.makeError(off, moxierun.Lit("missing repeat sequence FSE table"))
		}
		return off, nil
	}
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (r *Reader) toBaseline(kind seqCode, off int32, fseTable []fseEntry, baselineTable []fseBaselineEntry) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).toBaseline called on nil"))
	}
	switch kind {
	case seqLiteral:
		return r.makeLiteralBaselineFSE(off, fseTable, baselineTable)
	case seqOffset:
		return r.makeOffsetBaselineFSE(off, fseTable, baselineTable)
	case seqMatch:
		return r.makeMatchBaselineFSE(off, fseTable, baselineTable)
	}
	return r.makeError(off, moxierun.Lit("unknown sequence code kind"))
}

func (r *Reader) execSeqs(data []byte, off int32, litbuf []byte, seqCount int32) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).execSeqs called on nil"))
	}

	rbr, err := r.makeReverseBitReader(data, int32(len(data))-1, off)
	_ = rbr
	_ = err
	if err != nil {
		return err
	}
	literalState, err := rbr.val(r.seqTableBits[seqLiteral])
	_ = literalState
	_ = err
	if err != nil {
		return err
	}
	offsetState, err := rbr.val(r.seqTableBits[seqOffset])
	_ = offsetState
	_ = err
	if err != nil {
		return err
	}
	matchState, err := rbr.val(r.seqTableBits[seqMatch])
	_ = matchState
	_ = err
	if err != nil {
		return err
	}
	var seq int32 = 0
	_ = seq

	var ptoffset *fseBaselineEntry
	_ = ptoffset
	var ptmatch *fseBaselineEntry
	_ = ptmatch
	var ptliteral *fseBaselineEntry
	_ = ptliteral
	var add uint32
	_ = add
	var verr error
	_ = verr
	var cerr error
	_ = cerr
	var offset uint32
	_ = offset
	var match uint32
	_ = match
	var literal uint32
	_ = literal
	for seq < seqCount {
		if int32(len(r.buffer))+int32(len(litbuf)) > 128<<10 {
			return rbr.makeError(moxierun.Lit("uncompressed size too big"))
		}
		ptoffset = &r.seqTables[seqOffset][offsetState]
		ptmatch = &r.seqTables[seqMatch][matchState]
		ptliteral = &r.seqTables[seqLiteral][literalState]
		add, verr = rbr.val(ptoffset.basebits)
		if verr != nil {
			return verr
		}
		offset = ptoffset.baseline + add
		add, verr = rbr.val(ptmatch.basebits)
		if verr != nil {
			return verr
		}
		match = ptmatch.baseline + add
		add, verr = rbr.val(ptliteral.basebits)
		if verr != nil {
			return verr
		}
		literal = ptliteral.baseline + add

		if ptoffset.basebits > 1 {
			r.repeatedOffset3 = r.repeatedOffset2
			r.repeatedOffset2 = r.repeatedOffset1
			r.repeatedOffset1 = offset
		} else {
			if literal == 0 {
				offset++
			}
			switch offset {
			case 1:
				offset = r.repeatedOffset1
			case 2:
				offset = r.repeatedOffset2
				r.repeatedOffset2 = r.repeatedOffset1
				r.repeatedOffset1 = offset
			case 3:
				offset = r.repeatedOffset3
				r.repeatedOffset3 = r.repeatedOffset2
				r.repeatedOffset2 = r.repeatedOffset1
				r.repeatedOffset1 = offset
			case 4:
				offset = r.repeatedOffset1 - 1
				r.repeatedOffset3 = r.repeatedOffset2
				r.repeatedOffset2 = r.repeatedOffset1
				r.repeatedOffset1 = offset
			}
		}
		seq++
		if seq < seqCount {

			add, verr = rbr.val(ptliteral.bits)
			if verr != nil {
				return verr
			}
			literalState = uint32(ptliteral.base) + add
			add, verr = rbr.val(ptmatch.bits)
			if verr != nil {
				return verr
			}
			matchState = uint32(ptmatch.base) + add
			add, verr = rbr.val(ptoffset.bits)
			if verr != nil {
				return verr
			}
			offsetState = uint32(ptoffset.base) + add
		}

		if debug {
			moxierun.Println(moxierun.Lit("literal"), literal, moxierun.Lit("offset"), offset, moxierun.Lit("match"), match)
		}

		if literal > uint32(int32(len(litbuf))) {
			return rbr.makeError(moxierun.Lit("literal byte overflow"))
		}
		if literal > 0 {
			r.buffer = moxierun.Push(r.buffer, moxierun.Reslice(litbuf, int32(0), int32(literal))...)
			litbuf = moxierun.Reslice(litbuf, int32(literal), int32(len(litbuf)))
		}
		if match > 0 {
			cerr = r.copyFromWindow(&rbr, offset, match)
			if cerr != nil {
				return cerr
			}
		}
	}
	r.buffer = moxierun.Push(r.buffer, litbuf...)
	if rbr.cnt != 0 {
		return r.makeError(off, moxierun.Lit("extraneous data after sequences"))
	}
	return nil
}

func (r *Reader) copyFromWindow(rbr *reverseBitReader, offset uint32, match uint32) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).copyFromWindow called on nil"))
	}
	if offset == 0 {
		return rbr.makeError(moxierun.Lit("invalid zero offset"))
	}

	bufferOffset := uint32(0)
	_ = bufferOffset
	lenBlock := uint32(int32(len(r.buffer)))
	_ = lenBlock
	if lenBlock < offset {
		lenWindow := r.window.len()
		_ = lenWindow
		pending := offset - lenBlock
		_ = pending
		if pending > lenWindow {
			return rbr.makeError(moxierun.Lit("offset past window"))
		}
		windowOffset := lenWindow - pending
		_ = windowOffset
		if pending > match {
			pending = match
		}
		r.buffer = r.window.appendTo(r.buffer, windowOffset, windowOffset+pending)
		match -= pending
	} else {
		bufferOffset = lenBlock - offset
	}

	var avail uint32
	_ = avail
	for match > 0 {
		avail = uint32(int32(len(r.buffer))) - bufferOffset
		if avail > match {
			avail = match
		}
		r.buffer = moxierun.Push(r.buffer, moxierun.Reslice(r.buffer, int32(bufferOffset), int32(bufferOffset+avail))...)
		match -= avail
	}
	return nil
}

//mxtogo:generated stringer
func (v seqCodeInfoData) String() string {
	return string(moxierun.Render(v))
}
