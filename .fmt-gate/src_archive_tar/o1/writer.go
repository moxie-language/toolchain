package tar

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/path"
	"moxieout/sort"
	"moxieout/time"
	"unsafe"
)

type Writer struct {
	w    io.Writer
	pad  int64
	curr fileWriter
	hdr  Header
	blk  block
	err  error
}

func NewWriter(w io.Writer) (out *Writer) {
	return &Writer{w: w, curr: &regFileWriter{w, 0}, blk: make(block, blockSize)}
}

type fileWriter interface {
	io.Writer
	fileState
	ReadFrom(io.Reader) (int64, error)
}

func (tw *Writer) Flush() (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).Flush called on nil"))
	}
	if tw.err != nil {
		return tw.err
	}
	if nb := tw.curr.logicalRemaining(); nb > 0 {
		return fmt.Errorf(moxierun.Lit("archive/tar: missed writing %d bytes"), nb)
	}
	if _, tw.err = tw.w.Write(moxierun.Reslice(_zeroBlock(), int32(0), int32(tw.pad))); tw.err != nil {
		return tw.err
	}
	tw.pad = 0
	return nil
}

func (tw *Writer) WriteHeader(hdr *Header) (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).WriteHeader called on nil"))
	}
	err := tw.Flush()
	_ = err
	if err != nil {
		return err
	}
	tw.hdr = *hdr

	if tw.hdr.Typeflag == TypeRegA {
		if bytes.HasSuffix(tw.hdr.Name, moxierun.Lit("/")) {
			tw.hdr.Typeflag = TypeDir
		} else {
			tw.hdr.Typeflag = TypeReg
		}
	}

	if tw.hdr.Format == FormatUnknown {
		tw.hdr.ModTime = tw.hdr.ModTime.Round(time.Second)
		tw.hdr.AccessTime = time.Time{}
		tw.hdr.ChangeTime = time.Time{}
	}
	var allowedFormats Format
	_ = allowedFormats
	var paxHdrs map[string][]byte
	_ = paxHdrs
	allowedFormats, paxHdrs, err = tw.hdr.allowedFormats()
	switch {
	case allowedFormats.has(FormatUSTAR):
		tw.err = tw.writeUSTARHeader(&tw.hdr)
		return tw.err
	case allowedFormats.has(FormatPAX):
		tw.err = tw.writePAXHeader(&tw.hdr, paxHdrs)
		return tw.err
	case allowedFormats.has(FormatGNU):
		tw.err = tw.writeGNUHeader(&tw.hdr)
		return tw.err
	default:
		return err
	}
	panic("moxie: unreachable")
}

func (tw *Writer) writeUSTARHeader(hdr *Header) (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).writeUSTARHeader called on nil"))
	}

	var namePrefix []byte
	_ = namePrefix
	if prefix, suffix, ok := splitUSTARPath(hdr.Name); ok {
		namePrefix, hdr.Name = prefix, suffix
	}

	var f formatter
	_ = f
	blk := tw.templateV7Plus(hdr, &f, false, false)
	_ = blk
	f.formatString(func() []byte {
		__moxie_recv := blk.toUSTAR()
		_ = __moxie_recv
		return __moxie_recv.prefix()
	}(), namePrefix)
	blk.setFormat(FormatUSTAR)
	if f.err != nil {
		return f.err
	}
	return tw.writeRawHeader(blk, hdr.Size, hdr.Typeflag)
}

func (tw *Writer) writePAXHeader(hdr *Header, paxHdrs map[string][]byte) (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).writePAXHeader called on nil"))
	}
	realName, realSize := hdr.Name, hdr.Size
	_ = realName
	_ = realSize

	_ = realSize

	isGlobal := hdr.Typeflag == TypeXGlobalHeader
	_ = isGlobal
	if int32(len(paxHdrs)) > 0 || isGlobal {

		var buf bytes.Buffer
		_ = buf

		keys := make([][]byte, 0, int32(len(paxHdrs)))
		_ = keys
		for _, k := range moxierun.SortedKeys(paxHdrs) {
			_ = k
			keys = moxierun.Push(keys, []byte(k))
		}
		sort.Strings(keys)
		for _, k := range keys {
			_ = k
			rec, err := formatPAXRecord(k, paxHdrs[string(k)])
			_ = rec
			_ = err
			if err != nil {
				return err
			}
			buf.WriteString([]byte(rec))
		}

		var name []byte
		_ = name
		var flag byte
		_ = flag
		if isGlobal {
			name = realName
			if int32(len(name)) == 0 {
				name = moxierun.Lit("GlobalHead.0.0")
			}
			flag = TypeXGlobalHeader
		} else {
			dir, file := path.Split(realName)
			_ = dir
			_ = file
			name = path.Join(dir, moxierun.Lit("PaxHeaders.0"), file)
			flag = TypeXHeader
		}
		data := buf.String()
		_ = data
		if int32(len(data)) > maxSpecialFileSize {
			return ErrFieldTooLong
		}
		if err := tw.writeRawFile(name, data, flag, FormatPAX); err != nil || isGlobal {
			return err
		}
	}

	var f formatter
	_ = f
	blk := tw.templateV7Plus(hdr, &f, true, false)
	_ = blk
	blk.setFormat(FormatPAX)
	if err := tw.writeRawHeader(blk, hdr.Size, hdr.Typeflag); err != nil {
		return err
	}

	return nil
}

func (tw *Writer) writeGNUHeader(hdr *Header) (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).writeGNUHeader called on nil"))
	}

	var longName = moxierun.Lit("././@LongLink")
	_ = longName
	if int32(len(hdr.Name)) > nameSize {
		data := moxierun.Concat([]byte(hdr.Name), moxierun.Lit("\x00"))
		_ = data
		if err := tw.writeRawFile(longName, data, TypeGNULongName, FormatGNU); err != nil {
			return err
		}
	}
	if int32(len(hdr.Linkname)) > nameSize {
		data := moxierun.Concat([]byte(hdr.Linkname), moxierun.Lit("\x00"))
		_ = data
		if err := tw.writeRawFile(longName, data, TypeGNULongLink, FormatGNU); err != nil {
			return err
		}
	}

	var f formatter
	_ = f
	var spd []sparseEntry
	_ = spd
	var spb []byte
	_ = spb
	blk := tw.templateV7Plus(hdr, &f, false, true)
	_ = blk
	if !hdr.AccessTime.IsZero() {
		f.formatNumeric(func() []byte {
			__moxie_recv := blk.toGNU()
			_ = __moxie_recv
			return __moxie_recv.accessTime()
		}(), hdr.AccessTime.Unix())
	}
	if !hdr.ChangeTime.IsZero() {
		f.formatNumeric(func() []byte {
			__moxie_recv := blk.toGNU()
			_ = __moxie_recv
			return __moxie_recv.changeTime()
		}(), hdr.ChangeTime.Unix())
	}

	blk.setFormat(FormatGNU)
	if err := tw.writeRawHeader(blk, hdr.Size, hdr.Typeflag); err != nil {
		return err
	}

	if int32(len(spd)) > 0 {

		if _, err := tw.w.Write(spb); err != nil {
			return err
		}
		tw.curr = &sparseFileWriter{tw.curr, spd, 0}
	}
	return nil
}

type (
	stringFormatter func([]byte, []byte)
	numberFormatter func([]byte, int64)
)

func (tw *Writer) templateV7Plus(hdr *Header, f *formatter, ascii bool, numeric bool) (out *block) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).templateV7Plus called on nil"))
	}
	tw.blk.reset()
	modTime := hdr.ModTime
	_ = modTime
	if modTime.IsZero() {
		modTime = time.Unix(0, 0)
	}
	v7 := tw.blk.toV7()
	_ = v7
	v7.typeFlag()[0] = hdr.Typeflag
	if ascii {
		f.formatStringASCII(v7.name(), hdr.Name)
		f.formatStringASCII(v7.linkName(), hdr.Linkname)
	} else {
		f.formatString(v7.name(), hdr.Name)
		f.formatString(v7.linkName(), hdr.Linkname)
	}
	if numeric {
		f.formatNumeric(v7.mode(), hdr.Mode)
		f.formatNumeric(v7.uid(), int64(hdr.Uid))
		f.formatNumeric(v7.gid(), int64(hdr.Gid))
		f.formatNumeric(v7.size(), hdr.Size)
		f.formatNumeric(v7.modTime(), modTime.Unix())
	} else {
		f.formatOctal(v7.mode(), hdr.Mode)
		f.formatOctal(v7.uid(), int64(hdr.Uid))
		f.formatOctal(v7.gid(), int64(hdr.Gid))
		f.formatOctal(v7.size(), hdr.Size)
		f.formatOctal(v7.modTime(), modTime.Unix())
	}
	ustar := tw.blk.toUSTAR()
	_ = ustar
	if ascii {
		f.formatStringASCII(ustar.userName(), hdr.Uname)
		f.formatStringASCII(ustar.groupName(), hdr.Gname)
	} else {
		f.formatString(ustar.userName(), hdr.Uname)
		f.formatString(ustar.groupName(), hdr.Gname)
	}
	if numeric {
		f.formatNumeric(ustar.devMajor(), hdr.Devmajor)
		f.formatNumeric(ustar.devMinor(), hdr.Devminor)
	} else {
		f.formatOctal(ustar.devMajor(), hdr.Devmajor)
		f.formatOctal(ustar.devMinor(), hdr.Devminor)
	}
	return &tw.blk
}

func (tw *Writer) writeRawFile(name []byte, data []byte, flag byte, format Format) (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).writeRawFile called on nil"))
	}
	tw.blk.reset()

	name = []byte(toASCII(name))
	if int32(len(name)) > nameSize {
		name = moxierun.Resize(name, nameSize)
	}
	name = bytes.TrimRight(name, moxierun.Lit("/"))
	var f formatter
	_ = f
	v7 := tw.blk.toV7()
	_ = v7
	v7.typeFlag()[0] = flag
	f.formatString(v7.name(), name)
	f.formatOctal(v7.mode(), 0)
	f.formatOctal(v7.uid(), 0)
	f.formatOctal(v7.gid(), 0)
	f.formatOctal(v7.size(), int64(int32(len(data))))
	f.formatOctal(v7.modTime(), 0)
	tw.blk.setFormat(format)
	if f.err != nil {
		return f.err
	}

	if err := tw.writeRawHeader(&tw.blk, int64(int32(len(data))), flag); err != nil {
		return err
	}
	_, cerr := io.WriteString(tw, data)
	_ = cerr
	return cerr
}

func (tw *Writer) writeRawHeader(blk *block, size int64, flag byte) (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).writeRawHeader called on nil"))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if _, err := tw.w.Write(unsafe.Slice(&(*blk)[0], blockSize)); err != nil {
		return err
	}
	if isHeaderOnlyType(flag) {
		size = 0
	}
	tw.curr = &regFileWriter{tw.w, size}
	tw.pad = blockPadding(size)
	return nil
}

type fsWalker struct {
	tw   *Writer
	fsys fs.FS
}

func (fw *fsWalker) addDir(dir []byte) (werr error) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*fsWalker).addDir called on nil"))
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

func (fw *fsWalker) add(name []byte, d fs.DirEntry) (werr error) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*fsWalker).add called on nil"))
	}
	info, derr := d.Info()
	_ = info
	_ = derr
	if derr != nil {
		return derr
	}
	linkTarget := moxierun.Lit("")
	_ = linkTarget
	if typ := d.Type(); typ == fs.ModeSymlink {
		var lerr error
		_ = lerr
		linkTarget, lerr = fs.ReadLink(fw.fsys, name)
		if lerr != nil {
			return lerr
		}
	} else if !typ.IsRegular() && typ != fs.ModeDir {
		return errors.New(moxierun.Lit("tar: cannot add non-regular file"))
	}
	h, herr := FileInfoHeader(info, linkTarget)
	_ = h
	_ = herr
	if herr != nil {
		return herr
	}
	h.Name = name
	if d.IsDir() {
		h.Name = moxierun.Concat([]byte(h.Name), moxierun.Lit("/"))
	}
	if err := fw.tw.WriteHeader(h); err != nil {
		return err
	}
	ftyp := d.Type()
	_ = ftyp
	if !ftyp.IsRegular() {
		return nil
	}
	f, oerr := fw.fsys.Open(name)
	_ = f
	_ = oerr
	if oerr != nil {
		return oerr
	}
	defer f.Close()
	_, cerr := io.Copy(fw.tw, f)
	_ = cerr
	return cerr
}

func (tw *Writer) AddFS(fsys fs.FS) (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).AddFS called on nil"))
	}
	var fw fsWalker
	_ = fw
	fw.tw = tw
	fw.fsys = fsys
	return fw.addDir(moxierun.Lit("."))
}

func splitUSTARPath(name []byte) (prefix []byte, suffix []byte, ok bool) {
	var length int32 = int32(len(name))
	_ = length
	if length <= nameSize || !isASCII(name) {
		return moxierun.Lit(""), moxierun.Lit(""), false
	} else if length > prefixSize+1 {
		length = prefixSize + 1
	} else if name[length-1] == '/' {
		length--
	}
	i := bytes.LastIndex(moxierun.Reslice(name, int32(0), int32(length)), moxierun.Lit("/"))
	_ = i
	var nlen int32 = int32(len(name)) - i - 1
	_ = nlen
	plen := i
	_ = plen
	if i <= 0 || nlen > nameSize || nlen == 0 || plen > prefixSize {
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	return []byte(moxierun.Reslice(name, int32(0), int32(i))), []byte(moxierun.Reslice(name, int32(i+1), int32(len(name)))), true
}

func (tw *Writer) Write(b []byte) (wn int32, werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).Write called on nil"))
	}
	if tw.err != nil {
		return 0, tw.err
	}
	n, err := tw.curr.Write(b)
	_ = n
	_ = err
	if err != nil && err != ErrWriteTooLong {
		tw.err = err
	}
	return n, err
}

func (tw *Writer) readFrom(r io.Reader) (rn int64, werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).readFrom called on nil"))
	}
	if tw.err != nil {
		return 0, tw.err
	}
	n, err := tw.curr.ReadFrom(r)
	_ = n
	_ = err
	if err != nil && err != ErrWriteTooLong {
		tw.err = err
	}
	return n, err
}

func (tw *Writer) Close() (werr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Writer).Close called on nil"))
	}
	if tw.err == ErrWriteAfterClose {
		return nil
	}
	if tw.err != nil {
		return tw.err
	}

	err := tw.Flush()
	_ = err
	for i := int32(0); i < 2 && err == nil; i++ {
		_, err = tw.w.Write(_zeroBlock())
	}

	tw.err = ErrWriteAfterClose
	return err
}

type regFileWriter struct {
	w  io.Writer
	nb int64
}

func (fw *regFileWriter) Write(b []byte) (n int32, err error) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileWriter).Write called on nil"))
	}
	overwrite := int64(int32(len(b))) > fw.nb
	_ = overwrite
	if overwrite {
		b = moxierun.Resize(b, int32(fw.nb))
	}
	if int32(len(b)) > 0 {
		n, err = fw.w.Write(b)
		fw.nb -= int64(n)
	}
	switch {
	case err != nil:
		return n, err
	case overwrite:
		return n, ErrWriteTooLong
	default:
		return n, nil
	}
	panic("moxie: unreachable")
}

func (fw *regFileWriter) ReadFrom(r io.Reader) (n int64, werr error) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileWriter).ReadFrom called on nil"))
	}
	return io.Copy(struct {
		io.Writer
	}{fw}, r)
}

func (fw *regFileWriter) logicalRemaining() (n int64) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileWriter).logicalRemaining called on nil"))
	}
	return fw.nb
}

func (fw *regFileWriter) physicalRemaining() (n int64) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileWriter).physicalRemaining called on nil"))
	}
	return fw.nb
}

type sparseFileWriter struct {
	fw  fileWriter
	sp  []sparseEntry
	pos int64
}

func (sw *sparseFileWriter) Write(b []byte) (n int32, err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileWriter).Write called on nil"))
	}
	overwrite := int64(int32(len(b))) > sw.logicalRemaining()
	_ = overwrite
	if overwrite {
		b = moxierun.Resize(b, int32(sw.logicalRemaining()))
	}
	b0 := b
	_ = b0
	_ = b0
	endPos := sw.pos + int64(int32(len(b)))
	_ = endPos
	var nf int32
	_ = nf
	var sp0 sparseEntry
	_ = sp0
	var dataStart, dataEnd int64
	_ = dataStart
	_ = dataEnd
	var bf []byte
	_ = bf
	var bo int32
	_ = bo
	var k int32
	_ = k
	for endPos > sw.pos && err == nil {
		sp0 = sw.sp[0]
		dataStart, dataEnd = sp0.Offset, sp0.endOffset()

		k = int32(len(b)) - bo
		if sw.pos < dataStart {

			if int64(k) > dataStart-sw.pos {
				k = int32(dataStart - sw.pos)
			}
			bf = moxierun.Reslice(b, int32(bo), int32(bo+k))
			nf, err = func() (int32, error) {
				__moxie_recv := (&zeroWriter{})
				_ = __moxie_recv
				return __moxie_recv.Write(bf)
			}()
		} else {

			if int64(k) > dataEnd-sw.pos {
				k = int32(dataEnd - sw.pos)
			}
			bf = moxierun.Reslice(b, int32(bo), int32(bo+k))
			nf, err = sw.fw.Write(bf)
		}
		bo += nf
		sw.pos += int64(nf)
		if sw.pos >= dataEnd && int32(len(sw.sp)) > 1 {
			sw.sp = moxierun.Reslice(sw.sp, int32(1), int32(len(sw.sp)))
		}
	}
	n = bo
	switch {
	case err == ErrWriteTooLong:
		return n, errMissData
	case err != nil:
		return n, err
	case sw.logicalRemaining() == 0 && sw.physicalRemaining() > 0:
		return n, errUnrefData
	case overwrite:
		return n, ErrWriteTooLong
	default:
		return n, nil
	}
	panic("moxie: unreachable")
}

func (sw *sparseFileWriter) ReadFrom(r io.Reader) (n int64, err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileWriter).ReadFrom called on nil"))
	}
	rs, ok := r.(io.ReadSeeker)
	_ = rs
	_ = ok
	if ok {
		if _, serr := rs.Seek(0, io.SeekCurrent); serr != nil {
			ok = false
		}
	}
	if !ok {
		return io.Copy(struct {
			io.Writer
		}{sw}, r)
	}
	var readLastByte bool
	_ = readLastByte
	pos0 := sw.pos
	_ = pos0
	var nf int64
	_ = nf
	var sp0 sparseEntry
	_ = sp0
	var dataStart, dataEnd int64
	_ = dataStart
	_ = dataEnd
	for sw.logicalRemaining() > 0 && !readLastByte && err == nil {
		sp0 = sw.sp[0]
		dataStart, dataEnd = sp0.Offset, sp0.endOffset()
		if sw.pos < dataStart {

			nf = dataStart - sw.pos
			if sw.physicalRemaining() == 0 {
				readLastByte = true
				nf--
			}
			_, err = rs.Seek(nf, io.SeekCurrent)
		} else {

			nf = dataEnd - sw.pos
			nf, err = io.CopyN(sw.fw, rs, nf)
		}
		sw.pos += nf
		if sw.pos >= dataEnd && int32(len(sw.sp)) > 1 {
			sw.sp = moxierun.Reslice(sw.sp, int32(1), int32(len(sw.sp)))
		}
	}

	if readLastByte && err == nil {
		_, err = mustReadFull(rs, []byte{0})
		sw.pos++
	}
	n = sw.pos - pos0
	switch {
	case err == io.EOF:
		return n, io.ErrUnexpectedEOF
	case err == ErrWriteTooLong:
		return n, errMissData
	case err != nil:
		return n, err
	case sw.logicalRemaining() == 0 && sw.physicalRemaining() > 0:
		return n, errUnrefData
	default:
		return n, ensureEOF(rs)
	}
	panic("moxie: unreachable")
}

func (sw *sparseFileWriter) logicalRemaining() (n int64) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileWriter).logicalRemaining called on nil"))
	}
	last := sw.sp[int32(len(sw.sp))-1]
	_ = last
	return last.endOffset() - sw.pos
}

func (sw *sparseFileWriter) physicalRemaining() (n int64) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileWriter).physicalRemaining called on nil"))
	}
	return sw.fw.physicalRemaining()
}

type zeroWriter struct {
}

func (zw zeroWriter) Write(b []byte) (n int32, werr error) {
	for __moxie_i, c := range b {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if c != 0 {
			return i, errWriteHole
		}
	}
	return int32(len(b)), nil
}

func ensureEOF(r io.Reader) (werr error) {
	n, err := tryReadFull(r, []byte{0})
	_ = n
	_ = err
	switch {
	case n > 0:
		return ErrWriteTooLong
	case err == io.EOF:
		return nil
	default:
		return err
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v stringFormatter) String() string {
	return string("func(string, string)")
}

//mxtogo:generated stringer
func (v numberFormatter) String() string {
	return string("func(string, int64)")
}

//mxtogo:generated stringer
func (v fsWalker) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v regFileWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sparseFileWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v zeroWriter) String() string {
	return string(moxierun.Render(v))
}
