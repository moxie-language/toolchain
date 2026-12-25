package http

import (
	"moxieout/context"
	"moxieout/crypto/tls"
	"moxieout/encoding/base64"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/log"
	"moxieout/moxierun"
	"moxieout/net/http/internal/ascii"
	"moxieout/net/url"

	"moxieout/bytes"
	"moxieout/time"
)

type Client struct {
	Transport     RoundTripper
	CheckRedirect func(req *Request, via []*Request) error
	Jar           CookieJar
	Timeout       time.Duration
}

type _defaultClientDoneState struct {
	done bool
}

var _defaultClientDone = &_defaultClientDoneState{}

var _defaultClientVal *Client

func DefaultClient() (rclient *Client) {
	if !_defaultClientDone.done {
		_defaultClientDone.done = true
		initDefaultClient()
	}
	return _defaultClientVal
}

func initDefaultClient() { _defaultClientVal = &Client{} }

type RoundTripper interface {
	RoundTrip(*Request) (*Response, error)
}

func refererForURL(lastReq *url.URL, newReq *url.URL, explicitRef []byte) (rs []byte) {

	if moxierun.BytesEqual([]byte(lastReq.Scheme), moxierun.Lit("https")) && moxierun.BytesEqual([]byte(newReq.Scheme), moxierun.Lit("http")) {
		return moxierun.Lit("")
	}
	if int32(len(explicitRef)) != 0 {
		return []byte(explicitRef)
	}
	referer := lastReq.String()
	_ = referer
	if lastReq.User != nil {

		auth := moxierun.Concat([]byte(lastReq.User.String()), moxierun.Lit("@"))
		_ = auth
		referer = string(bytes.Replace([]byte(referer), auth, moxierun.Lit(""), 1))
	}
	return []byte(referer)
}

func (c *Client) send(req *Request, deadline time.Time) (resp *Response, cs *cancelState, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).send called on nil"))
	}
	if c.Jar != nil {
		for _, cookie := range c.Jar.Cookies(req.URL) {
			_ = cookie
			req.AddCookie(cookie)
		}
	}
	resp, cs, err = send(req, c.transport(), deadline)
	if err != nil {
		return nil, cs, err
	}
	if c.Jar != nil {
		if rc := resp.Cookies(); int32(len(rc)) > 0 {
			c.Jar.SetCookies(req.URL, rc)
		}
	}
	return resp, nil, nil
}

func (c *Client) deadline() (rtime time.Time) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).deadline called on nil"))
	}
	if c.Timeout > 0 {
		return func() time.Time {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.Add(c.Timeout)
		}()
	}
	return time.Time{}
}

func (c *Client) transport() (rroundTripper RoundTripper) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).transport called on nil"))
	}
	if c.Transport != nil {
		return c.Transport
	}
	return DefaultTransport()
}

var ErrSchemeMismatch error

func forkRequest(reqp **Request, ireq *Request) {
	if *reqp == ireq {
		clone := &Request{}
		_ = clone
		*clone = *ireq
		*reqp = clone
	}
}

func send(ireq *Request, rt RoundTripper, deadline time.Time) (resp *Response, cs *cancelState, err error) {
	req := ireq
	_ = req
	if rt == nil {
		req.closeBody()
		return nil, &cancelState{}, errors.New(moxierun.Lit("http: no Client.Transport or DefaultTransport"))
	}
	if req.URL == nil {
		req.closeBody()
		return nil, &cancelState{}, errors.New(moxierun.Lit("http: nil Request.URL"))
	}
	if int32(len(req.RequestURI)) != 0 {
		req.closeBody()
		return nil, &cancelState{}, errors.New(moxierun.Lit("http: Request.RequestURI can't be set in client requests"))
	}

	if req.Header == nil {
		forkRequest(&req, ireq)
		req.Header = Header{}
	}
	if u := req.URL.User; u != nil && int32(len(req.Header.Get(moxierun.Lit("Authorization")))) == 0 {
		username := []byte(u.Username())
		_ = username
		password, _ := u.Password()
		_ = password
		forkRequest(&req, ireq)
		req.Header = cloneOrMakeHeader(ireq.Header)
		req.Header.Set(moxierun.Lit("Authorization"), moxierun.Concat(moxierun.Lit("Basic "), []byte(basicAuth(username, password))))
	}
	if !deadline.IsZero() {
		forkRequest(&req, ireq)
	}
	cs = setRequestCancel(req, rt, deadline)
	resp, err = rt.RoundTrip(req)
	if err != nil {
		cs.stop()
		if resp != nil {
			log.Printf(moxierun.Lit("RoundTripper returned a response & error; ignoring response"))
		}
		if tlsErr, ok := moxierun.AssertOK[tls.RecordHeaderError](err); ok {

			if moxierun.BytesEqual(tlsErr.RecordHeader, moxierun.Lit("HTTP/")) {
				err = ErrSchemeMismatch
			}
		}
		return nil, cs, err
	}
	if resp == nil {
		return nil, cs, fmt.Errorf(moxierun.Lit("http: RoundTripper implementation returned a nil *Response with a nil error"))
	}
	if resp.Body == nil {

		if resp.ContentLength > 0 && !moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("HEAD")) {
			return nil, cs, fmt.Errorf(moxierun.Lit("http: RoundTripper implementation returned a *Response with content length %d but a nil Body"), resp.ContentLength)
		}
		resp.Body = io.NopCloser(bytes.NewReader(moxierun.Lit("")))
	}
	if !deadline.IsZero() {
		resp.Body = &cancelTimerBody{cs: cs, rc: resp.Body}
	}
	return resp, nil, nil
}

func timeBeforeContextDeadline(t time.Time, ctx context.Context) (rok bool) {
	d, ok := ctx.Deadline()
	_ = d
	_ = ok
	if !ok {
		return true
	}
	return t.Before(d)
}

func knownRoundTripperImpl(rt RoundTripper, req *Request) (rok bool) {
	switch t := rt.(type) {
	case *Transport:
		if altRT := t.alternateRoundTripper(req); altRT != nil {
			return knownRoundTripperImpl(altRT, req)
		}
		return true
	case *http2Transport, *http2noDialH2RoundTripper:
		return true
	}

	return false
}

type cancelState struct {
	req        *Request
	rt         RoundTripper
	deadline   time.Time
	clockBased bool
	cancel     chan struct {
	}
	stopTimerCh chan struct {
	}
	stopDone     bool
	cancelCtx    context.CancelFunc
	cancelCtxSet bool
	timer        *time.Timer
	timedOut     bool
}

func (c *cancelState) doCancel() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*cancelState).doCancel called on nil"))
	}
	if c.cancel != nil {
		close(c.cancel)
	}
	if c.rt == nil || c.req == nil {
		return
	}

	type canceler interface {
		CancelRequest(*Request)
	}

	if v, ok := c.rt.(canceler); ok {
		v.CancelRequest(c.req)
	}
}

func (c *cancelState) stop() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*cancelState).stop called on nil"))
	}
	if c.stopDone {
		return
	}
	c.stopDone = true
	if c.stopTimerCh != nil {
		close(c.stopTimerCh)
	}
	if c.cancelCtxSet {
		c.cancelCtx.Cancel()
	}
}

func (c *cancelState) didTimeout() (ok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*cancelState).didTimeout called on nil"))
	}
	if c.clockBased {
		return func() bool {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.After(c.deadline)
		}()
	}
	return c.timedOut
}

func (c *cancelState) run(initialReqCancel <-chan struct {
}) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*cancelState).run called on nil"))
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-initialReqCancel:
				c.doCancel()
				c.timer.Stop()
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-c.timer.C:
						c.timedOut = true
						c.doCancel()
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-c.stopTimerCh:
								c.timer.Stop()
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								select {
								case <-initialReqCancel:
									c.doCancel()
									c.timer.Stop()
								case <-c.timer.C:
									c.timedOut = true
									c.doCancel()
								case <-c.stopTimerCh:
									c.timer.Stop()
								}
							}
						}
					}
				}
			}
		}
	}

}

func setRequestCancel(req *Request, rt RoundTripper, deadline time.Time) (cs *cancelState) {
	cs = &cancelState{req: req, rt: rt, deadline: deadline}
	if deadline.IsZero() {
		return cs
	}
	knownTransport := knownRoundTripperImpl(rt, req)
	_ = knownTransport
	oldCtx := req.Context()
	_ = oldCtx
	if req.Cancel == nil && knownTransport {

		if !timeBeforeContextDeadline(deadline, oldCtx) {
			return cs
		}
		var cancelCtxDeadline context.CancelFunc
		_ = cancelCtxDeadline
		req.ctx, cancelCtxDeadline = context.WithDeadline(oldCtx, deadline)
		cs.cancelCtx = cancelCtxDeadline
		cs.cancelCtxSet = true
		cs.clockBased = true
		return cs
	}
	initialReqCancel := req.Cancel
	_ = initialReqCancel
	var cancelCtx context.CancelFunc
	_ = cancelCtx
	if timeBeforeContextDeadline(deadline, oldCtx) {
		req.ctx, cancelCtx = context.WithDeadline(oldCtx, deadline)
		cs.cancelCtx = cancelCtx
		cs.cancelCtxSet = true
	}
	cs.cancel = make(chan struct {
	}, 1)
	req.Cancel = cs.cancel
	cs.stopTimerCh = make(chan struct {
	}, 1)
	cs.timer = time.NewTimer(time.Until(deadline))
	cs.run(initialReqCancel)
	return cs
}

func basicAuth(username []byte, password []byte) (rs []byte) {
	auth := moxierun.ConcatN([][]byte{[]byte(username), moxierun.Lit(":"), []byte(password)})
	_ = auth
	return []byte(func() []byte {
		__moxie_recv := base64.StdEncoding()
		_ = __moxie_recv
		return __moxie_recv.EncodeToString([]byte(auth))
	}())
}

func Get(urlStr []byte) (resp *Response, err error) {
	return func() (*Response, error) {
		__moxie_recv := DefaultClient()
		_ = __moxie_recv
		return __moxie_recv.Get(urlStr)
	}()
}

func (c *Client) Get(urlStr []byte) (resp *Response, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).Get called on nil"))
	}
	req, err := NewRequest(moxierun.Lit("GET"), urlStr, nil)
	_ = req
	_ = err
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}

var ErrUseLastResponse error

var errClosed error

func (c *Client) checkRedirect(req *Request, via []*Request) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).checkRedirect called on nil"))
	}
	fn := c.CheckRedirect
	_ = fn
	if fn == nil {
		fn = defaultCheckRedirect
	}
	return fn(req, via)
}

func redirectBehavior(reqMethod []byte, resp *Response, ireq *Request) (redirectMethod []byte, shouldRedirect bool, includeBody bool) {
	switch resp.StatusCode {
	case 301, 302, 303:
		redirectMethod = []byte(reqMethod)
		shouldRedirect = true
		includeBody = false

		if !moxierun.BytesEqual([]byte(reqMethod), moxierun.Lit("GET")) && !moxierun.BytesEqual([]byte(reqMethod), moxierun.Lit("HEAD")) {
			redirectMethod = moxierun.Lit("GET")
		}
	case 307, 308:
		redirectMethod = []byte(reqMethod)
		shouldRedirect = true
		includeBody = true
		if ireq.GetBody == nil && ireq.outgoingLength() != 0 {

			shouldRedirect = false
		}
	}
	return []byte(redirectMethod), shouldRedirect, includeBody
}

func urlErrorOp(method []byte) (rs []byte) {
	if int32(len(method)) == 0 {
		return moxierun.Lit("Get")
	}
	if lowerMethod, ok := ascii.ToLower([]byte(method)); ok {
		return []byte(moxierun.Concat([]byte(method[:1]), moxierun.Reslice(lowerMethod, int32(1), int32(len(lowerMethod)))))
	}
	return []byte(method)
}

func (c *Client) Do(req *Request) (rresponse *Response, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).Do called on nil"))
	}
	return c.do(req)
}

func (c *Client) do(req *Request) (retres *Response, reterr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).do called on nil"))
	}
	if req.URL == nil {
		req.closeBody()
		return nil, &url.Error{Op: []byte(urlErrorOp(req.Method)), Err: errors.New(moxierun.Lit("http: nil Request.URL"))}
	}
	_ = *c
	var (
		deadline      = c.deadline()
		reqs          []*Request
		resp          *Response
		hcopy         = c.makeHeadersCopier(req)
		reqBodyClosed = false

		redirectMethod        []byte
		includeBody           = true
		stripSensitiveHeaders = false
	)
	_ = deadline
	_ = reqs
	_ = resp
	_ = hcopy
	_ = reqBodyClosed
	_ = redirectMethod
	_ = includeBody
	_ = stripSensitiveHeaders

	for {

		if int32(len(reqs)) > 0 {
			loc := []byte(resp.Header.Get(moxierun.Lit("Location")))
			_ = loc
			if int32(len(loc)) == 0 {

				return resp, nil
			}
			u, er2 := req.URL.Parse([]byte(loc))
			_ = u
			_ = er2
			if er2 != nil {
				resp.closeBody()
				return nil, doURLError(reqBodyClosed, req, resp, reqs, fmt.Errorf(moxierun.Lit("failed to parse Location header %q: %v"), loc, er2))
			}
			host := moxierun.Lit("")
			_ = host
			if int32(len(req.Host)) != 0 && !moxierun.BytesEqual([]byte(req.Host), []byte(req.URL.Host)) {

				if absU, _ := url.Parse([]byte(loc)); absU != nil && !absU.IsAbs() {
					host = []byte(req.Host)
				}
			}
			ireq := reqs[0]
			_ = ireq
			req = &Request{Method: []byte(redirectMethod), Response: resp, URL: u, Header: Header{}, Host: host, Cancel: ireq.Cancel, ctx: ireq.ctx}
			if includeBody && ireq.GetBody != nil {
				req.Body, er2 = ireq.GetBody.getBody()
				if er2 != nil {
					resp.closeBody()
					return nil, doURLError(reqBodyClosed, req, resp, reqs, er2)
				}
				req.GetBody = ireq.GetBody
				req.ContentLength = ireq.ContentLength
			}

			if !stripSensitiveHeaders && !moxierun.BytesEqual([]byte(reqs[0].URL.Host), []byte(req.URL.Host)) {
				if !shouldCopyHeaderOnRedirect(reqs[0].URL, req.URL) {
					stripSensitiveHeaders = true
				}
			}
			hcopy.copyHeaders(req, stripSensitiveHeaders)

			if ref := []byte(refererForURL(reqs[int32(len(reqs))-1].URL, req.URL, req.Header.Get(moxierun.Lit("Referer")))); int32(len(ref)) != 0 {
				req.Header.Set(moxierun.Lit("Referer"), ref)
			}
			er2 = c.checkRedirect(req, reqs)

			if er2 == ErrUseLastResponse {
				return resp, nil
			}

			var maxBodySlurpSize int64 = 2 << 10
			_ = maxBodySlurpSize
			if resp.ContentLength == -1 || resp.ContentLength <= maxBodySlurpSize {
				io.CopyN(io.Discard(), resp.Body, maxBodySlurpSize)
			}
			resp.Body.Close()
			if er2 != nil {

				ue := doURLError(reqBodyClosed, req, resp, reqs, er2)
				_ = ue
				ue.(*url.Error).URL = []byte(loc)
				return resp, ue
			}
		}
		reqs = moxierun.Push(reqs, req)
		var err error
		_ = err
		var cs *cancelState
		_ = cs
		if resp, cs, err = c.send(req, deadline); err != nil {

			reqBodyClosed = true
			if !deadline.IsZero() && cs.didTimeout() {
				err = &timeoutError{moxierun.Concat([]byte(err.Error()), moxierun.Lit(" (Client.Timeout exceeded while awaiting headers)"))}
			}
			return nil, doURLError(reqBodyClosed, req, resp, reqs, err)
		}
		var shouldRedirect, includeBodyOnHop bool
		_ = shouldRedirect
		_ = includeBodyOnHop
		redirectMethod, shouldRedirect, includeBodyOnHop = redirectBehavior(req.Method, resp, reqs[0])
		if !shouldRedirect {
			return resp, nil
		}
		if !includeBodyOnHop {

			includeBody = false
		}
		req.closeBody()
	}
	panic("moxie: unreachable")
}

func doURLError(reqBodyClosed bool, req *Request, resp *Response, reqs []*Request, err error) (rerr error) {

	if !reqBodyClosed {
		req.closeBody()
	}
	var urlStr []byte
	_ = urlStr
	if resp != nil && resp.Request != nil {
		urlStr = []byte(stripPassword(resp.Request.URL))
	} else {
		urlStr = []byte(stripPassword(req.URL))
	}
	return &url.Error{Op: []byte(urlErrorOp(reqs[0].Method)), URL: []byte(urlStr), Err: err}
}

type headersCopier struct {
	cl       *Client
	ireqhdr  Header
	icookies map[string][]*Cookie
}

func (c *Client) makeHeadersCopier(ireq *Request) (rhc *headersCopier) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).makeHeadersCopier called on nil"))
	}

	hc := &headersCopier{cl: c, ireqhdr: cloneOrMakeHeader(ireq.Header)}
	_ = hc
	if c.Jar != nil && int32(len(ireq.Header.Get(moxierun.Lit("Cookie")))) != 0 {
		hc.icookies = map[string][]*Cookie{}
		for _, ck := range ireq.Cookies() {
			_ = ck
			hc.icookies[string(ck.Name)] = moxierun.Push(hc.icookies[string(ck.Name)], ck)
		}
	}
	return hc
}

func (hc *headersCopier) copyHeaders(req *Request, stripSensitiveHeaders bool) {
	if hc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*headersCopier).copyHeaders called on nil"))
	}

	if hc.cl.Jar != nil && hc.icookies != nil {
		var changed bool
		_ = changed
		resp := req.Response
		_ = resp
		for _, ck := range resp.Cookies() {
			_ = ck
			if _, ok := hc.icookies[string(ck.Name)]; ok {
				delete(hc.icookies, string(ck.Name))
				changed = true
			}
		}
		if changed {
			hc.ireqhdr.Del(moxierun.Lit("Cookie"))
			var ss [][]byte
			_ = ss
			for _, __moxie_key := range moxierun.SortedKeys(hc.icookies) {
				_ = __moxie_key
				cs := hc.icookies[__moxie_key]
				_ = cs
				for _, ck := range cs {
					_ = ck
					ss = moxierun.Push(ss, moxierun.ConcatN([][]byte{[]byte(ck.Name), moxierun.Lit("="), []byte(ck.Value)}))
				}
			}
			moxierun.SortText(ss)
			hc.ireqhdr.Set(moxierun.Lit("Cookie"), bytes.Join(ss, moxierun.Lit("; ")))
		}
	}
	for _, k := range moxierun.SortedKeys(hc.ireqhdr) {
		_ = k
		vv := hc.ireqhdr[k]
		_ = vv
		sensitive := false
		_ = sensitive
		switch {
		case moxierun.BytesEqual([]byte(CanonicalHeaderKey(k)), moxierun.Lit("Authorization")), moxierun.BytesEqual([]byte(CanonicalHeaderKey(k)), moxierun.Lit("Www-Authenticate")), moxierun.BytesEqual([]byte(CanonicalHeaderKey(k)), moxierun.Lit("Cookie")), moxierun.BytesEqual([]byte(CanonicalHeaderKey(k)), moxierun.Lit("Cookie2")), moxierun.BytesEqual([]byte(CanonicalHeaderKey(k)), moxierun.Lit("Proxy-Authorization")), moxierun.BytesEqual([]byte(CanonicalHeaderKey(k)), moxierun.Lit("Proxy-Authenticate")):
			sensitive = true
		}
		if !(sensitive && stripSensitiveHeaders) {
			req.Header[string(k)] = vv
		}
	}

}

func defaultCheckRedirect(req *Request, via []*Request) (rerr error) {
	if int32(len(via)) >= 10 {
		return errors.New(moxierun.Lit("stopped after 10 redirects"))
	}
	return nil
}

func Post(urlStr []byte, contentType []byte, bodyReader io.Reader) (resp *Response, err error) {
	return func() (*Response, error) {
		__moxie_recv := DefaultClient()
		_ = __moxie_recv
		return __moxie_recv.Post(urlStr, contentType, bodyReader)
	}()
}

func (c *Client) Post(urlStr []byte, contentType []byte, bodyReader io.Reader) (resp *Response, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).Post called on nil"))
	}
	req, err := NewRequest(moxierun.Lit("POST"), urlStr, bodyReader)
	_ = req
	_ = err
	if err != nil {
		return nil, err
	}
	req.Header.Set(moxierun.Lit("Content-Type"), contentType)
	return c.Do(req)
}

func PostForm(urlStr []byte, data url.Values) (resp *Response, err error) {
	return func() (*Response, error) {
		__moxie_recv := DefaultClient()
		_ = __moxie_recv
		return __moxie_recv.PostForm(urlStr, data)
	}()
}

func (c *Client) PostForm(urlStr []byte, data url.Values) (resp *Response, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).PostForm called on nil"))
	}
	return c.Post(urlStr, moxierun.Lit("application/x-www-form-urlencoded"), bytes.NewReader([]byte(data.Encode())))
}

func Head(urlStr []byte) (resp *Response, err error) {
	return func() (*Response, error) {
		__moxie_recv := DefaultClient()
		_ = __moxie_recv
		return __moxie_recv.Head(urlStr)
	}()
}

func (c *Client) Head(urlStr []byte) (resp *Response, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).Head called on nil"))
	}
	req, err := NewRequest(moxierun.Lit("HEAD"), urlStr, nil)
	_ = req
	_ = err
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}

func (c *Client) CloseIdleConnections() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Client).CloseIdleConnections called on nil"))
	}
	type closeIdler interface {
		CloseIdleConnections()
	}

	if tr, ok := c.transport().(closeIdler); ok {
		tr.CloseIdleConnections()
	}
}

type cancelTimerBody struct {
	cs *cancelState
	rc io.ReadCloser
}

func (b *cancelTimerBody) Read(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*cancelTimerBody).Read called on nil"))
	}
	n, err = b.rc.Read(p)
	if err == nil {
		return n, nil
	}
	if err == io.EOF {
		return n, err
	}
	if b.cs.didTimeout() {
		err = &timeoutError{moxierun.Concat([]byte(err.Error()), moxierun.Lit(" (Client.Timeout or context cancellation while reading body)"))}
	}
	return n, err
}

func (b *cancelTimerBody) Close() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*cancelTimerBody).Close called on nil"))
	}
	err := b.rc.Close()
	_ = err
	b.cs.stop()
	return err
}

func shouldCopyHeaderOnRedirect(initial *url.URL, dest *url.URL) (rok bool) {

	ihost := []byte(idnaASCIIFromURL(initial))
	_ = ihost
	dhost := []byte(idnaASCIIFromURL(dest))
	_ = dhost
	return isDomainOrSubdomain(dhost, ihost)
}

func isDomainOrSubdomain(sub []byte, parent []byte) (rok bool) {
	if moxierun.BytesEqual([]byte(sub), []byte(parent)) {
		return true
	}

	if bytes.ContainsAny([]byte(sub), moxierun.Lit(":%")) {
		return false
	}

	if !bytes.HasSuffix([]byte(sub), []byte(parent)) {
		return false
	}
	return sub[int32(len(sub))-int32(len(parent))-1] == '.'
}

func stripPassword(u *url.URL) (rs []byte) {
	_, passSet := u.User.Password()
	_ = passSet
	if passSet {
		return []byte(bytes.Replace([]byte(u.String()), moxierun.Concat([]byte(u.User.String()), moxierun.Lit("@")), moxierun.Concat([]byte(u.User.Username()), moxierun.Lit(":***@")), 1))
	}
	return []byte(u.String())
}

//mxtogo:generated stringer
func (v Client) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v _defaultClientDoneState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cancelState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v headersCopier) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cancelTimerBody) String() string {
	return string(moxierun.Render(v))
}
