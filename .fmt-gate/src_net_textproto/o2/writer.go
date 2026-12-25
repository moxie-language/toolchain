package textproto

import (
	"moxieout/bufio"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

type Writer struct {
	W   *bufio.Writer
	dot *dotWriter
}

func NewWriter(w *bufio.Writer) (rwriter *Writer) { return &Writer{W: w} }

var crnl = moxierun.Lit("\r\n")

var dotcrnl = moxierun.Lit(".\r\n")

func (w *Writer) PrintfLine(format []byte, args ...fmt.Stringer) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Writer).PrintfLine called on nil"))
	}
	w.closeDot()
	fmt.Fprintf(w.W, format, moxierun.AnySlice(args)...)
	w.W.Write(crnl)
	return w.W.Flush()
}

func (w *Writer) DotWriter() (rwriteCloser io.WriteCloser) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Writer).DotWriter called on nil"))
	}
	w.closeDot()
	w.dot = &dotWriter{w: w}
	return w.dot
}

func (w *Writer) closeDot() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Writer).closeDot called on nil"))
	}
	if w.dot != nil {
		w.dot.Close()
	}
}

type dotWriter struct {
	w     *Writer
	state int32
}

const (
	wstateBegin     = 0
	wstateBeginLine = 1
	wstateCR        = 2
	wstateData      = 3
)

func (d *dotWriter) Write(b []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*dotWriter).Write called on nil"))
	}
	bw := d.w.W
	_ = bw

	var c byte
	_ = c
	for n < int32(len(b)) {
		c = b[n]
		switch d.state {
		case wstateBegin, wstateBeginLine:
			d.state = wstateData
			if c == '.' {

				bw.WriteByte('.')
			}
			if c == '\r' {
				d.state = wstateCR
			}
			if c == '\n' {
				bw.WriteByte('\r')
				d.state = wstateBeginLine
			}
		case wstateData:
			if c == '\r' {
				d.state = wstateCR
			}
			if c == '\n' {
				bw.WriteByte('\r')
				d.state = wstateBeginLine
			}
		case wstateCR:
			d.state = wstateData
			if c == '\n' {
				d.state = wstateBeginLine
			}
		}
		if err = bw.WriteByte(c); err != nil {
			break
		}
		n++
	}
	return n, err
}

func (d *dotWriter) Close() (rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*dotWriter).Close called on nil"))
	}
	if d.w.dot == d {
		d.w.dot = nil
	}
	bw := d.w.W
	_ = bw
	switch d.state {
	default:
		bw.WriteByte('\r')
		bw.WriteByte('\n')
		bw.Write(dotcrnl)
	case wstateCR:
		bw.WriteByte('\n')
		bw.Write(dotcrnl)
	case wstateBeginLine:
		bw.Write(dotcrnl)
	}
	return bw.Flush()
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dotWriter) String() string {
	return string(moxierun.Render(v))
}
