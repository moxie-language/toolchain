package io

import "moxieout/moxierun"

type eofReader struct {
}

func (e eofReader) Read(p []byte) (n int32, err error) { return 0, EOF }

type multiReader struct {
	readers []Reader
}

func (mr *multiReader) Read(p []byte) (n int32, err error) {
	if mr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*multiReader).Read called on nil"))
	}
	for int32(len(mr.readers)) > 0 {

		if int32(len(mr.readers)) == 1 {
			if r, ok := mr.readers[0].(*multiReader); ok {
				mr.readers = r.readers
				continue
			}
		}
		n, err = mr.readers[0].Read(p)
		if err == EOF {

			mr.readers[0] = &eofReader{}
			mr.readers = moxierun.Reslice(mr.readers, int32(1), int32(len(mr.readers)))
		}
		if n > 0 || err != EOF {
			if err == EOF && int32(len(mr.readers)) > 0 {

				err = nil
			}
			return n, err
		}
	}
	return 0, EOF
}

func (mr *multiReader) WriteTo(w Writer) (sum int64, err error) {
	if mr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*multiReader).WriteTo called on nil"))
	}
	return mr.writeToWithBuffer(w, make([]byte, 1024*32))
}

func (mr *multiReader) writeToWithBuffer(w Writer, buf []byte) (sum int64, err error) {
	if mr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*multiReader).writeToWithBuffer called on nil"))
	}
	var n int64
	_ = n
	for __moxie_i, r := range mr.readers {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		if subMr, ok := r.(*multiReader); ok {

			n, err = subMr.writeToWithBuffer(w, buf)
		} else {
			n, err = copyBuffer(w, r, buf)
		}
		sum += n
		if err != nil {
			mr.readers = moxierun.Reslice(mr.readers, int32(i), int32(len(mr.readers)))
			return sum, err
		}
		mr.readers[i] = nil
	}
	mr.readers = nil
	return sum, nil
}

func MultiReader(readers ...Reader) (out Reader) {
	r := make([]Reader, int32(len(readers)))
	_ = r
	copy(r, readers)
	return &multiReader{r}
}

type multiWriter struct {
	writers []Writer
}

func (t *multiWriter) Write(p []byte) (n int32, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*multiWriter).Write called on nil"))
	}
	for _, w := range t.writers {
		_ = w
		n, err = w.Write(p)
		if err != nil {
			return n, err
		}
		if n != int32(len(p)) {
			err = ErrShortWrite
			return n, err
		}
	}
	return int32(len(p)), nil
}

func (t *multiWriter) WriteString(s []byte) (n int32, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*multiWriter).WriteString called on nil"))
	}
	var p []byte
	_ = p
	for _, w := range t.writers {
		_ = w
		if sw, ok := w.(StringWriter); ok {
			n, err = sw.WriteString(s)
		} else {
			if moxierun.BytesEqual(p, nil) {
				p = []byte(s)
			}
			n, err = w.Write(p)
		}
		if err != nil {
			return n, err
		}
		if n != int32(len(s)) {
			err = ErrShortWrite
			return n, err
		}
	}
	return int32(len(s)), nil
}

func MultiWriter(writers ...Writer) (out Writer) {
	allWriters := make([]Writer, 0, int32(len(writers)))
	_ = allWriters
	for _, w := range writers {
		_ = w
		if mw, ok := w.(*multiWriter); ok {
			allWriters = moxierun.Push(allWriters, mw.writers...)
		} else {
			allWriters = moxierun.Push(allWriters, w)
		}
	}
	return &multiWriter{allWriters}
}
//mxtogo:generated stringer
func (v eofReader) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v multiReader) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v multiWriter) String() string {
	return string(moxierun.Render(v))
}
