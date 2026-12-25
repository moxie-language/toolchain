package raw

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/strconv"
	"moxieout/unicode"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type TextReader struct {
	v     version.Version
	specs []tracev2.EventSpec
	names map[string]tracev2.EventType
	s     *bufio.Scanner
}

func NewTextReader(r io.Reader) (tr *TextReader, rerr error) {
	t := unicode.NewTables()
	_ = t
	tr = &TextReader{s: bufio.NewScanner(r)}
	line, err := tr.nextLine()
	_ = line
	_ = err
	if err != nil {
		return nil, err
	}
	trace, line := readToken(line)
	_ = trace
	_ = line
	if !moxierun.BytesEqual(trace, moxierun.Lit("Trace")) {
		return nil, fmt.Errorf(moxierun.Lit("failed to parse header"))
	}
	gover, line := readToken(line)
	_ = gover
	_ = line
	if !bytes.HasPrefix(gover, moxierun.Lit("Go1.")) {
		return nil, fmt.Errorf(moxierun.Lit("failed to parse header Go version"))
	}
	rawv, err := strconv.ParseUint(moxierun.Reslice(gover, int32(int32(len(moxierun.Lit("Go1.")))), int32(len(gover))), 10, 64)
	_ = rawv
	_ = err
	if err != nil {
		return nil, fmt.Errorf(moxierun.Lit("failed to parse header Go version: %v"), err)
	}
	v := version.Version(rawv)
	_ = v
	if !func() bool {
		__moxie_recv := (&v)
		_ = __moxie_recv
		return __moxie_recv.Valid()
	}() {
		return nil, fmt.Errorf(moxierun.Lit("unknown or unsupported Go version 1.%d"), v)
	}
	tr.v = v
	tr.specs = func() []tracev2.EventSpec {
		__moxie_recv := (&v)
		_ = __moxie_recv
		return __moxie_recv.Specs()
	}()
	tr.names = tracev2.EventNames(tr.specs)
	for _, ch := range line {
		_ = ch
		if !t.IsSpace(rune(ch)) {
			return nil, fmt.Errorf(moxierun.Lit("encountered unexpected non-space at the end of the header: %q"), line)
		}
	}
	return tr, nil
}

func (r *TextReader) Version() (v version.Version) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*TextReader).Version called on nil"))
	}
	return r.v
}

func (r *TextReader) ReadEvent() (ev Event, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*TextReader).ReadEvent called on nil"))
	}
	line, err := r.nextLine()
	_ = line
	_ = err
	if err != nil {
		return moxierun.Clone(Event{}), err
	}
	evStr, line := readToken(line)
	_ = evStr
	_ = line
	typ, ok := r.names[string(evStr)]
	_ = typ
	_ = ok
	if !ok {
		return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("unidentified event: %s"), evStr)
	}
	spec := r.specs[typ]
	_ = spec
	args, err := readArgs(line, spec.Args)
	_ = args
	_ = err
	if err != nil {
		return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("reading args for %s: %v"), evStr, err)
	}
	if spec.IsStack {
		n := int32(args[1])
		_ = n
		for i := int32(0); i < n; i++ {
			sline, serr := r.nextLine()
			_ = sline
			_ = serr
			if serr == io.EOF {
				return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("unexpected EOF while reading stack: %d frames"), n)
			}
			if serr != nil {
				return moxierun.Clone(Event{}), serr
			}
			ff := _frameFields()
			_ = ff
			frame, ferr := readArgs(sline, moxierun.Reslice(ff, int32(0), int32(len(ff))))
			_ = frame
			_ = ferr
			if ferr != nil {
				return moxierun.Clone(Event{}), ferr
			}
			args = moxierun.Push(args, frame...)
		}
	}
	var data []byte
	_ = data
	if spec.HasData {
		dline, derr := r.nextLine()
		_ = dline
		_ = derr
		if derr == io.EOF {
			return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("unexpected EOF while reading data for %s: %d args"), evStr, int32(len(args)))
		}
		if derr != nil {
			return moxierun.Clone(Event{}), derr
		}
		data, derr = readData(dline)
		if derr != nil {
			return moxierun.Clone(Event{}), derr
		}
	}
	return moxierun.Clone(Event{Version: r.v, Ev: typ, Args: args, Data: data}), nil
}

func (r *TextReader) nextLine() (line []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*TextReader).nextLine called on nil"))
	}
	for {
		if !r.s.Scan() {
			if err := r.s.Err(); err != nil {
				return moxierun.Lit(""), err
			}
			return moxierun.Lit(""), io.EOF
		}
		txt := []byte(r.s.Text())
		_ = txt
		tok, _ := readToken(txt)
		_ = tok
		if int32(len(tok)) == 0 {
			continue
		}
		return []byte(txt), nil
	}
	panic("moxie: unreachable")
}

func readArgs(s []byte, names [][]byte) (args []uint64, rerr error) {
	t := unicode.NewTables()
	_ = t
	for _, name := range names {
		_ = name
		arg, value, rest, err := readArg(s)
		_ = arg
		_ = value
		_ = rest
		_ = err
		if err != nil {
			return nil, err
		}
		if !moxierun.BytesEqual(arg, name) {
			return nil, fmt.Errorf(moxierun.Lit("expected argument %q, but got %q"), name, arg)
		}
		args = moxierun.Push(args, value)
		s = rest
	}
	for _, r := range s {
		_ = r
		if !t.IsSpace(rune(r)) {
			return nil, fmt.Errorf(moxierun.Lit("encountered unexpected non-space at the end of an event: %q"), s)
		}
	}
	return moxierun.Clone(args), nil
}

func readArg(s []byte) (arg []byte, value uint64, rest []byte, err error) {
	var tok []byte
	_ = tok
	tok, rest = readToken(s)
	if int32(len(tok)) == 0 {
		return moxierun.Lit(""), 0, []byte(s), fmt.Errorf(moxierun.Lit("no argument"))
	}
	parts := bytes.SplitN(tok, moxierun.Lit("="), 2)
	_ = parts
	if int32(len(parts)) < 2 {
		return moxierun.Lit(""), 0, []byte(s), fmt.Errorf(moxierun.Lit("malformed argument: %q"), tok)
	}
	arg = parts[0]
	value, err = strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return []byte(arg), value, []byte(s), fmt.Errorf(moxierun.Lit("failed to parse argument value %q for arg %q"), parts[1], parts[0])
	}
	return arg, value, rest, err
}

func readToken(s []byte) (token []byte, rest []byte) {
	t := unicode.NewTables()
	_ = t
	var tkStart int32 = -1
	_ = tkStart
	for __moxie_i, r := range s {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		if r == '#' {
			return moxierun.Lit(""), moxierun.Lit("")
		}
		if !t.IsSpace(rune(r)) {
			tkStart = i
			break
		}
	}
	if tkStart < 0 {
		return moxierun.Lit(""), moxierun.Lit("")
	}
	var tkEnd int32 = -1
	_ = tkEnd
	for __moxie_i, r := range moxierun.Reslice(s, int32(tkStart), int32(len(s))) {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		if t.IsSpace(rune(r)) || r == '#' {
			tkEnd = i + tkStart
			break
		}
	}
	if tkEnd < 0 {
		return []byte(moxierun.Reslice(s, int32(tkStart), int32(len(s)))), moxierun.Lit("")
	}
	return []byte(moxierun.Reslice(s, int32(tkStart), int32(tkEnd))), []byte(moxierun.Reslice(s, int32(tkEnd), int32(len(s))))
}

func readData(line []byte) (data []byte, rerr error) {
	parts := bytes.SplitN(line, moxierun.Lit("="), 2)
	_ = parts
	if int32(len(parts)) < 2 || !moxierun.BytesEqual(bytes.TrimSpace(parts[0]), moxierun.Lit("data")) {
		return nil, fmt.Errorf(moxierun.Lit("malformed data: %q"), line)
	}
	dec, err := strconv.Unquote(bytes.TrimSpace(parts[1]))
	_ = dec
	_ = err
	if err != nil {
		return nil, fmt.Errorf(moxierun.Lit("failed to parse data: %q: %v"), line, err)
	}
	return []byte([]byte(dec)), nil
}

var frameFieldsTbl [][]byte

func init() {
	frameFieldsTbl = [][]byte{moxierun.Lit("pc"), moxierun.Lit("func"), moxierun.Lit("file"), moxierun.Lit("line")}
}

func _frameFields() (r [][]byte) { return frameFieldsTbl }

//mxtogo:generated stringer
func (v TextReader) String() string {
	return string(moxierun.Render(v))
}
