package log

import (
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/log/internal"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
	"moxieout/time"
)

const (
	Ldate         = 1 << 0
	Ltime         = 1 << 1
	Lmicroseconds = 1 << 2
	Llongfile     = 1 << 3
	Lshortfile    = 1 << 4
	LUTC          = 1 << 5
	Lmsgprefix    = 1 << 6
)

var LstdFlags int32 = Ldate | Ltime

type Logger struct {
	out       io.Writer
	prefix    *[]byte
	flag      int32
	isDiscard bool
}

func New(out io.Writer, prefix []byte, flag int32) (rlogger *Logger) {
	l := &Logger{}
	_ = l
	l.SetOutput(out)
	l.SetPrefix(prefix)
	l.SetFlags(flag)
	return l
}

func (l *Logger) SetOutput(w io.Writer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).SetOutput called on nil"))
	}
	l.out = w
	l.isDiscard = (w == io.Discard())
}

var _stdLogger *Logger

func initStdLogger() { _stdLogger = New(os.Stderr, moxierun.Lit(""), LstdFlags) }

func _std() (rlogger *Logger) {
	if _stdLogger == nil {
		initStdLogger()
	}
	return _stdLogger
}

func Default() (rlogger *Logger) { return _std() }

func itoa(buf *[]byte, i int32, wid int32) {

	b := make([]byte, 20)
	_ = b
	var bp int32 = int32(len(b)) - 1
	_ = bp
	for i >= 10 || wid > 1 {
		wid--
		q := i / 10
		_ = q
		b[bp] = byte('0' + i - q*10)
		bp--
		i = q
	}

	b[bp] = byte('0' + i)
	*buf = moxierun.Push(*buf, moxierun.Reslice(b, int32(bp), int32(len(b)))...)
}

func formatHeader(buf *[]byte, t time.Time, prefix []byte, flag int32, file []byte, line int32) {
	if flag&Lmsgprefix == 0 {
		*buf = moxierun.Push(*buf, prefix...)
	}
	if flag&(Ldate|Ltime|Lmicroseconds) != 0 {
		if flag&LUTC != 0 {
			t = t.UTC()
		}
		if flag&Ldate != 0 {
			year, month, day := t.Date()
			_ = year
			_ = month
			_ = day
			itoa(buf, year, 4)
			*buf = moxierun.Push(*buf, '/')
			itoa(buf, int32(month), 2)
			*buf = moxierun.Push(*buf, '/')
			itoa(buf, day, 2)
			*buf = moxierun.Push(*buf, ' ')
		}
		if flag&(Ltime|Lmicroseconds) != 0 {
			hour, minute, sec := t.Clock()
			_ = hour
			_ = minute
			_ = sec
			itoa(buf, hour, 2)
			*buf = moxierun.Push(*buf, ':')
			itoa(buf, minute, 2)
			*buf = moxierun.Push(*buf, ':')
			itoa(buf, sec, 2)
			if flag&Lmicroseconds != 0 {
				*buf = moxierun.Push(*buf, '.')
				itoa(buf, t.Nanosecond()/1e3, 6)
			}
			*buf = moxierun.Push(*buf, ' ')
		}
	}
	if flag&(Lshortfile|Llongfile) != 0 {
		if flag&Lshortfile != 0 {
			short := file
			_ = short
			for i := int32(int32(len(file)) - 1); i > 0; i-- {
				if file[i] == '/' {
					short = moxierun.Reslice(file, int32(i+1), int32(len(file)))
					break
				}
			}
			file = short
		}
		*buf = moxierun.Push(*buf, file...)
		*buf = moxierun.Push(*buf, ':')
		itoa(buf, line, -1)
		*buf = moxierun.Push(*buf, moxierun.Lit(": ")...)
	}
	if flag&Lmsgprefix != 0 {
		*buf = moxierun.Push(*buf, prefix...)
	}
}

func getBuffer() (rbyte *[]byte) {
	b := []byte{}
	_ = b
	return &b
}

func putBuffer(p *[]byte) {
}

func (l *Logger) Output(calldepth int32, s []byte) (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Output called on nil"))
	}
	return l.output(0, calldepth+1, s)
}

func (l *Logger) output(pc uintptr, calldepth int32, msg []byte) (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).output called on nil"))
	}
	ensureLog()
	if l.isDiscard {
		return nil
	}
	now := time.Now()
	_ = now

	prefix := l.Prefix()
	_ = prefix
	flag := l.Flags()
	_ = flag
	var file []byte
	_ = file
	var line int32
	_ = line
	if flag&(Lshortfile|Llongfile) != 0 {
		if pc == 0 {
			var ok bool
			_ = ok
			_, file, line, ok = runtime.Caller(calldepth)
			if !ok {
				file = moxierun.Lit("???")
				line = 0
			}
		} else {
			fs := runtime.CallersFrames([]uintptr{pc})
			_ = fs
			f, _ := fs.Next()
			_ = f
			file = []byte(f.File)
			if int32(len(file)) == 0 {
				file = moxierun.Lit("???")
			}
			line = f.Line
		}
	}
	buf := getBuffer()
	_ = buf
	defer putBuffer(buf)
	formatHeader(buf, now, prefix, flag, file, line)
	*buf = moxierun.Push(*buf, msg...)
	if int32(len(*buf)) == 0 || (*buf)[int32(len(*buf))-1] != '\n' {
		*buf = moxierun.Push(*buf, '\n')
	}
	_, err := l.out.Write(*buf)
	_ = err
	return err
}

type logInit struct {
	done bool
}

var logState = &logInit{}

func ensureLog() {
	if logState.done {
		return
	}
	logState.done = true
	internal.DefaultOutput = func(pc uintptr, data []byte) error {
		return func() error {
			__moxie_recv := _std()
			return __moxie_recv.output(pc, 0, data)
		}()
	}
}

func (l *Logger) Print(v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Print called on nil"))
	}
	l.output(0, 2, fmt.Append(nil, moxierun.AnySlice(v)...))
}

func (l *Logger) Printf(format []byte, v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Printf called on nil"))
	}
	l.output(0, 2, fmt.Appendf(nil, format, moxierun.AnySlice(v)...))
}

func (l *Logger) Println(v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Println called on nil"))
	}
	l.output(0, 2, fmt.Appendln(nil, moxierun.AnySlice(v)...))
}

func (l *Logger) Fatal(v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Fatal called on nil"))
	}
	l.output(0, 2, fmt.Append(nil, moxierun.AnySlice(v)...))
	os.Exit(1)
}

func (l *Logger) Fatalf(format []byte, v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Fatalf called on nil"))
	}
	l.output(0, 2, fmt.Appendf(nil, format, moxierun.AnySlice(v)...))
	os.Exit(1)
}

func (l *Logger) Fatalln(v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Fatalln called on nil"))
	}
	l.output(0, 2, fmt.Appendln(nil, moxierun.AnySlice(v)...))
	os.Exit(1)
}

func (l *Logger) Panic(v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Panic called on nil"))
	}
	s := fmt.Sprint(moxierun.AnySlice(v)...)
	_ = s
	l.output(0, 2, s)
	moxierun.Fatal(s)
}

func (l *Logger) Panicf(format []byte, v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Panicf called on nil"))
	}
	s := fmt.Sprintf(format, moxierun.AnySlice(v)...)
	_ = s
	l.output(0, 2, s)
	moxierun.Fatal(s)
}

func (l *Logger) Panicln(v ...fmt.Stringer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Panicln called on nil"))
	}
	s := fmt.Sprintln(moxierun.AnySlice(v)...)
	_ = s
	l.output(0, 2, s)
	moxierun.Fatal(s)
}

func (l *Logger) Flags() (rn int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Flags called on nil"))
	}
	return int32(l.flag)
}

func (l *Logger) SetFlags(flag int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).SetFlags called on nil"))
	}
	l.flag = int32(flag)
}

func (l *Logger) Prefix() (rb []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Prefix called on nil"))
	}
	if l.prefix != nil {
		return []byte(*l.prefix)
	}
	return moxierun.Lit("")
}

func (l *Logger) SetPrefix(prefix []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).SetPrefix called on nil"))
	}
	s := []byte(prefix)
	_ = s
	l.prefix = &s
}

func (l *Logger) Writer() (rwriter io.Writer) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: log.(*Logger).Writer called on nil"))
	}
	return l.out
}

func SetOutput(w io.Writer) {
	func() {
		__moxie_recv := _std()
		_ = __moxie_recv
		__moxie_recv.SetOutput(w)
	}()
}

func Flags() (rn int32) {
	return func() int32 {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.Flags()
	}()
}

func SetFlags(flag int32) {
	func() {
		__moxie_recv := _std()
		_ = __moxie_recv
		__moxie_recv.SetFlags(flag)
	}()
}

func Prefix() (rb []byte) {
	return []byte(func() []byte {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.Prefix()
	}())
}

func SetPrefix(prefix []byte) {
	func() {
		__moxie_recv := _std()
		_ = __moxie_recv
		__moxie_recv.SetPrefix(prefix)
	}()
}

func Writer() (rwriter io.Writer) {
	return func() io.Writer {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.Writer()
	}()
}

func Print(v ...fmt.Stringer) {
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, fmt.Append(nil, moxierun.AnySlice(v)...))
	}()
}

func Printf(format []byte, v ...fmt.Stringer) {
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, fmt.Appendf(nil, format, moxierun.AnySlice(v)...))
	}()
}

func Println(v ...fmt.Stringer) {
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, fmt.Appendln(nil, moxierun.AnySlice(v)...))
	}()
}

func Fatal(v ...fmt.Stringer) {
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, fmt.Append(nil, moxierun.AnySlice(v)...))
	}()
	os.Exit(1)
}

func Fatalf(format []byte, v ...fmt.Stringer) {
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, fmt.Appendf(nil, format, moxierun.AnySlice(v)...))
	}()
	os.Exit(1)
}

func Fatalln(v ...fmt.Stringer) {
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, fmt.Appendln(nil, moxierun.AnySlice(v)...))
	}()
	os.Exit(1)
}

func Panic(v ...fmt.Stringer) {
	s := fmt.Sprint(moxierun.AnySlice(v)...)
	_ = s
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, s)
	}()
	moxierun.Fatal(s)
}

func Panicf(format []byte, v ...fmt.Stringer) {
	s := fmt.Sprintf(format, moxierun.AnySlice(v)...)
	_ = s
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, s)
	}()
	moxierun.Fatal(s)
}

func Panicln(v ...fmt.Stringer) {
	s := fmt.Sprintln(moxierun.AnySlice(v)...)
	_ = s
	func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, 2, s)
	}()
	moxierun.Fatal(s)
}

func Output(calldepth int32, s []byte) (rerr error) {
	return func() error {
		__moxie_recv := _std()
		_ = __moxie_recv
		return __moxie_recv.output(0, calldepth+1, s)
	}()
}

//mxtogo:generated stringer
func (v Logger) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v logInit) String() string {
	return string(moxierun.Render(v))
}
