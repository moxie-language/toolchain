package crc32

import (
	"moxieout/internal/cpu"
	"moxieout/moxierun"
	"unsafe"
)

func castagnoliSSE42(crc uint32, p []byte) (out uint32) {
	return crcRawUpdate(crc, Castagnoli, p)
}

func castagnoliSSE42At(crc uint32, p []byte, off int32, n int32) (out uint32) {
	return crcRawUpdateAt(crc, Castagnoli, p, off, n)
}

func castagnoliSSE42Triple(crcA uint32, crcB uint32, crcC uint32, a []byte, b []byte, c []byte, rounds uint32) (retA uint32, retB uint32, retC uint32) {
	nn := int32(rounds) * 24
	_ = nn
	return crcRawUpdate(crcA, Castagnoli, moxierun.Reslice(a, int32(0), int32(nn))), crcRawUpdate(crcB, Castagnoli, moxierun.Reslice(b, int32(0), int32(nn))), crcRawUpdate(crcC, Castagnoli, moxierun.Reslice(c, int32(0), int32(nn)))
}

func castagnoliSSE42TripleAt(crcA uint32, crcB uint32, crcC uint32, a []byte, offA int32, offB int32, offC int32, rounds uint32) (retA uint32, retB uint32, retC uint32) {
	nn := int32(rounds) * 24
	_ = nn
	return crcRawUpdateAt(crcA, Castagnoli, a, offA, nn), crcRawUpdateAt(crcB, Castagnoli, a, offB, nn), crcRawUpdateAt(crcC, Castagnoli, a, offC, nn)
}

func ieeeCLMUL(crc uint32, p []byte) (out uint32) {
	return crcRawUpdate(crc, IEEE, p)
}

func ieeeCLMULAt(crc uint32, p []byte, off int32, n int32) (out uint32) {
	return crcRawUpdateAt(crc, IEEE, p, off, n)
}

var castagnoliK1 int32 = 168

var castagnoliK2 int32 = 1344

type archState struct {
	castagnoliSSE42TableK1 [][]uint32
	castagnoliSSE42TableK2 [][]uint32
	archIeeeTable8         [][]uint32
}

func archAvailableCastagnoli() (avail bool) { return cpu.X86.HasSSE42 }

func (c *CRC32) archInitCastagnoli() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).archInitCastagnoli called on nil"))
	}
	if !cpu.X86.HasSSE42 {
		moxierun.Fatal(moxierun.Lit("arch-specific Castagnoli not available"))
	}
	k1 := make([][]uint32, 4)
	_ = k1
	k2 := make([][]uint32, 4)
	_ = k2

	tmpK1 := make([]byte, castagnoliK1)
	_ = tmpK1
	tmpK2 := make([]byte, castagnoliK2)
	_ = tmpK2

	var val uint32
	_ = val
	for b := int32(0); b < 4; b++ {
		k1[b] = make([]uint32, 256)
		k2[b] = make([]uint32, 256)
		for i := int32(0); i < 256; i++ {
			val = uint32(i) << uint32(b*8)
			k1[b][i] = castagnoliSSE42(val, tmpK1)
			k2[b][i] = castagnoliSSE42(val, tmpK2)
		}
	}
	c.castagnoliSSE42TableK1 = k1
	c.castagnoliSSE42TableK2 = k2
}

func castagnoliShift(table [][]uint32, crc uint32) (out uint32) {
	return table[3][crc>>24] ^ table[2][(crc>>16)&0xFF] ^ table[1][(crc>>8)&0xFF] ^ table[0][crc&0xFF]
}

func (c *CRC32) archUpdateCastagnoli(crc uint32, p []byte) (out uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).archUpdateCastagnoli called on nil"))
	}
	if !cpu.X86.HasSSE42 {
		moxierun.Fatal(moxierun.Lit("not available"))
	}
	crc = ^crc

	pos := int32(0)
	_ = pos
	if int32(len(p)) >= castagnoliK1*3 {
		delta := int32(uintptr(unsafe.Pointer(&p[0])) & 7)
		_ = delta
		if delta != 0 {
			delta = 8 - delta
			crc = castagnoliSSE42At(crc, p, 0, delta)
			pos = delta
		}
	}
	for int32(len(p))-pos >= castagnoliK2*3 {
		crcA, crcB, crcC := castagnoliSSE42TripleAt(crc, 0, 0, p, pos, pos+castagnoliK2, pos+castagnoliK2*2, uint32(castagnoliK2/24))
		_ = crcA
		_ = crcB
		_ = crcC
		crcAB := castagnoliShift(c.castagnoliSSE42TableK2, crcA) ^ crcB
		_ = crcAB
		crc = castagnoliShift(c.castagnoliSSE42TableK2, crcAB) ^ crcC
		pos += castagnoliK2 * 3
	}
	for int32(len(p))-pos >= castagnoliK1*3 {
		crcA, crcB, crcC := castagnoliSSE42TripleAt(crc, 0, 0, p, pos, pos+castagnoliK1, pos+castagnoliK1*2, uint32(castagnoliK1/24))
		_ = crcA
		_ = crcB
		_ = crcC
		crcAB := castagnoliShift(c.castagnoliSSE42TableK1, crcA) ^ crcB
		_ = crcAB
		crc = castagnoliShift(c.castagnoliSSE42TableK1, crcAB) ^ crcC
		pos += castagnoliK1 * 3
	}
	crc = castagnoliSSE42At(crc, p, pos, int32(int32(len(p)))-pos)
	return ^crc
}

func archAvailableIEEE() (avail bool) {
	return cpu.X86.HasPCLMULQDQ && cpu.X86.HasSSE41
}

func (c *CRC32) archInitIEEE() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).archInitIEEE called on nil"))
	}
	if !cpu.X86.HasPCLMULQDQ || !cpu.X86.HasSSE41 {
		moxierun.Fatal(moxierun.Lit("not available"))
	}
	c.archIeeeTable8 = slicingMakeTable(IEEE)
}

func (c *CRC32) archUpdateIEEE(crc uint32, p []byte) (out uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: crc32.(*CRC32).archUpdateIEEE called on nil"))
	}
	if !cpu.X86.HasPCLMULQDQ || !cpu.X86.HasSSE41 {
		moxierun.Fatal(moxierun.Lit("not available"))
	}
	pos := int32(0)
	_ = pos
	if int32(len(p)) >= 64 {
		left := int32(int32(len(p))) & 15
		_ = left
		do := int32(int32(len(p))) - left
		_ = do
		crc = ^ieeeCLMULAt(^crc, p, 0, do)
		pos = do
	}
	if int32(len(p))-pos == 0 {
		return crc
	}
	return slicingUpdateAt(crc, c.archIeeeTable8, p, pos)
}

//mxtogo:generated stringer
func (v archState) String() string {
	return string(moxierun.Render(v))
}
