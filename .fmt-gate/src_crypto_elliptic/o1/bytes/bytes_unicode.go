package bytes

import (
	"moxieout/internal/bytealg"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode"
	"moxieout/unicode/utf8"
)

func Fields(s []byte) (ret [][]byte) {
	asciiSpace := _asciiSpace()
	_ = asciiSpace
	var n int32 = 0
	_ = n
	var wasSpace int32 = 1
	_ = wasSpace
	setBits := uint8(0)
	_ = setBits

	for k := int32(0); k < int32(len(s)); k++ {
		r := s[k]
		_ = r
		setBits |= r
		isSpace := int32(asciiSpace[r])
		_ = isSpace
		n += wasSpace & ^isSpace
		wasSpace = isSpace
	}
	if setBits >= utf8.RuneSelf {
		t := unicode.NewTables()
		_ = t
		return fieldsFuncTables(s, t)
	}
	a := make([][]byte, n)
	_ = a
	var na int32 = 0
	_ = na
	var fieldStart int32 = 0
	_ = fieldStart
	var i int32 = 0
	_ = i
	for i < int32(len(s)) && asciiSpace[s[i]] != 0 {
		i++
	}
	fieldStart = i
	for i < int32(len(s)) {
		if asciiSpace[s[i]] == 0 {
			i++
			continue
		}
		a[na] = moxierun.Reslice3(s, int32(fieldStart), int32(i), int32(i))
		na++
		i++
		for i < int32(len(s)) && asciiSpace[s[i]] != 0 {
			i++
		}
		fieldStart = i
	}
	if fieldStart < int32(len(s)) {

		a[na] = moxierun.Reslice3(s, int32(fieldStart), int32(int32(len(s))), int32(int32(len(s))))
	}
	return a
}

type byteSpan struct {
	start int32
	end   int32
}

func fieldSpans(s []byte, f func(rune) bool) (spans []byteSpan) {
	var start int32 = -1
	_ = start
	for i := int32(0); i < int32(len(s)); {
		var size int32 = 1
		_ = size
		r := rune(s[i])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, size = utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		}
		if f(r) {
			if start >= 0 {
				spans = moxierun.Push(spans, byteSpan{start, i})
				start = -1
			}
		} else {
			if start < 0 {
				start = i
			}
		}
		i += size
	}

	if start >= 0 {
		spans = moxierun.Push(spans, byteSpan{start, int32(len(s))})
	}
	return spans
}

func fieldSpansTables(s []byte, t *unicode.Tables) (spans []byteSpan) {
	var start int32 = -1
	_ = start
	for i := int32(0); i < int32(len(s)); {
		var size int32 = 1
		_ = size
		r := rune(s[i])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, size = utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		}
		if t.IsSpace(r) {
			if start >= 0 {
				spans = moxierun.Push(spans, byteSpan{start, i})
				start = -1
			}
		} else if start < 0 {
			start = i
		}
		i += size
	}
	if start >= 0 {
		spans = moxierun.Push(spans, byteSpan{start, int32(len(s))})
	}
	return spans
}

func fieldsFuncTables(s []byte, t *unicode.Tables) (fields [][]byte) {
	spans := fieldSpansTables(s, t)
	_ = spans
	a := make([][]byte, int32(len(spans)))
	_ = a
	for __moxie_i, sp := range spans {
		_ = __moxie_i
		_ = sp
		var i int32 = int32(__moxie_i)
		_ = i
		a[i] = moxierun.Reslice3(s, int32(sp.start), int32(sp.end), int32(sp.end))
	}
	return a
}

func FieldsFunc(s []byte, f func(rune) bool) (ret [][]byte) {
	spans := fieldSpans(s, f)
	_ = spans

	a := make([][]byte, int32(len(spans)))
	_ = a
	for __moxie_i, sp := range spans {
		_ = __moxie_i
		_ = sp
		var i int32 = int32(__moxie_i)
		_ = i
		a[i] = moxierun.Reslice3(s, int32(sp.start), int32(sp.end), int32(sp.end))
	}
	return a
}

func Join(s [][]byte, sep []byte) (ret []byte) {
	if int32(len(s)) == 0 {
		return []byte([]byte{})
	}
	if int32(len(s)) == 1 {

		return []byte(moxierun.Push([]byte(nil), s[0]...))
	}
	var n int32
	_ = n
	if int32(len(sep)) > 0 {
		if int32(len(sep)) >= maxInt/(int32(len(s))-1) {
			moxierun.Fatal(moxierun.Lit("bytes: Join output length overflow"))
		}
		n += int32(len(sep)) * (int32(len(s)) - 1)
	}
	for _, v := range s {
		_ = v
		if int32(len(v)) > maxInt-n {
			moxierun.Fatal(moxierun.Lit("bytes: Join output length overflow"))
		}
		n += int32(len(v))
	}
	b := moxierun.Reslice3(bytealg.MakeNoZero(n), int32(0), int32(n), int32(n))
	_ = b
	var bp int32 = int32(copy(b, s[0]))
	_ = bp
	for _, v := range moxierun.Reslice(s, int32(1), int32(len(s))) {
		_ = v
		bp += mxutil.CopyAt(b, bp, sep)
		bp += mxutil.CopyAt(b, bp, v)
	}
	return []byte(b)
}

func HasPrefix(s []byte, prefix []byte) (okay bool) {
	return int32(len(s)) >= int32(len(prefix)) && Equal(moxierun.Reslice(s, int32(0), int32(int32(len(prefix)))), prefix)
}

func HasSuffix(s []byte, suffix []byte) (okay bool) {
	return int32(len(s)) >= int32(len(suffix)) && Equal(moxierun.Reslice(s, int32(int32(len(s))-int32(len(suffix))), int32(len(s))), suffix)
}

func Map(mapping func(r rune) rune, s []byte) (ret []byte) {

	b := make([]byte, 0, int32(len(s)))
	_ = b
	for i := int32(0); i < int32(len(s)); {
		var wid int32 = 1
		_ = wid
		r := rune(s[i])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, wid = utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		}
		r = mapping(r)
		if r >= 0 {
			b = utf8.AppendRune(b, r)
		}
		i += wid
	}
	return []byte(b)
}

func ToUpper(s []byte) (ret []byte) {
	isASCII, hasLower := true, false
	_ = isASCII
	_ = hasLower
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c >= utf8.RuneSelf {
			isASCII = false
			break
		}
		hasLower = hasLower || ('a' <= c && c <= 'z')
	}
	if isASCII {

		if !hasLower {

			return []byte(moxierun.Push(moxierun.Lit(""), s...))
		}
		b := moxierun.Reslice3(bytealg.MakeNoZero(int32(len(s))), int32(0), int32(int32(len(s))), int32(int32(len(s))))
		_ = b
		for i := int32(0); i < int32(len(s)); i++ {
			c := s[i]
			_ = c
			if 'a' <= c && c <= 'z' {
				c -= 'a' - 'A'
			}
			b[i] = c
		}
		return []byte(b)
	}
	t := unicode.NewTables()
	_ = t
	return []byte(mapTables(t, 1, s))
}

func ToLower(s []byte) (ret []byte) {
	isASCII, hasUpper := true, false
	_ = isASCII
	_ = hasUpper
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c >= utf8.RuneSelf {
			isASCII = false
			break
		}
		hasUpper = hasUpper || ('A' <= c && c <= 'Z')
	}
	if isASCII {

		if !hasUpper {
			return []byte(moxierun.Push(moxierun.Lit(""), s...))
		}
		b := moxierun.Reslice3(bytealg.MakeNoZero(int32(len(s))), int32(0), int32(int32(len(s))), int32(int32(len(s))))
		_ = b
		for i := int32(0); i < int32(len(s)); i++ {
			c := s[i]
			_ = c
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			b[i] = c
		}
		return []byte(b)
	}
	t := unicode.NewTables()
	_ = t
	return []byte(mapTables(t, 0, s))
}

func ToTitle(s []byte) (ret []byte) {
	t := unicode.NewTables()
	_ = t
	return []byte(mapTables(t, 2, s))
}

func mapTables(t *unicode.Tables, mode int32, s []byte) (out []byte) {
	b := make([]byte, 0, int32(len(s)))
	_ = b
	for i := int32(0); i < int32(len(s)); {
		wid := int32(1)
		_ = wid
		r := rune(s[i])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, wid = utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		}
		switch mode {
		case 0:
			r = t.ToLower(r)
		case 1:
			r = t.ToUpper(r)
		default:
			r = t.ToTitle(r)
		}
		if r >= 0 {
			b = utf8.AppendRune(b, r)
		}
		i += wid
	}
	return []byte(b)
}

func ToUpperSpecial(c []unicode.CaseRange, s []byte) (out []byte) {
	return []byte(mapSpecial(unicode.SpecialCaseToUpper, c, s))
}

func ToLowerSpecial(c []unicode.CaseRange, s []byte) (out []byte) {
	return []byte(mapSpecial(unicode.SpecialCaseToLower, c, s))
}

func ToTitleSpecial(c []unicode.CaseRange, s []byte) (out []byte) {
	return []byte(mapSpecial(unicode.SpecialCaseToTitle, c, s))
}

func mapSpecial(mapping func(sc []unicode.CaseRange, r rune) rune, c []unicode.CaseRange, s []byte) (out []byte) {
	b := make([]byte, 0, int32(len(s)))
	_ = b
	for i := int32(0); i < int32(len(s)); {
		wid := int32(1)
		_ = wid
		r := rune(s[i])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, wid = utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		}
		r = mapping(c, r)
		if r >= 0 {
			b = utf8.AppendRune(b, r)
		}
		i += wid
	}
	return []byte(b)
}

func ToValidUTF8(s []byte, replacement []byte) (ret []byte) {

	invalid := false
	_ = invalid
	var nInvalid int32
	_ = nInvalid
	for i := int32(0); i < int32(len(s)); {
		if s[i] < utf8.RuneSelf {
			i++
			invalid = false
			continue
		}
		_, wid := utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = wid
		if wid == 1 {
			i++
			if !invalid {
				invalid = true
				nInvalid++
			}
			continue
		}
		invalid = false
		i += wid
	}

	b := make([]byte, 0, int32(len(s))+nInvalid*int32(len(replacement)))
	_ = b
	invalid = false
	for i := int32(0); i < int32(len(s)); {
		c := s[i]
		_ = c
		if c < utf8.RuneSelf {
			i++
			invalid = false
			b = moxierun.Push(b, c)
			continue
		}
		_, wid := utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = wid
		if wid == 1 {
			i++
			if !invalid {
				invalid = true
				b = moxierun.Push(b, replacement...)
			}
			continue
		}
		invalid = false
		b = moxierun.Push(b, moxierun.Reslice(s, int32(i), int32(i+wid))...)
		i += wid
	}
	return []byte(b)
}

func isSeparator(r rune) (okay bool) {

	if r <= 0x7F {
		switch {
		case '0' <= r && r <= '9':
			return false
		case 'a' <= r && r <= 'z':
			return false
		case 'A' <= r && r <= 'Z':
			return false
		case r == '_':
			return false
		}
		return true
	}

	t := unicode.NewTables()
	_ = t
	if t.IsLetter(r) || t.IsDigit(r) {
		return false
	}

	return t.IsSpace(r)
}

func Title(s []byte) (ret []byte) {
	t := unicode.NewTables()
	_ = t
	b := make([]byte, 0, int32(len(s)))
	_ = b
	prev := ' '
	_ = prev
	for i := int32(0); i < int32(len(s)); {
		wid := int32(1)
		_ = wid
		r := rune(s[i])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, wid = utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		}
		if isSeparator(prev) {
			prev = r
			r = t.ToTitle(r)
		} else {
			prev = r
		}
		if r >= 0 {
			b = utf8.AppendRune(b, r)
		}
		i += wid
	}
	return []byte(b)
}

func TrimLeftFunc(s []byte, f func(r rune) bool) (ret []byte) {
	i := indexFunc(s, f, false)
	_ = i
	if i == -1 {
		return nil
	}
	return []byte(moxierun.Reslice(s, int32(i), int32(len(s))))
}

func TrimRightFunc(s []byte, f func(r rune) bool) (ret []byte) {
	i := lastIndexFunc(s, f, false)
	_ = i
	if i >= 0 && s[i] >= utf8.RuneSelf {
		_, wid := utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = wid
		i += wid
	} else {
		i++
	}
	return []byte(moxierun.Reslice(s, int32(0), int32(i)))
}

func TrimFunc(s []byte, f func(r rune) bool) (ret []byte) {
	return []byte(TrimRightFunc(TrimLeftFunc(s, f), f))
}

func TrimPrefix(s []byte, prefix []byte) (ret []byte) {
	if HasPrefix(s, prefix) {
		return []byte(moxierun.Reslice(s, int32(int32(len(prefix))), int32(len(s))))
	}
	return []byte(s)
}

func TrimSuffix(s []byte, suffix []byte) (ret []byte) {
	if HasSuffix(s, suffix) {
		return []byte(moxierun.Reslice(s, int32(0), int32(int32(len(s))-int32(len(suffix)))))
	}
	return []byte(s)
}

func IndexFunc(s []byte, f func(r rune) bool) (ret int32) {
	return indexFunc(s, f, true)
}

func LastIndexFunc(s []byte, f func(r rune) bool) (ret int32) {
	return lastIndexFunc(s, f, true)
}

func indexFunc(s []byte, f func(r rune) bool, truth bool) (ret int32) {
	var start int32 = 0
	_ = start
	for start < int32(len(s)) {
		var wid int32 = 1
		_ = wid
		r := rune(s[start])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, wid = utf8.DecodeRune(moxierun.Reslice(s, int32(start), int32(len(s))))
		}
		if f(r) == truth {
			return start
		}
		start += wid
	}
	return -1
}

func lastIndexFunc(s []byte, f func(r rune) bool, truth bool) (ret int32) {
	for i := int32(int32(len(s))); i > 0; {
		var (
			r          = rune(s[i-1])
			size int32 = int32(1)
		)
		_ = r
		_ = size
		if r >= rune(utf8.RuneSelf) {
			r, size = utf8.DecodeLastRune(moxierun.Reslice(s, int32(0), int32(i)))
		}
		i -= size
		if f(r) == truth {
			return i
		}
	}
	return -1
}

func indexFuncTables(s []byte, t *unicode.Tables, truth bool) (ret int32) {
	var start int32 = 0
	_ = start
	for start < int32(len(s)) {
		var wid int32 = 1
		_ = wid
		r := rune(s[start])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r, wid = utf8.DecodeRune(moxierun.Reslice(s, int32(start), int32(len(s))))
		}
		if t.IsSpace(r) == truth {
			return start
		}
		start += wid
	}
	return -1
}

func lastIndexFuncTables(s []byte, t *unicode.Tables, truth bool) (ret int32) {
	for i := int32(int32(len(s))); i > 0; {
		var (
			r          = rune(s[i-1])
			size int32 = int32(1)
		)
		_ = r
		_ = size
		if r >= rune(utf8.RuneSelf) {
			r, size = utf8.DecodeLastRune(moxierun.Reslice(s, int32(0), int32(i)))
		}
		i -= size
		if t.IsSpace(r) == truth {
			return i
		}
	}
	return -1
}

func trimFuncTables(s []byte, t *unicode.Tables) (out []byte) {
	return []byte(trimRightTables(trimLeftTables(s, t), t))
}

func trimLeftTables(s []byte, t *unicode.Tables) (out []byte) {
	i := indexFuncTables(s, t, false)
	_ = i
	if i == -1 {
		return nil
	}
	return []byte(moxierun.Reslice(s, int32(i), int32(len(s))))
}

func trimRightTables(s []byte, t *unicode.Tables) (out []byte) {
	i := lastIndexFuncTables(s, t, false)
	_ = i
	if i >= 0 && s[i] >= utf8.RuneSelf {
		_, wid := utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = wid
		i += wid
	} else {
		i++
	}
	return []byte(moxierun.Reslice(s, int32(0), int32(i)))
}

type asciiSet struct {
	w []uint32
}

func makeASCIISet(chars []byte) (as asciiSet, ok bool) {
	as.w = make([]uint32, 8)
	for i := int32(0); i < int32(len(chars)); i++ {
		c := chars[i]
		_ = c
		if c >= utf8.RuneSelf {
			return moxierun.Clone(as), false
		}
		as.w[c/32] |= 1 << (c % 32)
	}
	return moxierun.Clone(as), true
}

func (as *asciiSet) contains(c byte) (okay bool) {
	if as == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bytes.(*asciiSet).contains called on nil"))
	}
	return (as.w[c/32] & (1 << (c % 32))) != 0
}

func containsRune(s []byte, r rune) (okay bool) {
	for i := int32(0); i < int32(len(s)); {
		c, w := utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = c
		_ = w
		if c == r {
			return true
		}
		i += w
	}
	return false
}

func Trim(s []byte, cutset []byte) (ret []byte) {
	if int32(len(s)) == 0 {

		return nil
	}
	if int32(len(cutset)) == 0 {
		return []byte(s)
	}
	if int32(len(cutset)) == 1 && cutset[0] < utf8.RuneSelf {
		return []byte(trimLeftByte(trimRightByte(s, cutset[0]), cutset[0]))
	}
	if as, ok := makeASCIISet(cutset); ok {
		return []byte(trimLeftASCII(trimRightASCII(s, &as), &as))
	}
	return []byte(trimLeftUnicode(trimRightUnicode(s, cutset), cutset))
}

func TrimLeft(s []byte, cutset []byte) (ret []byte) {
	if int32(len(s)) == 0 {

		return nil
	}
	if int32(len(cutset)) == 0 {
		return []byte(s)
	}
	if int32(len(cutset)) == 1 && cutset[0] < utf8.RuneSelf {
		return []byte(trimLeftByte(s, cutset[0]))
	}
	if as, ok := makeASCIISet(cutset); ok {
		return []byte(trimLeftASCII(s, &as))
	}
	return []byte(trimLeftUnicode(s, cutset))
}

func trimLeftByte(s []byte, c byte) (ret []byte) {

	ip := int32(0)
	_ = ip
	for ip < int32(len(s)) && s[ip] == c {
		ip++
	}
	if ip == int32(len(s)) {

		return nil
	}
	return []byte(moxierun.Reslice(s, int32(ip), int32(len(s))))
}

func trimLeftASCII(s []byte, as *asciiSet) (ret []byte) {
	ip := int32(0)
	_ = ip
	for ip < int32(len(s)) {
		if !as.contains(s[ip]) {
			break
		}
		ip++
	}
	if ip == int32(len(s)) {

		return nil
	}
	return []byte(moxierun.Reslice(s, int32(ip), int32(len(s))))
}

func trimLeftUnicode(s []byte, cutset []byte) (ret []byte) {
	ip := int32(0)
	_ = ip
	for ip < int32(len(s)) {
		r, n := rune(s[ip]), int32(1)
		_ = r
		_ = n
		if r >= rune(utf8.RuneSelf) {
			r, n = utf8.DecodeRuneInStringAt(s, ip)
		}
		if !containsRune(cutset, r) {
			break
		}
		ip += n
	}
	if ip == int32(len(s)) {

		return nil
	}
	return []byte(moxierun.Reslice(s, int32(ip), int32(len(s))))
}

func TrimRight(s []byte, cutset []byte) (ret []byte) {
	if int32(len(s)) == 0 || int32(len(cutset)) == 0 {
		return []byte(s)
	}
	if int32(len(cutset)) == 1 && cutset[0] < utf8.RuneSelf {
		return []byte(trimRightByte(s, cutset[0]))
	}
	if as, ok := makeASCIISet(cutset); ok {
		return []byte(trimRightASCII(s, &as))
	}
	return []byte(trimRightUnicode(s, cutset))
}

func trimRightByte(s []byte, c byte) (ret []byte) {
	for int32(len(s)) > 0 && s[int32(len(s))-1] == c {
		s = moxierun.Resize(s, int32(len(s))-1)
	}
	return []byte(s)
}

func trimRightASCII(s []byte, as *asciiSet) (ret []byte) {
	for int32(len(s)) > 0 {
		if !as.contains(s[int32(len(s))-1]) {
			break
		}
		s = moxierun.Resize(s, int32(len(s))-1)
	}
	return []byte(s)
}

func trimRightUnicode(s []byte, cutset []byte) (ret []byte) {
	for int32(len(s)) > 0 {
		var (
			r       = rune(s[int32(len(s))-1])
			n int32 = int32(1)
		)
		_ = r
		_ = n
		if r >= rune(utf8.RuneSelf) {
			r, n = utf8.DecodeLastRune(s)
		}
		if !containsRune(cutset, r) {
			break
		}
		s = moxierun.Resize(s, int32(len(s))-n)
	}
	return []byte(s)
}

func TrimSpace(s []byte) (ret []byte) {
	t := unicode.NewTables()
	_ = t
	asciiSpace := _asciiSpace()
	_ = asciiSpace
	var start int32 = 0
	_ = start
	for ; start < int32(len(s)); start++ {
		c := s[start]
		_ = c
		if c >= utf8.RuneSelf {
			return []byte(trimFuncTables(moxierun.Reslice(s, int32(start), int32(len(s))), t))
		}
		if asciiSpace[c] == 0 {
			break
		}
	}
	var stop int32 = int32(len(s))
	_ = stop
	for ; stop > start; stop-- {
		c := s[stop-1]
		_ = c
		if c >= utf8.RuneSelf {
			return []byte(trimFuncTables(moxierun.Reslice(s, int32(start), int32(stop)), t))
		}
		if asciiSpace[c] == 0 {
			break
		}
	}

	if start == stop {

		return nil
	}
	return []byte(moxierun.Reslice(s, int32(start), int32(stop)))
}

func Runes(s []byte) (ret []rune) {
	t := make([]rune, utf8.RuneCount(s))
	_ = t
	var i int32 = 0
	_ = i
	for ip := int32(0); ip < int32(len(s)); {
		r, l := utf8.DecodeRuneInStringAt(s, ip)
		_ = r
		_ = l
		t[i] = r
		i++
		ip += l
	}
	return t
}

func Replace(s []byte, old []byte, new []byte, n int32) (ret []byte) {
	var m int32 = 0
	_ = m
	if n != 0 {

		m = Count(s, old)
	}
	if m == 0 {

		return []byte(moxierun.Push([]byte(nil), s...))
	}
	if n < 0 || m < n {
		n = m
	}

	t := make([]byte, int32(len(s))+n*(int32(len(new))-int32(len(old))))
	_ = t
	var w int32 = 0
	_ = w
	var start int32 = 0
	_ = start
	if int32(len(old)) > 0 {
		for __moxie_i := int32(0); __moxie_i < int32(n); __moxie_i++ {
			var j int32 = start + Index(moxierun.Reslice(s, int32(start), int32(len(s))), old)
			_ = j
			w += mxutil.CopyAt(t, w, moxierun.Reslice(s, int32(start), int32(j)))
			w += mxutil.CopyAt(t, w, new)
			start = j + int32(len(old))
		}
	} else {

		w += mxutil.CopyAt(t, w, new)
		for __moxie_i := int32(0); __moxie_i < int32(n-1); __moxie_i++ {
			_, wid := utf8.DecodeRune(moxierun.Reslice(s, int32(start), int32(len(s))))
			_ = wid
			var j int32 = start + wid
			_ = j
			w += mxutil.CopyAt(t, w, moxierun.Reslice(s, int32(start), int32(j)))
			w += mxutil.CopyAt(t, w, new)
			start = j
		}
	}
	w += mxutil.CopyAt(t, w, moxierun.Reslice(s, int32(start), int32(len(s))))
	return []byte(moxierun.Reslice(t, int32(0), int32(w)))
}

func ReplaceAll(s []byte, old []byte, new []byte) (ret []byte) {
	return []byte(Replace(s, old, new, -1))
}

func EqualFold(s []byte, t []byte) (okay bool) {
	var i int32 = 0
	_ = i
	for n := int32(min(int32(len(s)), int32(len(t)))); i < n; i++ {
		sr := s[i]
		_ = sr
		tr := t[i]
		_ = tr
		if sr|tr >= utf8.RuneSelf {
			goto hasUnicode
		}

		if tr == sr {
			continue
		}

		if tr < sr {
			tr, sr = sr, tr
		}

		if 'A' <= sr && sr <= 'Z' && tr == sr+'a'-'A' {
			continue
		}
		return false
	}

	return int32(len(s)) == int32(len(t))
hasUnicode:
	s = moxierun.Reslice(s, int32(i), int32(len(s)))
	t = moxierun.Reslice(t, int32(i), int32(len(t)))
	for int32(len(s)) != 0 && int32(len(t)) != 0 {

		var sr, tr rune
		_ = sr
		_ = tr
		if s[0] < utf8.RuneSelf {
			sr, s = rune(s[0]), moxierun.Reslice(s, int32(1), int32(len(s)))
		} else {
			dr, size := utf8.DecodeRune(s)
			_ = dr
			_ = size
			sr, s = dr, moxierun.Reslice(s, int32(size), int32(len(s)))
		}
		if t[0] < utf8.RuneSelf {
			tr, t = rune(t[0]), moxierun.Reslice(t, int32(1), int32(len(t)))
		} else {
			dr, size := utf8.DecodeRune(t)
			_ = dr
			_ = size
			tr, t = dr, moxierun.Reslice(t, int32(size), int32(len(t)))
		}

		if tr == sr {
			continue
		}

		if tr < sr {
			tr, sr = sr, tr
		}

		if tr < rune(utf8.RuneSelf) {

			if 'A' <= sr && sr <= 'Z' && tr == sr+'a'-'A' {
				continue
			}
			return false
		}

		tb := unicode.NewTables()
		_ = tb
		r := tb.SimpleFold(sr)
		_ = r
		for r != sr && r < tr {
			r = tb.SimpleFold(r)
		}
		if r == tr {
			continue
		}
		return false
	}

	return int32(len(s)) == int32(len(t))
}

func Index(s []byte, sep []byte) (ret int32) {
	var n int32 = int32(len(sep))
	_ = n
	if n == 0 {
		return 0
	}
	if n == 1 {
		return IndexByte(s, sep[0])
	}
	if n == int32(len(s)) {
		if Equal(sep, s) {
			return 0
		}
		return -1
	}
	if n > int32(len(s)) {
		return -1
	}
	return indexBrute(s, sep, n)
}

func indexBrute(s []byte, sep []byte, n int32) (ret int32) {
	c0 := sep[0]
	_ = c0
	c1 := sep[1]
	_ = c1
	i := int32(0)
	_ = i
	fails := int32(0)
	_ = fails
	var t int32 = int32(len(s)) - n + 1
	_ = t
	for i < t {
		if s[i] != c0 {
			o := IndexByte(moxierun.Reslice(s, int32(i+1), int32(t)), c0)
			_ = o
			if o < 0 {
				break
			}
			i += o + 1
		}
		if s[i+1] == c1 && Equal(moxierun.Reslice(s, int32(i), int32(i+n)), sep) {
			return i
		}
		i++
		fails++
		if fails >= 4+i>>4 && i < t {
			j := bytealg.IndexRabinKarp(moxierun.Reslice(s, int32(i), int32(len(s))), sep)
			_ = j
			if j < 0 {
				return -1
			}
			return i + j
		}
	}
	return -1
}

func Cut(s []byte, sep []byte) (before []byte, after []byte, found bool) {
	if i := Index(s, sep); i >= 0 {
		return []byte(moxierun.Reslice(s, int32(0), int32(i))), []byte(moxierun.Reslice(s, int32(i+int32(len(sep))), int32(len(s)))), true
	}
	return []byte(s), nil, false
}

func Clone(b []byte) (ret []byte) {
	if moxierun.BytesEqual(b, nil) {
		return nil
	}
	return []byte(moxierun.Push([]byte(nil), b...))
}

func CutPrefix(s []byte, prefix []byte) (after []byte, found bool) {
	if !HasPrefix(s, prefix) {
		return []byte(s), false
	}
	return []byte(moxierun.Reslice(s, int32(int32(len(prefix))), int32(len(s)))), true
}

func CutSuffix(s []byte, suffix []byte) (before []byte, found bool) {
	if !HasSuffix(s, suffix) {
		return []byte(s), false
	}
	return []byte(moxierun.Reslice(s, int32(0), int32(int32(len(s))-int32(len(suffix))))), true
}

//mxtogo:generated stringer
func (v byteSpan) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v asciiSet) String() string {
	return string(moxierun.Render(v))
}
