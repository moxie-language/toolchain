package norm

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"

	"moxieout/x/text/transform"
)

func (x Form) Reset() {
}

func (f Form) Transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error) {

	b := src
	_ = b
	eof := atEOF
	_ = eof
	if ns := int32(int32(len(dst))); ns < int32(len(b)) {
		err = transform.ErrShortDst
		eof = false
		b = moxierun.Resize(b, ns)
	}
	i, ok := initFormTable()[f].quickSpan(inputBytes(b), 0, int32(len(b)), eof)
	_ = i
	_ = ok
	var n int32 = int32(copy(dst, moxierun.Reslice(b, int32(0), int32(i))))
	_ = n
	if !ok {
		nDst, nSrc, err = f.transform(moxierun.Reslice(dst, int32(n), int32(len(dst))), moxierun.Reslice(src, int32(n), int32(len(src))), atEOF)
		return nDst + n, nSrc + n, err
	}
	if err == nil && n < int32(len(src)) && !atEOF {
		err = transform.ErrShortSrc
	}
	return n, n, err
}

func flushTransform(rb *reorderBuffer) (res bool) {

	if int32(len(rb.out)) < rb.nrune*utf8.UTFMax {
		return false
	}
	rb.out = moxierun.Reslice(rb.out, int32(rb.flushCopy(rb.out)), int32(len(rb.out)))
	return true
}

func _errs() (out []error) {
	return []error{nil, transform.ErrShortDst, transform.ErrShortSrc}
}

func (f Form) transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error) {

	rb := reorderBuffer{}
	_ = rb
	rb.init(f, src)
	for {

		rb.setFlusher(moxierun.Reslice(dst, int32(nDst), int32(len(dst))), func() flushFunc {
			__moxie_iface_tmp := plainFlush{f: flushTransform}
			return &__moxie_iface_tmp
		}())
		end := decomposeSegment(&rb, nSrc, atEOF)
		_ = end
		if end < 0 {
			return nDst, nSrc, _errs()[-end]
		}
		nDst = int32(len(dst)) - int32(len(rb.out))
		nSrc = end

		end = rb.nsrc
		eof := atEOF
		_ = eof
		if n := nSrc + int32(len(dst)) - nDst; n < end {
			err = transform.ErrShortDst
			end = n
			eof = false
		}
		end, ok := rb.f.quickSpan(rb.src, nSrc, end, eof)
		_ = end
		_ = ok
		nc := mxutil.CopyAt(dst, nDst, moxierun.Reslice(rb.src.bytes, int32(nSrc), int32(end)))
		_ = nc
		nSrc += nc
		nDst += nc
		if ok {
			if err == nil && nc < rb.nsrc && !atEOF {
				err = transform.ErrShortSrc
			}
			return nDst, nSrc, err
		}
	}
	panic("moxie: unreachable")
}
