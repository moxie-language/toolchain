package cipher

import (
	"moxieout/io"
	"moxieout/moxierun"
)

type StreamReader struct {
	S Stream
	R io.Reader
}

func (r *StreamReader) Read(dst []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*StreamReader).Read called on nil"))
	}
	n, err = r.R.Read(dst)

	r.S.XORKeyStream(moxierun.Resize(dst, n), moxierun.Resize(dst, n))
	return n, err
}

type StreamWriter struct {
	S   Stream
	W   io.Writer
	Err error
}

func (w *StreamWriter) Write(src []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*StreamWriter).Write called on nil"))
	}
	c := make([]byte, int32(len(src)))
	_ = c
	w.S.XORKeyStream(c, src)
	n, err = w.W.Write(c)
	if n != int32(len(src)) && err == nil {

		err = io.ErrShortWrite
	}
	return n, err
}

func (w *StreamWriter) Close() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cipher.(*StreamWriter).Close called on nil"))
	}
	if c, ok := w.W.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

//mxtogo:generated stringer
func (v StreamReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v StreamWriter) String() string {
	return string(moxierun.Render(v))
}
