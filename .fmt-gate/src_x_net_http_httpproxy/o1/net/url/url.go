package url

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/path"
	"moxieout/strconv"
)

type Error struct {
	Op  []byte
	URL []byte
	Err error
}

func (e *Error) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Error).Unwrap called on nil"))
	}
	return e.Err
}

func (e Error) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("%s %q: %s"), e.Op, e.URL, e.Err))
}

func (e Error) String() (rs string) { return string(e.Error()) }

func (e *Error) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Error).Timeout called on nil"))
	}
	t, ok := e.Err.(interface {
		Timeout() bool
	})
	_ = t
	_ = ok

	return ok && t.Timeout()
}

func (e *Error) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Error).Temporary called on nil"))
	}
	t, ok := e.Err.(interface {
		Temporary() bool
	})
	_ = t
	_ = ok

	return ok && t.Temporary()
}

var upperhex = moxierun.Lit("0123456789ABCDEF")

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
	default:
		moxierun.Fatal(moxierun.Lit("invalid hex character"))
	}
	panic("moxie: unreachable")
}

type encoding int32

const (
	encodePath           encoding = 1 + 0
	encodePathSegment             = encoding(1 + 1)
	encodeHost                    = encoding(1 + 2)
	encodeZone                    = encoding(1 + 3)
	encodeUserPassword            = encoding(1 + 4)
	encodeQueryComponent          = encoding(1 + 5)
	encodeFragment                = encoding(1 + 6)
)

type EscapeError []byte

func (e EscapeError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("invalid URL escape "), []byte(strconv.Quote([]byte(e)))))
}

func (e EscapeError) String() (rs string) { return string(e.Error()) }

type InvalidHostError []byte

func (e InvalidHostError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("invalid character "), []byte(strconv.Quote([]byte(e))), moxierun.Lit(" in host name")}))
}

func (e InvalidHostError) String() (rs string) { return string(e.Error()) }

func shouldEscape(c byte, mode encoding) (rok bool) {

	if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' {
		return false
	}
	if mode == encodeHost || mode == encodeZone {

		switch c {
		case '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', ':', '[', ']', '<', '>', '"':
			return false
		}
	}
	switch c {
	case '-', '_', '.', '~':
		return false
	case '$', '&', '+', ',', '/', ':', ';', '=', '?', '@':

		switch mode {
		case encodePath:

			return c == '?'
		case encodePathSegment:

			return c == '/' || c == ';' || c == ',' || c == '?'
		case encodeUserPassword:

			return c == '@' || c == '/' || c == '?' || c == ':'
		case encodeQueryComponent:

			return true
		case encodeFragment:

			return false
		}
	}
	if mode == encodeFragment {

		switch c {
		case '!', '(', ')', '*':
			return false
		}
	}

	return true
}

func QueryUnescape(s []byte) (rs []byte, rerr error) {
	return unescape(s, encodeQueryComponent)
}

func PathUnescape(s []byte) (rs []byte, rerr error) {
	return unescape(s, encodePathSegment)
}

func unescape(s []byte, mode encoding) (rs []byte, rerr error) {
	var n int32 = 0
	_ = n
	hasPlus := false
	_ = hasPlus
	for i := int32(0); i < int32(len(s)); {
		switch s[i] {
		case '%':
			n++
			if i+2 >= int32(len(s)) || !ishex(s[i+1]) || !ishex(s[i+2]) {
				s = []byte(s[i:])
				if int32(len(s)) > 3 {
					s = []byte(moxierun.Resize(s, 3))
				}
				return moxierun.Lit(""), func() error {
					__moxie_iface := EscapeError(s)
					return &__moxie_iface
				}()
			}

			if mode == encodeHost && unhex(s[i+1]) < 8 && !moxierun.BytesEqual([]byte(s[i:i+3]), moxierun.Lit("%25")) {
				return moxierun.Lit(""), func() error {
					__moxie_iface := EscapeError(s[i : i+3])
					return &__moxie_iface
				}()
			}
			if mode == encodeZone {

				v := unhex(s[i+1])<<4 | unhex(s[i+2])
				_ = v
				if !moxierun.BytesEqual([]byte(s[i:i+3]), moxierun.Lit("%25")) && v != ' ' && shouldEscape(v, encodeHost) {
					return moxierun.Lit(""), func() error {
						__moxie_iface := EscapeError(s[i : i+3])
						return &__moxie_iface
					}()
				}
			}
			i += 3
		case '+':
			hasPlus = mode == encodeQueryComponent
			i++
		default:
			if (mode == encodeHost || mode == encodeZone) && s[i] < 0x80 && shouldEscape(s[i], mode) {
				return moxierun.Lit(""), func() error {
					__moxie_iface := InvalidHostError(s[i : i+1])
					return &__moxie_iface
				}()
			}
			i++
		}
	}
	if n == 0 && !hasPlus {
		return []byte(s), nil
	}
	var t bytes.Buffer
	_ = t
	t.Grow(int32(len(s)) - 2*n)
	for i := int32(0); i < int32(len(s)); i++ {
		switch s[i] {
		case '%':
			t.WriteByte(unhex(s[i+1])<<4 | unhex(s[i+2]))
			i += 2
		case '+':
			if mode == encodeQueryComponent {
				t.WriteByte(' ')
			} else {
				t.WriteByte('+')
			}
		default:
			t.WriteByte(s[i])
		}
	}
	return []byte(t.String()), nil
}

func QueryEscape(s []byte) (rs []byte) {
	return []byte(escape(s, encodeQueryComponent))
}

func PathEscape(s []byte) (rs []byte) { return []byte(escape(s, encodePathSegment)) }

func escape(s []byte, mode encoding) (rs []byte) {
	var (
		spaceCount int32 = int32(0)
		hexCount   int32 = int32(0)
	)
	_ = spaceCount
	_ = hexCount
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if shouldEscape(c, mode) {
			if c == ' ' && mode == encodeQueryComponent {
				spaceCount++
			} else {
				hexCount++
			}
		}
	}
	if spaceCount == 0 && hexCount == 0 {
		return []byte(s)
	}
	buf := make([]byte, 64)
	_ = buf
	var t []byte
	_ = t
	var required int32 = int32(len(s)) + 2*hexCount
	_ = required
	if required <= int32(len(buf)) {
		t = moxierun.Reslice(buf, int32(0), int32(required))
	} else {
		t = make([]byte, required)
	}
	if hexCount == 0 {
		copy(t, s)
		for i := int32(0); i < int32(len(s)); i++ {
			if s[i] == ' ' {
				t[i] = '+'
			}
		}
		return []byte(t)
	}
	var j int32 = 0
	_ = j
	for i := int32(0); i < int32(len(s)); i++ {
		switch c := s[i]; {
		case c == ' ' && mode == encodeQueryComponent:
			t[j] = '+'
			j++
		case shouldEscape(c, mode):
			t[j] = '%'
			t[j+1] = upperhex[c>>4]
			t[j+2] = upperhex[c&15]
			j += 3
		default:
			t[j] = s[i]
			j++
		}
	}
	return []byte(t)
}

type URL struct {
	Scheme      []byte
	Opaque      []byte
	User        *Userinfo
	Host        []byte
	Path        []byte
	RawPath     []byte
	OmitHost    bool
	ForceQuery  bool
	RawQuery    []byte
	Fragment    []byte
	RawFragment []byte
}

func User(username []byte) (ruserinfo *Userinfo) {
	return &Userinfo{[]byte(username), moxierun.Lit(""), false}
}

func UserPassword(username []byte, password []byte) (ruserinfo *Userinfo) {
	return &Userinfo{[]byte(username), []byte(password), true}
}

type Userinfo struct {
	username    []byte
	password    []byte
	passwordSet bool
}

func (u *Userinfo) Username() (rs []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Userinfo).Username called on nil"))
	}
	if u == nil {
		return moxierun.Lit("")
	}
	return []byte(u.username)
}

func (u *Userinfo) Password() (rs []byte, rok bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Userinfo).Password called on nil"))
	}
	if u == nil {
		return moxierun.Lit(""), false
	}
	return []byte(u.password), u.passwordSet
}

func (u *Userinfo) String() (rs string) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Userinfo).String called on nil"))
	}
	if u == nil {
		return string(moxierun.Lit(""))
	}
	s := []byte(escape(u.username, encodeUserPassword))
	_ = s
	if u.passwordSet {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(":"), []byte(escape(u.password, encodeUserPassword))})
	}
	return string(s)
}

func getScheme(rawURL []byte) (scheme []byte, rest []byte, err error) {
	for i := int32(0); i < int32(len(rawURL)); i++ {
		c := rawURL[i]
		_ = c
		switch {
		case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z':

		case '0' <= c && c <= '9' || c == '+' || c == '-' || c == '.':
			if i == 0 {
				return moxierun.Lit(""), []byte(rawURL), nil
			}
		case c == ':':
			if i == 0 {
				return moxierun.Lit(""), moxierun.Lit(""), errors.New(moxierun.Lit("missing protocol scheme"))
			}
			return []byte(rawURL[:i]), []byte(rawURL[i+1:]), nil
		default:

			return moxierun.Lit(""), []byte(rawURL), nil
		}
	}
	return moxierun.Lit(""), []byte(rawURL), nil
}

func Parse(rawURL []byte) (ruRL *URL, rerr error) {

	u, frag, _ := bytes.Cut([]byte(rawURL), moxierun.Lit("#"))
	_ = u
	_ = frag
	url, err := parse(u, false)
	_ = url
	_ = err
	if err != nil {
		return nil, &Error{moxierun.Lit("parse"), u, err}
	}
	if int32(len(frag)) == 0 {
		return url, nil
	}
	if err = url.setFragment(frag); err != nil {
		return nil, &Error{moxierun.Lit("parse"), []byte(rawURL), err}
	}
	return url, nil
}

func ParseRequestURI(rawURL []byte) (ruRL *URL, rerr error) {
	url, err := parse(rawURL, true)
	_ = url
	_ = err
	if err != nil {
		return nil, &Error{moxierun.Lit("parse"), []byte(rawURL), err}
	}
	return url, nil
}

func parse(rawURL []byte, viaRequest bool) (ruRL *URL, rerr error) {
	var rest []byte
	_ = rest
	var err error
	_ = err
	if stringContainsCTLByte(rawURL) {
		return nil, errors.New(moxierun.Lit("net/url: invalid control character in URL"))
	}
	if int32(len(rawURL)) == 0 && viaRequest {
		return nil, errors.New(moxierun.Lit("empty url"))
	}
	url := &URL{}
	_ = url
	if moxierun.BytesEqual([]byte(rawURL), moxierun.Lit("*")) {
		url.Path = moxierun.Lit("*")
		return url, nil
	}

	if url.Scheme, rest, err = getScheme(rawURL); err != nil {
		return nil, err
	}
	url.Scheme = bytes.ToLower([]byte(url.Scheme))
	if bytes.HasSuffix([]byte(rest), moxierun.Lit("?")) && bytes.Count([]byte(rest), moxierun.Lit("?")) == 1 {
		url.ForceQuery = true
		rest = []byte(moxierun.Resize(rest, int32(len(rest))-1))
	} else {
		rest, url.RawQuery, _ = bytes.Cut([]byte(rest), moxierun.Lit("?"))
	}
	if !bytes.HasPrefix([]byte(rest), moxierun.Lit("/")) {
		if int32(len(url.Scheme)) != 0 {

			url.Opaque = []byte(rest)
			return url, nil
		}
		if viaRequest {
			return nil, errors.New(moxierun.Lit("invalid URI for request"))
		}

		if segment, _, _ := bytes.Cut([]byte(rest), moxierun.Lit("/")); bytes.Contains(segment, moxierun.Lit(":")) {

			return nil, errors.New(moxierun.Lit("first path segment in URL cannot contain colon"))
		}
	}
	if (int32(len(url.Scheme)) != 0 || !viaRequest && !bytes.HasPrefix([]byte(rest), moxierun.Lit("///"))) && bytes.HasPrefix([]byte(rest), moxierun.Lit("//")) {
		var authority []byte
		_ = authority
		authority, rest = rest[2:], moxierun.Lit("")
		if i := bytes.Index([]byte(authority), moxierun.Lit("/")); i >= 0 {
			authority, rest = authority[:i], authority[i:]
		}
		url.User, url.Host, err = parseAuthority(authority)
		if err != nil {
			return nil, err
		}
	} else if int32(len(url.Scheme)) != 0 && bytes.HasPrefix([]byte(rest), moxierun.Lit("/")) {

		url.OmitHost = true
	}

	if perr := url.setPath(rest); perr != nil {
		return nil, perr
	}
	return url, nil
}

func parseAuthority(authority []byte) (user *Userinfo, host []byte, err error) {
	i := bytes.LastIndex([]byte(authority), moxierun.Lit("@"))
	_ = i
	if i < 0 {
		host, err = parseHost(authority)
	} else {
		host, err = parseHost(authority[i+1:])
	}
	if err != nil {
		return nil, moxierun.Lit(""), err
	}
	if i < 0 {
		return nil, []byte(host), nil
	}
	userinfo := []byte(authority[:i])
	_ = userinfo
	if !validUserinfo(userinfo) {
		return nil, moxierun.Lit(""), errors.New(moxierun.Lit("net/url: invalid userinfo"))
	}
	if !bytes.Contains([]byte(userinfo), moxierun.Lit(":")) {
		if userinfo, err = unescape(userinfo, encodeUserPassword); err != nil {
			return nil, moxierun.Lit(""), err
		}
		user = User(userinfo)
	} else {
		username, password, _ := bytes.Cut([]byte(userinfo), moxierun.Lit(":"))
		_ = username
		_ = password
		if username, err = unescape(username, encodeUserPassword); err != nil {
			return nil, moxierun.Lit(""), err
		}
		if password, err = unescape(password, encodeUserPassword); err != nil {
			return nil, moxierun.Lit(""), err
		}
		user = UserPassword(username, password)
	}
	return user, []byte(host), nil
}

func parseHost(host []byte) (rs []byte, rerr error) {
	if openBracketIdx := bytes.Index([]byte(host), moxierun.Lit("[")); openBracketIdx != -1 {

		if openBracketIdx != 0 {
			return moxierun.Lit(""), errors.New(moxierun.Lit("invalid character \"[\" in host"))
		}

		closeBracketIdx := bytes.LastIndex([]byte(host), moxierun.Lit("]"))
		_ = closeBracketIdx
		if closeBracketIdx < 0 {
			return moxierun.Lit(""), errors.New(moxierun.Lit("missing ']' in host"))
		}
		colonPort := []byte(host[closeBracketIdx+1:])
		_ = colonPort
		if !validOptionalPort(colonPort) {
			return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("invalid port %q after host"), colonPort)
		}
		unescapedColonPort, uerr := unescape(colonPort, encodeHost)
		_ = unescapedColonPort
		_ = uerr
		if uerr != nil {
			return moxierun.Lit(""), uerr
		}
		hostname := []byte(host[openBracketIdx+1 : closeBracketIdx])
		_ = hostname
		var unescapedHostname []byte
		_ = unescapedHostname

		zoneIdx := bytes.Index([]byte(hostname), moxierun.Lit("%25"))
		_ = zoneIdx
		if zoneIdx >= 0 {
			hostPart, herr := unescape(hostname[:zoneIdx], encodeHost)
			_ = hostPart
			_ = herr
			if herr != nil {
				return moxierun.Lit(""), herr
			}
			zonePart, herr := unescape(hostname[zoneIdx:], encodeZone)
			_ = zonePart
			_ = herr
			if herr != nil {
				return moxierun.Lit(""), herr
			}
			unescapedHostname = moxierun.Concat([]byte(hostPart), []byte(zonePart))
		} else {
			var zerr error
			_ = zerr
			unescapedHostname, zerr = unescape(hostname, encodeHost)
			if zerr != nil {
				return moxierun.Lit(""), zerr
			}
		}

		addr, uerr := netip.ParseAddr([]byte(unescapedHostname))
		_ = addr
		_ = uerr
		if uerr != nil {
			return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("invalid host: %w"), uerr)
		}
		if addr.Is4() || addr.Is4In6() {
			return moxierun.Lit(""), errors.New(moxierun.Lit("invalid IPv6 host"))
		}
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(unescapedHostname), moxierun.Lit("]"), []byte(unescapedColonPort)})), nil
	} else if i := bytes.LastIndex([]byte(host), moxierun.Lit(":")); i != -1 {
		colonPort := []byte(host[i:])
		_ = colonPort
		if !validOptionalPort(colonPort) {
			return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("invalid port %q after host"), colonPort)
		}
	}
	var err error
	_ = err
	if host, err = unescape(host, encodeHost); err != nil {
		return moxierun.Lit(""), err
	}
	return []byte(host), nil
}

func (u *URL) setPath(p []byte) (rerr error) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).setPath called on nil"))
	}
	decPath, err := unescape(p, encodePath)
	_ = decPath
	_ = err
	if err != nil {
		return err
	}
	u.Path = []byte(decPath)
	if escp := []byte(escape(decPath, encodePath)); moxierun.BytesEqual([]byte(p), []byte(escp)) {

		u.RawPath = moxierun.Lit("")
	} else {
		u.RawPath = []byte(p)
	}
	return nil
}

func badSetPath(*URL, []byte) (rerr error) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname badSetPath is not implemented"))
	panic("moxie: unreachable")
}

func (u *URL) EscapedPath() (rs []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).EscapedPath called on nil"))
	}
	if int32(len(u.RawPath)) != 0 && validEncoded(u.RawPath, encodePath) {
		p, err := unescape(u.RawPath, encodePath)
		_ = p
		_ = err
		if err == nil && moxierun.BytesEqual([]byte(p), []byte(u.Path)) {
			return []byte(u.RawPath)
		}
	}
	if moxierun.BytesEqual([]byte(u.Path), moxierun.Lit("*")) {
		return moxierun.Lit("*")
	}
	return []byte(escape(u.Path, encodePath))
}

func validEncoded(s []byte, mode encoding) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {

		switch s[i] {
		case '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', ':', '@':

		case '[', ']':

		case '%':

		default:
			if shouldEscape(s[i], mode) {
				return false
			}
		}
	}
	return true
}

func (u *URL) setFragment(f []byte) (rerr error) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).setFragment called on nil"))
	}
	frag, err := unescape(f, encodeFragment)
	_ = frag
	_ = err
	if err != nil {
		return err
	}
	u.Fragment = []byte(frag)
	if escf := []byte(escape(frag, encodeFragment)); moxierun.BytesEqual([]byte(f), []byte(escf)) {

		u.RawFragment = moxierun.Lit("")
	} else {
		u.RawFragment = []byte(f)
	}
	return nil
}

func (u *URL) EscapedFragment() (rs []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).EscapedFragment called on nil"))
	}
	if int32(len(u.RawFragment)) != 0 && validEncoded(u.RawFragment, encodeFragment) {
		f, err := unescape(u.RawFragment, encodeFragment)
		_ = f
		_ = err
		if err == nil && moxierun.BytesEqual([]byte(f), []byte(u.Fragment)) {
			return []byte(u.RawFragment)
		}
	}
	return []byte(escape(u.Fragment, encodeFragment))
}

func validOptionalPort(port []byte) (rok bool) {
	if int32(len(port)) == 0 {
		return true
	}
	if port[0] != ':' {
		return false
	}
	for _, b := range port[1:] {
		_ = b
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

func (u URL) String() (rs string) {
	var buf bytes.Buffer
	_ = buf
	var n int32 = int32(len(u.Scheme))
	_ = n
	if int32(len(u.Opaque)) != 0 {
		n += int32(len(u.Opaque))
	} else {
		if !u.OmitHost && (int32(len(u.Scheme)) != 0 || int32(len(u.Host)) != 0 || u.User != nil) {
			username := []byte(u.User.Username())
			_ = username
			password, _ := u.User.Password()
			_ = password
			n += int32(len(username)) + int32(len(password)) + int32(len(u.Host))
		}
		n += int32(len(u.Path))
	}
	n += int32(len(u.RawQuery)) + int32(len(u.RawFragment))
	n += int32(len(moxierun.Concat([]byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit(":"), moxierun.Lit("//")), moxierun.Lit("//")), moxierun.Lit(":")), moxierun.Lit("@")), moxierun.Lit("/")), moxierun.Lit("./")), moxierun.Lit("?"))), moxierun.Lit("#"))))
	buf.Grow(n)
	if int32(len(u.Scheme)) != 0 {
		buf.WriteString([]byte(u.Scheme))
		buf.WriteByte(':')
	}
	if int32(len(u.Opaque)) != 0 {
		buf.WriteString([]byte(u.Opaque))
	} else {
		if int32(len(u.Scheme)) != 0 || int32(len(u.Host)) != 0 || u.User != nil {
			if u.OmitHost && int32(len(u.Host)) == 0 && u.User == nil {

			} else {
				if int32(len(u.Host)) != 0 || int32(len(u.Path)) != 0 || u.User != nil {
					buf.WriteString(moxierun.Lit("//"))
				}
				if ui := u.User; ui != nil {
					buf.WriteString([]byte(ui.String()))
					buf.WriteByte('@')
				}
				if h := []byte(u.Host); int32(len(h)) != 0 {
					buf.WriteString([]byte(escape(h, encodeHost)))
				}
			}
		}
		escPath := []byte(u.EscapedPath())
		_ = escPath
		if u.OmitHost && int32(len(escPath)) >= 2 && escPath[0] == '/' && escPath[1] == '/' {

			escPath = moxierun.Concat(moxierun.Lit("%2F"), []byte(escPath[1:]))
		}
		if int32(len(escPath)) != 0 && escPath[0] != '/' && int32(len(u.Host)) != 0 {
			buf.WriteByte('/')
		}
		if buf.Len() == 0 {

			if segment, _, _ := bytes.Cut([]byte(escPath), moxierun.Lit("/")); bytes.Contains(segment, moxierun.Lit(":")) {
				buf.WriteString(moxierun.Lit("./"))
			}
		}
		buf.WriteString([]byte(escPath))
	}
	if u.ForceQuery || int32(len(u.RawQuery)) != 0 {
		buf.WriteByte('?')
		buf.WriteString([]byte(u.RawQuery))
	}
	if int32(len(u.Fragment)) != 0 {
		buf.WriteByte('#')
		buf.WriteString([]byte(u.EscapedFragment()))
	}
	return string(buf.String())
}

func (u *URL) Redacted() (rs []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).Redacted called on nil"))
	}
	if u == nil {
		return moxierun.Lit("")
	}
	ru := *u
	_ = ru
	if _, has := ru.User.Password(); has {
		ru.User = UserPassword(ru.User.Username(), moxierun.Lit("xxxxx"))
	}
	return []byte(ru.String())
}

type Values map[string][][]byte

func (v *Values) Get(key []byte) (rs []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Values).Get called on nil"))
	}
	vs := (*v)[string(key)]
	_ = vs
	if int32(len(vs)) == 0 {
		return moxierun.Lit("")
	}
	return []byte(vs[0])
}

func (v *Values) Set(key []byte, value []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Values).Set called on nil"))
	}
	(*v)[string(key)] = [][]byte{[]byte(value)}
}

func (v *Values) Add(key []byte, value []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Values).Add called on nil"))
	}
	(*v)[string(key)] = moxierun.Push((*v)[string(key)], []byte(value))
}

func (v *Values) Del(key []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Values).Del called on nil"))
	}
	delete((*v), string(key))
}

func (v *Values) Has(key []byte) (rok bool) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Values).Has called on nil"))
	}
	_, ok := (*v)[string(key)]
	_ = ok
	return ok
}

func ParseQuery(query []byte) (rvalues Values, rerr error) {
	m := Values{}
	_ = m
	err := parseQuery(m, query)
	_ = err
	return moxierun.Clone(m), err
}

func parseQuery(m Values, query []byte) (err error) {
	for int32(len(query)) != 0 {
		var key []byte
		_ = key
		key, query, _ = bytes.Cut([]byte(query), moxierun.Lit("&"))
		if bytes.Contains([]byte(key), moxierun.Lit(";")) {
			err = fmt.Errorf(moxierun.Lit("invalid semicolon separator in query"))
			continue
		}
		if int32(len(key)) == 0 {
			continue
		}
		key, value, _ := bytes.Cut([]byte(key), moxierun.Lit("="))
		_ = key
		_ = value
		key, err1 := QueryUnescape(key)
		_ = key
		_ = err1
		if err1 != nil {
			if err == nil {
				err = err1
			}
			continue
		}
		value, err1 = QueryUnescape(value)
		if err1 != nil {
			if err == nil {
				err = err1
			}
			continue
		}
		m[string(key)] = moxierun.Push(m[string(key)], value)
	}
	return err
}

func (v *Values) Encode() (rs []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*Values).Encode called on nil"))
	}
	if int32(len((*v))) == 0 {
		return moxierun.Lit("")
	}
	var buf bytes.Buffer
	_ = buf
	keys := make([][]byte, 0, int32(int32(len((*v)))))
	_ = keys
	for _, k := range moxierun.SortedKeys((*v)) {
		_ = k
		keys = moxierun.ConcatSlice(keys, [][]byte{[]byte(k)})
	}
	for i := int32(1); i < int32(int32(len(keys))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(keys[j]), []byte(keys[j-1])); j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	for _, k := range keys {
		_ = k
		vs := (*v)[string(k)]
		_ = vs
		keyEscaped := []byte(QueryEscape(k))
		_ = keyEscaped
		for _, val := range vs {
			_ = val
			if buf.Len() > 0 {
				buf.WriteByte('&')
			}
			buf.WriteString([]byte(keyEscaped))
			buf.WriteByte('=')
			buf.WriteString([]byte(QueryEscape(val)))
		}
	}
	return []byte(buf.String())
}

func resolvePath(base []byte, ref []byte) (rs []byte) {
	var full []byte
	_ = full
	if int32(len(ref)) == 0 {
		full = []byte(base)
	} else if ref[0] != '/' {
		i := bytes.LastIndex([]byte(base), moxierun.Lit("/"))
		_ = i
		full = moxierun.Concat([]byte(base[:i+1]), []byte(ref))
	} else {
		full = []byte(ref)
	}
	if int32(len(full)) == 0 {
		return moxierun.Lit("")
	}

	dst := make([]byte, 0, int32(len(full))+1)
	_ = dst
	n := int32(0)
	_ = n

	dst = moxierun.Push(dst, '/')
	n = 1
	elem := moxierun.Lit("")
	_ = elem
	remaining := []byte(full)
	_ = remaining
	first := true
	_ = first
	found := true
	_ = found
	for found {
		elem, remaining, found = bytes.Cut([]byte(remaining), moxierun.Lit("/"))
		switch {
		case moxierun.BytesEqual(elem, moxierun.Lit(".")):
			first = false
		case moxierun.BytesEqual(elem, moxierun.Lit("..")):

			cut := int32(-1)
			for j := n - 1; j >= 1; j-- {
				if dst[j] == '/' {
					cut = j
					break
				}
			}
			if cut >= 0 {
				n = cut + 1
			} else {
				n = 1
			}
			first = n == 1
		default:
			if !first {
				dst = moxierun.Push(dst, '/')
				n++
			}
			for k := int32(0); k < int32(int32(len(elem))); k++ {
				dst = moxierun.Push(dst, elem[k])
				n++
			}
			first = false
		}
	}
	if moxierun.BytesEqual(elem, moxierun.Lit(".")) || moxierun.BytesEqual(elem, moxierun.Lit("..")) {
		dst = moxierun.Push(dst, '/')
		n++
	}

	if n > 1 && dst[1] == '/' {
		return []byte(moxierun.Reslice(dst, int32(1), int32(n)))
	}
	return []byte(moxierun.Reslice(dst, int32(0), int32(n)))
}

func (u *URL) IsAbs() (rok bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).IsAbs called on nil"))
	}
	return int32(len(u.Scheme)) != 0
}

func (u *URL) Parse(ref []byte) (ruRL *URL, rerr error) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).Parse called on nil"))
	}
	refURL, err := Parse(ref)
	_ = refURL
	_ = err
	if err != nil {
		return nil, err
	}
	return u.ResolveReference(refURL), nil
}

func (u *URL) ResolveReference(ref *URL) (ruRL *URL) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).ResolveReference called on nil"))
	}
	url := *ref
	_ = url
	if int32(len(ref.Scheme)) == 0 {
		url.Scheme = []byte(u.Scheme)
	}
	if int32(len(ref.Scheme)) != 0 || int32(len(ref.Host)) != 0 || ref.User != nil {

		url.setPath(resolvePath(ref.EscapedPath(), moxierun.Lit("")))
		return &url
	}
	if int32(len(ref.Opaque)) != 0 {
		url.User = nil
		url.Host = moxierun.Lit("")
		url.Path = moxierun.Lit("")
		return &url
	}
	if int32(len(ref.Path)) == 0 && !ref.ForceQuery && int32(len(ref.RawQuery)) == 0 {
		url.RawQuery = []byte(u.RawQuery)
		if int32(len(ref.Fragment)) == 0 {
			url.Fragment = []byte(u.Fragment)
			url.RawFragment = []byte(u.RawFragment)
		}
	}
	if int32(len(ref.Path)) == 0 && int32(len(u.Opaque)) != 0 {
		url.Opaque = []byte(u.Opaque)
		url.User = nil
		url.Host = moxierun.Lit("")
		url.Path = moxierun.Lit("")
		return &url
	}

	url.Host = []byte(u.Host)
	url.User = u.User
	url.setPath(resolvePath(u.EscapedPath(), ref.EscapedPath()))
	return &url
}

func (u *URL) Query() (rvalues Values) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).Query called on nil"))
	}
	v, _ := ParseQuery(u.RawQuery)
	_ = v
	return v
}

func (u *URL) RequestURI() (rs []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).RequestURI called on nil"))
	}
	result := []byte(u.Opaque)
	_ = result
	if int32(len(result)) == 0 {
		result = []byte(u.EscapedPath())
		if int32(len(result)) == 0 {
			result = moxierun.Lit("/")
		}
	} else {
		if bytes.HasPrefix([]byte(result), moxierun.Lit("//")) {
			result = moxierun.ConcatN([][]byte{[]byte(u.Scheme), moxierun.Lit(":"), []byte(result)})
		}
	}
	if u.ForceQuery || int32(len(u.RawQuery)) != 0 {
		result = moxierun.ConcatN([][]byte{[]byte(result), moxierun.Lit("?"), []byte(u.RawQuery)})
	}
	return []byte(result)
}

func (u *URL) Hostname() (rs []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).Hostname called on nil"))
	}
	host, _ := splitHostPort(u.Host)
	_ = host
	return []byte(host)
}

func (u *URL) Port() (rs []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).Port called on nil"))
	}
	_, port := splitHostPort(u.Host)
	_ = port
	return []byte(port)
}

func splitHostPort(hostPort []byte) (host []byte, port []byte) {
	host = []byte(hostPort)
	colon := bytes.LastIndexByte([]byte(host), ':')
	_ = colon
	if colon != -1 && validOptionalPort(host[colon:]) {
		host, port = host[:colon], host[colon+1:]
	}
	if bytes.HasPrefix([]byte(host), moxierun.Lit("[")) && bytes.HasSuffix([]byte(host), moxierun.Lit("]")) {
		host = []byte(host[1 : int32(len(host))-1])
	}
	return host, port
}

func (u *URL) MarshalBinary() (text []byte, err error) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).MarshalBinary called on nil"))
	}
	return u.AppendBinary(nil)
}

func (u *URL) AppendBinary(b []byte) (rb []byte, rerr error) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).AppendBinary called on nil"))
	}
	return []byte(moxierun.Push(b, []byte(u.String())...)), nil
}

func (u *URL) UnmarshalBinary(text []byte) (rerr error) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).UnmarshalBinary called on nil"))
	}
	u1, err := Parse(text)
	_ = u1
	_ = err
	if err != nil {
		return err
	}
	*u = *u1
	return nil
}

func (u *URL) JoinPath(elem ...[]byte) (ruRL *URL) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: url.(*URL).JoinPath called on nil"))
	}
	elem = moxierun.Push([][]byte{[]byte(u.EscapedPath())}, elem...)
	var p []byte
	_ = p
	if !bytes.HasPrefix(elem[0], moxierun.Lit("/")) {

		elem[0] = moxierun.Concat(moxierun.Lit("/"), []byte(elem[0]))
		p = moxierun.Reslice(path.Join(elem...), int32(1), int32(len(path.Join(elem...))))
	} else {
		p = path.Join(elem...)
	}

	if bytes.HasSuffix(elem[int32(len(elem))-1], moxierun.Lit("/")) && !bytes.HasSuffix([]byte(p), moxierun.Lit("/")) {
		p = moxierun.Concat([]byte(p), moxierun.Lit("/"))
	}
	url := *u
	_ = url
	url.setPath(p)
	return &url
}

func validUserinfo(s []byte) (rok bool) {
	for _, r := range s {
		_ = r
		if 'A' <= r && r <= 'Z' {
			continue
		}
		if 'a' <= r && r <= 'z' {
			continue
		}
		if '0' <= r && r <= '9' {
			continue
		}
		switch r {
		case '-', '.', '_', ':', '~', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', '%':
			continue
		case '@':

			continue
		default:
			return false
		}
	}
	return true
}

func stringContainsCTLByte(s []byte) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		b := s[i]
		_ = b
		if b < ' ' || b == 0x7f {
			return true
		}
	}
	return false
}

func JoinPath(base []byte, elem ...[]byte) (result []byte, err error) {
	url, err := Parse(base)
	_ = url
	_ = err
	if err != nil {
		return result, err
	}
	result = []byte(func() string {
		__moxie_recv := url.JoinPath(elem...)
		_ = __moxie_recv
		return __moxie_recv.String()
	}())
	return result, err
}
