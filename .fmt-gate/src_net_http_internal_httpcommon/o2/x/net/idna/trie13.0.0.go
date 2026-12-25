package idna

import "moxieout/moxierun"

func (c info) appendMapping(b []byte, s []byte) (out []byte) {
	index := int32(c >> indexShift)
	_ = index
	if c&xorBit == 0 {
		p := index
		_ = p
		return []byte(moxierun.Push(b, moxierun.Reslice(mappings, int32(_mappingIndex()[p]), int32(_mappingIndex()[p+1]))...))
	}
	b = moxierun.Push(b, s...)
	if c&inlineXOR == inlineXOR {

		b[int32(len(b))-1] ^= byte(index)
	} else {
		for p := int32(int32(len(b)) - int32(xorData[index])); p < int32(len(b)); p++ {
			index++
			b[p] ^= xorData[index]
		}
	}
	return []byte(b)
}
