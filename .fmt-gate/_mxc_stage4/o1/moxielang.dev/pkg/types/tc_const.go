package types

import (
	"moxieout/moxierun"
	"moxieout/strconv"

	"moxieout/moxielang.dev/pkg/mxexact"
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
)

func EvalBasicLitLocal(e *syntax.BasicLit) (c ConstVal) {
	switch e.Kind {
	case token.IntLit:

		return intConst(uint64(ParseIntLocal([]byte(e.Value))))
	case token.FloatLit:
		f := parseFloatLocal([]byte(e.Value))
		return func() ConstVal {
			__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: f, Lit: []byte(e.Value), Exact: ExactFloatText([]byte(e.Value))})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.StringLit:
		s := []byte(interpStringLocal([]byte(e.Value)))
		return func() ConstVal {
			__moxie_recv := (&ConstStr{Kind: ConstStrKind, S: []byte(s)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.RuneLit:
		s := []byte(interpStringLocal([]byte(e.Value)))
		if int32(len(s)) > 0 {
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: int64(decodeFirstRune([]byte(s)))})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	return nil
}

func ParseIntLocal(s []byte) (n int64) {
	if int32(len(s)) == 0 {
		return 0
	}
	neg := false
	_ = neg
	var i int32 = 0
	_ = i
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	base := int64(10)
	_ = base
	if i < int32(len(s))-1 && s[i] == '0' {
		c := s[i+1]
		_ = c
		if c == 'x' || c == 'X' {
			base = 16
			i += 2
		} else if c == 'o' || c == 'O' {
			base = 8
			i += 2
		} else if c == 'b' || c == 'B' {
			base = 2
			i += 2
		} else if c >= '0' && c <= '7' {
			base = 8
			i += 1
		}
	}
	for ; i < int32(len(s)); i++ {
		ch := s[i]
		_ = ch
		if ch == '_' {
			continue
		}
		var d int64
		_ = d
		if ch >= '0' && ch <= '9' {
			d = int64(ch - '0')
		} else if ch >= 'a' && ch <= 'f' {
			d = int64(ch-'a') + 10
		} else if ch >= 'A' && ch <= 'F' {
			d = int64(ch-'A') + 10
		} else {
			break
		}
		n = n*base + d
	}
	if neg {
		return -n
	}
	return n
}

func parseFloatLocal(s []byte) (f float64) {
	v, err := strconv.ParseFloat([]byte(s), 64)
	_ = v
	_ = err
	if err != nil {
		return 0.0
	}
	return v
}

func interpStringLocal(s []byte) (sv []byte) {
	if int32(len(s)) < 2 {
		return []byte(s)
	}
	if s[0] == '`' {
		return []byte(s[1 : int32(len(s))-1])
	}
	quote := s[0]
	_ = quote
	if quote != '"' && quote != '\'' {
		return []byte(s)
	}
	s = []byte(s[1 : int32(len(s))-1])
	hasEsc := false
	_ = hasEsc
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == '\\' {
			hasEsc = true
			break
		}
	}
	if !hasEsc {
		return []byte(s)
	}
	var buf bufList
	_ = buf
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] != '\\' {
			buf.add(s[i])
			continue
		}
		i++
		if i >= int32(len(s)) {
			break
		}
		switch s[i] {
		case 'n':
			buf.add('\n')
		case 't':
			buf.add('\t')
		case 'r':
			buf.add('\r')
		case '\\':
			buf.add('\\')
		case '\'':
			buf.add('\'')
		case '"':
			buf.add('"')
		case '0':
			buf.add(0)
		case 'a':
			buf.add('\a')
		case 'b':
			buf.add('\b')
		case 'f':
			buf.add('\f')
		case 'v':
			buf.add('\v')
		case 'x':
			if i+2 < int32(len(s)) {
				h := hexDigit(s[i+1])*16 + hexDigit(s[i+2])
				_ = h
				buf.add(byte(h))
				i += 2
			}
		case 'u':
			if i+4 < int32(len(s)) {
				r := rune(hexDigit(s[i+1]))*4096 + rune(hexDigit(s[i+2]))*256 + rune(hexDigit(s[i+3]))*16 + rune(hexDigit(s[i+4]))
				_ = r
				buf = appendRuneUTF8(buf, r)
				i += 4
			}
		case 'U':
			if i+8 < int32(len(s)) {
				var r rune
				_ = r
				for j := int32(1); j <= 8; j++ {
					r = r*16 + rune(hexDigit(s[i+j]))
				}
				buf = appendRuneUTF8(buf, r)
				i += 8
			}
		default:
			if s[i] >= '0' && s[i] <= '7' {
				v := int32(s[i] - '0')
				_ = v
				if i+1 < int32(len(s)) && s[i+1] >= '0' && s[i+1] <= '7' {
					v = v*8 + int32(s[i+1]-'0')
					i++
					if i+1 < int32(len(s)) && s[i+1] >= '0' && s[i+1] <= '7' {
						v = v*8 + int32(s[i+1]-'0')
						i++
					}
				}
				buf.add(byte(v))
			} else {
				buf.add(s[i])
			}
		}
	}
	return buf
}

func hexDigit(c byte) (n int32) {
	if c >= '0' && c <= '9' {
		return int32(c - '0')
	}
	if c >= 'a' && c <= 'f' {
		return int32(c-'a') + 10
	}
	if c >= 'A' && c <= 'F' {
		return int32(c-'A') + 10
	}
	return 0
}

type bufList []byte

func (l *bufList) add(v byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*bufList).add called on nil"))
	}
	growBufList(&(*l), v)
}

func appendRuneUTF8(buf []byte, r rune) (buf2 []byte) {
	if r < 0x80 {
		growU8s(&buf, byte(r))
		return []byte(buf)
	}
	if r < 0x800 {
		growU8s(&buf, byte(0xC0|(r>>6)))
		growU8s(&buf, byte(0x80|(r&0x3F)))
		return []byte(buf)
	}
	if r < 0x10000 {
		growU8s(&buf, byte(0xE0|(r>>12)))
		growU8s(&buf, byte(0x80|((r>>6)&0x3F)))
		growU8s(&buf, byte(0x80|(r&0x3F)))
		return []byte(buf)
	}
	growU8s(&buf, byte(0xF0|(r>>18)))
	growU8s(&buf, byte(0x80|((r>>12)&0x3F)))
	growU8s(&buf, byte(0x80|((r>>6)&0x3F)))
	growU8s(&buf, byte(0x80|(r&0x3F)))
	return []byte(buf)
}

func EvalUnaryLocal(op token.Operator, x ConstVal) (c ConstVal) {
	switch op {
	case token.Add:
		return x
	case token.Sub:
		if ci := AsConstInt(x); ci != nil {
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: -ci.V})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if cf := AsConstFloat(x); cf != nil {
			neg := moxierun.Lit("")
			_ = neg
			if int32(len(cf.Lit)) != 0 {
				neg = moxierun.Concat(moxierun.Lit("-"), []byte(cf.Lit))
			}
			r := floatExact(cf.Const())
			_ = r
			if r == nil {
				return func() ConstVal {
					__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: -cf.V, Lit: neg})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			nr := r.Negated()
			_ = nr
			return func() ConstVal {
				__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: nr.Float64(), Lit: neg, Exact: &nr})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.Xor:
		if ci := AsConstInt(x); ci != nil {
			if ci.Unsigned {
				return intConst(^uint64(ci.V))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: ^ci.V})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.Not:
		if cb := AsConstBool(x); cb != nil {
			return func() ConstVal {
				__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: !cb.V})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	}
	return nil
}

func cvUnsigned(v ConstVal) (ok bool) {
	if ci := AsConstInt(v); ci != nil {
		return ci.Unsigned
	}
	return false
}

func cvUint(v ConstVal) (u uint64) { return uint64(cvInt(v)) }

func intConst(v uint64) (c ConstVal) {
	if v > 1<<63-1 {
		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: int64(v), Unsigned: true})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	return func() ConstVal {
		__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: int64(v)})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func unsignedFold(x ConstVal, y ConstVal) (ok bool) {
	return cvUnsigned(x) || cvUnsigned(y)
}

type overflowState struct {
	msg []byte
}

var overflow overflowState

func (o *overflowState) hold(msg []byte) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*overflowState).hold called on nil"))
	}
	o.msg = []byte(msg)
}

func (o *overflowState) take() (msg []byte) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*overflowState).take called on nil"))
	}
	msg = []byte(o.msg)
	o.msg = moxierun.Lit("")
	return
}

func EvalBinaryChecked(op token.Operator, x ConstVal, y ConstVal) (r ConstVal, err []byte) {
	overflow.take()
	r = EvalBinaryLocal(op, x, y)
	err = []byte(overflow.take())
	return r, err
}

func floatExact(v ConstVal) (r *mxexact.Rat) {
	if cf := AsConstFloat(v); cf != nil {
		if cf.Exact != nil {
			return cf.Exact
		}
		fq, ok := mxexact.RatFromF64(cf.V)
		_ = fq
		_ = ok
		if !ok {
			return nil
		}
		return &fq
	}
	if ci := AsConstInt(v); ci != nil {

		if ci.Exact != nil {
			iq := mxexact.FromInt(ci.Exact)
			_ = iq
			return &iq
		}
		if ci.Unsigned && ci.V < 0 {
			uq := mxexact.RatFromU64(uint64(ci.V))
			_ = uq
			return &uq
		}
		sq := mxexact.RatFromI64(ci.V)
		_ = sq
		return &sq
	}
	return nil
}

func floatConstOf(v ConstVal) (c ConstVal) {
	r := floatExact(v)
	_ = r
	if r == nil {
		return func() ConstVal {
			__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: cvFloat(v)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	return func() ConstVal {
		__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: r.Float64(), Exact: r})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func floatOp(op token.Operator, x ConstVal, y ConstVal) (c ConstVal) {
	xr := floatExact(x)
	_ = xr
	yr := floatExact(y)
	_ = yr
	if xr == nil || yr == nil {
		xf := cvFloat(x)
		_ = xf
		yf := cvFloat(y)
		_ = yf
		switch op {
		case token.Add:
			return func() ConstVal {
				__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: xf + yf})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		case token.Sub:
			return func() ConstVal {
				__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: xf - yf})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		case token.Mul:
			return func() ConstVal {
				__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: xf * yf})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		case token.Div:
			if yf == 0.0 {
				return func() ConstVal {
					__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: 0.0})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			return func() ConstVal {
				__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: xf / yf})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		return nil
	}
	switch op {
	case token.Add:
		r := xr.Add(yr)
		return func() ConstVal {
			__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: r.Float64(), Exact: &r})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Sub:
		r := xr.Sub(yr)
		return func() ConstVal {
			__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: r.Float64(), Exact: &r})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Mul:
		r := xr.Mul(yr)
		return func() ConstVal {
			__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: r.Float64(), Exact: &r})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Div:
		if yr.Sign() == 0 {
			return func() ConstVal {
				__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: 0.0})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		r := xr.Quo(yr)
		return func() ConstVal {
			__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: r.Float64(), Exact: &r})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	return nil
}

func floatCompare(x ConstVal, y ConstVal) (cmp int32) {
	xr := floatExact(x)
	_ = xr
	yr := floatExact(y)
	_ = yr
	if xr == nil || yr == nil {
		xf := cvFloat(x)
		_ = xf
		yf := cvFloat(y)
		_ = yf
		if xf < yf {
			return -1
		}
		if xf > yf {
			return 1
		}
		return 0
	}
	return xr.Cmp(yr)
}

func ExactFloatText(s []byte) (r *mxexact.Rat) {
	if r = hexFloatRat([]byte(s)); r != nil {
		return r
	}
	q, ok := mxexact.ParseRat([]byte(s))
	_ = q
	_ = ok
	if !ok {
		return nil
	}
	return &q
}

func hexFloatRat(s []byte) (r *mxexact.Rat) {
	var i int32 = 0
	_ = i
	neg := false
	_ = neg
	if int32(len(s)) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		i = 1
	}
	if i+2 > int32(len(s)) || s[i] != '0' || (s[i+1] != 'x' && s[i+1] != 'X') {
		return nil
	}
	i += 2
	digits := []byte{}
	_ = digits
	frac := int32(0)
	_ = frac
	seenDot := false
	_ = seenDot
	for i < int32(len(s)) {
		c := s[i]
		_ = c
		if c == '.' {
			seenDot = true
			i++
			continue
		}
		if c == 'p' || c == 'P' {
			break
		}
		if !isHexDigit(c) {
			return nil
		}
		growU8s(&digits, c)
		if seenDot {
			frac++
		}
		i++
	}
	if int32(len(digits)) == 0 {
		return nil
	}
	exp := int32(0)
	_ = exp
	if i < int32(len(s)) && (s[i] == 'p' || s[i] == 'P') {
		exp = decTextInt32([]byte(s[i+1:]))
	}
	num, ok := mxexact.ParseInt(digits, 16)
	_ = num
	_ = ok
	if !ok {
		return nil
	}
	shift := exp - 4*frac
	_ = shift
	var q mxexact.Rat
	_ = q
	if shift >= 0 {
		num = num.Lsh(uint32(shift))
		q = mxexact.FromInt(&num)
	} else {
		den := mxexact.FromU64(1)
		_ = den
		den = den.Lsh(uint32(-shift))
		q = mxexact.FromFrac(&num, &den)
	}
	if neg {
		q = q.Negated()
	}
	return &q
}

func isHexDigit(c byte) (ok bool) {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func decTextInt32(s []byte) (n int32) {
	var i int32 = 0
	_ = i
	neg := false
	_ = neg
	if i < int32(len(s)) && (s[i] == '-' || s[i] == '+') {
		neg = s[i] == '-'
		i++
	}
	for i < int32(len(s)) {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int32(c-'0')
		i++
	}
	if neg {
		return -n
	}
	return
}

func intNeedsBig(v ConstVal) (ok bool) {
	if ci := AsConstInt(v); ci != nil {
		return ci.Exact != nil
	}
	return false
}

func intExact(v ConstVal) (x *mxexact.Int) {
	ci := AsConstInt(v)
	_ = ci
	isInt := ci != nil
	_ = isInt
	if !isInt || ci == nil {
		z := mxexact.Int{}
		_ = z
		return &z
	}
	if ci.Exact != nil {
		return ci.Exact
	}
	var r mxexact.Int
	_ = r
	if ci.Unsigned && ci.V < 0 {
		r = mxexact.FromU64(uint64(ci.V))
		return &r
	}
	r = mxexact.FromI64(ci.V)
	return &r
}

func intConstBig(x *mxexact.Int) (c ConstVal) {
	if x == nil {
		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	if x.IsI64() {
		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: x.I64()})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	lo := x.U64()
	_ = lo
	if x.Sign() >= 0 && x.IsU64() {
		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: int64(lo), Unsigned: true})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}

	return func() ConstVal {
		__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: int64(lo), Unsigned: true, Exact: x})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func intFoldBig(op token.Operator, x ConstVal, y ConstVal) (c ConstVal) {
	xi := intExact(x)
	_ = xi
	yi := intExact(y)
	_ = yi
	var r mxexact.Int
	_ = r
	switch op {
	case token.Add:
		r = xi.Add(yi)
	case token.Sub:
		r = xi.Sub(yi)
	case token.Mul:
		r = xi.Mul(yi)
	case token.Div:
		if yi.IsZero() {
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		r = xi.Quo(yi)
	case token.Rem:
		if yi.IsZero() {
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		r = xi.Rem(yi)
	case token.And:
		r = xi.And(yi)
	case token.Or:
		r = xi.Or(yi)
	case token.Xor:
		r = xi.Xor(yi)
	case token.AndNot:
		r = xi.AndNot(yi)
	case token.Shl:
		sh := yi.I64()
		if sh < 0 || sh > 512 {
			return nil
		}
		r = xi.Lsh(uint32(sh))
	case token.Shr:
		sh := yi.I64()
		if sh < 0 {
			return nil
		}
		if sh > 512 {
			if xi.Sign() < 0 {
				return func() ConstVal {
					__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: -1})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		r = xi.Rsh(uint32(sh))
	default:
		return nil
	}
	return intConstBig(&r)
}

func EvalBinaryLocal(op token.Operator, x ConstVal, y ConstVal) (c ConstVal) {

	if AsConstFloat(x) != nil {
		if AsConstInt(y) != nil {
			y = floatConstOf(y)
		}
	} else if AsConstFloat(y) != nil {
		if AsConstInt(x) != nil {
			x = floatConstOf(x)
		}
	}

	if AsConstInt(x) != nil {
		if AsConstInt(y) != nil {
			if intNeedsBig(x) || intNeedsBig(y) || op == token.Shl {
				if r := intFoldBig(op, x, y); r != nil {
					return r
				}
			}
		}
	}
	switch op {
	case token.Add:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				return intConst(uint64(xi.V) + cvUint(y))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V + cvInt(y)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if xf := AsConstFloat(x); xf != nil {
			return floatOp(op, xf.Const(), y)
		}

	case token.Sub:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				return intConst(uint64(xi.V) - cvUint(y))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V - cvInt(y)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if xf := AsConstFloat(x); xf != nil {
			return floatOp(op, xf.Const(), y)
		}
	case token.Mul:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				return intConst(uint64(xi.V) * cvUint(y))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V * cvInt(y)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if xf := AsConstFloat(x); xf != nil {
			return floatOp(op, xf.Const(), y)
		}
	case token.Div:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				du := cvUint(y)
				_ = du
				if du == 0 {
					return func() ConstVal {
						__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				}
				return intConst(uint64(xi.V) / du)
			}
			d := cvInt(y)
			_ = d
			if d == 0 {
				return func() ConstVal {
					__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V / d})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if xf := AsConstFloat(x); xf != nil {
			return floatOp(op, xf.Const(), y)
		}
	case token.Rem:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				du := cvUint(y)
				_ = du
				if du == 0 {
					return func() ConstVal {
						__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				}
				return intConst(uint64(xi.V) % du)
			}
			d := cvInt(y)
			_ = d
			if d == 0 {
				return func() ConstVal {
					__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V % d})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.And:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				return intConst(uint64(xi.V & cvInt(y)))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V & cvInt(y)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.Or:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				return intConst(uint64(xi.V | cvInt(y)))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V | cvInt(y)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if xs := AsConstStr(x); xs != nil {
			return func() ConstVal {
				__moxie_recv := (&ConstStr{Kind: ConstStrKind, S: moxierun.Concat([]byte(xs.S), []byte(cvStr(y)))})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.Xor:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				return intConst(uint64(xi.V ^ cvInt(y)))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V ^ cvInt(y)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.Shl:
		if xi := AsConstInt(x); xi != nil {
			shift := uint32(cvInt(y))
			_ = shift
			var uv uint64
			_ = uv
			if shift < 64 {
				uv = uint64(xi.V) << shift
			}
			if xi.Unsigned {
				return func() ConstVal {
					__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: int64(uv), Unsigned: true})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			if shift >= 64 && xi.V != 0 {

				return func() ConstVal {
					__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0, Unsigned: true})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			return intConst(uv)
		}
	case token.Shr:
		if xi := AsConstInt(x); xi != nil {
			shift := uint32(cvInt(y))
			_ = shift
			if xi.Unsigned {
				if shift >= 64 {
					return func() ConstVal {
						__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				}
				return intConst(uint64(xi.V) >> shift)
			}
			if shift >= 64 {
				if xi.V < 0 {
					return func() ConstVal {
						__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: -1})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				}
				return func() ConstVal {
					__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: 0})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V >> shift})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.AndNot:
		if xi := AsConstInt(x); xi != nil {
			if unsignedFold(x, y) {
				return intConst(uint64(xi.V &^ cvInt(y)))
			}
			return func() ConstVal {
				__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: xi.V &^ cvInt(y)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.Eql:
		return func() ConstVal {
			__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: constEqual(x, y)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Neq:
		return func() ConstVal {
			__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: !constEqual(x, y)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Lss:
		return func() ConstVal {
			__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: constLess(x, y)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Leq:
		return func() ConstVal {
			__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: constLess(x, y) || constEqual(x, y)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Gtr:
		return func() ConstVal {
			__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: constLess(y, x)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.Geq:
		return func() ConstVal {
			__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: constLess(y, x) || constEqual(x, y)})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case token.OrOr:
		xb := AsConstBool(x)
		xok := xb != nil
		yb := AsConstBool(y)
		yok := yb != nil
		if xok && yok {
			return func() ConstVal {
				__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: xb.V || yb.V})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case token.AndAnd:
		xb := AsConstBool(x)
		xok := xb != nil
		yb := AsConstBool(y)
		yok := yb != nil
		if xok && yok {
			return func() ConstVal {
				__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: xb.V && yb.V})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	}
	return nil
}

func constEqual(x ConstVal, y ConstVal) (eq bool) {
	if xi := AsConstInt(x); xi != nil {
		if AsConstFloat(y) == nil {
			if intNeedsBig(x) || intNeedsBig(y) {
				return func() int32 {
					__moxie_recv := intExact(x)
					_ = __moxie_recv
					return __moxie_recv.Cmp(intExact(y))
				}() == 0
			}
			if unsignedFold(x, y) {
				return uint64(xi.V) == cvUint(y)
			}
			return xi.V == cvInt(y)
		}
	}
	if AsConstFloat(x) != nil {
		return floatCompare(x, y) == 0
	}
	if xs := AsConstStr(x); xs != nil {
		return moxierun.BytesEqual([]byte(xs.S), []byte(cvStr(y)))
	}
	if xb := AsConstBool(x); xb != nil {
		if yb := AsConstBool(y); yb != nil {
			return xb.V == yb.V
		}
	}
	return false
}

func constLess(x ConstVal, y ConstVal) (lt bool) {
	if xi := AsConstInt(x); xi != nil {
		if AsConstFloat(y) == nil {
			if intNeedsBig(x) || intNeedsBig(y) {
				return func() int32 {
					__moxie_recv := intExact(x)
					_ = __moxie_recv
					return __moxie_recv.Cmp(intExact(y))
				}() < 0
			}
			if unsignedFold(x, y) {
				return uint64(xi.V) < cvUint(y)
			}
			return xi.V < cvInt(y)
		}
	}
	if AsConstFloat(x) != nil {
		return floatCompare(x, y) < 0
	}
	if xs := AsConstStr(x); xs != nil {
		return moxierun.BytesLess([]byte(xs.S), []byte(cvStr(y)))
	}
	return false
}

func ConvertConstLocal(v ConstVal, target Type) (c ConstVal) {
	b := AsBasic(SafeUnderlying(target))
	_ = b
	isBasic := b != nil
	_ = isBasic
	if !isBasic {
		return v
	}
	switch {
	case b.Info&IsInteger != 0:
		iv := cvInt(v)

		unsigned := false

		var exact *mxexact.Int
		if ci := AsConstInt(v); ci != nil {
			unsigned = ci.Unsigned
			exact = ci.Exact
		}

		if cf := AsConstFloat(v); cf != nil {
			if r := floatExact(cf.Const()); r != nil {
				iv = ratTruncInt64(r)
				unsigned = iv < 0 && r.Sign() > 0
			}
		}
		return MaskConstToBasic(func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: iv, Unsigned: unsigned, Exact: exact})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}(), b)
	case b.Info&IsFloat != 0:

		if b.Info&IsUntyped != 0 {
			return floatConstOf(v)
		}
		fv := cvFloat(v)
		if b.Kind == Float32 {
			fv = float64(float32(fv))
		}
		q, ok := mxexact.RatFromF64(fv)
		if !ok {
			return func() ConstVal {
				__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: fv})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		return func() ConstVal {
			__moxie_recv := (&ConstFloat{Kind: ConstFloatKind, V: fv, Exact: &q})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case b.Info&IsString != 0:
		if cvKind(v) == 3 {
			n := cvInt(v)
			_ = n
			return func() ConstVal {
				__moxie_recv := (&ConstStr{Kind: ConstStrKind, S: []byte(runeToStr(rune(n)))})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		return v
	}
	return v
}

func MaskConstToBasic(v ConstVal, b *Basic) (c ConstVal) {
	ci := AsConstInt(v)
	_ = ci
	ok := ci != nil
	_ = ok
	if !ok || b == nil || b.Info&IsInteger == 0 || b.Info&IsUntyped != 0 {
		return v
	}
	n := ci.V
	_ = n
	switch b.Kind {
	case Int8:
		n = int64(int8(n))
	case Int16:
		n = int64(int16(n))
	case Int32:
		n = int64(int32(n))
	case Uint8:
		n = int64(uint8(n))
	case Uint16:
		n = int64(uint16(n))
	case Uint32:
		n = int64(uint32(n))
	case Int64:

		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: n})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	case Uint64:

		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: n, Unsigned: true})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	default:
		return v
	}

	switch b.Kind {
	case Uint8, Uint16, Uint32, Uintptr:
		return func() ConstVal {
			__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: n, Unsigned: true})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()
	}
	return func() ConstVal {
		__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: n})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func UntypedTypeOfCV(v ConstVal) (t Type) {
	switch cvKind(v) {
	case 1:
		return Typ[UntypedBool].Type()
	case 3:
		return Typ[UntypedInt].Type()
	case 4:
		return Typ[UntypedFloat].Type()
	case 2:
		return Typ[UntypedString].Type()
	}
	return nil
}

func cvKind(val ConstVal) (n int32) {
	if val == nil {
		return 0
	}
	switch ConstKindOf(val) {
	case ConstBoolKind:
		return 1
	case ConstStrKind:
		return 2
	case ConstIntKind:
		return 3
	case ConstFloatKind:
		return 4
	case ConstNilKind:
		return 0
	}
	return 0
}

func ratTruncInt64(r *mxexact.Rat) (n int64) {
	if r == nil {
		return 0
	}
	return r.TruncI64()
}

func cvInt(v ConstVal) (n int64) {
	if ci := AsConstInt(v); ci != nil {
		if ci.Exact != nil {

			return ci.Exact.I64()
		}
		return ci.V
	}
	if cf := AsConstFloat(v); cf != nil {
		return int64(cf.V)
	}
	return 0
}

func cvFloat(v ConstVal) (f float64) {
	if cf := AsConstFloat(v); cf != nil {

		if cf.Exact != nil {
			return cf.Exact.Float64()
		}
		return cf.V
	}
	if ci := AsConstInt(v); ci != nil {

		if ci.Exact != nil {
			return ci.Exact.Float64()
		}
		if ci.Unsigned {
			return float64(uint64(ci.V))
		}
		return float64(ci.V)
	}
	return 0
}

func cvStr(v ConstVal) (s []byte) {
	if cs := AsConstStr(v); cs != nil {
		return []byte(cs.S)
	}
	return moxierun.Lit("")
}

func decodeFirstRune(s []byte) (n int32) {
	b := s[0]
	_ = b
	if b < 0x80 {
		return int32(b)
	}
	if b < 0xC0 {
		return int32(b)
	}
	if b < 0xE0 && int32(len(s)) >= 2 {
		return int32(b&0x1F)<<6 | int32(s[1]&0x3F)
	}
	if b < 0xF0 && int32(len(s)) >= 3 {
		return int32(b&0x0F)<<12 | int32(s[1]&0x3F)<<6 | int32(s[2]&0x3F)
	}
	if int32(len(s)) >= 4 {
		return int32(b&0x07)<<18 | int32(s[1]&0x3F)<<12 | int32(s[2]&0x3F)<<6 | int32(s[3]&0x3F)
	}
	return int32(b)
}

func runeToStr(r rune) (s []byte) {
	if r < 0 || r > 0x10FFFF {
		r = 0xFFFD
	}
	var out []byte
	_ = out
	if r <= 0x7F {
		growU8s(&out, byte(r))
	} else if r <= 0x7FF {
		growU8s(&out, byte(0xC0|(r>>6)))
		growU8s(&out, byte(0x80|(r&0x3F)))
	} else if r <= 0xFFFF {
		growU8s(&out, byte(0xE0|(r>>12)))
		growU8s(&out, byte(0x80|((r>>6)&0x3F)))
		growU8s(&out, byte(0x80|(r&0x3F)))
	} else {
		growU8s(&out, byte(0xF0|(r>>18)))
		growU8s(&out, byte(0x80|((r>>12)&0x3F)))
		growU8s(&out, byte(0x80|((r>>6)&0x3F)))
		growU8s(&out, byte(0x80|(r&0x3F)))
	}
	return []byte(out)
}

//mxtogo:generated stringer
func (v overflowState) String() string {
	return string(moxierun.Render(v))
}
