package cookiejar

import (
	"moxieout/bytes"
	"moxieout/cmp"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/http"
	"moxieout/net/http/internal/ascii"
	"moxieout/net/url"
	"moxieout/slices"
	"moxieout/time"
)

type PublicSuffixList interface {
	PublicSuffix(domain []byte) []byte
	String() string
}

type Options struct {
	PublicSuffixList PublicSuffixList
}

type Jar struct {
	psList     PublicSuffixList
	entries    map[string]map[string]entry
	nextSeqNum uint64
}

func New(o *Options) (rjar *Jar, rerr error) {
	jar := &Jar{entries: map[string]map[string]entry{}}
	_ = jar
	if o != nil {
		jar.psList = o.PublicSuffixList
	}
	return jar, nil
}

type entry struct {
	Name       []byte
	Value      []byte
	Quoted     bool
	Domain     []byte
	Path       []byte
	SameSite   []byte
	Secure     bool
	HttpOnly   bool
	Persistent bool
	HostOnly   bool
	Expires    time.Time
	Creation   time.Time
	LastAccess time.Time
	seqNum     uint64
}

func (e *entry) id() (rb []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*entry).id called on nil"))
	}
	return []byte(fmt.Sprintf(moxierun.Lit("%s;%s;%s"), e.Domain, e.Path, e.Name))
}

func (e *entry) shouldSend(https bool, host []byte, path []byte) (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*entry).shouldSend called on nil"))
	}
	return e.domainMatch(host) && e.pathMatch(path) && (https || !e.Secure)
}

func (e *entry) domainMatch(host []byte) (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*entry).domainMatch called on nil"))
	}
	if moxierun.BytesEqual(e.Domain, host) {
		return true
	}
	return !e.HostOnly && hasDotSuffix(host, e.Domain)
}

func (e *entry) pathMatch(requestPath []byte) (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*entry).pathMatch called on nil"))
	}
	if moxierun.BytesEqual(requestPath, e.Path) {
		return true
	}
	if bytes.HasPrefix(requestPath, e.Path) {
		if e.Path[int32(len(e.Path))-1] == '/' {
			return true
		} else if requestPath[int32(len(e.Path))] == '/' {
			return true
		}
	}
	return false
}

func hasDotSuffix(s []byte, suffix []byte) (rok bool) {
	return int32(len(s)) > int32(len(suffix)) && s[int32(len(s))-int32(len(suffix))-1] == '.' && moxierun.BytesEqual(moxierun.Reslice(s, int32(int32(len(s))-int32(len(suffix))), int32(len(s))), suffix)
}

func (j *Jar) Cookies(u *url.URL) (cookies []*http.Cookie) {
	if j == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*Jar).Cookies called on nil"))
	}
	return j.cookies(u, time.Now())
}

func (j *Jar) cookies(u *url.URL, now time.Time) (cookies []*http.Cookie) {
	if j == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*Jar).cookies called on nil"))
	}
	if !moxierun.BytesEqual([]byte(u.Scheme), moxierun.Lit("http")) && !moxierun.BytesEqual([]byte(u.Scheme), moxierun.Lit("https")) {
		return cookies
	}
	host, err := canonicalHost(u.Host)
	_ = host
	_ = err
	if err != nil {
		return cookies
	}
	key := jarKey(host, j.psList)
	_ = key
	submap := j.entries[string(key)]
	_ = submap
	if submap == nil {
		return cookies
	}
	https := moxierun.BytesEqual([]byte(u.Scheme), moxierun.Lit("https"))
	_ = https
	path := []byte(u.Path)
	_ = path
	if int32(len(path)) == 0 {
		path = moxierun.Lit("/")
	}
	modified := false
	_ = modified
	var selected []entry
	_ = selected
	for _, id := range moxierun.SortedKeys(submap) {
		_ = id
		e := submap[id]
		_ = e
		if e.Persistent && !e.Expires.After(now) {
			delete(submap, string(id))
			modified = true
			continue
		}
		if !e.shouldSend(https, host, path) {
			continue
		}
		e.LastAccess = now
		submap[string(id)] = e
		selected = moxierun.Push(selected, e)
		modified = true
	}

	if modified {
		if int32(len(submap)) == 0 {
			delete(j.entries, string(key))
		} else {
			j.entries[string(key)] = submap
		}
	}

	slices.SortFunc(selected, func(a entry, b entry) int32 {
		if r := moxierun.CompareText(b.Path, a.Path); r != 0 {
			return r
		}
		if r := a.Creation.Compare(b.Creation); r != 0 {
			return r
		}
		return cmp.Compare(a.seqNum, b.seqNum)
	})
	for _, e := range selected {
		_ = e
		cookies = moxierun.Push(cookies, &http.Cookie{Name: e.Name, Value: e.Value, Quoted: e.Quoted})
	}
	return cookies
}

func (j *Jar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	if j == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*Jar).SetCookies called on nil"))
	}
	j.setCookies(u, cookies, time.Now())
}

func (j *Jar) setCookies(u *url.URL, cookies []*http.Cookie, now time.Time) {
	if j == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*Jar).setCookies called on nil"))
	}
	if int32(len(cookies)) == 0 {
		return
	}
	if !moxierun.BytesEqual([]byte(u.Scheme), moxierun.Lit("http")) && !moxierun.BytesEqual([]byte(u.Scheme), moxierun.Lit("https")) {
		return
	}
	host, err := canonicalHost(u.Host)
	_ = host
	_ = err
	if err != nil {
		return
	}
	key := jarKey(host, j.psList)
	_ = key
	defPath := defaultPath(u.Path)
	_ = defPath
	submap := j.entries[string(key)]
	_ = submap
	modified := false
	_ = modified
	for _, cookie := range cookies {
		_ = cookie
		e, remove, er2 := j.newEntry(cookie, now, defPath, host)
		_ = e
		_ = remove
		_ = er2
		if er2 != nil {
			continue
		}
		id := e.id()
		_ = id
		if remove {
			if submap != nil {
				if _, ok := submap[string(id)]; ok {
					delete(submap, string(id))
					modified = true
				}
			}
			continue
		}
		if submap == nil {
			submap = map[string]entry{}
		}
		if old, ok := submap[string(id)]; ok {
			e.Creation = old.Creation
			e.seqNum = old.seqNum
		} else {
			e.Creation = now
			e.seqNum = j.nextSeqNum
			j.nextSeqNum++
		}
		e.LastAccess = now
		submap[string(id)] = e
		modified = true
	}
	if modified {
		if int32(len(submap)) == 0 {
			delete(j.entries, string(key))
		} else {
			j.entries[string(key)] = submap
		}
	}
}

func canonicalHost(host []byte) (rb []byte, rerr error) {
	var err error
	_ = err
	if hasPort(host) {
		host, _, err = net.SplitHostPort(host)
		if err != nil {
			return moxierun.Lit(""), err
		}
	}

	host = bytes.TrimSuffix(host, moxierun.Lit("."))
	encoded, err := toASCII(host)
	_ = encoded
	_ = err
	if err != nil {
		return moxierun.Lit(""), err
	}

	lower, _ := ascii.ToLower(encoded)
	_ = lower
	return []byte(lower), nil
}

func hasPort(host []byte) (rok bool) {
	colons := bytes.Count(host, moxierun.Lit(":"))
	_ = colons
	if colons == 0 {
		return false
	}
	if colons == 1 {
		return true
	}
	return host[0] == '[' && bytes.Contains(host, moxierun.Lit("]:"))
}

func jarKey(host []byte, psl PublicSuffixList) (rb []byte) {
	if isIP(host) {
		return []byte(host)
	}
	var i int32
	_ = i
	if psl == nil {
		i = bytes.LastIndex(host, moxierun.Lit("."))
		if i <= 0 {
			return []byte(host)
		}
	} else {
		suffix := psl.PublicSuffix(host)
		_ = suffix
		if moxierun.BytesEqual(suffix, host) {
			return []byte(host)
		}
		i = int32(len(host)) - int32(len(suffix))
		if i <= 0 || host[i-1] != '.' {

			return []byte(host)
		}

	}
	prevDot := bytes.LastIndex(moxierun.Reslice(host, int32(0), int32(i-1)), moxierun.Lit("."))
	_ = prevDot
	return []byte(moxierun.Reslice(host, int32(prevDot+1), int32(len(host))))
}

func isIP(host []byte) (rok bool) {
	if bytes.ContainsAny(host, moxierun.Lit(":%")) {

		return true
	}
	return !moxierun.BytesEqual(net.ParseIP(host), nil)
}

func defaultPath(path []byte) (rb []byte) {
	if int32(len(path)) == 0 || path[0] != '/' {
		return moxierun.Lit("/")
	}
	i := bytes.LastIndex(path, moxierun.Lit("/"))
	_ = i
	if i == 0 {
		return moxierun.Lit("/")
	}
	return []byte(moxierun.Reslice(path, int32(0), int32(i)))
}

func (j *Jar) newEntry(c *http.Cookie, now time.Time, defPath []byte, host []byte) (e entry, remove bool, err error) {
	if j == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*Jar).newEntry called on nil"))
	}
	e.Name = []byte(c.Name)
	if int32(len(c.Path)) == 0 || c.Path[0] != '/' {
		e.Path = defPath
	} else {
		e.Path = []byte(c.Path)
	}
	e.Domain, e.HostOnly, err = j.domainAndType(host, c.Domain)
	if err != nil {
		return moxierun.Clone(e), false, err
	}

	if c.MaxAge < 0 {
		return moxierun.Clone(e), true, nil
	} else if c.MaxAge > 0 {
		e.Expires = now.Add(time.Duration(c.MaxAge) * time.Second)
		e.Persistent = true
	} else {
		if c.Expires.IsZero() {
			e.Expires = _endOfTime()
			e.Persistent = false
		} else {
			if !c.Expires.After(now) {
				return moxierun.Clone(e), true, nil
			}
			e.Expires = c.Expires
			e.Persistent = true
		}
	}
	e.Value = []byte(c.Value)
	e.Quoted = c.Quoted
	e.Secure = c.Secure
	e.HttpOnly = c.HttpOnly
	switch c.SameSite {
	case http.SameSiteDefaultMode:
		e.SameSite = moxierun.Lit("SameSite")
	case http.SameSiteStrictMode:
		e.SameSite = moxierun.Lit("SameSite=Strict")
	case http.SameSiteLaxMode:
		e.SameSite = moxierun.Lit("SameSite=Lax")
	}
	return moxierun.Clone(e), false, nil
}

func _endOfTime() (rtime time.Time) {
	return time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC())
}

func (j *Jar) domainAndType(host []byte, domain []byte) (rb []byte, rok bool, rerr error) {
	if j == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: cookiejar.(*Jar).domainAndType called on nil"))
	}
	if int32(len(domain)) == 0 {

		return []byte(host), true, nil
	}
	if isIP(host) {

		if !moxierun.BytesEqual(host, domain) {
			return moxierun.Lit(""), false, errIllegalDomain
		}

		return []byte(host), true, nil
	}

	domain = bytes.TrimPrefix(domain, moxierun.Lit("."))
	if int32(len(domain)) == 0 || domain[0] == '.' {

		return moxierun.Lit(""), false, errMalformedDomain
	}
	domain, isASCII := ascii.ToLower(domain)
	_ = domain
	_ = isASCII
	if !isASCII {

		return moxierun.Lit(""), false, errMalformedDomain
	}
	if domain[int32(len(domain))-1] == '.' {

		return moxierun.Lit(""), false, errMalformedDomain
	}

	if j.psList != nil {
		if ps := j.psList.PublicSuffix(domain); int32(len(ps)) != 0 && !hasDotSuffix(domain, ps) {
			if moxierun.BytesEqual(host, domain) {

				return []byte(host), true, nil
			}
			return moxierun.Lit(""), false, errIllegalDomain
		}
	}

	if !moxierun.BytesEqual(host, domain) && !hasDotSuffix(host, domain) {
		return moxierun.Lit(""), false, errIllegalDomain
	}
	return []byte(domain), false, nil
}

var errIllegalDomain error

var errMalformedDomain error

func init() {
	errIllegalDomain = errors.New(moxierun.Lit("cookiejar: illegal cookie domain attribute"))
	errMalformedDomain = errors.New(moxierun.Lit("cookiejar: malformed cookie domain attribute"))
}

//mxtogo:generated stringer
func (v Options) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Jar) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v entry) String() string {
	return string(moxierun.Render(v))
}
