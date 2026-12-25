package http

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/log"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/http/internal/ascii"
	"moxieout/net/textproto"
	"moxieout/strconv"
	"moxieout/time"
)

type Cookie struct {
	Name        []byte
	Value       []byte
	Quoted      bool
	Path        []byte
	Domain      []byte
	Expires     time.Time
	RawExpires  []byte
	MaxAge      int32
	Secure      bool
	HttpOnly    bool
	SameSite    SameSite
	Partitioned bool
	Raw         []byte
	Unparsed    [][]byte
}

type SameSite int32

const (
	SameSiteDefaultMode SameSite = 0 + 1
	SameSiteLaxMode              = SameSite(1 + 1)
	SameSiteStrictMode           = SameSite(2 + 1)
	SameSiteNoneMode             = SameSite(3 + 1)
)

var defaultCookieMaxNum int32 = 3000

func cookieNumWithinMax(cookieNum int32) (rok bool) {
	return cookieNum <= defaultCookieMaxNum
}

func ParseCookie(line []byte) (rcookie []*Cookie, rerr error) {
	if !cookieNumWithinMax(bytes.Count([]byte(line), moxierun.Lit(";")) + 1) {
		return nil, errCookieNumLimitExceeded
	}
	parts := bytes.Split(textproto.TrimString([]byte(line)), moxierun.Lit(";"))
	_ = parts
	if int32(len(parts)) == 1 && int32(len(parts[0])) == 0 {
		return nil, errBlankCookie
	}
	cookies := make([]*Cookie, 0, int32(len(parts)))
	_ = cookies
	for _, s := range parts {
		_ = s
		s = textproto.TrimString(s)
		name, value, found := bytes.Cut(s, moxierun.Lit("="))
		_ = name
		_ = value
		_ = found
		if !found {
			return nil, errEqualNotFoundInCookie
		}
		if !isToken(name) {
			return nil, errInvalidCookieName
		}
		value, quoted, found := parseCookieValue(value, true)
		_ = value
		_ = quoted
		_ = found
		if !found {
			return nil, errInvalidCookieValue
		}
		cookies = moxierun.Push(cookies, &Cookie{Name: name, Value: value, Quoted: quoted})
	}
	return moxierun.Clone(cookies), nil
}

func ParseSetCookie(line []byte) (rcookie *Cookie, rerr error) {
	parts := bytes.Split(textproto.TrimString([]byte(line)), moxierun.Lit(";"))
	_ = parts
	if int32(len(parts)) == 1 && int32(len(parts[0])) == 0 {
		return nil, errBlankCookie
	}
	parts[0] = textproto.TrimString(parts[0])
	name, value, ok := bytes.Cut(parts[0], moxierun.Lit("="))
	_ = name
	_ = value
	_ = ok
	if !ok {
		return nil, errEqualNotFoundInCookie
	}
	name = textproto.TrimString(name)
	if !isToken(name) {
		return nil, errInvalidCookieName
	}
	value, quoted, ok := parseCookieValue(value, true)
	_ = value
	_ = quoted
	_ = ok
	if !ok {
		return nil, errInvalidCookieValue
	}
	c := &Cookie{Name: name, Value: value, Quoted: quoted, Raw: []byte(line)}
	_ = c
	for i := int32(1); i < int32(len(parts)); i++ {
		parts[i] = textproto.TrimString(parts[i])
		if int32(len(parts[i])) == 0 {
			continue
		}
		attr, val, _ := bytes.Cut(parts[i], moxierun.Lit("="))
		_ = attr
		_ = val
		lowerAttr, isASCII := ascii.ToLower(attr)
		_ = lowerAttr
		_ = isASCII
		if !isASCII {
			continue
		}
		val, _, ok = parseCookieValue(val, false)
		if !ok {
			c.Unparsed = moxierun.Push(c.Unparsed, parts[i])
			continue
		}
		switch {
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("samesite")):
			lowerVal, asci2 := ascii.ToLower(val)
			if !asci2 {
				c.SameSite = SameSiteDefaultMode
				continue
			}
			switch {
			case moxierun.BytesEqual(lowerVal, moxierun.Lit("lax")):
				c.SameSite = SameSiteLaxMode
			case moxierun.BytesEqual(lowerVal, moxierun.Lit("strict")):
				c.SameSite = SameSiteStrictMode
			case moxierun.BytesEqual(lowerVal, moxierun.Lit("none")):
				c.SameSite = SameSiteNoneMode
			default:
				c.SameSite = SameSiteDefaultMode
			}
			continue
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("secure")):
			c.Secure = true
			continue
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("httponly")):
			c.HttpOnly = true
			continue
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("domain")):
			c.Domain = val
			continue
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("max-age")):
			secs, err := strconv.Atoi(val)
			if err != nil || secs != 0 && val[0] == '0' {
				break
			}
			if secs <= 0 {
				secs = -1
			}
			c.MaxAge = secs
			continue
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("expires")):
			c.RawExpires = val
			exptime, err := time.Parse(time.RFC1123, val)
			if err != nil {
				exptime, err = time.Parse(moxierun.Lit("Mon, 02-Jan-2006 15:04:05 MST"), val)
				if err != nil {
					c.Expires = time.Time{}
					break
				}
			}
			c.Expires = exptime.UTC()
			continue
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("path")):
			c.Path = val
			continue
		case moxierun.BytesEqual(lowerAttr, moxierun.Lit("partitioned")):
			c.Partitioned = true
			continue
		}
		c.Unparsed = moxierun.Push(c.Unparsed, parts[i])
	}
	return c, nil
}

func readSetCookies(h Header) (rcookie []*Cookie) {
	var cookieCount int32 = int32(len(h[string("Set-Cookie")]))
	_ = cookieCount
	if cookieCount == 0 {
		return []*Cookie{}
	}

	if !cookieNumWithinMax(cookieCount) {
		return []*Cookie{}
	}
	cookies := make([]*Cookie, 0, cookieCount)
	_ = cookies
	for _, line := range h[string("Set-Cookie")] {
		_ = line
		if cookie, err := ParseSetCookie(line); err == nil {
			cookies = moxierun.Push(cookies, cookie)
		}
	}
	return cookies
}

func SetCookie(w ResponseWriter, cookie *Cookie) {
	if v := cookie.String(); int32(len(v)) != 0 {
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Add(moxierun.Lit("Set-Cookie"), v)
		}()
	}
}

func (c *Cookie) String() (rs string) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Cookie).String called on nil"))
	}
	if c == nil || !isToken(c.Name) {
		return string(moxierun.Lit(""))
	}

	var extraCookieLength int32 = 110
	_ = extraCookieLength
	var b bytes.Buffer
	_ = b
	b.Grow(int32(len(c.Name)) + int32(len(c.Value)) + int32(len(c.Domain)) + int32(len(c.Path)) + extraCookieLength)
	b.WriteString([]byte(c.Name))
	b.WriteRune('=')
	b.WriteString([]byte(sanitizeCookieValue(c.Value, c.Quoted)))
	if int32(len(c.Path)) > 0 {
		b.WriteString(moxierun.Lit("; Path="))
		b.WriteString([]byte(sanitizeCookiePath(c.Path)))
	}
	if int32(len(c.Domain)) > 0 {
		if validCookieDomain(c.Domain) {

			d := []byte(c.Domain)
			_ = d
			if d[0] == '.' {
				d = []byte(d[1:])
			}
			b.WriteString(moxierun.Lit("; Domain="))
			b.WriteString([]byte(d))
		} else {
			log.Printf(moxierun.Lit("net/http: invalid Cookie.Domain %q; dropping domain attribute"), moxierun.AsStringer(c.Domain))
		}
	}
	buf := make([]byte, 0, 29)
	_ = buf
	if validCookieExpires(c.Expires) {
		b.WriteString(moxierun.Lit("; Expires="))
		buf = moxierun.Resize(buf, 0)
		buf = func() []byte {
			__moxie_recv := c.Expires.UTC()
			_ = __moxie_recv
			return __moxie_recv.AppendFormat(buf, TimeFormat)
		}()
		b.Write(buf)
	}
	if c.MaxAge > 0 {
		b.WriteString(moxierun.Lit("; Max-Age="))
		buf = moxierun.Resize(buf, 0)
		buf = strconv.AppendInt(buf, int64(c.MaxAge), 10)
		b.Write(buf)
	} else if c.MaxAge < 0 {
		b.WriteString(moxierun.Lit("; Max-Age=0"))
	}
	if c.HttpOnly {
		b.WriteString(moxierun.Lit("; HttpOnly"))
	}
	if c.Secure {
		b.WriteString(moxierun.Lit("; Secure"))
	}
	switch c.SameSite {
	case SameSiteDefaultMode:

	case SameSiteNoneMode:
		b.WriteString(moxierun.Lit("; SameSite=None"))
	case SameSiteLaxMode:
		b.WriteString(moxierun.Lit("; SameSite=Lax"))
	case SameSiteStrictMode:
		b.WriteString(moxierun.Lit("; SameSite=Strict"))
	}
	if c.Partitioned {
		b.WriteString(moxierun.Lit("; Partitioned"))
	}
	return string(b.String())
}

func (c *Cookie) Valid() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Cookie).Valid called on nil"))
	}
	if c == nil {
		return errors.New(moxierun.Lit("http: nil Cookie"))
	}
	if !isToken(c.Name) {
		return errors.New(moxierun.Lit("http: invalid Cookie.Name"))
	}
	if !c.Expires.IsZero() && !validCookieExpires(c.Expires) {
		return errors.New(moxierun.Lit("http: invalid Cookie.Expires"))
	}
	for i := int32(0); i < int32(len(c.Value)); i++ {
		if !validCookieValueByte(c.Value[i]) {
			return fmt.Errorf(moxierun.Lit("http: invalid byte %q in Cookie.Value"), c.Value[i])
		}
	}
	if int32(len(c.Path)) > 0 {
		for i := int32(0); i < int32(len(c.Path)); i++ {
			if !validCookiePathByte(c.Path[i]) {
				return fmt.Errorf(moxierun.Lit("http: invalid byte %q in Cookie.Path"), c.Path[i])
			}
		}
	}
	if int32(len(c.Domain)) > 0 {
		if !validCookieDomain(c.Domain) {
			return errors.New(moxierun.Lit("http: invalid Cookie.Domain"))
		}
	}
	if c.Partitioned {
		if !c.Secure {
			return errors.New(moxierun.Lit("http: partitioned cookies must be set with Secure"))
		}
	}
	return nil
}

func readCookies(h Header, filter []byte) (rcookie []*Cookie) {
	lines := h[string("Cookie")]
	_ = lines
	if int32(len(lines)) == 0 {
		return []*Cookie{}
	}
	var cookieCount int32 = 0
	_ = cookieCount
	for _, line := range lines {
		_ = line
		cookieCount += bytes.Count(line, moxierun.Lit(";")) + 1
	}
	if !cookieNumWithinMax(cookieCount) {
		return []*Cookie{}
	}
	cookies := make([]*Cookie, 0, int32(len(lines))+bytes.Count(lines[0], moxierun.Lit(";")))
	_ = cookies
	for _, line := range lines {
		_ = line
		line = textproto.TrimString(line)
		var part []byte
		_ = part
		for int32(len(line)) > 0 {

			part, line, _ = bytes.Cut(line, moxierun.Lit(";"))
			part = textproto.TrimString([]byte(part))
			if int32(len(part)) == 0 {
				continue
			}
			name, val, _ := bytes.Cut([]byte(part), moxierun.Lit("="))
			_ = name
			_ = val
			name = textproto.TrimString(name)
			if !isToken(name) {
				continue
			}
			if int32(len(filter)) != 0 && !moxierun.BytesEqual([]byte(filter), name) {
				continue
			}
			val, quoted, ok := parseCookieValue(val, true)
			_ = val
			_ = quoted
			_ = ok
			if !ok {
				continue
			}
			cookies = moxierun.Push(cookies, &Cookie{Name: name, Value: val, Quoted: quoted})
		}
	}
	return cookies
}

func validCookieDomain(v []byte) (rok bool) {
	if isCookieDomainName(v) {
		return true
	}
	if !moxierun.BytesEqual(net.ParseIP([]byte(v)), nil) && !bytes.Contains([]byte(v), moxierun.Lit(":")) {
		return true
	}
	return false
}

func validCookieExpires(t time.Time) (rok bool) {

	return t.Year() >= 1601
}

func isCookieDomainName(s []byte) (rok bool) {
	if int32(len(s)) == 0 {
		return false
	}
	if int32(len(s)) > 255 {
		return false
	}
	if s[0] == '.' {

		s = []byte(s[1:])
	}
	last := byte('.')
	_ = last
	ok := false
	_ = ok
	var partlen int32 = 0
	_ = partlen
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		switch {
		default:
			return false
		case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z':

			ok = true
			partlen++
		case '0' <= c && c <= '9':

			partlen++
		case c == '-':

			if last == '.' {
				return false
			}
			partlen++
		case c == '.':

			if last == '.' || last == '-' {
				return false
			}
			if partlen > 63 || partlen == 0 {
				return false
			}
			partlen = 0
		}
		last = c
	}
	if last == '-' || partlen > 63 {
		return false
	}
	return ok
}

func sanitizeCookieName(n []byte) (rs []byte) {
	return []byte(func() []byte {
		__moxie_recv := bytes.NewReplacer(moxierun.Lit("\n"), moxierun.Lit("-"), moxierun.Lit("\r"), moxierun.Lit("-"))
		_ = __moxie_recv
		return __moxie_recv.Replace([]byte(n))
	}())
}

func sanitizeCookieValue(v []byte, quoted bool) (rs []byte) {
	v = []byte(sanitizeOrWarn(moxierun.Lit("Cookie.Value"), validCookieValueByte, v))
	if int32(len(v)) == 0 {
		return []byte(v)
	}
	if bytes.ContainsAny([]byte(v), moxierun.Lit(" ,")) || quoted {
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit(`"`), []byte(v), moxierun.Lit(`"`)}))
	}
	return []byte(v)
}

func validCookieValueByte(b byte) (rok bool) {
	return 0x20 <= b && b < 0x7f && b != '"' && b != ';' && b != '\\'
}

func sanitizeCookiePath(v []byte) (rs []byte) {
	return []byte(sanitizeOrWarn(moxierun.Lit("Cookie.Path"), validCookiePathByte, v))
}

func validCookiePathByte(b byte) (rok bool) {
	return 0x20 <= b && b < 0x7f && b != ';'
}

func sanitizeOrWarn(fieldName []byte, valid func(byte) bool, v []byte) (rs []byte) {
	ok := true
	_ = ok
	for i := int32(0); i < int32(len(v)); i++ {
		if valid(v[i]) {
			continue
		}
		log.Printf(moxierun.Lit("net/http: invalid byte %q in %s; dropping invalid bytes"), moxierun.AsStringerUint32(v[i]), moxierun.AsStringer(fieldName))
		ok = false
		break
	}
	if ok {
		return []byte(v)
	}
	buf := make([]byte, 0, int32(len(v)))
	_ = buf
	for i := int32(0); i < int32(len(v)); i++ {
		if b := v[i]; valid(b) {
			buf = moxierun.Push(buf, b)
		}
	}
	return []byte(buf)
}

func parseCookieValue(raw []byte, allowDoubleQuote bool) (value []byte, quoted bool, ok bool) {

	if allowDoubleQuote && int32(len(raw)) > 1 && raw[0] == '"' && raw[int32(len(raw))-1] == '"' {
		raw = []byte(raw[1 : int32(len(raw))-1])
		quoted = true
	}
	for i := int32(0); i < int32(len(raw)); i++ {
		if !validCookieValueByte(raw[i]) {
			return moxierun.Lit(""), quoted, false
		}
	}
	return []byte(raw), quoted, true
}
