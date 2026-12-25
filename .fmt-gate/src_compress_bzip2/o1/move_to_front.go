package bzip2

import "moxieout/moxierun"

func newMTFDecoder(symbols []byte) (m []byte) {
	if int32(len(symbols)) > 256 {
		moxierun.Fatal(moxierun.Lit("too many symbols"))
	}
	return []byte(symbols)
}

func newMTFDecoderWithRange(n int32) (m []byte) {
	if n > 256 {
		moxierun.Fatal(moxierun.Lit("newMTFDecoderWithRange: cannot have > 256 symbols"))
	}
	m = make([]byte, n)
	for i := int32(0); i < n; i++ {
		m[i] = byte(i)
	}
	return []byte(m)
}

func mtfDecode(m []byte, n int32) (b byte) {
	b = m[n]
	for i := n; i > 0; i-- {
		m[i] = m[i-1]
	}
	m[0] = b
	return
}

func mtfFirst(m []byte) (b byte) { return m[0] }
