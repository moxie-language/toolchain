package tar

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io/fs"
	"moxieout/maps"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/path"

	"moxieout/bytes"
	"moxieout/strconv"
	"moxieout/time"
	"unsafe"
)

var ErrHeader error

var ErrWriteTooLong error

var ErrFieldTooLong error

var ErrWriteAfterClose error

var ErrInsecurePath error

var errMissData error

var errUnrefData error

var errWriteHole error

var errSparseTooLong error

type headerError struct {
	ss [][]byte
}

func (he headerError) Error() (msg string) {
	var prefix = moxierun.Lit("archive/tar: cannot encode header")
	_ = prefix
	var ss [][]byte
	_ = ss
	for _, s := range he.ss {
		_ = s
		if int32(len(s)) != 0 {
			ss = moxierun.Push(ss, s)
		}
	}
	if int32(len(ss)) == 0 {
		return string(prefix)
	}
	return string(fmt.Sprintf(moxierun.Lit("%s: %v"), prefix, bytes.Join(ss, moxierun.Lit("; and "))))
}

func (he headerError) String() (msg string) { return string(he.Error()) }

func newHeaderError(parts ...[]byte) (err error) {
	e := headerError{ss: parts}
	_ = e
	return &e
}

var TypeReg byte = '0'

var TypeRegA byte = '\x00'

var TypeLink byte = '1'

var TypeSymlink byte = '2'

var TypeChar byte = '3'

var TypeBlock byte = '4'

var TypeDir byte = '5'

var TypeFifo byte = '6'

var TypeCont byte = '7'

var TypeXHeader byte = 'x'

var TypeXGlobalHeader byte = 'g'

var TypeGNUSparse byte = 'S'

var TypeGNULongName byte = 'L'

var TypeGNULongLink byte = 'K'

var paxNone = moxierun.Lit("")

var paxPath = moxierun.Lit("path")

var paxLinkpath = moxierun.Lit("linkpath")

var paxSize = moxierun.Lit("size")

var paxUid = moxierun.Lit("uid")

var paxGid = moxierun.Lit("gid")

var paxUname = moxierun.Lit("uname")

var paxGname = moxierun.Lit("gname")

var paxMtime = moxierun.Lit("mtime")

var paxAtime = moxierun.Lit("atime")

var paxCtime = moxierun.Lit("ctime")

var paxCharset = moxierun.Lit("charset")

var paxComment = moxierun.Lit("comment")

var paxSchilyXattr = moxierun.Lit("SCHILY.xattr.")

var paxGNUSparse = moxierun.Lit("GNU.sparse.")

var paxGNUSparseNumBlocks = moxierun.Lit("GNU.sparse.numblocks")

var paxGNUSparseOffset = moxierun.Lit("GNU.sparse.offset")

var paxGNUSparseNumBytes = moxierun.Lit("GNU.sparse.numbytes")

var paxGNUSparseMap = moxierun.Lit("GNU.sparse.map")

var paxGNUSparseName = moxierun.Lit("GNU.sparse.name")

var paxGNUSparseMajor = moxierun.Lit("GNU.sparse.major")

var paxGNUSparseMinor = moxierun.Lit("GNU.sparse.minor")

var paxGNUSparseSize = moxierun.Lit("GNU.sparse.size")

var paxGNUSparseRealSize = moxierun.Lit("GNU.sparse.realsize")

func _basicKeys() (keys map[string]bool) {
	return map[string]bool{"path": true, "linkpath": true, "size": true, "uid": true, "gid": true, "uname": true, "gname": true, "mtime": true, "atime": true, "ctime": true}
}

type Header struct {
	Typeflag   byte
	Name       []byte
	Linkname   []byte
	Size       int64
	Mode       int64
	Uid        int32
	Gid        int32
	Uname      []byte
	Gname      []byte
	ModTime    time.Time
	AccessTime time.Time
	ChangeTime time.Time
	Devmajor   int64
	Devminor   int64
	Xattrs     map[string][]byte
	PAXRecords map[string][]byte
	Format     Format
}

type sparseEntry struct {
	Offset int64
	Length int64
}

func (s *sparseEntry) endOffset() (n int64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseEntry).endOffset called on nil"))
	}
	return s.Offset + s.Length
}

func validateSparseEntries(sp []sparseEntry, size int64) (ok bool) {

	if size < 0 {
		return false
	}
	var pre sparseEntry
	_ = pre
	for _, cur := range sp {
		_ = cur
		switch {
		case cur.Offset < 0 || cur.Length < 0:
			return false
		case cur.Offset > math.MaxInt64-cur.Length:
			return false
		case cur.endOffset() > size:
			return false
		case pre.endOffset() > cur.Offset:
			return false
		}
		pre = cur
	}
	return true
}

func alignSparseEntries(src []sparseEntry, size int64) (dst []sparseEntry) {
	dst = moxierun.Resize(src, 0)
	for _, s := range src {
		_ = s
		pos, end := s.Offset, s.endOffset()
		_ = pos
		_ = end
		pos += blockPadding(+pos)
		if end != size {
			end -= blockPadding(-end)
		}
		if pos < end {
			dst = moxierun.Push(dst, sparseEntry{Offset: pos, Length: end - pos})
		}
	}
	return dst
}

func invertSparseEntries(src []sparseEntry, size int64) (dst []sparseEntry) {
	dst = moxierun.Resize(src, 0)
	var pre sparseEntry
	_ = pre
	for _, cur := range src {
		_ = cur
		if cur.Length == 0 {
			continue
		}
		pre.Length = cur.Offset - pre.Offset
		if pre.Length > 0 {
			dst = moxierun.Push(dst, pre)
		}
		pre.Offset = cur.endOffset()
	}
	pre.Length = size - pre.Offset
	return moxierun.Push(dst, pre)
}

type fileState interface {
	logicalRemaining() int64
	physicalRemaining() int64
}

type formatChecker struct {
	format     Format
	paxHdrs    map[string][]byte
	h          *Header
	whyNoUSTAR []byte
	whyNoPAX   []byte
	whyNoGNU   []byte
	preferPAX  bool
}

func (v *formatChecker) verifyString(s []byte, size int32, name []byte, paxKey []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*formatChecker).verifyString called on nil"))
	}

	tooLong := int32(len(s)) > size
	_ = tooLong
	allowLongGNU := moxierun.BytesEqual(paxKey, paxPath) || moxierun.BytesEqual(paxKey, paxLinkpath)
	_ = allowLongGNU
	if hasNUL(s) || (tooLong && !allowLongGNU) {
		v.whyNoGNU = fmt.Sprintf(moxierun.Lit("GNU cannot encode %s=%q"), name, s)
		v.format.mustNotBe(FormatGNU)
	}
	if !isASCII(s) || tooLong {
		canSplitUSTAR := moxierun.BytesEqual(paxKey, paxPath)
		_ = canSplitUSTAR
		if _, _, ok := splitUSTARPath(s); !canSplitUSTAR || !ok {
			v.whyNoUSTAR = fmt.Sprintf(moxierun.Lit("USTAR cannot encode %s=%q"), name, s)
			v.format.mustNotBe(FormatUSTAR)
		}
		if moxierun.BytesEqual(paxKey, paxNone) {
			v.whyNoPAX = fmt.Sprintf(moxierun.Lit("PAX cannot encode %s=%q"), name, s)
			v.format.mustNotBe(FormatPAX)
		} else {
			v.paxHdrs[string(paxKey)] = s
		}
	}
	if val, ok := v.h.PAXRecords[string(paxKey)]; ok && moxierun.BytesEqual(val, s) {
		v.paxHdrs[string(paxKey)] = val
	}
}

func (v *formatChecker) verifyNumeric(n int64, size int32, name []byte, paxKey []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*formatChecker).verifyNumeric called on nil"))
	}
	if !fitsInBase256(size, n) {
		v.whyNoGNU = fmt.Sprintf(moxierun.Lit("GNU cannot encode %s=%d"), name, n)
		v.format.mustNotBe(FormatGNU)
	}
	if !fitsInOctal(size, n) {
		v.whyNoUSTAR = fmt.Sprintf(moxierun.Lit("USTAR cannot encode %s=%d"), name, n)
		v.format.mustNotBe(FormatUSTAR)
		if moxierun.BytesEqual(paxKey, paxNone) {
			v.whyNoPAX = fmt.Sprintf(moxierun.Lit("PAX cannot encode %s=%d"), name, n)
			v.format.mustNotBe(FormatPAX)
		} else {
			v.paxHdrs[string(paxKey)] = strconv.FormatInt(n, 10)
		}
	}
	if val, ok := v.h.PAXRecords[string(paxKey)]; ok && moxierun.BytesEqual(val, strconv.FormatInt(n, 10)) {
		v.paxHdrs[string(paxKey)] = val
	}
}

func (v *formatChecker) verifyTime(ts time.Time, size int32, name []byte, paxKey []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*formatChecker).verifyTime called on nil"))
	}
	if ts.IsZero() {
		return
	}
	if !fitsInBase256(size, ts.Unix()) {
		v.whyNoGNU = fmt.Sprintf(moxierun.Lit("GNU cannot encode %s=%v"), name, ts)
		v.format.mustNotBe(FormatGNU)
	}
	isMtime := moxierun.BytesEqual(paxKey, paxMtime)
	_ = isMtime
	fitsOctal := fitsInOctal(size, ts.Unix())
	_ = fitsOctal
	if (isMtime && !fitsOctal) || !isMtime {
		v.whyNoUSTAR = fmt.Sprintf(moxierun.Lit("USTAR cannot encode %s=%v"), name, ts)
		v.format.mustNotBe(FormatUSTAR)
	}
	needsNano := ts.Nanosecond() != 0
	_ = needsNano
	if !isMtime || !fitsOctal || needsNano {
		v.preferPAX = true
		if moxierun.BytesEqual(paxKey, paxNone) {
			v.whyNoPAX = fmt.Sprintf(moxierun.Lit("PAX cannot encode %s=%v"), name, ts)
			v.format.mustNotBe(FormatPAX)
		} else {
			v.paxHdrs[string(paxKey)] = []byte(formatPAXTime(ts))
		}
	}
	if val, ok := v.h.PAXRecords[string(paxKey)]; ok && moxierun.BytesEqual(val, []byte(formatPAXTime(ts))) {
		v.paxHdrs[string(paxKey)] = val
	}
}

func (h *Header) allowedFormats() (format Format, paxHdrs map[string][]byte, err error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Header).allowedFormats called on nil"))
	}
	format = FormatUSTAR | FormatPAX | FormatGNU
	paxHdrs = map[string][]byte{}
	vc := formatChecker{format: format, paxHdrs: paxHdrs, h: h}
	_ = vc

	blk := make(block, blockSize)
	_ = blk
	v7 := blk.toV7()
	_ = v7
	ustar := blk.toUSTAR()
	_ = ustar
	gnu := blk.toGNU()
	_ = gnu
	vc.verifyString(h.Name, int32(len(v7.name())), moxierun.Lit("Name"), paxPath)
	vc.verifyString(h.Linkname, int32(len(v7.linkName())), moxierun.Lit("Linkname"), paxLinkpath)
	vc.verifyString(h.Uname, int32(len(ustar.userName())), moxierun.Lit("Uname"), paxUname)
	vc.verifyString(h.Gname, int32(len(ustar.groupName())), moxierun.Lit("Gname"), paxGname)
	vc.verifyNumeric(h.Mode, int32(len(v7.mode())), moxierun.Lit("Mode"), paxNone)
	vc.verifyNumeric(int64(h.Uid), int32(len(v7.uid())), moxierun.Lit("Uid"), paxUid)
	vc.verifyNumeric(int64(h.Gid), int32(len(v7.gid())), moxierun.Lit("Gid"), paxGid)
	vc.verifyNumeric(h.Size, int32(len(v7.size())), moxierun.Lit("Size"), paxSize)
	vc.verifyNumeric(h.Devmajor, int32(len(ustar.devMajor())), moxierun.Lit("Devmajor"), paxNone)
	vc.verifyNumeric(h.Devminor, int32(len(ustar.devMinor())), moxierun.Lit("Devminor"), paxNone)
	vc.verifyTime(h.ModTime, int32(len(v7.modTime())), moxierun.Lit("ModTime"), paxMtime)
	vc.verifyTime(h.AccessTime, int32(len(gnu.accessTime())), moxierun.Lit("AccessTime"), paxAtime)
	vc.verifyTime(h.ChangeTime, int32(len(gnu.changeTime())), moxierun.Lit("ChangeTime"), paxCtime)

	format = vc.format
	paxHdrs = vc.paxHdrs
	whyNoUSTAR := vc.whyNoUSTAR
	_ = whyNoUSTAR
	whyNoPAX := vc.whyNoPAX
	_ = whyNoPAX
	whyNoGNU := vc.whyNoGNU
	_ = whyNoGNU
	preferPAX := vc.preferPAX
	_ = preferPAX

	var whyOnlyPAX, whyOnlyGNU []byte
	_ = whyOnlyPAX
	_ = whyOnlyGNU
	switch h.Typeflag {
	case TypeReg, TypeChar, TypeBlock, TypeFifo, TypeGNUSparse:

		if bytes.HasSuffix(h.Name, moxierun.Lit("/")) {
			return FormatUnknown, nil, newHeaderError(moxierun.Lit("filename may not have trailing slash"))
		}
	case TypeXHeader, TypeGNULongName, TypeGNULongLink:
		return FormatUnknown, nil, newHeaderError(moxierun.Lit("cannot manually encode TypeXHeader, TypeGNULongName, or TypeGNULongLink headers"))
	case TypeXGlobalHeader:
		if int32(len(h.Linkname)) != 0 || h.Size != 0 || h.Mode != 0 || h.Uid != 0 || h.Gid != 0 || int32(len(h.Uname)) != 0 || int32(len(h.Gname)) != 0 || !h.ModTime.IsZero() || !h.AccessTime.IsZero() || !h.ChangeTime.IsZero() || h.Devmajor != 0 || h.Devminor != 0 {
			return FormatUnknown, nil, newHeaderError(moxierun.Lit("only PAXRecords should be set for TypeXGlobalHeader"))
		}
		whyOnlyPAX = moxierun.Lit("only PAX supports TypeXGlobalHeader")
		format.mayOnlyBe(FormatPAX)
	}
	if !isHeaderOnlyType(h.Typeflag) && h.Size < 0 {
		return FormatUnknown, nil, newHeaderError(moxierun.Lit("negative size on header-only type"))
	}

	if int32(len(h.Xattrs)) > 0 {
		for _, k := range moxierun.SortedKeys(h.Xattrs) {
			_ = k
			v := h.Xattrs[k]
			_ = v
			paxHdrs[string(moxierun.Concat([]byte(paxSchilyXattr), []byte(k)))] = v
		}
		whyOnlyPAX = moxierun.Lit("only PAX supports Xattrs")
		format.mayOnlyBe(FormatPAX)
	}
	if int32(len(h.PAXRecords)) > 0 {
		for _, k := range moxierun.SortedKeys(h.PAXRecords) {
			_ = k
			v := h.PAXRecords[k]
			_ = v
			switch _, exists := paxHdrs[string(k)]; {
			case exists:
				continue
			case h.Typeflag == TypeXGlobalHeader:
				paxHdrs[string(k)] = v
			case !_basicKeys()[string(k)] && !bytes.HasPrefix([]byte(k), paxGNUSparse):
				paxHdrs[string(k)] = v
			}
		}

		whyOnlyPAX = moxierun.Lit("only PAX supports PAXRecords")
		format.mayOnlyBe(FormatPAX)
	}
	for _, k := range moxierun.SortedKeys(paxHdrs) {
		_ = k
		v := paxHdrs[k]
		_ = v
		if !validPAXRecord(k, v) {
			return FormatUnknown, nil, newHeaderError(fmt.Sprintf(moxierun.Lit("invalid PAX record: %q"), moxierun.ConcatN([][]byte{[]byte(k), moxierun.Lit(" = "), []byte(v)})))
		}
	}

	if wantFormat := h.Format; wantFormat != FormatUnknown {
		if wantFormat.has(FormatPAX) && !preferPAX {
			wantFormat.mayBe(FormatUSTAR)
		}
		format.mayOnlyBe(wantFormat)
	}
	if format == FormatUnknown {
		switch h.Format {
		case FormatUSTAR:
			err = newHeaderError(moxierun.Lit("Format specifies USTAR"), whyNoUSTAR, whyOnlyPAX, whyOnlyGNU)
		case FormatPAX:
			err = newHeaderError(moxierun.Lit("Format specifies PAX"), whyNoPAX, whyOnlyGNU)
		case FormatGNU:
			err = newHeaderError(moxierun.Lit("Format specifies GNU"), whyNoGNU, whyOnlyPAX)
		default:
			err = newHeaderError(whyNoUSTAR, whyNoPAX, whyNoGNU, whyOnlyPAX, whyOnlyGNU)
		}
	}
	return format, moxierun.Clone(paxHdrs), err
}

func (h *Header) FileInfo() (fi fs.FileInfo) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Header).FileInfo called on nil"))
	}
	return &headerFileInfo{h}
}

type headerFileInfo struct {
	h *Header
}

func (fi *headerFileInfo) Size() (n int64) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerFileInfo).Size called on nil"))
	}
	return fi.h.Size
}

func (fi *headerFileInfo) IsDir() (ok bool) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerFileInfo).IsDir called on nil"))
	}
	m := fi.Mode()
	_ = m
	return m.IsDir()
}

func (fi *headerFileInfo) ModTime() (t time.Time) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerFileInfo).ModTime called on nil"))
	}
	return fi.h.ModTime
}

func (fi *headerFileInfo) Sys() (p unsafe.Pointer) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerFileInfo).Sys called on nil"))
	}
	return unsafe.Pointer(&fi.h)
}

func (fi *headerFileInfo) Name() (name []byte) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerFileInfo).Name called on nil"))
	}
	if fi.IsDir() {
		return []byte(path.Base(path.Clean(fi.h.Name)))
	}
	return []byte(path.Base(fi.h.Name))
}

func (fi *headerFileInfo) Mode() (mode fs.FileMode) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerFileInfo).Mode called on nil"))
	}

	permMode := fs.FileMode(fi.h.Mode)
	_ = permMode
	mode = permMode.Perm()

	if fi.h.Mode&c_ISUID != 0 {
		mode |= fs.ModeSetuid
	}
	if fi.h.Mode&c_ISGID != 0 {
		mode |= fs.ModeSetgid
	}
	if fi.h.Mode&c_ISVTX != 0 {
		mode |= fs.ModeSticky
	}

	switch m := fs.FileMode(fi.h.Mode) &^ 07777; m {
	case c_ISDIR:
		mode |= fs.ModeDir
	case c_ISFIFO:
		mode |= fs.ModeNamedPipe
	case c_ISLNK:
		mode |= fs.ModeSymlink
	case c_ISBLK:
		mode |= fs.ModeDevice
	case c_ISCHR:
		mode |= fs.ModeDevice
		mode |= fs.ModeCharDevice
	case c_ISSOCK:
		mode |= fs.ModeSocket
	}
	switch fi.h.Typeflag {
	case TypeSymlink:
		mode |= fs.ModeSymlink
	case TypeChar:
		mode |= fs.ModeDevice
		mode |= fs.ModeCharDevice
	case TypeBlock:
		mode |= fs.ModeDevice
	case TypeDir:
		mode |= fs.ModeDir
	case TypeFifo:
		mode |= fs.ModeNamedPipe
	}
	return mode
}

func (fi *headerFileInfo) String() (s string) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerFileInfo).String called on nil"))
	}
	return string(fs.FormatFileInfo(fi))
}

var c_ISUID int64 = 04000

var c_ISGID int64 = 02000

var c_ISVTX int64 = 01000

var c_ISDIR fs.FileMode = 040000

var c_ISFIFO fs.FileMode = 010000

var c_ISREG fs.FileMode = 0100000

var c_ISLNK fs.FileMode = 0120000

var c_ISBLK fs.FileMode = 060000

var c_ISCHR fs.FileMode = 020000

var c_ISSOCK fs.FileMode = 0140000

func FileInfoHeader(fi fs.FileInfo, link []byte) (hdr *Header, werr error) {
	if fi == nil {
		return nil, errors.New(moxierun.Lit("archive/tar: FileInfo is nil"))
	}
	fm := fi.Mode()
	_ = fm
	h := &Header{Name: []byte(fi.Name()), ModTime: fi.ModTime(), Mode: int64(fm.Perm())}
	_ = h

	switch {
	case fm.IsRegular():
		h.Typeflag = TypeReg
		h.Size = fi.Size()
	case fi.IsDir():
		h.Typeflag = TypeDir
		h.Name = moxierun.Concat([]byte(h.Name), moxierun.Lit("/"))
	case fm&fs.ModeSymlink != 0:
		h.Typeflag = TypeSymlink
		h.Linkname = link
	case fm&fs.ModeDevice != 0:
		if fm&fs.ModeCharDevice != 0 {
			h.Typeflag = TypeChar
		} else {
			h.Typeflag = TypeBlock
		}
	case fm&fs.ModeNamedPipe != 0:
		h.Typeflag = TypeFifo
	case fm&fs.ModeSocket != 0:
		return nil, fmt.Errorf(moxierun.Lit("archive/tar: sockets not supported"))
	default:
		return nil, fmt.Errorf(moxierun.Lit("archive/tar: unknown file mode %v"), fm)
	}
	if fm&fs.ModeSetuid != 0 {
		h.Mode |= c_ISUID
	}
	if fm&fs.ModeSetgid != 0 {
		h.Mode |= c_ISGID
	}
	if fm&fs.ModeSticky != 0 {
		h.Mode |= c_ISVTX
	}

	if sys := (*Header)(fi.Sys()); sys != nil {

		h.Uid = sys.Uid
		h.Gid = sys.Gid
		h.Uname = sys.Uname
		h.Gname = sys.Gname
		h.AccessTime = sys.AccessTime
		h.ChangeTime = sys.ChangeTime
		h.Xattrs = maps.Clone(sys.Xattrs)
		if sys.Typeflag == TypeLink {

			h.Typeflag = TypeLink
			h.Size = 0
			h.Linkname = sys.Linkname
		}
		h.PAXRecords = maps.Clone(sys.PAXRecords)
	}
	var doNameLookups = true
	_ = doNameLookups
	if iface, ok := fi.(FileInfoNames); ok {
		doNameLookups = false
		var err error
		_ = err
		h.Gname, err = iface.Gname()
		if err != nil {
			return nil, err
		}
		h.Uname, err = iface.Uname()
		if err != nil {
			return nil, err
		}
	}
	return h, sysStat(fi, h, doNameLookups)
}

type FileInfoNames interface {
	fs.FileInfo
	Uname() ([]byte, error)
	Gname() ([]byte, error)
}

func isHeaderOnlyType(flag byte) (ok bool) {
	switch flag {
	case TypeLink, TypeSymlink, TypeChar, TypeBlock, TypeDir, TypeFifo:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

func init() {
	ErrHeader = errors.New(moxierun.Lit("archive/tar: invalid tar header"))
	ErrWriteTooLong = errors.New(moxierun.Lit("archive/tar: write too long"))
	ErrFieldTooLong = errors.New(moxierun.Lit("archive/tar: header field too long"))
	ErrWriteAfterClose = errors.New(moxierun.Lit("archive/tar: write after close"))
	ErrInsecurePath = errors.New(moxierun.Lit("archive/tar: insecure file path"))
	errMissData = errors.New(moxierun.Lit("archive/tar: sparse file references non-existent data"))
	errUnrefData = errors.New(moxierun.Lit("archive/tar: sparse file contains unreferenced data"))
	errWriteHole = errors.New(moxierun.Lit("archive/tar: write non-NUL byte in sparse hole"))
	errSparseTooLong = errors.New(moxierun.Lit("archive/tar: sparse map too long"))
}

//mxtogo:generated stringer
func (v Header) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sparseEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v formatChecker) String() string {
	return string(moxierun.Render(v))
}
