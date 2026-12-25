package zip

import (
	"moxieout/compress/flate"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
)

type Compressor func(w io.Writer) (wc io.WriteCloser, cerr error)

type Decompressor func(r io.Reader) (rc io.ReadCloser)

func newFlateWriter(w io.Writer) (wc io.WriteCloser) {
	fw, _ := flate.NewWriter(w, 5)
	_ = fw
	return &pooledFlateWriter{fw: fw}
}

type pooledFlateWriter struct {
	fw *flate.Writer
}

func (w *pooledFlateWriter) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*pooledFlateWriter).Write called on nil"))
	}
	if w.fw == nil {
		return 0, errors.New(moxierun.Lit("Write after Close"))
	}
	return w.fw.Write(p)
}

func (w *pooledFlateWriter) Close() (cerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*pooledFlateWriter).Close called on nil"))
	}
	var err error
	_ = err
	if w.fw != nil {
		err = w.fw.Close()
		w.fw = nil
	}
	return err
}

func newFlateReader(r io.Reader) (rc io.ReadCloser) {
	return &pooledFlateReader{fr: flate.NewReader(r)}
}

type pooledFlateReader struct {
	fr io.ReadCloser
}

func (r *pooledFlateReader) Read(p []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*pooledFlateReader).Read called on nil"))
	}
	if r.fr == nil {
		return 0, errors.New(moxierun.Lit("Read after Close"))
	}
	return r.fr.Read(p)
}

func (r *pooledFlateReader) Close() (cerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zip.(*pooledFlateReader).Close called on nil"))
	}
	var err error
	_ = err
	if r.fr != nil {
		err = r.fr.Close()
		r.fr = nil
	}
	return err
}

func compressor(method uint16) (comp Compressor) {
	switch method {
	case Store:
		return func(w io.Writer) (wc io.WriteCloser, cerr error) {
			return &nopCloser{w}, nil
		}
	case Deflate:
		return func(w io.Writer) (wc io.WriteCloser, cerr error) {
			return newFlateWriter(w), nil
		}
	}
	return nil
}

func decompressor(method uint16) (dcomp Decompressor) {
	switch method {
	case Store:
		return Decompressor(io.NopCloser)
	case Deflate:
		return Decompressor(newFlateReader)
	}
	return nil
}

//mxtogo:generated stringer
func (v Compressor) String() string {
	return string("func(w io.Writer) (wc io.WriteCloser, cerr error)")
}

//mxtogo:generated stringer
func (v Decompressor) String() string {
	return string("func(r io.Reader) (rc io.ReadCloser)")
}

//mxtogo:generated stringer
func (v pooledFlateWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pooledFlateReader) String() string {
	return string(moxierun.Render(v))
}
