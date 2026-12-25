package raw

import (
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"

	"moxieout/internal/trace/version"
)

type TextWriter struct {
	w io.Writer
	v version.Version
}

func NewTextWriter(w io.Writer, v version.Version) (tw *TextWriter, rerr error) {
	_, err := fmt.Fprintf(w, moxierun.Lit("Trace Go1.%d\n"), v)
	_ = err
	if err != nil {
		return nil, err
	}
	return &TextWriter{w: w, v: v}, nil
}

func (w *TextWriter) WriteEvent(e Event) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*TextWriter).WriteEvent called on nil"))
	}

	if e.Version != w.v {
		return fmt.Errorf(moxierun.Lit("mismatched version between writer (go 1.%d) and event (go 1.%d)"), w.v, e.Version)
	}

	_, err := fmt.Fprintln(w.w, moxierun.AsStringer(func() string {
		__moxie_recv := (&e)
		_ = __moxie_recv
		return __moxie_recv.String()
	}()))
	_ = err
	return err
}

//mxtogo:generated stringer
func (v TextWriter) String() string {
	return string(moxierun.Render(v))
}
