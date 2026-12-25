package multipart

import (
	"moxieout/bytes"
	"moxieout/crypto/rand"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/net/textproto"
)

type Writer struct {
	w        io.Writer
	boundary []byte
	lastpart *part
}

func NewWriter(w io.Writer) (rwriter *Writer) {
	return &Writer{w: w, boundary: randomBoundary()}
}

func (w *Writer) Boundary() (rb []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).Boundary called on nil"))
	}
	return []byte(w.boundary)
}

func (w *Writer) SetBoundary(boundary []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).SetBoundary called on nil"))
	}
	if w.lastpart != nil {
		return errors.New(moxierun.Lit("mime: SetBoundary called after write"))
	}

	if int32(len(boundary)) < 1 || int32(len(boundary)) > 70 {
		return errors.New(moxierun.Lit("mime: invalid boundary length"))
	}
	var end int32 = int32(len(boundary)) - 1
	_ = end
	for __moxie_i, b := range boundary {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if 'A' <= b && b <= 'Z' || 'a' <= b && b <= 'z' || '0' <= b && b <= '9' {
			continue
		}
		switch b {
		case '\'', '(', ')', '+', '_', ',', '-', '.', '/', ':', '=', '?':
			continue
		case ' ':
			if i != end {
				continue
			}
		}
		return errors.New(moxierun.Lit("mime: invalid boundary character"))
	}
	w.boundary = boundary
	return nil
}

func (w *Writer) FormDataContentType() (rb []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).FormDataContentType called on nil"))
	}
	b := w.boundary
	_ = b

	if bytes.ContainsAny(b, moxierun.Lit(`()<>@,;:\"/[]?= `)) {
		b = moxierun.ConcatN([][]byte{moxierun.Lit(`"`), []byte(b), moxierun.Lit(`"`)})
	}
	return []byte(moxierun.Concat(moxierun.Lit("multipart/form-data; boundary="), []byte(b)))
}

func randomBoundary() (rb []byte) {
	buf := make([]byte, 30)
	_ = buf
	_, err := io.ReadFull(rand.Reader(), buf)
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	var hex = moxierun.Lit("0123456789abcdef")
	_ = hex
	out := make([]byte, 0, 60)
	_ = out
	for _, b := range buf {
		_ = b
		out = moxierun.Push(out, hex[b>>4], hex[b&0x0f])
	}
	return []byte(out)
}

func (w *Writer) CreatePart(header textproto.MIMEHeader) (rwriter io.Writer, rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).CreatePart called on nil"))
	}
	if w.lastpart != nil {
		if cerr := w.lastpart.close(); cerr != nil {
			return nil, cerr
		}
	}
	var b bytes.Buffer
	_ = b
	if w.lastpart != nil {
		b.WriteString(moxierun.Lit("\r\n--"))
		b.WriteString(w.boundary)
		b.WriteString(moxierun.Lit("\r\n"))
	} else {
		b.WriteString(moxierun.Lit("--"))
		b.WriteString(w.boundary)
		b.WriteString(moxierun.Lit("\r\n"))
	}
	keys := make([][]byte, 0, int32(len(header)))
	_ = keys
	for _, k := range moxierun.SortedKeys(header) {
		_ = k
		keys = moxierun.Push(keys, []byte(k))
	}
	for i := int32(1); i < int32(len(keys)); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(keys[j]), []byte(keys[j-1])); j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	for _, k := range keys {
		_ = k
		for _, v := range header[string(k)] {
			_ = v
			b.WriteString([]byte(k))
			b.WriteString(moxierun.Lit(": "))
			b.WriteString(v)
			b.WriteString(moxierun.Lit("\r\n"))
		}
	}
	b.WriteString(moxierun.Lit("\r\n"))
	_, err := io.Copy(w.w, &b)
	_ = err
	if err != nil {
		return nil, err
	}
	p := &part{mw: w}
	_ = p
	w.lastpart = p
	return p, nil
}

func escapeQuotes(s []byte) (rb []byte) {
	return []byte(func() []byte {
		__moxie_recv := bytes.NewReplacer(moxierun.Lit("\\"), moxierun.Lit("\\\\"), moxierun.Lit(`"`), moxierun.Lit("\\\""))
		_ = __moxie_recv
		return __moxie_recv.Replace(s)
	}())
}

func (w *Writer) CreateFormFile(fieldname []byte, filename []byte) (rwriter io.Writer, rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).CreateFormFile called on nil"))
	}
	h := textproto.MIMEHeader{}
	_ = h
	h.Set(moxierun.Lit("Content-Disposition"), FileContentDisposition(fieldname, filename))
	h.Set(moxierun.Lit("Content-Type"), moxierun.Lit("application/octet-stream"))
	return w.CreatePart(h)
}

func (w *Writer) CreateFormField(fieldname []byte) (rwriter io.Writer, rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).CreateFormField called on nil"))
	}
	h := textproto.MIMEHeader{}
	_ = h
	h.Set(moxierun.Lit("Content-Disposition"), moxierun.ConcatN([][]byte{moxierun.Lit(`form-data; name="`), []byte(escapeQuotes(fieldname)), moxierun.Lit(`"`)}))
	return w.CreatePart(h)
}

func FileContentDisposition(fieldname []byte, filename []byte) (rb []byte) {
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit(`form-data; name="`), []byte(escapeQuotes(fieldname)), moxierun.Lit(`"; filename="`), []byte(escapeQuotes(filename)), moxierun.Lit(`"`)}))
}

func (w *Writer) WriteField(fieldname []byte, value []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).WriteField called on nil"))
	}
	p, err := w.CreateFormField(fieldname)
	_ = p
	_ = err
	if err != nil {
		return err
	}
	_, err = p.Write([]byte(value))
	return err
}

func (w *Writer) Close() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Writer).Close called on nil"))
	}
	if w.lastpart != nil {
		if cerr := w.lastpart.close(); cerr != nil {
			return cerr
		}
		w.lastpart = nil
	}
	_, err := io.WriteString(w.w, moxierun.ConcatN([][]byte{moxierun.Lit("\r\n--"), []byte(w.boundary), moxierun.Lit("--\r\n")}))
	_ = err
	return err
}

type part struct {
	mw     *Writer
	closed bool
	we     error
}

func (p *part) close() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*part).close called on nil"))
	}
	p.closed = true
	return p.we
}

func (p *part) Write(d []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*part).Write called on nil"))
	}
	if p.closed {
		return 0, errors.New(moxierun.Lit("multipart: can't write to finished part"))
	}
	n, err = p.mw.w.Write(d)
	if err != nil {
		p.we = err
	}
	return n, err
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v part) String() string {
	return string(moxierun.Render(v))
}
