package zip

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/hash/crc32"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/path"
	"moxieout/unicode/utf8"
)

type Writer struct {
	cw                      *countWriter
	dir                     []*header
	last                    *fileWriter
	closed                  bool
	compressors             map[uint16]Compressor
	comment                 []byte
	cc                      *crc32.CRC32
	testHookCloseSizeOffset func(size uint64, offset uint64)
}

type header struct {
	*FileHeader
	offset uint64
	raw    bool
}

func ownFileHeader(fh *FileHeader) (r *FileHeader) {
	c := *fh
	_ = c
	r = &c
	return r
}

func NewWriter(w io.Writer) (zw *Writer) {
	return &Writer{cw: &countWriter{w: bufio.NewWriter(w)}, cc: crc32.NewCRC32()}
}

func (w *Writer) SetOffset(n int64) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).SetOffset called on nil"))
	}
	if w.cw.count != 0 {
		moxierun.Fatal(moxierun.Lit("zip: SetOffset called after data was written"))
	}
	w.cw.count = n
}

func (w *Writer) Flush() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).Flush called on nil"))
	}
	return func() error {
		__moxie_recv := w.cw.w.(*bufio.Writer)
		_ = __moxie_recv
		return __moxie_recv.Flush()
	}()
}

func (w *Writer) SetComment(comment []byte) (oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).SetComment called on nil"))
	}
	if int32(len(comment)) > int32(uint16max) {
		return errors.New(moxierun.Lit("zip: Writer.Comment too long"))
	}
	w.comment = []byte(comment)
	return nil
}

func (w *Writer) Close() (oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).Close called on nil"))
	}
	if w.last != nil && !w.last.closed {
		if err := w.last.close(); err != nil {
			return err
		}
		w.last = nil
	}
	if w.closed {
		return errors.New(moxierun.Lit("zip: writer closed twice"))
	}
	w.closed = true

	start := w.cw.count
	_ = start

	hdrBuf := make([]byte, directoryHeaderLen)
	_ = hdrBuf
	var hdrB []byte
	_ = hdrB
	zipBuf := make([]byte, 28)
	_ = zipBuf
	var zipB []byte
	_ = zipB
	for _, h := range w.dir {
		_ = h
		hdrB = hdrBuf
		hdrB = writeBufUint32(hdrB, uint32(directoryHeaderSignature))
		hdrB = writeBufUint16(hdrB, h.CreatorVersion)
		hdrB = writeBufUint16(hdrB, h.ReaderVersion)
		hdrB = writeBufUint16(hdrB, h.Flags)
		hdrB = writeBufUint16(hdrB, h.Method)
		hdrB = writeBufUint16(hdrB, h.ModifiedTime)
		hdrB = writeBufUint16(hdrB, h.ModifiedDate)
		hdrB = writeBufUint32(hdrB, h.CRC32)
		if h.isZip64() || h.offset >= uint64(uint32max) {

			hdrB = writeBufUint32(hdrB, uint32max)
			hdrB = writeBufUint32(hdrB, uint32max)

			zipB = zipBuf
			zipB = writeBufUint16(zipB, zip64ExtraID)
			zipB = writeBufUint16(zipB, 24)
			zipB = writeBufUint64(zipB, h.UncompressedSize64)
			zipB = writeBufUint64(zipB, h.CompressedSize64)
			zipB = writeBufUint64(zipB, h.offset)
			h.Extra = moxierun.Push(h.Extra, zipBuf...)
		} else {
			hdrB = writeBufUint32(hdrB, h.CompressedSize)
			hdrB = writeBufUint32(hdrB, h.UncompressedSize)
		}
		hdrB = writeBufUint16(hdrB, uint16(int32(len(h.Name))))
		hdrB = writeBufUint16(hdrB, uint16(int32(len(h.Extra))))
		hdrB = writeBufUint16(hdrB, uint16(int32(len(h.Comment))))
		hdrB = moxierun.Reslice(hdrB, int32(4), int32(len(hdrB)))
		hdrB = writeBufUint32(hdrB, h.ExternalAttrs)
		if h.offset > uint64(uint32max) {
			hdrB = writeBufUint32(hdrB, uint32max)
		} else {
			hdrB = writeBufUint32(hdrB, uint32(h.offset))
		}
		if _, err := w.cw.Write(hdrBuf); err != nil {
			return err
		}
		if _, err := io.WriteString(w.cw, h.Name); err != nil {
			return err
		}
		if _, err := w.cw.Write(h.Extra); err != nil {
			return err
		}
		if _, err := io.WriteString(w.cw, h.Comment); err != nil {
			return err
		}
	}
	end := w.cw.count
	_ = end
	records := uint64(int32(len(w.dir)))
	_ = records
	size := uint64(end - start)
	_ = size
	offset := uint64(start)
	_ = offset
	if f := w.testHookCloseSizeOffset; f != nil {
		f(size, offset)
	}
	if records >= uint64(uint16max) || size >= uint64(uint32max) || offset >= uint64(uint32max) {
		zbuf := make([]byte, directory64EndLen+directory64LocLen)
		_ = zbuf
		zb := zbuf
		_ = zb

		zb = writeBufUint32(zb, directory64EndSignature)
		zb = writeBufUint64(zb, uint64(directory64EndLen-12))
		zb = writeBufUint16(zb, zipVersion45)
		zb = writeBufUint16(zb, zipVersion45)
		zb = writeBufUint32(zb, 0)
		zb = writeBufUint32(zb, 0)
		zb = writeBufUint64(zb, records)
		zb = writeBufUint64(zb, records)
		zb = writeBufUint64(zb, size)
		zb = writeBufUint64(zb, offset)

		zb = writeBufUint32(zb, directory64LocSignature)
		zb = writeBufUint32(zb, 0)
		zb = writeBufUint64(zb, uint64(end))
		zb = writeBufUint32(zb, 1)
		if _, err := w.cw.Write(zbuf); err != nil {
			return err
		}

		records = uint64(uint16max)
		size = uint64(uint32max)
		offset = uint64(uint32max)
	}

	buf := make([]byte, directoryEndLen)
	_ = buf
	b := buf
	_ = b
	b = writeBufUint32(b, uint32(directoryEndSignature))
	b = moxierun.Reslice(b, int32(4), int32(len(b)))
	b = writeBufUint16(b, uint16(records))
	b = writeBufUint16(b, uint16(records))
	b = writeBufUint32(b, uint32(size))
	b = writeBufUint32(b, uint32(offset))
	b = writeBufUint16(b, uint16(int32(len(w.comment))))
	if _, err := w.cw.Write(buf); err != nil {
		return err
	}
	if _, err := io.WriteString(w.cw, []byte(w.comment)); err != nil {
		return err
	}
	return func() error {
		__moxie_recv := w.cw.w.(*bufio.Writer)
		_ = __moxie_recv
		return __moxie_recv.Flush()
	}()
}

func (w *Writer) Create(name []byte) (out io.Writer, oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).Create called on nil"))
	}
	fh := &FileHeader{Name: []byte(name), Method: Deflate}
	_ = fh
	return w.CreateHeader(fh)
}

func detectUTF8(s []byte) (valid bool, require bool) {
	for i := int32(0); i < int32(len(s)); {
		r, size := utf8.DecodeRuneInString([]byte(s[i:]))
		_ = r
		_ = size
		i += size

		if r < 0x20 || r > 0x7d || r == 0x5c {
			if !utf8.ValidRune(r) || (r == utf8.RuneError && size == 1) {
				return false, false
			}
			require = true
		}
	}
	return true, require
}

func (w *Writer) prepare(fh *FileHeader) (oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).prepare called on nil"))
	}
	if w.last != nil && !w.last.closed {
		if err := w.last.close(); err != nil {
			return err
		}
	}

	return nil
}

func (w *Writer) CreateHeader(fh *FileHeader) (out io.Writer, oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).CreateHeader called on nil"))
	}
	if err := w.prepare(fh); err != nil {
		return nil, err
	}
	fh = ownFileHeader(fh)

	utf8Valid1, utf8Require1 := detectUTF8(fh.Name)
	_ = utf8Valid1
	_ = utf8Require1
	utf8Valid2, utf8Require2 := detectUTF8(fh.Comment)
	_ = utf8Valid2
	_ = utf8Require2
	switch {
	case fh.NonUTF8:
		fh.Flags &^= 0x800
	case (utf8Require1 || utf8Require2) && (utf8Valid1 && utf8Valid2):
		fh.Flags |= 0x800
	}
	fh.CreatorVersion = fh.CreatorVersion&0xff00 | zipVersion20
	fh.ReaderVersion = zipVersion20

	if !fh.Modified.IsZero() {

		fh.ModifiedDate, fh.ModifiedTime = timeToMsDosTime(fh.Modified)

		mbuf := make([]byte, 9)
		_ = mbuf
		mt := uint32(fh.Modified.Unix())
		_ = mt
		eb := mbuf
		_ = eb
		eb = writeBufUint16(eb, extTimeExtraID)
		eb = writeBufUint16(eb, 5)
		eb = writeBufUint8(eb, 1)
		eb = writeBufUint32(eb, mt)
		fh.Extra = moxierun.Push(fh.Extra, mbuf...)
	}
	var (
		ow io.Writer
		fw *fileWriter
	)
	_ = ow
	_ = fw

	h := &header{FileHeader: fh, offset: uint64(w.cw.count)}
	_ = h
	if bytes.HasSuffix(fh.Name, moxierun.Lit("/")) {

		fh.Method = Store
		fh.Flags &^= 0x8

		fh.CompressedSize = 0
		fh.CompressedSize64 = 0
		fh.UncompressedSize = 0
		fh.UncompressedSize64 = 0
		ow = &dirWriter{}
	} else {
		fh.Flags |= 0x8
		fw = &fileWriter{zipw: w.cw, compCount: &countWriter{w: w.cw}, crc32: w.cc.NewIEEE()}
		comp := w.compressor(fh.Method)
		_ = comp
		if comp == nil {
			return nil, ErrAlgorithm
		}
		var err error
		_ = err
		fw.comp, err = comp(fw.compCount)
		if err != nil {
			return nil, err
		}
		fw.rawCount = &countWriter{w: fw.comp}
		fw.header = h
		ow = fw
	}
	w.dir = moxierun.Push(w.dir, h)
	if err := writeHeader(w.cw, h); err != nil {
		return nil, err
	}

	w.last = fw
	return moxierun.Clone(ow), nil
}

func writeHeader(w io.Writer, h *header) (oerr error) {
	var maxUint16 int32 = 1<<16 - 1
	_ = maxUint16
	if int32(len(h.Name)) > maxUint16 {
		return errLongName
	}
	if int32(len(h.Extra)) > maxUint16 {
		return errLongExtra
	}
	buf := make([]byte, fileHeaderLen)
	_ = buf
	b := buf
	_ = b
	b = writeBufUint32(b, uint32(fileHeaderSignature))
	b = writeBufUint16(b, h.ReaderVersion)
	b = writeBufUint16(b, h.Flags)
	b = writeBufUint16(b, h.Method)
	b = writeBufUint16(b, h.ModifiedTime)
	b = writeBufUint16(b, h.ModifiedDate)

	if h.raw && !h.hasDataDescriptor() {
		b = writeBufUint32(b, h.CRC32)
		b = writeBufUint32(b, uint32(min(h.CompressedSize64, uint64(uint32max))))
		b = writeBufUint32(b, uint32(min(h.UncompressedSize64, uint64(uint32max))))
	} else {

		b = writeBufUint32(b, 0)
		b = writeBufUint32(b, 0)
		b = writeBufUint32(b, 0)
	}
	b = writeBufUint16(b, uint16(int32(len(h.Name))))
	b = writeBufUint16(b, uint16(int32(len(h.Extra))))
	if _, err := w.Write(buf); err != nil {
		return err
	}
	if _, err := io.WriteString(w, h.Name); err != nil {
		return err
	}
	_, oerr = w.Write(h.Extra)
	return oerr
}

func (w *Writer) CreateRaw(fh *FileHeader) (out io.Writer, oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).CreateRaw called on nil"))
	}
	if err := w.prepare(fh); err != nil {
		return nil, err
	}
	fh = ownFileHeader(fh)
	fh.CompressedSize = uint32(min(fh.CompressedSize64, uint64(uint32max)))
	fh.UncompressedSize = uint32(min(fh.UncompressedSize64, uint64(uint32max)))
	h := &header{FileHeader: fh, offset: uint64(w.cw.count), raw: true}
	_ = h
	w.dir = moxierun.Push(w.dir, h)
	if err := writeHeader(w.cw, h); err != nil {
		return nil, err
	}
	if bytes.HasSuffix(fh.Name, moxierun.Lit("/")) {
		w.last = nil
		return &dirWriter{}, nil
	}
	fw := &fileWriter{header: h, zipw: w.cw}
	_ = fw
	w.last = fw
	return fw, nil
}

func (w *Writer) Copy(f *File) (oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).Copy called on nil"))
	}
	r, err := f.OpenRaw()
	_ = r
	_ = err
	if err != nil {
		return err
	}

	fh := f.FileHeader
	_ = fh
	fw, err := w.CreateRaw(&fh)
	_ = fw
	_ = err
	if err != nil {
		return err
	}
	_, err = io.Copy(fw, r)
	return err
}

func (w *Writer) RegisterCompressor(method uint16, comp Compressor) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).RegisterCompressor called on nil"))
	}
	if w.compressors == nil {
		w.compressors = map[uint16]Compressor{}
	}
	w.compressors[method] = comp
}

type fsWalker struct {
	w    *Writer
	fsys fs.FS
}

func (fw *fsWalker) addDir(dir []byte) (oerr error) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fsWalker).addDir called on nil"))
	}
	entries, derr := fs.ReadDir(fw.fsys, []byte(dir))
	_ = entries
	_ = derr
	if derr != nil {
		return derr
	}
	for _, d := range entries {
		_ = d
		name := path.Join(dir, d.Name())
		_ = name
		if err := fw.add(name, d); err != nil {
			return err
		}
		if d.IsDir() {
			if err := fw.addDir(name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (fw *fsWalker) add(name []byte, d fs.DirEntry) (oerr error) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fsWalker).add called on nil"))
	}
	info, derr := d.Info()
	_ = info
	_ = derr
	if derr != nil {
		return derr
	}
	m := info.Mode()
	_ = m
	if !d.IsDir() && !m.IsRegular() {
		return errors.New(moxierun.Lit("zip: cannot add non-regular file"))
	}
	h, herr := FileInfoHeader(info)
	_ = h
	_ = herr
	if herr != nil {
		return herr
	}
	h.Name = name
	if d.IsDir() {
		h.Name = moxierun.Concat([]byte(h.Name), moxierun.Lit("/"))
	}
	h.Method = Deflate
	fwOut, cerr := fw.w.CreateHeader(h)
	_ = fwOut
	_ = cerr
	if cerr != nil {
		return cerr
	}
	if d.IsDir() {
		return nil
	}
	f, ferr := fw.fsys.Open(name)
	_ = f
	_ = ferr
	if ferr != nil {
		return ferr
	}
	defer f.Close()
	_, ierr := io.Copy(fwOut, f)
	_ = ierr
	return ierr
}

func (w *Writer) AddFS(fsys fs.FS) (oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).AddFS called on nil"))
	}
	var fw fsWalker
	_ = fw
	fw.w = w
	fw.fsys = fsys
	return fw.addDir(moxierun.Lit("."))
}

func (w *Writer) compressor(method uint16) (comp Compressor) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*Writer).compressor called on nil"))
	}
	comp = w.compressors[method]
	if comp == nil {
		comp = compressor(method)
	}
	return comp
}

type dirWriter struct {
}

func (w dirWriter) Write(b []byte) (n int32, err error) {
	if int32(len(b)) == 0 {
		return 0, nil
	}
	return 0, errors.New(moxierun.Lit("zip: write to directory"))
}

type fileWriter struct {
	*header
	zipw      io.Writer
	rawCount  *countWriter
	comp      io.WriteCloser
	compCount *countWriter
	crc32     hash.Hash32
	closed    bool
}

func (w *fileWriter) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileWriter).Write called on nil"))
	}
	if w.closed {
		return 0, errors.New(moxierun.Lit("zip: write to closed file"))
	}
	if w.raw {
		return w.zipw.Write(p)
	}
	w.crc32.Write(p)
	return w.rawCount.Write(p)
}

func (w *fileWriter) close() (oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileWriter).close called on nil"))
	}
	if w.closed {
		return errors.New(moxierun.Lit("zip: file closed twice"))
	}
	w.closed = true
	if w.raw {
		return w.writeDataDescriptor()
	}
	if err := w.comp.Close(); err != nil {
		return err
	}

	fh := w.header.FileHeader
	_ = fh
	fh.CRC32 = w.crc32.Sum32()
	fh.CompressedSize64 = uint64(w.compCount.count)
	fh.UncompressedSize64 = uint64(w.rawCount.count)
	if fh.isZip64() {
		fh.CompressedSize = uint32max
		fh.UncompressedSize = uint32max
		fh.ReaderVersion = zipVersion45
	} else {
		fh.CompressedSize = uint32(fh.CompressedSize64)
		fh.UncompressedSize = uint32(fh.UncompressedSize64)
	}
	return w.writeDataDescriptor()
}

func (w *fileWriter) writeDataDescriptor() (oerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*fileWriter).writeDataDescriptor called on nil"))
	}
	if !w.hasDataDescriptor() {
		return nil
	}

	var buf []byte
	_ = buf
	if w.isZip64() {
		buf = make([]byte, dataDescriptor64Len)
	} else {
		buf = make([]byte, dataDescriptorLen)
	}
	b := buf
	_ = b
	b = writeBufUint32(b, dataDescriptorSignature)
	b = writeBufUint32(b, w.CRC32)
	if w.isZip64() {
		b = writeBufUint64(b, w.CompressedSize64)
		b = writeBufUint64(b, w.UncompressedSize64)
	} else {
		b = writeBufUint32(b, w.CompressedSize)
		b = writeBufUint32(b, w.UncompressedSize)
	}
	_, oerr = w.zipw.Write(buf)
	return oerr
}

type countWriter struct {
	w     io.Writer
	count int64
}

func (w *countWriter) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*countWriter).Write called on nil"))
	}
	n, err = w.w.Write(p)
	w.count += int64(n)
	return n, err
}

type nopCloser struct {
	io.Writer
}

func (w *nopCloser) Close() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*nopCloser).Close called on nil"))
	}
	return nil
}

func writeBufUint8(b []byte, v uint8) (rest []byte) {
	b[0] = v
	rest = moxierun.Reslice(b, int32(1), int32(len(b)))
	return
}

func writeBufUint16(b []byte, v uint16) (rest []byte) {
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint16(b, v)
	}()
	rest = moxierun.Reslice(b, int32(2), int32(len(b)))
	return
}

func writeBufUint32(b []byte, v uint32) (rest []byte) {
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32(b, v)
	}()
	rest = moxierun.Reslice(b, int32(4), int32(len(b)))
	return
}

func writeBufUint64(b []byte, v uint64) (rest []byte) {
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint64(b, v)
	}()
	rest = moxierun.Reslice(b, int32(8), int32(len(b)))
	return
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v header) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fsWalker) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dirWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fileWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v countWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nopCloser) String() string {
	return string(moxierun.Render(v))
}
