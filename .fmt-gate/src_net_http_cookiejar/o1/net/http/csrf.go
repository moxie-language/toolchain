package http

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net/url"
)

type CrossOriginProtection struct {
	bypass  *ServeMux
	trusted map[string]bool
	deny    *Handler
}

func NewCrossOriginProtection() (rcrossOriginProtection *CrossOriginProtection) {
	return &CrossOriginProtection{}
}

func (c *CrossOriginProtection) AddTrustedOrigin(origin []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*CrossOriginProtection).AddTrustedOrigin called on nil"))
	}
	u, err := url.Parse(origin)
	_ = u
	_ = err
	if err != nil {
		return fmt.Errorf(moxierun.Lit("invalid origin %q: %w"), origin, err)
	}
	if int32(len(u.Scheme)) == 0 {
		return fmt.Errorf(moxierun.Lit("invalid origin %q: scheme is required"), origin)
	}
	if int32(len(u.Host)) == 0 {
		return fmt.Errorf(moxierun.Lit("invalid origin %q: host is required"), origin)
	}
	if int32(len(u.Path)) != 0 || int32(len(u.RawQuery)) != 0 || int32(len(u.Fragment)) != 0 {
		return fmt.Errorf(moxierun.Lit("invalid origin %q: path, query, and fragment are not allowed"), origin)
	}
	if c.trusted == nil {
		c.trusted = map[string]bool{}
	}
	c.trusted[string(origin)] = true
	return nil
}

type noopHandler struct {
}

func (x noopHandler) ServeHTTP(ResponseWriter, *Request) {
}

var sentinelHandler Handler

type _csrfInitDoneState struct {
	done bool
}

var _csrfInitDone = &_csrfInitDoneState{}

func csrfInitOnce() {
	if _csrfInitDone.done {
		return
	}
	_csrfInitDone.done = true
	initCsrfSentinel()
}

func initCsrfSentinel() { sentinelHandler = &noopHandler{} }

func (c *CrossOriginProtection) AddInsecureBypassPattern(patter2 []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*CrossOriginProtection).AddInsecureBypassPattern called on nil"))
	}
	csrfInitOnce()
	if c.bypass == nil {
		c.bypass = NewServeMux()
	}
	c.bypass.Handle(patter2, sentinelHandler)
}

func (c *CrossOriginProtection) SetDenyHandler(h Handler) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*CrossOriginProtection).SetDenyHandler called on nil"))
	}
	if h == nil {
		c.deny = nil
		return
	}
	c.deny = &h
}

func (c *CrossOriginProtection) Check(req *Request) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*CrossOriginProtection).Check called on nil"))
	}
	switch {
	case moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("GET")), moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("HEAD")), moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("OPTIONS")):

		return nil
	}
	switch {
	case moxierun.BytesEqual([]byte(req.Header.Get(moxierun.Lit(moxierun.Lit(moxierun.Lit("Sec-Fetch-Site"))))), moxierun.Lit("")):

	case moxierun.BytesEqual([]byte(req.Header.Get(moxierun.Lit(moxierun.Lit(moxierun.Lit("Sec-Fetch-Site"))))), moxierun.Lit("same-origin")), moxierun.BytesEqual([]byte(req.Header.Get(moxierun.Lit(moxierun.Lit(moxierun.Lit("Sec-Fetch-Site"))))), moxierun.Lit("none")):
		return nil
	default:
		if c.isRequestExempt(req) {
			return nil
		}
		return errCrossOriginRequest
	}
	origin := []byte(req.Header.Get(moxierun.Lit("Origin")))
	_ = origin
	if int32(len(origin)) == 0 {

		return nil
	}
	if o, err := url.Parse([]byte(origin)); err == nil && moxierun.BytesEqual([]byte(o.Host), []byte(req.Host)) {

		return nil
	}
	if c.isRequestExempt(req) {
		return nil
	}
	return errCrossOriginRequestFromOldBrowser
}

func (c *CrossOriginProtection) isRequestExempt(req *Request) (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*CrossOriginProtection).isRequestExempt called on nil"))
	}
	csrfInitOnce()
	if bypass := c.bypass; bypass != nil {
		if h, _ := bypass.Handler(req); h == sentinelHandler {

			return true
		}
	}
	origin := []byte(req.Header.Get(moxierun.Lit("Origin")))
	_ = origin

	return int32(len(origin)) != 0 && c.trusted[string(origin)]
}

type crossOriginHandler struct {
	c *CrossOriginProtection
	h Handler
}

func (x *crossOriginHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*crossOriginHandler).ServeHTTP called on nil"))
	}
	if err := x.c.Check(r); err != nil {
		if deny := x.c.deny; deny != nil {
			(*deny).ServeHTTP(w, r)
			return
		}
		Error(w, err.Error(), StatusForbidden)
		return
	}
	x.h.ServeHTTP(w, r)
}

func (c *CrossOriginProtection) Handler(h Handler) (rhandler Handler) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*CrossOriginProtection).Handler called on nil"))
	}
	return &crossOriginHandler{c: c, h: h}
}

//mxtogo:generated stringer
func (v CrossOriginProtection) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v noopHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v _csrfInitDoneState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v crossOriginHandler) String() string {
	return string(moxierun.Render(v))
}
