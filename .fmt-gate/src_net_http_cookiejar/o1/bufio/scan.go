package bufio

import (
	"moxieout/internal/bytealg"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

type Scanner struct {
	r            io.Reader
	split        SplitFunc
	maxTokenSize int32
	token        []byte
	buf          []byte
	start        int32
	end          int32
	err          error
	empties      int32
	scanCalled   bool
	done         bool
}

type SplitFunc func(data []byte, start int32, end int32, atEOF bool) (advance int32, token []byte, err error)

var ErrTooLong error

var ErrNegativeAdvance error

var ErrAdvanceTooFar error

var ErrBadReadCount error

var MaxScanTokenSize int32 = 64 * 1024

var startBufSize int32 = 4096

func NewScanner(r io.Reader) (sc *Scanner) {
	return &Scanner{r: r, split: ScanLines, maxTokenSize: MaxScanTokenSize}
}

func (s *Scanner) Err() (err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).Err called on nil"))
	}
	if s.err == io.EOF {
		return nil
	}
	return s.err
}

func (s *Scanner) Bytes() (data []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).Bytes called on nil"))
	}
	return []byte(s.token)
}

func (s *Scanner) Text() (str []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).Text called on nil"))
	}
	return []byte(s.token)
}

var ErrFinalToken error

func (s *Scanner) Scan() (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).Scan called on nil"))
	}
	if s.done {
		return false
	}
	s.scanCalled = true

	var advance int32
	_ = advance
	var token []byte
	_ = token
	var err error
	_ = err
	var newSize int32
	_ = newSize
	var newBuf []byte
	_ = newBuf
	var n int32
	_ = n
	for {

		if s.end > s.start || s.err != nil {
			advance, token, err = s.split(s.buf, s.start, s.end, s.err != nil)
			if err != nil {
				if err == ErrFinalToken {
					s.token = token
					s.done = true

					return !moxierun.BytesEqual(token, nil)
				}
				s.setErr(err)
				return false
			}
			if !s.advance(advance) {
				return false
			}
			s.token = token
			if !moxierun.BytesEqual(token, nil) {
				if s.err == nil || advance > 0 {
					s.empties = 0
				} else {

					s.empties++
					if s.empties > maxConsecutiveEmptyReads {
						moxierun.Fatal(moxierun.Lit("bufio.Scan: too many empty tokens without progressing"))
					}
				}
				return true
			}
		}

		if s.err != nil {

			s.start = 0
			s.end = 0
			return false
		}

		if s.start > 0 && (s.end == int32(len(s.buf)) || s.start > int32(len(s.buf))/2) {
			copy(s.buf, moxierun.Reslice(s.buf, int32(s.start), int32(s.end)))
			s.end -= s.start
			s.start = 0
		}

		if s.end == int32(len(s.buf)) {

			var maxInt int32 = 2147483647
			_ = maxInt
			if int32(len(s.buf)) >= s.maxTokenSize || int32(len(s.buf)) > maxInt/2 {
				s.setErr(ErrTooLong)
				return false
			}
			newSize = int32(len(s.buf)) * 2
			if newSize == 0 {
				newSize = startBufSize
			}
			newSize = min(newSize, s.maxTokenSize)
			newBuf = make([]byte, newSize)
			copy(newBuf, moxierun.Reslice(s.buf, int32(s.start), int32(s.end)))
			s.buf = newBuf
			s.end -= s.start
			s.start = 0
		}

		for loop := int32(0); ; {
			n, err = io.ReadIntoN(s.r, s.buf, s.end)
			if n < 0 || int32(len(s.buf))-s.end < n {
				s.setErr(ErrBadReadCount)
				break
			}
			s.end += n
			if err != nil {
				s.setErr(err)
				break
			}
			if n > 0 {
				s.empties = 0
				break
			}
			loop++
			if loop > maxConsecutiveEmptyReads {
				s.setErr(io.ErrNoProgress)
				break
			}
		}
	}
	panic("moxie: unreachable")
}

func (s *Scanner) advance(n int32) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).advance called on nil"))
	}
	if n < 0 {
		s.setErr(ErrNegativeAdvance)
		return false
	}
	if n > s.end-s.start {
		s.setErr(ErrAdvanceTooFar)
		return false
	}
	s.start += n
	return true
}

func (s *Scanner) setErr(err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).setErr called on nil"))
	}
	if s.err == nil || s.err == io.EOF {
		s.err = err
	}
}

func (s *Scanner) Buffer(buf []byte, maxSize int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).Buffer called on nil"))
	}
	if s.scanCalled {
		moxierun.Fatal(moxierun.Lit("Buffer called after Scan"))
	}
	s.buf = moxierun.Reslice(buf, int32(0), int32(int32(cap(buf))))
	s.maxTokenSize = maxSize
}

func (s *Scanner) Split(split SplitFunc) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bufio.(*Scanner).Split called on nil"))
	}
	if s.scanCalled {
		moxierun.Fatal(moxierun.Lit("Split called after Scan"))
	}
	s.split = split
}

func ScanBytes(data []byte, start int32, end int32, atEOF bool) (advance int32, token []byte, err error) {
	if atEOF && end == start {
		return 0, nil, nil
	}
	return 1, []byte(moxierun.Reslice(data, int32(start), int32(start+1))), nil
}

func errorRune() (b []byte) { return []byte([]byte(string(utf8.RuneError))) }

func ScanRunes(data []byte, start int32, end int32, atEOF bool) (advance int32, token []byte, err error) {
	if atEOF && end == start {
		return 0, nil, nil
	}

	if data[start] < utf8.RuneSelf {
		return 1, []byte(moxierun.Reslice(data, int32(start), int32(start+1))), nil
	}

	_, width := utf8.DecodeRuneAt(data, start, end)
	_ = width
	if width > 1 {

		return width, []byte(moxierun.Reslice(data, int32(start), int32(start+width))), nil
	}

	if !atEOF && !utf8.FullRuneAt(data, start, end) {

		return 0, nil, nil
	}

	return 1, []byte(errorRune()), nil
}

func dropCR(data []byte, start int32, end int32) (out []byte) {
	if end > start && data[end-1] == '\r' {
		return []byte(moxierun.Reslice(data, int32(start), int32(end-1)))
	}
	return []byte(moxierun.Reslice(data, int32(start), int32(end)))
}

func ScanLines(data []byte, start int32, end int32, atEOF bool) (advance int32, token []byte, err error) {
	if atEOF && end == start {
		return 0, nil, nil
	}
	if i := bytealg.IndexByteFromTo(data, start, end, '\n'); i >= 0 {

		return i + 1 - start, []byte(dropCR(data, start, i)), nil
	}

	if atEOF {
		return end - start, []byte(dropCR(data, start, end)), nil
	}

	return 0, nil, nil
}

func isSpace(r rune) (space bool) {
	if r <= '\u00FF' {

		switch r {
		case ' ', '\t', '\n', '\v', '\f', '\r':
			return true
		case '\u0085', '\u00A0':
			return true
		}
		return false
	}

	if '\u2000' <= r && r <= '\u200a' {
		return true
	}
	switch r {
	case '\u1680', '\u2028', '\u2029', '\u202f', '\u205f', '\u3000':
		return true
	}
	return false
}

func ScanWords(data []byte, start int32, end int32, atEOF bool) (advance int32, token []byte, err error) {

	first := start
	_ = first
	for width := int32(0); first < end; first += width {
		var r rune
		_ = r
		r, width = utf8.DecodeRuneAt(data, first, end)
		if !isSpace(r) {
			break
		}
	}

	for width, i := int32(0), first; i < end; i += width {
		var r rune
		_ = r
		r, width = utf8.DecodeRuneAt(data, i, end)
		if isSpace(r) {
			return i + width - start, []byte(moxierun.Reslice(data, int32(first), int32(i))), nil
		}
	}

	if atEOF && end > first {
		return end - start, []byte(moxierun.Reslice(data, int32(first), int32(end))), nil
	}

	return first - start, nil, nil
}

//mxtogo:generated stringer
func (v Scanner) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SplitFunc) String() string {
	return string("func(data string, start int32, end int32, atEOF bool) (advance int32, token string, err error)")
}
