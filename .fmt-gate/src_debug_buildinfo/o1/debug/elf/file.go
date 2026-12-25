package elf

import (
	"moxieout/bytes"
	"moxieout/compress/zlib"
	"moxieout/debug/dwarf"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/saferio"
	"moxieout/internal/zstd"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"unsafe"
)

type FileHeader struct {
	Class      Class
	Data       Data
	Version    Version
	OSABI      OSABI
	ABIVersion uint8
	ByteOrder  binary.ByteOrder
	Type       Type
	Machine    Machine
	Entry      uint64
}

type File struct {
	FileHeader
	Sections    []*Section
	Progs       []*Prog
	closer      io.Closer
	dynVers     []DynamicVersion
	dynVerNeeds []DynamicVersionNeed
	gnuVersym   []byte
}

type SectionHeader struct {
	Name      []byte
	Type      SectionType
	Flags     SectionFlag
	Addr      uint64
	Offset    uint64
	Size      uint64
	Link      uint32
	Info      uint32
	Addralign uint64
	Entsize   uint64
	FileSize  uint64
}

type Section struct {
	SectionHeader
	io.ReaderAt
	sr                *io.SectionReader
	compressionType   CompressionType
	compressionOffset int64
}

func (s *Section) Data() (_r0 []byte, _r1 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*Section).Data called on nil"))
	}
	return saferio.ReadData(s.Open(), s.Size)
}

func (f *File) stringTable(link uint32) (_r0 []byte, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).stringTable called on nil"))
	}
	if link <= 0 || link >= uint32(int32(len(f.Sections))) {
		return nil, errors.New(moxierun.Lit("section has invalid string table link"))
	}
	return f.Sections[link].Data()
}

func (s *Section) Open() (_r0 io.ReadSeeker) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*Section).Open called on nil"))
	}
	if s.Type == SHT_NOBITS {
		return io.NewSectionReader(&nobitsSectionReader{}, 0, int64(s.Size))
	}
	var zrd func(io.Reader) (io.ReadCloser, error)
	_ = zrd
	if s.Flags&SHF_COMPRESSED == 0 {
		if !bytes.HasPrefix([]byte(s.Name), moxierun.Lit(".zdebug")) {
			return io.NewSectionReader(s.sr, 0, 1<<63-1)
		}
		b := make([]byte, 12)
		_ = b
		n, _ := s.sr.ReadAt(b, 0)
		_ = n
		if n != 12 || !moxierun.BytesEqual(moxierun.Reslice(b, int32(0), int32(4)), moxierun.Lit("ZLIB")) {
			return io.NewSectionReader(s.sr, 0, 1<<63-1)
		}
		s.compressionOffset = 12
		s.compressionType = COMPRESS_ZLIB
		s.Size = func() uint64 {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint64(moxierun.Reslice(b, int32(4), int32(12)))
		}()
		zrd = zlib.NewReader
	} else if s.Flags&SHF_ALLOC != 0 {
		return &errorReader{&FormatError{int64(s.Offset), moxierun.Lit("SHF_COMPRESSED applies only to non-allocable sections"), moxierun.AsStringerInt32(s.compressionType)}}
	}
	switch s.compressionType {
	case COMPRESS_ZLIB:
		zrd = zlib.NewReader
	case COMPRESS_ZSTD:
		zrd = func(r io.Reader) (io.ReadCloser, error) {
			return io.NopCloser(zstd.NewReader(r)), nil
		}
	}
	if zrd == nil {
		return &errorReader{&FormatError{int64(s.Offset), moxierun.Lit("unknown compression type"), moxierun.AsStringerInt32(s.compressionType)}}
	}
	return &readSeekerFromReader{reset: &sectionResetter{s: s, zrd: zrd}, size: int64(s.Size)}
}

type sectionResetter struct {
	s   *Section
	zrd func(io.Reader) (io.ReadCloser, error)
}

func (o *sectionResetter) reset() (out io.Reader, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*sectionResetter).reset called on nil"))
	}
	fr := io.NewSectionReader(o.s.sr, o.s.compressionOffset, int64(o.s.FileSize)-o.s.compressionOffset)
	_ = fr
	return o.zrd(fr)
}

type ProgHeader struct {
	Type   ProgType
	Flags  ProgFlag
	Off    uint64
	Vaddr  uint64
	Paddr  uint64
	Filesz uint64
	Memsz  uint64
	Align  uint64
}

type Prog struct {
	ProgHeader
	io.ReaderAt
	sr *io.SectionReader
}

func (p *Prog) Open() (_r0 io.ReadSeeker) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*Prog).Open called on nil"))
	}
	return io.NewSectionReader(p.sr, 0, 1<<63-1)
}

type Symbol struct {
	Name         []byte
	Info         byte
	Other        byte
	HasVersion   bool
	VersionIndex VersionIndex
	Section      SectionIndex
	Value        uint64
	Size         uint64
	Version      []byte
	Library      []byte
}

type FormatError struct {
	off int64
	msg []byte
	val fmt.Stringer
}

func (e FormatError) Error() (_r0 string) {
	msg := []byte(e.msg)
	_ = msg
	if e.val != nil {
		msg = moxierun.Concat([]byte(msg), []byte(fmt.Sprintf(moxierun.Lit(" '%v' "), e.val)))
	}
	msg = moxierun.Concat([]byte(msg), []byte(fmt.Sprintf(moxierun.Lit("in record at byte %#x"), e.off)))
	return string(msg)
}

func (e FormatError) String() (_r0 string) { return string(e.Error()) }

func Open(name []byte) (_r0 *File, _r1 error) {
	f, err := os.Open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	ff, err := NewFile(f)
	_ = ff
	_ = err
	if err != nil {
		f.Close()
		return nil, err
	}
	ff.closer = f
	return ff, nil
}

func (f *File) Close() (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).Close called on nil"))
	}
	var err error
	_ = err
	if f.closer != nil {
		err = f.closer.Close()
		f.closer = nil
	}
	return err
}

func (f *File) SectionByType(typ SectionType) (_r0 *Section) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).SectionByType called on nil"))
	}
	for _, s := range f.Sections {
		_ = s
		if s.Type == typ {
			return s
		}
	}
	return nil
}

type elfHdrOffsets struct {
	size      int32
	typ       int32
	machine   int32
	version   int32
	entry     int32
	phoff     int32
	shoff     int32
	phentsize int32
	phnum     int32
	shentsize int32
	shnum     int32
	shstrndx  int32
}

var elf32Hdr = elfHdrOffsets{52, 16, 18, 20, 24, 28, 32, 42, 44, 46, 48, 50}

var elf64Hdr = elfHdrOffsets{64, 16, 18, 20, 24, 32, 40, 54, 56, 58, 60, 62}

func NewFile(r io.ReaderAt) (_r0 *File, _r1 error) {
	sr := io.NewSectionReader(r, 0, 1<<63-1)
	_ = sr

	ident := make([]byte, 16)
	_ = ident
	if _, rerr := r.ReadAt(ident, 0); rerr != nil {
		return nil, rerr
	}
	if ident[0] != '\x7f' || ident[1] != 'E' || ident[2] != 'L' || ident[3] != 'F' {
		return nil, &FormatError{0, moxierun.Lit("bad magic number"), moxierun.AsStringer(moxierun.Reslice(ident, int32(0), int32(4)))}
	}
	f := &File{}
	_ = f
	f.Class = Class(ident[EI_CLASS])
	switch f.Class {
	case ELFCLASS32:
	case ELFCLASS64:

	default:
		return nil, &FormatError{0, moxierun.Lit("unknown ELF class"), moxierun.AsStringerUint32(f.Class)}
	}
	f.Data = Data(ident[EI_DATA])
	var bo binary.ByteOrder
	_ = bo
	switch f.Data {
	case ELFDATA2LSB:
		bo = binary.LittleEndian()
	case ELFDATA2MSB:
		bo = binary.BigEndian()
	default:
		return nil, &FormatError{0, moxierun.Lit("unknown ELF data encoding"), moxierun.AsStringerUint32(f.Data)}
	}
	f.ByteOrder = bo
	f.Version = Version(ident[EI_VERSION])
	if f.Version != EV_CURRENT {
		return nil, &FormatError{0, moxierun.Lit("unknown ELF version"), moxierun.AsStringerUint32(f.Version)}
	}
	f.OSABI = OSABI(ident[EI_OSABI])
	f.ABIVersion = ident[EI_ABIVERSION]

	var phoff int64
	_ = phoff
	var phentsize, phnum int32
	_ = phentsize
	_ = phnum
	var shoff int64
	_ = shoff
	var shentsize, shnum, shstrndx int32
	_ = shentsize
	_ = shnum
	_ = shstrndx
	switch f.Class {
	case ELFCLASS32:
		off := elf32Hdr
		data := make([]byte, off.size)
		if _, derr := sr.ReadAt(data, 0); derr != nil {
			return nil, derr
		}
		f.Type = Type(bo.Uint16(moxierun.Reslice(data, int32(off.typ), int32(len(data)))))
		f.Machine = Machine(bo.Uint16(moxierun.Reslice(data, int32(off.machine), int32(len(data)))))
		f.Entry = uint64(bo.Uint32(moxierun.Reslice(data, int32(off.entry), int32(len(data)))))
		if v := Version(bo.Uint32(moxierun.Reslice(data, int32(off.version), int32(len(data))))); v != f.Version {
			return nil, &FormatError{0, moxierun.Lit("mismatched ELF version"), moxierun.AsStringerUint32(v)}
		}
		phoff = int64(bo.Uint32(moxierun.Reslice(data, int32(off.phoff), int32(len(data)))))
		phentsize = int32(bo.Uint16(moxierun.Reslice(data, int32(off.phentsize), int32(len(data)))))
		phnum = int32(bo.Uint16(moxierun.Reslice(data, int32(off.phnum), int32(len(data)))))
		shoff = int64(bo.Uint32(moxierun.Reslice(data, int32(off.shoff), int32(len(data)))))
		shentsize = int32(bo.Uint16(moxierun.Reslice(data, int32(off.shentsize), int32(len(data)))))
		shnum = int32(bo.Uint16(moxierun.Reslice(data, int32(off.shnum), int32(len(data)))))
		shstrndx = int32(bo.Uint16(moxierun.Reslice(data, int32(off.shstrndx), int32(len(data)))))
	case ELFCLASS64:
		off := elf64Hdr
		data := make([]byte, off.size)
		if _, derr := sr.ReadAt(data, 0); derr != nil {
			return nil, derr
		}
		f.Type = Type(bo.Uint16(moxierun.Reslice(data, int32(off.typ), int32(len(data)))))
		f.Machine = Machine(bo.Uint16(moxierun.Reslice(data, int32(off.machine), int32(len(data)))))
		f.Entry = bo.Uint64(moxierun.Reslice(data, int32(off.entry), int32(len(data))))
		if v := Version(bo.Uint32(moxierun.Reslice(data, int32(off.version), int32(len(data))))); v != f.Version {
			return nil, &FormatError{0, moxierun.Lit("mismatched ELF version"), moxierun.AsStringerUint32(v)}
		}
		phoff = int64(bo.Uint64(moxierun.Reslice(data, int32(off.phoff), int32(len(data)))))
		phentsize = int32(bo.Uint16(moxierun.Reslice(data, int32(off.phentsize), int32(len(data)))))
		phnum = int32(bo.Uint16(moxierun.Reslice(data, int32(off.phnum), int32(len(data)))))
		shoff = int64(bo.Uint64(moxierun.Reslice(data, int32(off.shoff), int32(len(data)))))
		shentsize = int32(bo.Uint16(moxierun.Reslice(data, int32(off.shentsize), int32(len(data)))))
		shnum = int32(bo.Uint16(moxierun.Reslice(data, int32(off.shnum), int32(len(data)))))
		shstrndx = int32(bo.Uint16(moxierun.Reslice(data, int32(off.shstrndx), int32(len(data)))))
	}
	if shoff < 0 {
		return nil, &FormatError{0, moxierun.Lit("invalid shoff"), moxierun.AsStringerInt64(shoff)}
	}
	if phoff < 0 {
		return nil, &FormatError{0, moxierun.Lit("invalid phoff"), moxierun.AsStringerInt64(phoff)}
	}
	if shoff == 0 && shnum != 0 {
		return nil, &FormatError{0, moxierun.Lit("invalid ELF shnum for shoff=0"), moxierun.AsStringerInt32(shnum)}
	}
	if shnum > 0 && shstrndx >= shnum {
		return nil, &FormatError{0, moxierun.Lit("invalid ELF shstrndx"), moxierun.AsStringerInt32(shstrndx)}
	}
	var wantPhentsize, wantShentsize int32
	_ = wantPhentsize
	_ = wantShentsize
	switch f.Class {
	case ELFCLASS32:
		wantPhentsize = 8 * 4
		wantShentsize = 10 * 4
	case ELFCLASS64:
		wantPhentsize = 2*4 + 6*8
		wantShentsize = 4*4 + 6*8
	}
	if phnum > 0 && phentsize < wantPhentsize {
		return nil, &FormatError{0, moxierun.Lit("invalid ELF phentsize"), moxierun.AsStringerInt32(phentsize)}
	}

	f.Progs = make([]*Prog, phnum)
	phdata, err := saferio.ReadDataAt(sr, uint64(phnum)*uint64(phentsize), phoff)
	_ = phdata
	_ = err
	if err != nil {
		return nil, err
	}
	for i := int32(0); i < phnum; i++ {
		off := uintptr(i) * uintptr(phentsize)
		_ = off
		p := &Prog{}
		_ = p
		switch f.Class {
		case ELFCLASS32:
			var ph Prog32
			p.ProgHeader = ProgHeader{Type: ProgType(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Type)), int32(len(phdata))))), Flags: ProgFlag(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Flags)), int32(len(phdata))))), Off: uint64(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Off)), int32(len(phdata))))), Vaddr: uint64(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Vaddr)), int32(len(phdata))))), Paddr: uint64(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Paddr)), int32(len(phdata))))), Filesz: uint64(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Filesz)), int32(len(phdata))))), Memsz: uint64(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Memsz)), int32(len(phdata))))), Align: uint64(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Align)), int32(len(phdata)))))}
		case ELFCLASS64:
			var ph Prog64
			p.ProgHeader = ProgHeader{Type: ProgType(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Type)), int32(len(phdata))))), Flags: ProgFlag(bo.Uint32(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Flags)), int32(len(phdata))))), Off: bo.Uint64(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Off)), int32(len(phdata)))), Vaddr: bo.Uint64(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Vaddr)), int32(len(phdata)))), Paddr: bo.Uint64(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Paddr)), int32(len(phdata)))), Filesz: bo.Uint64(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Filesz)), int32(len(phdata)))), Memsz: bo.Uint64(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Memsz)), int32(len(phdata)))), Align: bo.Uint64(moxierun.Reslice(phdata, int32(off+unsafe.Offsetof(ph.Align)), int32(len(phdata))))}
		}
		if int64(p.Off) < 0 {
			return nil, &FormatError{phoff + int64(off), moxierun.Lit("invalid program header offset"), moxierun.AsStringerUint64(p.Off)}
		}
		if int64(p.Filesz) < 0 {
			return nil, &FormatError{phoff + int64(off), moxierun.Lit("invalid program header file size"), moxierun.AsStringerUint64(p.Filesz)}
		}
		p.sr = io.NewSectionReader(r, int64(p.Off), int64(p.Filesz))
		p.ReaderAt = p.sr
		f.Progs[i] = p
	}

	if shoff > 0 && shnum == 0 {
		var typ, link uint32
		_ = typ
		_ = link
		sr.Seek(shoff, io.SeekStart)
		switch f.Class {
		case ELFCLASS32:
			sh := &Section32{}
			if serr := moxierun.BinaryReadAs(sr, bo, sh); serr != nil {
				return nil, serr
			}
			shnum = int32(sh.Size)
			typ = sh.Type
			link = sh.Link
		case ELFCLASS64:
			sh := &Section64{}
			if serr := moxierun.BinaryReadAs(sr, bo, sh); serr != nil {
				return nil, serr
			}
			shnum = int32(sh.Size)
			typ = sh.Type
			link = sh.Link
		}
		if SectionType(typ) != SHT_NULL {
			return nil, &FormatError{shoff, moxierun.Lit("invalid type of the initial section"), moxierun.AsStringerUint32(SectionType(typ))}
		}
		if shnum < int32(SHN_LORESERVE) {
			return nil, &FormatError{shoff, moxierun.Lit("invalid ELF shnum contained in sh_size"), moxierun.AsStringerInt32(shnum)}
		}

		if shstrndx == int32(SHN_XINDEX) {
			shstrndx = int32(link)
			if shstrndx < int32(SHN_LORESERVE) {
				return nil, &FormatError{shoff, moxierun.Lit("invalid ELF shstrndx contained in sh_link"), moxierun.AsStringerInt32(shstrndx)}
			}
		}
	}
	if shnum > 0 && shentsize < wantShentsize {
		return nil, &FormatError{0, moxierun.Lit("invalid ELF shentsize"), moxierun.AsStringerInt32(shentsize)}
	}

	c := saferio.SliceCap[Section](uint64(shnum))
	_ = c
	if c < 0 {
		return nil, &FormatError{0, moxierun.Lit("too many sections"), moxierun.AsStringerInt32(shnum)}
	}
	if shnum > 0 && ((1<<64)-1)/uint64(shnum) < uint64(shentsize) {
		return nil, &FormatError{0, moxierun.Lit("section header overflow"), moxierun.AsStringerInt32(shnum)}
	}
	f.Sections = make([]*Section, 0, c)
	names := make([]uint32, 0, c)
	_ = names
	shdata, err := saferio.ReadDataAt(sr, uint64(shnum)*uint64(shentsize), shoff)
	_ = shdata
	_ = err
	if err != nil {
		return nil, err
	}
	for i := int32(0); i < shnum; i++ {
		off := uintptr(i) * uintptr(shentsize)
		_ = off
		s := &Section{}
		_ = s
		switch f.Class {
		case ELFCLASS32:
			var sh Section32
			names = moxierun.Push(names, bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Name)), int32(len(shdata)))))
			s.SectionHeader = SectionHeader{Type: SectionType(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Type)), int32(len(shdata))))), Flags: SectionFlag(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Flags)), int32(len(shdata))))), Addr: uint64(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Addr)), int32(len(shdata))))), Offset: uint64(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Off)), int32(len(shdata))))), FileSize: uint64(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Size)), int32(len(shdata))))), Link: bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Link)), int32(len(shdata)))), Info: bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Info)), int32(len(shdata)))), Addralign: uint64(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Addralign)), int32(len(shdata))))), Entsize: uint64(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Entsize)), int32(len(shdata)))))}
		case ELFCLASS64:
			var sh Section64
			names = moxierun.Push(names, bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Name)), int32(len(shdata)))))
			s.SectionHeader = SectionHeader{Type: SectionType(bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Type)), int32(len(shdata))))), Flags: SectionFlag(bo.Uint64(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Flags)), int32(len(shdata))))), Offset: bo.Uint64(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Off)), int32(len(shdata)))), FileSize: bo.Uint64(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Size)), int32(len(shdata)))), Addr: bo.Uint64(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Addr)), int32(len(shdata)))), Link: bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Link)), int32(len(shdata)))), Info: bo.Uint32(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Info)), int32(len(shdata)))), Addralign: bo.Uint64(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Addralign)), int32(len(shdata)))), Entsize: bo.Uint64(moxierun.Reslice(shdata, int32(off+unsafe.Offsetof(sh.Entsize)), int32(len(shdata))))}
		}
		if int64(s.Offset) < 0 {
			return nil, &FormatError{shoff + int64(off), moxierun.Lit("invalid section offset"), moxierun.AsStringerInt64(int64(s.Offset))}
		}
		if int64(s.FileSize) < 0 {
			return nil, &FormatError{shoff + int64(off), moxierun.Lit("invalid section size"), moxierun.AsStringerInt64(int64(s.FileSize))}
		}
		s.sr = io.NewSectionReader(r, int64(s.Offset), int64(s.FileSize))
		if s.Flags&SHF_COMPRESSED == 0 {
			s.ReaderAt = s.sr
			s.Size = s.FileSize
		} else {

			switch f.Class {
			case ELFCLASS32:
				var ch Chdr32
				chdata := make([]byte, unsafe.Sizeof(ch))
				if _, cerr := s.sr.ReadAt(chdata, 0); cerr != nil {
					return nil, cerr
				}
				s.compressionType = CompressionType(bo.Uint32(moxierun.Reslice(chdata, int32(unsafe.Offsetof(ch.Type)), int32(len(chdata)))))
				s.Size = uint64(bo.Uint32(moxierun.Reslice(chdata, int32(unsafe.Offsetof(ch.Size)), int32(len(chdata)))))
				s.Addralign = uint64(bo.Uint32(moxierun.Reslice(chdata, int32(unsafe.Offsetof(ch.Addralign)), int32(len(chdata)))))
				s.compressionOffset = int64(unsafe.Sizeof(ch))
			case ELFCLASS64:
				var ch Chdr64
				chdata := make([]byte, unsafe.Sizeof(ch))
				if _, cerr := s.sr.ReadAt(chdata, 0); cerr != nil {
					return nil, cerr
				}
				s.compressionType = CompressionType(bo.Uint32(moxierun.Reslice(chdata, int32(unsafe.Offsetof(ch.Type)), int32(len(chdata)))))
				s.Size = bo.Uint64(moxierun.Reslice(chdata, int32(unsafe.Offsetof(ch.Size)), int32(len(chdata))))
				s.Addralign = bo.Uint64(moxierun.Reslice(chdata, int32(unsafe.Offsetof(ch.Addralign)), int32(len(chdata))))
				s.compressionOffset = int64(unsafe.Sizeof(ch))
			}
		}
		f.Sections = moxierun.Push(f.Sections, s)
	}
	if int32(len(f.Sections)) == 0 {
		return f, nil
	}

	if shstrndx == 0 {

		return f, nil
	}
	shstr := f.Sections[shstrndx]
	_ = shstr
	if shstr.Type != SHT_STRTAB {
		return nil, &FormatError{shoff + int64(shstrndx*shentsize), moxierun.Lit("invalid ELF section name string table type"), moxierun.AsStringerUint32(shstr.Type)}
	}
	shstrtab, err := shstr.Data()
	_ = shstrtab
	_ = err
	if err != nil {
		return nil, err
	}
	for __moxie_i, s := range f.Sections {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		var ok bool
		_ = ok
		s.Name, ok = getString(shstrtab, int32(names[i]))
		if !ok {
			return nil, &FormatError{shoff + int64(i*shentsize), moxierun.Lit("bad section name index"), moxierun.AsStringerUint32(names[i])}
		}
	}
	return f, nil
}

func (f *File) getSymbols(typ SectionType) (_r0 []Symbol, _r1 []byte, _r2 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).getSymbols called on nil"))
	}
	switch f.Class {
	case ELFCLASS64:
		return f.getSymbols64(typ)
	case ELFCLASS32:
		return f.getSymbols32(typ)
	}
	return nil, nil, errors.New(moxierun.Lit("not implemented"))
}

var ErrNoSymbols error

func (f *File) getSymbols32(typ SectionType) (_r0 []Symbol, _r1 []byte, _r2 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).getSymbols32 called on nil"))
	}
	symtabSection := f.SectionByType(typ)
	_ = symtabSection
	if symtabSection == nil {
		return nil, nil, ErrNoSymbols
	}
	data, err := symtabSection.Data()
	_ = data
	_ = err
	if err != nil {
		return nil, nil, fmt.Errorf(moxierun.Lit("cannot load symbol section: %w"), err)
	}
	if int32(len(data)) == 0 {
		return nil, nil, errors.New(moxierun.Lit("symbol section is empty"))
	}
	if int32(len(data))%Sym32Size != 0 {
		return nil, nil, errors.New(moxierun.Lit("length of symbol section is not a multiple of SymSize"))
	}
	strdata, err := f.stringTable(symtabSection.Link)
	_ = strdata
	_ = err
	if err != nil {
		return nil, nil, fmt.Errorf(moxierun.Lit("cannot load string table section: %w"), err)
	}

	pos := int32(Sym32Size)
	_ = pos
	symbols := make([]Symbol, ((int32(len(data)) - pos) / Sym32Size))
	_ = symbols
	var i int32 = 0
	_ = i
	var sym Sym32
	_ = sym

	for int32(len(data))-pos >= Sym32Size {
		sym.Name = f.ByteOrder.Uint32(moxierun.Reslice(data, int32(pos+0), int32(pos+4)))
		sym.Value = f.ByteOrder.Uint32(moxierun.Reslice(data, int32(pos+4), int32(pos+8)))
		sym.Size = f.ByteOrder.Uint32(moxierun.Reslice(data, int32(pos+8), int32(pos+12)))
		sym.Info = data[pos+12]
		sym.Other = data[pos+13]
		sym.Shndx = f.ByteOrder.Uint16(moxierun.Reslice(data, int32(pos+14), int32(pos+16)))
		str, _ := getString(strdata, int32(sym.Name))
		_ = str
		symbols[i].Name = []byte(str)
		symbols[i].Info = sym.Info
		symbols[i].Other = sym.Other
		symbols[i].Section = SectionIndex(sym.Shndx)
		symbols[i].Value = uint64(sym.Value)
		symbols[i].Size = uint64(sym.Size)
		i++
		pos += Sym32Size
	}
	return moxierun.Clone(symbols), []byte(strdata), nil
}

func (f *File) getSymbols64(typ SectionType) (_r0 []Symbol, _r1 []byte, _r2 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).getSymbols64 called on nil"))
	}
	symtabSection := f.SectionByType(typ)
	_ = symtabSection
	if symtabSection == nil {
		return nil, nil, ErrNoSymbols
	}
	data, err := symtabSection.Data()
	_ = data
	_ = err
	if err != nil {
		return nil, nil, fmt.Errorf(moxierun.Lit("cannot load symbol section: %w"), err)
	}
	if int32(len(data))%Sym64Size != 0 {
		return nil, nil, errors.New(moxierun.Lit("length of symbol section is not a multiple of Sym64Size"))
	}
	strdata, err := f.stringTable(symtabSection.Link)
	_ = strdata
	_ = err
	if err != nil {
		return nil, nil, fmt.Errorf(moxierun.Lit("cannot load string table section: %w"), err)
	}

	pos := int32(Sym64Size)
	_ = pos
	symbols := make([]Symbol, ((int32(len(data)) - pos) / Sym64Size))
	_ = symbols
	var i int32 = 0
	_ = i
	var sym Sym64
	_ = sym

	for int32(len(data))-pos >= Sym64Size {
		sym.Name = f.ByteOrder.Uint32(moxierun.Reslice(data, int32(pos+0), int32(pos+4)))
		sym.Info = data[pos+4]
		sym.Other = data[pos+5]
		sym.Shndx = f.ByteOrder.Uint16(moxierun.Reslice(data, int32(pos+6), int32(pos+8)))
		sym.Value = f.ByteOrder.Uint64(moxierun.Reslice(data, int32(pos+8), int32(pos+16)))
		sym.Size = f.ByteOrder.Uint64(moxierun.Reslice(data, int32(pos+16), int32(pos+24)))
		str, _ := getString(strdata, int32(sym.Name))
		_ = str
		symbols[i].Name = []byte(str)
		symbols[i].Info = sym.Info
		symbols[i].Other = sym.Other
		symbols[i].Section = SectionIndex(sym.Shndx)
		symbols[i].Value = sym.Value
		symbols[i].Size = sym.Size
		i++
		pos += Sym64Size
	}
	return moxierun.Clone(symbols), []byte(strdata), nil
}

func getString(section []byte, start int32) (_r0 []byte, _r1 bool) {
	if start < 0 || start >= int32(len(section)) {
		return moxierun.Lit(""), false
	}
	for end := start; end < int32(len(section)); end++ {
		if section[end] == 0 {
			return []byte(moxierun.Reslice(section, int32(start), int32(end))), true
		}
	}
	return moxierun.Lit(""), false
}

func (f *File) Section(name []byte) (_r0 *Section) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).Section called on nil"))
	}
	for _, s := range f.Sections {
		_ = s
		if moxierun.BytesEqual([]byte(s.Name), []byte(name)) {
			return s
		}
	}
	return nil
}

func (f *File) applyRelocations(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocations called on nil"))
	}
	switch {
	case f.Class == ELFCLASS64 && f.Machine == EM_X86_64:
		return f.applyRelocationsAMD64(dst, rels)
	case f.Class == ELFCLASS32 && f.Machine == EM_386:
		return f.applyRelocations386(dst, rels)
	case f.Class == ELFCLASS32 && f.Machine == EM_ARM:
		return f.applyRelocationsARM(dst, rels)
	case f.Class == ELFCLASS64 && f.Machine == EM_AARCH64:
		return f.applyRelocationsARM64(dst, rels)
	case f.Class == ELFCLASS32 && f.Machine == EM_PPC:
		return f.applyRelocationsPPC(dst, rels)
	case f.Class == ELFCLASS64 && f.Machine == EM_PPC64:
		return f.applyRelocationsPPC64(dst, rels)
	case f.Class == ELFCLASS32 && f.Machine == EM_MIPS:
		return f.applyRelocationsMIPS(dst, rels)
	case f.Class == ELFCLASS64 && f.Machine == EM_MIPS:
		return f.applyRelocationsMIPS64(dst, rels)
	case f.Class == ELFCLASS64 && f.Machine == EM_LOONGARCH:
		return f.applyRelocationsLOONG64(dst, rels)
	case f.Class == ELFCLASS64 && f.Machine == EM_RISCV:
		return f.applyRelocationsRISCV64(dst, rels)
	case f.Class == ELFCLASS64 && f.Machine == EM_S390:
		return f.applyRelocationss390x(dst, rels)
	case f.Class == ELFCLASS64 && f.Machine == EM_SPARCV9:
		return f.applyRelocationsSPARC64(dst, rels)
	default:
		return errors.New(moxierun.Lit("applyRelocations: not implemented"))
	}
	panic("moxie: unreachable")
}

func canApplyRelocation(sym *Symbol) (_r0 bool) {
	return sym.Section != SHN_UNDEF && sym.Section < SHN_LORESERVE
}

func (f *File) applyRelocationsAMD64(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsAMD64 called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		symNo := rela.Info >> 32
		_ = symNo
		t := R_X86_64(rela.Info & 0xffff)
		_ = t
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}

		switch t {
		case R_X86_64_64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_X86_64_32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocations386(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocations386 called on nil"))
	}

	if int32(len(rels))%8 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 8"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rel Rel32
	_ = rel
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rel)
		symNo := rel.Info >> 8
		_ = symNo
		t := R_386(rel.Info & 0xff)
		_ = t
		if symNo == 0 || symNo > uint32(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if t == R_386_32 {
			if rel.Off+4 >= uint32(int32(len(dst))) {
				continue
			}
			val := f.ByteOrder.Uint32(moxierun.Reslice(dst, int32(rel.Off), int32(rel.Off+4)))
			_ = val
			val += uint32(sym.Value)
			f.ByteOrder.PutUint32At(dst, int32(rel.Off), val)
		}
	}
	return nil
}

func (f *File) applyRelocationsARM(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsARM called on nil"))
	}

	if int32(len(rels))%8 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 8"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rel Rel32
	_ = rel
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rel)
		symNo := rel.Info >> 8
		_ = symNo
		t := R_ARM(rel.Info & 0xff)
		_ = t
		if symNo == 0 || symNo > uint32(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		switch t {
		case R_ARM_ABS32:
			if rel.Off+4 >= uint32(int32(len(dst))) {
				continue
			}
			val := f.ByteOrder.Uint32(moxierun.Reslice(dst, int32(rel.Off), int32(rel.Off+4)))
			val += uint32(sym.Value)
			f.ByteOrder.PutUint32At(dst, int32(rel.Off), val)
		}
	}
	return nil
}

func (f *File) applyRelocationsARM64(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsARM64 called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		symNo := rela.Info >> 32
		_ = symNo
		t := R_AARCH64(rela.Info & 0xffff)
		_ = t
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}

		switch t {
		case R_AARCH64_ABS64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_AARCH64_ABS32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocationsPPC(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsPPC called on nil"))
	}

	if int32(len(rels))%12 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 12"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela32
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		symNo := rela.Info >> 8
		_ = symNo
		t := R_PPC(rela.Info & 0xff)
		_ = t
		if symNo == 0 || symNo > uint32(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}
		switch t {
		case R_PPC_ADDR32:
			if rela.Off+4 >= uint32(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocationsPPC64(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsPPC64 called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		symNo := rela.Info >> 32
		_ = symNo
		t := R_PPC64(rela.Info & 0xffff)
		_ = t
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}
		switch t {
		case R_PPC64_ADDR64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_PPC64_ADDR32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocationsMIPS(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsMIPS called on nil"))
	}

	if int32(len(rels))%8 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 8"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rel Rel32
	_ = rel
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rel)
		symNo := rel.Info >> 8
		_ = symNo
		t := R_MIPS(rel.Info & 0xff)
		_ = t
		if symNo == 0 || symNo > uint32(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		switch t {
		case R_MIPS_32:
			if rel.Off+4 >= uint32(int32(len(dst))) {
				continue
			}
			val := f.ByteOrder.Uint32(moxierun.Reslice(dst, int32(rel.Off), int32(rel.Off+4)))
			val += uint32(sym.Value)
			f.ByteOrder.PutUint32At(dst, int32(rel.Off), val)
		}
	}
	return nil
}

func (f *File) applyRelocationsMIPS64(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsMIPS64 called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		var symNo uint64
		_ = symNo
		var t R_MIPS
		_ = t
		if f.ByteOrder == binary.BigEndian() {
			symNo = rela.Info >> 32
			t = R_MIPS(rela.Info & 0xff)
		} else {
			symNo = rela.Info & 0xffffffff
			t = R_MIPS(rela.Info >> 56)
		}
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}
		switch t {
		case R_MIPS_64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_MIPS_32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocationsLOONG64(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsLOONG64 called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		var symNo uint64
		_ = symNo
		var t R_LARCH
		_ = t
		symNo = rela.Info >> 32
		t = R_LARCH(rela.Info & 0xffff)
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}
		switch t {
		case R_LARCH_64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_LARCH_32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocationsRISCV64(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsRISCV64 called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		symNo := rela.Info >> 32
		_ = symNo
		t := R_RISCV(rela.Info & 0xffff)
		_ = t
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}
		switch t {
		case R_RISCV_64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_RISCV_32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocationss390x(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationss390x called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		symNo := rela.Info >> 32
		_ = symNo
		t := R_390(rela.Info & 0xffff)
		_ = t
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}
		switch t {
		case R_390_64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_390_32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func (f *File) applyRelocationsSPARC64(dst []byte, rels []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).applyRelocationsSPARC64 called on nil"))
	}

	if int32(len(rels))%24 != 0 {
		return errors.New(moxierun.Lit("length of relocation section is not a multiple of 24"))
	}
	symbols, _, err := f.getSymbols(SHT_SYMTAB)
	_ = symbols
	_ = err
	if err != nil {
		return err
	}
	b := bytes.NewReader(rels)
	_ = b
	var rela Rela64
	_ = rela
	for b.Len() > 0 {
		moxierun.BinaryReadAs(b, f.ByteOrder, &rela)
		symNo := rela.Info >> 32
		_ = symNo
		t := R_SPARC(rela.Info & 0xff)
		_ = t
		if symNo == 0 || symNo > uint64(int32(len(symbols))) {
			continue
		}
		sym := &symbols[symNo-1]
		_ = sym
		if !canApplyRelocation(sym) {
			continue
		}
		switch t {
		case R_SPARC_64, R_SPARC_UA64:
			if rela.Off+8 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val64 := sym.Value + uint64(rela.Addend)
			f.ByteOrder.PutUint64At(dst, int32(rela.Off), val64)
		case R_SPARC_32, R_SPARC_UA32:
			if rela.Off+4 >= uint64(int32(len(dst))) || rela.Addend < 0 {
				continue
			}
			val32 := uint32(sym.Value) + uint32(rela.Addend)
			f.ByteOrder.PutUint32At(dst, int32(rela.Off), val32)
		}
	}
	return nil
}

func dwarfSectionData(f *File, i int32, s *Section) (out []byte, oerr error) {
	b, derr := s.Data()
	_ = b
	_ = derr
	if derr != nil && uint64(int32(len(b))) < s.Size {
		return nil, derr
	}
	if f.Type == ET_EXEC {

		return []byte(b), nil
	}
	for _, r := range f.Sections {
		_ = r
		if r.Type != SHT_RELA && r.Type != SHT_REL {
			continue
		}
		if int32(r.Info) != i {
			continue
		}
		rd, rerr := r.Data()
		_ = rd
		_ = rerr
		if rerr != nil {
			return nil, rerr
		}
		rerr = f.applyRelocations(b, rd)
		if rerr != nil {
			return nil, rerr
		}
	}
	return []byte(b), nil
}

func (f *File) DWARF() (_r0 *dwarf.Data, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).DWARF called on nil"))
	}
	dwarfSuffix := func(s *Section) []byte {
		switch {
		case bytes.HasPrefix([]byte(s.Name), moxierun.Lit(".debug_")):
			return s.Name[7:]
		case bytes.HasPrefix([]byte(s.Name), moxierun.Lit(".zdebug_")):
			return s.Name[8:]
		default:
			return moxierun.Lit("")
		}
		panic("moxie: unreachable")
	}
	_ = dwarfSuffix

	var dat = map[string][]byte{"abbrev": nil, "info": nil, "str": nil, "line": nil, "ranges": nil}
	_ = dat
	for __moxie_i, s := range f.Sections {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		suffix := []byte(dwarfSuffix(s))
		_ = suffix
		if int32(len(suffix)) == 0 {
			continue
		}
		if _, ok := dat[string(suffix)]; !ok {
			continue
		}
		b, aerr := dwarfSectionData(f, i, s)
		_ = b
		_ = aerr
		if aerr != nil {
			return nil, aerr
		}
		dat[string(suffix)] = b
	}
	d, err := dwarf.New(dat[string("abbrev")], nil, nil, dat[string("info")], dat[string("line")], nil, dat[string("ranges")], dat[string("str")])
	_ = d
	_ = err
	if err != nil {
		return nil, err
	}

	for __moxie_i, s := range f.Sections {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		suffix := []byte(dwarfSuffix(s))
		_ = suffix
		if int32(len(suffix)) == 0 {
			continue
		}
		if _, ok := dat[string(suffix)]; ok {

			continue
		}
		b, aerr := dwarfSectionData(f, i, s)
		_ = b
		_ = aerr
		if aerr != nil {
			return nil, aerr
		}
		if moxierun.BytesEqual([]byte(suffix), moxierun.Lit("types")) {
			if terr := d.AddTypes(fmt.Sprintf(moxierun.Lit("types-%d"), i), b); terr != nil {
				return nil, terr
			}
		} else {
			if serr := d.AddSection(moxierun.Concat(moxierun.Lit(".debug_"), []byte(suffix)), b); serr != nil {
				return nil, serr
			}
		}
	}
	return d, nil
}

func (f *File) Symbols() (_r0 []Symbol, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).Symbols called on nil"))
	}
	sym, _, err := f.getSymbols(SHT_SYMTAB)
	_ = sym
	_ = err
	return moxierun.Clone(sym), err
}

func (f *File) DynamicSymbols() (_r0 []Symbol, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).DynamicSymbols called on nil"))
	}
	sym, str, err := f.getSymbols(SHT_DYNSYM)
	_ = sym
	_ = str
	_ = err
	if err != nil {
		return nil, err
	}
	hasVersions, err := f.gnuVersionInit(str)
	_ = hasVersions
	_ = err
	if err != nil {
		return nil, err
	}
	if hasVersions {
		for __moxie_i := range sym {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			sym[i].HasVersion, sym[i].VersionIndex, sym[i].Version, sym[i].Library = f.gnuVersion(i)
		}
	}
	return moxierun.Clone(sym), nil
}

type ImportedSymbol struct {
	Name    []byte
	Version []byte
	Library []byte
}

func (f *File) ImportedSymbols() (_r0 []ImportedSymbol, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).ImportedSymbols called on nil"))
	}
	sym, str, err := f.getSymbols(SHT_DYNSYM)
	_ = sym
	_ = str
	_ = err
	if err != nil {
		return nil, err
	}
	if _, verr := f.gnuVersionInit(str); verr != nil {
		return nil, verr
	}
	var all []ImportedSymbol
	_ = all
	for __moxie_i, s := range sym {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		if ST_BIND(s.Info) == STB_GLOBAL && s.Section == SHN_UNDEF {
			all = moxierun.Push(all, ImportedSymbol{Name: []byte(s.Name)})
			isym := &all[int32(len(all))-1]
			_ = isym
			_, _, isym.Version, isym.Library = f.gnuVersion(i)
		}
	}
	return moxierun.Clone(all), nil
}

type VersionIndex uint16

func (vi VersionIndex) IsHidden() (_r0 bool) { return vi&0x8000 != 0 }

func (vi VersionIndex) Index() (_r0 uint16) { return uint16(vi & 0x7fff) }

type DynamicVersion struct {
	Name  []byte
	Index uint16
	Flags DynamicVersionFlag
	Deps  [][]byte
}

type DynamicVersionNeed struct {
	Name  []byte
	Needs []DynamicVersionDep
}

type DynamicVersionDep struct {
	Flags DynamicVersionFlag
	Index uint16
	Dep   []byte
}

func (f *File) dynamicVersions(str []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).dynamicVersions called on nil"))
	}
	if f.dynVers != nil {

		return nil
	}

	vd := f.SectionByType(SHT_GNU_VERDEF)
	_ = vd
	if vd == nil {
		return nil
	}
	d, _ := vd.Data()
	_ = d
	var dynVers []DynamicVersion
	_ = dynVers
	var version uint16
	_ = version
	var flags DynamicVersionFlag
	_ = flags
	var ndx uint16
	_ = ndx
	var cnt uint16
	_ = cnt
	var aux uint32
	_ = aux
	var next uint32
	_ = next
	var name []byte
	_ = name
	var depName []byte
	_ = depName
	var deps [][]byte
	_ = deps
	var j int32
	_ = j
	var vname uint32
	_ = vname
	var vnext uint32
	_ = vnext
	var c int32
	_ = c
	var i int32 = 0
	_ = i
	for {
		if i+20 > int32(len(d)) {
			break
		}
		version = f.ByteOrder.Uint16(moxierun.Reslice(d, int32(i), int32(i+2)))
		if version != 1 {
			return &FormatError{int64(vd.Offset + uint64(i)), moxierun.Lit("unexpected dynamic version"), moxierun.AsStringerUint32(version)}
		}
		flags = DynamicVersionFlag(f.ByteOrder.Uint16(moxierun.Reslice(d, int32(i+2), int32(i+4))))
		ndx = f.ByteOrder.Uint16(moxierun.Reslice(d, int32(i+4), int32(i+6)))
		cnt = f.ByteOrder.Uint16(moxierun.Reslice(d, int32(i+6), int32(i+8)))
		aux = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(i+12), int32(i+16)))
		next = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(i+16), int32(i+20)))
		if cnt == 0 {
			return &FormatError{int64(vd.Offset + uint64(i)), moxierun.Lit("dynamic version has no name"), nil}
		}
		name = moxierun.Lit("")
		depName = moxierun.Lit("")
		deps = nil
		j = i + int32(aux)
		for c = 0; c < int32(cnt); c++ {
			if j+8 > int32(len(d)) {
				break
			}
			vname = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(j), int32(j+4)))
			vnext = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(j+4), int32(j+8)))
			depName, _ = getString(str, int32(vname))
			if c == 0 {
				name = []byte(depName)
			} else {
				deps = moxierun.Push(deps, []byte(depName))
			}
			j += int32(vnext)
		}
		dynVers = moxierun.Push(dynVers, DynamicVersion{Name: []byte(name), Index: ndx, Flags: flags, Deps: deps})
		if next == 0 {
			break
		}
		i += int32(next)
	}
	f.dynVers = dynVers
	return nil
}

func (f *File) DynamicVersions() (_r0 []DynamicVersion, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).DynamicVersions called on nil"))
	}
	if f.dynVers == nil {
		_, str, err := f.getSymbols(SHT_DYNSYM)
		_ = str
		_ = err
		if err != nil {
			return nil, err
		}
		hasVersions, err := f.gnuVersionInit(str)
		_ = hasVersions
		_ = err
		if err != nil {
			return nil, err
		}
		if !hasVersions {
			return nil, errors.New(moxierun.Lit("DynamicVersions: missing version table"))
		}
	}
	return moxierun.Clone(f.dynVers), nil
}

func (f *File) dynamicVersionNeeds(str []byte) (_r0 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).dynamicVersionNeeds called on nil"))
	}
	if f.dynVerNeeds != nil {

		return nil
	}

	vn := f.SectionByType(SHT_GNU_VERNEED)
	_ = vn
	if vn == nil {
		return nil
	}
	d, _ := vn.Data()
	_ = d
	var dynVerNeeds []DynamicVersionNeed
	_ = dynVerNeeds
	var vers uint16
	_ = vers
	var cnt uint16
	_ = cnt
	var fileoff uint32
	_ = fileoff
	var aux uint32
	_ = aux
	var next uint32
	_ = next
	var file []byte
	_ = file
	var deps []DynamicVersionDep
	_ = deps
	var j int32
	_ = j
	var flags DynamicVersionFlag
	_ = flags
	var index uint16
	_ = index
	var nameoff uint32
	_ = nameoff
	var dnext uint32
	_ = dnext
	var depName []byte
	_ = depName
	var c int32
	_ = c
	var i int32 = 0
	_ = i
	for {
		if i+16 > int32(len(d)) {
			break
		}
		vers = f.ByteOrder.Uint16(moxierun.Reslice(d, int32(i), int32(i+2)))
		if vers != 1 {
			return &FormatError{int64(vn.Offset + uint64(i)), moxierun.Lit("unexpected dynamic need version"), moxierun.AsStringerUint32(vers)}
		}
		cnt = f.ByteOrder.Uint16(moxierun.Reslice(d, int32(i+2), int32(i+4)))
		fileoff = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(i+4), int32(i+8)))
		aux = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(i+8), int32(i+12)))
		next = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(i+12), int32(i+16)))
		file, _ = getString(str, int32(fileoff))
		deps = nil
		j = i + int32(aux)
		for c = 0; c < int32(cnt); c++ {
			if j+16 > int32(len(d)) {
				break
			}
			flags = DynamicVersionFlag(f.ByteOrder.Uint16(moxierun.Reslice(d, int32(j+4), int32(j+6))))
			index = f.ByteOrder.Uint16(moxierun.Reslice(d, int32(j+6), int32(j+8)))
			nameoff = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(j+8), int32(j+12)))
			dnext = f.ByteOrder.Uint32(moxierun.Reslice(d, int32(j+12), int32(j+16)))
			depName, _ = getString(str, int32(nameoff))
			deps = moxierun.Push(deps, DynamicVersionDep{Flags: flags, Index: index, Dep: []byte(depName)})
			if dnext == 0 {
				break
			}
			j += int32(dnext)
		}
		dynVerNeeds = moxierun.Push(dynVerNeeds, DynamicVersionNeed{Name: []byte(file), Needs: deps})
		if next == 0 {
			break
		}
		i += int32(next)
	}
	f.dynVerNeeds = dynVerNeeds
	return nil
}

func (f *File) DynamicVersionNeeds() (_r0 []DynamicVersionNeed, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).DynamicVersionNeeds called on nil"))
	}
	if f.dynVerNeeds == nil {
		_, str, err := f.getSymbols(SHT_DYNSYM)
		_ = str
		_ = err
		if err != nil {
			return nil, err
		}
		hasVersions, err := f.gnuVersionInit(str)
		_ = hasVersions
		_ = err
		if err != nil {
			return nil, err
		}
		if !hasVersions {
			return nil, errors.New(moxierun.Lit("DynamicVersionNeeds: missing version table"))
		}
	}
	return moxierun.Clone(f.dynVerNeeds), nil
}

func (f *File) gnuVersionInit(str []byte) (_r0 bool, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).gnuVersionInit called on nil"))
	}

	vs := f.SectionByType(SHT_GNU_VERSYM)
	_ = vs
	if vs == nil {
		return false, nil
	}
	d, _ := vs.Data()
	_ = d
	f.gnuVersym = d
	if err := f.dynamicVersions(str); err != nil {
		return false, err
	}
	if err := f.dynamicVersionNeeds(str); err != nil {
		return false, err
	}
	return true, nil
}

func (f *File) gnuVersion(i int32) (hasVersion bool, versionIndex VersionIndex, version []byte, library []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).gnuVersion called on nil"))
	}

	i = (i + 1) * 2
	if i >= int32(len(f.gnuVersym)) {
		return false, 0, moxierun.Lit(""), moxierun.Lit("")
	}
	s := moxierun.Reslice(f.gnuVersym, int32(i), int32(len(f.gnuVersym)))
	_ = s
	if int32(len(s)) < 2 {
		return false, 0, moxierun.Lit(""), moxierun.Lit("")
	}
	vi := VersionIndex(f.ByteOrder.Uint16(s))
	_ = vi
	ndx := vi.Index()
	_ = ndx
	if ndx == 0 || ndx == 1 {
		return true, vi, moxierun.Lit(""), moxierun.Lit("")
	}
	for _, v := range f.dynVerNeeds {
		_ = v
		for _, n := range v.Needs {
			_ = n
			if ndx == n.Index {
				return true, vi, []byte(n.Dep), []byte(v.Name)
			}
		}
	}
	for _, v := range f.dynVers {
		_ = v
		if ndx == v.Index {
			return true, vi, []byte(v.Name), moxierun.Lit("")
		}
	}
	return false, 0, moxierun.Lit(""), moxierun.Lit("")
}

func (f *File) ImportedLibraries() (_r0 [][]byte, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).ImportedLibraries called on nil"))
	}
	return f.DynString(DT_NEEDED)
}

func (f *File) DynString(tag DynTag) (_r0 [][]byte, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).DynString called on nil"))
	}
	switch tag {
	case DT_NEEDED, DT_SONAME, DT_RPATH, DT_RUNPATH:
	default:
		return nil, fmt.Errorf(moxierun.Lit("non-string-valued tag %v"), tag)
	}
	ds := f.SectionByType(SHT_DYNAMIC)
	_ = ds
	if ds == nil {

		return nil, nil
	}
	d, err := ds.Data()
	_ = d
	_ = err
	if err != nil {
		return nil, err
	}
	var dynSize int32 = 8
	_ = dynSize
	if f.Class == ELFCLASS64 {
		dynSize = 16
	}
	if int32(len(d))%dynSize != 0 {
		return nil, errors.New(moxierun.Lit("length of dynamic section is not a multiple of dynamic entry size"))
	}
	str, err := f.stringTable(ds.Link)
	_ = str
	_ = err
	if err != nil {
		return nil, err
	}
	var all [][]byte
	_ = all

	pos := int32(0)
	_ = pos
	for int32(len(d))-pos > 0 {
		var t DynTag
		_ = t
		var v uint64
		_ = v
		switch f.Class {
		case ELFCLASS32:
			t = DynTag(f.ByteOrder.Uint32(moxierun.Reslice(d, int32(pos+0), int32(pos+4))))
			v = uint64(f.ByteOrder.Uint32(moxierun.Reslice(d, int32(pos+4), int32(pos+8))))
			pos += 8
		case ELFCLASS64:
			t = DynTag(f.ByteOrder.Uint64(moxierun.Reslice(d, int32(pos+0), int32(pos+8))))
			v = f.ByteOrder.Uint64(moxierun.Reslice(d, int32(pos+8), int32(pos+16)))
			pos += 16
		}
		if t == tag {
			s, ok := getString(str, int32(v))
			_ = s
			_ = ok
			if ok {
				all = moxierun.Push(all, []byte(s))
			}
		}
	}
	return moxierun.Clone(all), nil
}

func (f *File) DynValue(tag DynTag) (_r0 []uint64, _r1 error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elf.(*File).DynValue called on nil"))
	}
	ds := f.SectionByType(SHT_DYNAMIC)
	_ = ds
	if ds == nil {
		return nil, nil
	}
	d, err := ds.Data()
	_ = d
	_ = err
	if err != nil {
		return nil, err
	}
	var dynSize int32 = 8
	_ = dynSize
	if f.Class == ELFCLASS64 {
		dynSize = 16
	}
	if int32(len(d))%dynSize != 0 {
		return nil, errors.New(moxierun.Lit("length of dynamic section is not a multiple of dynamic entry size"))
	}

	var vals []uint64
	_ = vals

	pos := int32(0)
	_ = pos
	for int32(len(d))-pos > 0 {
		var t DynTag
		_ = t
		var v uint64
		_ = v
		switch f.Class {
		case ELFCLASS32:
			t = DynTag(f.ByteOrder.Uint32(moxierun.Reslice(d, int32(pos+0), int32(pos+4))))
			v = uint64(f.ByteOrder.Uint32(moxierun.Reslice(d, int32(pos+4), int32(pos+8))))
			pos += 8
		case ELFCLASS64:
			t = DynTag(f.ByteOrder.Uint64(moxierun.Reslice(d, int32(pos+0), int32(pos+8))))
			v = f.ByteOrder.Uint64(moxierun.Reslice(d, int32(pos+8), int32(pos+16)))
			pos += 16
		}
		if t == tag {
			vals = moxierun.Push(vals, v)
		}
	}
	return moxierun.Clone(vals), nil
}

type nobitsSectionReader struct {
}

func (*nobitsSectionReader) ReadAt(p []byte, off int64) (n int32, err error) {
	return 0, errors.New(moxierun.Lit("unexpected read from SHT_NOBITS section"))
}

func init() { ErrNoSymbols = errors.New(moxierun.Lit("no symbol section")) }

//mxtogo:generated stringer
func (v FileHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v File) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SectionHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Section) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sectionResetter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ProgHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Prog) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Symbol) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v elfHdrOffsets) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ImportedSymbol) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DynamicVersion) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DynamicVersionNeed) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DynamicVersionDep) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nobitsSectionReader) String() string {
	return string(moxierun.Render(v))
}
