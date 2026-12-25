package http

import (
	"moxieout/bufio"
	"moxieout/context"
	"moxieout/crypto/tls"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/log"
	"moxieout/maps"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/http/httptrace"
	"moxieout/net/url"
	"moxieout/runtime"
	"unsafe"

	"moxieout/bytes"
	"moxieout/time"

	"moxieout/x/net/http/httpguts"
	"moxieout/x/net/http/httpproxy"
)

type _defaultTransportDoneState struct {
	done bool
}

var _defaultTransportDone = &_defaultTransportDoneState{}

var _defaultTransportVal RoundTripper

func DefaultTransport() (rroundTripper RoundTripper) {
	if !_defaultTransportDone.done {
		_defaultTransportDone.done = true
		initDefaultTransport()
	}
	return _defaultTransportVal
}

func initDefaultTransport() {
	_defaultTransportVal = &Transport{Proxy: ProxyFromEnvironment, DialContext: defaultTransportDialContext(&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}), ForceAttemptHTTP2: true, MaxIdleConns: 100, IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 10 * time.Second, ExpectContinueTimeout: 1 * time.Second}
}

var DefaultMaxIdleConnsPerHost int32 = 2

type Transport struct {
	reqCanceler            map[*Request]context.CancelCauseFunc
	altProto               map[string]RoundTripper
	Proxy                  ProxyFunc
	OnProxyConnectResponse func(ctx context.Context, proxyURL *url.URL, connectReq *Request, connectRes *Response) error
	DialContext            DialContextFunc
	Dial                   func(network []byte, addr []byte) (net.Conn, error)
	DialTLSContext         func(ctx context.Context, network []byte, addr []byte) (net.Conn, error)
	DialTLS                func(network []byte, addr []byte) (net.Conn, error)
	TLSClientConfig        *tls.Config
	TLSHandshakeTimeout    time.Duration
	DisableKeepAlives      bool
	DisableCompression     bool
	MaxIdleConns           int32
	MaxIdleConnsPerHost    int32
	MaxConnsPerHost        int32
	IdleConnTimeout        time.Duration
	ResponseHeaderTimeout  time.Duration
	ExpectContinueTimeout  time.Duration
	TLSNextProto           map[string]TransportNextProtoHandler
	ProxyConnectHeader     Header
	GetProxyConnectHeader  func(ctx context.Context, proxyURL *url.URL, target []byte) (Header, error)
	MaxResponseHeaderBytes int64
	WriteBufferSize        int32
	ReadBufferSize         int32
	nextProtoDone          bool
	h2transport            h2Transport
	tlsNextProtoWasNil     bool
	ForceAttemptHTTP2      bool
	HTTP2                  *HTTP2Config
	Protocols              *Protocols
}

func (t *Transport) writeBufferSize() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).writeBufferSize called on nil"))
	}
	if t.WriteBufferSize > 0 {
		return t.WriteBufferSize
	}
	return 4 << 10
}

func (t *Transport) readBufferSize() (rn int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).readBufferSize called on nil"))
	}
	if t.ReadBufferSize > 0 {
		return t.ReadBufferSize
	}
	return 4 << 10
}

func (t *Transport) Clone() (rtransport *Transport) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).Clone called on nil"))
	}
	if !t.nextProtoDone {
		t.nextProtoDone = true
		t.onceSetNextProtoDefaults()
	}
	t2 := &Transport{Proxy: t.Proxy, OnProxyConnectResponse: t.OnProxyConnectResponse, DialContext: t.DialContext, Dial: t.Dial, DialTLS: t.DialTLS, DialTLSContext: t.DialTLSContext, TLSHandshakeTimeout: t.TLSHandshakeTimeout, DisableKeepAlives: t.DisableKeepAlives, DisableCompression: t.DisableCompression, MaxIdleConns: t.MaxIdleConns, MaxIdleConnsPerHost: t.MaxIdleConnsPerHost, MaxConnsPerHost: t.MaxConnsPerHost, IdleConnTimeout: t.IdleConnTimeout, ResponseHeaderTimeout: t.ResponseHeaderTimeout, ExpectContinueTimeout: t.ExpectContinueTimeout, ProxyConnectHeader: t.ProxyConnectHeader.Clone(), GetProxyConnectHeader: t.GetProxyConnectHeader, MaxResponseHeaderBytes: t.MaxResponseHeaderBytes, ForceAttemptHTTP2: t.ForceAttemptHTTP2, WriteBufferSize: t.WriteBufferSize, ReadBufferSize: t.ReadBufferSize}
	_ = t2
	if t.TLSClientConfig != nil {
		t2.TLSClientConfig = t.TLSClientConfig.Clone()
	}
	if t.HTTP2 != nil {
		t2.HTTP2 = &HTTP2Config{}
		*t2.HTTP2 = *t.HTTP2
	}
	if t.Protocols != nil {
		t2.Protocols = &Protocols{}
		*t2.Protocols = *t.Protocols
	}
	if !t.tlsNextProtoWasNil {
		npm := maps.Clone(t.TLSNextProto)
		_ = npm
		if npm == nil {
			npm = map[string]TransportNextProtoHandler{}
		}
		t2.TLSNextProto = npm
	}
	return t2
}

type h2Transport interface {
	CloseIdleConnections()
}

func (t *Transport) hasCustomTLSDialer() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).hasCustomTLSDialer called on nil"))
	}
	return t.DialTLS != nil || t.DialTLSContext != nil
}

func (t *Transport) onceSetNextProtoDefaults() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).onceSetNextProtoDefaults called on nil"))
	}
	t.tlsNextProtoWasNil = (t.TLSNextProto == nil)

	if ap := t.altProto[string("https")]; ap != nil {
		if h2i, ok := ap.(h2Transport); ok {
			t.h2transport = h2i
			return
		}
	}
	if _, ok := t.TLSNextProto[string("h2")]; ok {

		return
	}
	protocols := t.protocols()
	_ = protocols
	if !protocols.HTTP2() && !protocols.UnencryptedHTTP2() {
		return
	}
	if omitBundledHTTP2 {
		return
	}
	t2, err := http2configureTransports(t)
	_ = t2
	_ = err
	if err != nil {
		log.Printf(moxierun.Lit("Error enabling Transport HTTP/2 support: %v"), moxierun.AsErrorStringer(err))
		return
	}
	t.h2transport = t2

	if limit1 := t.MaxResponseHeaderBytes; limit1 != 0 && t2.MaxHeaderListSize == 0 {
		var h2max uint32 = 1<<32 - 1
		_ = h2max
		if limit1 >= int64(h2max) {
			t2.MaxHeaderListSize = h2max
		} else {
			t2.MaxHeaderListSize = uint32(limit1)
		}
	}

	t.TLSClientConfig.NextProtos = adjustNextProtos(t.TLSClientConfig.NextProtos, protocols)
}

func (t *Transport) protocols() (rprotocols Protocols) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).protocols called on nil"))
	}
	if t.Protocols != nil {
		return *t.Protocols
	}
	var p Protocols
	_ = p
	p.SetHTTP1(true)
	switch {
	case t.TLSNextProto != nil:

		if t.TLSNextProto[string("h2")] != nil {
			p.SetHTTP2(true)
		}
	case !t.ForceAttemptHTTP2 && (t.TLSClientConfig != nil || t.Dial != nil || t.DialContext != nil || t.hasCustomTLSDialer()):

	default:
		p.SetHTTP2(true)
	}
	return p
}

type ProxyFunc interface {
	proxyFor(req *Request) (*url.URL, error)
}

type DialContextFunc interface {
	dialContext(ctx context.Context, network []byte, addr []byte) (net.Conn, error)
}

type envProxy struct {
}

func (x envProxy) proxyFor(req *Request) (ruRL *url.URL, rerr error) {
	return envProxyFunc().ProxyForURL(req.URL)
}

var ProxyFromEnvironment ProxyFunc

type fixedProxy struct {
	url *url.URL
}

func (p *fixedProxy) proxyFor(req *Request) (ruRL *url.URL, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*fixedProxy).proxyFor called on nil"))
	}
	return p.url, nil
}

func ProxyURL(fixedURL *url.URL) (rproxy ProxyFunc) {
	return &fixedProxy{url: fixedURL}
}

type TransportNextProtoHandler interface {
	upgradeNextProto(authority []byte, c *tls.Conn) RoundTripper
}

type transportRequest struct {
	*Request
	extra  Header
	trace  *httptrace.ClientTrace
	ctx    context.Context
	cancel context.CancelCauseFunc
	err    error
}

func (tr *transportRequest) extraHeaders() (rheader Header) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transportRequest).extraHeaders called on nil"))
	}
	if tr.extra == nil {
		tr.extra = Header{}
	}
	return tr.extra
}

func (t *Transport) useRegisteredProtocol(req *Request) (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).useRegisteredProtocol called on nil"))
	}
	if moxierun.BytesEqual([]byte(req.URL.Scheme), moxierun.Lit("https")) && req.requiresHTTP1() {

		return false
	}
	return true
}

func (t *Transport) alternateRoundTripper(req *Request) (rroundTripper RoundTripper) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).alternateRoundTripper called on nil"))
	}
	if !t.useRegisteredProtocol(req) {
		return nil
	}
	return t.altProto[string(req.URL.Scheme)]
}

func validateHeaders(hdrs Header) (rs []byte) {
	for _, k := range moxierun.SortedKeys(hdrs) {
		_ = k
		vv := hdrs[k]
		_ = vv
		if !httpguts.ValidHeaderFieldName([]byte(k)) {
			return []byte(fmt.Sprintf(moxierun.Lit("field name %q"), k))
		}
		for _, v := range vv {
			_ = v
			if !httpguts.ValidHeaderFieldValue(v) {

				return []byte(fmt.Sprintf(moxierun.Lit("field value for %q"), k))
			}
		}
	}

	return moxierun.Lit("")
}

func rootBytes(b []byte) (out []byte) {
	n := int32(int32(len(b)))
	_ = n
	if n == 0 {
		return nil
	}
	p := runtime.ArenaAlloc(runtime.RootArena(), uintptr(n))
	_ = p
	out = unsafe.Slice((*byte)(p), n)
	copy(out, b)
	return []byte(out)
}

func (t *Transport) dialAndExchange(ctx context.Context, cm connectMethod, treq *transportRequest) (resp *Response, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).dialAndExchange called on nil"))
	}
	if !moxierun.BytesEqual([]byte(cm.scheme()), moxierun.Lit("http")) {
		return nil, errors.New(moxierun.Lit("http: the single-threaded transport supports http:// only (TLS needs the concurrent transport)"))
	}
	tc, derr := net.Dial(moxierun.Lit("tcp"), []byte(cm.addr()))
	_ = tc
	_ = derr
	if derr != nil {
		return nil, derr
	}
	rq := treq.Request
	_ = rq
	if werr := rq.write(tc, false, treq.extraHeaders(), nil); werr != nil {
		tc.Close()
		return nil, werr
	}
	br := bufio.NewReader(tc)
	_ = br
	rsp, rerr := ReadResponse(br, rq)
	_ = rsp
	_ = rerr
	if rerr != nil {
		tc.Close()
		return nil, rerr
	}
	payload, perr := io.ReadAll(rsp.Body)
	_ = payload
	_ = perr
	if perr != nil {
		rsp.Body.Close()
		tc.Close()
		return nil, perr
	}
	rsp.Body.Close()
	tc.Close()

	rsp.Body = io.NopCloser(bytes.NewReader(rootBytes(payload)))
	return rsp, nil
}

func (t *Transport) roundTrip(req *Request) (_ *Response, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).roundTrip called on nil"))
	}
	if !t.nextProtoDone {
		t.nextProtoDone = true
		t.onceSetNextProtoDefaults()
	}
	ctx := req.Context()
	_ = ctx
	trace := req.ClientTrace()
	_ = trace
	if req.URL == nil {
		req.closeBody()
		return nil, errors.New(moxierun.Lit("http: nil Request.URL"))
	}
	if req.Header == nil {
		req.closeBody()
		return nil, errors.New(moxierun.Lit("http: nil Request.Header"))
	}
	scheme := []byte(req.URL.Scheme)
	_ = scheme
	isHTTP := moxierun.BytesEqual([]byte(scheme), moxierun.Lit("http")) || moxierun.BytesEqual([]byte(scheme), moxierun.Lit("https"))
	_ = isHTTP
	if isHTTP {

		if er2 := []byte(validateHeaders(req.Header)); int32(len(er2)) != 0 {
			req.closeBody()
			return nil, fmt.Errorf(moxierun.Lit("net/http: invalid header %s"), er2)
		}

		if er3 := []byte(validateHeaders(req.Trailer)); int32(len(er3)) != 0 {
			req.closeBody()
			return nil, fmt.Errorf(moxierun.Lit("net/http: invalid trailer %s"), er3)
		}
	}
	origReq := req
	_ = origReq
	req = setupRewindBody(req)
	if altRT := t.alternateRoundTripper(req); altRT != nil {
		if resp, er5 := altRT.RoundTrip(req); er5 != ErrSkipAltProtocol {
			return resp, er5
		}
		var er4 error
		_ = er4
		req, er4 = rewindBody(req)
		if er4 != nil {
			return nil, er4
		}
	}
	if !isHTTP {
		req.closeBody()
		return nil, badStringError(moxierun.Lit("unsupported protocol scheme"), scheme)
	}
	if int32(len(req.Method)) != 0 && !validMethod(req.Method) {
		req.closeBody()
		return nil, fmt.Errorf(moxierun.Lit("net/http: invalid method %q"), req.Method)
	}
	if int32(len(req.URL.Host)) == 0 {
		req.closeBody()
		return nil, errors.New(moxierun.Lit("http: no Host in request URL"))
	}

	ctx, cancel := context.WithCancelCause(req.Context())
	_ = ctx
	_ = cancel

	if origReq.Cancel != nil {
		awaitLegacyCancel(ctx, cancel, origReq)
	}

	cancel = t.prepareTransportCancel(origReq, cancel)
	defer cancelRoundTripOnError(cancel, &err)
	var treq *transportRequest
	_ = treq
	var cm connectMethod
	_ = cm
	var lresp *Response
	_ = lresp
	for {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-ctx.Done():
					req.closeBody()
					return nil, context.Cause(ctx)
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
					}
				}
			}
		}

		treq = &transportRequest{Request: req, trace: trace, ctx: ctx, cancel: cancel}
		cm, err = t.connectMethodForRequest(treq)
		if err != nil {
			req.closeBody()
			return nil, err
		}

		lresp, err = t.dialAndExchange(ctx, cm, treq)
		if err == nil {
			cancel.Cancel(errRequestDone)
			lresp.Request = origReq
			return lresp, nil
		}

		if e, ok := err.(nothingWrittenError); ok {
			err = e.error
		}
		if e, ok := moxierun.AssertOK[transportReadFromServerError](err); ok {
			err = e.err
		}
		req.closeBody()
		return nil, err
	}
	panic("moxie: unreachable")
}

func awaitLegacyCancel(ctx context.Context, cancel context.CancelCauseFunc, req *Request) {
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-req.Cancel:
				c := cancel
				c.Cancel(errRequestCanceled)
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-ctx.Done():
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case <-req.Cancel:
							c := cancel
							c.Cancel(errRequestCanceled)
						case <-ctx.Done():
						}
					}
				}
			}
		}
	}

}

var errCannotRewind error

type readTrackingBody struct {
	io.ReadCloser
	didRead  bool
	didClose bool
}

func (r *readTrackingBody) Close() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*readTrackingBody).Close called on nil"))
	}
	r.didClose = true
	return r.ReadCloser.Close()
}

func setupRewindBody(req *Request) (rrequest *Request) {
	if req.Body == nil || req.Body == NoBody {
		return req
	}
	newReq := *req
	_ = newReq
	newReq.Body = &readTrackingBody{ReadCloser: req.Body}
	return &newReq
}

func rewindBody(req *Request) (rewound *Request, err error) {
	if req.Body == nil || req.Body == NoBody || (!req.Body.(*readTrackingBody).didRead && !req.Body.(*readTrackingBody).didClose) {
		return req, nil
	}
	if !req.Body.(*readTrackingBody).didClose {
		req.closeBody()
	}
	if req.GetBody == nil {
		return nil, errCannotRewind
	}
	bod2, err := req.GetBody.getBody()
	_ = bod2
	_ = err
	if err != nil {
		return nil, err
	}
	newReq := *req
	_ = newReq
	newReq.Body = &readTrackingBody{ReadCloser: bod2}
	return &newReq, nil
}

var ErrSkipAltProtocol error

func (t *Transport) RegisterProtocol(scheme []byte, rt RoundTripper) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).RegisterProtocol called on nil"))
	}
	if _, exists := t.altProto[string(scheme)]; exists {
		moxierun.Fatal(moxierun.ConcatN([][]byte{moxierun.Lit("protocol "), []byte(scheme), moxierun.Lit(" already registered")}))
	}
	if t.altProto == nil {
		t.altProto = map[string]RoundTripper{}
	}
	t.altProto[string(scheme)] = rt
}

func (t *Transport) CloseIdleConnections() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).CloseIdleConnections called on nil"))
	}
	if !t.nextProtoDone {
		t.nextProtoDone = true
		t.onceSetNextProtoDefaults()
	}

	if t2 := t.h2transport; t2 != nil {
		t2.CloseIdleConnections()
	}
}

func (t *Transport) prepareTransportCancel(req *Request, origCancel context.CancelCauseFunc) (rcancelCauseFunc context.CancelCauseFunc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).prepareTransportCancel called on nil"))
	}

	if t.reqCanceler == nil {
		t.reqCanceler = map[*Request]context.CancelCauseFunc{}
	}
	t.reqCanceler[req] = origCancel
	return origCancel
}

func (t *Transport) CancelRequest(req *Request) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).CancelRequest called on nil"))
	}
	cancel, ok := t.reqCanceler[req]
	_ = cancel
	_ = ok
	if ok {
		c := cancel
		_ = c
		c.Cancel(errRequestCanceled)
		delete(t.reqCanceler, req)
	}
}

type envProxyDoneState struct {
	done bool
}

var envProxyDone = &envProxyDoneState{}

var envProxyFuncValue httpproxy.ProxyFuncValue

func envProxyFunc() (rf httpproxy.ProxyFuncValue) {
	if !envProxyDone.done {
		envProxyDone.done = true
		initEnvProxyFunc()
	}
	return envProxyFuncValue
}

func initEnvProxyFunc() {
	envProxyFuncValue = func() httpproxy.ProxyFuncValue {
		__moxie_recv := httpproxy.FromEnvironment()
		_ = __moxie_recv
		return __moxie_recv.ProxyFunc()
	}()
}

func (t *Transport) connectMethodForRequest(treq *transportRequest) (cm connectMethod, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Transport).connectMethodForRequest called on nil"))
	}
	cm.targetScheme = []byte(treq.URL.Scheme)
	cm.targetAddr = []byte(canonicalAddr(treq.URL))
	if t.Proxy != nil {
		cm.proxyURL, err = t.Proxy.proxyFor(treq.Request)
	}
	cm.onlyH1 = treq.requiresHTTP1()
	return cm, err
}

type transportReadFromServerError struct {
	err error
}

func (e *transportReadFromServerError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transportReadFromServerError).Unwrap called on nil"))
	}
	return e.err
}

func (e transportReadFromServerError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("net/http: Transport failed to read from server: %v"), e.err))
}

func (e transportReadFromServerError) String() (rs string) { return string(e.Error()) }

const (
	tcpTimerIdleClose        int32 = 0
	tcpTimerHandshakeTimeout       = int32(1)
)

type connectMethod struct {
	proxyURL     *url.URL
	targetScheme []byte
	targetAddr   []byte
	onlyH1       bool
}

func (cm *connectMethod) scheme() (rs []byte) {
	if cm == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connectMethod).scheme called on nil"))
	}
	if cm.proxyURL != nil {
		return []byte(cm.proxyURL.Scheme)
	}
	return []byte(cm.targetScheme)
}

func (cm *connectMethod) addr() (rs []byte) {
	if cm == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connectMethod).addr called on nil"))
	}
	if cm.proxyURL != nil {
		return []byte(canonicalAddr(cm.proxyURL))
	}
	return []byte(cm.targetAddr)
}

type connectMethodKey struct {
	proxy  []byte
	scheme []byte
	addr   []byte
	onlyH1 bool
}

var errCallerOwnsConn error

func cancelRoundTripOnError(cancel context.CancelCauseFunc, err *error) {
	if *err != nil {
		cancel.Cancel(*err)
	}
}

type nothingWrittenError struct {
	error
}

var maxWriteWaitBeforeConnReuse = 50 * time.Millisecond

var errRequestCanceledConn error

var errRequestDone error

func schemePort(scheme []byte) (rs []byte) {
	switch {
	case moxierun.BytesEqual([]byte(scheme), moxierun.Lit("http")):
		return moxierun.Lit("80")
	case moxierun.BytesEqual([]byte(scheme), moxierun.Lit("https")):
		return moxierun.Lit("443")
	case moxierun.BytesEqual([]byte(scheme), moxierun.Lit("socks5")), moxierun.BytesEqual([]byte(scheme), moxierun.Lit("socks5h")):
		return moxierun.Lit("1080")
	default:
		return moxierun.Lit("")
	}
	panic("moxie: unreachable")
}

func idnaASCIIFromURL(ur2 *url.URL) (rs []byte) {
	addr := []byte(ur2.Hostname())
	_ = addr
	if v, err := idnaASCII(addr); err == nil {
		addr = []byte(v)
	}
	return []byte(addr)
}

func canonicalAddr(ur3 *url.URL) (rs []byte) {
	port := []byte(ur3.Port())
	_ = port
	if int32(len(port)) == 0 {
		port = []byte(schemePort(ur3.Scheme))
	}
	return []byte(net.JoinHostPort([]byte(idnaASCIIFromURL(ur3)), []byte(port)))
}

var errReadOnClosedResBody error

func cloneTLSConfig(cfg *tls.Config) (rconfig *tls.Config) {
	if cfg == nil {
		return &tls.Config{}
	}
	return cfg.Clone()
}

type timeoutError struct {
	err []byte
}

func (e timeoutError) Error() (rs string) { return string(e.err) }

func (e timeoutError) String() (rs string) { return string(e.Error()) }

func (e *timeoutError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutError).Timeout called on nil"))
	}
	return true
}

func (e *timeoutError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutError).Temporary called on nil"))
	}
	return true
}

func (e *timeoutError) Is(err error) (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutError).Is called on nil"))
	}
	return err == context.DeadlineExceeded()
}

//mxtogo:generated stringer
func (v _defaultTransportDoneState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Transport) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v envProxy) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fixedProxy) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v transportRequest) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v readTrackingBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v envProxyDoneState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v connectMethod) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v connectMethodKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nothingWrittenError) String() string {
	return string(moxierun.Render(v))
}
