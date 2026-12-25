package norm

import (
	"moxieout/fmt"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

var MaxSegmentSize = maxByteBufferSize

type Iter struct {
	rb       reorderBuffer
	buf      []byte
	info     Properties
	next     iterFunc
	asciiF   iterFunc
	p        int32
	multiSeg []byte
}

type iterFunc func(*Iter) []byte

func (i *Iter) Init(f Form, src []byte) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).Init called on nil"))
	}
	i.p = 0
	i.buf = make([]byte, maxByteBufferSize)
	if int32(len(src)) == 0 {
		i.setDone()
		i.rb.nsrc = 0
		return
	}
	i.multiSeg = nil
	i.rb.init(f, src)
	i.next = i.rb.f.nextMain
	i.asciiF = nextASCIIBytes
	i.info = i.rb.f.info(i.rb.src, i.p)
	i.rb.ss.first(i.info)
}

func (i *Iter) InitString(f Form, src []byte) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).InitString called on nil"))
	}
	i.p = 0
	i.buf = make([]byte, maxByteBufferSize)
	if int32(len(src)) == 0 {
		i.setDone()
		i.rb.nsrc = 0
		return
	}
	i.multiSeg = nil
	i.rb.initString(f, src)
	i.next = i.rb.f.nextMain
	i.asciiF = nextASCIIString
	i.info = i.rb.f.info(i.rb.src, i.p)
	i.rb.ss.first(i.info)
}

func (i *Iter) Seek(offset int64, whence int32) (out int64, res error) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).Seek called on nil"))
	}
	var abs int64
	_ = abs
	switch whence {
	case 0:
		abs = offset
	case 1:
		abs = int64(i.p) + offset
	case 2:
		abs = int64(i.rb.nsrc) + offset
	default:
		return 0, fmt.Errorf(moxierun.Lit("norm: invalid whence"))
	}
	if abs < 0 {
		return 0, fmt.Errorf(moxierun.Lit("norm: negative position"))
	}
	if int32(abs) >= i.rb.nsrc {
		i.setDone()
		return int64(i.p), nil
	}
	i.p = int32(abs)
	i.multiSeg = nil
	i.next = i.rb.f.nextMain
	i.info = i.rb.f.info(i.rb.src, i.p)
	i.rb.ss.first(i.info)
	return abs, nil
}

func (i *Iter) returnSlice(a int32, b int32) (out []byte) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).returnSlice called on nil"))
	}
	if moxierun.BytesEqual(i.rb.src.bytes, nil) {
		return []byte(moxierun.Reslice(i.buf, int32(0), int32(int32(copy(i.buf, moxierun.Reslice(i.rb.src.str, int32(a), int32(b)))))))
	}
	return []byte(moxierun.Reslice(i.rb.src.bytes, int32(a), int32(b)))
}

func (i *Iter) Pos() (out int32) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).Pos called on nil"))
	}
	return i.p
}

func (i *Iter) setDone() {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).setDone called on nil"))
	}
	i.next = nextDone
	i.p = i.rb.nsrc
}

func (i *Iter) Done() (out bool) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).Done called on nil"))
	}
	return i.p >= i.rb.nsrc
}

func (i *Iter) Next() (out []byte) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*Iter).Next called on nil"))
	}
	return []byte(i.next(i))
}

func nextASCIIBytes(i *Iter) (out []byte) {
	p := i.p + 1
	_ = p
	if p >= i.rb.nsrc {
		p0 := i.p
		_ = p0
		i.setDone()
		return []byte(moxierun.Reslice(i.rb.src.bytes, int32(p0), int32(p)))
	}
	if i.rb.src.bytes[p] < utf8.RuneSelf {
		p0 := i.p
		_ = p0
		i.p = p
		return []byte(moxierun.Reslice(i.rb.src.bytes, int32(p0), int32(p)))
	}
	i.info = i.rb.f.info(i.rb.src, i.p)
	i.next = i.rb.f.nextMain
	return []byte(i.next(i))
}

func nextASCIIString(i *Iter) (out []byte) {
	p := i.p + 1
	_ = p
	if p >= i.rb.nsrc {
		i.buf[0] = i.rb.src.str[i.p]
		i.setDone()
		return []byte(moxierun.Reslice(i.buf, int32(0), int32(1)))
	}
	if i.rb.src.str[p] < utf8.RuneSelf {
		i.buf[0] = i.rb.src.str[i.p]
		i.p = p
		return []byte(moxierun.Reslice(i.buf, int32(0), int32(1)))
	}
	i.info = i.rb.f.info(i.rb.src, i.p)
	i.next = i.rb.f.nextMain
	return []byte(i.next(i))
}

func nextHangul(i *Iter) (out []byte) {
	p := i.p
	_ = p
	next := p + hangulUTF8Size
	_ = next
	if next >= i.rb.nsrc {
		i.setDone()
	} else if i.rb.src.hangul(next) == 0 {
		i.rb.ss.next(i.info)
		i.info = i.rb.f.info(i.rb.src, i.p)
		i.next = i.rb.f.nextMain
		return []byte(i.next(i))
	}
	i.p = next
	return []byte(moxierun.Reslice(i.buf, int32(0), int32(decomposeHangul(moxierun.Reslice(i.buf, int32(0), int32(len(i.buf))), i.rb.src.hangul(p)))))
}

func nextDone(i *Iter) (out []byte) { return nil }

func nextMulti(i *Iter) (out []byte) {
	var j int32 = 0
	_ = j
	d := i.multiSeg
	_ = d

	for j = 1; j < int32(len(d)) && !utf8.RuneStart(d[j]); j++ {
	}
	for j < int32(len(d)) {
		info := i.rb.f.info(input{bytes: d}, j)
		_ = info
		if info.BoundaryBefore() {
			i.multiSeg = moxierun.Reslice(d, int32(j), int32(len(d)))
			return []byte(moxierun.Reslice(d, int32(0), int32(j)))
		}
		j += int32(info.size)
	}

	i.next = i.rb.f.nextMain
	return []byte(i.next(i))
}

func nextMultiNorm(i *Iter) (out []byte) {
	var j int32 = 0
	_ = j
	d := i.multiSeg
	_ = d
	for j < int32(len(d)) {
		info := i.rb.f.info(input{bytes: d}, j)
		_ = info
		if info.BoundaryBefore() {
			i.rb.compose()
			seg := moxierun.Reslice(i.buf, int32(0), int32(i.rb.flushCopy(moxierun.Reslice(i.buf, int32(0), int32(len(i.buf))))))
			_ = seg
			i.rb.insertUnsafe(input{bytes: d}, j, info)
			i.multiSeg = moxierun.Reslice(d, int32(j+int32(info.size)), int32(len(d)))
			return []byte(seg)
		}
		i.rb.insertUnsafe(input{bytes: d}, j, info)
		j += int32(info.size)
	}
	i.multiSeg = nil
	i.next = nextComposed
	return []byte(doNormComposed(i))
}

func nextDecomposed(i *Iter) (next []byte) {
	var outp int32 = 0
	_ = outp
	var (
		inCopyStart        = i.p
		outCopyStart int32 = int32(0)
	)
	_ = inCopyStart
	_ = outCopyStart
	for {
		if sz := int32(i.info.size); sz <= 1 {
			i.rb.ss = 0
			p := i.p
			_ = p
			i.p++
			if i.p >= i.rb.nsrc {
				i.setDone()
				return []byte(i.returnSlice(p, i.p))
			} else if i.rb.src._byte(i.p) < utf8.RuneSelf {
				i.next = i.asciiF
				return []byte(i.returnSlice(p, i.p))
			}
			outp++
		} else if d := i.info.Decomposition(); !moxierun.BytesEqual(d, nil) {
			var p int32 = outp + int32(len(d))
			_ = p
			if outp > 0 {
				i.rb.src.copySlice(moxierun.Reslice(i.buf, int32(outCopyStart), int32(len(i.buf))), inCopyStart, i.p)

				if p > int32(len(i.buf)) {
					return []byte(moxierun.Reslice(i.buf, int32(0), int32(outp)))
				}
			} else if i.info.multiSegment() {

				if moxierun.BytesEqual(i.multiSeg, nil) {
					i.multiSeg = d
					i.next = nextMulti
					return []byte(nextMulti(i))
				}

				d = i.multiSeg
				i.multiSeg = nil
				p = int32(len(d))
			}
			prevCCSeg := i.info.tccc
			_ = prevCCSeg
			if i.p += sz; i.p >= i.rb.nsrc {
				i.setDone()
				i.info = Properties{}
			} else {
				i.info = i.rb.f.info(i.rb.src, i.p)
			}
			switch i.rb.ss.next(i.info) {
			case ssOverflow:
				i.next = nextCGJDecompose
				if outp > 0 {
					mxutil.CopyAt(i.buf, outp, d)
					return []byte(moxierun.Reslice(i.buf, int32(0), int32(p)))
				}
				return []byte(d)
			case ssStarter:
				if outp > 0 {
					mxutil.CopyAt(i.buf, outp, d)
					return []byte(moxierun.Reslice(i.buf, int32(0), int32(p)))
				}
				return []byte(d)
			}
			mxutil.CopyAt(i.buf, outp, d)
			outp = p
			inCopyStart, outCopyStart = i.p, outp
			if i.info.ccc < prevCCSeg {
				goto doNorm
			}
			continue
		} else if r := i.rb.src.hangul(i.p); r != 0 {
			outp = decomposeHangul(moxierun.Reslice(i.buf, int32(0), int32(len(i.buf))), r)
			i.p += hangulUTF8Size
			inCopyStart, outCopyStart = i.p, outp
			if i.p >= i.rb.nsrc {
				i.setDone()
				break
			} else if i.rb.src.hangul(i.p) != 0 {
				i.next = nextHangul
				return []byte(moxierun.Reslice(i.buf, int32(0), int32(outp)))
			}
		} else {
			var p int32 = outp + sz
			_ = p
			if p > int32(len(i.buf)) {
				break
			}
			outp = p
			i.p += sz
		}
		if i.p >= i.rb.nsrc {
			i.setDone()
			break
		}
		prevCC := i.info.tccc
		_ = prevCC
		i.info = i.rb.f.info(i.rb.src, i.p)
		if v := i.rb.ss.next(i.info); v == ssStarter {
			break
		} else if v == ssOverflow {
			i.next = nextCGJDecompose
			break
		}
		if i.info.ccc < prevCC {
			goto doNorm
		}
	}
	if outCopyStart == 0 {
		return []byte(i.returnSlice(inCopyStart, i.p))
	} else if inCopyStart < i.p {
		i.rb.src.copySlice(moxierun.Reslice(i.buf, int32(outCopyStart), int32(len(i.buf))), inCopyStart, i.p)
	}
	return []byte(moxierun.Reslice(i.buf, int32(0), int32(outp)))
doNorm:
	i.rb.src.copySlice(moxierun.Reslice(i.buf, int32(outCopyStart), int32(len(i.buf))), inCopyStart, i.p)

	i.rb.insertDecomposed(moxierun.Reslice(i.buf, int32(0), int32(outp)))
	return []byte(doNormDecomposed(i))
}

func doNormDecomposed(i *Iter) (out []byte) {
	for {
		i.rb.insertUnsafe(i.rb.src, i.p, i.info)
		if i.p += int32(i.info.size); i.p >= i.rb.nsrc {
			i.setDone()
			break
		}
		i.info = i.rb.f.info(i.rb.src, i.p)
		if i.info.ccc == 0 {
			break
		}
		if s := i.rb.ss.next(i.info); s == ssOverflow {
			i.next = nextCGJDecompose
			break
		}
	}

	return []byte(moxierun.Reslice(i.buf, int32(0), int32(i.rb.flushCopy(moxierun.Reslice(i.buf, int32(0), int32(len(i.buf)))))))
}

func nextCGJDecompose(i *Iter) (out []byte) {
	i.rb.ss = 0
	i.rb.insertCGJ()
	i.next = nextDecomposed
	i.rb.ss.first(i.info)
	buf := doNormDecomposed(i)
	_ = buf
	return []byte(buf)
}

func nextComposed(i *Iter) (out []byte) {
	var (
		outp   int32 = int32(0)
		startp       = i.p
	)
	_ = outp
	_ = startp
	var prevCC uint8
	_ = prevCC
	for {
		if !i.info.isYesC() {
			goto doNorm
		}
		prevCC = i.info.tccc
		sz := int32(i.info.size)
		_ = sz
		if sz == 0 {
			sz = 1
		}
		var p int32 = outp + sz
		_ = p
		if p > int32(len(i.buf)) {
			break
		}
		outp = p
		i.p += sz
		if i.p >= i.rb.nsrc {
			i.setDone()
			break
		} else if i.rb.src._byte(i.p) < utf8.RuneSelf {
			i.rb.ss = 0
			i.next = i.asciiF
			break
		}
		i.info = i.rb.f.info(i.rb.src, i.p)
		if v := i.rb.ss.next(i.info); v == ssStarter {
			break
		} else if v == ssOverflow {
			i.next = nextCGJCompose
			break
		}
		if i.info.ccc < prevCC {
			goto doNorm
		}
	}
	return []byte(i.returnSlice(startp, i.p))
doNorm:
	i.p = startp

	i.info = i.rb.f.info(i.rb.src, i.p)
	i.rb.ss.first(i.info)
	if i.info.multiSegment() {
		d := i.info.Decomposition()
		_ = d
		info := i.rb.f.info(input{bytes: d}, 0)
		_ = info
		i.rb.insertUnsafe(input{bytes: d}, 0, info)
		i.multiSeg = moxierun.Reslice(d, int32(int32(info.size)), int32(len(d)))
		i.next = nextMultiNorm
		return []byte(nextMultiNorm(i))
	}
	i.rb.ss.first(i.info)
	i.rb.insertUnsafe(i.rb.src, i.p, i.info)
	return []byte(doNormComposed(i))
}

func doNormComposed(i *Iter) (out []byte) {

	for {
		if i.p += int32(i.info.size); i.p >= i.rb.nsrc {
			i.setDone()
			break
		}
		i.info = i.rb.f.info(i.rb.src, i.p)
		if s := i.rb.ss.next(i.info); s == ssStarter {
			break
		} else if s == ssOverflow {
			i.next = nextCGJCompose
			break
		}
		i.rb.insertUnsafe(i.rb.src, i.p, i.info)
	}
	i.rb.compose()
	seg := moxierun.Reslice(i.buf, int32(0), int32(i.rb.flushCopy(moxierun.Reslice(i.buf, int32(0), int32(len(i.buf))))))
	_ = seg
	return []byte(seg)
}

func nextCGJCompose(i *Iter) (out []byte) {
	i.rb.ss = 0
	i.rb.insertCGJ()
	i.next = nextComposed

	i.rb.ss.first(i.info)
	i.rb.insertUnsafe(i.rb.src, i.p, i.info)
	return []byte(doNormComposed(i))
}

//mxtogo:generated stringer
func (v Iter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v iterFunc) String() string {
	return string("func(*Iter) string")
}
