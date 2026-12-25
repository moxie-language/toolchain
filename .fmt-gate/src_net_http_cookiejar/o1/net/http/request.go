package http

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto/tls"
	"moxieout/encoding/base64"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/maps"
	"moxieout/mime"
	"moxieout/mime/multipart"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/http/httptrace"
	"moxieout/net/http/internal/ascii"
	"moxieout/net/textproto"
	"moxieout/net/url"
	urlpkg "moxieout/net/url"
	"moxieout/strconv"

	"moxieout/x/net/http/httpguts"
	"moxieout/x/net/idna"
)

var defaultMaxMemory int64 = 32 << 20

var ErrMissingFile error

type ProtocolError struct {
	ErrorString []byte
}

func (pe ProtocolError) Error() (rs string) { return string(pe.ErrorString) }

func (pe ProtocolError) String() (rs string) { return string(pe.Error()) }

func (pe *ProtocolError) Is(err error) (rok bool) {
	if pe == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ProtocolError).Is called on nil"))
	}
	initRequestOnce()
	return pe == ErrNotSupported && err == errors.ErrUnsupported
}

var ErrNotSupported *ProtocolError

var _requestInitDone bool

func initRequestOnce() {
	if _requestInitDone {
		return
	}
	_requestInitDone = true
	ErrNotSupported = &ProtocolError{moxierun.Lit("feature not supported")}
	multipartByReader = &multipart.Form{Value: map[string][][]byte{}, File: map[string][]*multipart.FileHeader{}}
}

func ErrUnexpectedTrailer() (rprotocolError *ProtocolError) {
	return &ProtocolError{moxierun.Lit("trailer header without chunked transfer encoding")}
}

func ErrMissingBoundary() (rprotocolError *ProtocolError) {
	return &ProtocolError{moxierun.Lit("no multipart boundary param in Content-Type")}
}

func ErrNotMultipart() (rprotocolError *ProtocolError) {
	return &ProtocolError{moxierun.Lit("request Content-Type isn't multipart/form-data")}
}

func ErrHeaderTooLong() (rprotocolError *ProtocolError) {
	return &ProtocolError{moxierun.Lit("header too long")}
}

func ErrShortBody() (rprotocolError *ProtocolError) {
	return &ProtocolError{moxierun.Lit("entity body too short")}
}

func ErrMissingContentLength() (rprotocolError *ProtocolError) {
	return &ProtocolError{moxierun.Lit("missing ContentLength in HEAD response")}
}

func badStringError(what []byte, val []byte) (rerr error) {
	return fmt.Errorf(moxierun.Lit("%s %q"), what, val)
}

func _reqWriteExcludeHeader() (rm map[string]bool) {
	return map[string]bool{"Host": true, "User-Agent": true, "Content-Length": true, "Transfer-Encoding": true, "Trailer": true}

}

type Request struct {
	Method           []byte
	URL              *url.URL
	Proto            []byte
	ProtoMajor       int32
	ProtoMinor       int32
	Header           Header
	Body             io.ReadCloser
	GetBody          GetBodyFunc
	ContentLength    int64
	TransferEncoding [][]byte
	Close            bool
	Host             []byte
	Form             url.Values
	PostForm         url.Values
	MultipartForm    *multipart.Form
	Trailer          Header
	RemoteAddr       []byte
	RequestURI       []byte
	TLS              *tls.ConnectionState
	Cancel           <-chan struct {
	}
	Response    *Response
	Pattern     []byte
	ctx         context.Context
	trace       *httptrace.ClientTrace
	server      *Server
	localAddr   net.Addr
	pat         *pattern
	matches     [][]byte
	otherValues map[string][]byte
}

func (r *Request) Context() (rcontext context.Context) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).Context called on nil"))
	}
	if r.ctx != nil {
		return r.ctx
	}
	return context.Background()
}

func (r *Request) ClientTrace() (rtrace *httptrace.ClientTrace) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).ClientTrace called on nil"))
	}
	return r.trace
}

func (r *Request) WithClientTrace(trace *httptrace.ClientTrace) (rrequest *Request) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).WithClientTrace called on nil"))
	}
	if trace == nil {
		moxierun.Fatal(moxierun.Lit("nil trace"))
	}
	r2 := &Request{}
	_ = r2
	*r2 = *r
	trace.Compose(r2.trace)
	r2.trace = trace
	return r2
}

func (r *Request) Server() (rserver *Server) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).Server called on nil"))
	}
	return r.server
}

func (r *Request) LocalAddr() (raddr net.Addr) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).LocalAddr called on nil"))
	}
	return r.localAddr
}

func (r *Request) WithContext(ctx context.Context) (rrequest *Request) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).WithContext called on nil"))
	}
	if ctx == nil {
		moxierun.Fatal(moxierun.Lit("nil context"))
	}
	r2 := &Request{}
	_ = r2
	*r2 = *r
	r2.ctx = ctx
	return r2
}

func (r *Request) Clone(ctx context.Context) (rrequest *Request) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).Clone called on nil"))
	}
	if ctx == nil {
		moxierun.Fatal(moxierun.Lit("nil context"))
	}
	r2 := &Request{}
	_ = r2
	*r2 = *r
	r2.ctx = ctx
	r2.URL = cloneURL(r.URL)
	r2.Header = r.Header.Clone()
	r2.Trailer = r.Trailer.Clone()
	if s := r.TransferEncoding; s != nil {
		s2 := make([][]byte, int32(len(s)))
		_ = s2
		copy(s2, s)
		r2.TransferEncoding = s2
	}
	r2.Form = cloneURLValues(r.Form)
	r2.PostForm = cloneURLValues(r.PostForm)
	r2.MultipartForm = cloneMultipartForm(r.MultipartForm)

	if s := r.matches; s != nil {
		s2 := make([][]byte, int32(len(s)))
		_ = s2
		copy(s2, s)
		r2.matches = s2
	}
	r2.otherValues = maps.Clone(r.otherValues)
	return r2
}

func (r *Request) ProtoAtLeast(major int32, minor int32) (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).ProtoAtLeast called on nil"))
	}
	return r.ProtoMajor > major || r.ProtoMajor == major && r.ProtoMinor >= minor
}

func (r *Request) UserAgent() (rs []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).UserAgent called on nil"))
	}
	return []byte(r.Header.Get(moxierun.Lit("User-Agent")))
}

func (r *Request) Cookies() (rcookie []*Cookie) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).Cookies called on nil"))
	}
	return readCookies(r.Header, moxierun.Lit(""))
}

func (r *Request) CookiesNamed(name []byte) (rcookie []*Cookie) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).CookiesNamed called on nil"))
	}
	if int32(len(name)) == 0 {
		return []*Cookie{}
	}
	return readCookies(r.Header, name)
}

var ErrNoCookie error

func (r *Request) Cookie(name []byte) (rcookie *Cookie, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).Cookie called on nil"))
	}
	if int32(len(name)) == 0 {
		return nil, ErrNoCookie
	}
	for _, c := range readCookies(r.Header, name) {
		_ = c
		return c, nil
	}
	return nil, ErrNoCookie
}

func (r *Request) AddCookie(c *Cookie) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).AddCookie called on nil"))
	}
	s := fmt.Sprintf(moxierun.Lit("%s=%s"), sanitizeCookieName(c.Name), sanitizeCookieValue(c.Value, c.Quoted))
	_ = s
	if a := []byte(r.Header.Get(moxierun.Lit("Cookie"))); int32(len(a)) != 0 {
		r.Header.Set(moxierun.Lit("Cookie"), moxierun.ConcatN([][]byte{[]byte(a), moxierun.Lit("; "), []byte(s)}))
	} else {
		r.Header.Set(moxierun.Lit("Cookie"), s)
	}
}

func (r *Request) Referer() (rs []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).Referer called on nil"))
	}
	return []byte(r.Header.Get(moxierun.Lit("Referer")))
}

var multipartByReader *multipart.Form

func (r *Request) MultipartReader() (rreader *multipart.Reader, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).MultipartReader called on nil"))
	}
	initRequestOnce()
	if r.MultipartForm == multipartByReader {
		return nil, errors.New(moxierun.Lit("http: MultipartReader called twice"))
	}
	if r.MultipartForm != nil {
		return nil, errors.New(moxierun.Lit("http: multipart handled by ParseMultipartForm"))
	}
	r.MultipartForm = multipartByReader
	return r.multipartReader(true)
}

func (r *Request) multipartReader(allowMixed bool) (rreader *multipart.Reader, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).multipartReader called on nil"))
	}
	v := []byte(r.Header.Get(moxierun.Lit("Content-Type")))
	_ = v
	if int32(len(v)) == 0 {
		return nil, ErrNotMultipart()
	}
	if r.Body == nil {
		return nil, errors.New(moxierun.Lit("missing form body"))
	}
	d, params, err := mime.ParseMediaType([]byte(v))
	_ = d
	_ = params
	_ = err
	if err != nil || !(moxierun.BytesEqual([]byte(d), moxierun.Lit("multipart/form-data")) || allowMixed && moxierun.BytesEqual([]byte(d), moxierun.Lit("multipart/mixed"))) {
		return nil, ErrNotMultipart()
	}
	boundary, ok := params[string("boundary")]
	_ = boundary
	_ = ok
	if !ok {
		return nil, ErrMissingBoundary()
	}
	return multipart.NewReader(r.Body, boundary), nil
}

func (r *Request) isH2Upgrade() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).isH2Upgrade called on nil"))
	}
	return moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("PRI")) && int32(len(r.Header)) == 0 && moxierun.BytesEqual([]byte(r.URL.Path), moxierun.Lit("*")) && moxierun.BytesEqual([]byte(r.Proto), moxierun.Lit("HTTP/2.0"))
}

func valueOrDefault(value []byte, def []byte) (rs []byte) {
	if int32(len(value)) != 0 {
		return []byte(value)
	}
	return []byte(def)
}

var defaultUserAgent = moxierun.Lit("Go-http-client/1.1")

func (r *Request) Write(w io.Writer) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).Write called on nil"))
	}
	return r.write(w, false, nil, nil)
}

func (r *Request) WriteProxy(w io.Writer) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).WriteProxy called on nil"))
	}
	return r.write(w, true, nil, nil)
}

var errMissingHost error

type continueWaiter interface {
	waitForContinue() bool
}

func reportWroteRequest(trace *httptrace.ClientTrace, err *error) {
	httptrace.WroteRequest(trace, httptrace.WroteRequestInfo{Err: *err})
}

func closeBodyUnlessClosed(r *Request, closed *bool, err *error) {
	if *closed {
		return
	}
	if closeErr := r.closeBody(); closeErr != nil && *err == nil {
		*err = closeErr
	}
}

func normalizeEOFError(err *error) {
	if *err == io.EOF {
		*err = io.ErrUnexpectedEOF
	}
}

func (r *Request) write(w io.Writer, usingProxy bool, extraHeaders Header, waitForContinue continueWaiter) (err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).write called on nil"))
	}
	trace := r.ClientTrace()
	_ = trace
	if trace != nil {
		defer reportWroteRequest(trace, &err)
	}
	closed := false
	_ = closed
	defer closeBodyUnlessClosed(r, &closed, &err)

	host := []byte(r.Host)
	_ = host
	if int32(len(host)) == 0 {
		if r.URL == nil {
			return errMissingHost
		}
		host = []byte(r.URL.Host)
	}
	host, err = httpguts.PunycodeHostPort([]byte(host))
	if err != nil {
		return err
	}

	if !httpguts.ValidHostHeader([]byte(host)) {

		if !usingProxy {
			host = moxierun.Lit("")
		} else {
			return errors.New(moxierun.Lit("http: invalid Host header"))
		}
	}

	host = []byte(removeZone(host))
	ruri := []byte(r.URL.RequestURI())
	_ = ruri
	if usingProxy && int32(len(r.URL.Scheme)) != 0 && int32(len(r.URL.Opaque)) == 0 {
		ruri = moxierun.ConcatN([][]byte{[]byte(r.URL.Scheme), moxierun.Lit("://"), []byte(host), []byte(ruri)})
	} else if moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("CONNECT")) && int32(len(r.URL.Path)) == 0 {

		ruri = []byte(host)
		if int32(len(r.URL.Opaque)) != 0 {
			ruri = []byte(r.URL.Opaque)
		}
	}
	if stringContainsCTLByte(ruri) {
		return errors.New(moxierun.Lit("net/http: can't write control character in Request.URL"))
	}

	var bw *bufio.Writer
	_ = bw
	if _, ok := w.(io.ByteWriter); !ok {
		bw = bufio.NewWriter(w)
		w = bw
	}
	_, err = fmt.Fprintf(w, moxierun.Lit("%s %s HTTP/1.1\r\n"), valueOrDefault(r.Method, moxierun.Lit("GET")), ruri)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(w, moxierun.Lit("Host: %s\r\n"), host)
	if err != nil {
		return err
	}
	if trace != nil {
		httptrace.WroteHeaderField(trace, moxierun.Lit("Host"), [][]byte{[]byte(host)})
	}

	userAgent := defaultUserAgent
	_ = userAgent
	if headerHas(r.Header, moxierun.Lit("User-Agent")) {
		userAgent = []byte(r.Header.Get(moxierun.Lit("User-Agent")))
	}
	if int32(len(userAgent)) != 0 {
		userAgent = func() []byte {
			__moxie_recv := newlineToSpace()
			_ = __moxie_recv
			return __moxie_recv.Replace(userAgent)
		}()
		userAgent = textproto.TrimString(userAgent)
		_, err = fmt.Fprintf(w, moxierun.Lit("User-Agent: %s\r\n"), userAgent)
		if err != nil {
			return err
		}
		if trace != nil {
			httptrace.WroteHeaderField(trace, moxierun.Lit("User-Agent"), [][]byte{userAgent})
		}
	}

	tw, err := newTransferWriter(r)
	_ = tw
	_ = err
	if err != nil {
		return err
	}
	err = tw.writeHeader(w, trace)
	if err != nil {
		return err
	}
	err = headerWriteSubset(r.Header, w, _reqWriteExcludeHeader(), trace)
	if err != nil {
		return err
	}
	if extraHeaders != nil {
		err = headerWrite(extraHeaders, w, trace)
		if err != nil {
			return err
		}
	}
	_, err = io.WriteString(w, moxierun.Lit("\r\n"))
	if err != nil {
		return err
	}
	if trace != nil {
		httptrace.WroteHeaders(trace)
	}

	if waitForContinue != nil {
		if b2, ok := w.(*bufio.Writer); ok {
			err = b2.Flush()
			if err != nil {
				return err
			}
		}
		if trace != nil && trace.Wait100Continue != nil {
			httptrace.Wait100Continue(trace)
		}
		if !waitForContinue.waitForContinue() {
			closed = true
			r.closeBody()
			return nil
		}
	}
	if b3, ok := w.(*bufio.Writer); ok && tw.FlushHeaders {
		if er2 := b3.Flush(); er2 != nil {
			return er2
		}
	}

	closed = true
	err = tw.writeBody(w)
	if err != nil {
		if tw.bodyReadError == err {
			err = requestBodyReadError{err}
		}
		return err
	}
	if bw != nil {
		return bw.Flush()
	}
	return nil
}

type requestBodyReadError struct {
	error
}

func idnaASCII(v []byte) (rs []byte, rerr error) {

	if ascii.Is([]byte(v)) {
		return []byte(v), nil
	}
	return func() ([]byte, error) {
		__moxie_recv := idna.Lookup()
		_ = __moxie_recv
		return __moxie_recv.ToASCII([]byte(v))
	}()
}

func removeZone(host []byte) (rs []byte) {
	if !bytes.HasPrefix([]byte(host), moxierun.Lit("[")) {
		return []byte(host)
	}
	i := bytes.LastIndex([]byte(host), moxierun.Lit("]"))
	_ = i
	if i < 0 {
		return []byte(host)
	}
	j := bytes.LastIndex([]byte(host[:i]), moxierun.Lit("%"))
	_ = j
	if j < 0 {
		return []byte(host)
	}
	return []byte(moxierun.Concat([]byte(host[:j]), []byte(host[i:])))
}

func ParseHTTPVersion(vers []byte) (major int32, minor int32, ok bool) {
	switch {
	case moxierun.BytesEqual([]byte(vers), moxierun.Lit("HTTP/1.1")):
		return 1, 1, true
	case moxierun.BytesEqual([]byte(vers), moxierun.Lit("HTTP/1.0")):
		return 1, 0, true
	}
	if !bytes.HasPrefix([]byte(vers), moxierun.Lit("HTTP/")) {
		return 0, 0, false
	}
	if int32(len(vers)) != int32(len(moxierun.Lit("HTTP/X.Y"))) {
		return 0, 0, false
	}
	if vers[6] != '.' {
		return 0, 0, false
	}
	maj, err := strconv.ParseUint([]byte(vers[5:6]), 10, 0)
	_ = maj
	_ = err
	if err != nil {
		return 0, 0, false
	}
	mnr, err2 := strconv.ParseUint([]byte(vers[7:8]), 10, 0)
	_ = mnr
	_ = err2
	if err2 != nil {
		return 0, 0, false
	}
	return int32(maj), int32(mnr), true
}

func validMethod(method []byte) (rok bool) {

	return isToken(method)
}

func NewRequest(method []byte, ur2 []byte, bod2 io.Reader) (rrequest *Request, rerr error) {
	return NewRequestWithContext(context.Background(), method, ur2, bod2)
}

type GetBodyFunc interface {
	getBody() (io.ReadCloser, error)
}

type bufferGetBody struct {
	buf []byte
}

func (g *bufferGetBody) getBody() (rio io.ReadCloser, rerr error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*bufferGetBody).getBody called on nil"))
	}
	return moxierun.Clone(io.NopCloser(bytes.NewReader(g.buf))), nil
}

type readerGetBody struct {
	rd bytes.Reader
}

func (g *readerGetBody) getBody() (rio io.ReadCloser, rerr error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*readerGetBody).getBody called on nil"))
	}
	r := g.rd
	_ = r
	return moxierun.Clone(io.NopCloser(&r)), nil
}

type emptyGetBody struct {
}

func (x emptyGetBody) getBody() (rio io.ReadCloser, rerr error) {
	return &NoBody, nil
}

func NewRequestWithContext(ctx context.Context, method []byte, ur3 []byte, bod3 io.Reader) (rrequest *Request, rerr error) {
	if int32(len(method)) == 0 {

		method = moxierun.Lit("GET")
	}
	if !validMethod(method) {
		return nil, fmt.Errorf(moxierun.Lit("net/http: invalid method %q"), method)
	}
	if ctx == nil {
		return nil, errors.New(moxierun.Lit("net/http: nil Context"))
	}
	u, err := urlpkg.Parse([]byte(ur3))
	_ = u
	_ = err
	if err != nil {
		return nil, err
	}
	rc, ok := bod3.(io.ReadCloser)
	_ = rc
	_ = ok
	if !ok && bod3 != nil {
		rc = io.NopCloser(bod3)
	}

	u.Host = []byte(removeEmptyPort(u.Host))
	req := &Request{ctx: ctx, Method: []byte(method), URL: u, Proto: moxierun.Lit("HTTP/1.1"), ProtoMajor: 1, ProtoMinor: 1, Header: Header{}, Body: rc, Host: []byte(u.Host)}
	_ = req
	if bod3 != nil {
		switch v := bod3.(type) {
		case *bytes.Buffer:
			req.ContentLength = int64(v.Len())
			req.GetBody = &bufferGetBody{buf: v.Bytes()}
		case *bytes.Reader:
			req.ContentLength = int64(v.Len())
			req.GetBody = &readerGetBody{rd: *v}
		default:
		}

		if req.GetBody != nil && req.ContentLength == 0 {
			req.Body = &NoBody
			req.GetBody = func() GetBodyFunc {
				__moxie_iface_tmp := emptyGetBody{}
				return &__moxie_iface_tmp
			}()
		}
	}
	return req, nil
}

func (r *Request) BasicAuth() (username []byte, password []byte, ok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).BasicAuth called on nil"))
	}
	auth := []byte(r.Header.Get(moxierun.Lit("Authorization")))
	_ = auth
	if int32(len(auth)) == 0 {
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	return parseBasicAuth(auth)
}

func parseBasicAuth(auth []byte) (username []byte, password []byte, ok bool) {
	var prefix = moxierun.Lit("Basic ")
	_ = prefix

	if int32(len(auth)) < int32(len(prefix)) || !ascii.EqualFold([]byte(auth[:int32(len(prefix))]), prefix) {
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	c, err := func() ([]byte, error) {
		__moxie_recv := base64.StdEncoding()
		_ = __moxie_recv
		return __moxie_recv.DecodeString([]byte(auth[int32(len(prefix)):]))
	}()
	_ = c
	_ = err
	if err != nil {
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	cs := c
	_ = cs
	username, password, ok = bytes.Cut([]byte(cs), moxierun.Lit(":"))
	if !ok {
		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	return []byte(username), []byte(password), true
}

func (r *Request) SetBasicAuth(username []byte, password []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).SetBasicAuth called on nil"))
	}
	r.Header.Set(moxierun.Lit("Authorization"), moxierun.Concat(moxierun.Lit("Basic "), []byte(basicAuth(username, password))))
}

func parseRequestLine(line []byte) (method []byte, requestURI []byte, proto []byte, ok bool) {
	method, rest, ok1 := bytes.Cut([]byte(line), moxierun.Lit(" "))
	_ = method
	_ = rest
	_ = ok1
	requestURI, proto, ok2 := bytes.Cut(rest, moxierun.Lit(" "))
	_ = requestURI
	_ = proto
	_ = ok2
	if !ok1 || !ok2 {
		return moxierun.Lit(""), moxierun.Lit(""), moxierun.Lit(""), false
	}
	return []byte(method), []byte(requestURI), []byte(proto), true
}

func newTextprotoReader(br *bufio.Reader) (rreader *textproto.Reader) {
	return textproto.NewReader(br)
}

func putTextprotoReader(r *textproto.Reader) { r.R = nil }

func ReadRequest(b *bufio.Reader) (rrequest *Request, rerr error) {
	req, err := readRequest(b)
	_ = req
	_ = err
	if err != nil {
		return nil, err
	}
	delete(req.Header, string(moxierun.Lit("Host")))
	return req, nil
}

func readRequest(b *bufio.Reader) (req *Request, err error) {
	tp := newTextprotoReader(b)
	_ = tp
	defer putTextprotoReader(tp)
	req = &Request{}

	var s []byte
	_ = s
	if s, err = tp.ReadLine(); err != nil {
		return nil, err
	}
	defer normalizeEOFError(&err)
	var ok bool
	_ = ok
	req.Method, req.RequestURI, req.Proto, ok = parseRequestLine(s)
	if !ok {
		return nil, badStringError(moxierun.Lit("malformed HTTP request"), s)
	}
	if !validMethod(req.Method) {
		return nil, badStringError(moxierun.Lit("invalid method"), req.Method)
	}
	rawurl := []byte(req.RequestURI)
	_ = rawurl
	if req.ProtoMajor, req.ProtoMinor, ok = ParseHTTPVersion(req.Proto); !ok {
		return nil, badStringError(moxierun.Lit("malformed HTTP version"), req.Proto)
	}

	justAuthority := moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("CONNECT")) && !bytes.HasPrefix([]byte(rawurl), moxierun.Lit("/"))
	_ = justAuthority
	if justAuthority {
		rawurl = moxierun.Concat(moxierun.Lit("http://"), []byte(rawurl))
	}
	if req.URL, err = url.ParseRequestURI([]byte(rawurl)); err != nil {
		return nil, err
	}
	if justAuthority {

		req.URL.Scheme = moxierun.Lit("")
	}

	mimeHeader, err := tp.ReadMIMEHeader()
	_ = mimeHeader
	_ = err
	if err != nil {
		return nil, err
	}
	req.Header = Header(mimeHeader)
	if int32(len(req.Header[string("Host")])) > 1 {
		return nil, fmt.Errorf(moxierun.Lit("too many Host headers"))
	}

	req.Host = []byte(req.URL.Host)
	if int32(len(req.Host)) == 0 {
		req.Host = []byte(headerGet(req.Header, moxierun.Lit("Host")))
	}
	fixPragmaCacheControl(req.Header)
	req.Close = shouldClose(req.ProtoMajor, req.ProtoMinor, req.Header, false)
	err = readTransfer(req, b)
	if err != nil {
		return nil, err
	}
	if req.isH2Upgrade() {

		req.ContentLength = -1

		req.Close = true
	}
	return req, nil
}

func MaxBytesReader(w ResponseWriter, r io.ReadCloser, n int64) (rreadCloser io.ReadCloser) {
	if n < 0 {

		n = 0
	}
	return &maxBytesReader{w: w, r: r, i: n, n: n}
}

type MaxBytesError struct {
	Limit int64
}

func (e MaxBytesError) Error() (rs string) {

	return string(moxierun.Lit("http: request body too large"))
}

func (e MaxBytesError) String() (rs string) { return string(e.Error()) }

type maxBytesReader struct {
	w   ResponseWriter
	r   io.ReadCloser
	i   int64
	n   int64
	err error
}

func (l *maxBytesReader) Read(p []byte) (n int32, err error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*maxBytesReader).Read called on nil"))
	}
	if l.err != nil {
		return 0, l.err
	}
	if int32(len(p)) == 0 {
		return 0, nil
	}

	if int64(int32(len(p)))-1 > l.n {
		p = moxierun.Resize(p, int32(l.n+1))
	}
	n, err = l.r.Read(p)
	if int64(n) <= l.n {
		l.n -= int64(n)
		l.err = err
		return n, err
	}
	n = int32(l.n)
	l.n = 0

	type requestTooLarger interface {
		requestTooLarge()
	}

	if res, ok := l.w.(requestTooLarger); ok {
		res.requestTooLarge()
	}
	l.err = &MaxBytesError{l.i}
	return n, l.err
}

func (l *maxBytesReader) Close() (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*maxBytesReader).Close called on nil"))
	}
	return l.r.Close()
}

func copyValues(dst url.Values, src url.Values) {
	for _, k := range moxierun.SortedKeys(src) {
		_ = k
		vs := src[k]
		_ = vs
		dst[string(k)] = moxierun.Push(dst[string(k)], vs...)
	}
}

func parsePostForm(r *Request) (vs url.Values, err error) {
	if r.Body == nil {
		err = errors.New(moxierun.Lit("missing form body"))
		return vs, err
	}
	ct := []byte(r.Header.Get(moxierun.Lit("Content-Type")))
	_ = ct

	if int32(len(ct)) == 0 {
		ct = moxierun.Lit("application/octet-stream")
	}
	ct, _, err = mime.ParseMediaType([]byte(ct))
	switch {
	case moxierun.BytesEqual([]byte(ct), moxierun.Lit("application/x-www-form-urlencoded")):
		var reader io.Reader = r.Body
		maxFormSize := int64(1<<63 - 1)
		if _, ok := r.Body.(*maxBytesReader); !ok {
			maxFormSize = int64(10 << 20)
			reader = io.LimitReader(r.Body, maxFormSize+1)
		}
		b, e := io.ReadAll(reader)
		if e != nil {
			if err == nil {
				err = e
			}
			break
		}
		if int64(int32(len(b))) > maxFormSize {
			err = errors.New(moxierun.Lit("http: POST too large"))
			return vs, err
		}
		vs, e = url.ParseQuery(b)
		if err == nil {
			err = e
		}
	case moxierun.BytesEqual([]byte(ct), moxierun.Lit("multipart/form-data")):
	}

	return vs, err
}

func (r *Request) ParseForm() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).ParseForm called on nil"))
	}
	var err error
	_ = err
	if r.PostForm == nil {
		if moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("POST")) || moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("PUT")) || moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("PATCH")) {
			r.PostForm, err = parsePostForm(r)
		}
		if r.PostForm == nil {
			r.PostForm = url.Values{}
		}
	}
	if r.Form == nil {
		if int32(len(r.PostForm)) > 0 {
			r.Form = url.Values{}
			copyValues(r.Form, r.PostForm)
		}
		var newValues url.Values
		_ = newValues
		if r.URL != nil {
			var e error
			_ = e
			newValues, e = url.ParseQuery([]byte(r.URL.RawQuery))
			if err == nil {
				err = e
			}
		}
		if newValues == nil {
			newValues = url.Values{}
		}
		if r.Form == nil {
			r.Form = newValues
		} else {
			copyValues(r.Form, newValues)
		}
	}
	return err
}

func (r *Request) ParseMultipartForm(maxMemory int64) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).ParseMultipartForm called on nil"))
	}
	initRequestOnce()
	if r.MultipartForm == multipartByReader {
		return errors.New(moxierun.Lit("http: multipart handled by MultipartReader"))
	}
	var parseFormErr error
	_ = parseFormErr
	if r.Form == nil {

		parseFormErr = r.ParseForm()
	}
	if r.MultipartForm != nil {
		return nil
	}
	mr, err := r.multipartReader(false)
	_ = mr
	_ = err
	if err != nil {
		return err
	}
	f, err := mr.ReadForm(maxMemory)
	_ = f
	_ = err
	if err != nil {
		return err
	}
	if r.PostForm == nil {
		r.PostForm = url.Values{}
	}
	for _, k := range moxierun.SortedKeys(f.Value) {
		_ = k
		v := f.Value[k]
		_ = v
		r.Form[string(k)] = moxierun.Push(r.Form[string(k)], v...)

		r.PostForm[string(k)] = moxierun.Push(r.PostForm[string(k)], v...)
	}

	r.MultipartForm = f
	return parseFormErr
}

func (r *Request) FormValue(key []byte) (rs []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).FormValue called on nil"))
	}
	if r.Form == nil {
		r.ParseMultipartForm(defaultMaxMemory)
	}
	if vs := r.Form[string(key)]; int32(len(vs)) > 0 {
		return []byte(vs[0])
	}
	return moxierun.Lit("")
}

func (r *Request) PostFormValue(key []byte) (rs []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).PostFormValue called on nil"))
	}
	if r.PostForm == nil {
		r.ParseMultipartForm(defaultMaxMemory)
	}
	if vs := r.PostForm[string(key)]; int32(len(vs)) > 0 {
		return []byte(vs[0])
	}
	return moxierun.Lit("")
}

func (r *Request) FormFile(key []byte) (rfile multipart.File, rfileHeader *multipart.FileHeader, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).FormFile called on nil"))
	}
	initRequestOnce()
	if r.MultipartForm == multipartByReader {
		return nil, nil, errors.New(moxierun.Lit("http: multipart handled by MultipartReader"))
	}
	if r.MultipartForm == nil {
		err := r.ParseMultipartForm(defaultMaxMemory)
		_ = err
		if err != nil {
			return nil, nil, err
		}
	}
	if r.MultipartForm != nil && r.MultipartForm.File != nil {
		if fhs := r.MultipartForm.File[string(key)]; int32(len(fhs)) > 0 {
			f, err := fhs[0].Open()
			_ = f
			_ = err
			return moxierun.Clone(f), fhs[0], err
		}
	}
	return nil, nil, ErrMissingFile
}

func (r *Request) PathValue(name []byte) (rs []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).PathValue called on nil"))
	}
	if i := r.patIndex(name); i >= 0 {
		return []byte(r.matches[i])
	}
	return []byte(r.otherValues[string(name)])
}

func (r *Request) SetPathValue(name []byte, value []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).SetPathValue called on nil"))
	}
	if i := r.patIndex(name); i >= 0 {
		r.matches[i] = []byte(value)
	} else {
		if r.otherValues == nil {
			r.otherValues = map[string][]byte{}
		}
		r.otherValues[string(name)] = value
	}
}

func (r *Request) patIndex(name []byte) (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).patIndex called on nil"))
	}

	if r.pat == nil {
		return -1
	}
	var i int32 = 0
	_ = i
	for _, seg := range r.pat.segments {
		_ = seg
		if seg.wild && int32(len(seg.s)) != 0 {
			if moxierun.BytesEqual([]byte(name), seg.s) {
				return i
			}
			i++
		}
	}
	return -1
}

func (r *Request) expectsContinue() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).expectsContinue called on nil"))
	}
	return hasToken(headerGet(r.Header, moxierun.Lit("Expect")), moxierun.Lit("100-continue"))
}

func (r *Request) wantsHttp10KeepAlive() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).wantsHttp10KeepAlive called on nil"))
	}
	if r.ProtoMajor != 1 || r.ProtoMinor != 0 {
		return false
	}
	return hasToken(headerGet(r.Header, moxierun.Lit("Connection")), moxierun.Lit("keep-alive"))
}

func (r *Request) wantsClose() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).wantsClose called on nil"))
	}
	if r.Close {
		return true
	}
	return hasToken(headerGet(r.Header, moxierun.Lit("Connection")), moxierun.Lit("close"))
}

func (r *Request) closeBody() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).closeBody called on nil"))
	}
	if r.Body == nil {
		return nil
	}
	return r.Body.Close()
}

func (r *Request) isReplayable() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).isReplayable called on nil"))
	}
	if r.Body == nil || r.Body == NoBody || r.GetBody != nil {
		switch {
		case moxierun.BytesEqual([]byte(valueOrDefault(r.Method, moxierun.Lit(moxierun.Lit(moxierun.Lit(moxierun.Lit("GET")))))), moxierun.Lit("GET")), moxierun.BytesEqual([]byte(valueOrDefault(r.Method, moxierun.Lit(moxierun.Lit(moxierun.Lit(moxierun.Lit("GET")))))), moxierun.Lit("HEAD")), moxierun.BytesEqual([]byte(valueOrDefault(r.Method, moxierun.Lit(moxierun.Lit(moxierun.Lit(moxierun.Lit("GET")))))), moxierun.Lit("OPTIONS")), moxierun.BytesEqual([]byte(valueOrDefault(r.Method, moxierun.Lit(moxierun.Lit(moxierun.Lit(moxierun.Lit("GET")))))), moxierun.Lit("TRACE")):
			return true
		}

		if headerHas(r.Header, moxierun.Lit("Idempotency-Key")) || headerHas(r.Header, moxierun.Lit("X-Idempotency-Key")) {
			return true
		}
	}
	return false
}

func (r *Request) outgoingLength() (rn int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).outgoingLength called on nil"))
	}
	if r.Body == nil || r.Body == NoBody {
		return 0
	}
	if r.ContentLength != 0 {
		return r.ContentLength
	}
	return -1
}

func requestMethodUsuallyLacksBody(method []byte) (rok bool) {
	switch {
	case moxierun.BytesEqual([]byte(method), moxierun.Lit("GET")), moxierun.BytesEqual([]byte(method), moxierun.Lit("HEAD")), moxierun.BytesEqual([]byte(method), moxierun.Lit("DELETE")), moxierun.BytesEqual([]byte(method), moxierun.Lit("OPTIONS")), moxierun.BytesEqual([]byte(method), moxierun.Lit("PROPFIND")), moxierun.BytesEqual([]byte(method), moxierun.Lit("SEARCH")):
		return true
	}
	return false
}

func (r *Request) requiresHTTP1() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Request).requiresHTTP1 called on nil"))
	}
	return hasToken(r.Header.Get(moxierun.Lit("Connection")), moxierun.Lit("upgrade")) && ascii.EqualFold([]byte(r.Header.Get(moxierun.Lit("Upgrade"))), moxierun.Lit("websocket"))
}

//mxtogo:generated stringer
func (v Request) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v requestBodyReadError) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bufferGetBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v readerGetBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v emptyGetBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v maxBytesReader) String() string {
	return string(moxierun.Render(v))
}
