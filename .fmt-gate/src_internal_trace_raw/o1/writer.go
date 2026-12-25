package raw

import (
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type Writer struct {
	w     io.Writer
	buf   []byte
	v     version.Version
	specs []tracev2.EventSpec
}

func NewWriter(w io.Writer, v version.Version) (ww *Writer, rerr error) {
	_, err := version.WriteHeader(w, v)
	_ = err
	return &Writer{w: w, v: v, specs: func() []tracev2.EventSpec {
		__moxie_recv := (&v)
		_ = __moxie_recv
		return __moxie_recv.Specs()
	}()}, err
}

func (w *Writer) WriteEvent(e Event) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*Writer).WriteEvent called on nil"))
	}

	if e.Version != w.v {
		return fmt.Errorf(moxierun.Lit("mismatched version between writer (go 1.%d) and event (go 1.%d)"), w.v, e.Version)
	}

	w.buf = moxierun.Push(w.buf, uint8(e.Ev))

	spec := w.specs[e.Ev]
	_ = spec
	for _, arg := range moxierun.Reslice(e.Args, int32(0), int32(int32(len(spec.Args)))) {
		_ = arg
		w.buf = binary.AppendUvarint(w.buf, arg)
	}
	if spec.IsStack {
		frameArgs := moxierun.Reslice(e.Args, int32(int32(len(spec.Args))), int32(len(e.Args)))
		_ = frameArgs
		for i := int32(0); i < int32(len(frameArgs)); i++ {
			w.buf = binary.AppendUvarint(w.buf, frameArgs[i])
		}
	}

	if spec.HasData {
		w.buf = binary.AppendUvarint(w.buf, uint64(int32(len(e.Data))))
	}

	_, err := w.w.Write(w.buf)
	_ = err
	w.buf = moxierun.Resize(w.buf, 0)
	if err != nil {
		return err
	}

	if spec.HasData {
		_, werr := w.w.Write(e.Data)
		_ = werr
		return werr
	}
	return nil
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
