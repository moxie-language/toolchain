package xcoff

import (
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/strconv"
)

var SAIAMAG int64 = 0x8

var AIAFMAG = moxierun.Lit("`\n")

var AIAMAG = moxierun.Lit("<aiaff>\n")

var AIAMAGBIG = moxierun.Lit("<bigaf>\n")

var FL_HSZ_BIG int64 = 0x80

var AR_HSZ_BIG int64 = 0x70

var AR_FILE_HSZ int64 = 8 + 6*20

var AR_FLFSTMOFF_OFF int64 = 8 + 20 + 20 + 20

var AR_FLLSTMOFF_OFF int64 = AR_FLFSTMOFF_OFF + 20

var AR_ARSIZE_OFF int64 = 0

var AR_ARNXTMEM_OFF int64 = 20

var AR_ARNAMLEN_OFF int64 = 20 + 20 + 20 + 12 + 12 + 12 + 12

var AR_ARNAMLEN_LEN int64 = 4

type Archive struct {
	ArchiveHeader
	Members []*Member
	closer  io.Closer
}

type ArchiveHeader struct {
	magic []byte
}

type Member struct {
	MemberHeader
	sr *io.SectionReader
}

type MemberHeader struct {
	Name []byte
	Size uint64
}

func OpenArchive(name []byte) (out *Archive, rerr error) {
	f, err := os.Open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	arch, err := NewArchive(f)
	_ = arch
	_ = err
	if err != nil {
		f.Close()
		return nil, err
	}
	arch.closer = f
	return arch, nil
}

func (a *Archive) Close() (rerr error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*Archive).Close called on nil"))
	}
	var err error
	_ = err
	if a.closer != nil {
		err = a.closer.Close()
		a.closer = nil
	}
	return err
}

func NewArchive(r io.ReaderAt) (out *Archive, rerr error) {
	parseDecimalBytes := func(b []byte) (num int64, perr error) {
		return strconv.ParseInt(bytes.TrimSpace([]byte(b)), 10, 64)
	}
	_ = parseDecimalBytes
	sr := io.NewSectionReader(r, 0, 1<<63-1)
	_ = sr

	var magic = make([]byte, SAIAMAG)
	_ = magic
	if _, err := sr.ReadAt(magic, 0); err != nil {
		return nil, err
	}
	arch := &Archive{}
	_ = arch
	switch {
	case moxierun.BytesEqual(magic,
		AIAMAGBIG):
		arch.magic = magic
	case moxierun.BytesEqual(magic,

		AIAMAG):
		return nil, fmt.Errorf(moxierun.Lit("small AIX archive not supported"))
	default:
		return nil, fmt.Errorf(moxierun.Lit("unrecognised archive magic: 0x%x"), func() uint32 {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(moxierun.Reslice(magic, int32(0), int32(4)))
		}())
	}
	fhdr := make([]byte, AR_FILE_HSZ)
	_ = fhdr
	if _, err := sr.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(sr, fhdr); err != nil {
		return nil, err
	}
	off, derr := parseDecimalBytes(moxierun.Reslice(fhdr, int32(AR_FLFSTMOFF_OFF), int32(AR_FLFSTMOFF_OFF+20)))
	_ = off
	_ = derr
	if derr != nil {
		return nil, fmt.Errorf(moxierun.Lit("error parsing offset of first member in archive header(%q); %v"), fhdr, derr)
	}
	if off == 0 {

		return arch, nil
	}
	lastoff, derr := parseDecimalBytes(moxierun.Reslice(fhdr, int32(AR_FLLSTMOFF_OFF), int32(AR_FLLSTMOFF_OFF+20)))
	_ = lastoff
	_ = derr
	if derr != nil {
		return nil, fmt.Errorf(moxierun.Lit("error parsing offset of first member in archive header(%q); %v"), fhdr, derr)
	}

	for {

		if _, err := sr.Seek(off, io.SeekStart); err != nil {
			return nil, err
		}
		mhdr := make([]byte, AR_HSZ_BIG)
		_ = mhdr
		if _, err := io.ReadFull(sr, mhdr); err != nil {
			return nil, err
		}
		member := &Member{}
		_ = member
		arch.Members = moxierun.Push(arch.Members, member)
		size, merr := parseDecimalBytes(moxierun.Reslice(mhdr, int32(AR_ARSIZE_OFF), int32(AR_ARSIZE_OFF+20)))
		_ = size
		_ = merr
		if merr != nil {
			return nil, fmt.Errorf(moxierun.Lit("error parsing size in member header(%q); %v"), mhdr, merr)
		}
		member.Size = uint64(size)

		namlen, merr := parseDecimalBytes(moxierun.Reslice(mhdr, int32(AR_ARNAMLEN_OFF), int32(AR_ARNAMLEN_OFF+AR_ARNAMLEN_LEN)))
		_ = namlen
		_ = merr
		if merr != nil {
			return nil, fmt.Errorf(moxierun.Lit("error parsing name length in member header(%q); %v"), mhdr, merr)
		}
		name := make([]byte, namlen)
		_ = name
		if _, err := io.ReadFull(sr, name); err != nil {
			return nil, err
		}
		member.Name = []byte(name)
		fileoff := off + AR_HSZ_BIG + namlen
		_ = fileoff
		if fileoff&1 != 0 {
			fileoff++
			if _, err := sr.Seek(1, io.SeekCurrent); err != nil {
				return nil, err
			}
		}

		fmag := make([]byte, 2)
		_ = fmag
		if _, err := io.ReadFull(sr, fmag); err != nil {
			return nil, err
		}
		if !moxierun.BytesEqual(fmag, AIAFMAG) {
			return nil, fmt.Errorf(moxierun.Lit("AIAFMAG not found after member header"))
		}
		fileoff += 2
		member.sr = io.NewSectionReader(sr, fileoff, size)
		if off == lastoff {
			break
		}
		off, merr = parseDecimalBytes(moxierun.Reslice(mhdr, int32(AR_ARNXTMEM_OFF), int32(AR_ARNXTMEM_OFF+20)))
		if merr != nil {
			return nil, fmt.Errorf(moxierun.Lit("error parsing offset of first member in archive header(%q); %v"), fhdr, merr)
		}
	}
	return arch, nil
}

func (arch *Archive) GetFile(name []byte) (out *File, rerr error) {
	if arch == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*Archive).GetFile called on nil"))
	}
	for _, mem := range arch.Members {
		_ = mem
		if moxierun.BytesEqual(mem.Name, name) {
			return NewFile(mem.sr)
		}
	}
	return nil, fmt.Errorf(moxierun.Lit("unknown member %s in archive"), name)
}

//mxtogo:generated stringer
func (v Archive) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ArchiveHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Member) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v MemberHeader) String() string {
	return string(moxierun.Render(v))
}
