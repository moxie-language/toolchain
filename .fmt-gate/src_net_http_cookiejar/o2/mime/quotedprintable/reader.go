package quotedprintable

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

type Reader struct {
	br   *bufio.Reader
	rerr error
	line []byte
}

func NewReader(r io.Reader) (rreader *Reader) {
	return &Reader{br: bufio.NewReader(r)}
}

func fromHex(b byte) (rn byte, rerr2 error) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', nil
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, nil

	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, nil
	}
	return 0, fmt.Errorf(moxierun.Lit("quotedprintable: invalid hex byte 0x%02x"), b)
}

func readHexByte(v []byte) (b byte, err error) {
	if int32(len(v)) < 2 {
		return 0, io.ErrUnexpectedEOF
	}
	var hb, lb byte
	_ = hb
	_ = lb
	if hb, err = fromHex(v[0]); err != nil {
		return 0, err
	}
	if lb, err = fromHex(v[1]); err != nil {
		return 0, err
	}
	return hb<<4 | lb, nil
}

func isQPDiscardWhitespace(r rune) (rok bool) {
	switch r {
	case '\n', '\r', ' ', '\t':
		return true
	}
	return false
}

func _crlf() (rb []byte) { return moxierun.Lit("\r\n") }

func _lf() (rb []byte) { return moxierun.Lit("\n") }

func _softSuffix() (rb []byte) { return moxierun.Lit("=") }

var lwspChar = moxierun.Lit(" \t")

func (r *Reader) Read(p []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Reader).Read called on nil"))
	}

	var hasLF bool
	_ = hasLF
	var hasCR bool
	_ = hasCR
	var wholeLine []byte
	_ = wholeLine
	var rightStripped []byte
	_ = rightStripped
	var b byte
	_ = b
	for int32(len(p)) > 0 {
		if int32(len(r.line)) == 0 {
			if r.rerr != nil {
				return n, r.rerr
			}
			r.line, r.rerr = r.br.ReadSlice('\n')

			hasLF = bytes.HasSuffix(r.line, _lf())
			hasCR = bytes.HasSuffix(r.line, _crlf())
			wholeLine = r.line
			r.line = bytes.TrimRightFunc(wholeLine, isQPDiscardWhitespace)
			if bytes.HasSuffix(r.line, _softSuffix()) {
				rightStripped = bytes.TrimLeft(moxierun.Reslice(wholeLine, int32(int32(len(r.line))), int32(len(wholeLine))), lwspChar)
				r.line = moxierun.Resize(r.line, int32(len(r.line))-1)
				if !bytes.HasPrefix(rightStripped, _lf()) && !bytes.HasPrefix(rightStripped, _crlf()) && !(int32(len(rightStripped)) == 0 && int32(len(r.line)) > 0 && r.rerr == io.EOF) {
					r.rerr = fmt.Errorf(moxierun.Lit("quotedprintable: invalid bytes after =: %q"), rightStripped)
				}
			} else if hasLF {
				if hasCR {
					r.line = moxierun.Push(r.line, '\r', '\n')
				} else {
					r.line = moxierun.Push(r.line, '\n')
				}
			}
			continue
		}
		b = r.line[0]
		switch {
		case b == '=':
			b, err = readHexByte(moxierun.Reslice(r.line, int32(1), int32(len(r.line))))
			if err != nil {
				if int32(len(r.line)) >= 2 && r.line[1] != '\r' && r.line[1] != '\n' {

					b = '='
					break
				}
				return n, err
			}
			r.line = moxierun.Reslice(r.line, int32(2), int32(len(r.line)))
		case b == '\t' || b == '\r' || b == '\n':
			break
		case b >= 0x80:

			break
		case b < ' ' || b > '~':
			return n, fmt.Errorf(moxierun.Lit("quotedprintable: invalid unescaped byte 0x%02x in body"), b)
		}
		p[0] = b
		p = moxierun.Reslice(p, int32(1), int32(len(p)))
		r.line = moxierun.Reslice(r.line, int32(1), int32(len(r.line)))
		n++
	}
	return n, nil
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
