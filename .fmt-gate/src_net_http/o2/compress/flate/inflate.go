package flate

import (
	"moxieout/bufio"
	"moxieout/io"
	"moxieout/math/bits"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var maxCodeLen int32 = 16

var maxNumLit int32 = 286

var maxNumDist int32 = 30

var numCodes int32 = 19

type CorruptInputError int64

func (e CorruptInputError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("flate: corrupt input before offset "), []byte(strconv.FormatInt(int64(e), 10))))
}

func (e CorruptInputError) String() (msg string) { return string(e.Error()) }

func corruptInputError(off int64) (err error) {
	e := CorruptInputError(off)
	_ = e
	return &e
}

type InternalError []byte

func (e InternalError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("flate: internal error: "), []byte(e)))
}

func (e InternalError) String() (msg string) { return string(e.Error()) }

func internalError(text []byte) (err error) {
	e := InternalError(text)
	_ = e
	return &e
}

type ReadError struct {
	Offset int64
	Err    error
}

func (e ReadError) Error() (msg string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("flate: read error at offset "), []byte(strconv.FormatInt(e.Offset, 10)), moxierun.Lit(": "), []byte(e.Err.Error())}))
}

func (e ReadError) String() (msg string) { return string(e.Error()) }

type WriteError struct {
	Offset int64
	Err    error
}

func (e WriteError) Error() (msg string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("flate: write error at offset "), []byte(strconv.FormatInt(e.Offset, 10)), moxierun.Lit(": "), []byte(e.Err.Error())}))
}

func (e WriteError) String() (msg string) { return string(e.Error()) }

type Resetter interface {
	Reset(r io.Reader, dict []byte) error
}

var huffmanChunkBits int32 = 9

var huffmanNumChunks int32 = 1 << huffmanChunkBits

var huffmanCountMask int32 = 15

var huffmanValueShift int32 = 4

type huffmanDecoder struct {
	min      int32
	chunks   []uint32
	links    [][]uint32
	linkMask uint32
}

func (h *huffmanDecoder) init(lengths []int32) (ok bool) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*huffmanDecoder).init called on nil"))
	}

	var sanity = false
	_ = sanity
	if h.min != 0 {
		chunks := h.chunks
		_ = chunks
		*h = huffmanDecoder{}
		h.chunks = chunks
	}
	if h.chunks == nil {
		h.chunks = make([]uint32, huffmanNumChunks)
	} else {
		clear(h.chunks)
	}

	var reverse int32
	_ = reverse
	var linkOff uint32
	_ = linkOff
	var c int32
	_ = c
	var hchunk uint32
	_ = hchunk
	var chunkIdx int32
	_ = chunkIdx
	var value uint32
	_ = value
	var linkTable []uint32
	_ = linkTable
	count := make([]int32, maxCodeLen)
	_ = count
	var minLen, maxLen int32
	_ = minLen
	_ = maxLen
	for _, n := range lengths {
		_ = n
		if n == 0 {
			continue
		}
		if minLen == 0 || n < minLen {
			minLen = n
		}
		if n > maxLen {
			maxLen = n
		}
		count[n]++
	}

	if maxLen == 0 {
		return true
	}
	var code int32 = 0
	_ = code
	nextcode := make([]int32, maxCodeLen)
	_ = nextcode
	for i := minLen; i <= maxLen; i++ {
		code <<= 1
		nextcode[i] = code
		code += count[i]
	}

	if code != 1<<uint32(maxLen) && !(code == 1 && maxLen == 1) {
		return false
	}
	h.min = minLen
	if maxLen > huffmanChunkBits {
		var numLinks int32 = 1 << (maxLen - huffmanChunkBits)
		_ = numLinks
		h.linkMask = uint32(numLinks - 1)

		link := nextcode[huffmanChunkBits+1] >> 1
		_ = link
		h.links = make([][]uint32, huffmanNumChunks-link)
		for j := uint32(link); j < uint32(huffmanNumChunks); j++ {
			reverse = int32(bits.Reverse16(uint16(j)))
			reverse >>= uint32(16 - huffmanChunkBits)
			linkOff = j - uint32(link)
			if sanity && h.chunks[reverse] != 0 {
				moxierun.Fatal(moxierun.Lit("impossible: overwriting existing chunk"))
			}
			h.chunks[reverse] = uint32(linkOff<<huffmanValueShift | uint32(huffmanChunkBits+1))
			h.links[linkOff] = make([]uint32, numLinks)
		}
	}
	for __moxie_i, n := range lengths {
		_ = __moxie_i
		_ = n
		var i int32 = int32(__moxie_i)
		_ = i
		if n == 0 {
			continue
		}
		c = nextcode[n]
		nextcode[n]++
		hchunk = uint32(i<<huffmanValueShift | n)
		reverse = int32(bits.Reverse16(uint16(c)))
		reverse >>= uint32(16 - n)
		if n <= huffmanChunkBits {
			for off := reverse; off < int32(len(h.chunks)); off += 1 << uint32(n) {

				if sanity && h.chunks[off] != 0 {
					moxierun.Fatal(moxierun.Lit("impossible: overwriting existing chunk"))
				}
				h.chunks[off] = hchunk
			}
		} else {
			chunkIdx = reverse & (int32(huffmanNumChunks) - 1)
			if sanity && h.chunks[chunkIdx]&uint32(huffmanCountMask) != uint32(huffmanChunkBits+1) {
				moxierun.Fatal(moxierun.Lit("impossible: not an indirect chunk"))
			}
			value = h.chunks[chunkIdx] >> huffmanValueShift
			linkTable = h.links[value]
			reverse >>= huffmanChunkBits
			for off := reverse; off < int32(len(linkTable)); off += 1 << uint32(n-huffmanChunkBits) {
				if sanity && linkTable[off] != 0 {
					moxierun.Fatal(moxierun.Lit("impossible: overwriting existing chunk"))
				}
				linkTable[off] = hchunk
			}
		}
	}
	if sanity {

		for __moxie_i, chunk := range h.chunks {
			_ = __moxie_i
			_ = chunk
			var i int32 = int32(__moxie_i)
			_ = i
			if chunk == 0 {

				if code == 1 && i%2 == 1 {
					continue
				}
				moxierun.Fatal(moxierun.Lit("impossible: missing chunk"))
			}
		}
		for _, linktab := range h.links {
			_ = linktab
			for _, chunk := range linktab {
				_ = chunk
				if chunk == 0 {
					moxierun.Fatal(moxierun.Lit("impossible: missing chunk"))
				}
			}
		}
	}
	return true
}

type Reader interface {
	io.Reader
	io.ByteReader
}

type decompressor struct {
	r                   Reader
	rBuf                *bufio.Reader
	roffset             int64
	b                   uint32
	nb                  uint32
	h1                  huffmanDecoder
	h2                  huffmanDecoder
	bits                []int32
	codebits            []int32
	dict                dictDecoder
	fixedHuffmanDecoder huffmanDecoder
	buf                 []byte
	step                func(*decompressor)
	stepState           int32
	final               bool
	err                 error
	toRead              []byte
	hl                  *huffmanDecoder
	hd                  *huffmanDecoder
	copyLen             int32
	copyDist            int32
}

func (f *decompressor) nextBlock() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).nextBlock called on nil"))
	}
	for f.nb < 1+2 {
		if f.err = f.moreBits(); f.err != nil {
			return
		}
	}
	f.final = f.b&1 == 1
	f.b >>= 1
	typ := f.b & 3
	_ = typ
	f.b >>= 2
	f.nb -= 1 + 2
	switch typ {
	case 0:
		f.dataBlock()
	case 1:

		f.hl = &f.fixedHuffmanDecoder
		f.hd = nil
		f.huffmanBlock()
	case 2:

		if f.err = f.readHuffman(); f.err != nil {
			break
		}
		f.hl = &f.h1
		f.hd = &f.h2
		f.huffmanBlock()
	default:

		f.err = corruptInputError(f.roffset)
	}
}

func (f *decompressor) Read(b []byte) (n int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).Read called on nil"))
	}

	for {
		if int32(len(f.toRead)) > 0 {
			n = int32(copy(b, f.toRead))
			f.toRead = moxierun.Reslice(f.toRead, int32(n), int32(len(f.toRead)))
			if int32(len(f.toRead)) == 0 {
				return n, f.err
			}
			return n, nil
		}
		if f.err != nil {
			return 0, f.err
		}
		f.step(f)
		if f.err != nil && int32(len(f.toRead)) == 0 {
			f.toRead = f.dict.readFlush()
		}
	}
	panic("moxie: unreachable")
}

func (f *decompressor) Close() (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).Close called on nil"))
	}
	if f.err == io.EOF {
		return nil
	}
	return f.err
}

func (f *decompressor) readHuffman() (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).readHuffman called on nil"))
	}

	for f.nb < 5+5+4 {
		if err := f.moreBits(); err != nil {
			return err
		}
	}
	nlit := int32(f.b&0x1F) + 257
	_ = nlit
	if nlit > maxNumLit {
		return corruptInputError(f.roffset)
	}
	f.b >>= 5
	ndist := int32(f.b&0x1F) + 1
	_ = ndist
	if ndist > maxNumDist {
		return corruptInputError(f.roffset)
	}
	f.b >>= 5
	nclen := int32(f.b&0xF) + 4
	_ = nclen

	f.b >>= 4
	f.nb -= 5 + 5 + 4

	for i := int32(0); i < nclen; i++ {
		for f.nb < 3 {
			if err := f.moreBits(); err != nil {
				return err
			}
		}
		f.codebits[codeOrder[i]] = int32(f.b & 0x7)
		f.b >>= 3
		f.nb -= 3
	}
	for i := nclen; i < int32(len(codeOrder)); i++ {
		f.codebits[codeOrder[i]] = 0
	}
	if !f.h1.init(moxierun.Reslice(f.codebits, int32(0), int32(len(f.codebits)))) {
		return corruptInputError(f.roffset)
	}

	var x int32
	_ = x
	var herr error
	_ = herr
	var rep int32
	_ = rep
	var nb uint32
	_ = nb
	var b int32
	_ = b
	for i, n := int32(0), nlit+ndist; i < n; {
		x, herr = f.huffSym(&f.h1)
		if herr != nil {
			return herr
		}
		if x < 16 {

			f.bits[i] = x
			i++
			continue
		}

		switch x {
		default:
			return internalError(moxierun.Lit("unexpected length code"))
		case 16:
			rep = 3
			nb = 2
			if i == 0 {
				return corruptInputError(f.roffset)
			}
			b = f.bits[i-1]
		case 17:
			rep = 3
			nb = 3
			b = 0
		case 18:
			rep = 11
			nb = 7
			b = 0
		}
		for f.nb < nb {
			if merr := f.moreBits(); merr != nil {
				return merr
			}
		}
		rep += int32(f.b & uint32(1<<nb-1))
		f.b >>= nb
		f.nb -= nb
		if i+rep > n {
			return corruptInputError(f.roffset)
		}
		for j := int32(0); j < rep; j++ {
			f.bits[i] = b
			i++
		}
	}
	if !f.h1.init(moxierun.Reslice(f.bits, int32(0), int32(nlit))) || !f.h2.init(moxierun.Reslice(f.bits, int32(nlit), int32(nlit+ndist))) {
		return corruptInputError(f.roffset)
	}

	if f.h1.min < f.bits[endBlockMarker] {
		f.h1.min = f.bits[endBlockMarker]
	}
	return nil
}

func (f *decompressor) huffmanBlock() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).huffmanBlock called on nil"))
	}
	const (
		stateInit = 0
		stateDict = 1
	)
	_ = stateInit
	_ = stateDict

	switch f.stepState {
	case stateInit:
		goto readLiteral
	case stateDict:
		goto copyHistory
	}
readLiteral:
	{

		v, err := f.huffSym(f.hl)
		_ = v
		_ = err
		if err != nil {
			f.err = err
			return
		}
		var n uint32
		_ = n
		var length int32
		_ = length
		switch {
		case v < 256:
			f.dict.writeByte(byte(v))
			if f.dict.availWrite() == 0 {
				f.toRead = f.dict.readFlush()
				f.step = (*decompressor).huffmanBlock
				f.stepState = stateInit
				return
			}
			goto readLiteral
		case v == 256:
			f.finishBlock()
			return

		case v < 265:
			length = v - (257 - 3)
			n = 0
		case v < 269:
			length = v*2 - (265*2 - 11)
			n = 1
		case v < 273:
			length = v*4 - (269*4 - 19)
			n = 2
		case v < 277:
			length = v*8 - (273*8 - 35)
			n = 3
		case v < 281:
			length = v*16 - (277*16 - 67)
			n = 4
		case v < 285:
			length = v*32 - (281*32 - 131)
			n = 5
		case v < maxNumLit:
			length = 258
			n = 0
		default:
			f.err = corruptInputError(f.roffset)
			return
		}
		if n > 0 {
			for f.nb < n {
				if err = f.moreBits(); err != nil {
					f.err = err
					return
				}
			}
			length += int32(f.b & uint32(1<<n-1))
			f.b >>= n
			f.nb -= n
		}
		var dist int32
		_ = dist
		if f.hd == nil {
			for f.nb < 5 {
				if err = f.moreBits(); err != nil {
					f.err = err
					return
				}
			}
			dist = int32(bits.Reverse8(uint8(f.b & 0x1F << 3)))
			f.b >>= 5
			f.nb -= 5
		} else {
			if dist, err = f.huffSym(f.hd); err != nil {
				f.err = err
				return
			}
		}
		switch {
		case dist < 4:
			dist++
		case dist < maxNumDist:
			nb := uint32(dist-2) >> 1

			extra := (dist & 1) << nb
			for f.nb < nb {
				if err = f.moreBits(); err != nil {
					f.err = err
					return
				}
			}
			extra |= int32(f.b & uint32(1<<nb-1))
			f.b >>= nb
			f.nb -= nb
			dist = 1<<(nb+1) + 1 + extra
		default:
			f.err = corruptInputError(f.roffset)
			return
		}

		if dist > f.dict.histSize() {
			f.err = corruptInputError(f.roffset)
			return
		}
		f.copyLen, f.copyDist = length, dist
		goto copyHistory
	}
copyHistory:
	{

		cnt := f.dict.tryWriteCopy(f.copyDist, f.copyLen)
		_ = cnt
		if cnt == 0 {
			cnt = f.dict.writeCopy(f.copyDist, f.copyLen)
		}
		f.copyLen -= cnt
		if f.dict.availWrite() == 0 || f.copyLen > 0 {
			f.toRead = f.dict.readFlush()
			f.step = (*decompressor).huffmanBlock
			f.stepState = stateDict
			return
		}
		goto readLiteral
	}
}

func (f *decompressor) dataBlock() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).dataBlock called on nil"))
	}

	f.nb = 0
	f.b = 0

	nr, err := io.ReadFull(f.r, f.buf)
	_ = nr
	_ = err
	f.roffset += int64(nr)
	if err != nil {
		f.err = noEOF(err)
		return
	}
	n := int32(f.buf[0]) | int32(f.buf[1])<<8
	_ = n
	nn := int32(f.buf[2]) | int32(f.buf[3])<<8
	_ = nn
	if uint16(nn) != uint16(^n) {
		f.err = corruptInputError(f.roffset)
		return
	}
	if n == 0 {
		f.toRead = f.dict.readFlush()
		f.finishBlock()
		return
	}
	f.copyLen = n
	f.copyData()
}

func (f *decompressor) copyData() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).copyData called on nil"))
	}
	buf := f.dict.writeSlice()
	_ = buf
	if int32(len(buf)) > f.copyLen {
		buf = moxierun.Resize(buf, f.copyLen)
	}
	cnt, err := io.ReadFull(f.r, buf)
	_ = cnt
	_ = err
	f.roffset += int64(cnt)
	f.copyLen -= cnt
	f.dict.writeMark(cnt)
	if err != nil {
		f.err = noEOF(err)
		return
	}
	if f.dict.availWrite() == 0 || f.copyLen > 0 {
		f.toRead = f.dict.readFlush()
		f.step = (*decompressor).copyData
		return
	}
	f.finishBlock()
}

func (f *decompressor) finishBlock() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).finishBlock called on nil"))
	}
	if f.final {
		if f.dict.availRead() > 0 {
			f.toRead = f.dict.readFlush()
		}
		f.err = io.EOF
	}
	f.step = (*decompressor).nextBlock
}

func noEOF(e error) (rerr error) {
	if e == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return e
}

func (f *decompressor) moreBits() (merr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).moreBits called on nil"))
	}
	c, err := f.r.ReadByte()
	_ = c
	_ = err
	if err != nil {
		return noEOF(err)
	}
	f.roffset++
	f.b |= uint32(c) << f.nb
	f.nb += 8
	return nil
}

func (f *decompressor) huffSym(h *huffmanDecoder) (v int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).huffSym called on nil"))
	}

	n := uint32(h.min)
	_ = n

	nb, b := f.nb, f.b
	_ = nb
	_ = b

	var c byte
	_ = c
	var chunk uint32
	_ = chunk
	for {
		for nb < n {
			c, err = f.r.ReadByte()
			if err != nil {
				f.b = b
				f.nb = nb
				return 0, noEOF(err)
			}
			f.roffset++
			b |= uint32(c) << (nb & 31)
			nb += 8
		}
		chunk = h.chunks[b&uint32(huffmanNumChunks-1)]
		n = chunk & uint32(huffmanCountMask)
		if n > uint32(huffmanChunkBits) {
			chunk = h.links[chunk>>huffmanValueShift][(b>>huffmanChunkBits)&h.linkMask]
			n = chunk & uint32(huffmanCountMask)
		}
		if n <= nb {
			if n == 0 {
				f.b = b
				f.nb = nb
				f.err = corruptInputError(f.roffset)
				return 0, f.err
			}
			f.b = b >> (n & 31)
			f.nb = nb - n
			return int32(chunk >> huffmanValueShift), nil
		}
	}
	panic("moxie: unreachable")
}

func (f *decompressor) makeReader(r io.Reader) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).makeReader called on nil"))
	}
	if rr, ok := r.(Reader); ok {
		f.rBuf = nil
		f.r = rr
		return
	}

	if f.rBuf != nil {
		f.rBuf.Reset(r)
	} else {

		f.rBuf = bufio.NewReader(r)
	}
	f.r = f.rBuf
}

func (f *decompressor) initFixedHuffmanDecoder() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).initFixedHuffmanDecoder called on nil"))
	}

	lens := make([]int32, 288)
	_ = lens
	for i := int32(0); i < 144; i++ {
		lens[i] = 8
	}
	for i := int32(144); i < 256; i++ {
		lens[i] = 9
	}
	for i := int32(256); i < 280; i++ {
		lens[i] = 7
	}
	for i := int32(280); i < 288; i++ {
		lens[i] = 8
	}
	f.fixedHuffmanDecoder.init(lens)
}

func (f *decompressor) Reset(r io.Reader, dict []byte) (err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*decompressor).Reset called on nil"))
	}
	*f = decompressor{rBuf: f.rBuf, bits: f.bits, codebits: f.codebits, dict: f.dict, buf: make([]byte, 4), step: (*decompressor).nextBlock}
	f.initFixedHuffmanDecoder()
	f.makeReader(r)
	f.dict.init(maxMatchOffset, dict)
	return nil
}

func NewReader(r io.Reader) (rc io.ReadCloser) {
	var f decompressor
	_ = f
	f.initFixedHuffmanDecoder()
	f.makeReader(r)
	f.bits = make([]int32, maxNumLit+maxNumDist)
	f.codebits = make([]int32, numCodes)
	f.step = (*decompressor).nextBlock
	f.buf = make([]byte, 4)
	f.dict.init(maxMatchOffset, nil)
	return &f
}

func NewReaderDict(r io.Reader, dict []byte) (rc io.ReadCloser) {
	var f decompressor
	_ = f
	f.initFixedHuffmanDecoder()
	f.makeReader(r)
	f.bits = make([]int32, maxNumLit+maxNumDist)
	f.codebits = make([]int32, numCodes)
	f.step = (*decompressor).nextBlock
	f.buf = make([]byte, 4)
	f.dict.init(maxMatchOffset, dict)
	return &f
}

//mxtogo:generated stringer
func (v huffmanDecoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decompressor) String() string {
	return string(moxierun.Render(v))
}
