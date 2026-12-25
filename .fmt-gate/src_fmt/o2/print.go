package fmt

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/strconv"
	"moxieout/unicode/utf8"
)

var commaSpaceString = moxierun.Lit(", ")

var nilAngleString = moxierun.Lit("<nil>")

var nilParenString = moxierun.Lit("(nil)")

var nilString = moxierun.Lit("nil")

var mapString = moxierun.Lit("map[")

var percentBangString = moxierun.Lit("%!")

var missingString = moxierun.Lit("(MISSING)")

var badIndexString = moxierun.Lit("(BADINDEX)")

var panicString = moxierun.Lit("(PANIC=")

var extraString = moxierun.Lit("%!(EXTRA ")

var badWidthString = moxierun.Lit("%!(BADWIDTH)")

var badPrecString = moxierun.Lit("%!(BADPREC)")

var noVerbString = moxierun.Lit("%!(NOVERB)")

type State interface {
	Write(b []byte) (n int32, err error)
	Width() (wid int32, ok bool)
	Precision() (prec int32, ok bool)
	Flag(c int32) bool
}

type Formatter interface {
	Format(f State, verb rune)
}

type Stringer interface {
	String() string
}

type GoStringer interface {
	GoString() []byte
}

func FormatString(state State, verb rune) (ret []byte) {

	b := make([]byte, 0, 16)
	_ = b
	b = moxierun.Push(b, '%')
	for _, c := range moxierun.Lit(" +-#0") {
		_ = c

		if state.Flag(int32(c)) {

			b = moxierun.Push(b, byte(c))
		}
	}
	if w, ok := state.Width(); ok {
		b = strconv.AppendInt(b, int64(w), 10)
	}
	if p, ok := state.Precision(); ok {
		b = moxierun.Push(b, '.')
		b = strconv.AppendInt(b, int64(p), 10)
	}
	b = utf8.AppendRune(b, verb)
	return []byte([]byte(b))
}

func growBuf(buf []byte, n int32) (out []byte) {
	if int32(len(buf))+n <= int32(cap(buf)) {
		return []byte(buf)
	}
	var need int32 = (int32(len(buf)) + n) * 2
	_ = need
	if need < 64 {
		need = 64
	}
	nb := make([]byte, 0, need)
	_ = nb

	nb = moxierun.Resize(nb, int32(len(buf)))
	copy(nb, buf)
	return []byte(nb)
}

func bufWrite(buf []byte, p []byte) (out []byte) {
	out = growBuf(buf, int32(len(p)))
	return []byte(moxierun.Push(out, p...))
}

func bufWriteString(buf []byte, s []byte) (out []byte) {
	out = growBuf(buf, int32(len(s)))
	return []byte(moxierun.Push(out, s...))
}

func bufWriteByte(buf []byte, c byte) (out []byte) {
	out = growBuf(buf, 1)
	return []byte(moxierun.Push(out, c))
}

func bufWriteRune(buf []byte, r rune) (out []byte) {
	return []byte(utf8.AppendRune(buf, r))
}

type pp struct {
	buf         []byte
	arg         Stringer
	fmt         fmt
	reordered   bool
	goodArgNum  bool
	erroring    bool
	wrapErrs    bool
	wrappedErrs []int32
}

func newPrinter() (ret *pp) {
	p := &pp{fmt: fmt{intbuf: make([]byte, 68)}}
	_ = p
	p.fmt.init(&p.buf)
	return p
}

func (p *pp) free() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).free called on nil"))
	}
}

func (p *pp) Width() (wid int32, ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).Width called on nil"))
	}
	return p.fmt.wid, p.fmt.widPresent
}

func (p *pp) Precision() (prec int32, ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).Precision called on nil"))
	}
	return p.fmt.prec, p.fmt.precPresent
}

func (p *pp) Flag(b int32) (okay bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).Flag called on nil"))
	}
	switch b {
	case '-':
		return p.fmt.minus
	case '+':
		return p.fmt.plus || p.fmt.plusV
	case '#':
		return p.fmt.sharp || p.fmt.sharpV
	case ' ':
		return p.fmt.space
	case '0':
		return p.fmt.zero
	}
	return false
}

func (p *pp) Write(b []byte) (ret int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).Write called on nil"))
	}
	p.buf = bufWrite(p.buf, b)
	return int32(len(b)), nil
}

func (p *pp) WriteString(s []byte) (ret int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).WriteString called on nil"))
	}
	p.buf = bufWriteString(p.buf, s)
	return int32(len(s)), nil
}

func Fprintf(w io.Writer, format []byte, a ...Stringer) (n int32, err error) {
	p := newPrinter()
	_ = p
	p.doPrintf(format, a)
	n, err = w.Write(p.buf)
	p.free()
	return n, err
}

func Printf(format []byte, a ...Stringer) (n int32, err error) {
	return Fprintf(os.Stdout, format, a...)
}

func Sprintf(format []byte, a ...Stringer) (ret []byte) {
	p := newPrinter()
	_ = p
	p.doPrintf(format, a)
	s := copyBuf(p.buf)
	_ = s
	p.free()
	return []byte(s)
}

func Appendf(b []byte, format []byte, a ...Stringer) (ret []byte) {
	p := newPrinter()
	_ = p
	p.doPrintf(format, a)
	b = moxierun.Push(b, p.buf...)
	p.free()
	return []byte(b)
}

func Fprint(w io.Writer, a ...Stringer) (n int32, err error) {
	p := newPrinter()
	_ = p
	p.doPrint(a)
	n, err = w.Write(p.buf)
	p.free()
	return n, err
}

func Print(a ...Stringer) (n int32, err error) {
	return Fprint(os.Stdout, a...)
}

func Sprint(a ...Stringer) (ret []byte) {
	p := newPrinter()
	_ = p
	p.doPrint(a)
	s := copyBuf(p.buf)
	_ = s
	p.free()
	return []byte(s)
}

func Append(b []byte, a ...Stringer) (ret []byte) {
	p := newPrinter()
	_ = p
	p.doPrint(a)
	b = moxierun.Push(b, p.buf...)
	p.free()
	return []byte(b)
}

func Fprintln(w io.Writer, a ...Stringer) (n int32, err error) {
	p := newPrinter()
	_ = p
	p.doPrintln(a)
	n, err = w.Write(p.buf)
	p.free()
	return n, err
}

func Println(a ...Stringer) (n int32, err error) {
	return Fprintln(os.Stdout, a...)
}

func Sprintln(a ...Stringer) (ret []byte) {
	p := newPrinter()
	_ = p
	p.doPrintln(a)
	s := copyBuf(p.buf)
	_ = s
	p.free()
	return []byte(s)
}

func copyBuf(b []byte) (ret []byte) {
	if int32(len(b)) == 0 {
		return nil
	}
	c := make([]byte, int32(len(b)))
	_ = c
	copy(c, b)
	return []byte(c)
}

func Appendln(b []byte, a ...Stringer) (ret []byte) {
	p := newPrinter()
	_ = p
	p.doPrintln(a)
	b = moxierun.Push(b, p.buf...)
	p.free()
	return []byte(b)
}

func tooLarge(x int32) (okay bool) {
	var limit int32 = 1e6
	_ = limit
	return x > limit || x < -limit
}

func parsenum(s []byte, start int32, end int32) (num int32, isnum bool, newi int32) {
	if start >= end {
		return 0, false, end
	}
	for newi = start; newi < end && '0' <= s[newi] && s[newi] <= '9'; newi++ {
		if tooLarge(num) {
			return 0, false, end
		}
		num = num*10 + int32(s[newi]-'0')
		isnum = true
	}
	return num, isnum, newi
}

func (p *pp) unknownType(v Stringer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).unknownType called on nil"))
	}
	p.buf = bufWriteByte(p.buf, '?')
}

func (p *pp) badVerb(verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).badVerb called on nil"))
	}
	p.erroring = true
	p.buf = bufWriteString(p.buf, percentBangString)
	p.buf = bufWriteRune(p.buf, verb)
	p.buf = bufWriteByte(p.buf, '(')
	switch {
	case p.arg != nil:
		p.buf = bufWriteString(p.buf, moxierun.Lit("?"))
		p.buf = bufWriteByte(p.buf, '=')
		p.printArg(p.arg, 'v')
	default:
		p.buf = bufWriteString(p.buf, nilAngleString)
	}
	p.buf = bufWriteByte(p.buf, ')')
	p.erroring = false
}

func (p *pp) fmtBool(v bool, verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).fmtBool called on nil"))
	}
	switch verb {
	case 't', 'v':
		p.fmt.fmtBoolean(v)
	default:
		p.badVerb(verb)
	}
}

func (p *pp) fmt0x64(v uint64, leading0x bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).fmt0x64 called on nil"))
	}
	sharp := p.fmt.sharp
	_ = sharp
	p.fmt.sharp = leading0x
	p.fmt.fmtInteger(v, 16, unsigned, 'v', ldigits)
	p.fmt.sharp = sharp
}

func (p *pp) fmtInteger(v uint64, isSigned bool, verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).fmtInteger called on nil"))
	}
	switch verb {
	case 'v':
		if p.fmt.sharpV && !isSigned {
			p.fmt0x64(v, true)
		} else {
			p.fmt.fmtInteger(v, 10, isSigned, verb, ldigits)
		}
	case 'd':
		p.fmt.fmtInteger(v, 10, isSigned, verb, ldigits)
	case 'b':
		p.fmt.fmtInteger(v, 2, isSigned, verb, ldigits)
	case 'o', 'O':
		p.fmt.fmtInteger(v, 8, isSigned, verb, ldigits)
	case 'x':
		p.fmt.fmtInteger(v, 16, isSigned, verb, ldigits)
	case 'X':
		p.fmt.fmtInteger(v, 16, isSigned, verb, udigits)
	case 'c':
		p.fmt.fmtC(v)
	case 'q':
		p.fmt.fmtQc(v)
	case 'U':
		p.fmt.fmtUnicode(v)
	default:
		p.badVerb(verb)
	}
}

func (p *pp) fmtFloat(v float64, size int32, verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).fmtFloat called on nil"))
	}
	switch verb {
	case 'v':
		p.fmt.fmtFloat(v, size, 'g', -1)
	case 'b', 'g', 'G', 'x', 'X':
		p.fmt.fmtFloat(v, size, verb, -1)
	case 'f', 'e', 'E':
		p.fmt.fmtFloat(v, size, verb, 6)
	case 'F':
		p.fmt.fmtFloat(v, size, 'f', 6)
	default:
		p.badVerb(verb)
	}
}

func (p *pp) fmtComplex(re float64, im float64, size int32, verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).fmtComplex called on nil"))
	}
	moxierun.Fatal(moxierun.Lit("moxie: complex numbers not supported"))
}

func (p *pp) fmtString(v []byte, verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).fmtString called on nil"))
	}
	switch verb {
	case 'v':
		if p.fmt.sharpV {
			p.fmt.fmtQ(v)
		} else {
			p.fmt.fmtS(v)
		}
	case 's':
		p.fmt.fmtS(v)
	case 'x':
		p.fmt.fmtSx(v, ldigits)
	case 'X':
		p.fmt.fmtSx(v, udigits)
	case 'q':
		p.fmt.fmtQ(v)
	default:
		p.badVerb(verb)
	}
}

func (p *pp) fmtBytes(v []byte, verb rune, typeString []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).fmtBytes called on nil"))
	}
	switch verb {
	case 'v':
		if p.fmt.sharpV {
			p.fmt.fmtQ(v)
			return
		}
		p.fmt.fmtBs(v)
	case 's':
		p.fmt.fmtBs(v)
	case 'x':
		p.fmt.fmtSx(v, ldigits)
	case 'X':
		p.fmt.fmtSx(v, udigits)
	case 'q':
		p.fmt.fmtQ(v)
	default:
		p.badVerb(verb)
	}
}

func (p *pp) handleMethods(verb rune) (handled bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).handleMethods called on nil"))
	}
	if p.erroring {
		return
	}
	if verb == 'w' {

		_, ok := p.arg.(error)
		_ = ok
		if !ok || !p.wrapErrs {
			p.badVerb(verb)
			return true
		}

		verb = 'v'
	}

	if formatter, ok := p.arg.(Formatter); ok {
		handled = true
		formatter.Format(p, verb)
		return
	}

	if p.fmt.sharpV {
		if stringer, ok := p.arg.(GoStringer); ok {
			handled = true

			p.fmt.fmtS(stringer.GoString())
			return
		}
	} else {

		switch verb {
		case 'v', 's', 'x', 'X', 'q':

			switch v := p.arg.(type) {
			case error:
				handled = true
				p.fmtString(v.Error(), verb)
				return
			case Stringer:
				handled = true
				p.fmtString(v.String(), verb)
				return
			}
		}
	}
	return false
}

func (p *pp) printArg(arg Stringer, verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).printArg called on nil"))
	}
	p.arg = arg
	if arg == nil {
		switch verb {
		case 'T', 'v':
			p.fmt.padString(nilAngleString)
		default:
			p.badVerb(verb)
		}
		return
	}

	switch verb {
	case 'T':
		p.fmt.fmtS(moxierun.Lit("?"))
		return
	case 'p':
		p.fmt.fmtS(moxierun.Lit("(pointer)"))
		return
	}

	switch na := arg.(type) {

	}

	switch na := arg.(type) {

	}

	switch f := arg.(type) {

	case []byte:
		p.fmtBytes(f, verb, moxierun.Lit("[]byte"))
	default:

		if !p.handleMethods(verb) {
			p.unknownType(f)
		}
	}
}

func intFromArg(a []Stringer, argNum int32) (num int32, isInt bool, newArgNum int32) {
	newArgNum = argNum
	if argNum < int32(len(a)) {
		num, isInt = a[argNum].(int32)
		newArgNum = argNum + 1
		if tooLarge(num) {
			num = 0
			isInt = false
		}
	}
	return num, isInt, newArgNum
}

func parseArgNumber(format []byte) (index int32, wid int32, ok bool) {

	if int32(len(format)) < 3 {
		return 0, 1, false
	}

	for i := int32(1); i < int32(len(format)); i++ {
		if format[i] == ']' {
			width, numOk, newi := parsenum(format, 1, i)
			_ = width
			_ = numOk
			_ = newi
			if !numOk || newi != i {
				return 0, i + 1, false
			}
			return width - 1, i + 1, true
		}
	}
	return 0, 1, false
}

func (p *pp) argNumber(argNum int32, format []byte, i int32, numArgs int32) (newArgNum int32, newi int32, found bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).argNumber called on nil"))
	}
	if int32(len(format)) <= i || format[i] != '[' {
		return argNum, i, false
	}
	p.reordered = true
	index, wid, ok := parseArgNumber(moxierun.Reslice(format, int32(i), int32(len(format))))
	_ = index
	_ = wid
	_ = ok
	if ok && 0 <= index && index < numArgs {
		return index, i + wid, true
	}
	p.goodArgNum = false
	return argNum, i + wid, ok
}

func (p *pp) badArgNum(verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).badArgNum called on nil"))
	}
	p.buf = bufWriteString(p.buf, percentBangString)
	p.buf = bufWriteRune(p.buf, verb)
	p.buf = bufWriteString(p.buf, badIndexString)
}

func (p *pp) missingArg(verb rune) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).missingArg called on nil"))
	}
	p.buf = bufWriteString(p.buf, percentBangString)
	p.buf = bufWriteRune(p.buf, verb)
	p.buf = bufWriteString(p.buf, missingString)
}

func (p *pp) doPrintf(format []byte, a []Stringer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).doPrintf called on nil"))
	}
	var end int32 = int32(len(format))
	_ = end
	var argNum int32 = 0
	_ = argNum
	afterIndex := false
	_ = afterIndex
	p.reordered = false
	var lasti int32
	_ = lasti
	var c byte
	_ = c
	var verb rune
	_ = verb
	var size int32
	_ = size
formatLoop:
	for i := int32(0); i < end; {
		p.goodArgNum = true
		lasti = i
		for i < end && format[i] != '%' {
			i++
		}
		if i > lasti {
			p.buf = bufWriteString(p.buf, moxierun.Reslice(format, int32(lasti), int32(i)))
		}
		if i >= end {

			break
		}

		i++

		p.fmt.clearflags()
	simpleFormat:
		for ; i < end; i++ {
			c = format[i]
			switch c {
			case '#':
				p.fmt.sharp = true
			case '0':
				p.fmt.zero = true
			case '+':
				p.fmt.plus = true
			case '-':
				p.fmt.minus = true
			case ' ':
				p.fmt.space = true
			default:

				if 'a' <= c && c <= 'z' && argNum < int32(len(a)) {
					switch c {
					case 'w':
						p.wrappedErrs = moxierun.Push(p.wrappedErrs, argNum)
						p.fmt.sharpV = p.fmt.sharp
						p.fmt.sharp = false
						p.fmt.plusV = p.fmt.plus
						p.fmt.plus = false
					case 'v':

						p.fmt.sharpV = p.fmt.sharp
						p.fmt.sharp = false

						p.fmt.plusV = p.fmt.plus
						p.fmt.plus = false
					}
					p.printArg(a[argNum], rune(c))
					argNum++
					i++
					continue formatLoop
				}

				break simpleFormat
			}
		}

		argNum, i, afterIndex = p.argNumber(argNum, format, i, int32(len(a)))

		if i < end && format[i] == '*' {
			i++
			p.fmt.wid, p.fmt.widPresent, argNum = intFromArg(a, argNum)
			if !p.fmt.widPresent {
				p.buf = bufWriteString(p.buf, badWidthString)
			}

			if p.fmt.wid < 0 {
				p.fmt.wid = -p.fmt.wid
				p.fmt.minus = true
				p.fmt.zero = false
			}
			afterIndex = false
		} else {
			p.fmt.wid, p.fmt.widPresent, i = parsenum(format, i, end)
			if afterIndex && p.fmt.widPresent {

				p.goodArgNum = false
			}
		}

		if i+1 < end && format[i] == '.' {
			i++
			if afterIndex {

				p.goodArgNum = false
			}
			argNum, i, afterIndex = p.argNumber(argNum, format, i, int32(len(a)))
			if i < end && format[i] == '*' {
				i++
				p.fmt.prec, p.fmt.precPresent, argNum = intFromArg(a, argNum)

				if p.fmt.prec < 0 {
					p.fmt.prec = 0
					p.fmt.precPresent = false
				}
				if !p.fmt.precPresent {
					p.buf = bufWriteString(p.buf, badPrecString)
				}
				afterIndex = false
			} else {
				p.fmt.prec, p.fmt.precPresent, i = parsenum(format, i, end)
				if !p.fmt.precPresent {
					p.fmt.prec = 0
					p.fmt.precPresent = true
				}
			}
		}
		if !afterIndex {
			argNum, i, afterIndex = p.argNumber(argNum, format, i, int32(len(a)))
		}
		if i >= end {
			p.buf = bufWriteString(p.buf, noVerbString)
			break
		}
		verb, size = rune(format[i]), 1
		if verb >= rune(utf8.RuneSelf) {
			verb, size = utf8.DecodeRuneInString(moxierun.Reslice(format, int32(i), int32(len(format))))
		}
		i += size
		switch {
		case verb == '%':
			p.buf = bufWriteByte(p.buf, '%')
		case !p.goodArgNum:
			p.badArgNum(verb)
		case argNum >= int32(len(a)):
			p.missingArg(verb)
		case verb == 'w':
			p.wrappedErrs = moxierun.Push(p.wrappedErrs, argNum)
			p.fmt.sharpV = p.fmt.sharp
			p.fmt.sharp = false
			p.fmt.plusV = p.fmt.plus
			p.fmt.plus = false
			p.printArg(a[argNum], verb)
			argNum++
		case verb == 'v':

			p.fmt.sharpV = p.fmt.sharp
			p.fmt.sharp = false

			p.fmt.plusV = p.fmt.plus
			p.fmt.plus = false
			p.printArg(a[argNum], verb)
			argNum++
		default:
			p.printArg(a[argNum], verb)
			argNum++
		}
	}

	if !p.reordered && argNum < int32(len(a)) {
		p.fmt.clearflags()
		p.buf = bufWriteString(p.buf, extraString)
		for __moxie_i, arg := range moxierun.Reslice(a, int32(argNum), int32(len(a))) {
			_ = __moxie_i
			_ = arg
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				p.buf = bufWriteString(p.buf, commaSpaceString)
			}
			if arg == nil {
				p.buf = bufWriteString(p.buf, nilAngleString)
			} else {
				p.buf = bufWriteString(p.buf, moxierun.Lit("?"))
				p.buf = bufWriteByte(p.buf, '=')
				p.printArg(arg, 'v')
			}
		}
		p.buf = bufWriteByte(p.buf, ')')
	}
}

func (p *pp) doPrint(a []Stringer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).doPrint called on nil"))
	}
	prevString := false
	_ = prevString
	var isString bool
	_ = isString
	for __moxie_i, arg := range a {
		_ = __moxie_i
		_ = arg
		var argNum int32 = int32(__moxie_i)
		_ = argNum
		_, isString = arg.([]byte)

		if argNum > 0 && !isString && !prevString {
			p.buf = bufWriteByte(p.buf, ' ')
		}
		p.printArg(arg, 'v')
		prevString = isString
	}
}

func (p *pp) doPrintln(a []Stringer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*pp).doPrintln called on nil"))
	}
	for __moxie_i, arg := range a {
		_ = __moxie_i
		_ = arg
		var argNum int32 = int32(__moxie_i)
		_ = argNum
		if argNum > 0 {
			p.buf = bufWriteByte(p.buf, ' ')
		}
		p.printArg(arg, 'v')
	}
	p.buf = bufWriteByte(p.buf, '\n')
}

//mxtogo:generated stringer
func (v pp) String() string {
	return string(moxierun.Render(v))
}
