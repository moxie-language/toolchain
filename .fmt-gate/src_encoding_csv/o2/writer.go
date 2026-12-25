package csv

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/unicode"
	"moxieout/unicode/utf8"
)

type Writer struct {
	Comma   rune
	UseCRLF bool
	w       *bufio.Writer
}

func NewWriter(w io.Writer) (out *Writer) {
	return &Writer{Comma: ',', w: bufio.NewWriter(w)}
}

func (w *Writer) Write(record [][]byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Writer).Write called on nil"))
	}
	if !validDelim(w.Comma) {
		return errInvalidDelim
	}
	var i int32
	_ = i
	for __moxie_i, field := range record {
		_ = __moxie_i
		_ = field
		var n int32 = int32(__moxie_i)
		_ = n
		if n > 0 {
			if _, werr := w.w.WriteRune(w.Comma); werr != nil {
				return werr
			}
		}

		if !w.fieldNeedsQuotes(field) {
			if _, werr := w.w.WriteString(field); werr != nil {
				return werr
			}
			continue
		}
		if werr := w.w.WriteByte('"'); werr != nil {
			return werr
		}

		fpos := int32(0)
		_ = fpos
		for fpos < int32(len(field)) {

			i = bytes.IndexAny(moxierun.Reslice(field, int32(fpos), int32(len(field))), moxierun.Lit("\"\r\n"))
			if i < 0 {
				i = int32(len(field)) - fpos
			}

			if _, werr := w.w.WriteString(moxierun.Reslice(field, int32(fpos), int32(fpos+i))); werr != nil {
				return werr
			}
			fpos += i

			if fpos < int32(len(field)) {
				if werr := w.writeSpecial(field[fpos]); werr != nil {
					return werr
				}
				fpos++
			}
		}
		if werr := w.w.WriteByte('"'); werr != nil {
			return werr
		}
	}
	var err error
	_ = err
	if w.UseCRLF {
		_, err = w.w.WriteString(moxierun.Lit("\r\n"))
	} else {
		err = w.w.WriteByte('\n')
	}
	return err
}

func (w *Writer) writeSpecial(c byte) (werr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Writer).writeSpecial called on nil"))
	}
	switch c {
	case '"':
		_, werr = w.w.WriteString(moxierun.Lit(`""`))
	case '\r':
		if !w.UseCRLF {
			werr = w.w.WriteByte('\r')
		}
	case '\n':
		if w.UseCRLF {
			_, werr = w.w.WriteString(moxierun.Lit("\r\n"))
		} else {
			werr = w.w.WriteByte('\n')
		}
	}
	return
}

func (w *Writer) Flush() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Writer).Flush called on nil"))
	}
	w.w.Flush()
}

func (w Writer) Error() (werr error) {
	_, err := w.w.Write(nil)
	_ = err
	return err
}

func (w *Writer) WriteAll(records [][][]byte) (werr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Writer).WriteAll called on nil"))
	}
	var cerr error
	_ = cerr
	for _, record := range records {
		_ = record
		cerr = w.Write(record)
		if cerr != nil {
			return cerr
		}
	}
	return w.w.Flush()
}

func (w *Writer) fieldNeedsQuotes(field []byte) (ok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Writer).fieldNeedsQuotes called on nil"))
	}
	if int32(len(field)) == 0 {
		return false
	}
	if moxierun.BytesEqual(field, moxierun.Lit(`\.`)) {
		return true
	}
	var c byte
	_ = c
	if w.Comma < rune(utf8.RuneSelf) {
		for i := int32(0); i < int32(len(field)); i++ {
			c = field[i]
			if c == '\n' || c == '\r' || c == '"' || c == byte(w.Comma) {
				return true
			}
		}
	} else {
		if bytes.ContainsRune(field, w.Comma) || bytes.ContainsAny(field, moxierun.Lit("\"\r\n")) {
			return true
		}
	}
	t := unicode.NewTables()
	_ = t
	r1, _ := utf8.DecodeRuneInString(field)
	_ = r1
	return t.IsSpace(r1)
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
