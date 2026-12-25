package tabwriter

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

type cell struct {
	size  int32
	width int32
	htab  bool
}

type Writer struct {
	output   io.Writer
	minwidth int32
	tabwidth int32
	padding  int32
	padbytes []byte
	flags    uint32
	buf      []byte
	pos      int32
	cell     cell
	endChar  byte
	lines    [][]cell
	widths   []int32
	panicErr error
}

func (b *Writer) addLine(flushed bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).addLine called on nil"))
	}

	if n := int32(int32(len(b.lines)) + 1); n <= int32(cap(b.lines)) {
		b.lines = moxierun.Resize(b.lines, n)
		b.lines[n-1] = moxierun.Resize(b.lines[n-1], 0)
	} else {
		b.lines = moxierun.Push(b.lines, nil)
	}
	if !flushed {

		if n := int32(int32(len(b.lines))); n >= 2 {
			if prev := int32(int32(len(b.lines[n-2]))); prev > int32(cap(b.lines[n-1])) {
				b.lines[n-1] = make([]cell, 0, prev)
			}
		}
	}
}

func (b *Writer) reset() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).reset called on nil"))
	}
	b.buf = moxierun.Resize(b.buf, 0)
	b.pos = 0
	b.cell = cell{}
	b.endChar = 0
	b.lines = moxierun.Reslice(b.lines, int32(0), int32(0))
	b.widths = moxierun.Reslice(b.widths, int32(0), int32(0))
	b.addLine(true)
}

const (
	FilterHTML uint32 = 1 << 0

	StripEscape = uint32(1 << 1)

	AlignRight = uint32(1 << 2)

	DiscardEmptyColumns = uint32(1 << 3)

	TabIndent = uint32(1 << 4)

	Debug = uint32(1 << 5)
)

func (b *Writer) Init(output io.Writer, minwidth int32, tabwidth int32, padding int32, padchar byte, flags uint32) (out *Writer) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).Init called on nil"))
	}
	if minwidth < 0 || tabwidth < 0 || padding < 0 {
		moxierun.Fatal(moxierun.Lit("negative minwidth, tabwidth, or padding"))
	}
	b.output = output
	b.minwidth = minwidth
	b.tabwidth = tabwidth
	b.padding = padding
	b.padbytes = make([]byte, 8)
	for __moxie_i := range b.padbytes {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		b.padbytes[i] = padchar
	}
	if padchar == '\t' {

		flags &^= AlignRight
	}
	b.flags = flags
	b.reset()
	return b
}

func (b *Writer) dump() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).dump called on nil"))
	}
	var pos int32 = 0
	_ = pos
	for __moxie_i, line := range b.lines {
		_ = __moxie_i
		_ = line
		var i int32 = int32(__moxie_i)
		_ = i
		moxierun.Print(moxierun.Lit("("), i, moxierun.Lit(") "))
		for _, c := range line {
			_ = c
			moxierun.Print(moxierun.Lit("["), moxierun.Reslice(b.buf, int32(pos), int32(pos+c.size)), moxierun.Lit("]"))
			pos += c.size
		}
		moxierun.Print(moxierun.Lit("\n"))
	}
	moxierun.Print(moxierun.Lit("\n"))
}

func (b *Writer) write0(buf []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).write0 called on nil"))
	}
	n, err := b.output.Write(buf)
	_ = n
	_ = err
	if n != int32(len(buf)) && err == nil {
		err = io.ErrShortWrite
	}
	if err != nil {
		b.panicErr = err
		moxierun.Fatal(err.Error())
	}
}

func (b *Writer) writeN(src []byte, n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).writeN called on nil"))
	}
	for n > int32(len(src)) {
		b.write0(src)
		n -= int32(len(src))
	}
	b.write0(moxierun.Reslice(src, int32(0), int32(n)))
}

func _newline() (out []byte) { return []byte([]byte{'\n'}) }

func _tabs() (out []byte) { return moxierun.Lit("\t\t\t\t\t\t\t\t") }

func (b *Writer) writePadding(textw int32, cellw int32, useTabs bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).writePadding called on nil"))
	}
	if b.padbytes[0] == '\t' || useTabs {

		if b.tabwidth == 0 {
			return
		}

		cellw = (cellw + b.tabwidth - 1) / b.tabwidth * b.tabwidth
		n := cellw - textw
		_ = n
		if n < 0 {
			moxierun.Fatal(moxierun.Lit("internal error"))
		}
		b.writeN(_tabs(), (n+b.tabwidth-1)/b.tabwidth)
		return
	}

	b.writeN(moxierun.Reslice(b.padbytes, int32(0), int32(len(b.padbytes))), cellw-textw)
}

var vbar = moxierun.Lit("|")

func (b *Writer) writeLines(pos0 int32, line0 int32, line1 int32) (pos int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).writeLines called on nil"))
	}
	pos = pos0
	for i := line0; i < line1; i++ {
		line := b.lines[i]
		_ = line

		useTabs := b.flags&TabIndent != 0
		_ = useTabs
		for __moxie_i, c := range line {
			_ = __moxie_i
			_ = c
			var j int32 = int32(__moxie_i)
			_ = j
			if j > 0 && b.flags&Debug != 0 {

				b.write0(vbar)
			}
			if c.size == 0 {

				if j < int32(len(b.widths)) {
					b.writePadding(c.width, b.widths[j], useTabs)
				}
			} else {

				useTabs = false
				if b.flags&AlignRight == 0 {

					b.write0(moxierun.Reslice(b.buf, int32(pos), int32(pos+c.size)))
					pos += c.size
					if j < int32(len(b.widths)) {
						b.writePadding(c.width, b.widths[j], false)
					}
				} else {

					if j < int32(len(b.widths)) {
						b.writePadding(c.width, b.widths[j], false)
					}
					b.write0(moxierun.Reslice(b.buf, int32(pos), int32(pos+c.size)))
					pos += c.size
				}
			}
		}
		if i+1 == int32(len(b.lines)) {

			b.write0(moxierun.Reslice(b.buf, int32(pos), int32(pos+b.cell.size)))
			pos += b.cell.size
		} else {

			b.write0(_newline())
		}
	}
	return
}

func (b *Writer) format(pos0 int32, line0 int32, line1 int32) (pos int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).format called on nil"))
	}
	pos = pos0
	var column int32 = int32(len(b.widths))
	_ = column

	var line []cell
	_ = line
	var c cell
	_ = c
	var width int32
	_ = width
	var discardable bool
	_ = discardable
	for this := line0; this < line1; this++ {
		line = b.lines[this]
		if column >= int32(len(line))-1 {
			continue
		}

		pos = b.writeLines(pos, line0, this)
		line0 = this

		width = b.minwidth
		discardable = true
		for ; this < line1; this++ {
			line = b.lines[this]
			if column >= int32(len(line))-1 {
				break
			}

			c = line[column]

			if w := c.width + b.padding; w > width {
				width = w
			}

			if c.width > 0 || c.htab {
				discardable = false
			}
		}

		if discardable && b.flags&DiscardEmptyColumns != 0 {
			width = 0
		}

		b.widths = moxierun.Push(b.widths, width)
		pos = b.format(pos, line0, this)
		b.widths = moxierun.Reslice(b.widths, int32(0), int32(int32(len(b.widths))-1))
		line0 = this
	}

	return b.writeLines(pos, line0, line1)
}

func (b *Writer) append(text []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).append called on nil"))
	}
	b.buf = moxierun.Push(b.buf, text...)
	b.cell.size += int32(len(text))
}

func (b *Writer) updateWidth() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).updateWidth called on nil"))
	}
	b.cell.width += utf8.RuneCount(moxierun.Reslice(b.buf, int32(b.pos), int32(len(b.buf))))
	b.pos = int32(len(b.buf))
}

var Escape byte = '\xff'

func (b *Writer) startEscape(ch byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).startEscape called on nil"))
	}
	switch ch {
	case Escape:
		b.endChar = Escape
	case byte('<'):
		b.endChar = byte('>')
	case byte('&'):
		b.endChar = byte(';')
	}
}

func (b *Writer) endEscape() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).endEscape called on nil"))
	}
	switch b.endChar {
	case Escape:
		b.updateWidth()
		if b.flags&StripEscape == 0 {
			b.cell.width -= 2
		}
	case '>':
	case ';':
		b.cell.width++
	}
	b.pos = int32(len(b.buf))
	b.endChar = 0
}

func (b *Writer) terminateCell(htab bool) (n int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).terminateCell called on nil"))
	}
	b.cell.htab = htab
	line := &b.lines[int32(len(b.lines))-1]
	_ = line
	*line = moxierun.Push(*line, b.cell)
	b.cell = cell{}
	return int32(len(*line))
}

func (b *Writer) Flush() (err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).Flush called on nil"))
	}
	return b.flush()
}

func (b *Writer) flush() (err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).flush called on nil"))
	}
	b.flushNoDefers()
	return nil
}

func (b *Writer) flushNoDefers() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).flushNoDefers called on nil"))
	}

	if b.cell.size > 0 {
		if b.endChar != 0 {

			b.endEscape()
		}
		b.terminateCell(false)
	}

	b.format(0, 0, int32(len(b.lines)))
	b.reset()
}

var hbar = moxierun.Lit("---\n")

func (b *Writer) Write(buf []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tabwriter.(*Writer).Write called on nil"))
	}

	n = 0
	for __moxie_i, ch := range buf {
		_ = __moxie_i
		_ = ch
		var i int32 = int32(__moxie_i)
		_ = i
		if b.endChar == 0 {

			switch ch {
			case '\t', '\v', '\n', '\f':

				b.append(moxierun.Reslice(buf, int32(n), int32(i)))
				b.updateWidth()
				n = i + 1
				ncells := b.terminateCell(ch == '\t')
				if ch == '\n' || ch == '\f' {

					b.addLine(ch == '\f')
					if ch == '\f' || ncells == 1 {

						b.flushNoDefers()
						if ch == '\f' && b.flags&Debug != 0 {

							b.write0(hbar)
						}
					}
				}
			case Escape:

				b.append(moxierun.Reslice(buf, int32(n), int32(i)))
				b.updateWidth()
				n = i
				if b.flags&StripEscape != 0 {
					n++
				}
				b.startEscape(Escape)
			case '<', '&':

				if b.flags&FilterHTML != 0 {

					b.append(moxierun.Reslice(buf, int32(n), int32(i)))
					b.updateWidth()
					n = i
					b.startEscape(ch)
				}
			}
		} else {

			if ch == b.endChar {
				var j int32 = i + 1
				_ = j
				if ch == Escape && b.flags&StripEscape != 0 {
					j = i
				}
				b.append(moxierun.Reslice(buf, int32(n), int32(j)))
				n = i + 1
				b.endEscape()
			}
		}
	}

	b.append(moxierun.Reslice(buf, int32(n), int32(len(buf))))
	n = int32(len(buf))
	return n, err
}

func NewWriter(output io.Writer, minwidth int32, tabwidth int32, padding int32, padchar byte, flags uint32) (w *Writer) {
	return func() *Writer {
		__moxie_recv := (&Writer{})
		_ = __moxie_recv
		return __moxie_recv.Init(output, minwidth, tabwidth, padding, padchar, flags)
	}()
}

//mxtogo:generated stringer
func (v cell) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
