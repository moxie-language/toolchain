package buildinfo

import (
	"moxieout/bytes"
	"moxieout/debug/elf"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/saferio"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime/debug"
	"moxieout/strconv"
)

type BuildInfo = debug.BuildInfo

var errUnrecognizedFormat error

var errNotGoExe error

var buildInfoMagic = moxierun.Lit("\xff Go buildinf:")

var buildInfoAlign uint64 = 16

var buildInfoHeaderSize uint64 = 32

func wrapReadFileErr(name []byte, err error) (out error) {
	if _, ok := err.(*fs.PathError); ok {
		return fmt.Errorf(moxierun.Lit("could not read Go build info: %w"), err)
	}
	if err != nil {
		return fmt.Errorf(moxierun.Lit("could not read Go build info from %s: %w"), name, err)
	}
	return nil
}

func ReadFile(name []byte) (info *BuildInfo, err error) {
	f, err := os.Open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, wrapReadFileErr(name, err)
	}
	defer f.Close()
	info, err = Read(f)
	if err != nil {
		return nil, wrapReadFileErr(name, err)
	}
	return info, nil
}

func Read(r io.ReaderAt) (_r0 *BuildInfo, _r1 error) {
	vers, mod, err := readRawBuildInfo(r)
	_ = vers
	_ = mod
	_ = err
	if err != nil {
		return nil, err
	}
	bi, err := parseBuildInfo(mod)
	_ = bi
	_ = err
	if err != nil {
		return nil, err
	}
	bi.GoVersion = []byte(vers)
	return bi, nil
}

type exe interface {
	DataStart() (uint64, uint64)
	DataReader(addr uint64) (io.ReaderAt, error)
}

func readRawBuildInfo(r io.ReaderAt) (vers []byte, mod []byte, err error) {

	ident := make([]byte, 16)
	_ = ident
	if n, rerr := r.ReadAt(ident, 0); n < int32(len(ident)) || rerr != nil {
		return moxierun.Lit(""), moxierun.Lit(""), errUnrecognizedFormat
	}
	var x exe
	_ = x
	if !bytes.HasPrefix(ident, moxierun.Lit("\x7FELF")) {
		return moxierun.Lit(""), moxierun.Lit(""), errUnrecognizedFormat
	}
	f, err := elf.NewFile(r)
	_ = f
	_ = err
	if err != nil {
		return moxierun.Lit(""), moxierun.Lit(""), errUnrecognizedFormat
	}
	x = &elfExe{f}

	dataAddr, dataSize := x.DataStart()
	_ = dataAddr
	_ = dataSize
	if dataSize == 0 {
		return moxierun.Lit(""), moxierun.Lit(""), errNotGoExe
	}
	addr, err := searchMagic(x, dataAddr, dataSize)
	_ = addr
	_ = err
	if err != nil {
		return moxierun.Lit(""), moxierun.Lit(""), err
	}

	header, err := readData(x, addr, uint64(buildInfoHeaderSize))
	_ = header
	_ = err
	if err == io.EOF {
		return moxierun.Lit(""), moxierun.Lit(""), errNotGoExe
	} else if err != nil {
		return moxierun.Lit(""), moxierun.Lit(""), err
	}
	if uint64(int32(len(header))) < buildInfoHeaderSize {
		return moxierun.Lit(""), moxierun.Lit(""), errNotGoExe
	}
	var (
		ptrSizeOffset     int32 = 14
		flagsOffset       int32 = 15
		versPtrOffset     int32 = 16
		flagsEndianMask   byte  = 0x1
		flagsEndianLittle int32 = 0x0
		flagsEndianBig    byte  = 0x1
		flagsVersionMask  byte  = 0x2
		flagsVersionPtr   int32 = 0x0
		flagsVersionInl   byte  = 0x2
	)
	_ = ptrSizeOffset
	_ = flagsOffset
	_ = versPtrOffset
	_ = flagsEndianMask
	_ = flagsEndianLittle
	_ = flagsEndianBig
	_ = flagsVersionMask
	_ = flagsVersionPtr
	_ = flagsVersionInl
	_ = flagsEndianLittle
	_ = flagsVersionPtr

	flags := header[flagsOffset]
	_ = flags
	if flags&flagsVersionMask == flagsVersionInl {
		vers, addr, err = decodeString(x, addr+buildInfoHeaderSize)
		if err != nil {
			return moxierun.Lit(""), moxierun.Lit(""), err
		}
		mod, _, err = decodeString(x, addr)
		if err != nil {
			return moxierun.Lit(""), moxierun.Lit(""), err
		}
	} else {

		ptrSize := int32(header[ptrSizeOffset])
		_ = ptrSize
		bigEndian := flags&flagsEndianMask == flagsEndianBig
		_ = bigEndian
		var bo binary.ByteOrder
		_ = bo
		if bigEndian {
			bo = binary.BigEndian()
		} else {
			bo = binary.LittleEndian()
		}
		if ptrSize != 4 && ptrSize != 8 {
			return moxierun.Lit(""), moxierun.Lit(""), errNotGoExe
		}
		vers = []byte(readString(x, ptrSize, bo, readPtrAt(bo, ptrSize, moxierun.Reslice(header, int32(versPtrOffset), int32(len(header))))))
		mod = []byte(readString(x, ptrSize, bo, readPtrAt(bo, ptrSize, moxierun.Reslice(header, int32(versPtrOffset+ptrSize), int32(len(header))))))
	}
	if int32(len(vers)) == 0 {
		return moxierun.Lit(""), moxierun.Lit(""), errNotGoExe
	}
	if int32(len(mod)) >= 33 && mod[int32(len(mod))-17] == '\n' {

		mod = []byte(mod[16 : int32(len(mod))-16])
	} else {
		mod = moxierun.Lit("")
	}
	return []byte(vers), []byte(mod), nil
}

func decodeString(x exe, addr uint64) (_r0 []byte, _r1 uint64, _r2 error) {

	b, err := readData(x, addr, uint64(binary.MaxVarintLen64))
	_ = b
	_ = err
	if err == io.EOF {
		return moxierun.Lit(""), 0, errNotGoExe
	} else if err != nil {
		return moxierun.Lit(""), 0, err
	}
	length, n := binary.Uvarint(b)
	_ = length
	_ = n
	if n <= 0 {
		return moxierun.Lit(""), 0, errNotGoExe
	}
	addr += uint64(n)
	b, err = readData(x, addr, length)
	if err == io.EOF {
		return moxierun.Lit(""), 0, errNotGoExe
	} else if err == io.ErrUnexpectedEOF {

		return moxierun.Lit(""), 0, errNotGoExe
	} else if err != nil {
		return moxierun.Lit(""), 0, err
	}
	if uint64(int32(len(b))) < length {

		return moxierun.Lit(""), 0, errNotGoExe
	}
	return []byte(b), addr + length, nil
}

func readPtrAt(bo binary.ByteOrder, ptrSize int32, b []byte) (out uint64) {
	if ptrSize == 4 {
		return uint64(bo.Uint32(b))
	}
	return bo.Uint64(b)
}

func readString(x exe, ptrSize int32, bo binary.ByteOrder, addr uint64) (_r0 []byte) {
	hdr, err := readData(x, addr, uint64(2*ptrSize))
	_ = hdr
	_ = err
	if err != nil || int32(len(hdr)) < 2*ptrSize {
		return moxierun.Lit("")
	}
	dataAddr := readPtrAt(bo, ptrSize, hdr)
	_ = dataAddr
	dataLen := readPtrAt(bo, ptrSize, moxierun.Reslice(hdr, int32(ptrSize), int32(len(hdr))))
	_ = dataLen
	data, err := readData(x, dataAddr, dataLen)
	_ = data
	_ = err
	if err != nil || uint64(int32(len(data))) < dataLen {
		return moxierun.Lit("")
	}
	return []byte(data)
}

var searchChunkSize int32 = 1 << 20

func searchMagic(x exe, start uint64, size uint64) (_r0 uint64, _r1 error) {
	end := start + size
	_ = end
	if end < start {

		return 0, errUnrecognizedFormat
	}

	start = (start + buildInfoAlign - 1) &^ (buildInfoAlign - 1)
	if start >= end {
		return 0, errNotGoExe
	}
	var buf []byte
	_ = buf
	for start < end {

		remaining := end - start
		_ = remaining
		chunkSize := uint64(searchChunkSize)
		_ = chunkSize
		if chunkSize > remaining {
			chunkSize = remaining
		}
		if moxierun.BytesEqual(buf, nil) {
			buf = make([]byte, chunkSize)
		} else {

			buf = moxierun.Resize(buf, int32(chunkSize))
			clear(buf)
		}
		n, err := readDataInto(x, start, buf)
		_ = n
		_ = err
		if err == io.EOF {

			return 0, errNotGoExe
		} else if err != nil {
			return 0, err
		}
		data := moxierun.Reslice(buf, int32(0), int32(n))
		_ = data
		for int32(len(data)) > 0 {
			i := bytes.Index(data, buildInfoMagic)
			_ = i
			if i < 0 {
				break
			}
			if remaining-uint64(i) < uint64(buildInfoHeaderSize) {

				return 0, errNotGoExe
			}
			if i%int32(buildInfoAlign) != 0 {

				next := (i + int32(buildInfoAlign) - 1) &^ (int32(buildInfoAlign) - 1)
				_ = next
				if next > int32(len(data)) {

					return 0, errNotGoExe
				}
				data = moxierun.Reslice(data, int32(next), int32(len(data)))
				continue
			}

			return start + uint64(i), nil
		}
		start += chunkSize
	}
	return 0, errNotGoExe
}

func readData(x exe, addr uint64, size uint64) (_r0 []byte, _r1 error) {
	r, err := x.DataReader(addr)
	_ = r
	_ = err
	if err != nil {
		return nil, err
	}
	b, err := saferio.ReadDataAt(r, size, 0)
	_ = b
	_ = err
	if int32(len(b)) > 0 && err == io.EOF {
		err = nil
	}
	return []byte(b), err
}

func readDataInto(x exe, addr uint64, b []byte) (_r0 int32, _r1 error) {
	r, err := x.DataReader(addr)
	_ = r
	_ = err
	if err != nil {
		return 0, err
	}
	n, err := r.ReadAt(b, 0)
	_ = n
	_ = err
	if n > 0 && err == io.EOF {
		err = nil
	}
	return n, err
}

type elfExe struct {
	f *elf.File
}

func (x *elfExe) DataReader(addr uint64) (_r0 io.ReaderAt, _r1 error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: buildinfo.(*elfExe).DataReader called on nil"))
	}
	for _, prog := range x.f.Progs {
		_ = prog
		if prog.Vaddr <= addr && addr <= prog.Vaddr+prog.Filesz-1 {
			remaining := prog.Vaddr + prog.Filesz - addr
			_ = remaining
			return io.NewSectionReader(prog, int64(addr-prog.Vaddr), int64(remaining)), nil
		}
	}
	return nil, errUnrecognizedFormat
}

func (x *elfExe) DataStart() (_r0 uint64, _r1 uint64) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: buildinfo.(*elfExe).DataStart called on nil"))
	}
	for _, s := range x.f.Sections {
		_ = s
		if moxierun.BytesEqual([]byte(s.Name), moxierun.Lit(".go.buildinfo")) {
			return s.Addr, s.Size
		}
	}
	for _, p := range x.f.Progs {
		_ = p
		if p.Type == elf.PT_LOAD && p.Flags&(elf.PF_X|elf.PF_W) == elf.PF_W {
			return p.Vaddr, p.Memsz
		}
	}
	return 0, 0
}

func init() {
	errUnrecognizedFormat = errors.New(moxierun.Lit("unrecognized file format"))
	errNotGoExe = errors.New(moxierun.Lit("not a Go executable"))
}

func parseBuildInfo(data []byte) (bi *BuildInfo, perr error) {
	var (
		pathLine  = moxierun.Lit("path\t")
		modLine   = moxierun.Lit("mod\t")
		depLine   = moxierun.Lit("dep\t")
		repLine   = moxierun.Lit("=>\t")
		buildLine = moxierun.Lit("build\t")
		newline   = moxierun.Lit("\n")
		tab       = moxierun.Lit("\t")
	)
	_ = pathLine
	_ = modLine
	_ = depLine
	_ = repLine
	_ = buildLine
	_ = newline
	_ = tab

	bi = &BuildInfo{}
	lineNum := int32(1)
	_ = lineNum
	var last *debug.Module
	_ = last
	var line []byte
	_ = line
	var ok bool
	_ = ok
	for int32(len(data)) > 0 {
		line, data, ok = bytes.Cut([]byte(data), newline)
		if !ok {
			break
		}
		switch {
		case bytes.HasPrefix(line, pathLine):
			bi.Path = moxierun.Reslice(line, int32(int32(len(pathLine))), int32(len(line)))
		case bytes.HasPrefix(line, modLine):
			elem := bytes.Split(moxierun.Reslice(line, int32(int32(len(modLine))), int32(len(line))), tab)
			m, merr := biReadModuleLine(elem)
			if merr != nil {
				return nil, biParseErr(lineNum, merr)
			}
			bi.Main = m
			last = &bi.Main
		case bytes.HasPrefix(line, depLine):
			elem := bytes.Split(moxierun.Reslice(line, int32(int32(len(depLine))), int32(len(line))), tab)
			m, merr := biReadModuleLine(elem)
			if merr != nil {
				return nil, biParseErr(lineNum, merr)
			}
			bi.Deps = moxierun.Push(bi.Deps, &m)
			last = bi.Deps[int32(len(bi.Deps))-1]
		case bytes.HasPrefix(line, repLine):
			elem := bytes.Split(moxierun.Reslice(line, int32(int32(len(repLine))), int32(len(line))), tab)
			if int32(len(elem)) != 3 {
				return nil, biParseErr(lineNum, fmt.Errorf(moxierun.Lit("expected 3 columns for replacement; got %d"), int32(len(elem))))
			}
			if last == nil {
				return nil, biParseErr(lineNum, errors.New(moxierun.Lit("replacement with no module on previous line")))
			}
			last.Replace = &debug.Module{Path: elem[0], Version: elem[1], Sum: elem[2]}
			last = nil
		case bytes.HasPrefix(line, buildLine):
			kv := moxierun.Reslice(line, int32(int32(len(buildLine))), int32(len(line)))
			if int32(len(kv)) < 1 {
				return nil, biParseErr(lineNum, errors.New(moxierun.Lit("build line missing '='")))
			}
			var key []byte
			var rawValue []byte
			switch kv[0] {
			case '=':
				return nil, biParseErr(lineNum, errors.New(moxierun.Lit("build line with missing key")))
			case '`', '"':
				rawKey, kerr := strconv.QuotedPrefix(kv)
				if kerr != nil {
					return nil, biParseErr(lineNum, errors.New(moxierun.Lit("invalid quoted key in build line")))
				}
				if int32(len(kv)) == int32(len(rawKey)) {
					return nil, biParseErr(lineNum, errors.New(moxierun.Lit("build line missing '=' after quoted key")))
				}
				if c := kv[int32(len(rawKey))]; c != '=' {
					return nil, biParseErr(lineNum, fmt.Errorf(moxierun.Lit("unexpected character after quoted key: %q"), c))
				}
				key, _ = strconv.Unquote(rawKey)
				rawValue = moxierun.Reslice(kv, int32(int32(len(rawKey))+1), int32(len(kv)))
			default:
				var cutOK bool
				key, rawValue, cutOK = bytes.Cut(kv, moxierun.Lit("="))
				if !cutOK {
					return nil, biParseErr(lineNum, errors.New(moxierun.Lit("build line missing '=' after key")))
				}
				if biQuoteKey(key) {
					return nil, biParseErr(lineNum, fmt.Errorf(moxierun.Lit("unquoted key %q must be quoted"), key))
				}
			}
			var value []byte
			if int32(len(rawValue)) > 0 {
				switch rawValue[0] {
				case '`', '"':
					uv, uerr := strconv.Unquote(rawValue)
					if uerr != nil {
						return nil, biParseErr(lineNum, errors.New(moxierun.Lit("invalid quoted value in build line")))
					}
					value = uv
				default:
					value = rawValue
					if biQuoteValue(value) {
						return nil, biParseErr(lineNum, fmt.Errorf(moxierun.Lit("unquoted value %q must be quoted"), value))
					}
				}
			}
			bi.Settings = moxierun.Push(bi.Settings, debug.BuildSetting{Key: key, Value: value})
		}
		lineNum++
	}
	return bi, nil
}

func biReadModuleLine(elem [][]byte) (m debug.Module, rerr error) {
	if int32(len(elem)) != 2 && int32(len(elem)) != 3 {
		return debug.Module{}, fmt.Errorf(moxierun.Lit("expected 2 or 3 columns; got %d"), int32(len(elem)))
	}
	m.Path = elem[0]
	m.Version = elem[1]
	if int32(len(elem)) == 3 {
		m.Sum = elem[2]
	}
	return m, nil
}

func biParseErr(lineNum int32, err error) (out error) {
	return fmt.Errorf(moxierun.Lit("could not parse Go build info: line %d: %w"), lineNum, err)
}

func biQuoteKey(key []byte) (out bool) {
	return int32(len(key)) == 0 || bytes.ContainsAny(key, moxierun.Lit("= \t\r\n\"`"))
}

func biQuoteValue(value []byte) (out bool) {
	return bytes.ContainsAny(value, moxierun.Lit(" \t\r\n\"`"))
}

//mxtogo:generated stringer
func (v elfExe) String() string {
	return string(moxierun.Render(v))
}
