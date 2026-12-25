package flate

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/math"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var NoCompression int32 = 0

var BestSpeed int32 = 1

var BestCompression int32 = 9

var DefaultCompression int32 = -1

var HuffmanOnly int32 = -2

var logWindowSize int32 = 15

var windowSize int32 = 1 << logWindowSize

var windowMask int32 = windowSize - 1

var baseMatchLength int32 = 3

var minMatchLength int32 = 4

var maxMatchLength int32 = 258

var baseMatchOffset int32 = 1

var maxMatchOffset int32 = 1 << 15

var maxFlateBlockTokens int32 = 1 << 14

var maxStoreBlockSize int32 = 65535

var hashBits int32 = 17

var hashSize int32 = 1 << hashBits

var hashMask uint32 = (1 << hashBits) - 1

var maxHashOffset int32 = 1 << 24

var skipNever int32 = math.MaxInt32

type compressionLevel struct {
	level           int32
	good            int32
	lazy            int32
	nice            int32
	chain           int32
	fastSkipHashing int32
}

type compressor struct {
	compressionLevel
	w              *huffmanBitWriter
	bulkHasher     func([]byte, []uint32)
	fill           func(*compressor, []byte, int32) int32
	step           func(*compressor)
	bestSpeed      *deflateFast
	chainHead      int32
	hashHead       []uint32
	hashPrev       []uint32
	hashOffset     int32
	index          int32
	window         []byte
	windowEnd      int32
	blockStart     int32
	byteAvailable  bool
	sync           bool
	tokens         []token
	length         int32
	offset         int32
	maxInsertIndex int32
	err            error
	hashMatch      []uint32
}

func (d *compressor) fillDeflate(b []byte, off int32) (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).fillDeflate called on nil"))
	}
	if d.index >= 2*windowSize-(minMatchLength+maxMatchLength) {

		copy(d.window, moxierun.Reslice(d.window, int32(windowSize), int32(2*windowSize)))
		d.index -= windowSize
		d.windowEnd -= windowSize
		if d.blockStart >= windowSize {
			d.blockStart -= windowSize
		} else {
			d.blockStart = math.MaxInt32
		}
		d.hashOffset += windowSize
		if d.hashOffset > maxHashOffset {
			delta := d.hashOffset - 1
			_ = delta
			d.hashOffset -= delta
			d.chainHead -= delta

			for __moxie_i, v := range d.hashPrev {
				_ = __moxie_i
				_ = v
				var i int32 = int32(__moxie_i)
				_ = i
				if int32(v) > delta {
					d.hashPrev[i] = uint32(int32(v) - delta)
				} else {
					d.hashPrev[i] = 0
				}
			}
			for __moxie_i, v := range moxierun.Reslice(d.hashHead, int32(0), int32(len(d.hashHead))) {
				_ = __moxie_i
				_ = v
				var i int32 = int32(__moxie_i)
				_ = i
				if int32(v) > delta {
					d.hashHead[i] = uint32(int32(v) - delta)
				} else {
					d.hashHead[i] = 0
				}
			}
		}
	}
	n = mxutil.CopyRange(d.window, d.windowEnd, b, off, int32(int32(len(b)))-off)
	d.windowEnd += n
	return n
}

func (d *compressor) writeBlock(tokens []token, index int32) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).writeBlock called on nil"))
	}
	if index > 0 {
		var window []byte
		_ = window
		if d.blockStart <= index {
			window = moxierun.Reslice(d.window, int32(d.blockStart), int32(index))
		}
		d.blockStart = index
		d.w.writeBlock(tokens, false, window)
		return d.w.err
	}
	return nil
}

func (d *compressor) fillWindow(b []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).fillWindow called on nil"))
	}

	if d.compressionLevel.level < 2 {
		return
	}
	if d.index != 0 || d.windowEnd != 0 {
		moxierun.Fatal(moxierun.Lit("internal error: fillWindow called with stale data"))
	}

	if int32(len(b)) > windowSize {
		b = moxierun.Reslice(b, int32(int32(len(b))-windowSize), int32(len(b)))
	}
	var n int32 = int32(copy(d.window, b))
	_ = n
	var loops int32 = (n + 256 - minMatchLength) / 256
	_ = loops

	var index int32
	_ = index
	var end int32
	_ = end
	var toCheck []byte
	_ = toCheck
	var dstSize int32
	_ = dstSize
	var dst []uint32
	_ = dst
	var di int32
	_ = di
	var hh *uint32
	_ = hh
	for j := int32(0); j < loops; j++ {
		index = j * 256
		end = index + 256 + minMatchLength - 1
		if end > n {
			end = n
		}
		toCheck = moxierun.Reslice(d.window, int32(index), int32(end))
		dstSize = int32(len(toCheck)) - minMatchLength + 1
		if dstSize <= 0 {
			continue
		}
		dst = moxierun.Reslice(d.hashMatch, int32(0), int32(dstSize))
		d.bulkHasher(toCheck, dst)
		for __moxie_i, val := range dst {
			_ = __moxie_i
			_ = val
			var i int32 = int32(__moxie_i)
			_ = i
			di = i + index
			hh = &d.hashHead[int32(val&hashMask)]

			d.hashPrev[di&windowMask] = *hh

			*hh = uint32(di + d.hashOffset)
		}
	}

	d.windowEnd = n
	d.index = n
}

func (d *compressor) findMatch(pos int32, prevHead int32, prevLength int32, lookahead int32) (length int32, offset int32, ok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).findMatch called on nil"))
	}
	var minMatchLook int32 = maxMatchLength
	_ = minMatchLook
	if lookahead < minMatchLook {
		minMatchLook = lookahead
	}

	win := d.window
	_ = win

	nice := pos + minMatchLook - pos
	_ = nice
	if d.nice < nice {
		nice = d.nice
	}

	tries := d.chain
	_ = tries
	length = prevLength
	if length >= d.good {
		tries >>= 2
	}
	wEnd := win[pos+length]
	_ = wEnd
	minIndex := pos - windowSize
	_ = minIndex
	for i := prevHead; tries > 0; tries-- {
		if wEnd == win[i+length] {
			n := matchLenAt(win, i, win, pos, minMatchLook)
			_ = n
			if n > length && (n > minMatchLength || pos-i <= 4096) {
				length = n
				offset = pos - i
				ok = true
				if n >= nice {

					break
				}
				wEnd = win[pos+n]
			}
		}
		if i == minIndex {

			break
		}
		i = int32(d.hashPrev[i&windowMask]) - d.hashOffset
		if i < minIndex || i < 0 {
			break
		}
	}
	return length, offset, ok
}

func (d *compressor) writeStoredBlock(buf []byte) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).writeStoredBlock called on nil"))
	}
	if d.w.writeStoredHeader(int32(len(buf)), false); d.w.err != nil {
		return d.w.err
	}
	d.w.writeBytes(buf)
	return d.w.err
}

var hashmul uint32 = 0x1e35a7bd

func hash4(b []byte) (h uint32) { return hash4At(b, 0) }

func hash4At(b []byte, off int32) (h uint32) {
	return ((uint32(b[off+3]) | uint32(b[off+2])<<8 | uint32(b[off+1])<<16 | uint32(b[off])<<24) * hashmul) >> (32 - hashBits)
}

func bulkHash4(b []byte, dst []uint32) {
	if int32(len(b)) < minMatchLength {
		return
	}
	hb := uint32(b[3]) | uint32(b[2])<<8 | uint32(b[1])<<16 | uint32(b[0])<<24
	_ = hb
	dst[0] = (hb * hashmul) >> (32 - hashBits)
	var end int32 = int32(len(b)) - minMatchLength + 1
	_ = end
	for i := int32(1); i < end; i++ {
		hb = (hb << 8) | uint32(b[i+3])
		dst[i] = (hb * hashmul) >> (32 - hashBits)
	}
}

func matchLen(a []byte, b []byte, limit int32) (n int32) {
	return matchLenAt(a, 0, b, 0, limit)
}

func matchLenAt(a []byte, aOff int32, b []byte, bOff int32, limit int32) (n int32) {
	for n < limit {
		if a[aOff+n] != b[bOff+n] {
			return n
		}
		n++
	}
	return limit
}

func (d *compressor) encSpeed() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).encSpeed called on nil"))
	}

	if d.windowEnd < maxStoreBlockSize {
		if !d.sync {
			return
		}

		if d.windowEnd < 128 {
			switch {
			case d.windowEnd == 0:
				return
			case d.windowEnd <= 16:
				d.err = d.writeStoredBlock(moxierun.Reslice(d.window, int32(0), int32(d.windowEnd)))
			default:
				d.w.writeBlockHuff(false, moxierun.Reslice(d.window, int32(0), int32(d.windowEnd)))
				d.err = d.w.err
			}
			d.windowEnd = 0
			d.bestSpeed.reset()
			return
		}
	}

	d.tokens = d.bestSpeed.encode(moxierun.Resize(d.tokens, 0), moxierun.Reslice(d.window, int32(0), int32(d.windowEnd)))

	if int32(len(d.tokens)) > d.windowEnd-(d.windowEnd>>4) {
		d.w.writeBlockHuff(false, moxierun.Reslice(d.window, int32(0), int32(d.windowEnd)))
	} else {
		d.w.writeBlockDynamic(d.tokens, false, moxierun.Reslice(d.window, int32(0), int32(d.windowEnd)))
	}
	d.err = d.w.err
	d.windowEnd = 0
}

func (d *compressor) initDeflate() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).initDeflate called on nil"))
	}
	d.window = make([]byte, 2*windowSize)
	d.hashHead = make([]uint32, hashSize)
	d.hashPrev = make([]uint32, windowSize)
	d.hashMatch = make([]uint32, maxMatchLength-1)
	d.hashOffset = 1
	d.tokens = make([]token, 0, maxFlateBlockTokens+1)
	d.length = minMatchLength - 1
	d.offset = 0
	d.byteAvailable = false
	d.index = 0
	d.chainHead = -1
	d.bulkHasher = bulkHash4
}

func (d *compressor) deflate() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).deflate called on nil"))
	}
	if d.windowEnd-d.index < minMatchLength+maxMatchLength && !d.sync {
		return
	}
	d.maxInsertIndex = d.windowEnd - (minMatchLength - 1)

	var lookahead int32
	_ = lookahead
	var hv uint32
	_ = hv
	var hh *uint32
	_ = hh
	var prevLength int32
	_ = prevLength
	var prevOffset int32
	_ = prevOffset
	var minIndex int32
	_ = minIndex
	var newIndex int32
	_ = newIndex
	var index int32
	_ = index
	var hv2 uint32
	_ = hv2
	var i int32
	_ = i
Loop:
	for {
		if d.index > d.windowEnd {
			moxierun.Fatal(moxierun.Lit("index > windowEnd"))
		}
		lookahead = d.windowEnd - d.index
		if lookahead < minMatchLength+maxMatchLength {
			if !d.sync {
				break Loop
			}
			if d.index > d.windowEnd {
				moxierun.Fatal(moxierun.Lit("index > windowEnd"))
			}
			if lookahead == 0 {

				if d.byteAvailable {

					d.tokens = moxierun.Push(d.tokens, literalToken(uint32(d.window[d.index-1])))
					d.byteAvailable = false
				}
				if int32(len(d.tokens)) > 0 {
					if d.err = d.writeBlock(d.tokens, d.index); d.err != nil {
						return
					}
					d.tokens = moxierun.Resize(d.tokens, 0)
				}
				break Loop
			}
		}
		if d.index < d.maxInsertIndex {

			hv = hash4At(d.window, d.index)
			hh = &d.hashHead[hv&hashMask]
			d.chainHead = int32(*hh)
			d.hashPrev[d.index&windowMask] = uint32(d.chainHead)
			*hh = uint32(d.index + d.hashOffset)
		}
		prevLength = d.length
		prevOffset = d.offset
		d.length = minMatchLength - 1
		d.offset = 0
		minIndex = d.index - windowSize
		if minIndex < 0 {
			minIndex = 0
		}
		if d.chainHead-d.hashOffset >= minIndex && (d.fastSkipHashing != skipNever && lookahead > minMatchLength-1 || d.fastSkipHashing == skipNever && lookahead > prevLength && prevLength < d.lazy) {
			if newLength, newOffset, ok := d.findMatch(d.index, d.chainHead-d.hashOffset, minMatchLength-1, lookahead); ok {
				d.length = newLength
				d.offset = newOffset
			}
		}
		if d.fastSkipHashing != skipNever && d.length >= minMatchLength || d.fastSkipHashing == skipNever && prevLength >= minMatchLength && d.length <= prevLength {

			if d.fastSkipHashing != skipNever {
				d.tokens = moxierun.Push(d.tokens, matchToken(uint32(d.length-baseMatchLength), uint32(d.offset-baseMatchOffset)))
			} else {
				d.tokens = moxierun.Push(d.tokens, matchToken(uint32(prevLength-baseMatchLength), uint32(prevOffset-baseMatchOffset)))
			}

			if d.length <= d.fastSkipHashing {
				if d.fastSkipHashing != skipNever {
					newIndex = d.index + d.length
				} else {
					newIndex = d.index + prevLength - 1
				}
				index = d.index
				for index++; index < newIndex; index++ {
					if index < d.maxInsertIndex {
						hv2 = hash4At(d.window, index)

						hh = &d.hashHead[hv2&hashMask]
						d.hashPrev[index&windowMask] = *hh

						*hh = uint32(index + d.hashOffset)
					}
				}
				d.index = index
				if d.fastSkipHashing == skipNever {
					d.byteAvailable = false
					d.length = minMatchLength - 1
				}
			} else {

				d.index += d.length
			}
			if int32(len(d.tokens)) == maxFlateBlockTokens {

				if d.err = d.writeBlock(d.tokens, d.index); d.err != nil {
					return
				}
				d.tokens = moxierun.Resize(d.tokens, 0)
			}
		} else {
			if d.fastSkipHashing != skipNever || d.byteAvailable {
				i = d.index - 1
				if d.fastSkipHashing != skipNever {
					i = d.index
				}
				d.tokens = moxierun.Push(d.tokens, literalToken(uint32(d.window[i])))
				if int32(len(d.tokens)) == maxFlateBlockTokens {
					if d.err = d.writeBlock(d.tokens, i+1); d.err != nil {
						return
					}
					d.tokens = moxierun.Resize(d.tokens, 0)
				}
			}
			d.index++
			if d.fastSkipHashing == skipNever {
				d.byteAvailable = true
			}
		}
	}
}

func (d *compressor) fillStore(b []byte, off int32) (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).fillStore called on nil"))
	}
	n = mxutil.CopyRange(d.window, d.windowEnd, b, off, int32(int32(len(b)))-off)
	d.windowEnd += n
	return n
}

func (d *compressor) store() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).store called on nil"))
	}
	if d.windowEnd > 0 && (d.windowEnd == maxStoreBlockSize || d.sync) {
		d.err = d.writeStoredBlock(moxierun.Reslice(d.window, int32(0), int32(d.windowEnd)))
		d.windowEnd = 0
	}
}

func (d *compressor) storeHuff() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).storeHuff called on nil"))
	}
	if d.windowEnd < int32(len(d.window)) && !d.sync || d.windowEnd == 0 {
		return
	}
	d.w.writeBlockHuff(false, moxierun.Reslice(d.window, int32(0), int32(d.windowEnd)))
	d.err = d.w.err
	d.windowEnd = 0
}

func (d *compressor) write(b []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).write called on nil"))
	}
	if d.err != nil {
		return 0, d.err
	}
	n = int32(len(b))

	off := int32(0)
	_ = off
	for off < int32(int32(len(b))) {
		d.step(d)
		off += d.fill(d, b, off)
		if d.err != nil {
			return 0, d.err
		}
	}
	return n, nil
}

func (d *compressor) syncFlush() (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).syncFlush called on nil"))
	}
	if d.err != nil {
		return d.err
	}
	d.sync = true
	d.step(d)
	if d.err == nil {
		d.w.writeStoredHeader(0, false)
		d.w.flush()
		d.err = d.w.err
	}
	d.sync = false
	return d.err
}

func (d *compressor) init(w io.Writer, level int32) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).init called on nil"))
	}
	d.w = newHuffmanBitWriter(w)
	levels := []compressionLevel{{0, 0, 0, 0, 0, 0}, {1, 0, 0, 0, 0, 0}, {2, 4, 0, 16, 8, 5}, {3, 4, 0, 32, 32, 6}, {4, 4, 4, 16, 16, skipNever}, {5, 8, 16, 32, 32, skipNever}, {6, 8, 16, 128, 128, skipNever}, {7, 8, 32, 128, 256, skipNever}, {8, 32, 128, 258, 1024, skipNever}, {9, 32, 258, 258, 4096, skipNever}}
	_ = levels

	switch {
	case level == NoCompression:
		d.window = make([]byte, maxStoreBlockSize)
		d.fill = (*compressor).fillStore
		d.step = (*compressor).store
	case level == HuffmanOnly:
		d.window = make([]byte, maxStoreBlockSize)
		d.fill = (*compressor).fillStore
		d.step = (*compressor).storeHuff
	case level == BestSpeed:
		d.compressionLevel = levels[level]
		d.window = make([]byte, maxStoreBlockSize)
		d.fill = (*compressor).fillStore
		d.step = (*compressor).encSpeed
		d.bestSpeed = newDeflateFast()
		d.tokens = make([]token, maxStoreBlockSize)
	case level == DefaultCompression:
		level = 6
		d.compressionLevel = levels[level]
		d.initDeflate()
		d.fill = (*compressor).fillDeflate
		d.step = (*compressor).deflate
	case 2 <= level && level <= 9:
		d.compressionLevel = levels[level]
		d.initDeflate()
		d.fill = (*compressor).fillDeflate
		d.step = (*compressor).deflate
	default:
		return fmt.Errorf(moxierun.Lit("flate: invalid compression level %d: want value in range [-2, 9]"), level)
	}
	return nil
}

func (d *compressor) reset(w io.Writer) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).reset called on nil"))
	}
	d.w.reset(w)
	d.sync = false
	d.err = nil
	switch d.compressionLevel.level {
	case NoCompression:
		d.windowEnd = 0
	case BestSpeed:
		d.windowEnd = 0
		d.tokens = moxierun.Resize(d.tokens, 0)
		d.bestSpeed.reset()
	default:
		d.chainHead = -1
		clear(d.hashHead)
		clear(d.hashPrev)
		d.hashOffset = 1
		d.index, d.windowEnd = 0, 0
		d.blockStart, d.byteAvailable = 0, false
		d.tokens = moxierun.Resize(d.tokens, 0)
		d.length = minMatchLength - 1
		d.offset = 0
		d.maxInsertIndex = 0
	}
}

func (d *compressor) close() (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*compressor).close called on nil"))
	}
	if d.err == errWriterClosed {
		return nil
	}
	if d.err != nil {
		return d.err
	}
	d.sync = true
	d.step(d)
	if d.err != nil {
		return d.err
	}
	if d.w.writeStoredHeader(0, true); d.w.err != nil {
		return d.w.err
	}
	d.w.flush()
	if d.w.err != nil {
		return d.w.err
	}
	d.err = errWriterClosed
	return nil
}

func NewWriter(w io.Writer, level int32) (out *Writer, werr error) {
	var dw Writer
	_ = dw
	if err := dw.d.init(w, level); err != nil {
		return nil, err
	}
	return &dw, nil
}

func NewWriterDict(w io.Writer, level int32, dict []byte) (out *Writer, werr error) {
	dw := &dictWriter{w}
	_ = dw
	zw, err := NewWriter(dw, level)
	_ = zw
	_ = err
	if err != nil {
		return nil, err
	}
	zw.d.fillWindow(dict)
	zw.dict = moxierun.Push(zw.dict, dict...)
	return zw, nil
}

type dictWriter struct {
	w io.Writer
}

func (w *dictWriter) Write(b []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictWriter).Write called on nil"))
	}
	return w.w.Write(b)
}

var errWriterClosed error

type Writer struct {
	d    compressor
	dict []byte
}

func (w *Writer) Write(data []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*Writer).Write called on nil"))
	}
	return w.d.write(data)
}

func (w *Writer) Flush() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*Writer).Flush called on nil"))
	}

	return w.d.syncFlush()
}

func (w *Writer) Close() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*Writer).Close called on nil"))
	}
	return w.d.close()
}

func (w *Writer) Reset(dst io.Writer) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*Writer).Reset called on nil"))
	}
	if dw, ok := w.d.w.writer.(*dictWriter); ok {

		dw.w = dst
		w.d.reset(dw)
		w.d.fillWindow(w.dict)
	} else {

		w.d.reset(dst)
	}
}

func init() {
	errWriterClosed = errors.New(moxierun.Lit("flate: closed writer"))
	initTables()
}

//mxtogo:generated stringer
func (v compressionLevel) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v compressor) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dictWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
