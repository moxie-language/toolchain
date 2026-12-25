package norm

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type normWriter struct {
	rb  reorderBuffer
	w   io.Writer
	buf []byte
}

func (w *normWriter) Write(data []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*normWriter).Write called on nil"))
	}

	var chunk int32 = 4000
	_ = chunk

	var m int32
	_ = m
	var i int32
	_ = i
	var bn int32
	_ = bn
	for int32(len(data)) > 0 {

		m = int32(len(data))
		if m > chunk {
			m = chunk
		}
		w.rb.src = inputBytes(moxierun.Reslice(data, int32(0), int32(m)))
		w.rb.nsrc = m
		w.buf = doAppend(&w.rb, w.buf, 0)
		data = moxierun.Reslice(data, int32(m), int32(len(data)))
		n += m

		i = lastBoundary(&w.rb.f, w.buf)
		if i == -1 {
			i = 0
		}
		if i > 0 {
			if _, err = w.w.Write(moxierun.Reslice(w.buf, int32(0), int32(i))); err != nil {
				break
			}
			bn = mxutil.CopyFrom(w.buf, w.buf, i)
			w.buf = moxierun.Resize(w.buf, bn)
		}
	}
	return n, err
}

func (w *normWriter) Close() (out error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*normWriter).Close called on nil"))
	}
	if int32(len(w.buf)) > 0 {
		_, err := w.w.Write(w.buf)
		_ = err
		if err != nil {
			return err
		}
	}
	return nil
}

func (f Form) Writer(w io.Writer) (out io.WriteCloser) {
	wr := &normWriter{rb: reorderBuffer{}, w: w}
	_ = wr
	wr.rb.init(f, nil)
	return wr
}

type normReader struct {
	rb           reorderBuffer
	r            io.Reader
	inbuf        []byte
	outbuf       []byte
	bufStart     int32
	lastBoundary int32
	err          error
}

func (r *normReader) Read(p []byte) (out int32, res error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*normReader).Read called on nil"))
	}

	var n int32
	_ = n
	var outn int32
	_ = outn
	var err error
	_ = err
	for {
		if r.lastBoundary-r.bufStart > 0 {
			n = int32(copy(p, moxierun.Reslice(r.outbuf, int32(r.bufStart), int32(r.lastBoundary))))
			r.bufStart += n
			if r.lastBoundary-r.bufStart > 0 {
				return n, nil
			}
			return n, r.err
		}
		if r.err != nil {
			return 0, r.err
		}
		outn = mxutil.CopyFrom(r.outbuf, r.outbuf, r.lastBoundary)
		r.outbuf = moxierun.Reslice(r.outbuf, int32(0), int32(outn))
		r.bufStart = 0
		n, err = r.r.Read(r.inbuf)
		r.rb.src = inputBytes(moxierun.Reslice(r.inbuf, int32(0), int32(n)))
		r.rb.nsrc, r.err = n, err
		if n > 0 {
			r.outbuf = doAppend(&r.rb, r.outbuf, 0)
		}
		if err == io.EOF {
			r.lastBoundary = int32(len(r.outbuf))
		} else {
			r.lastBoundary = lastBoundary(&r.rb.f, r.outbuf)
			if r.lastBoundary == -1 {
				r.lastBoundary = 0
			}
		}
	}
	panic("moxie: unreachable")
}

func (f Form) Reader(r io.Reader) (out io.Reader) {
	var chunk int32 = 4000
	_ = chunk
	buf := make([]byte, chunk)
	_ = buf
	rr := &normReader{rb: reorderBuffer{}, r: r, inbuf: buf}
	_ = rr
	rr.rb.init(f, buf)
	return rr
}

//mxtogo:generated stringer
func (v normWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v normReader) String() string {
	return string(moxierun.Render(v))
}
