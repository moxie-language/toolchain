package http

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/net/url"
)

func _use121() (rok bool) { return false }

type serveMux121 struct {
	m     map[string]muxEntry
	es    []muxEntry
	hosts bool
}

type muxEntry struct {
	h       Handler
	pattern []byte
}

func (mux *serveMux121) handle(patter2 []byte, handler Handler) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serveMux121).handle called on nil"))
	}
	if int32(len(patter2)) == 0 {
		moxierun.Fatal(moxierun.Lit("http: invalid pattern"))
	}
	if handler == nil {
		moxierun.Fatal(moxierun.Lit("http: nil handler"))
	}
	if _, exist := mux.m[string(patter2)]; exist {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("http: multiple registrations for "), []byte(patter2)))
	}
	if mux.m == nil {
		mux.m = map[string]muxEntry{}
	}
	e := muxEntry{h: handler, pattern: patter2}
	_ = e
	mux.m[string(patter2)] = e
	if patter2[int32(len(patter2))-1] == '/' {
		mux.es = appendSorted(mux.es, e)
	}
	if patter2[0] != '/' {
		mux.hosts = true
	}
}

func appendSorted(es []muxEntry, e muxEntry) (rmuxEntry []muxEntry) {
	var n int32 = int32(len(es))
	_ = n

	i := int32(0)
	_ = i
	var j int32 = n
	_ = j
	for i < j {
		mid := (i + j) / 2
		_ = mid
		if int32(len(es[mid].pattern)) < int32(len(e.pattern)) {
			i = mid + 1
		} else {
			j = mid
		}
	}

	out := make([]muxEntry, 0, n+1)
	_ = out
	out = moxierun.Push(out, moxierun.Reslice(es, int32(0), int32(i))...)
	out = moxierun.Push(out, e)
	out = moxierun.Push(out, moxierun.Reslice(es, int32(i), int32(len(es)))...)
	return out
}

func (mux *serveMux121) handleFunc(patter3 []byte, handler func(ResponseWriter, *Request)) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serveMux121).handleFunc called on nil"))
	}
	if handler == nil {
		moxierun.Fatal(moxierun.Lit("http: nil handler"))
	}
	mux.handle(patter3, func() Handler {
		__moxie_iface_tmp := HandlerFunc(handler)
		return &__moxie_iface_tmp
	}())
}

func (mux *serveMux121) findHandler(r *Request) (h Handler, patter4 []byte) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serveMux121).findHandler called on nil"))
	}

	if moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("CONNECT")) {

		if u, ok := mux.redirectToPathSlash(r.URL.Host, r.URL.Path, r.URL); ok {
			return moxierun.Clone(RedirectHandler(u.String(), StatusMovedPermanently)), []byte(u.Path)
		}
		return mux.handler(r.Host, r.URL.Path)
	}

	host := []byte(stripHostPort(r.Host))
	_ = host
	pat2 := []byte(cleanPath(r.URL.Path))
	_ = pat2

	if u, ok := mux.redirectToPathSlash(host, pat2, r.URL); ok {
		return moxierun.Clone(RedirectHandler(u.String(), StatusMovedPermanently)), []byte(u.Path)
	}
	if !moxierun.BytesEqual([]byte(pat2), []byte(r.URL.Path)) {
		_, patter4 = mux.handler(host, pat2)
		u := &url.URL{Path: []byte(pat2), RawQuery: []byte(r.URL.RawQuery)}
		_ = u
		return moxierun.Clone(RedirectHandler(u.String(), StatusMovedPermanently)), []byte(patter4)
	}
	return mux.handler(host, r.URL.Path)
}

func (mux *serveMux121) handler(host []byte, pat3 []byte) (h Handler, patter5 []byte) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serveMux121).handler called on nil"))
	}

	if mux.hosts {
		h, patter5 = mux.match(moxierun.Concat([]byte(host), []byte(pat3)))
	}
	if h == nil {
		h, patter5 = mux.match(pat3)
	}
	if h == nil {
		h, patter5 = NotFoundHandler(), moxierun.Lit("")
	}
	return h, patter5
}

func (mux *serveMux121) match(pat4 []byte) (h Handler, patter6 []byte) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serveMux121).match called on nil"))
	}

	v, ok := mux.m[string(pat4)]
	_ = v
	_ = ok
	if ok {
		return moxierun.Clone(v.h), []byte(v.pattern)
	}

	for _, e := range mux.es {
		_ = e
		if bytes.HasPrefix(pat4, e.pattern) {
			return moxierun.Clone(e.h), []byte(e.pattern)
		}
	}
	return nil, moxierun.Lit("")
}

func (mux *serveMux121) redirectToPathSlash(host []byte, pat5 []byte, u *url.URL) (ruRL *url.URL, rok bool) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serveMux121).redirectToPathSlash called on nil"))
	}
	shouldRedirect := mux.shouldRedirectRLocked(host, pat5)
	_ = shouldRedirect
	if !shouldRedirect {
		return u, false
	}
	pat5 = moxierun.Concat([]byte(pat5), moxierun.Lit("/"))
	u = &url.URL{Path: pat5, RawQuery: []byte(u.RawQuery)}
	return u, true
}

func (mux *serveMux121) shouldRedirectRLocked(host []byte, pat6 []byte) (rok bool) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serveMux121).shouldRedirectRLocked called on nil"))
	}
	p := [][]byte{pat6, moxierun.Concat([]byte(host), []byte(pat6))}
	_ = p
	for _, c := range p {
		_ = c
		if _, exist := mux.m[string(c)]; exist {
			return false
		}
	}
	var n int32 = int32(len(pat6))
	_ = n
	if n == 0 {
		return false
	}
	for _, c := range p {
		_ = c
		if _, exist := mux.m[string(moxierun.Concat([]byte(c), moxierun.Lit("/")))]; exist {
			return pat6[n-1] != '/'
		}
	}
	return false
}

//mxtogo:generated stringer
func (v serveMux121) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v muxEntry) String() string {
	return string(moxierun.Render(v))
}
