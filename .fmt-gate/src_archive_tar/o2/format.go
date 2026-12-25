package tar

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"unsafe"
)

type Format int32

const (
	_ Format = (1 << 0) / 4

	FormatUnknown = Format((1 << 1) / 4)

	formatV7 = Format((1 << 2) / 4)

	FormatUSTAR = Format((1 << 3) / 4)

	FormatPAX = Format((1 << 4) / 4)

	FormatGNU = Format((1 << 5) / 4)

	formatSTAR = Format((1 << 6) / 4)
	formatMax  = Format((1 << 7) / 4)
)

func (f Format) has(f2 Format) (ok bool) { return f&f2 != 0 }

func (f Format) mayBe(f2 Format) { f |= f2 }

func (f Format) mayOnlyBe(f2 Format) { f &= f2 }

func (f Format) mustNotBe(f2 Format) { f &^= f2 }

func _formatNames() (names map[Format][]byte) {
	return map[Format][]byte{Format((1 << 2) / 4): moxierun.Lit("V7"), Format((1 << 3) / 4): moxierun.Lit("USTAR"), Format((1 << 4) / 4): moxierun.Lit("PAX"), Format((1 << 5) / 4): moxierun.Lit("GNU"), Format((1 << 6) / 4): moxierun.Lit("STAR")}
}

func (f Format) String() (s string) {
	fnames := _formatNames()
	_ = fnames
	var ss [][]byte
	_ = ss
	for f2 := Format(1); f2 < formatMax; f2 <<= 1 {
		if f.has(f2) {
			ss = moxierun.Push(ss, fnames[f2])
		}
	}
	switch int32(len(ss)) {
	case 0:
		return string(moxierun.Lit("<unknown>"))
	case 1:
		return string(ss[0])
	default:
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("("), []byte(bytes.Join(ss, moxierun.Lit(" | "))), moxierun.Lit(")")}))
	}
	panic("moxie: unreachable")
}

var magicGNU = moxierun.Lit("ustar ")

var versionGNU = moxierun.Lit(" \x00")

var magicUSTAR = moxierun.Lit("ustar\x00")

var versionUSTAR = moxierun.Lit("00")

var trailerSTAR = moxierun.Lit("tar\x00")

var blockSize int32 = 512

var nameSize int32 = 100

var prefixSize int32 = 155

var maxSpecialFileSize int32 = 1 << 20

func blockPadding(offset int64) (n int64) {
	return -offset & (int64(blockSize) - 1)
}

func _zeroBlock() (out []byte) {
	b := make(block, blockSize)
	_ = b
	return moxierun.Reslice(b, int32(0), int32(len(b)))
}

type block []byte

func (b *block) toV7() (v7 headerV7) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).toV7 called on nil"))
	}
	return headerV7((*b))
}

func (b *block) toGNU() (gnu headerGNU) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).toGNU called on nil"))
	}
	return headerGNU((*b))
}

func (b *block) toSTAR() (star headerSTAR) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).toSTAR called on nil"))
	}
	return headerSTAR((*b))
}

func (b *block) toUSTAR() (ustar headerUSTAR) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).toUSTAR called on nil"))
	}
	return headerUSTAR((*b))
}

func (b *block) toSparse() (s []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).toSparse called on nil"))
	}
	return (*b)
}

func (b *block) getFormat() (format Format) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).getFormat called on nil"))
	}

	var p parser
	_ = p
	value := p.parseOctal(func() []byte {
		__moxie_recv := (*b).
			toV7()
		_ = __moxie_recv
		return __moxie_recv.chksum()
	}())
	_ = value
	chksum1, chksum2 := (*b).computeChecksum()
	_ = chksum1
	_ = chksum2
	if p.err != nil || (value != chksum1 && value != chksum2) {
		return FormatUnknown
	}

	magic := []byte(func() []byte {
		__moxie_recv := (*b).
			toUSTAR()
		_ = __moxie_recv
		return __moxie_recv.magic()
	}())
	_ = magic
	version := []byte(func() []byte {
		__moxie_recv := (*b).
			toUSTAR()
		_ = __moxie_recv
		return __moxie_recv.version()
	}())
	_ = version
	trailer := []byte(func() []byte {
		__moxie_recv := (*b).
			toSTAR()
		_ = __moxie_recv
		return __moxie_recv.trailer()
	}())
	_ = trailer
	switch {
	case moxierun.BytesEqual(magic, magicUSTAR) && moxierun.BytesEqual(trailer, trailerSTAR):
		return formatSTAR
	case moxierun.BytesEqual(magic, magicUSTAR):
		return FormatUSTAR | FormatPAX
	case moxierun.BytesEqual(magic, magicGNU) && moxierun.BytesEqual(version, versionGNU):
		return FormatGNU
	default:
		return formatV7
	}
	panic("moxie: unreachable")
}

func (b *block) setFormat(format Format) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).setFormat called on nil"))
	}

	switch {
	case format.has(formatV7):

	case format.has(FormatGNU):
		copy(func() []byte {
			__moxie_recv := (*b).toGNU()
			_ = __moxie_recv
			return __moxie_recv.magic()
		}(), magicGNU)
		copy(func() []byte {
			__moxie_recv := (*b).toGNU()
			_ = __moxie_recv
			return __moxie_recv.version()
		}(), versionGNU)
	case format.has(formatSTAR):
		copy(func() []byte {
			__moxie_recv := (*b).toSTAR()
			_ = __moxie_recv
			return __moxie_recv.magic()
		}(), magicUSTAR)
		copy(func() []byte {
			__moxie_recv := (*b).toSTAR()
			_ = __moxie_recv
			return __moxie_recv.version()
		}(), versionUSTAR)
		copy(func() []byte {
			__moxie_recv := (*b).toSTAR()
			_ = __moxie_recv
			return __moxie_recv.trailer()
		}(), trailerSTAR)
	case format.has(FormatUSTAR | FormatPAX):
		copy(func() []byte {
			__moxie_recv := (*b).toUSTAR()
			_ = __moxie_recv
			return __moxie_recv.magic()
		}(), magicUSTAR)
		copy(func() []byte {
			__moxie_recv := (*b).toUSTAR()
			_ = __moxie_recv
			return __moxie_recv.version()
		}(), versionUSTAR)
	default:
		moxierun.Fatal(moxierun.Lit("invalid format"))
	}

	var f formatter
	_ = f
	field := func() []byte {
		__moxie_recv := (*b).toV7()
		_ = __moxie_recv
		return __moxie_recv.chksum()
	}()
	_ = field
	chksum, _ := (*b).computeChecksum()
	_ = chksum
	f.formatOctal(unsafe.Slice(&field[0], 7), chksum)
	field[7] = ' '
}

func (b *block) computeChecksum() (unsigned int64, signed int64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).computeChecksum called on nil"))
	}
	for i := int32(0); i < blockSize; i++ {
		c := (*b)[i]
		_ = c
		if 148 <= i && i < 156 {
			c = ' '
		}
		unsigned += int64(c)
		signed += int64(int8(c))
	}
	return unsigned, signed
}

func (b *block) reset() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*block).reset called on nil"))
	}
	for __moxie_i := range *b {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		(*b)[i] = 0
	}
}

type headerV7 []byte

func (h *headerV7) name() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).name called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[000], 100))
}

func (h *headerV7) mode() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).mode called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[100], 8))
}

func (h *headerV7) uid() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).uid called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[108], 8))
}

func (h *headerV7) gid() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).gid called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[116], 8))
}

func (h *headerV7) size() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).size called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[124], 12))
}

func (h *headerV7) modTime() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).modTime called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[136], 12))
}

func (h *headerV7) chksum() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).chksum called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[148], 8))
}

func (h *headerV7) typeFlag() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).typeFlag called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[156], 1))
}

func (h *headerV7) linkName() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerV7).linkName called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[157], 100))
}

type headerGNU []byte

func (h *headerGNU) v7() (v7 headerV7) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).v7 called on nil"))
	}
	return headerV7((*h))
}

func (h *headerGNU) magic() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).magic called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[257], 6))
}

func (h *headerGNU) version() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).version called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[263], 2))
}

func (h *headerGNU) userName() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).userName called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[265], 32))
}

func (h *headerGNU) groupName() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).groupName called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[297], 32))
}

func (h *headerGNU) devMajor() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).devMajor called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[329], 8))
}

func (h *headerGNU) devMinor() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).devMinor called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[337], 8))
}

func (h *headerGNU) accessTime() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).accessTime called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[345], 12))
}

func (h *headerGNU) changeTime() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).changeTime called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[357], 12))
}

func (h *headerGNU) sparse() (s []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).sparse called on nil"))
	}
	return moxierun.Reslice(moxierun.Reslice((*h), int32(386), int32(len((*h)))), int32(0), int32(24*4+1))
}

func (h *headerGNU) realSize() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerGNU).realSize called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[483], 12))
}

type headerSTAR []byte

func (h *headerSTAR) v7() (v7 headerV7) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).v7 called on nil"))
	}
	return headerV7((*h))
}

func (h *headerSTAR) magic() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).magic called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[257], 6))
}

func (h *headerSTAR) version() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).version called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[263], 2))
}

func (h *headerSTAR) userName() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).userName called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[265], 32))
}

func (h *headerSTAR) groupName() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).groupName called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[297], 32))
}

func (h *headerSTAR) devMajor() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).devMajor called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[329], 8))
}

func (h *headerSTAR) devMinor() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).devMinor called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[337], 8))
}

func (h *headerSTAR) prefix() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).prefix called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[345], 131))
}

func (h *headerSTAR) accessTime() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).accessTime called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[476], 12))
}

func (h *headerSTAR) changeTime() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).changeTime called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[488], 12))
}

func (h *headerSTAR) trailer() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerSTAR).trailer called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[508], 4))
}

type headerUSTAR []byte

func (h *headerUSTAR) v7() (v7 headerV7) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).v7 called on nil"))
	}
	return headerV7((*h))
}

func (h *headerUSTAR) magic() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).magic called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[257], 6))
}

func (h *headerUSTAR) version() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).version called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[263], 2))
}

func (h *headerUSTAR) userName() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).userName called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[265], 32))
}

func (h *headerUSTAR) groupName() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).groupName called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[297], 32))
}

func (h *headerUSTAR) devMajor() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).devMajor called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[329], 8))
}

func (h *headerUSTAR) devMinor() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).devMinor called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[337], 8))
}

func (h *headerUSTAR) prefix() (b []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*headerUSTAR).prefix called on nil"))
	}
	return []byte(unsafe.Slice(&(*h)[345], 155))
}

func sparseArrayEntry(s []byte, i int32) (e []byte) {
	return []byte(moxierun.Reslice(s, int32(i*24), int32(len(s))))
}

func sparseArrayIsExtended(s []byte) (b []byte) {
	return []byte(moxierun.Reslice(moxierun.Reslice(s, int32(24*sparseArrayMaxEntries(s)), int32(len(s))), int32(0), int32(1)))
}

func sparseArrayMaxEntries(s []byte) (n int32) { return int32(len(s)) / 24 }

func sparseElemOffset(s []byte) (b []byte) { return []byte(unsafe.Slice(&s[00], 12)) }

func sparseElemLength(s []byte) (b []byte) { return []byte(unsafe.Slice(&s[12], 12)) }
