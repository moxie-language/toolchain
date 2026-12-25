package zstd

import (
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var fuzzing = false

type Reader struct {
	r                  io.Reader
	sawFrameHeader     bool
	hasChecksum        bool
	readOneFrame       bool
	frameSizeUnknown   bool
	remainingFrameSize uint64
	blockOffset        int64
	buffer             []byte
	off                int32
	repeatedOffset1    uint32
	repeatedOffset2    uint32
	repeatedOffset3    uint32
	huffmanTable       []uint16
	huffmanTableBits   int32
	window             window
	compressedBuf      []byte
	literals           []byte
	seqTables          [][]fseBaselineEntry
	seqTableBits       []uint8
	seqTableBuffers    [][]fseBaselineEntry
	fseScratch         []fseEntry
	checksum           xxhash64
}

func NewReader(input io.Reader) (out *Reader) {
	r := &Reader{seqTables: make([][]fseBaselineEntry, 3), seqTableBits: make([]uint8, 3), seqTableBuffers: make([][]fseBaselineEntry, 3)}
	_ = r

	r.checksum = newXxhash64()
	r.Reset(input)
	return r
}

func (r *Reader) Reset(input io.Reader) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).Reset called on nil"))
	}
	r.r = input

	r.sawFrameHeader = false
	r.hasChecksum = false
	r.readOneFrame = false
	r.frameSizeUnknown = false
	r.remainingFrameSize = 0
	r.blockOffset = 0
	r.buffer = moxierun.Resize(r.buffer, 0)
	r.off = 0

}

func (r *Reader) Read(p []byte) (count int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).Read called on nil"))
	}
	if err := r.refillIfNeeded(); err != nil {
		return 0, err
	}
	n := mxutil.CopyFrom(p, r.buffer, r.off)
	_ = n
	r.off += n
	return n, nil
}

func (r *Reader) ReadByte() (b byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).ReadByte called on nil"))
	}
	if err := r.refillIfNeeded(); err != nil {
		return 0, err
	}
	ret := r.buffer[r.off]
	_ = ret
	r.off++
	return ret, nil
}

func (r *Reader) refillIfNeeded() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).refillIfNeeded called on nil"))
	}
	for r.off >= int32(len(r.buffer)) {
		rerr = r.refill()
		if rerr != nil {
			return rerr
		}
		r.off = 0
	}
	return nil
}

func (r *Reader) refill() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).refill called on nil"))
	}
	if !r.sawFrameHeader {
		if err := r.readFrameHeader(); err != nil {
			return err
		}
	}
	return r.readBlock()
}

func (r *Reader) readFrameHeader() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readFrameHeader called on nil"))
	}
retry:
	var relativeOffset int32 = 0

	magicBuf := make([]byte, 4)
	_ = magicBuf
	if _, err := io.ReadFull(r.r, magicBuf); err != nil {

		if err == io.EOF && !r.readOneFrame {
			err = io.ErrUnexpectedEOF
		}
		return r.wrapError(relativeOffset, err)
	}
	if magic := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(magicBuf)
	}(); magic != 0xfd2fb528 {
		if magic >= 0x184d2a50 && magic <= 0x184d2a5f {

			r.blockOffset += int64(relativeOffset) + 4
			if err := r.skipFrame(); err != nil {
				return err
			}
			r.readOneFrame = true
			goto retry
		}
		return r.makeError(relativeOffset, moxierun.Lit("invalid magic number"))
	}
	relativeOffset += 4

	descBuf := make([]byte, 1)
	_ = descBuf
	if _, err := io.ReadFull(r.r, descBuf); err != nil {
		return r.wrapNonEOFError(relativeOffset, err)
	}
	descriptor := descBuf[0]
	_ = descriptor
	singleSegment := descriptor&(1<<5) != 0
	_ = singleSegment
	var fcsFieldSize int32 = 1 << (descriptor >> 6)
	_ = fcsFieldSize
	if fcsFieldSize == 1 && !singleSegment {
		fcsFieldSize = 0
	}
	var windowDescriptorSize int32
	_ = windowDescriptorSize
	if singleSegment {
		windowDescriptorSize = 0
	} else {
		windowDescriptorSize = 1
	}
	if descriptor&(1<<3) != 0 {
		return r.makeError(relativeOffset, moxierun.Lit("reserved bit set in frame header descriptor"))
	}
	r.hasChecksum = descriptor&(1<<2) != 0
	if r.hasChecksum {
		r.checksum.reset()
	}
	var dictionaryIdSize int32 = 0
	_ = dictionaryIdSize
	if dictIdFlag := descriptor & 3; dictIdFlag != 0 {
		dictionaryIdSize = 1 << (dictIdFlag - 1)
	}
	relativeOffset++
	headerSize := windowDescriptorSize + dictionaryIdSize + fcsFieldSize
	_ = headerSize
	hdr := make([]byte, headerSize)
	_ = hdr
	if _, err := io.ReadFull(r.r, hdr); err != nil {
		return r.wrapNonEOFError(relativeOffset, err)
	}

	var windowSize uint64
	_ = windowSize
	if !singleSegment {

		windowDescriptor := hdr[0]
		_ = windowDescriptor
		exponent := uint64(windowDescriptor >> 3)
		_ = exponent
		mantissa := uint64(windowDescriptor & 7)
		_ = mantissa
		windowLog := exponent + 10
		_ = windowLog
		windowBase := uint64(1) << windowLog
		_ = windowBase
		windowAdd := (windowBase / 8) * mantissa
		_ = windowAdd
		windowSize = windowBase + windowAdd

		if fuzzing && (windowLog > 31 || windowSize > 1<<27) {
			return r.makeError(relativeOffset, moxierun.Lit("windowSize too large"))
		}
	}

	if dictionaryIdSize != 0 {
		dictionaryId := moxierun.Reslice(hdr, int32(windowDescriptorSize), int32(windowDescriptorSize+dictionaryIdSize))
		_ = dictionaryId

		for _, b := range dictionaryId {
			_ = b
			if b != 0 {
				return r.makeError(relativeOffset, moxierun.Lit("dictionaries are not supported"))
			}
		}
	}

	r.frameSizeUnknown = false
	r.remainingFrameSize = 0
	fb := moxierun.Reslice(hdr, int32(windowDescriptorSize+dictionaryIdSize), int32(len(hdr)))
	_ = fb
	switch fcsFieldSize {
	case 0:
		r.frameSizeUnknown = true
	case 1:
		r.remainingFrameSize = uint64(fb[0])
	case 2:
		r.remainingFrameSize = 256 + uint64(func() uint16 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint16(fb)
		}())
	case 4:
		r.remainingFrameSize = uint64(func() uint32 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(fb)
		}())
	case 8:
		r.remainingFrameSize = func() uint64 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint64(fb)
		}()
	default:
		moxierun.Fatal(moxierun.Lit("unreachable"))
	}

	if singleSegment {
		windowSize = r.remainingFrameSize
	}

	var maxWindowSize uint64 = 8 << 20
	_ = maxWindowSize
	if windowSize > maxWindowSize {
		windowSize = maxWindowSize
	}
	relativeOffset += headerSize
	r.sawFrameHeader = true
	r.readOneFrame = true
	r.blockOffset += int64(relativeOffset)

	r.repeatedOffset1 = 1
	r.repeatedOffset2 = 4
	r.repeatedOffset3 = 8
	r.huffmanTableBits = 0
	r.window.reset(int32(windowSize))
	r.seqTables[0] = nil
	r.seqTables[1] = nil
	r.seqTables[2] = nil
	return nil
}

func (r *Reader) skipFrame() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).skipFrame called on nil"))
	}
	var relativeOffset int32 = 0
	_ = relativeOffset
	sizeBuf := make([]byte, 4)
	_ = sizeBuf
	if _, err := io.ReadFull(r.r, sizeBuf); err != nil {
		return r.wrapNonEOFError(relativeOffset, err)
	}
	relativeOffset += 4
	size := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(sizeBuf)
	}()
	_ = size
	if size == 0 {
		r.blockOffset += int64(relativeOffset)
		return nil
	}
	if seeker, ok := r.r.(io.Seeker); ok {
		r.blockOffset += int64(relativeOffset)

		prev, err := seeker.Seek(0, io.SeekCurrent)
		_ = prev
		_ = err
		if err != nil {
			return r.wrapError(0, err)
		}
		end, err := seeker.Seek(0, io.SeekEnd)
		_ = end
		_ = err
		if err != nil {
			return r.wrapError(0, err)
		}
		if prev > end-int64(size) {
			r.blockOffset += end - prev
			return r.makeEOFError(0)
		}

		_, err = seeker.Seek(prev+int64(size), io.SeekStart)
		if err != nil {
			return r.wrapError(0, err)
		}
		r.blockOffset += int64(size)
		return nil
	}
	n, cerr := io.CopyN(io.Discard(), r.r, int64(size))
	_ = n
	_ = cerr
	relativeOffset += int32(n)
	if cerr != nil {
		return r.wrapNonEOFError(relativeOffset, cerr)
	}
	r.blockOffset += int64(relativeOffset)
	return nil
}

func (r *Reader) readBlock() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).readBlock called on nil"))
	}
	var relativeOffset int32 = 0
	_ = relativeOffset

	hdrBuf := make([]byte, 3)
	_ = hdrBuf
	if _, err := io.ReadFull(r.r, hdrBuf); err != nil {
		return r.wrapNonEOFError(relativeOffset, err)
	}
	relativeOffset += 3
	header := uint32(hdrBuf[0]) | (uint32(hdrBuf[1]) << 8) | (uint32(hdrBuf[2]) << 16)
	_ = header
	lastBlock := header&1 != 0
	_ = lastBlock
	blockType := (header >> 1) & 3
	_ = blockType
	blockSize := int32(header >> 3)
	_ = blockSize

	if blockSize > 128<<10 || (r.window.size > 0 && blockSize > r.window.size) {
		return r.makeError(relativeOffset, moxierun.Lit("block size too large"))
	}

	switch blockType {
	case 0:
		r.setBufferSize(blockSize)
		if _, err := io.ReadFull(r.r, r.buffer); err != nil {
			return r.wrapNonEOFError(relativeOffset, err)
		}
		relativeOffset += blockSize
		r.blockOffset += int64(relativeOffset)
	case 1:
		r.setBufferSize(blockSize)
		oneBuf := make([]byte, 1)
		if _, err := io.ReadFull(r.r, oneBuf); err != nil {
			return r.wrapNonEOFError(relativeOffset, err)
		}
		relativeOffset++
		v := oneBuf[0]
		for __moxie_i := range r.buffer {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			r.buffer[i] = v
		}
		r.blockOffset += int64(relativeOffset)
	case 2:
		r.blockOffset += int64(relativeOffset)
		if err := r.compressedBlock(blockSize); err != nil {
			return err
		}
		r.blockOffset += int64(blockSize)
	case 3:
		return r.makeError(relativeOffset, moxierun.Lit("invalid block type"))
	}
	if !r.frameSizeUnknown {
		if uint64(int32(len(r.buffer))) > r.remainingFrameSize {
			return r.makeError(relativeOffset, moxierun.Lit("too many uncompressed bytes in frame"))
		}
		r.remainingFrameSize -= uint64(int32(len(r.buffer)))
	}
	if r.hasChecksum {
		r.checksum.update(r.buffer)
	}
	if !lastBlock {
		r.window.save(r.buffer)
	} else {
		if !r.frameSizeUnknown && r.remainingFrameSize != 0 {
			return r.makeError(relativeOffset, moxierun.Lit("not enough uncompressed bytes for frame"))
		}

		if r.hasChecksum {
			sumBuf := make([]byte, 4)
			_ = sumBuf
			if _, err := io.ReadFull(r.r, sumBuf); err != nil {
				return r.wrapNonEOFError(0, err)
			}
			inputChecksum := func() uint32 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint32(sumBuf)
			}()
			_ = inputChecksum
			dataChecksum := uint32(r.checksum.digest())
			_ = dataChecksum
			if inputChecksum != dataChecksum {
				return r.wrapError(0, fmt.Errorf(moxierun.Lit("invalid checksum: got %#x want %#x"), dataChecksum, inputChecksum))
			}
			r.blockOffset += 4
		}
		r.sawFrameHeader = false
	}
	return nil
}

func (r *Reader) setBufferSize(size int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).setBufferSize called on nil"))
	}
	if int32(cap(r.buffer)) < size {
		need := size - int32(cap(r.buffer))
		_ = need
		r.buffer = moxierun.Push(moxierun.Reslice(r.buffer, int32(0), int32(int32(cap(r.buffer)))), make([]byte, need)...)
	}
	r.buffer = moxierun.Resize(r.buffer, size)
}

type zstdError struct {
	offset int64
	err    error
}

func (ze zstdError) Error() (s string) {
	return string(fmt.Sprintf(moxierun.Lit("zstd decompression error at %d: %v"), ze.offset, ze.err))
}

func (ze zstdError) String() (s string) { return string(ze.Error()) }

func (ze *zstdError) Unwrap() (rerr error) {
	if ze == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*zstdError).Unwrap called on nil"))
	}
	return ze.err
}

func (r *Reader) makeEOFError(off int32) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).makeEOFError called on nil"))
	}
	return r.wrapError(off, io.ErrUnexpectedEOF)
}

func (r *Reader) wrapNonEOFError(off int32, err error) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).wrapNonEOFError called on nil"))
	}
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return r.wrapError(off, err)
}

func (r *Reader) makeError(off int32, msg []byte) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).makeError called on nil"))
	}
	return r.wrapError(off, errors.New(msg))
}

func (r *Reader) wrapError(off int32, err error) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).wrapError called on nil"))
	}
	if err == io.EOF {
		return err
	}
	return &zstdError{r.blockOffset + int64(off), err}
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
