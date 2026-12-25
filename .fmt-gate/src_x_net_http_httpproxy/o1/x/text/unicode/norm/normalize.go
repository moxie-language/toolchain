package norm

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"

	"moxieout/x/text/transform"
)

type Form int32

const (
	NFC  Form = 0
	NFD       = Form(1)
	NFKC      = Form(2)
	NFKD      = Form(3)
)

func (f Form) Bytes(b []byte) (res []byte) {
	src := inputBytes(b)
	_ = src
	ft := initFormTable()[f]
	_ = ft
	n, ok := ft.quickSpan(src, 0, int32(len(b)), true)
	_ = n
	_ = ok
	if ok {
		return []byte(b)
	}
	out := make([]byte, n, int32(len(b)))
	_ = out
	copy(out, moxierun.Reslice(b, int32(0), int32(n)))
	rb := reorderBuffer{f: *ft, src: src, nsrc: int32(len(b)), out: out, flushF: func() flushFunc {
		__moxie_iface_tmp := plainFlush{f: appendFlush}
		return &__moxie_iface_tmp
	}()}
	_ = rb
	rb.allocBuffers()
	return []byte(doAppendInner(&rb, n))
}

func (f Form) String(s []byte) (res []byte) {
	src := inputString([]byte(s))
	_ = src
	ft := initFormTable()[f]
	_ = ft
	n, ok := ft.quickSpan(src, 0, int32(len(s)), true)
	_ = n
	_ = ok
	if ok {
		return []byte(s)
	}
	out := make([]byte, n, int32(len(s)))
	_ = out
	copy(out, s[0:n])
	rb := reorderBuffer{f: *ft, src: src, nsrc: int32(len(s)), out: out, flushF: func() flushFunc {
		__moxie_iface_tmp := plainFlush{f: appendFlush}
		return &__moxie_iface_tmp
	}()}
	_ = rb
	rb.allocBuffers()
	return []byte(doAppendInner(&rb, n))
}

func (f Form) IsNormal(b []byte) (res bool) {
	src := inputBytes(b)
	_ = src
	ft := initFormTable()[f]
	_ = ft
	bp, ok := ft.quickSpan(src, 0, int32(len(b)), true)
	_ = bp
	_ = ok
	if ok {
		return true
	}
	rb := reorderBuffer{f: *ft, src: src, nsrc: int32(len(b))}
	_ = rb
	rb.setFlusher(nil, func() flushFunc {
		__moxie_iface_tmp := plainFlush{f: cmpNormalBytes}
		return &__moxie_iface_tmp
	}())
	for bp < int32(len(b)) {
		rb.out = moxierun.Reslice(b, int32(bp), int32(len(b)))
		if bp = decomposeSegment(&rb, bp, true); bp < 0 {
			return false
		}
		bp, _ = rb.f.quickSpan(rb.src, bp, int32(len(b)), true)
	}
	return true
}

func cmpNormalBytes(rb *reorderBuffer) (res bool) {
	b := rb.out
	_ = b
	for i := int32(0); i < rb.nrune; i++ {
		info := rb.rune[i]
		_ = info
		if int32(info.size) > int32(len(b)) {
			return false
		}
		p := info.pos
		_ = p
		pe := p + info.size
		_ = pe
		for ; p < pe; p++ {
			if b[0] != rb.byte[p] {
				return false
			}
			b = moxierun.Reslice(b, int32(1), int32(len(b)))
		}
	}
	return true
}

func (f Form) IsNormalString(s []byte) (out bool) {
	src := inputString([]byte(s))
	_ = src
	ft := initFormTable()[f]
	_ = ft
	bp, ok := ft.quickSpan(src, 0, int32(len(s)), true)
	_ = bp
	_ = ok
	if ok {
		return true
	}
	rb := reorderBuffer{f: *ft, src: src, nsrc: int32(len(s))}
	_ = rb
	rb.setFlusher(nil, &normalStringFlush{s: []byte(s), bp: &bp})
	for bp < int32(len(s)) {
		if bp = decomposeSegment(&rb, bp, true); bp < 0 {
			return false
		}
		bp, _ = rb.f.quickSpan(rb.src, bp, int32(len(s)), true)
	}
	return true
}

type normalStringFlush struct {
	s  []byte
	bp *int32
}

func (x *normalStringFlush) flush(rb *reorderBuffer) (rok bool) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*normalStringFlush).flush called on nil"))
	}

	var info Properties
	_ = info
	var p, pe uint8
	_ = p
	_ = pe
	for i := int32(0); i < rb.nrune; i++ {
		info = rb.rune[i]
		if *x.bp+int32(info.size) > int32(len(x.s)) {
			return false
		}
		p = info.pos
		pe = p + info.size
		for ; p < pe; p++ {
			if x.s[*x.bp] != rb.byte[p] {
				return false
			}
			*x.bp = *x.bp + 1
		}
	}
	return true
}

func patchTail(rb *reorderBuffer) (res bool) {
	info, p := lastRuneStart(&rb.f, rb.out)
	_ = info
	_ = p
	if p == -1 || info.size == 0 {
		return true
	}
	end := p + int32(info.size)
	_ = end
	var extra int32 = int32(len(rb.out)) - end
	_ = extra
	if extra > 0 {

		x := make([]byte, 0)
		_ = x
		x = moxierun.Push(x, moxierun.Reslice(rb.out, int32(int32(len(rb.out))-extra), int32(len(rb.out)))...)
		rb.out = moxierun.Resize(rb.out, end)
		decomposeToLastBoundary(rb)
		rb.doFlush()
		rb.out = moxierun.Push(rb.out, x...)
		return false
	}
	buf := moxierun.Reslice(rb.out, int32(p), int32(len(rb.out)))
	_ = buf
	rb.out = moxierun.Resize(rb.out, p)
	decomposeToLastBoundary(rb)
	if s := rb.ss.next(info); s == ssStarter {
		rb.doFlush()
		rb.ss.first(info)
	} else if s == ssOverflow {
		rb.doFlush()
		rb.insertCGJ()
		rb.ss = 0
	}
	rb.insertUnsafe(inputBytes(buf), 0, info)
	return true
}

func appendQuick(rb *reorderBuffer, i int32) (res int32) {
	if rb.nsrc == i {
		return i
	}
	end, _ := rb.f.quickSpan(rb.src, i, rb.nsrc, true)
	_ = end
	rb.out = rb.src.appendSlice(rb.out, i, end)
	return end
}

func (f Form) Append(out []byte, src ...byte) (res []byte) {
	return []byte(f.doAppend(out, inputBytes(src), int32(len(src))))
}

func (f Form) doAppend(out []byte, src input, n int32) (res []byte) {
	if n == 0 {
		return []byte(out)
	}
	ft := initFormTable()[f]
	_ = ft

	if int32(len(out)) == 0 {
		p, _ := ft.quickSpan(src, 0, n, true)
		_ = p
		out = src.appendSlice(out, 0, p)
		if p == n {
			return []byte(out)
		}
		rbQuick := reorderBuffer{f: *ft, src: src, nsrc: n, out: out, flushF: func() flushFunc {
			__moxie_iface_tmp := plainFlush{f: appendFlush}
			return &__moxie_iface_tmp
		}()}
		_ = rbQuick
		return []byte(doAppendInner(&rbQuick, p))
	}
	rb := reorderBuffer{f: *ft, src: src, nsrc: n}
	_ = rb
	return []byte(doAppend(&rb, out, 0))
}

func doAppend(rb *reorderBuffer, out []byte, p int32) (res []byte) {
	rb.setFlusher(out, func() flushFunc {
		__moxie_iface_tmp := plainFlush{f: appendFlush}
		return &__moxie_iface_tmp
	}())
	src, n := rb.src, rb.nsrc
	_ = src
	_ = n
	doMerge := int32(len(out)) > 0
	_ = doMerge
	if q := src.skipContinuationBytes(p); q > p {

		rb.out = src.appendSlice(rb.out, p, q)
		p = q
		doMerge = patchTail(rb)
	}
	fd := &rb.f
	_ = fd
	if doMerge {
		var info Properties
		_ = info
		if p < n {
			info = fd.info(src, p)
			if !info.BoundaryBefore() || info.nLeadingNonStarters() > 0 {
				if p == 0 {
					decomposeToLastBoundary(rb)
				}
				p = decomposeSegment(rb, p, true)
			}
		}
		if info.size == 0 {
			rb.doFlush()

			return []byte(src.appendSlice(rb.out, p, n))
		}
		if rb.nrune > 0 {
			return []byte(doAppendInner(rb, p))
		}
	}
	p = appendQuick(rb, p)
	return []byte(doAppendInner(rb, p))
}

func doAppendInner(rb *reorderBuffer, p int32) (res []byte) {
	for n := rb.nsrc; p < n; {
		p = decomposeSegment(rb, p, true)
		p = appendQuick(rb, p)
	}
	return []byte(rb.out)
}

func (f Form) AppendString(out []byte, src []byte) (res []byte) {
	return []byte(f.doAppend(out, inputString([]byte(src)), int32(len(src))))
}

func (f Form) QuickSpan(b []byte) (out int32) {
	n, _ := initFormTable()[f].quickSpan(inputBytes(b), 0, int32(len(b)), true)
	_ = n
	return n
}

func (f Form) Span(b []byte, atEOF bool) (n int32, err error) {
	n, ok := initFormTable()[f].quickSpan(inputBytes(b), 0, int32(len(b)), atEOF)
	_ = n
	_ = ok
	if n < int32(len(b)) {
		if !ok {
			err = transform.ErrEndOfSpan
		} else {
			err = transform.ErrShortSrc
		}
	}
	return n, err
}

func (f Form) SpanString(s []byte, atEOF bool) (n int32, err error) {
	n, ok := initFormTable()[f].quickSpan(inputString([]byte(s)), 0, int32(len(s)), atEOF)
	_ = n
	_ = ok
	if n < int32(len(s)) {
		if !ok {
			err = transform.ErrEndOfSpan
		} else {
			err = transform.ErrShortSrc
		}
	}
	return n, err
}

func (f *formInfo) quickSpan(src input, i int32, end int32, atEOF bool) (n int32, ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*formInfo).quickSpan called on nil"))
	}
	var lastCC uint8
	_ = lastCC
	ss := streamSafe(0)
	_ = ss
	lastSegStart := i
	_ = lastSegStart
	for n = end; i < n; {
		if j := src.skipASCII(i, n); i != j {
			i = j
			lastSegStart = i - 1
			lastCC = 0
			ss = 0
			continue
		}
		info := f.info(src, i)
		_ = info
		if info.size == 0 {
			if atEOF {

				return n, true
			}
			return lastSegStart, true
		}

		switch ss.next(info) {
		case ssStarter:
			lastSegStart = i
		case ssOverflow:
			return lastSegStart, false
		case ssSuccess:
			if lastCC > info.ccc {
				return lastSegStart, false
			}
		}
		if f.composing {
			if !info.isYesC() {
				break
			}
		} else {
			if !info.isYesD() {
				break
			}
		}
		lastCC = info.ccc
		i += int32(info.size)
	}
	if i == n {
		if !atEOF {
			n = lastSegStart
		}
		return n, true
	}
	return lastSegStart, false
}

func (f Form) QuickSpanString(s []byte) (out int32) {
	n, _ := initFormTable()[f].quickSpan(inputString([]byte(s)), 0, int32(len(s)), true)
	_ = n
	return n
}

func (f Form) FirstBoundary(b []byte) (out int32) {
	return f.firstBoundary(inputBytes(b), int32(len(b)))
}

func (f Form) firstBoundary(src input, nsrc int32) (out int32) {
	i := src.skipContinuationBytes(0)
	_ = i
	if i >= nsrc {
		return -1
	}
	fd := initFormTable()[f]
	_ = fd
	ss := streamSafe(0)
	_ = ss

	for {
		info := fd.info(src, i)
		_ = info
		if info.size == 0 {
			return -1
		}
		if s := ss.next(info); s != ssSuccess {
			return i
		}
		i += int32(info.size)
		if i >= nsrc {
			if !info.BoundaryAfter() && !ss.isMax() {
				return -1
			}
			return nsrc
		}
	}
	panic("moxie: unreachable")
}

func (f Form) FirstBoundaryInString(s []byte) (out int32) {
	return f.firstBoundary(inputString([]byte(s)), int32(len(s)))
}

func (f Form) NextBoundary(b []byte, atEOF bool) (out int32) {
	return f.nextBoundary(inputBytes(b), int32(len(b)), atEOF)
}

func (f Form) NextBoundaryInString(s []byte, atEOF bool) (out int32) {
	return f.nextBoundary(inputString([]byte(s)), int32(len(s)), atEOF)
}

func (f Form) nextBoundary(src input, nsrc int32, atEOF bool) (out int32) {
	if nsrc == 0 {
		if atEOF {
			return 0
		}
		return -1
	}
	fd := initFormTable()[f]
	_ = fd
	info := fd.info(src, 0)
	_ = info
	if info.size == 0 {
		if atEOF {
			return 1
		}
		return -1
	}
	ss := streamSafe(0)
	_ = ss
	ss.first(info)
	for i := int32(info.size); i < nsrc; i += int32(info.size) {
		info = fd.info(src, i)
		if info.size == 0 {
			if atEOF {
				return i
			}
			return -1
		}

		if s := ss.next(info); s != ssSuccess {
			return i
		}
	}
	if !atEOF && !info.BoundaryAfter() && !ss.isMax() {
		return -1
	}
	return nsrc
}

func (f Form) LastBoundary(b []byte) (out int32) {
	return lastBoundary(initFormTable()[f], b)
}

func lastBoundary(fd *formInfo, b []byte) (out int32) {
	var i int32 = int32(len(b))
	_ = i
	info, p := lastRuneStart(fd, b)
	_ = info
	_ = p
	if p == -1 {
		return -1
	}
	if info.size == 0 {

		if p == 0 {

			return -1
		}
		i = p
		info, p = lastRuneStart(fd, moxierun.Reslice(b, int32(0), int32(i)))
		if p == -1 {

			return i
		}
	}
	if p+int32(info.size) != i {

		return i
	}
	if info.BoundaryAfter() {
		return i
	}
	ss := streamSafe(0)
	_ = ss
	v := ss.backwards(info)
	_ = v
	for i = p; i >= 0 && v != ssStarter; i = p {
		info, p = lastRuneStart(fd, moxierun.Reslice(b, int32(0), int32(i)))
		if v = ss.backwards(info); v == ssOverflow {
			break
		}
		if p+int32(info.size) != i {
			if p == -1 {

				return -1
			}
			return i
		}
	}
	return i
}

func decomposeSegment(rb *reorderBuffer, sp int32, atEOF bool) (out int32) {

	info := rb.f.info(rb.src, sp)
	_ = info
	if info.size == 0 {
		return 0
	}
	if s := rb.ss.next(info); s == ssStarter {

		if rb.nrune > 0 {
			goto end
		}
	} else if s == ssOverflow {
		rb.insertCGJ()
		goto end
	}
	if err := rb.insertFlush(rb.src, sp, info); err != iSuccess {
		return int32(err)
	}
	for {
		sp += int32(info.size)
		if sp >= rb.nsrc {
			if !atEOF && !info.BoundaryAfter() {
				return int32(iShortSrc)
			}
			break
		}
		info = rb.f.info(rb.src, sp)
		if info.size == 0 {
			if !atEOF {
				return int32(iShortSrc)
			}
			break
		}
		if s := rb.ss.next(info); s == ssStarter {
			break
		} else if s == ssOverflow {
			rb.insertCGJ()
			break
		}
		if err := rb.insertFlush(rb.src, sp, info); err != iSuccess {
			return int32(err)
		}
	}
end:
	if !rb.doFlush() {
		return int32(iShortDst)
	}
	return sp
}

func lastRuneStart(fd *formInfo, buf []byte) (out Properties, res int32) {
	var p int32 = int32(len(buf)) - 1
	_ = p
	for ; p >= 0 && !utf8.RuneStart(buf[p]); p-- {
	}
	if p < 0 {
		return Properties{}, -1
	}
	return fd.info(inputBytes(buf), p), p
}

func decomposeToLastBoundary(rb *reorderBuffer) {
	fd := &rb.f
	_ = fd
	info, i := lastRuneStart(fd, rb.out)
	_ = info
	_ = i
	if int32(info.size) != int32(len(rb.out))-i {

		return
	}
	if info.BoundaryAfter() {
		return
	}
	add := make([]Properties, maxNonStarters+1)
	_ = add
	var padd int32 = 0
	_ = padd
	ss := streamSafe(0)
	_ = ss
	var p int32 = int32(len(rb.out))
	_ = p
	for {
		add[padd] = info
		v := ss.backwards(info)
		_ = v
		if v == ssOverflow {

			break
		}
		padd++
		p -= int32(info.size)
		if v == ssStarter || p < 0 {
			break
		}
		info, i = lastRuneStart(fd, moxierun.Reslice(rb.out, int32(0), int32(p)))
		if int32(info.size) != p-i {
			break
		}
	}
	rb.ss = ss

	buf := make([]byte, maxBufferSize*utf8.UTFMax)
	_ = buf
	cp := moxierun.Reslice(buf, int32(0), int32(mxutil.CopyFrom(moxierun.Reslice(buf, int32(0), int32(len(buf))), rb.out, p)))
	_ = cp
	rb.out = moxierun.Resize(rb.out, p)
	for padd--; padd >= 0; padd-- {
		info = add[padd]
		rb.insertUnsafe(inputBytes(cp), 0, info)
		cp = moxierun.Reslice(cp, int32(info.size), int32(len(cp)))
	}
}

//mxtogo:generated stringer
func (v normalStringFlush) String() string {
	return string(moxierun.Render(v))
}
