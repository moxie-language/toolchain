// Package fmt is the Moxie fmt surface over Go's formatting engine.
package fmt

import (
	gofmt "fmt"
	"reflect"

	mio "moxieout/io"
	"moxieout/moxierun"
)

// goWriter adapts the Moxie io.Writer (int32 counts) to the stdlib writer.
type goWriter struct{ w mio.Writer }

func (g goWriter) Write(p []byte) (int, error) {
	n, err := g.w.Write(p)
	return int(n), err
}

// Stringer is implemented by values with a String method.
type Stringer interface {
	String() string
}

// State is the printer state passed to custom formatters.
type State interface {
	Write(b []byte) (n int32, err error)
	Width() (wid int32, ok bool)
	Precision() (prec int32, ok bool)
	Flag(c int32) bool
}

// Formatter is implemented by values that control their own formatting.
type Formatter interface {
	Format(f State, verb rune)
}

// ScanState represents the scanner state passed to custom scanners.
type ScanState interface {
	ReadRune() (r rune, size int32, err error)
	UnreadRune() error
	SkipSpace()
	Token(skipSpace bool, f func(rune) bool) (token []byte, err error)
	Width() (wid int32, ok bool)
	Read(buf []byte) (n int32, err error)
}

// Scanner is implemented by values that control their own scanning.
type Scanner interface {
	Scan(state ScanState, verb rune) error
}

type outWriter struct{}

func (outWriter) Write(p []byte) (int, error) {
	moxierun.WriteOut(string(p))
	return len(p), nil
}

type errWriter struct{}

func (errWriter) Write(p []byte) (int, error) {
	moxierun.WriteErr(string(p))
	return len(p), nil
}

var (
	stdout = outWriter{}
	stderr = errWriter{}
)

func arg(x any) any {
	switch v := x.(type) {
	case []byte:
		return string(v)
	case error:
		return v.Error()
	case gofmt.Stringer:
		return v.String()
	}
	rv := reflect.ValueOf(x)
	if rv.IsValid() && rv.Kind() != reflect.Pointer {
		pt := reflect.PointerTo(rv.Type())
		if pt.Implements(reflect.TypeOf((*gofmt.Stringer)(nil)).Elem()) {
			p := reflect.New(rv.Type())
			p.Elem().Set(rv)
			return p.Interface()
		}
	}
	if rv.IsValid() && rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() == reflect.Uint8 {
		return string(rv.Bytes())
	}
	return x
}

func args(a []any) []any {
	out := make([]any, len(a))
	for i, x := range a {
		out[i] = arg(x)
	}
	return out
}

func Print(a ...any) (int32, error) {
	n, err := gofmt.Fprint(stdout, args(a)...)
	return int32(n), err
}

func Println(a ...any) (int32, error) {
	n, err := gofmt.Fprintln(stdout, args(a)...)
	return int32(n), err
}

func Printf(format []byte, a ...any) (int32, error) {
	n, err := gofmt.Fprintf(stdout, string(format), args(a)...)
	return int32(n), err
}

func Fprint(w mio.Writer, a ...any) (int32, error) {
	n, err := gofmt.Fprint(goWriter{w}, args(a)...)
	return int32(n), err
}

func Fprintln(w mio.Writer, a ...any) (int32, error) {
	n, err := gofmt.Fprintln(goWriter{w}, args(a)...)
	return int32(n), err
}

func Fprintf(w mio.Writer, format []byte, a ...any) (int32, error) {
	n, err := gofmt.Fprintf(goWriter{w}, string(format), args(a)...)
	return int32(n), err
}

func Sprint(a ...any) []byte   { return []byte(gofmt.Sprint(args(a)...)) }
func Sprintln(a ...any) []byte { return []byte(gofmt.Sprintln(args(a)...)) }
func Sprintf(format []byte, a ...any) []byte {
	return []byte(gofmt.Sprintf(string(format), args(a)...))
}
func Errorf(format []byte, a ...any) error {
	return gofmt.Errorf(string(format), args(a)...)
}
func Append(b []byte, a ...any) []byte {
	return append(b, []byte(gofmt.Sprint(args(a)...))...)
}

func Sscan(s []byte, a ...any) (int32, error) {
	n, err := gofmt.Sscan(string(s), a...)
	return int32(n), err
}
func Sscanf(s []byte, f []byte, a ...any) (int32, error) {
	n, err := gofmt.Sscanf(string(s), string(f), a...)
	return int32(n), err
}

func Appendf(b []byte, format []byte, a ...any) []byte {
	return gofmt.Appendf(b, string(format), args(a)...)
}

func Appendln(b []byte, a ...any) []byte {
	return gofmt.Appendln(b, args(a)...)
}
