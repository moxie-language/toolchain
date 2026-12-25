package zip

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/hash/crc32"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/path"
	"moxieout/slices"
	"moxieout/time"
	"unsafe"
)

type Reader struct {
	r             io.ReaderAt
	File          []*File
	Comment       []byte
	decompressors map[uint16]Decompressor
	cc            *crc32.CRC32
	baseOffset    int64
	fileListDone  bool
	fileList      []fileListEntry
}

type ReadCloser struct {
	f *os.File
	Reader
}

type File struct {
	FileHeader
	zip          *Reader
	zipr         io.ReaderAt
	headerOffset int64
	zip64        bool
}

func OpenReader(name []byte) (rc *ReadCloser, oerr error) {
	f, err := os.Open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	_ = fi
	_ = err
	if err != nil {
		f.Close()
		return nil, err
	}
	r := &ReadCloser{}
	_ = r
	if err = r.init(f, fi.Size()); err != nil && err != ErrInsecurePath {
		f.Close()
		return nil, err
	}
	r.f = f
	return r, err
}

func NewReader(r io.ReaderAt, size int64) (out *Reader, oerr error) {
	if size < 0 {
		return nil, errors.New(moxierun.Lit("zip: size cannot be negative"))
	}
	zr := &Reader{cc: crc32.NewCRC32()}
	_ = zr
	var err error
	_ = err
	if err = zr.init(r, size); err != nil && err != ErrInsecurePath {
		return nil, err
	}
	return zr, err
}

func (r *Reader) init(rdr io.ReaderAt, size int64) (ierr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Reader).init called on nil"))
	}
	end, baseOffset, err := readDirectoryEnd(rdr, size)
	_ = end
	_ = baseOffset
	_ = err
	if err != nil {
		return err
	}
	r.r = rdr
	r.baseOffset = baseOffset

	if end.directorySize < uint64(size) && (uint64(size)-end.directorySize)/30 >= end.directoryRecords {
		r.File = make([]*File, 0, end.directoryRecords)
	}
	r.Comment = end.comment
	rs := io.NewSectionReader(rdr, 0, size)
	_ = rs
	if _, err = rs.Seek(r.baseOffset+int64(end.directoryOffset), io.SeekStart); err != nil {
		return err
	}
	buf := bufio.NewReader(rs)
	_ = buf

	var f *File
	_ = f
	var name, extra, comment []byte
	_ = name
	_ = extra
	_ = comment
	for {
		f = &File{zip: r, zipr: rdr}
		err = readDirectoryHeader(f, buf)
		if err == ErrFormat || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return err
		}

		name = make([]byte, int32(len(f.Name)))
		copy(name, f.Name)
		extra = make([]byte, int32(len(f.Extra)))
		copy(extra, f.Extra)
		comment = make([]byte, int32(len(f.Comment)))
		copy(comment, f.Comment)
		f.Name = name
		f.Extra = extra
		f.Comment = comment
		f.headerOffset += r.baseOffset
		r.File = moxierun.Push(r.File, f)
	}
	if uint16(int32(len(r.File))) != uint16(end.directoryRecords) {

		return err
	}
	return nil
}

func (r *Reader) RegisterDecompressor(method uint16, dcomp Decompressor) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Reader).RegisterDecompressor called on nil"))
	}
	if r.decompressors == nil {
		r.decompressors = map[uint16]Decompressor{}
	}
	r.decompressors[method] = dcomp
}

func (r *Reader) decompressor(method uint16) (dcomp Decompressor) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Reader).decompressor called on nil"))
	}
	dcomp = r.decompressors[method]
	if dcomp == nil {
		dcomp = decompressor(method)
	}
	return dcomp
}

func (rc *ReadCloser) Close() (err error) {
	if rc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*ReadCloser).Close called on nil"))
	}
	return rc.f.Close()
}

func (f *File) DataOffset() (offset int64, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*File).DataOffset called on nil"))
	}
	bodyOffset, err := f.findBodyOffset()
	_ = bodyOffset
	_ = err
	if err != nil {
		return offset, err
	}
	return f.headerOffset + bodyOffset, nil
}

func (f *File) Open() (out io.ReadCloser, oerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*File).Open called on nil"))
	}
	bodyOffset, err := f.findBodyOffset()
	_ = bodyOffset
	_ = err
	if err != nil {
		return nil, err
	}
	if bytes.HasSuffix(f.Name, moxierun.Lit("/")) {

		if f.UncompressedSize64 != 0 {
			return &dirReader{ErrFormat}, nil
		} else {
			return &dirReader{io.EOF}, nil
		}
	}
	size := int64(f.CompressedSize64)
	_ = size
	r := io.NewSectionReader(f.zipr, f.headerOffset+bodyOffset, size)
	_ = r
	dcomp := f.zip.decompressor(f.Method)
	_ = dcomp
	if dcomp == nil {
		return nil, ErrAlgorithm
	}
	var rc io.ReadCloser = dcomp(r)
	_ = rc
	var desr io.Reader
	_ = desr
	if f.hasDataDescriptor() {
		desr = io.NewSectionReader(f.zipr, f.headerOffset+bodyOffset+size, int64(dataDescriptorLen))
	}
	rc = &checksumReader{rc: rc, hash: f.zip.cc.NewIEEE(), f: f, desr: desr}
	return moxierun.Clone(rc), nil
}

func (f *File) OpenRaw() (out io.Reader, oerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*File).OpenRaw called on nil"))
	}
	bodyOffset, err := f.findBodyOffset()
	_ = bodyOffset
	_ = err
	if err != nil {
		return nil, err
	}
	r := io.NewSectionReader(f.zipr, f.headerOffset+bodyOffset, int64(f.CompressedSize64))
	_ = r
	return r, nil
}

type dirReader struct {
	err error
}

func (r *dirReader) Read(p []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*dirReader).Read called on nil"))
	}
	return 0, r.err
}

func (r *dirReader) Close() (err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*dirReader).Close called on nil"))
	}
	return nil
}

type checksumReader struct {
	rc    io.ReadCloser
	hash  hash.Hash32
	nread uint64
	f     *File
	desr  io.Reader
	err   error
}

func (r *checksumReader) Stat() (out fs.FileInfo, oerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*checksumReader).Stat called on nil"))
	}
	return &headerFileInfo{&r.f.FileHeader}, nil
}

func (r *checksumReader) Read(b []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*checksumReader).Read called on nil"))
	}
	if r.err != nil {
		return 0, r.err
	}
	n, err = r.rc.Read(b)
	r.hash.Write(moxierun.Reslice(b, int32(0), int32(n)))
	r.nread += uint64(n)
	if r.nread > r.f.UncompressedSize64 {
		return 0, ErrFormat
	}
	if err == nil {
		return n, err
	}
	if err == io.EOF {
		if r.nread != r.f.UncompressedSize64 {
			return 0, io.ErrUnexpectedEOF
		}
		if r.desr != nil {
			if err1 := readDataDescriptor(r.desr, r.f); err1 != nil {
				if err1 == io.EOF {
					err = io.ErrUnexpectedEOF
				} else {
					err = err1
				}
			} else if r.hash.Sum32() != r.f.CRC32 {
				err = ErrChecksum
			}
		} else {

			if r.f.CRC32 != 0 && r.hash.Sum32() != r.f.CRC32 {
				err = ErrChecksum
			}
		}
	}
	r.err = err
	return n, err
}

func (r *checksumReader) Close() (err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*checksumReader).Close called on nil"))
	}
	return r.rc.Close()
}

func (f *File) findBodyOffset() (off int64, oerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*File).findBodyOffset called on nil"))
	}
	buf := make([]byte, fileHeaderLen)
	_ = buf
	if _, err := f.zipr.ReadAt(buf, f.headerOffset); err != nil {
		return 0, err
	}
	b := buf
	_ = b
	var sig uint32
	_ = sig
	b, sig = readBufUint32(b)
	if sig != fileHeaderSignature {
		return 0, ErrFormat
	}
	b = moxierun.Reslice(b, int32(22), int32(len(b)))
	var fnLen, exLen uint16
	_ = fnLen
	_ = exLen
	b, fnLen = readBufUint16(b)
	b, exLen = readBufUint16(b)
	return int64(fileHeaderLen + int32(fnLen) + int32(exLen)), nil
}

func readDirectoryHeader(f *File, r io.Reader) (oerr error) {
	buf := make([]byte, directoryHeaderLen)
	_ = buf
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	b := buf
	_ = b
	var sig uint32
	_ = sig
	b, sig = readBufUint32(b)
	if sig != directoryHeaderSignature {
		return ErrFormat
	}
	b, f.CreatorVersion = readBufUint16(b)
	b, f.ReaderVersion = readBufUint16(b)
	b, f.Flags = readBufUint16(b)
	b, f.Method = readBufUint16(b)
	b, f.ModifiedTime = readBufUint16(b)
	b, f.ModifiedDate = readBufUint16(b)
	b, f.CRC32 = readBufUint32(b)
	b, f.CompressedSize = readBufUint32(b)
	b, f.UncompressedSize = readBufUint32(b)
	f.CompressedSize64 = uint64(f.CompressedSize)
	f.UncompressedSize64 = uint64(f.UncompressedSize)
	var fnLen, exLen, cmLen uint16
	_ = fnLen
	_ = exLen
	_ = cmLen
	b, fnLen = readBufUint16(b)
	b, exLen = readBufUint16(b)
	b, cmLen = readBufUint16(b)
	filenameLen := int32(fnLen)
	_ = filenameLen
	extraLen := int32(exLen)
	_ = extraLen
	commentLen := int32(cmLen)
	_ = commentLen
	b = moxierun.Reslice(b, int32(4), int32(len(b)))
	b, f.ExternalAttrs = readBufUint32(b)
	var hdrOff uint32
	_ = hdrOff
	b, hdrOff = readBufUint32(b)
	f.headerOffset = int64(hdrOff)
	d := make([]byte, filenameLen+extraLen+commentLen)
	_ = d
	if _, err := io.ReadFull(r, d); err != nil {
		return err
	}
	f.Name = moxierun.Reslice(d, int32(0), int32(filenameLen))
	f.Extra = moxierun.Reslice(d, int32(filenameLen), int32(filenameLen+extraLen))
	f.Comment = moxierun.Reslice(d, int32(filenameLen+extraLen), int32(len(d)))

	utf8Valid1, utf8Require1 := detectUTF8(f.Name)
	_ = utf8Valid1
	_ = utf8Require1
	utf8Valid2, utf8Require2 := detectUTF8(f.Comment)
	_ = utf8Valid2
	_ = utf8Require2
	switch {
	case !utf8Valid1 || !utf8Valid2:

		f.NonUTF8 = true
	case !utf8Require1 && !utf8Require2:

		f.NonUTF8 = false
	default:

		f.NonUTF8 = f.Flags&0x800 == 0
	}
	needUSize := f.UncompressedSize == ^uint32(0)
	_ = needUSize
	needCSize := f.CompressedSize == ^uint32(0)
	_ = needCSize
	needHeaderOffset := f.headerOffset == int64(^uint32(0))
	_ = needHeaderOffset

	var modified time.Time
	_ = modified
parseExtras:
	for extra := f.Extra; int32(len(extra)) >= 4; {

		var fieldTag, fieldSizeU uint16
		_ = fieldTag
		_ = fieldSizeU
		extra, fieldTag = readBufUint16(extra)
		extra, fieldSizeU = readBufUint16(extra)
		fieldSize := int32(fieldSizeU)
		_ = fieldSize
		if int32(len(extra)) < fieldSize {
			break
		}
		var fieldBuf []byte
		_ = fieldBuf
		fieldBuf, extra = readBufSub(extra, fieldSize)
		switch fieldTag {
		case zip64ExtraID:
			f.zip64 = true

			if needUSize {
				needUSize = false
				if int32(len(fieldBuf)) < 8 {
					return ErrFormat
				}
				fieldBuf, f.UncompressedSize64 = readBufUint64(fieldBuf)
			}
			if needCSize {
				needCSize = false
				if int32(len(fieldBuf)) < 8 {
					return ErrFormat
				}
				fieldBuf, f.CompressedSize64 = readBufUint64(fieldBuf)
			}
			if needHeaderOffset {
				needHeaderOffset = false
				if int32(len(fieldBuf)) < 8 {
					return ErrFormat
				}
				var zoff uint64
				_ = zoff
				fieldBuf, zoff = readBufUint64(fieldBuf)
				f.headerOffset = int64(zoff)
			}
		case ntfsExtraID:
			if int32(len(fieldBuf)) < 4 {
				continue parseExtras
			}
			fieldBuf, _ = readBufUint32(fieldBuf)
			for int32(len(fieldBuf)) >= 4 {

				var attrTag, attrSizeU uint16
				_ = attrTag
				_ = attrSizeU
				fieldBuf, attrTag = readBufUint16(fieldBuf)
				fieldBuf, attrSizeU = readBufUint16(fieldBuf)
				attrSize := int32(attrSizeU)
				_ = attrSize
				if int32(len(fieldBuf)) < attrSize {
					continue parseExtras
				}
				var attrBuf []byte
				_ = attrBuf
				attrBuf, fieldBuf = readBufSub(fieldBuf, attrSize)
				if attrTag != 1 || attrSize != 24 {
					continue
				}
				var ticksPerSecond int64 = 10000000
				_ = ticksPerSecond
				var tsU uint64
				_ = tsU
				attrBuf, tsU = readBufUint64(attrBuf)
				ts := int64(tsU)
				_ = ts
				secs := ts / ticksPerSecond
				_ = secs
				nsecs := (1000000000 / ticksPerSecond) * (ts % ticksPerSecond)
				_ = nsecs
				epoch := time.Date(1601, time.January, 1, 0, 0, 0, 0, time.UTC())
				_ = epoch
				modified = time.Unix(epoch.Unix()+secs, nsecs)
			}
		case unixExtraID, infoZipUnixExtraID:
			if int32(len(fieldBuf)) < 8 {
				continue parseExtras
			}
			fieldBuf, _ = readBufUint32(fieldBuf)
			var unixTS uint32
			fieldBuf, unixTS = readBufUint32(fieldBuf)
			uts := int64(unixTS)
			modified = time.Unix(uts, 0)
		case extTimeExtraID:
			if int32(len(fieldBuf)) < 5 {
				continue parseExtras
			}
			var tflags uint8
			fieldBuf, tflags = readBufUint8(fieldBuf)
			if tflags&1 == 0 {
				continue parseExtras
			}
			var extTS uint32
			fieldBuf, extTS = readBufUint32(fieldBuf)
			ets := int64(extTS)
			modified = time.Unix(ets, 0)
		}
	}
	msdosModified := msDosTimeToTime(f.ModifiedDate, f.ModifiedTime)
	_ = msdosModified
	f.Modified = msdosModified
	if !modified.IsZero() {
		f.Modified = modified.UTC()

		if f.ModifiedTime != 0 || f.ModifiedDate != 0 {
			f.Modified = modified.In(timeZone(msdosModified.Sub(modified)))
		}
	}

	_ = needUSize
	if needCSize || needHeaderOffset {
		return ErrFormat
	}
	return nil
}

func readDataDescriptor(r io.Reader, f *File) (oerr error) {
	buf := make([]byte, dataDescriptorLen)
	_ = buf

	if _, err := io.ReadFullIntoN(r, buf, 0, 4); err != nil {
		return err
	}
	var off int32 = 0
	_ = off
	var maybeSig uint32
	_ = maybeSig
	_, maybeSig = readBufUint32(moxierun.Reslice(buf, int32(0), int32(4)))
	if maybeSig != dataDescriptorSignature {

		off += 4
	}
	if _, err := io.ReadFullIntoN(r, buf, off, 12-off); err != nil {
		return err
	}
	b := moxierun.Reslice(buf, int32(0), int32(12))
	_ = b
	var crc uint32
	_ = crc
	b, crc = readBufUint32(b)
	if crc != f.CRC32 {
		return ErrChecksum
	}

	return nil
}

func readDirectoryEnd(r io.ReaderAt, size int64) (dir *directoryEnd, baseOffset int64, err error) {

	var buf []byte
	_ = buf
	var directoryEndOffset int64
	_ = directoryEndOffset
	for __moxie_i, bLen := range []int64{1024, 65 * 1024} {
		_ = __moxie_i
		_ = bLen
		var i int32 = int32(__moxie_i)
		_ = i
		if bLen > size {
			bLen = size
		}
		buf = make([]byte, int32(bLen))
		if _, rerr := r.ReadAt(buf, size-bLen); rerr != nil && rerr != io.EOF {
			return nil, 0, rerr
		}
		if p := findSignatureInBlock(buf); p >= 0 {
			buf = moxierun.Reslice(buf, int32(p), int32(len(buf)))
			directoryEndOffset = size - bLen + int64(p)
			break
		}
		if i == 1 || bLen == size {
			return nil, 0, ErrFormat
		}
	}

	b := moxierun.Reslice(buf, int32(4), int32(len(buf)))
	_ = b
	var du16a, du16b, du16c, du16d uint16
	_ = du16a
	_ = du16b
	_ = du16c
	_ = du16d
	b, du16a = readBufUint16(b)
	b, du16b = readBufUint16(b)
	b, du16c = readBufUint16(b)
	b, du16d = readBufUint16(b)
	var du32a, du32b uint32
	_ = du32a
	_ = du32b
	b, du32a = readBufUint32(b)
	b, du32b = readBufUint32(b)
	var dcmLen uint16
	_ = dcmLen
	b, dcmLen = readBufUint16(b)
	d := &directoryEnd{diskNbr: uint32(du16a), dirDiskNbr: uint32(du16b), dirRecordsThisDisk: uint64(du16c), directoryRecords: uint64(du16d), directorySize: uint64(du32a), directoryOffset: uint64(du32b), commentLen: dcmLen}
	_ = d
	l := int32(d.commentLen)
	_ = l
	if l > int32(len(b)) {
		return nil, 0, errors.New(moxierun.Lit("zip: invalid comment length"))
	}
	d.comment = moxierun.Reslice(b, int32(0), int32(l))

	if d.directoryRecords == 0xffff || d.directorySize == 0xffff || d.directoryOffset == 0xffffffff {
		p64, zerr := findDirectory64End(r, directoryEndOffset)
		_ = p64
		_ = zerr
		if zerr == nil && p64 >= 0 {
			directoryEndOffset = p64
			zerr = readDirectory64End(r, p64, d)
		}
		if zerr != nil {
			return nil, 0, zerr
		}
	}
	maxInt64 := uint64(1<<63 - 1)
	_ = maxInt64
	if d.directorySize > maxInt64 || d.directoryOffset > maxInt64 {
		return nil, 0, ErrFormat
	}
	baseOffset = directoryEndOffset - int64(d.directorySize) - int64(d.directoryOffset)

	if o := baseOffset + int64(d.directoryOffset); o < 0 || o >= size {
		return nil, 0, ErrFormat
	}

	if baseOffset > 0 {
		off := int64(d.directoryOffset)
		_ = off
		rs := io.NewSectionReader(r, off, size-off)
		_ = rs
		if readDirectoryHeader(&File{}, rs) == nil {
			baseOffset = 0
		}
	}
	return d, baseOffset, nil
}

func findDirectory64End(r io.ReaderAt, directoryEndOffset int64) (off int64, oerr error) {
	locOffset := directoryEndOffset - int64(directory64LocLen)
	_ = locOffset
	if locOffset < 0 {
		return -1, nil
	}
	buf := make([]byte, directory64LocLen)
	_ = buf
	if _, err := r.ReadAt(buf, locOffset); err != nil {
		return -1, err
	}
	b := buf
	_ = b
	var sig uint32
	_ = sig
	b, sig = readBufUint32(b)
	if sig != directory64LocSignature {
		return -1, nil
	}
	var diskNo uint32
	_ = diskNo
	b, diskNo = readBufUint32(b)
	if diskNo != 0 {

		return -1, nil
	}
	var p uint64
	_ = p
	b, p = readBufUint64(b)
	var totalDisks uint32
	_ = totalDisks
	b, totalDisks = readBufUint32(b)
	if totalDisks != 1 {

		return -1, nil
	}
	return int64(p), nil
}

func readDirectory64End(r io.ReaderAt, offset int64, d *directoryEnd) (err error) {
	buf := make([]byte, directory64EndLen)
	_ = buf
	if _, rerr := r.ReadAt(buf, offset); rerr != nil {
		return rerr
	}
	b := buf
	_ = b
	var sig uint32
	_ = sig
	b, sig = readBufUint32(b)
	if sig != directory64EndSignature {
		return ErrFormat
	}
	b = moxierun.Reslice(b, int32(12), int32(len(b)))
	b, d.diskNbr = readBufUint32(b)
	b, d.dirDiskNbr = readBufUint32(b)
	b, d.dirRecordsThisDisk = readBufUint64(b)
	b, d.directoryRecords = readBufUint64(b)
	b, d.directorySize = readBufUint64(b)
	b, d.directoryOffset = readBufUint64(b)
	return nil
}

func findSignatureInBlock(b []byte) (pos int32) {
	for i := int32(int32(len(b)) - directoryEndLen); i >= 0; i-- {

		if b[i] == 'P' && b[i+1] == 'K' && b[i+2] == 0x05 && b[i+3] == 0x06 {

			n := int32(b[i+directoryEndLen-2]) | int32(b[i+directoryEndLen-1])<<8
			_ = n
			if n+directoryEndLen+i > int32(len(b)) {

				return -1
			}
			return i
		}
	}
	return -1
}

func readBufUint8(b []byte) (rest []byte, v uint8) {
	v = b[0]
	rest = moxierun.Reslice(b, int32(1), int32(len(b)))
	return rest, v
}

func readBufUint16(b []byte) (rest []byte, v uint16) {
	v = func() uint16 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint16(b)
	}()
	rest = moxierun.Reslice(b, int32(2), int32(len(b)))
	return rest, v
}

func readBufUint32(b []byte) (rest []byte, v uint32) {
	v = func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(b)
	}()
	rest = moxierun.Reslice(b, int32(4), int32(len(b)))
	return rest, v
}

func readBufUint64(b []byte) (rest []byte, v uint64) {
	v = func() uint64 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint64(b)
	}()
	rest = moxierun.Reslice(b, int32(8), int32(len(b)))
	return rest, v
}

func readBufSub(b []byte, n int32) (sub []byte, rest []byte) {
	sub = moxierun.Reslice(b, int32(0), int32(n))
	rest = moxierun.Reslice(b, int32(n), int32(len(b)))
	return sub, rest
}

type fileListEntry struct {
	name  []byte
	file  *File
	isDir bool
	isDup bool
}

type fileInfoDirEntry interface {
	fs.FileInfo
	fs.DirEntry
}

func (f *fileListEntry) stat() (fde fileInfoDirEntry, oerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).stat called on nil"))
	}
	if f.isDup {
		return nil, errors.New(moxierun.Concat([]byte(f.name), moxierun.Lit(": duplicate entries in zip file")))
	}
	if !f.isDir {
		return &headerFileInfo{&f.file.FileHeader}, nil
	}
	return f, nil
}

func (f *fileListEntry) Name() (name []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).Name called on nil"))
	}
	_, elem, _ := split(f.name)
	_ = elem
	return []byte(elem)
}

func (f *fileListEntry) Size() (n int64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).Size called on nil"))
	}
	return 0
}

func (f *fileListEntry) Mode() (mode fs.FileMode) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).Mode called on nil"))
	}
	return fs.ModeDir | 0555
}

func (f *fileListEntry) Type() (mode fs.FileMode) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).Type called on nil"))
	}
	return fs.ModeDir
}

func (f *fileListEntry) IsDir() (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).IsDir called on nil"))
	}
	return true
}

func (f *fileListEntry) Sys() (p unsafe.Pointer) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).Sys called on nil"))
	}
	return nil
}

func (f *fileListEntry) ModTime() (t time.Time) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).ModTime called on nil"))
	}
	if f.file == nil {
		return time.Time{}
	}
	return f.file.FileHeader.Modified.UTC()
}

func (f *fileListEntry) Info() (out fs.FileInfo, oerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).Info called on nil"))
	}
	return f, nil
}

func (f *fileListEntry) String() (s string) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileListEntry).String called on nil"))
	}
	return string(fs.FormatDirEntry(f))
}

func toValidName(name []byte) (out []byte) {
	name = bytes.ReplaceAll([]byte(name), moxierun.Lit(`\`), moxierun.Lit(`/`))
	p := path.Clean(name)
	_ = p
	p = bytes.TrimPrefix(p, moxierun.Lit("/"))

	off := int32(0)
	_ = off
	for off+3 <= int32(len(p)) && p[off] == '.' && p[off+1] == '.' && p[off+2] == '/' {
		off += 3
	}
	if off > 0 {
		p = moxierun.Reslice(p, int32(off), int32(len(p)))
	}
	return []byte(p)
}

func (r *Reader) initFileList() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Reader).initFileList called on nil"))
	}
	if !r.fileListDone {
		r.fileListDone = true

		r.fileList = make([]fileListEntry, 0, int32(len(r.File)))

		files := map[string]int32{}
		_ = files
		knownDirs := map[string]int32{}
		_ = knownDirs

		dirs := map[string]bool{}
		_ = dirs

		var isDir bool
		_ = isDir
		var name []byte
		_ = name
		var newIdx int32
		_ = newIdx
		var entry fileListEntry
		_ = entry
		for _, file := range r.File {
			_ = file
			isDir = int32(len(file.Name)) > 0 && file.Name[int32(len(file.Name))-1] == '/'
			name = []byte(toValidName(file.Name))
			if int32(len(name)) == 0 {
				continue
			}
			if idx, ok := files[string(name)]; ok {
				r.fileList[idx].isDup = true
				continue
			}
			if idx, ok := knownDirs[string(name)]; ok {
				r.fileList[idx].isDup = true
				continue
			}
			for dir := path.Dir(name); !moxierun.BytesEqual(dir, moxierun.Lit(".")); dir = path.Dir(dir) {
				dirs[string(dir)] = true
			}
			newIdx = int32(len(r.fileList))
			entry = fileListEntry{name: []byte(name), file: file, isDir: isDir}
			r.fileList = moxierun.Push(r.fileList, entry)
			if isDir {
				knownDirs[string(name)] = newIdx
			} else {
				files[string(name)] = newIdx
			}
		}
		for _, dir := range moxierun.SortedKeys(dirs) {
			_ = dir
			if _, ok := knownDirs[string(dir)]; !ok {
				if idx, okay := files[string(dir)]; okay {
					r.fileList[idx].isDup = true
				} else {
					entry = fileListEntry{name: []byte(dir), file: nil, isDir: true}
					r.fileList = moxierun.Push(r.fileList, entry)
				}
			}
		}

		slices.SortFunc(r.fileList, func(a fileListEntry, b fileListEntry) int32 {
			return fileEntryCompare(a.name, b.name)
		})
	}
}

func fileEntryCompare(x []byte, y []byte) (r int32) {
	xdir, xelem, _ := split(x)
	_ = xdir
	_ = xelem
	ydir, yelem, _ := split(y)
	_ = ydir
	_ = yelem
	if !moxierun.BytesEqual([]byte(xdir), []byte(ydir)) {
		return bytes.Compare([]byte(xdir), []byte(ydir))
	}
	return bytes.Compare([]byte(xelem), []byte(yelem))
}

func (r *Reader) Open(name []byte) (out fs.File, oerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Reader).Open called on nil"))
	}
	r.initFileList()
	if !fs.ValidPath([]byte(name)) {
		return nil, &fs.PathError{Op: moxierun.Lit("open"), Path: []byte(name), Err: fs.ErrInvalid}
	}
	e := r.openLookup(name)
	_ = e
	if e == nil {
		return nil, &fs.PathError{Op: moxierun.Lit("open"), Path: []byte(name), Err: fs.ErrNotExist}
	}
	if e.isDir {
		return &openDir{e, r.openReadDir(name), 0}, nil
	}
	rc, err := e.file.Open()
	_ = rc
	_ = err
	if err != nil {
		return nil, err
	}
	return moxierun.Clone(rc.(fs.File)), nil
}

func split(name []byte) (dir []byte, elem []byte, isDir bool) {
	name, isDir = bytes.CutSuffix([]byte(name), moxierun.Lit("/"))
	i := bytes.LastIndexByte([]byte(name), '/')
	_ = i
	if i < 0 {
		return moxierun.Lit("."), []byte(name), isDir
	}
	return []byte(name[:i]), []byte(name[i+1:]), isDir
}

func _dotFile() (fle *fileListEntry) {
	return &fileListEntry{name: moxierun.Lit("./"), isDir: true}
}

func (r *Reader) openLookup(name []byte) (out *fileListEntry) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Reader).openLookup called on nil"))
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit(".")) {
		return _dotFile()
	}
	dir, elem, _ := split(name)
	_ = dir
	_ = elem
	files := r.fileList
	_ = files
	lo := int32(0)
	_ = lo
	var hi int32 = int32(len(files))
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		idir, ielem, _ := split(files[mid].name)
		_ = idir
		_ = ielem
		c := bytes.Compare([]byte(idir), []byte(dir))
		_ = c
		if c == 0 {
			c = bytes.Compare([]byte(ielem), []byte(elem))
		}
		if c < 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	i := lo
	_ = i
	if i < int32(len(files)) {
		fname := []byte(files[i].name)
		_ = fname
		if moxierun.BytesEqual([]byte(fname), []byte(name)) || int32(len(fname)) == int32(len(name))+1 && fname[int32(len(name))] == '/' && moxierun.BytesEqual([]byte(fname[:int32(len(name))]), []byte(name)) {
			return &files[i]
		}
	}
	return nil
}

func (r *Reader) openReadDir(dir []byte) (out []fileListEntry) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Reader).openReadDir called on nil"))
	}
	files := r.fileList
	_ = files
	i, _ := slices.BinarySearchFunc(files, dir, func(a fileListEntry, dir []byte) int32 {
		idir, _, _ := split(a.name)
		_ = idir
		if !moxierun.BytesEqual([]byte(dir), []byte(idir)) {
			return bytes.Compare([]byte(idir), []byte(dir))
		}

		return +1
	})
	_ = i
	j, _ := slices.BinarySearchFunc(files, dir, func(a fileListEntry, dir []byte) int32 {
		jdir, _, _ := split(a.name)
		_ = jdir
		if !moxierun.BytesEqual([]byte(dir), []byte(jdir)) {
			return bytes.Compare([]byte(jdir), []byte(dir))
		}

		return -1
	})
	_ = j
	return moxierun.Reslice(files, int32(i), int32(j))
}

type openDir struct {
	e      *fileListEntry
	files  []fileListEntry
	offset int32
}

func (d *openDir) Close() (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*openDir).Close called on nil"))
	}
	return nil
}

func (d *openDir) Stat() (out fs.FileInfo, oerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*openDir).Stat called on nil"))
	}
	return d.e.stat()
}

func (d *openDir) Read(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*openDir).Read called on nil"))
	}
	return 0, &fs.PathError{Op: moxierun.Lit("read"), Path: []byte(d.e.name), Err: errors.New(moxierun.Lit("is a directory"))}
}

func (d *openDir) ReadDir(count int32) (out []fs.DirEntry, oerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*openDir).ReadDir called on nil"))
	}
	var n int32 = int32(len(d.files)) - d.offset
	_ = n
	if count > 0 && n > count {
		n = count
	}
	if n == 0 {
		if count <= 0 {
			return nil, nil
		}
		return nil, io.EOF
	}
	list := make([]fs.DirEntry, n)
	_ = list

	var s fileInfoDirEntry
	_ = s
	var err error
	_ = err
	for __moxie_i := range list {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s, err = d.files[d.offset+i].stat()
		if err != nil {
			return nil, err
		} else if moxierun.BytesEqual([]byte(s.Name()), moxierun.Lit(".")) || !fs.ValidPath([]byte(s.Name())) {
			return nil, &fs.PathError{Op: moxierun.Lit("readdir"), Path: []byte(d.e.name), Err: fmt.Errorf(moxierun.Lit("invalid file name: %v"), d.files[d.offset+i].name)}
		}
		list[i] = s
	}
	d.offset += n
	return moxierun.Clone(list), nil
}

var ErrAlgorithm error

var ErrChecksum error

var ErrFormat error

var ErrInsecurePath error

var errLongExtra error

var errLongName error

func init() {
	ErrFormat = errors.New(moxierun.Lit("zip: not a valid zip file"))
	ErrAlgorithm = errors.New(moxierun.Lit("zip: unsupported compression algorithm"))
	ErrChecksum = errors.New(moxierun.Lit("zip: checksum error"))
	ErrInsecurePath = errors.New(moxierun.Lit("zip: insecure file path"))
	errLongName = errors.New(moxierun.Lit("zip: FileHeader.Name too long"))
	errLongExtra = errors.New(moxierun.Lit("zip: FileHeader.Extra too long"))
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ReadCloser) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v File) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dirReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v checksumReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v openDir) String() string {
	return string(moxierun.Render(v))
}
