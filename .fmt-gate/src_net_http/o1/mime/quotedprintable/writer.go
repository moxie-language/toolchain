package quotedprintable

import (
	"moxieout/io"
	"moxieout/moxierun"
)

var lineMaxLen int32 = 76

type Writer struct {
	Binary bool
	w      io.Writer
	i      int32
	line   []byte
	cr     bool
}

func NewWriter(w io.Writer) (rwriter *Writer) {
	return &Writer{w: w, line: make([]byte, 78)}
}

func (w *Writer) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).Write called on nil"))
	}
	for __moxie_i, b := range p {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		switch {

		case b >= '!' && b <= '~' && b != '=':
			continue
		case isWhitespace(b) || !w.Binary && (b == '\n' || b == '\r'):
			continue
		}
		if i > n {
			if werr := w.write(moxierun.Reslice(p, int32(n), int32(i))); werr != nil {
				return n, werr
			}
			n = i
		}
		if werr := w.encode(b); werr != nil {
			return n, werr
		}
		n++
	}
	if n == int32(len(p)) {
		return n, nil
	}
	if werr := w.write(moxierun.Reslice(p, int32(n), int32(len(p)))); werr != nil {
		return n, werr
	}
	return int32(len(p)), nil
}

func (w *Writer) Close() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).Close called on nil"))
	}
	if err := w.checkLastByte(); err != nil {
		return err
	}
	return w.flush()
}

func (w *Writer) write(p []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).write called on nil"))
	}
	for _, b := range p {
		_ = b
		if b == '\n' || b == '\r' {

			if w.cr && b == '\n' {
				w.cr = false
				continue
			}
			if b == '\r' {
				w.cr = true
			}
			if err := w.checkLastByte(); err != nil {
				return err
			}
			if err := w.insertCRLF(); err != nil {
				return err
			}
			continue
		}
		if w.i == lineMaxLen-1 {
			if err := w.insertSoftLineBreak(); err != nil {
				return err
			}
		}
		w.line[w.i] = b
		w.i++
		w.cr = false
	}
	return nil
}

func (w *Writer) encode(b byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).encode called on nil"))
	}
	if lineMaxLen-1-w.i < 3 {
		if err := w.insertSoftLineBreak(); err != nil {
			return err
		}
	}
	w.line[w.i] = '='
	w.line[w.i+1] = upperhex[b>>4]
	w.line[w.i+2] = upperhex[b&0x0f]
	w.i += 3
	return nil
}

var upperhex = moxierun.Lit("0123456789ABCDEF")

func (w *Writer) checkLastByte() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).checkLastByte called on nil"))
	}
	if w.i == 0 {
		return nil
	}
	b := w.line[w.i-1]
	_ = b
	if isWhitespace(b) {
		w.i--
		if err := w.encode(b); err != nil {
			return err
		}
	}
	return nil
}

func (w *Writer) insertSoftLineBreak() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).insertSoftLineBreak called on nil"))
	}
	w.line[w.i] = '='
	w.i++
	return w.insertCRLF()
}

func (w *Writer) insertCRLF() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).insertCRLF called on nil"))
	}
	w.line[w.i] = '\r'
	w.line[w.i+1] = '\n'
	w.i += 2
	return w.flush()
}

func (w *Writer) flush() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: quotedprintable.(*Writer).flush called on nil"))
	}
	if _, err := w.w.Write(moxierun.Reslice(w.line, int32(0), int32(w.i))); err != nil {
		return err
	}
	w.i = 0
	return nil
}

func isWhitespace(b byte) (rok bool) { return b == ' ' || b == '\t' }

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
