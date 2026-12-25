package lzw

import (
	"moxieout/bufio"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

type writer interface {
	io.ByteWriter
	Flush() error
}

var maxCode uint32 = 1<<12 - 1

var invalidCode uint32 = 0xffffffff

var tableSize int32 = 4 * 1 << 12

var tableMask uint32 = 0x3fff

var invalidEntry uint32 = 0

type Writer struct {
	w         writer
	litWidth  uint32
	order     Order
	write     func(*Writer, uint32) error
	nBits     uint32
	width     uint32
	bits      uint32
	hi        uint32
	overflow  uint32
	savedCode uint32
	err       error
	table     []uint32
}

func (w *Writer) writeLSB(c uint32) (werr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Writer).writeLSB called on nil"))
	}
	w.bits |= c << w.nBits
	w.nBits += w.width
	for w.nBits >= 8 {
		if err := w.w.WriteByte(uint8(w.bits)); err != nil {
			return err
		}
		w.bits >>= 8
		w.nBits -= 8
	}
	return nil
}

func (w *Writer) writeMSB(c uint32) (werr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Writer).writeMSB called on nil"))
	}
	w.bits |= c << (32 - w.width - w.nBits)
	w.nBits += w.width
	for w.nBits >= 8 {
		if err := w.w.WriteByte(uint8(w.bits >> 24)); err != nil {
			return err
		}
		w.bits <<= 8
		w.nBits -= 8
	}
	return nil
}

var errOutOfCodes error

func (w *Writer) incHi() (werr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Writer).incHi called on nil"))
	}
	w.hi++
	if w.hi == w.overflow {
		w.width++
		w.overflow <<= 1
	}
	if w.hi == maxCode {
		clearCode := uint32(1) << w.litWidth
		_ = clearCode
		if err := w.write(w, clearCode); err != nil {
			return err
		}
		w.width = w.litWidth + 1
		w.hi = clearCode + 1
		w.overflow = clearCode << 1
		for __moxie_i := range w.table {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			w.table[i] = invalidEntry
		}
		return errOutOfCodes
	}
	return nil
}

func (w *Writer) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Writer).Write called on nil"))
	}
	if w.err != nil {
		return 0, w.err
	}
	if int32(len(p)) == 0 {
		return 0, nil
	}
	if maxLit := uint8(1<<w.litWidth - 1); maxLit != 0xff {
		for _, x := range p {
			_ = x
			if x > maxLit {
				w.err = errors.New(moxierun.Lit("lzw: input byte too large for the litWidth"))
				return 0, w.err
			}
		}
	}
	n = int32(len(p))
	code := w.savedCode
	_ = code
	if code == invalidCode {

		clearCode := uint32(1) << w.litWidth
		_ = clearCode
		if werr := w.write(w, clearCode); werr != nil {
			return 0, werr
		}

		code, p = uint32(p[0]), moxierun.Reslice(p, int32(1), int32(len(p)))
	}

	var literal uint32
	_ = literal
	var key uint32
	_ = key
	var hash uint32
	_ = hash
loop:
	for _, x := range p {
		literal = uint32(x)
		key = code<<8 | literal

		hash = (key>>12 ^ key) & tableMask
		for h, t := hash, w.table[int32(hash)]; t != invalidEntry; {
			if key == t>>12 {
				code = t & maxCode
				continue loop
			}
			h = (h + 1) & tableMask
			t = w.table[int32(h)]
		}

		if w.err = w.write(w, code); w.err != nil {
			return 0, w.err
		}
		code = literal

		if err1 := w.incHi(); err1 != nil {
			if err1 == errOutOfCodes {
				continue
			}
			w.err = err1
			return 0, w.err
		}

		for {
			if w.table[int32(hash)] == invalidEntry {
				w.table[int32(hash)] = (key << 12) | w.hi
				break
			}
			hash = (hash + 1) & tableMask
		}
	}
	w.savedCode = code
	return n, nil
}

func (w *Writer) Close() (werr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Writer).Close called on nil"))
	}
	if w.err != nil {
		if w.err == errClosed {
			return nil
		}
		return w.err
	}

	w.err = errClosed

	if w.savedCode != invalidCode {
		if err := w.write(w, w.savedCode); err != nil {
			return err
		}
		if err := w.incHi(); err != nil && err != errOutOfCodes {
			return err
		}
	} else {

		clearCode := uint32(1) << w.litWidth
		_ = clearCode
		if err := w.write(w, clearCode); err != nil {
			return err
		}
	}

	eof := uint32(1)<<w.litWidth + 1
	_ = eof
	if err := w.write(w, eof); err != nil {
		return err
	}

	if w.nBits > 0 {
		if w.order == MSB {
			w.bits >>= 24
		}
		if err := w.w.WriteByte(uint8(w.bits)); err != nil {
			return err
		}
	}
	return w.w.Flush()
}

func (w *Writer) Reset(dst io.Writer, order Order, litWidth int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Writer).Reset called on nil"))
	}
	*w = Writer{}
	w.init(dst, order, litWidth)
}

func NewWriter(w io.Writer, order Order, litWidth int32) (wc io.WriteCloser) {
	return newWriter(w, order, litWidth)
}

func newWriter(dst io.Writer, order Order, litWidth int32) (out *Writer) {
	w := &Writer{}
	_ = w
	w.init(dst, order, litWidth)
	return w
}

func (w *Writer) init(dst io.Writer, order Order, litWidth int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Writer).init called on nil"))
	}
	w.table = make([]uint32, tableSize)
	switch order {
	case LSB:
		w.write = (*Writer).writeLSB
	case MSB:
		w.write = (*Writer).writeMSB
	default:
		w.err = errors.New(moxierun.Lit("lzw: unknown order"))
		return
	}
	if litWidth < 2 || 8 < litWidth {
		w.err = fmt.Errorf(moxierun.Lit("lzw: litWidth %d out of range"), litWidth)
		return
	}
	bw, ok := dst.(writer)
	_ = bw
	_ = ok
	if !ok && dst != nil {
		bw = bufio.NewWriter(dst)
	}
	w.w = bw
	lw := uint32(litWidth)
	_ = lw
	w.order = order
	w.width = 1 + lw
	w.litWidth = lw
	w.hi = 1<<lw + 1
	w.overflow = 1 << (lw + 1)
	w.savedCode = invalidCode
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
