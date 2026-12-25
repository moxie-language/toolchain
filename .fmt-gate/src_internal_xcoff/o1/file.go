package xcoff

import (
	"moxieout/bytes"
	"moxieout/debug/dwarf"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/saferio"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
)

type SectionHeader struct {
	Name           []byte
	VirtualAddress uint64
	Size           uint64
	Type           uint32
	Relptr         uint64
	Nreloc         uint32
}

type Section struct {
	SectionHeader
	Relocs []Reloc
	io.ReaderAt
	sr *io.SectionReader
}

type AuxiliaryCSect struct {
	Length              int64
	StorageMappingClass int32
	SymbolType          int32
}

type AuxiliaryFcn struct {
	Size int64
}

type Symbol struct {
	Name          []byte
	Value         uint64
	SectionNumber int32
	StorageClass  int32
	AuxFcn        AuxiliaryFcn
	AuxCSect      AuxiliaryCSect
}

type Reloc struct {
	VirtualAddress   uint64
	Symbol           *Symbol
	Signed           bool
	InstructionFixed bool
	Length           uint8
	Type             uint8
}

type ImportedSymbol struct {
	Name    []byte
	Library []byte
}

type FileHeader struct {
	TargetMachine uint16
}

type File struct {
	FileHeader
	Sections     []*Section
	Symbols      []*Symbol
	StringTable  []byte
	LibraryPaths [][]byte
	closer       io.Closer
}

func Open(name []byte) (out *File, rerr error) {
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

func (f *File) Close() (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).Close called on nil"))
	}
	var err error
	_ = err
	if f.closer != nil {
		err = f.closer.Close()
		f.closer = nil
	}
	return err
}

func (f *File) Section(name []byte) (out *Section) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).Section called on nil"))
	}
	for _, s := range f.Sections {
		_ = s
		if moxierun.BytesEqual(s.Name, name) || (int32(len(name)) > 8 && moxierun.BytesEqual(s.Name, moxierun.Reslice(name, int32(0), int32(8)))) {
			return s
		}
	}
	return nil
}

func (f *File) SectionByType(typ uint32) (out *Section) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).SectionByType called on nil"))
	}
	for _, s := range f.Sections {
		_ = s
		if s.Type == typ {
			return s
		}
	}
	return nil
}

func cstring(b []byte) (out []byte) {
	var i int32
	_ = i
	for i = 0; i < int32(len(b)) && b[i] != 0; i++ {
	}
	return []byte([]byte(moxierun.Reslice(b, int32(0), int32(i))))
}

func getString(st []byte, offset uint32) (out []byte, okay bool) {
	if offset < 4 || int32(offset) >= int32(len(st)) {
		return moxierun.Lit(""), false
	}
	return []byte(cstring(moxierun.Reslice(st, int32(offset), int32(len(st))))), true
}

func NewFile(r io.ReaderAt) (out *File, rerr error) {
	sr := io.NewSectionReader(r, 0, 1<<63-1)
	_ = sr

	var magic uint16
	_ = magic
	if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), &magic); err != nil {
		return nil, err
	}
	if magic != U802TOCMAGIC && magic != U64_TOCMAGIC {
		return nil, fmt.Errorf(moxierun.Lit("unrecognised XCOFF magic: 0x%x"), magic)
	}
	f := &File{}
	_ = f
	f.TargetMachine = magic

	if _, err := sr.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var nscns uint16
	_ = nscns
	var symptr uint64
	_ = symptr
	var nsyms uint32
	_ = nsyms
	var opthdr uint16
	_ = opthdr
	var hdrsz int32
	_ = hdrsz
	switch f.TargetMachine {
	case U802TOCMAGIC:
		fhdr := &FileHeader32{}
		if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), fhdr); err != nil {
			return nil, err
		}
		nscns = fhdr.Fnscns
		symptr = uint64(fhdr.Fsymptr)
		nsyms = fhdr.Fnsyms
		opthdr = fhdr.Fopthdr
		hdrsz = FILHSZ_32
	case U64_TOCMAGIC:
		fhdr := &FileHeader64{}
		if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), fhdr); err != nil {
			return nil, err
		}
		nscns = fhdr.Fnscns
		symptr = fhdr.Fsymptr
		nsyms = fhdr.Fnsyms
		opthdr = fhdr.Fopthdr
		hdrsz = FILHSZ_64
	}
	if symptr == 0 || nsyms <= 0 {
		return nil, fmt.Errorf(moxierun.Lit("no symbol table"))
	}

	offset := symptr + uint64(nsyms)*uint64(SYMESZ)
	_ = offset
	if _, err := sr.Seek(int64(offset), io.SeekStart); err != nil {
		return nil, err
	}

	var l uint32
	_ = l
	if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), &l); err != nil {
		return nil, err
	}
	if l > 4 {
		st, err := saferio.ReadDataAt(sr, uint64(l), int64(offset))
		_ = st
		_ = err
		if err != nil {
			return nil, err
		}
		f.StringTable = st
	}

	if _, err := sr.Seek(int64(hdrsz)+int64(opthdr), io.SeekStart); err != nil {
		return nil, err
	}
	c := saferio.SliceCap[*Section](uint64(nscns))
	_ = c
	if c < 0 {
		return nil, fmt.Errorf(moxierun.Lit("too many XCOFF sections (%d)"), nscns)
	}
	f.Sections = make([]*Section, 0, c)
	for i := int32(0); i < int32(nscns); i++ {
		var scnptr uint64
		_ = scnptr
		s := &Section{}
		_ = s
		switch f.TargetMachine {
		case U802TOCMAGIC:
			shdrb := make([]byte, SHDR32_HSZ)
			if _, err := io.ReadFull(sr, shdrb); err != nil {
				return nil, err
			}
			shdr := &SectionHeader32{}
			decodeSectionHeader32(shdrb, shdr)
			s.Name = cstring(shdr.Sname)
			s.VirtualAddress = uint64(shdr.Svaddr)
			s.Size = uint64(shdr.Ssize)
			scnptr = uint64(shdr.Sscnptr)
			s.Type = shdr.Sflags
			s.Relptr = uint64(shdr.Srelptr)
			s.Nreloc = uint32(shdr.Snreloc)
		case U64_TOCMAGIC:
			shdrb := make([]byte, SHDR64_HSZ)
			if _, err := io.ReadFull(sr, shdrb); err != nil {
				return nil, err
			}
			shdr := &SectionHeader64{}
			decodeSectionHeader64(shdrb, shdr)
			s.Name = cstring(shdr.Sname)
			s.VirtualAddress = shdr.Svaddr
			s.Size = shdr.Ssize
			scnptr = shdr.Sscnptr
			s.Type = shdr.Sflags
			s.Relptr = shdr.Srelptr
			s.Nreloc = shdr.Snreloc
		}
		r2 := r
		_ = r2
		if scnptr == 0 {

			r2 = &nobitsSectionReader{}
		}
		s.sr = io.NewSectionReader(r2, int64(scnptr), int64(s.Size))
		s.ReaderAt = s.sr
		f.Sections = moxierun.Push(f.Sections, s)
	}

	var idxToSym = map[int32]*Symbol{}
	_ = idxToSym

	if _, err := sr.Seek(int64(symptr), io.SeekStart); err != nil {
		return nil, err
	}
	f.Symbols = make([]*Symbol, 0)
	for i := int32(0); i < int32(nsyms); i++ {
		var numaux int32
		_ = numaux
		var ok, needAuxFcn bool
		_ = ok
		_ = needAuxFcn
		sym := &Symbol{}
		_ = sym
		switch f.TargetMachine {
		case U802TOCMAGIC:
			seb := make([]byte, SYMENT32_HSZ)
			if _, err := io.ReadFull(sr, seb); err != nil {
				return nil, err
			}
			se := &SymEnt32{}
			decodeSymEnt32(seb, se)
			numaux = int32(se.Nnumaux)
			sym.SectionNumber = int32(se.Nscnum)
			sym.StorageClass = int32(se.Nsclass)
			sym.Value = uint64(se.Nvalue)
			needAuxFcn = se.Ntype&SYM_TYPE_FUNC != 0 && numaux > 1
			zeroes := func() uint32 {
				__moxie_recv := binary.BigEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint32(moxierun.Reslice(se.Nname, int32(0), int32(4)))
			}()
			if zeroes != 0 {
				sym.Name = cstring(moxierun.Reslice(se.Nname, int32(0), int32(len(se.Nname))))
			} else {
				stroff := func() uint32 {
					__moxie_recv := binary.BigEndian()
					_ = __moxie_recv
					return __moxie_recv.Uint32(moxierun.Reslice(se.Nname, int32(4), int32(len(se.Nname))))
				}()
				_ = stroff
				sym.Name, ok = getString(f.StringTable, stroff)
				if !ok {
					goto skip
				}
			}
		case U64_TOCMAGIC:
			se := &SymEnt64{}
			if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), se); err != nil {
				return nil, err
			}
			numaux = int32(se.Nnumaux)
			sym.SectionNumber = int32(se.Nscnum)
			sym.StorageClass = int32(se.Nsclass)
			sym.Value = se.Nvalue
			needAuxFcn = se.Ntype&SYM_TYPE_FUNC != 0 && numaux > 1
			sym.Name, ok = getString(f.StringTable, se.Noffset)
			if !ok {
				goto skip
			}
		}
		if sym.StorageClass != C_EXT && sym.StorageClass != C_WEAKEXT && sym.StorageClass != C_HIDEXT {
			goto skip
		}

		if numaux < 1 || i+numaux >= int32(nsyms) {
			goto skip
		}
		if sym.SectionNumber > int32(nscns) {
			goto skip
		}
		if sym.SectionNumber == 0 {
			sym.Value = 0
		} else {
			sym.Value -= f.Sections[sym.SectionNumber-1].VirtualAddress
		}
		idxToSym[i] = sym

		if needAuxFcn {
			switch f.TargetMachine {
			case U802TOCMAGIC:
				aux := &AuxFcn32{}
				if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), aux); err != nil {
					return nil, err
				}
				sym.AuxFcn.Size = int64(aux.Xfsize)
			case U64_TOCMAGIC:
				aux := &AuxFcn64{}
				if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), aux); err != nil {
					return nil, err
				}
				sym.AuxFcn.Size = int64(aux.Xfsize)
			}
		}

		if !needAuxFcn {
			if _, err := sr.Seek(int64(numaux-1)*SYMESZ, io.SeekCurrent); err != nil {
				return nil, err
			}
		}
		i += numaux
		numaux = 0
		switch f.TargetMachine {
		case U802TOCMAGIC:
			aux := &AuxCSect32{}
			if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), aux); err != nil {
				return nil, err
			}
			sym.AuxCSect.SymbolType = int32(aux.Xsmtyp & 0x7)
			sym.AuxCSect.StorageMappingClass = int32(aux.Xsmclas)
			sym.AuxCSect.Length = int64(aux.Xscnlen)
		case U64_TOCMAGIC:
			aux := &AuxCSect64{}
			if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), aux); err != nil {
				return nil, err
			}
			sym.AuxCSect.SymbolType = int32(aux.Xsmtyp & 0x7)
			sym.AuxCSect.StorageMappingClass = int32(aux.Xsmclas)
			sym.AuxCSect.Length = int64(aux.Xscnlenhi)<<32 | int64(aux.Xscnlenlo)
		}
		f.Symbols = moxierun.Push(f.Symbols, sym)
	skip:
		i += numaux

		if _, err := sr.Seek(int64(numaux)*SYMESZ, io.SeekCurrent); err != nil {
			return nil, err
		}
	}

	for __moxie_i, sect := range f.Sections {
		_ = __moxie_i
		_ = sect
		var sectNum int32 = int32(__moxie_i)
		_ = sectNum
		if sect.Type != STYP_TEXT && sect.Type != STYP_DATA {
			continue
		}
		if sect.Relptr == 0 {
			continue
		}
		relocCap := saferio.SliceCap[Reloc](uint64(sect.Nreloc))
		_ = relocCap
		if relocCap < 0 {
			return nil, fmt.Errorf(moxierun.Lit("too many relocs (%d) for section %d"), sect.Nreloc, sectNum)
		}
		sect.Relocs = make([]Reloc, 0, relocCap)
		if _, err := sr.Seek(int64(sect.Relptr), io.SeekStart); err != nil {
			return nil, err
		}
		for i := uint32(0); i < sect.Nreloc; i++ {
			var reloc Reloc
			_ = reloc
			switch f.TargetMachine {
			case U802TOCMAGIC:
				rel := &Reloc32{}
				if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), rel); err != nil {
					return nil, err
				}
				reloc.VirtualAddress = uint64(rel.Rvaddr)
				reloc.Symbol = idxToSym[int32(rel.Rsymndx)]
				reloc.Type = rel.Rtype
				reloc.Length = rel.Rsize&0x3F + 1
				if rel.Rsize&0x80 != 0 {
					reloc.Signed = true
				}
				if rel.Rsize&0x40 != 0 {
					reloc.InstructionFixed = true
				}
			case U64_TOCMAGIC:
				rel := &Reloc64{}
				if err := moxierun.BinaryReadAs(sr, binary.BigEndian(), rel); err != nil {
					return nil, err
				}
				reloc.VirtualAddress = rel.Rvaddr
				reloc.Symbol = idxToSym[int32(rel.Rsymndx)]
				reloc.Type = rel.Rtype
				reloc.Length = rel.Rsize&0x3F + 1
				if rel.Rsize&0x80 != 0 {
					reloc.Signed = true
				}
				if rel.Rsize&0x40 != 0 {
					reloc.InstructionFixed = true
				}
			}
			sect.Relocs = moxierun.Push(sect.Relocs, reloc)
		}
	}
	return f, nil
}

type nobitsSectionReader struct {
}

func (*nobitsSectionReader) ReadAt(p []byte, off int64) (n int32, err error) {
	return 0, errors.New(moxierun.Lit("unexpected read from section with uninitialized data"))
}

func (s *Section) Data() (out []byte, rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*Section).Data called on nil"))
	}
	dat := make([]byte, s.sr.Size())
	_ = dat
	n, err := s.sr.ReadAt(dat, 0)
	_ = n
	_ = err
	if n == int32(len(dat)) {
		err = nil
	}
	return []byte(moxierun.Reslice(dat, int32(0), int32(n))), err
}

func (f *File) CSect(name []byte) (out []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).CSect called on nil"))
	}
	for _, sym := range f.Symbols {
		_ = sym
		if moxierun.BytesEqual(sym.Name, name) && sym.AuxCSect.SymbolType == XTY_SD {
			if i := sym.SectionNumber - 1; 0 <= i && i < int32(len(f.Sections)) {
				s := f.Sections[i]
				_ = s
				if sym.Value+uint64(sym.AuxCSect.Length) <= s.Size {
					dat := make([]byte, sym.AuxCSect.Length)
					_ = dat
					_, err := s.sr.ReadAt(dat, int64(sym.Value))
					_ = err
					if err != nil {
						return nil
					}
					return []byte(dat)
				}
			}
			break
		}
	}
	return nil
}

func (f *File) DWARF() (out *dwarf.Data, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).DWARF called on nil"))
	}

	subtypes := []uint32{SSUBTYP_DWABREV, SSUBTYP_DWINFO, SSUBTYP_DWLINE, SSUBTYP_DWRNGES, SSUBTYP_DWSTR}
	_ = subtypes
	dat := make([][]byte, int32(len(subtypes)))
	_ = dat
	for __moxie_i, subtype := range subtypes {
		_ = __moxie_i
		_ = subtype
		var i int32 = int32(__moxie_i)
		_ = i
		s := f.SectionByType(STYP_DWARF | subtype)
		_ = s
		if s != nil {
			b, err := s.Data()
			_ = b
			_ = err
			if err != nil && uint64(int32(len(b))) < s.Size {
				return nil, err
			}
			dat[i] = b
		}
	}
	abbrev, info, line, ranges, str := dat[0], dat[1], dat[2], dat[3], dat[4]
	_ = abbrev
	_ = info
	_ = line
	_ = ranges
	_ = str
	return dwarf.New(abbrev, nil, nil, info, line, nil, ranges, str)
}

func (f *File) readImportIDs(s *Section) (out [][]byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).readImportIDs called on nil"))
	}

	if _, err := s.sr.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var istlen uint32
	_ = istlen
	var nimpid uint32
	_ = nimpid
	var impoff uint64
	_ = impoff
	switch f.TargetMachine {
	case U802TOCMAGIC:
		lhdr := &LoaderHeader32{}
		if err := moxierun.BinaryReadAs(s.sr, binary.BigEndian(), lhdr); err != nil {
			return nil, err
		}
		istlen = lhdr.Listlen
		nimpid = lhdr.Lnimpid
		impoff = uint64(lhdr.Limpoff)
	case U64_TOCMAGIC:
		lhdr := &LoaderHeader64{}
		if err := moxierun.BinaryReadAs(s.sr, binary.BigEndian(), lhdr); err != nil {
			return nil, err
		}
		istlen = lhdr.Listlen
		nimpid = lhdr.Lnimpid
		impoff = lhdr.Limpoff
	}

	if _, err := s.sr.Seek(int64(impoff), io.SeekStart); err != nil {
		return nil, err
	}
	table := make([]byte, istlen)
	_ = table
	if _, err := io.ReadFull(s.sr, table); err != nil {
		return nil, err
	}
	var offset int32 = 0
	_ = offset

	libpath := cstring(moxierun.Reslice(table, int32(offset), int32(len(table))))
	_ = libpath
	f.LibraryPaths = bytes.Split(libpath, moxierun.Lit(":"))
	offset += int32(len(libpath)) + 3
	return moxierun.Clone(readImportIDTable(table, offset, nimpid)), nil
}

func readImportIDTable(table []byte, start int32, nimpid uint32) (all [][]byte) {
	offset := start
	_ = offset
	all = make([][]byte, 0)
	for i := int32(1); i < int32(nimpid); i++ {
		impidpath := cstring(moxierun.Reslice(table, int32(offset), int32(len(table))))
		_ = impidpath
		offset += int32(len(impidpath)) + 1
		impidbase := cstring(moxierun.Reslice(table, int32(offset), int32(len(table))))
		_ = impidbase
		offset += int32(len(impidbase)) + 1
		impidmem := cstring(moxierun.Reslice(table, int32(offset), int32(len(table))))
		_ = impidmem
		offset += int32(len(impidmem)) + 1
		var path []byte
		_ = path
		if int32(len(impidpath)) > 0 {
			path = moxierun.ConcatN([][]byte{[]byte(impidpath), moxierun.Lit("/"), []byte(impidbase), moxierun.Lit("/"), []byte(impidmem)})
		} else {
			path = moxierun.ConcatN([][]byte{[]byte(impidbase), moxierun.Lit("/"), []byte(impidmem)})
		}
		all = moxierun.Push(all, path)
	}
	return all
}

func (f *File) ImportedSymbols() (out []ImportedSymbol, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).ImportedSymbols called on nil"))
	}
	s := f.SectionByType(STYP_LOADER)
	_ = s
	if s == nil {
		return nil, nil
	}

	if _, err := s.sr.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var stlen uint32
	_ = stlen
	var stoff uint64
	_ = stoff
	var nsyms uint32
	_ = nsyms
	var symoff uint64
	_ = symoff
	switch f.TargetMachine {
	case U802TOCMAGIC:
		lhdr := &LoaderHeader32{}
		if err := moxierun.BinaryReadAs(s.sr, binary.BigEndian(), lhdr); err != nil {
			return nil, err
		}
		stlen = lhdr.Lstlen
		stoff = uint64(lhdr.Lstoff)
		nsyms = lhdr.Lnsyms
		symoff = uint64(LDHDRSZ_32)
	case U64_TOCMAGIC:
		lhdr := &LoaderHeader64{}
		if err := moxierun.BinaryReadAs(s.sr, binary.BigEndian(), lhdr); err != nil {
			return nil, err
		}
		stlen = lhdr.Lstlen
		stoff = lhdr.Lstoff
		nsyms = lhdr.Lnsyms
		symoff = lhdr.Lsymoff
	}

	if _, err := s.sr.Seek(int64(stoff), io.SeekStart); err != nil {
		return nil, err
	}
	st := make([]byte, stlen)
	_ = st
	if _, err := io.ReadFull(s.sr, st); err != nil {
		return nil, err
	}

	libs, derr := f.readImportIDs(s)
	_ = libs
	_ = derr
	if derr != nil {
		return nil, derr
	}

	if _, err := s.sr.Seek(int64(symoff), io.SeekStart); err != nil {
		return nil, err
	}
	all := make([]ImportedSymbol, 0)
	_ = all
	for i := int32(0); i < int32(nsyms); i++ {
		name, ifile, ok, serr := readImportedSymbol(s, f.TargetMachine, st)
		_ = name
		_ = ifile
		_ = ok
		_ = serr
		if serr != nil {
			return nil, serr
		}
		if !ok {
			continue
		}
		var sym ImportedSymbol
		_ = sym
		sym.Name = name
		if ifile >= 1 && int32(ifile) <= int32(len(libs)) {
			sym.Library = libs[ifile-1]
		}
		all = moxierun.Push(all, sym)
	}
	return moxierun.Clone(all), nil
}

func readImportedSymbol(s *Section, machine uint16, st []byte) (name []byte, ifile uint32, ok bool, rerr error) {
	switch machine {
	case U802TOCMAGIC:
		ldsymb := make([]byte, LDYMSYM32_HSZ)
		if _, err := io.ReadFull(s.sr, ldsymb); err != nil {
			return nil, 0, false, err
		}
		ldsym := &LoaderSymbol32{}
		decodeLoaderSymbol32(ldsymb, ldsym)
		if ldsym.Lsmtype&0x40 == 0 {
			return nil, 0, false, nil
		}
		zeroes := func() uint32 {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(moxierun.Reslice(ldsym.Lname, int32(0), int32(4)))
		}()
		if zeroes != 0 {
			name = cstring(ldsym.Lname)
		} else {
			offset := func() uint32 {
				__moxie_recv := binary.BigEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint32(moxierun.Reslice(ldsym.Lname, int32(4), int32(8)))
			}()
			_ = offset
			name, ok = getString(st, offset)
			if !ok {
				return nil, 0, false, nil
			}
		}
		return []byte(name), ldsym.Lifile, true, nil
	case U64_TOCMAGIC:
		ldsym := &LoaderSymbol64{}
		if err := moxierun.BinaryReadAs(s.sr, binary.BigEndian(), ldsym); err != nil {
			return nil, 0, false, err
		}
		if ldsym.Lsmtype&0x40 == 0 {
			return nil, 0, false, nil
		}
		name, ok = getString(st, ldsym.Loffset)
		if !ok {
			return nil, 0, false, nil
		}
		return []byte(name), ldsym.Lifile, true, nil
	}
	return nil, 0, false, nil
}

func (f *File) ImportedLibraries() (out [][]byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: xcoff.(*File).ImportedLibraries called on nil"))
	}
	s := f.SectionByType(STYP_LOADER)
	_ = s
	if s == nil {
		return nil, nil
	}
	all, err := f.readImportIDs(s)
	_ = all
	_ = err
	return moxierun.Clone(all), err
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
func (v AuxiliaryCSect) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AuxiliaryFcn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Symbol) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Reloc) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ImportedSymbol) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FileHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v File) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nobitsSectionReader) String() string {
	return string(moxierun.Render(v))
}
