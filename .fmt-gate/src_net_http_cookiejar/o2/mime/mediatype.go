package mime

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/unicode"
)

func FormatMediaType(t []byte, param map[string][]byte) (rs []byte) {
	var b bytes.Buffer
	_ = b
	if major, sub, ok := bytes.Cut([]byte(t), moxierun.Lit("/")); !ok {
		if !isToken([]byte(t)) {
			return moxierun.Lit("")
		}
		b.WriteString(bytes.ToLower([]byte(t)))
	} else {
		if !isToken(major) || !isToken(sub) {
			return moxierun.Lit("")
		}
		b.WriteString(bytes.ToLower(major))
		b.WriteByte('/')
		b.WriteString(bytes.ToLower(sub))
	}
	attrs := make([][]byte, 0, int32(len(param)))
	_ = attrs
	for _, k := range moxierun.SortedKeys(param) {
		_ = k
		attrs = moxierun.Push(attrs, []byte(k))
	}
	for i := int32(1); i < int32(len(attrs)); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(attrs[j]), []byte(attrs[j-1])); j-- {
			attrs[j], attrs[j-1] = attrs[j-1], attrs[j]
		}
	}
	for _, attribute := range attrs {
		_ = attribute
		value := param[string(attribute)]
		_ = value
		b.WriteByte(';')
		b.WriteByte(' ')
		if !isToken([]byte(attribute)) {
			return moxierun.Lit("")
		}
		b.WriteString(bytes.ToLower([]byte(attribute)))
		needEnc := needsEncoding(value)
		_ = needEnc
		if needEnc {

			b.WriteByte('*')
		}
		b.WriteByte('=')
		if needEnc {
			b.WriteString(moxierun.Lit("utf-8''"))
			var off int32 = 0
			_ = off
			for index := int32(0); index < int32(len(value)); index++ {
				ch := value[index]
				_ = ch

				if ch <= ' ' || ch >= 0x7F || ch == '*' || ch == '\'' || ch == '%' || isTSpecial(ch) {
					b.WriteString(moxierun.Reslice(value, int32(off), int32(index)))
					off = index + 1
					b.WriteByte('%')
					b.WriteByte(upperhex[ch>>4])
					b.WriteByte(upperhex[ch&0x0F])
				}
			}
			b.WriteString(moxierun.Reslice(value, int32(off), int32(len(value))))
			continue
		}
		if isToken(value) {
			b.WriteString(value)
			continue
		}
		b.WriteByte('"')
		var offset int32 = 0
		_ = offset
		for index := int32(0); index < int32(len(value)); index++ {
			character := value[index]
			_ = character
			if character == '"' || character == '\\' {
				b.WriteString(moxierun.Reslice(value, int32(offset), int32(index)))
				offset = index
				b.WriteByte('\\')
			}
		}
		b.WriteString(moxierun.Reslice(value, int32(offset), int32(len(value))))
		b.WriteByte('"')
	}
	return []byte(b.String())
}

func checkMediaTypeDisposition(s []byte) (rerr error) {
	typ, rest := consumeToken([]byte(s))
	_ = typ
	_ = rest
	if int32(len(typ)) == 0 {
		return errors.New(moxierun.Lit("mime: no media type"))
	}
	if int32(len(rest)) == 0 {
		return nil
	}
	if !bytes.HasPrefix([]byte(rest), moxierun.Lit("/")) {
		return errors.New(moxierun.Lit("mime: expected slash after first token"))
	}
	subtype, rest := consumeToken([]byte(rest[1:]))
	_ = subtype
	_ = rest
	if int32(len(subtype)) == 0 {
		return errors.New(moxierun.Lit("mime: expected token after slash"))
	}
	if int32(len(rest)) != 0 {
		return errors.New(moxierun.Lit("mime: unexpected content after media subtype"))
	}
	return nil
}

var ErrInvalidMediaParameter error

func ParseMediaType(v []byte) (mediatype []byte, params map[string][]byte, err error) {
	base, _, _ := bytes.Cut([]byte(v), moxierun.Lit(";"))
	_ = base
	mediatype = bytes.TrimSpace(bytes.ToLower(base))
	err = checkMediaTypeDisposition([]byte(mediatype))
	if err != nil {
		return moxierun.Lit(""), nil, err
	}
	params = map[string][]byte{}

	var continuation map[string]map[string][]byte
	_ = continuation
	v = []byte(v[int32(len(base)):])
	for int32(len(v)) > 0 {
		v = bytes.TrimLeftFunc([]byte(v), isSpace)
		if int32(len(v)) == 0 {
			break
		}
		key, value, rest := consumeMediaParam([]byte(v))
		_ = key
		_ = value
		_ = rest
		if int32(len(key)) == 0 {
			if moxierun.BytesEqual(bytes.TrimSpace([]byte(rest)), moxierun.Lit(";")) {

				break
			}

			return []byte(mediatype), nil, ErrInvalidMediaParameter
		}
		pmap := params
		_ = pmap
		if baseName, _, ok := bytes.Cut([]byte(key), moxierun.Lit("*")); ok {
			if continuation == nil {
				continuation = map[string]map[string][]byte{}
			}
			var found bool
			_ = found
			if pmap, found = continuation[string(baseName)]; !found {
				continuation[string(baseName)] = map[string][]byte{}
				pmap = continuation[string(baseName)]
			}
		}
		if pv, exists := pmap[string(key)]; exists && !moxierun.BytesEqual(pv, []byte(value)) {

			return moxierun.Lit(""), nil, errors.New(moxierun.Lit("mime: duplicate parameter name"))
		}
		pmap[string(key)] = []byte(value)
		v = []byte(rest)
	}

	var buf bytes.Buffer
	_ = buf
	for _, key := range moxierun.SortedKeys(continuation) {
		_ = key
		pieceMap := continuation[key]
		_ = pieceMap
		singlePartKey := moxierun.Concat([]byte(key), moxierun.Lit("*"))
		_ = singlePartKey
		if pv, found := pieceMap[string(singlePartKey)]; found {
			if decv, enc := decode2231Enc(pv); enc {
				params[string(key)] = []byte(decv)
			}
			continue
		}
		buf.Reset()
		valid := false
		_ = valid
		for n := int32(0); ; n++ {
			simplePart := fmt.Sprintf(moxierun.Lit("%s*%d"), key, n)
			_ = simplePart
			if pv, found := pieceMap[string(simplePart)]; found {
				valid = true
				buf.WriteString(pv)
				continue
			}
			encodedPart := moxierun.Concat([]byte(simplePart), moxierun.Lit("*"))
			_ = encodedPart
			ev, ok := pieceMap[string(encodedPart)]
			_ = ev
			_ = ok
			if !ok {
				break
			}
			valid = true
			if n == 0 {
				if decv, enc := decode2231Enc(ev); enc {
					buf.WriteString([]byte(decv))
				}
			} else {
				decv, _ := percentHexUnescape(ev)
				_ = decv
				buf.WriteString([]byte(decv))
			}
		}
		if valid {
			params[string(key)] = []byte(buf.String())
		}
	}

	return mediatype, params, err
}

func decode2231Enc(v []byte) (rs []byte, rok bool) {
	sv := bytes.SplitN([]byte(v), moxierun.Lit("'"), 3)
	_ = sv
	if int32(len(sv)) != 3 {
		return moxierun.Lit(""), false
	}

	charset := bytes.ToLower(sv[0])
	_ = charset
	if int32(len(charset)) == 0 {
		return moxierun.Lit(""), false
	}
	if !moxierun.BytesEqual(charset, moxierun.Lit("us-ascii")) && !moxierun.BytesEqual(charset, moxierun.Lit("utf-8")) {

		return moxierun.Lit(""), false
	}
	encv, err := percentHexUnescape(sv[2])
	_ = encv
	_ = err
	if err != nil {
		return moxierun.Lit(""), false
	}
	return []byte(encv), true
}

func consumeToken(v []byte) (token []byte, rest []byte) {
	for i := range int32(len(v)) {
		_ = i
		if !isTokenChar(v[i]) {
			return []byte(v[:i]), []byte(v[i:])
		}
	}
	return []byte(v), moxierun.Lit("")
}

func consumeValue(v []byte) (value []byte, rest []byte) {
	if int32(len(v)) == 0 {
		return value, rest
	}
	if v[0] != '"' {
		return consumeToken([]byte(v))
	}

	buffer := &bytes.Buffer{}
	_ = buffer
	for i := int32(1); i < int32(len(v)); i++ {
		r := v[i]
		_ = r
		if r == '"' {
			return []byte(buffer.String()), []byte(v[i+1:])
		}

		if r == '\\' && i+1 < int32(len(v)) && isTSpecial(v[i+1]) {
			buffer.WriteByte(v[i+1])
			i++
			continue
		}
		if r == '\r' || r == '\n' {
			return moxierun.Lit(""), []byte(v)
		}
		buffer.WriteByte(v[i])
	}

	return moxierun.Lit(""), []byte(v)
}

func consumeMediaParam(v []byte) (param []byte, value []byte, rest []byte) {
	rest = bytes.TrimLeftFunc([]byte(v), isSpace)
	if !bytes.HasPrefix([]byte(rest), moxierun.Lit(";")) {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(v)
	}
	rest = []byte(rest[1:])
	rest = bytes.TrimLeftFunc([]byte(rest), isSpace)
	param, rest = consumeToken([]byte(rest))
	param = bytes.ToLower([]byte(param))
	if int32(len(param)) == 0 {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(v)
	}
	rest = bytes.TrimLeftFunc([]byte(rest), isSpace)
	if !bytes.HasPrefix([]byte(rest), moxierun.Lit("=")) {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(v)
	}
	rest = []byte(rest[1:])
	rest = bytes.TrimLeftFunc([]byte(rest), isSpace)
	value, rest2 := consumeValue([]byte(rest))
	_ = value
	_ = rest2
	if int32(len(value)) == 0 && moxierun.BytesEqual([]byte(rest2), []byte(rest)) {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(v)
	}
	rest = []byte(rest2)
	return []byte(param), []byte(value), []byte(rest)
}

func percentHexUnescape(s []byte) (rs []byte, rerr error) {
	var percents int32 = 0
	_ = percents
	for i := int32(0); i < int32(len(s)); {
		if s[i] != '%' {
			i++
			continue
		}
		percents++
		if i+2 >= int32(len(s)) || !ishex(s[i+1]) || !ishex(s[i+2]) {
			s = []byte(s[i:])
			if int32(len(s)) > 3 {
				s = []byte(s[0:3])
			}
			return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("mime: bogus characters after %%: %q"), s)
		}
		i += 3
	}
	if percents == 0 {
		return []byte(s), nil
	}
	t := make([]byte, int32(len(s))-2*percents)
	_ = t
	var j int32 = 0
	_ = j
	for i := int32(0); i < int32(len(s)); {
		switch s[i] {
		case '%':
			t[j] = unhex(s[i+1])<<4 | unhex(s[i+2])
			j++
			i += 3
		default:
			t[j] = s[i]
			j++
			i++
		}
	}
	return []byte(t), nil
}

func ishex(c byte) (rok bool) {
	switch {
	case '0' <= c && c <= '9':
		return true
	case 'a' <= c && c <= 'f':
		return true
	case 'A' <= c && c <= 'F':
		return true
	}
	return false
}

func unhex(c byte) (rn byte) {
	switch {
	case '0' <= c && c <= '9':
		return c - '0'
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10
	}
	return 0
}

var mimeTables *unicode.Tables

func isSpace(r rune) (ok bool) { return mimeTables.IsSpace(r) }

var errInvalidWord error

func init() {
	mimeStore = &mimeTypesStore{}
	mimeTables = unicode.NewTables()
	BEncoding = WordEncoder('b')
	QEncoding = WordEncoder('q')
	ErrInvalidMediaParameter = errors.New(moxierun.Lit("mime: invalid media parameter"))
	errInvalidWord = errors.New(moxierun.Lit("mime: invalid RFC 2047 encoded-word"))
}
