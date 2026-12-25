package transform

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

type Transformer interface {
	Transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error)
	Reset()
}

type SpanningTransformer interface {
	Transformer
	Span(src []byte, atEOF bool) (n int32, err error)
}

type NopResetter struct {
}

func (x NopResetter) Reset() {
}

type Reader struct {
	r                 io.Reader
	t                 Transformer
	err               error
	dst               []byte
	dst0              int32
	dst1              int32
	src               []byte
	src0              int32
	src1              int32
	transformComplete bool
}

var defaultBufSize int32 = 4096

func NewReader(r io.Reader, t Transformer) (out *Reader) {
	t.Reset()
	return &Reader{r: r, t: t, dst: make([]byte, defaultBufSize), src: make([]byte, defaultBufSize)}
}

func (r *Reader) Read(p []byte) (out int32, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*Reader).Read called on nil"))
	}
	var (
		n   int32 = int32(0)
		err       = error(nil)
	)
	_ = n
	_ = err
	for {

		if r.dst0 != r.dst1 {
			n = int32(copy(p, moxierun.Reslice(r.dst, int32(r.dst0), int32(r.dst1))))
			r.dst0 += n
			if r.dst0 == r.dst1 && r.transformComplete {
				return n, r.err
			}
			return n, nil
		} else if r.transformComplete {
			return 0, r.err
		}

		if r.src0 != r.src1 || r.err != nil {
			r.dst0 = 0
			r.dst1, n, err = r.t.Transform(r.dst, moxierun.Reslice(r.src, int32(r.src0), int32(r.src1)), r.err == io.EOF)
			r.src0 += n
			switch {
			case err == nil:
				if r.src0 != r.src1 {
					r.err = errInconsistentByteCount
				}

				r.transformComplete = r.err != nil
				continue
			case err == ErrShortDst && (r.dst1 != 0 || n != 0):

				continue
			case err == ErrShortSrc && r.src1-r.src0 != int32(len(r.src)) && r.err == nil:

			default:
				r.transformComplete = true

				if r.err == nil || r.err == io.EOF {
					r.err = err
				}
				continue
			}
		}

		if r.src0 != 0 {
			r.src0, r.src1 = 0, int32(copy(r.src, moxierun.Reslice(r.src, int32(r.src0), int32(r.src1))))
		}
		n, r.err = io.ReadIntoN(r.r, r.src, r.src1)
		r.src1 += n
	}
	panic("moxie: unreachable")
}

type Writer struct {
	w   io.Writer
	t   Transformer
	dst []byte
	src []byte
	n   int32
}

func NewWriter(w io.Writer, t Transformer) (out *Writer) {
	t.Reset()
	return &Writer{w: w, t: t, dst: make([]byte, defaultBufSize), src: make([]byte, defaultBufSize)}
}

func (w *Writer) Write(data []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*Writer).Write called on nil"))
	}
	src := data
	_ = src
	if w.n > 0 {

		n = mxutil.CopyAt(w.src, w.n, data)
		w.n += n
		src = moxierun.Reslice(w.src, int32(0), int32(w.n))
	}

	var nDst int32
	_ = nDst
	var nSrc int32
	_ = nSrc
	var terr error
	_ = terr
	var m int32
	_ = m
	for {
		nDst, nSrc, terr = w.t.Transform(w.dst, src, false)
		if _, werr := w.w.Write(moxierun.Reslice(w.dst, int32(0), int32(nDst))); werr != nil {
			return n, werr
		}
		src = moxierun.Reslice(src, int32(nSrc), int32(len(src)))
		if w.n == 0 {
			n += nSrc
		} else if int32(len(src)) <= n {

			w.n = 0
			n -= int32(len(src))
			src = moxierun.Reslice(data, int32(n), int32(len(data)))
			if n < int32(len(data)) && (terr == nil || terr == ErrShortSrc) {
				continue
			}
		}
		switch terr {
		case ErrShortDst:

			if nDst > 0 || nSrc > 0 {
				continue
			}
		case ErrShortSrc:
			if int32(len(src)) < int32(len(w.src)) {
				m = int32(copy(w.src, src))

				if w.n == 0 {
					n += m
				}
				w.n = m
				terr = nil
			} else if nDst > 0 || nSrc > 0 {

				continue
			}
		case nil:
			if w.n > 0 {
				terr = errInconsistentByteCount
			}
		}
		return n, terr
	}
	panic("moxie: unreachable")
}

func (w *Writer) Close() (out error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*Writer).Close called on nil"))
	}
	src := moxierun.Reslice(w.src, int32(0), int32(w.n))
	_ = src
	for {
		nDst, nSrc, err := w.t.Transform(w.dst, src, true)
		_ = nDst
		_ = nSrc
		_ = err
		if _, werr := w.w.Write(moxierun.Reslice(w.dst, int32(0), int32(nDst))); werr != nil {
			return werr
		}
		if err != ErrShortDst {
			return err
		}
		src = moxierun.Reslice(src, int32(nSrc), int32(len(src)))
	}
	panic("moxie: unreachable")
}

type nop struct {
	NopResetter
}

func (x *nop) Transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*nop).Transform called on nil"))
	}
	var n int32 = int32(copy(dst, src))
	_ = n
	if n < int32(len(src)) {
		err = ErrShortDst
	}
	return n, n, err
}

func (x *nop) Span(src []byte, atEOF bool) (n int32, err error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*nop).Span called on nil"))
	}
	return int32(len(src)), nil
}

type discard struct {
	NopResetter
}

func (x *discard) Transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*discard).Transform called on nil"))
	}
	return 0, int32(len(src)), nil
}

func Discard() (out Transformer) {
	return func() Transformer {
		__moxie_iface_tmp := discard{}
		return &__moxie_iface_tmp
	}()
}

func Nop() (out SpanningTransformer) {
	return func() SpanningTransformer {
		__moxie_iface_tmp := nop{}
		return &__moxie_iface_tmp
	}()
}

type chain struct {
	link     []link
	err      error
	errStart int32
}

func (c *chain) fatalError(errIndex int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*chain).fatalError called on nil"))
	}
	if i := errIndex + 1; i > c.errStart {
		c.errStart = i
		c.err = err
	}
}

type link struct {
	t Transformer
	b []byte
	p int32
	n int32
}

func (l *link) src() (out []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*link).src called on nil"))
	}
	return []byte(moxierun.Reslice(l.b, int32(l.p), int32(l.n)))
}

func (l *link) dst() (out []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*link).dst called on nil"))
	}
	return []byte(moxierun.Reslice(l.b, int32(l.n), int32(len(l.b))))
}

func Chain(t ...Transformer) (out Transformer) {
	if int32(len(t)) == 0 {
		return func() Transformer {
			__moxie_iface_tmp := nop{}
			return &__moxie_iface_tmp
		}()
	}
	c := &chain{link: make([]link, int32(len(t))+1)}
	_ = c
	for __moxie_i, tt := range t {
		_ = __moxie_i
		_ = tt
		var i int32 = int32(__moxie_i)
		_ = i
		c.link[i].t = tt
	}

	b := make([]byte, defaultBufSize*(int32(len(t))-1))
	_ = b
	for i := int32(0); i < int32(len(t))-1; i++ {
		c.link[i+1].b = moxierun.Reslice(b, int32(i*defaultBufSize), int32((i+1)*defaultBufSize))
	}
	return c
}

func (c *chain) Reset() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*chain).Reset called on nil"))
	}
	for __moxie_i, l := range c.link {
		_ = __moxie_i
		_ = l
		var i int32 = int32(__moxie_i)
		_ = i
		if l.t != nil {
			l.t.Reset()
		}
		c.link[i].p, c.link[i].n = 0, 0
	}
}

func (c *chain) Transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*chain).Transform called on nil"))
	}

	srcL := &c.link[0]
	_ = srcL
	dstL := &c.link[int32(len(c.link))-1]
	_ = dstL
	srcL.b, srcL.p, srcL.n = src, 0, int32(len(src))
	dstL.b, dstL.n = dst, 0
	var lastFull, needProgress bool
	_ = lastFull
	_ = needProgress

	var in *link
	_ = in
	var out *link
	_ = out
	var dstN int32
	_ = dstN
	var srcN int32
	_ = srcN
	var err0 error
	_ = err0

	for low, i, high := c.errStart, c.errStart, int32(int32(len(c.link))-2); low <= i && i <= high; {
		in, out = &c.link[i], &c.link[i+1]
		dstN, srcN, err0 = in.t.Transform(out.dst(), in.src(), atEOF && low == i)
		out.n += dstN
		in.p += srcN
		if i > 0 && in.p == in.n {
			in.p, in.n = 0, 0
		}
		needProgress, lastFull = lastFull, false
		switch err0 {
		case ErrShortDst:

			if i == high {
				return dstL.n, srcL.p, ErrShortDst
			}
			if out.n != 0 {
				i++

				lastFull = true
				continue
			}

			c.fatalError(i, errShortInternal)
		case ErrShortSrc:
			if i == 0 {

				err = ErrShortSrc
				break
			}

			if needProgress && srcN == 0 || in.n-in.p == int32(len(in.b)) {

				c.fatalError(i, errShortInternal)
				break
			}

			in.p, in.n = 0, int32(copy(in.b, in.src()))

			if i > low {
				i--
				continue
			}
		case nil:

			if i > low {
				i--
				continue
			}
		default:
			c.fatalError(i, err0)
		}

		i++
		low = i
	}

	if c.errStart > 0 {
		for i := int32(1); i < c.errStart; i++ {
			c.link[i].p, c.link[i].n = 0, 0
		}
		err, c.errStart, c.err = c.err, 0, nil
	}
	return dstL.n, srcL.p, err
}

func RemoveFunc(f func(r rune) bool) (out Transformer) {
	return func() Transformer {
		__moxie_iface_tmp := removeF(f)
		return &__moxie_iface_tmp
	}()
}

type removeF func(r rune) bool

func (x *removeF) Reset() {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*removeF).Reset called on nil"))
	}
}

func (t *removeF) Transform(dst []byte, src []byte, atEOF bool) (nDst int32, nSrc int32, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: transform.(*removeF).Transform called on nil"))
	}
	for r, sz := rune(0), int32(0); int32(len(src)) > 0; src = moxierun.Reslice(src, int32(sz), int32(len(src))) {
		if r = rune(src[0]); r < rune(utf8.RuneSelf) {
			sz = 1
		} else {
			r, sz = utf8.DecodeRune(src)
			if sz == 1 {

				if !atEOF && !utf8.FullRune(src) {
					err = ErrShortSrc
					break
				}

				if !(*t)(r) {
					if nDst+3 > int32(len(dst)) {
						err = ErrShortDst
						break
					}
					nDst += mxutil.CopyAt(dst, nDst, moxierun.Lit("\uFFFD"))
				}
				nSrc++
				continue
			}
		}
		if !(*t)(r) {
			if nDst+sz > int32(len(dst)) {
				err = ErrShortDst
				break
			}
			nDst += mxutil.CopyAt(dst, nDst, moxierun.Reslice(src, int32(0), int32(sz)))
		}
		nSrc += sz
	}
	return nDst, nSrc, err
}

func grow(b []byte, n int32) (out []byte) {
	var m int32 = int32(len(b))
	_ = m
	if m <= 32 {
		m = 64
	} else if m <= 256 {
		m *= 2
	} else {
		m += m >> 1
	}
	buf := make([]byte, m)
	_ = buf
	copy(buf, moxierun.Reslice(b, int32(0), int32(n)))
	return []byte(buf)
}

var initialBufSize int32 = 128

func String(t Transformer, s []byte) (result []byte, n int32, err error) {
	t.Reset()
	if int32(len(s)) == 0 {

		if _, _, terr := t.Transform(nil, nil, true); terr == nil {
			return moxierun.Lit(""), 0, nil
		}
	}

	buf := make([]byte, 2*initialBufSize)
	_ = buf
	dst := moxierun.Reslice3(buf, int32(0), int32(initialBufSize), int32(initialBufSize))
	_ = dst
	src := moxierun.Reslice(buf, int32(initialBufSize), int32(2*initialBufSize))
	_ = src
	var (
		nDst int32 = int32(0)
		nSrc int32 = int32(0)
	)
	_ = nDst
	_ = nSrc
	var (
		pDst int32 = int32(0)
		pSrc int32 = int32(0)
	)
	_ = pDst
	_ = pSrc
	var pPrefix int32 = 0
	_ = pPrefix
	for {

		nb := mxutil.CopyFrom(src, []byte(s), pSrc)
		_ = nb
		nDst, nSrc, err = t.Transform(dst, moxierun.Reslice(src, int32(0), int32(nb)), pSrc+nb == int32(len(s)))
		pDst += nDst
		pSrc += nSrc

		if !bytes.Equal(moxierun.Reslice(dst, int32(0), int32(nDst)), moxierun.Reslice(src, int32(0), int32(nSrc))) {
			break
		}
		pPrefix = pSrc
		if err == ErrShortDst {

			break
		} else if err == ErrShortSrc {
			if nSrc == 0 {

				break
			}

		} else if err != nil || pPrefix == int32(len(s)) {
			return []byte(s[:pPrefix]), pPrefix, err
		}
	}

	if pPrefix != 0 {
		newDst := dst
		_ = newDst
		if pDst > int32(len(newDst)) {
			newDst = make([]byte, int32(len(s))+nDst-nSrc)
		}
		mxutil.CopyRange(newDst, pPrefix, dst, 0, nDst)
		mxutil.CopyRange(newDst, 0, []byte(s), 0, pPrefix)
		dst = newDst
	}

	if (err == nil && pSrc == int32(len(s))) || (err != nil && err != ErrShortDst && err != ErrShortSrc) {
		return []byte(moxierun.Reslice(dst, int32(0), int32(pDst))), pSrc, err
	}

	for {
		nb := mxutil.CopyFrom(src, []byte(s), pSrc)
		_ = nb
		atEOF := pSrc+nb == int32(len(s))
		_ = atEOF
		dstN, srcN, terr := t.Transform(moxierun.Reslice(dst, int32(pDst), int32(len(dst))), moxierun.Reslice(src, int32(0), int32(nb)), atEOF)
		_ = dstN
		_ = srcN
		_ = terr
		pDst += dstN
		pSrc += srcN

		if terr == ErrShortDst {
			if dstN == 0 {
				dst = grow(dst, pDst)
			}
		} else if terr == ErrShortSrc {
			if atEOF {
				return []byte(moxierun.Reslice(dst, int32(0), int32(pDst))), pSrc, terr
			}
			if srcN == 0 {
				src = grow(src, 0)
			}
		} else if terr != nil || pSrc == int32(len(s)) {
			return []byte(moxierun.Reslice(dst, int32(0), int32(pDst))), pSrc, terr
		}
	}
	panic("moxie: unreachable")
}

func Bytes(t Transformer, b []byte) (result []byte, n int32, err error) {
	return doAppend(t, 0, make([]byte, int32(len(b))), b)
}

func Append(t Transformer, dst []byte, src []byte) (result []byte, n int32, err error) {
	if int32(len(dst)) == int32(cap(dst)) {
		var nb int32 = int32(len(src)) + int32(len(dst))
		_ = nb
		b := make([]byte, nb)
		_ = b
		dst = moxierun.Reslice(b, int32(0), int32(int32(copy(b, dst))))
	}
	return doAppend(t, int32(len(dst)), moxierun.Reslice(dst, int32(0), int32(int32(cap(dst)))), src)
}

func doAppend(t Transformer, pDst int32, dst []byte, src []byte) (result []byte, n int32, err error) {
	t.Reset()
	var pSrc int32 = 0
	_ = pSrc
	for {
		nDst, nSrc, terr := t.Transform(moxierun.Reslice(dst, int32(pDst), int32(len(dst))), moxierun.Reslice(src, int32(pSrc), int32(len(src))), true)
		_ = nDst
		_ = nSrc
		_ = terr
		pDst += nDst
		pSrc += nSrc
		if terr != ErrShortDst {
			return []byte(moxierun.Reslice(dst, int32(0), int32(pDst))), pSrc, terr
		}

		if nDst == 0 {
			dst = grow(dst, pDst)
		}
	}
	panic("moxie: unreachable")
}

var ErrEndOfSpan error

var ErrShortDst error

var ErrShortSrc error

var errInconsistentByteCount error

var errShortInternal error

func init() {
	ErrShortDst = errors.New(moxierun.Lit("transform: short destination buffer"))
	ErrShortSrc = errors.New(moxierun.Lit("transform: short source buffer"))
	ErrEndOfSpan = errors.New(moxierun.Lit("transform: input and output are not identical"))
	errInconsistentByteCount = errors.New(moxierun.Lit("transform: inconsistent byte count returned"))
	errShortInternal = errors.New(moxierun.Lit("transform: short internal buffer"))
}

//mxtogo:generated stringer
func (v NopResetter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nop) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v discard) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v chain) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v link) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v removeF) String() string {
	return string("func(r rune) bool")
}
