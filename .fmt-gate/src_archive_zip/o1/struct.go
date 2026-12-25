package zip

import (
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/path"
	"moxieout/time"
	"unsafe"
)

var Store uint16 = 0

var Deflate uint16 = 8

var fileHeaderSignature uint32 = 0x04034b50

var directoryHeaderSignature uint32 = 0x02014b50

var directoryEndSignature uint32 = 0x06054b50

var directory64LocSignature uint32 = 0x07064b50

var directory64EndSignature uint32 = 0x06064b50

var dataDescriptorSignature uint32 = 0x08074b50

var fileHeaderLen int32 = 30

var directoryHeaderLen int32 = 46

var directoryEndLen int32 = 22

var dataDescriptorLen int32 = 16

var dataDescriptor64Len int32 = 24

var directory64LocLen int32 = 20

var directory64EndLen int32 = 56

var creatorFAT uint16 = 0

var creatorUnix uint16 = 3

var creatorNTFS uint16 = 11

var creatorVFAT uint16 = 14

var creatorMacOSX uint16 = 19

var zipVersion20 uint16 = 20

var zipVersion45 uint16 = 45

var uint16max uint16 = 0xffff

var uint32max uint32 = 0xffffffff

var zip64ExtraID uint16 = 0x0001

var ntfsExtraID uint16 = 0x000a

var unixExtraID uint16 = 0x000d

var extTimeExtraID uint16 = 0x5455

var infoZipUnixExtraID uint16 = 0x5855

type FileHeader struct {
	Name               []byte
	Comment            []byte
	NonUTF8            bool
	CreatorVersion     uint16
	ReaderVersion      uint16
	Flags              uint16
	Method             uint16
	Modified           time.Time
	ModifiedTime       uint16
	ModifiedDate       uint16
	CRC32              uint32
	CompressedSize     uint32
	UncompressedSize   uint32
	CompressedSize64   uint64
	UncompressedSize64 uint64
	Extra              []byte
	ExternalAttrs      uint32
}

func (h *FileHeader) FileInfo() (fi fs.FileInfo) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*FileHeader).FileInfo called on nil"))
	}
	return &headerFileInfo{h}
}

type headerFileInfo struct {
	fh *FileHeader
}

func (fi *headerFileInfo) Name() (name []byte) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).Name called on nil"))
	}
	return []byte(path.Base(fi.fh.Name))
}

func (fi *headerFileInfo) Size() (n int64) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).Size called on nil"))
	}
	if fi.fh.UncompressedSize64 > 0 {
		return int64(fi.fh.UncompressedSize64)
	}
	return int64(fi.fh.UncompressedSize)
}

func (fi *headerFileInfo) IsDir() (ok bool) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).IsDir called on nil"))
	}
	m := fi.Mode()
	_ = m
	return m.IsDir()
}

func (fi *headerFileInfo) ModTime() (t time.Time) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).ModTime called on nil"))
	}
	if fi.fh.Modified.IsZero() {
		return fi.fh.ModTime()
	}
	return fi.fh.Modified.UTC()
}

func (fi *headerFileInfo) Mode() (mode fs.FileMode) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).Mode called on nil"))
	}
	return fi.fh.Mode()
}

func (fi *headerFileInfo) Type() (mode fs.FileMode) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).Type called on nil"))
	}
	m := fi.Mode()
	_ = m
	return m.Type()
}

func (fi *headerFileInfo) Sys() (p unsafe.Pointer) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).Sys called on nil"))
	}
	return unsafe.Pointer(&fi.fh)
}

func (fi *headerFileInfo) Info() (out fs.FileInfo, ierr error) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).Info called on nil"))
	}
	return fi, nil
}

func (fi *headerFileInfo) String() (s string) {
	if fi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*headerFileInfo).String called on nil"))
	}
	return string(fs.FormatFileInfo(fi))
}

func FileInfoHeader(fi fs.FileInfo) (fh *FileHeader, ferr error) {
	size := fi.Size()
	_ = size
	fh = &FileHeader{Name: []byte(fi.Name()), UncompressedSize64: uint64(size)}
	fh.SetModTime(fi.ModTime())
	fh.SetMode(fi.Mode())
	if fh.UncompressedSize64 > uint64(uint32max) {
		fh.UncompressedSize = uint32max
	} else {
		fh.UncompressedSize = uint32(fh.UncompressedSize64)
	}
	return fh, nil
}

type directoryEnd struct {
	diskNbr            uint32
	dirDiskNbr         uint32
	dirRecordsThisDisk uint64
	directoryRecords   uint64
	directorySize      uint64
	directoryOffset    uint64
	commentLen         uint16
	comment            []byte
}

func timeZone(offset time.Duration) (loc *time.Location) {
	var (
		minOffset   = -12 * time.Hour
		maxOffset   = +14 * time.Hour
		offsetAlias = 15 * time.Minute
	)
	_ = minOffset
	_ = maxOffset
	_ = offsetAlias

	offset = offset.Round(offsetAlias)
	if offset < minOffset || maxOffset < offset {
		offset = 0
	}
	return time.FixedZone(moxierun.Lit(""), int32(offset/time.Second))
}

func msDosTimeToTime(dosDate uint16, dosTime uint16) (t time.Time) {
	return time.Date(int32(dosDate>>9+1980), time.Month(dosDate>>5&0xf), int32(dosDate&0x1f), int32(dosTime>>11), int32(dosTime>>5&0x3f), int32(dosTime&0x1f*2), 0, time.UTC())

}

func timeToMsDosTime(t time.Time) (fDate uint16, fTime uint16) {
	fDate = uint16(t.Day() + int32(t.Month())<<5 + (t.Year()-1980)<<9)
	fTime = uint16(t.Second()/2 + t.Minute()<<5 + t.Hour()<<11)
	return fDate, fTime
}

func (h *FileHeader) ModTime() (t time.Time) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*FileHeader).ModTime called on nil"))
	}
	return msDosTimeToTime(h.ModifiedDate, h.ModifiedTime)
}

func (h *FileHeader) SetModTime(t time.Time) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*FileHeader).SetModTime called on nil"))
	}
	t = t.UTC()
	h.Modified = t
	h.ModifiedDate, h.ModifiedTime = timeToMsDosTime(t)
}

var s_IFMT uint32 = 0xf000

var s_IFSOCK uint32 = 0xc000

var s_IFLNK uint32 = 0xa000

var s_IFREG uint32 = 0x8000

var s_IFBLK uint32 = 0x6000

var s_IFDIR uint32 = 0x4000

var s_IFCHR uint32 = 0x2000

var s_IFIFO uint32 = 0x1000

var s_ISUID uint32 = 0x800

var s_ISGID uint32 = 0x400

var s_ISVTX uint32 = 0x200

var msdosDir uint32 = 0x10

var msdosReadOnly uint32 = 0x01

func (h *FileHeader) Mode() (mode fs.FileMode) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*FileHeader).Mode called on nil"))
	}
	switch h.CreatorVersion >> 8 {
	case creatorUnix, creatorMacOSX:
		mode = unixModeToFileMode(h.ExternalAttrs >> 16)
	case creatorNTFS, creatorVFAT, creatorFAT:
		mode = msdosModeToFileMode(h.ExternalAttrs)
	}
	if int32(len(h.Name)) > 0 && h.Name[int32(len(h.Name))-1] == '/' {
		mode |= fs.ModeDir
	}
	return mode
}

func (h *FileHeader) SetMode(mode fs.FileMode) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*FileHeader).SetMode called on nil"))
	}
	h.CreatorVersion = h.CreatorVersion&0xff | creatorUnix<<8
	h.ExternalAttrs = fileModeToUnixMode(mode) << 16

	if mode&fs.ModeDir != 0 {
		h.ExternalAttrs |= msdosDir
	}
	if mode&0200 == 0 {
		h.ExternalAttrs |= msdosReadOnly
	}
}

func (h *FileHeader) isZip64() (ok bool) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*FileHeader).isZip64 called on nil"))
	}
	return h.CompressedSize64 >= uint64(uint32max) || h.UncompressedSize64 >= uint64(uint32max)
}

func (h *FileHeader) hasDataDescriptor() (ok bool) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*FileHeader).hasDataDescriptor called on nil"))
	}
	return h.Flags&0x8 != 0
}

func msdosModeToFileMode(m uint32) (mode fs.FileMode) {
	if m&msdosDir != 0 {
		mode = fs.ModeDir | 0777
	} else {
		mode = 0666
	}
	if m&msdosReadOnly != 0 {
		mode &^= 0222
	}
	return mode
}

func fileModeToUnixMode(mode fs.FileMode) (m uint32) {
	switch mode & fs.ModeType {
	default:
		m = s_IFREG
	case fs.ModeDir:
		m = s_IFDIR
	case fs.ModeSymlink:
		m = s_IFLNK
	case fs.ModeNamedPipe:
		m = s_IFIFO
	case fs.ModeSocket:
		m = s_IFSOCK
	case fs.ModeDevice:
		m = s_IFBLK
	case fs.ModeDevice | fs.ModeCharDevice:
		m = s_IFCHR
	}
	if mode&fs.ModeSetuid != 0 {
		m |= s_ISUID
	}
	if mode&fs.ModeSetgid != 0 {
		m |= s_ISGID
	}
	if mode&fs.ModeSticky != 0 {
		m |= s_ISVTX
	}
	return m | uint32(mode&0777)
}

func unixModeToFileMode(m uint32) (mode fs.FileMode) {
	mode = fs.FileMode(m & 0777)
	switch m & s_IFMT {
	case s_IFBLK:
		mode |= fs.ModeDevice
	case s_IFCHR:
		mode |= fs.ModeDevice | fs.ModeCharDevice
	case s_IFDIR:
		mode |= fs.ModeDir
	case s_IFIFO:
		mode |= fs.ModeNamedPipe
	case s_IFLNK:
		mode |= fs.ModeSymlink
	case s_IFREG:

	case s_IFSOCK:
		mode |= fs.ModeSocket
	}
	if m&s_ISGID != 0 {
		mode |= fs.ModeSetgid
	}
	if m&s_ISUID != 0 {
		mode |= fs.ModeSetuid
	}
	if m&s_ISVTX != 0 {
		mode |= fs.ModeSticky
	}
	return mode
}

//mxtogo:generated stringer
func (v FileHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v directoryEnd) String() string {
	return string(moxierun.Render(v))
}
