package syntax

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

type srcDone struct {
}

func (*srcDone) Error() (s string) { return string(moxierun.Lit("EOF")) }

func (*srcDone) String() (s string) { return string(moxierun.Lit("EOF")) }

type Source struct {
	in     io.Reader
	owner  *Parser
	arena  *runtime.Arena
	buf    []byte
	ioerr  error
	noFill bool
	b      int32
	r      int32
	e      int32
	line   uint32
	col    uint32
	ch     rune
	chw    int32
}

var sentinel uint8 = 0x80

func (s *Source) release() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).release called on nil"))
	}
	s.buf = nil
	s.in = nil
	s.owner = nil
	s.ioerr = nil
}

func (s *Source) init(in io.Reader, owner *Parser) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).init called on nil"))
	}
	s.in = in
	s.owner = owner
	if moxierun.BytesEqual(s.buf, nil) {
		s.buf = make([]byte, nextSize(0))
	}
	s.buf[0] = sentinel
	s.ioerr = nil
	s.noFill = false
	s.b, s.r, s.e = -1, 0, 0
	s.line, s.col = 0, 0
	s.ch = ' '
	s.chw = 0
}

func (s *Source) initBytes(src []byte, owner *Parser) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).initBytes called on nil"))
	}
	s.in = nil
	s.owner = owner
	s.noFill = true
	s.buf = make([]byte, int32(len(src))+1)
	copy(s.buf, src)
	s.buf[int32(len(src))] = sentinel
	s.ioerr = nil
	s.b, s.r, s.e = -1, 0, int32(int32(len(src)))
	s.line, s.col = 0, 0
	s.ch = ' '
	s.chw = 0
}

var Linebase uint32 = 1

var Colbase uint32 = 1

func (s *Source) pos() (line uint32, col uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).pos called on nil"))
	}
	return Linebase + s.line, Colbase + s.col
}

func (s *Source) Debugpos() (line uint32, col uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).Debugpos called on nil"))
	}
	return Linebase + s.line, Colbase + s.col
}

func (s *Source) error(msg []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).error called on nil"))
	}
	line, col := s.pos()
	_ = line
	_ = col
	s.owner.scanError(line, col, []byte(msg))
}

func (s *Source) start() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).start called on nil"))
	}
	s.b = s.r - s.chw
}

func (s *Source) stop() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).stop called on nil"))
	}
	s.b = -1
}

func (s *Source) segment() (buf []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).segment called on nil"))
	}
	return []byte(moxierun.Reslice(s.buf, int32(s.b), int32(s.r-s.chw)))
}

func (s *Source) segmentCopy() (buf []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).segmentCopy called on nil"))
	}
	b := moxierun.Reslice(s.buf, int32(s.b), int32(s.r-s.chw))
	_ = b
	if s.arena != nil {
		ptr := runtime.ArenaAlloc(s.arena, uintptr(int32(len(b))))
		_ = ptr
		ac := unsafe.Slice((*byte)(ptr), int32(len(b)))
		_ = ac
		copy(ac, b)
		return []byte(ac)
	}
	c := make([]byte, int32(len(b)))
	_ = c
	copy(c, b)
	return []byte(c)
}

func clamp(n int32) (m int32) {
	if n > mxutil.UTFMax {
		return mxutil.UTFMax
	}
	return n
}

func (s *Source) rewind() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).rewind called on nil"))
	}
	if s.b < 0 {
		moxierun.Fatal(moxierun.Lit("no active segment"))
	}
	s.col -= uint32(s.r - s.b)
	s.r = s.b
	s.nextch()
}

func (s *Source) nextch() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).nextch called on nil"))
	}
redo:
	s.col += uint32(s.chw)
	if s.ch == '\n' {
		s.line++
		s.col = 0
	}
	if s.ch = rune(s.buf[s.r]); s.ch < rune(sentinel) {
		s.r++
		s.chw = 1
		if s.ch == 0 {
			s.error(moxierun.Lit("invalid NUL character"))
			goto redo
		}
		return
	}

	for s.e-s.r < mxutil.UTFMax && !mxutil.FullRune(moxierun.Reslice(s.buf, int32(s.r), int32(s.r+clamp(s.e-s.r)))) && s.ioerr == nil {
		s.fill()
	}
	if s.r == s.e {
		if (s.ioerr == nil || !moxierun.BytesEqual([]byte(s.ioerr.Error()), []byte(io.EOF.Error()))) && !s.noFill {
			s.error(moxierun.Concat(moxierun.Lit("I/O error: "), []byte(s.ioerr.Error())))
			s.ioerr = nil
		}
		s.ch = -1
		s.chw = 0
		return
	}
	var w int32
	_ = w
	s.ch, w = mxutil.DecodeRune(moxierun.Reslice(s.buf, int32(s.r), int32(s.r+clamp(s.e-s.r))))
	s.chw = int32(w)
	s.r += s.chw
	if s.ch == mxutil.RuneError && s.chw == 1 {
		s.error(moxierun.Lit("invalid UTF-8 encoding"))
		goto redo
	}
	var BOM int32 = 0xfeff
	_ = BOM
	if s.ch == BOM {
		if s.line > 0 || s.col > 0 {
			s.error(moxierun.Lit("invalid BOM in the middle of the file"))
		}
		goto redo
	}
}

func (s *Source) fill() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Source).fill called on nil"))
	}
	if s.noFill {
		s.ioerr = &srcDone{}
		return
	}
	b := s.r
	_ = b
	if s.b >= 0 {
		b = s.b
		s.b = 0
	}
	content := moxierun.Reslice(s.buf, int32(b), int32(s.e))
	_ = content
	if int32(len(content))*2 > int32(len(s.buf)) {
		s.buf = make([]byte, nextSize(int32(int32(len(s.buf)))))
		copy(s.buf, content)
	} else if b > 0 {
		copy(s.buf, content)
	}
	s.r -= b
	s.e -= b
	var n int32
	_ = n
	var nn int32
	_ = nn
	for i := int32(0); i < 10; i++ {
		nn, s.ioerr = io.ReadIntoN(s.in, moxierun.Resize(s.buf, int32(len(s.buf))-1), s.e)
		n = int32(nn)
		if n < 0 {
			moxierun.Fatal(moxierun.Lit("negative read"))
		}
		if n > 0 || s.ioerr != nil {
			s.e += n
			s.buf[s.e] = sentinel
			return
		}
	}
	s.buf[s.e] = sentinel
	s.ioerr = io.ErrNoProgress
}

func nextSize(size int32) (n int32) {
	var lo int32 = 4 << 10
	_ = lo
	var hi int32 = 1 << 20
	_ = hi
	if size < lo {
		return lo
	}
	if size <= hi {
		return size << 1
	}
	return size + hi
}

//mxtogo:generated stringer
func (v Source) String() string {
	return string(moxierun.Render(v))
}
