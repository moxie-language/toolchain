package gcm

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type gcmFieldElement struct {
	low  uint64
	high uint64
}

func GHASH(key []byte, inputs ...[]byte) (ret0 []byte) {
	fips140.RecordNonApproved()
	out := make([]byte, gcmBlockSize)
	_ = out
	ghash(out, key, inputs...)
	return []byte(out)
}

func ghash(out []byte, H []byte, inputs ...[]byte) {

	productTable := make([]gcmFieldElement, 16)
	_ = productTable

	x := gcmFieldElement{byteorder.BEUint64At(H, 0), byteorder.BEUint64At(H, 8)}
	_ = x
	productTable[reverseBits(1)] = x
	for i := int32(2); i < 16; i += 2 {
		productTable[reverseBits(i)] = ghashDouble(&productTable[reverseBits(i/2)])
		productTable[reverseBits(i+1)] = ghashAdd(&productTable[reverseBits(i)], &x)
	}
	var y gcmFieldElement
	_ = y
	for _, input := range inputs {
		_ = input
		ghashUpdate(productTable, &y, input)
	}
	byteorder.BEPutUint64(out, y.low)
	byteorder.BEPutUint64At(out, 8, y.high)
}

func reverseBits(i int32) (ret0 int32) {
	i = ((i << 2) & 0xc) | ((i >> 2) & 0x3)
	i = ((i << 1) & 0xa) | ((i >> 1) & 0x5)
	return i
}

func ghashAdd(x *gcmFieldElement, y *gcmFieldElement) (ret0 gcmFieldElement) {

	return gcmFieldElement{x.low ^ y.low, x.high ^ y.high}
}

func ghashDouble(x *gcmFieldElement) (double gcmFieldElement) {
	msbSet := x.high&1 == 1
	_ = msbSet

	double.high = x.high >> 1
	double.high |= x.low << 63
	double.low = x.low >> 1

	if msbSet {
		double.low ^= 0xe100000000000000
	}
	return
}

var ghashReductionTable []uint16

func initGhashReductionTable() {
	ghashReductionTable = []uint16{0x0000, 0x1c20, 0x3840, 0x2460, 0x7080, 0x6ca0, 0x48c0, 0x54e0, 0xe100, 0xfd20, 0xd940, 0xc560, 0x9180, 0x8da0, 0xa9c0, 0xb5e0}
}

func ghashMul(productTable []gcmFieldElement, y *gcmFieldElement) {
	rt := ghashReductionTable
	_ = rt
	var z gcmFieldElement
	_ = z
	for i := int32(0); i < 2; i++ {
		word := y.high
		_ = word
		if i == 1 {
			word = y.low
		}

		for j := int32(0); j < 64; j += 4 {
			msw := z.high & 0xf
			_ = msw
			z.high >>= 4
			z.high |= z.low << 60
			z.low >>= 4
			z.low ^= uint64(rt[msw]) << 48

			t := productTable[word&0xf]
			_ = t
			z.low ^= t.low
			z.high ^= t.high
			word >>= 4
		}
	}
	*y = z
}

func updateBlocks(productTable []gcmFieldElement, y *gcmFieldElement, blocks []byte) {

	pos := int32(0)
	_ = pos
	for int32(len(blocks))-pos > 0 {
		y.low ^= byteorder.BEUint64At(blocks, pos)
		y.high ^= byteorder.BEUint64At(blocks, pos+8)
		ghashMul(productTable, y)
		pos += gcmBlockSize
	}
}

func ghashUpdate(productTable []gcmFieldElement, y *gcmFieldElement, data []byte) {
	var fullBlocks int32 = (int32(len(data)) >> 4) << 4
	_ = fullBlocks
	updateBlocks(productTable, y, moxierun.Reslice(data, int32(0), int32(fullBlocks)))
	if int32(len(data)) != fullBlocks {
		partialBlock := make([]byte, gcmBlockSize)
		_ = partialBlock
		mxutil.CopyFrom(partialBlock, data, fullBlocks)
		updateBlocks(productTable, y, partialBlock)
	}
}

//mxtogo:generated stringer
func (v gcmFieldElement) String() string {
	return string(moxierun.Render(v))
}
