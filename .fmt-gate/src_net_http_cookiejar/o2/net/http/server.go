package http

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto/tls"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/log"
	"moxieout/maps"
	"moxieout/math/rand"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/textproto"
	"moxieout/net/url"
	urlpkg "moxieout/net/url"
	"moxieout/path"
	"moxieout/runtime"
	"moxieout/slices"
	"moxieout/strconv"
	"moxieout/time"

	"moxieout/x/net/http/httpguts"
)

type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}

type ResponseWriter interface {
	Header() Header
	Write([]byte) (int32, error)
	WriteHeader(statusCode int32)
}

type Flusher interface {
	Flush()
}

type Hijacker interface {
	Hijack() (net.Conn, *bufio.ReadWriter, error)
}

type CloseNotifier interface {
	CloseNotify() <-chan bool
}

var _serverInitDone bool

func initServerOnce() {
	if _serverInitDone {
		return
	}
	_serverInitDone = true
	DefaultServeMux = &defaultServeMux
}

type conn struct {
	server     *Server
	cancelCtx  context.CancelFunc
	rwc        net.Conn
	remoteAddr []byte
	tlsState   *tls.ConnectionState
	werr       error
	r          *connReader
	bufr       *bufio.Reader
	bufw       *bufio.Writer
	lastMethod []byte
	curReq     *response
	curState   uint64
	hijackedv  bool
}

func (c *conn) hijacked() (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).hijacked called on nil"))
	}
	return c.hijackedv
}

func (c *conn) hijackLocked() (rwc net.Conn, buf *bufio.ReadWriter, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).hijackLocked called on nil"))
	}
	if c.hijackedv {
		return nil, nil, ErrHijacked
	}
	c.r.abortPendingRead()
	c.hijackedv = true
	rwc = c.rwc
	rwc.SetDeadline(time.Time{})
	if c.r.hasByte {
		if _, er2 := c.bufr.Peek(c.bufr.Buffered() + 1); er2 != nil {
			return nil, nil, fmt.Errorf(moxierun.Lit("unexpected Peek failure reading buffered byte: %v"), er2)
		}
	}
	c.bufw.Reset(rwc)
	buf = bufio.NewReadWriter(c.bufr, c.bufw)
	c.setState(rwc, StateHijacked, runHooks)
	return rwc, buf, err
}

var bufferBeforeChunkingSize int32 = 2048

type chunkWriter struct {
	res         *response
	header      Header
	wroteHeader bool
	chunking    bool
}

var crlf = moxierun.Lit("\r\n")

var colonSpace = moxierun.Lit(": ")

func (cw *chunkWriter) Write(p []byte) (n int32, err error) {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*chunkWriter).Write called on nil"))
	}
	if !cw.wroteHeader {
		cw.writeHeader(p)
	}
	if moxierun.BytesEqual([]byte(cw.res.req.Method), moxierun.Lit("HEAD")) {

		return int32(len(p)), nil
	}
	if cw.chunking {
		_, err = fmt.Fprintf(cw.res.conn.bufw, moxierun.Lit("%x\r\n"), int32(len(p)))
		if err != nil {
			cw.res.conn.rwc.Close()
			return n, err
		}
	}
	n, err = cw.res.conn.bufw.Write(p)
	if cw.chunking && err == nil {
		_, err = cw.res.conn.bufw.Write(crlf)
	}
	if err != nil {
		cw.res.conn.rwc.Close()
	}
	return n, err
}

func (cw *chunkWriter) flush() (rerr error) {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*chunkWriter).flush called on nil"))
	}
	if !cw.wroteHeader {
		cw.writeHeader(nil)
	}
	return cw.res.conn.bufw.Flush()
}

func (cw *chunkWriter) close() {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*chunkWriter).close called on nil"))
	}
	if !cw.wroteHeader {
		cw.writeHeader(nil)
	}
	if cw.chunking {
		bw := cw.res.conn.bufw
		_ = bw

		bw.WriteString(moxierun.Lit("0\r\n"))
		if trailers := cw.res.finalTrailers(); trailers != nil {
			trailers.Write(bw)
		}

		bw.WriteString(moxierun.Lit("\r\n"))
	}
}

type response struct {
	conn                 *conn
	req                  *Request
	reqBody              io.ReadCloser
	cancelCtx            context.CancelFunc
	wroteHeader          bool
	wants10KeepAlive     bool
	wantsClose           bool
	canWriteContinue     bool
	w                    *bufio.Writer
	cw                   chunkWriter
	handlerHeader        Header
	calledHeader         bool
	written              int64
	contentLength        int64
	status               int32
	closeAfterReply      bool
	fullDuplex           bool
	requestBodyLimitHit  bool
	trailers             [][]byte
	handlerDone          bool
	dateBuf              []byte
	clenBuf              []byte
	statusBuf            []byte
	closeNotifyCh        chan bool
	closeNotifyTriggered bool
}

func (c *response) SetReadDeadline(deadline time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).SetReadDeadline called on nil"))
	}
	return c.conn.rwc.SetReadDeadline(deadline)
}

func (c *response) SetWriteDeadline(deadline time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).SetWriteDeadline called on nil"))
	}
	return c.conn.rwc.SetWriteDeadline(deadline)
}

func (c *response) EnableFullDuplex() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).EnableFullDuplex called on nil"))
	}
	c.fullDuplex = true
	return nil
}

var TrailerPrefix = moxierun.Lit("Trailer:")

func (w *response) finalTrailers() (rheader Header) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).finalTrailers called on nil"))
	}
	var t Header
	_ = t
	for _, k := range moxierun.SortedKeys(w.handlerHeader) {
		_ = k
		vv := w.handlerHeader[k]
		_ = vv
		if kk, found := bytes.CutPrefix([]byte(k), TrailerPrefix); found {
			if t == nil {
				t = Header{}
			}
			t[string(kk)] = vv
		}
	}

	for _, k := range w.trailers {
		_ = k
		if t == nil {
			t = Header{}
		}
		for _, v := range w.handlerHeader[string(k)] {
			_ = v
			t.Add(k, v)
		}
	}
	return t
}

func (w *response) declareTrailer(k []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).declareTrailer called on nil"))
	}
	k = []byte(CanonicalHeaderKey(k))
	if !httpguts.ValidTrailerHeader([]byte(k)) {

		return
	}
	w.trailers = moxierun.Push(w.trailers, []byte(k))
}

func (w *response) requestTooLarge() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).requestTooLarge called on nil"))
	}
	w.closeAfterReply = true
	w.requestBodyLimitHit = true
	if !w.wroteHeader {
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Set(moxierun.Lit("Connection"), moxierun.Lit("close"))
		}()
	}
}

func (w *response) disableWriteContinue() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).disableWriteContinue called on nil"))
	}
	w.canWriteContinue = false
}

type writerOnly struct {
	io.Writer
}

func (w *response) ReadFrom(src io.Reader) (n int64, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).ReadFrom called on nil"))
	}
	buf := getCopyBuf()
	_ = buf
	defer putCopyBuf(buf)

	rf, ok := w.conn.rwc.(io.ReaderFrom)
	_ = rf
	_ = ok
	if !ok {
		return io.CopyBuffer(writerOnly{w}, src, buf)
	}

	if !w.cw.wroteHeader {
		n3, er3 := io.CopyBuffer(writerOnly{w}, io.LimitReader(src, int64(sniffLen)), buf)
		_ = n3
		_ = er3
		n += n3
		if er3 != nil || n3 < int64(sniffLen) {
			return n, er3
		}
	}
	w.w.Flush()
	w.cw.flush()

	if !w.cw.chunking && w.bodyAllowed() && !moxierun.BytesEqual([]byte(w.req.Method), moxierun.Lit("HEAD")) {
		n4, er4 := rf.ReadFrom(src)
		_ = n4
		_ = er4
		n += n4
		w.written += n4
		return n, er4
	}
	n0, err := io.CopyBuffer(writerOnly{w}, src, buf)
	_ = n0
	_ = err
	n += n0
	return n, err
}

func (s *Server) newConn(rwc net.Conn) (rconn *conn) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).newConn called on nil"))
	}
	c := &conn{server: s, rwc: rwc}
	_ = c
	return c
}

type readResult struct {
	n   int32
	err error
	b   byte
}

type connReader struct {
	rwc     net.Conn
	conn    *conn
	hasByte bool
	byteBuf []byte
	inRead  bool
	aborted bool
	remain  int64
}

func (cr *connReader) lock() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).lock called on nil"))
	}
}

func (cr *connReader) unlock() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).unlock called on nil"))
	}
}

func (cr *connReader) releaseConn() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).releaseConn called on nil"))
	}
	cr.lock()
	defer cr.unlock()
	cr.conn = nil
}

func (cr *connReader) startBackgroundRead() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).startBackgroundRead called on nil"))
	}

}

func (cr *connReader) backgroundRead() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).backgroundRead called on nil"))
	}
	n, err := cr.rwc.Read(moxierun.Reslice(cr.byteBuf, int32(0), int32(len(cr.byteBuf))))
	_ = n
	_ = err
	cr.lock()
	if n == 1 {
		cr.hasByte = true

	}
	if ne, ok := err.(net.Error); ok && cr.aborted && ne.Timeout() {

	} else if err != nil {
		cr.handleReadErrorLocked(err)
	}
	cr.aborted = false
	cr.inRead = false
	cr.unlock()
}

func (cr *connReader) abortPendingRead() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).abortPendingRead called on nil"))
	}
	cr.lock()
	defer cr.unlock()
	if !cr.inRead {
		return
	}
	cr.aborted = true
	cr.rwc.SetReadDeadline(_aLongTimeAgo())
	cr.rwc.SetReadDeadline(time.Time{})
}

func (cr *connReader) setReadLimit(remain int64) {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).setReadLimit called on nil"))
	}
	cr.remain = remain
}

func (cr *connReader) setInfiniteReadLimit() {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).setInfiniteReadLimit called on nil"))
	}
	cr.remain = maxInt64
}

func (cr *connReader) hitReadLimit() (rok bool) {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).hitReadLimit called on nil"))
	}
	return cr.remain <= 0
}

func (cr *connReader) handleReadErrorLocked(_ error) {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).handleReadErrorLocked called on nil"))
	}
	if cr.conn == nil {
		return
	}
	cr.conn.cancelCtx.Cancel()
	if res := cr.conn.curReq; res != nil {
		res.closeNotify()
	}
}

func (cr *connReader) Read(p []byte) (n int32, err error) {
	if cr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*connReader).Read called on nil"))
	}
	cr.lock()
	if cr.conn == nil {
		cr.unlock()
		return cr.rwc.Read(p)
	}
	if cr.inRead {
		hijacked := cr.conn.hijacked()
		_ = hijacked
		cr.unlock()
		if hijacked {
			moxierun.Fatal(moxierun.Lit("invalid Body.Read call. After hijacked, the original Request must not be used"))
		}
		moxierun.Fatal(moxierun.Lit("invalid concurrent Body.Read call"))
	}
	if cr.hitReadLimit() {
		cr.unlock()
		return 0, io.EOF
	}
	if int32(len(p)) == 0 {
		cr.unlock()
		return 0, nil
	}
	if int64(int32(len(p))) > cr.remain {
		p = moxierun.Resize(p, int32(cr.remain))
	}
	if cr.hasByte {
		p[0] = cr.byteBuf[0]
		cr.hasByte = false
		cr.unlock()
		return 1, nil
	}
	cr.inRead = true
	cr.unlock()
	n, err = cr.rwc.Read(p)
	cr.lock()
	cr.inRead = false
	if err != nil {
		cr.handleReadErrorLocked(err)
	}
	cr.remain -= int64(n)
	cr.unlock()
	return n, err
}

var copyBufPoolSize int32 = 32 * 1024

func getCopyBuf() (rb []byte) { return make([]byte, copyBufPoolSize) }

func putCopyBuf(b []byte) {
}

func newBufioReader(r io.Reader) (rreader *bufio.Reader) {
	return bufio.NewReader(r)
}

func putBufioReader(br *bufio.Reader) { br.Reset(nil) }

func newBufioWriterSize(w io.Writer, size int32) (rwriter *bufio.Writer) {
	return bufio.NewWriterSize(w, size)
}

func putBufioWriter(bw *bufio.Writer) { bw.Reset(nil) }

var DefaultMaxHeaderBytes int32 = 1 << 20

func (s *Server) maxHeaderBytes() (rn int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).maxHeaderBytes called on nil"))
	}
	if s.MaxHeaderBytes > 0 {
		return s.MaxHeaderBytes
	}
	return DefaultMaxHeaderBytes
}

func (s *Server) initialReadLimitSize() (rn int64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).initialReadLimitSize called on nil"))
	}
	return int64(s.maxHeaderBytes()) + 4096
}

func (s *Server) tlsHandshakeTimeout() (rduration time.Duration) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).tlsHandshakeTimeout called on nil"))
	}
	var ret time.Duration
	_ = ret
	for _, v := range [...]time.Duration{s.ReadHeaderTimeout, s.ReadTimeout, s.WriteTimeout} {
		_ = v
		if v <= 0 {
			continue
		}
		if ret == 0 || v < ret {
			ret = v
		}
	}
	return ret
}

type expectContinueReader struct {
	resp       *response
	readCloser io.ReadCloser
	closed     bool
	sawEOF     bool
}

func (ecr *expectContinueReader) Read(p []byte) (n int32, err error) {
	if ecr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*expectContinueReader).Read called on nil"))
	}
	if ecr.closed {
		return 0, ErrBodyReadAfterClose
	}
	w := ecr.resp
	_ = w
	if w.canWriteContinue {
		w.conn.bufw.WriteString(moxierun.Lit("HTTP/1.1 100 Continue\r\n\r\n"))
		w.conn.bufw.Flush()
		w.canWriteContinue = false
	}
	n, err = ecr.readCloser.Read(p)
	if err == io.EOF {
		ecr.sawEOF = true
	}
	return n, err
}

func (ecr *expectContinueReader) Close() (rerr error) {
	if ecr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*expectContinueReader).Close called on nil"))
	}
	ecr.closed = true
	return ecr.readCloser.Close()
}

var TimeFormat = moxierun.Lit("Mon, 02 Jan 2006 15:04:05 GMT")

var errTooLarge error

func setWriteDeadlineAfter(rwc net.Conn, d time.Duration) {
	rwc.SetWriteDeadline(func() time.Time {
		__moxie_recv := time.Now()
		_ = __moxie_recv
		return __moxie_recv.Add(d)
	}())
}

func (c *conn) readRequest(ctx context.Context) (w *response, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).readRequest called on nil"))
	}
	if c.hijacked() {
		return nil, ErrHijacked
	}
	var (
		wholeReqDeadline time.Time
		hdrDeadline      time.Time
	)
	_ = wholeReqDeadline
	_ = hdrDeadline

	t0 := time.Now()
	_ = t0
	if d := c.server.readHeaderTimeout(); d > 0 {
		hdrDeadline = t0.Add(d)
	}
	if d := c.server.ReadTimeout; d > 0 {
		wholeReqDeadline = t0.Add(d)
	}
	c.rwc.SetReadDeadline(hdrDeadline)
	if d := c.server.WriteTimeout; d > 0 {
		defer setWriteDeadlineAfter(c.rwc, d)
	}
	c.r.setReadLimit(c.server.initialReadLimitSize())
	if moxierun.BytesEqual([]byte(c.lastMethod), moxierun.Lit("POST")) {

		peek, _ := c.bufr.Peek(4)
		_ = peek
		c.bufr.Discard(numLeadingCRorLF(peek))
	}
	req, err := readRequest(c.bufr)
	_ = req
	_ = err
	if err != nil {
		if c.r.hitReadLimit() {
			return nil, errTooLarge
		}
		return nil, err
	}
	if !http1ServerSupportsRequest(req) {
		return nil, func() error {
			__moxie_iface := statusError{StatusHTTPVersionNotSupported, moxierun.Lit("unsupported protocol version")}
			return &__moxie_iface
		}()
	}
	c.lastMethod = []byte(req.Method)
	c.r.setInfiniteReadLimit()
	hosts, haveHost := req.Header[string("Host")]
	_ = hosts
	_ = haveHost
	isH2Upgrade := req.isH2Upgrade()
	_ = isH2Upgrade
	if req.ProtoAtLeast(1, 1) && (!haveHost || int32(len(hosts)) == 0) && !isH2Upgrade && !moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("CONNECT")) {
		return nil, badRequestError(moxierun.Lit("missing required Host header"))
	}
	if int32(len(hosts)) == 1 && !httpguts.ValidHostHeader(hosts[0]) {
		return nil, badRequestError(moxierun.Lit("malformed Host header"))
	}
	for _, k := range moxierun.SortedKeys(req.Header) {
		_ = k
		vv := req.Header[k]
		_ = vv
		if !httpguts.ValidHeaderFieldName([]byte(k)) {
			return nil, badRequestError(moxierun.Lit("invalid header name"))
		}
		for _, v := range vv {
			_ = v
			if !httpguts.ValidHeaderFieldValue(v) {
				return nil, badRequestError(moxierun.Lit("invalid header value"))
			}
		}
	}

	delete(req.Header, string(moxierun.Lit("Host")))
	ctx, cancelCtx := context.WithCancel(ctx)
	_ = ctx
	_ = cancelCtx
	req.ctx = ctx
	req.server = c.server
	req.localAddr = c.rwc.LocalAddr()
	req.RemoteAddr = []byte(c.remoteAddr)
	req.TLS = c.tlsState
	if bod2, ok := req.Body.(*body); ok {
		bod2.doEarlyClose = true
	}

	if !hdrDeadline.Equal(wholeReqDeadline) {
		c.rwc.SetReadDeadline(wholeReqDeadline)
	}
	w = &response{conn: c, cancelCtx: cancelCtx, req: req, reqBody: req.Body, handlerHeader: Header{}, contentLength: -1, dateBuf: make([]byte, 0, 29), clenBuf: make([]byte, 0, 10), statusBuf: make([]byte, 3), wants10KeepAlive: req.wantsHttp10KeepAlive(), wantsClose: req.wantsClose()}

	if isH2Upgrade {
		w.closeAfterReply = true
	}
	w.cw.res = w
	w.w = newBufioWriterSize(&w.cw, bufferBeforeChunkingSize)
	return w, nil
}

func http1ServerSupportsRequest(req *Request) (rok bool) {
	if req.ProtoMajor == 1 {
		return true
	}

	if req.ProtoMajor == 2 && req.ProtoMinor == 0 && moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("PRI")) && moxierun.BytesEqual([]byte(req.RequestURI), moxierun.Lit("*")) {
		return true
	}

	return false
}

func (w *response) Header() (rheader Header) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).Header called on nil"))
	}
	if w.cw.header == nil && w.wroteHeader && !w.cw.wroteHeader {

		w.cw.header = w.handlerHeader.Clone()
	}
	w.calledHeader = true
	return w.handlerHeader
}

var maxPostHandlerReadBytes int64 = 256 << 10

func checkWriteHeaderCode(code int32) {

	if code < 100 || code > 999 {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("invalid WriteHeader code %v"), code))
	}
}

func relevantCaller() (rframe runtime.Frame) {
	pc := make([]uintptr, 16)
	_ = pc
	n := runtime.Callers(1, pc)
	_ = n
	frames := runtime.CallersFrames(moxierun.Reslice(pc, int32(0), int32(n)))
	_ = frames
	var frame runtime.Frame
	_ = frame
	for {
		fram2, more := frames.Next()
		_ = fram2
		_ = more
		if !bytes.HasPrefix([]byte(fram2.Function), moxierun.Lit("net/http.")) {
			return fram2
		}
		if !more {
			break
		}
	}
	return frame
}

func (w *response) WriteHeader(code int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).WriteHeader called on nil"))
	}
	if w.conn.hijacked() {
		caller := relevantCaller()
		_ = caller
		w.conn.server.logf(moxierun.Lit("http: response.WriteHeader on hijacked connection from %s (%s:%d)"), moxierun.AsStringer(caller.Function), moxierun.AsStringer(path.Base([]byte(caller.File))), moxierun.AsStringerInt32(caller.Line))
		return
	}
	if w.wroteHeader {
		caller := relevantCaller()
		_ = caller
		w.conn.server.logf(moxierun.Lit("http: superfluous response.WriteHeader call from %s (%s:%d)"), moxierun.AsStringer(caller.Function), moxierun.AsStringer(path.Base([]byte(caller.File))), moxierun.AsStringerInt32(caller.Line))
		return
	}
	checkWriteHeaderCode(code)
	if code < 101 || code > 199 {

		w.disableWriteContinue()
	}

	if code >= 100 && code <= 199 && code != StatusSwitchingProtocols {
		writeStatusLine(w.conn.bufw, w.req.ProtoAtLeast(1, 1), code, w.statusBuf)

		w.handlerHeader.WriteSubset(w.conn.bufw, _excludedHeadersNoBody())
		w.conn.bufw.Write(crlf)
		w.conn.bufw.Flush()
		return
	}
	w.wroteHeader = true
	w.status = code
	if w.calledHeader && w.cw.header == nil {
		w.cw.header = w.handlerHeader.Clone()
	}
	if cl := []byte(headerGet(w.handlerHeader, moxierun.Lit("Content-Length"))); int32(len(cl)) != 0 {
		v, err := strconv.ParseInt([]byte(cl), 10, 64)
		_ = v
		_ = err
		if err == nil && v >= 0 {
			w.contentLength = v
		} else {
			w.conn.server.logf(moxierun.Lit("http: invalid Content-Length of %q"), moxierun.AsStringer(cl))
			w.handlerHeader.Del(moxierun.Lit("Content-Length"))
		}
	}
}

type extraHeader struct {
	contentType      []byte
	connection       []byte
	transferEncoding []byte
	date             []byte
	contentLength    []byte
}

func _extraHeaderKeys() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("Content-Type"), moxierun.Lit("Connection"), moxierun.Lit("Transfer-Encoding")}
}

var headerContentLength = moxierun.Lit("Content-Length: ")

var headerDate = moxierun.Lit("Date: ")

func (h *extraHeader) Write(w *bufio.Writer) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*extraHeader).Write called on nil"))
	}
	if !moxierun.BytesEqual(h.date, nil) {
		w.Write(headerDate)
		w.Write(h.date)
		w.Write(crlf)
	}
	if !moxierun.BytesEqual(h.contentLength, nil) {
		w.Write(headerContentLength)
		w.Write(h.contentLength)
		w.Write(crlf)
	}
	ehk := _extraHeaderKeys()
	_ = ehk
	for __moxie_i, v := range [][]byte{[]byte(h.contentType), []byte(h.connection), []byte(h.transferEncoding)} {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if int32(len(v)) != 0 {
			w.Write(ehk[i])
			w.Write(colonSpace)
			w.WriteString(v)
			w.Write(crlf)
		}
	}
}

func delHeaderExcluded(key []byte, owned bool, header Header, excludeHeader *map[string]bool) {
	if owned {
		header.Del(key)
		return
	}
	if _, ok := header[string(key)]; !ok {
		return
	}
	if *excludeHeader == nil {
		*excludeHeader = map[string]bool{}
	}
	(*excludeHeader)[string(key)] = true
}

func (cw *chunkWriter) writeHeader(p []byte) {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*chunkWriter).writeHeader called on nil"))
	}
	if cw.wroteHeader {
		return
	}
	cw.wroteHeader = true
	w := cw.res
	_ = w
	keepAlivesEnabled := w.conn.server.doKeepAlives()
	_ = keepAlivesEnabled
	isHEAD := moxierun.BytesEqual([]byte(w.req.Method), moxierun.Lit("HEAD"))
	_ = isHEAD

	header := cw.header
	_ = header
	owned := header != nil
	_ = owned
	if !owned {
		header = w.handlerHeader
	}
	var excludeHeader map[string]bool
	_ = excludeHeader
	var setHeader extraHeader
	_ = setHeader

	trailers := false
	_ = trailers
	for _, k := range moxierun.SortedKeys(cw.header) {
		_ = k
		if bytes.HasPrefix([]byte(k), TrailerPrefix) {
			if excludeHeader == nil {
				excludeHeader = map[string]bool{}
			}
			excludeHeader[string(k)] = true
			trailers = true
		}
	}

	for _, v := range cw.header[string("Trailer")] {
		_ = v
		trailers = true
		foreachHeaderElement(v, cw.res)
	}
	te := []byte(headerGet(header, moxierun.Lit("Transfer-Encoding")))
	_ = te
	hasTE := int32(len(te)) != 0
	_ = hasTE

	if w.handlerDone && !trailers && !hasTE && bodyAllowedForStatus(w.status) && !headerHas(header, moxierun.Lit("Content-Length")) && (!isHEAD || int32(len(p)) > 0) {
		w.contentLength = int64(int32(len(p)))

		cw.res.clenBuf = moxierun.Resize(cw.res.clenBuf, 0)
		cw.res.clenBuf = strconv.AppendInt(cw.res.clenBuf, int64(int32(len(p))), 10)
		setHeader.contentLength = cw.res.clenBuf
	}

	if w.wants10KeepAlive && keepAlivesEnabled {
		sentLength := int32(len(headerGet(header, moxierun.Lit("Content-Length")))) != 0
		_ = sentLength
		if sentLength && moxierun.BytesEqual([]byte(headerGet(header, moxierun.Lit("Connection"))), moxierun.Lit("keep-alive")) {
			w.closeAfterReply = false
		}
	}

	hasCL := w.contentLength != -1
	_ = hasCL
	if w.wants10KeepAlive && (isHEAD || hasCL || !bodyAllowedForStatus(w.status)) {
		_, connectionHeaderSet := header[string("Connection")]
		_ = connectionHeaderSet
		if !connectionHeaderSet {
			setHeader.connection = moxierun.Lit("keep-alive")
		}
	} else if !w.req.ProtoAtLeast(1, 1) || w.wantsClose {
		w.closeAfterReply = true
	}
	if moxierun.BytesEqual([]byte(headerGet(header, moxierun.Lit("Connection"))), moxierun.Lit("close")) || !keepAlivesEnabled {
		w.closeAfterReply = true
	}

	if moxierun.BytesEqual([]byte(w.req.Method), moxierun.Lit("CONNECT")) && w.status >= 200 && w.status <= 299 {
		w.closeAfterReply = true
	}

	if ecr, ok := w.req.Body.(*expectContinueReader); ok && !ecr.sawEOF {
		w.closeAfterReply = true
	}

	if w.req.ContentLength != 0 && !w.closeAfterReply && !w.fullDuplex {
		var discard, tooBig bool
		_ = discard
		_ = tooBig
		switch bdy := w.req.Body.(type) {
		case *expectContinueReader:

		case *body:
			switch {
			case bdy.closed:
				if !bdy.sawEOF {

					w.closeAfterReply = true
				}
			case bdy.unreadDataSizeLocked() >= maxPostHandlerReadBytes:
				tooBig = true
			default:
				discard = true
			}
		default:
			discard = true
		}
		if discard {
			_, err := io.CopyN(io.Discard(), w.reqBody, maxPostHandlerReadBytes+1)
			_ = err
			switch err {
			case nil:

				tooBig = true
			case ErrBodyReadAfterClose:

			case io.EOF:

				err = w.reqBody.Close()
				if err != nil {
					w.closeAfterReply = true
				}
			default:

				w.closeAfterReply = true
			}
		}
		if tooBig {
			w.requestTooLarge()
			delHeaderExcluded(moxierun.Lit("Connection"), owned, header, &excludeHeader)
			setHeader.connection = moxierun.Lit("close")
		}
	}
	code := w.status
	_ = code
	if bodyAllowedForStatus(code) {

		_, haveType := header[string("Content-Type")]
		_ = haveType

		ce := []byte(header.Get(moxierun.Lit("Content-Encoding")))
		_ = ce
		hasCE := int32(len(ce)) > 0
		_ = hasCE
		if !hasCE && !haveType && !hasTE && int32(len(p)) > 0 {
			setHeader.contentType = DetectContentType(p)
		}
	} else {
		for _, k := range suppressedHeaders(code) {
			_ = k
			delHeaderExcluded(k, owned, header, &excludeHeader)
		}
	}
	if !headerHas(header, moxierun.Lit("Date")) {
		cw.res.dateBuf = moxierun.Resize(cw.res.dateBuf, 0)
		cw.res.dateBuf = func() []byte {
			__moxie_recv := func() time.Time {
				__moxie_recv := time.Now()
				return __moxie_recv.UTC()
			}()
			_ = __moxie_recv
			return __moxie_recv.AppendFormat(cw.res.dateBuf, TimeFormat)
		}()
		setHeader.date = cw.res.dateBuf
	}
	if hasCL && hasTE && !moxierun.BytesEqual([]byte(te), moxierun.Lit("identity")) {

		w.conn.server.logf(moxierun.Lit("http: WriteHeader called with both Transfer-Encoding of %q and a Content-Length of %d"), moxierun.AsStringer(te), moxierun.AsStringerInt64(w.contentLength))
		delHeaderExcluded(moxierun.Lit("Content-Length"), owned, header, &excludeHeader)
		hasCL = false
	}
	if moxierun.BytesEqual([]byte(w.req.Method), moxierun.Lit("HEAD")) || !bodyAllowedForStatus(code) || code == StatusNoContent {

		delHeaderExcluded(moxierun.Lit("Transfer-Encoding"), owned, header, &excludeHeader)
	} else if hasCL {

		delHeaderExcluded(moxierun.Lit("Transfer-Encoding"), owned, header, &excludeHeader)
	} else if w.req.ProtoAtLeast(1, 1) {

		if hasTE && moxierun.BytesEqual([]byte(te), moxierun.Lit("identity")) {
			cw.chunking = false
			w.closeAfterReply = true
			delHeaderExcluded(moxierun.Lit("Transfer-Encoding"), owned, header, &excludeHeader)
		} else {

			cw.chunking = true
			setHeader.transferEncoding = moxierun.Lit("chunked")
			if hasTE && moxierun.BytesEqual([]byte(te), moxierun.Lit("chunked")) {

				delHeaderExcluded(moxierun.Lit("Transfer-Encoding"), owned, header, &excludeHeader)
			}
		}
	} else {

		w.closeAfterReply = true
		delHeaderExcluded(moxierun.Lit("Transfer-Encoding"), owned, header, &excludeHeader)
	}

	if cw.chunking {
		delHeaderExcluded(moxierun.Lit("Content-Length"), owned, header, &excludeHeader)
	}
	if !w.req.ProtoAtLeast(1, 0) {
		return
	}

	delConnectionHeader := w.closeAfterReply && (!keepAlivesEnabled || !hasToken(headerGet(cw.header, moxierun.Lit("Connection")), moxierun.Lit("close"))) && !isProtocolSwitchResponse(w.status, header)
	_ = delConnectionHeader
	if delConnectionHeader {
		delHeaderExcluded(moxierun.Lit("Connection"), owned, header, &excludeHeader)
		if w.req.ProtoAtLeast(1, 1) {
			setHeader.connection = moxierun.Lit("close")
		}
	}
	writeStatusLine(w.conn.bufw, w.req.ProtoAtLeast(1, 1), code, w.statusBuf)
	cw.header.WriteSubset(w.conn.bufw, excludeHeader)
	setHeader.Write(w.conn.bufw)
	w.conn.bufw.Write(crlf)
}

type headerSink interface {
	declareTrailer(key []byte)
}

func foreachHeaderElement(v []byte, sink headerSink) {
	v = textproto.TrimString([]byte(v))
	if int32(len(v)) == 0 {
		return
	}
	if !bytes.Contains([]byte(v), moxierun.Lit(",")) {
		sink.declareTrailer(v)
		return
	}
	for _, f := range bytes.Split([]byte(v), moxierun.Lit(",")) {
		_ = f
		if f = textproto.TrimString(f); int32(len(f)) != 0 {
			sink.declareTrailer(f)
		}
	}
}

func writeStatusLine(bw *bufio.Writer, is11 bool, code int32, scratch []byte) {
	if is11 {
		bw.WriteString(moxierun.Lit("HTTP/1.1 "))
	} else {
		bw.WriteString(moxierun.Lit("HTTP/1.0 "))
	}
	if text := StatusText(code); int32(len(text)) != 0 {
		bw.Write(strconv.AppendInt(moxierun.Resize(scratch, 0), int64(code), 10))
		bw.WriteByte(' ')
		bw.WriteString(text)
		bw.WriteString(moxierun.Lit("\r\n"))
	} else {

		fmt.Fprintf(bw, moxierun.Lit("%03d status code %d\r\n"), code, code)
	}
}

func (w *response) bodyAllowed() (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).bodyAllowed called on nil"))
	}
	if !w.wroteHeader {
		moxierun.Fatal(moxierun.Lit(""))
	}
	return bodyAllowedForStatus(w.status)
}

func (w *response) Write(data []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).Write called on nil"))
	}
	return w.write(int32(len(data)), data, moxierun.Lit(""))
}

func (w *response) WriteString(data []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).WriteString called on nil"))
	}
	return w.write(int32(len(data)), nil, data)
}

func (w *response) write(lenData int32, dataB []byte, dataS []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).write called on nil"))
	}
	if w.conn.hijacked() {
		if lenData > 0 {
			caller := relevantCaller()
			_ = caller
			w.conn.server.logf(moxierun.Lit("http: response.Write on hijacked connection from %s (%s:%d)"), moxierun.AsStringer(caller.Function), moxierun.AsStringer(path.Base([]byte(caller.File))), moxierun.AsStringerInt32(caller.Line))
		}
		return 0, ErrHijacked
	}
	if w.canWriteContinue {

		w.disableWriteContinue()
	}
	if !w.wroteHeader {
		w.WriteHeader(StatusOK)
	}
	if lenData == 0 {
		return 0, nil
	}
	if !w.bodyAllowed() {
		return 0, ErrBodyNotAllowed
	}
	w.written += int64(lenData)
	if w.contentLength != -1 && w.written > w.contentLength {
		return 0, ErrContentLength
	}
	if !moxierun.BytesEqual(dataB, nil) {
		return w.w.Write(dataB)
	} else {
		return w.w.WriteString([]byte(dataS))
	}
	panic("moxie: unreachable")
}

func (w *response) finishRequest() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).finishRequest called on nil"))
	}
	w.handlerDone = true
	if !w.wroteHeader {
		w.WriteHeader(StatusOK)
	}
	w.w.Flush()
	putBufioWriter(w.w)
	w.cw.close()
	w.conn.bufw.Flush()
	w.conn.r.abortPendingRead()

	w.reqBody.Close()
	if w.req.MultipartForm != nil {
		w.req.MultipartForm.RemoveAll()
	}
}

func (w *response) shouldReuseConnection() (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).shouldReuseConnection called on nil"))
	}
	if w.closeAfterReply {

		return false
	}
	if !moxierun.BytesEqual([]byte(w.req.Method), moxierun.Lit("HEAD")) && w.contentLength != -1 && w.bodyAllowed() && w.contentLength != w.written {

		return false
	}

	if w.conn.werr != nil {
		return false
	}
	if w.closedRequestBodyEarly() {
		return false
	}
	return true
}

func (w *response) closedRequestBodyEarly() (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).closedRequestBodyEarly called on nil"))
	}
	bod3, ok := w.req.Body.(*body)
	_ = bod3
	_ = ok
	return ok && bod3.didEarlyClose()
}

func (w *response) Flush() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).Flush called on nil"))
	}
	w.FlushError()
}

func (w *response) FlushError() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).FlushError called on nil"))
	}
	if !w.wroteHeader {
		w.WriteHeader(StatusOK)
	}
	err := w.w.Flush()
	_ = err
	e2 := w.cw.flush()
	_ = e2
	if err == nil {
		err = e2
	}
	return err
}

func (c *conn) finalFlush() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).finalFlush called on nil"))
	}
	if c.bufr != nil {

		putBufioReader(c.bufr)
		c.bufr = nil
	}
	if c.bufw != nil {
		c.bufw.Flush()

		putBufioWriter(c.bufw)
		c.bufw = nil
	}
}

func (c *conn) close() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).close called on nil"))
	}
	c.finalFlush()
	c.rwc.Close()
}

var rstAvoidanceDelay = 500 * time.Millisecond

type closeWriter interface {
	CloseWrite() error
}

func (c *conn) closeWriteAndWait() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).closeWriteAndWait called on nil"))
	}
	c.finalFlush()
	if tcp, ok := c.rwc.(closeWriter); ok {
		tcp.CloseWrite()
	}

	time.Sleep(rstAvoidanceDelay)
}

func validNextProto(proto []byte) (rok bool) {
	switch {
	case moxierun.BytesEqual([]byte(proto), moxierun.Lit("")), moxierun.BytesEqual([]byte(proto), moxierun.Lit("http/1.1")), moxierun.BytesEqual([]byte(proto), moxierun.Lit("http/1.0")):
		return false
	}
	return true
}

var runHooks = true

var skipHooks = false

func (c *conn) setState(nc net.Conn, state ConnState, runHook bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).setState called on nil"))
	}
	srv := c.server
	_ = srv
	switch state {
	case StateNew:
		srv.trackConn(c, true)
	case StateHijacked, StateClosed:
		srv.trackConn(c, false)
	}
	if state > 0xff || state < 0 {
		moxierun.Fatal(moxierun.Lit("internal error"))
	}
	packedState := uint64(func() int64 {
		__moxie_recv := time.Now()
		_ = __moxie_recv
		return __moxie_recv.Unix()
	}()<<8) | uint64(state)
	_ = packedState
	c.curState = packedState
	if !runHook {
		return
	}
	if hook := srv.ConnState; hook != nil {
		hook(nc, state)
	}
}

func (c *conn) getState() (state ConnState, unixSec int64) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).getState called on nil"))
	}
	packedState := c.curState
	_ = packedState
	return ConnState(packedState & 0xff), int64(packedState >> 8)
}

func badRequestError(e []byte) (rerr error) {
	return func() error {
		__moxie_iface := statusError{StatusBadRequest, []byte(e)}
		return &__moxie_iface
	}()
}

type statusError struct {
	code int32
	text []byte
}

func (e statusError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{[]byte(StatusText(e.code)), moxierun.Lit(": "), []byte(e.text)}))
}

func (e statusError) String() (rs string) { return string(e.Error()) }

var ErrAbortHandler error

func isCommonNetReadError(err error) (rok bool) {
	if err == io.EOF {
		return true
	}
	if neterr, ok := err.(net.Error); ok && neterr.Timeout() {
		return true
	}
	if oe, ok := err.(*net.OpError); ok && moxierun.BytesEqual([]byte(oe.Op), moxierun.Lit("read")) {
		return true
	}
	return false
}

type connectionStater interface {
	ConnectionState() tls.ConnectionState
}

func (c *conn) finishServe(doHooks bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).finishServe called on nil"))
	}
	res := c.curReq
	_ = res
	if res != nil {
		res.cancelCtx.Cancel()
		res.disableWriteContinue()
	}
	if !c.hijacked() {
		if res != nil {
			res.conn.r.abortPendingRead()
			res.reqBody.Close()
		}
		c.close()
		c.setState(c.rwc, StateClosed, doHooks)
	}
}

func (c *conn) serve(ctx context.Context) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).serve called on nil"))
	}
	initServerOnce()
	if ra := c.rwc.RemoteAddr(); ra != nil {
		c.remoteAddr = []byte(ra.String())
	}
	defer c.finishServe(runHooks)
	if tlsConn, ok := c.rwc.(*tls.Conn); ok {
		tlsTO := c.server.tlsHandshakeTimeout()
		_ = tlsTO
		if tlsTO > 0 {
			dl := func() time.Time {
				__moxie_recv := time.Now()
				_ = __moxie_recv
				return __moxie_recv.Add(tlsTO)
			}()
			_ = dl
			c.rwc.SetReadDeadline(dl)
			c.rwc.SetWriteDeadline(dl)
		}
		if err := tlsConn.HandshakeContext(ctx); err != nil {

			var reason []byte
			_ = reason
			if re, o2 := moxierun.AssertOK[tls.RecordHeaderError](err); o2 && re.Conn != nil && tlsRecordHeaderLooksLikeHTTP(re.RecordHeader) {
				io.WriteString(re.Conn, moxierun.Lit("HTTP/1.0 400 Bad Request\r\n\r\nClient sent an HTTP request to an HTTPS server.\n"))
				re.Conn.Close()
				reason = moxierun.Lit("client sent an HTTP request to an HTTPS server")
			} else {
				reason = []byte(err.Error())
			}
			c.server.logf(moxierun.Lit("http: TLS handshake error from %s: %v"), c.rwc.RemoteAddr(), moxierun.AsStringer(reason))
			return
		}

		if tlsTO > 0 {
			c.rwc.SetReadDeadline(time.Time{})
			c.rwc.SetWriteDeadline(time.Time{})
		}
		c.tlsState = &tls.ConnectionState{}
		*c.tlsState = tlsConn.ConnectionState()
		if proto := c.tlsState.NegotiatedProtocol; validNextProto(proto) {
			if fn := c.server.TLSNextProto[string(proto)]; fn != nil {
				h := initALPNRequest{ctx, tlsConn, serverHandler{c.server}}
				_ = h

				c.setState(c.rwc, StateActive, skipHooks)
				fn.serveTLSNextProto(c.server, tlsConn, &h)
			}
			return
		}
	}

	if c.tlsState == nil {
		if tc, ok := c.rwc.(connectionStater); ok {
			c.tlsState = &tls.ConnectionState{}
			*c.tlsState = tc.ConnectionState()
		}
	}
	ctx, cancelCtx := context.WithCancel(ctx)
	_ = ctx
	_ = cancelCtx
	c.cancelCtx = cancelCtx
	defer cancelCtx.Cancel()
	c.r = &connReader{conn: c, rwc: c.rwc, byteBuf: make([]byte, 1)}
	c.bufr = newBufioReader(c.r)
	c.bufw = newBufioWriterSize(func() io.Writer {
		__moxie_iface_tmp := checkConnErrorWriter{c}
		return &__moxie_iface_tmp
	}(), 4<<10)
	protos := c.server.protocols()
	_ = protos
	if c.tlsState == nil && protos.UnencryptedHTTP2() {
		if c.maybeServeUnencryptedHTTP2(ctx) {
			return
		}
	}
	if !protos.HTTP1() {
		return
	}
	for {
		if !c.serveRequest(ctx) {
			return
		}
	}
}

func (c *conn) serveRequest(ctx context.Context) (keep bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).serveRequest called on nil"))
	}
	w, lerr := c.readRequest(ctx)
	_ = w
	_ = lerr
	if c.r.remain != c.server.initialReadLimitSize() {

		c.setState(c.rwc, StateActive, runHooks)
	}
	if c.server.shuttingDown() {
		return false
	}
	if lerr != nil {
		var errorHeaders = moxierun.Lit("\r\nContent-Type: text/plain; charset=utf-8\r\nConnection: close\r\n\r\n")
		_ = errorHeaders
		switch {
		case lerr == errTooLarge:

			var publicErr = moxierun.Lit("431 Request Header Fields Too Large")
			fmt.Fprintf(c.rwc, moxierun.ConcatN([][]byte{moxierun.Lit("HTTP/1.1 "), []byte(publicErr), []byte(errorHeaders), []byte(publicErr)}))
			c.closeWriteAndWait()
			return false
		case isUnsupportedTEError(lerr):
			var code int32 = StatusNotImplemented

			fmt.Fprintf(c.rwc, moxierun.Lit("HTTP/1.1 %d %s%sUnsupported transfer encoding"), code, StatusText(code), errorHeaders)
			return false
		case isCommonNetReadError(lerr):
			return
		default:
			if v, ok := moxierun.AssertOK[statusError](lerr); ok {
				fmt.Fprintf(c.rwc, moxierun.Lit("HTTP/1.1 %d %s: %s%s%d %s: %s"), v.code, StatusText(v.code), v.text, errorHeaders, v.code, StatusText(v.code), v.text)
				return false
			}
			var publicErr = moxierun.Lit("400 Bad Request")
			fmt.Fprintf(c.rwc, moxierun.ConcatN([][]byte{moxierun.Lit("HTTP/1.1 "), []byte(publicErr), []byte(errorHeaders), []byte(publicErr)}))
			return false
		}
	}

	req := w.req
	_ = req
	if req.expectsContinue() {
		if req.ProtoAtLeast(1, 1) && req.ContentLength != 0 {

			req.Body = &expectContinueReader{readCloser: req.Body, resp: w}
			w.canWriteContinue = true
		}
	} else if int32(len(headerGet(req.Header, moxierun.Lit("Expect")))) != 0 {
		w.sendExpectationFailed()
		return false
	}
	c.curReq = w
	if requestBodyRemains(req.Body) {
		registerOnHitEOF(req.Body, w.conn.r)
	} else {
		w.conn.r.startBackgroundRead()
	}
	func() {
		__moxie_recv := serverHandler{c.server}
		_ = __moxie_recv
		__moxie_recv.ServeHTTP(w, w.req)
	}()
	w.cancelCtx.Cancel()
	if c.hijacked() {
		c.r.releaseConn()
		return false
	}
	w.finishRequest()
	c.rwc.SetWriteDeadline(time.Time{})
	if !w.shouldReuseConnection() {
		if w.requestBodyLimitHit || w.closedRequestBodyEarly() {
			c.closeWriteAndWait()
		}
		return false
	}
	c.setState(c.rwc, StateIdle, runHooks)
	c.curReq = nil
	if !w.conn.server.doKeepAlives() {

		return false
	}
	if d := c.server.idleTimeout(); d > 0 {
		c.rwc.SetReadDeadline(func() time.Time {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.Add(d)
		}())
	} else {
		c.rwc.SetReadDeadline(time.Time{})
	}

	if _, err := c.bufr.Peek(4); err != nil {
		return false
	}
	c.rwc.SetReadDeadline(time.Time{})
	return true
}

type unencryptedHTTP2Request struct {
	ctx context.Context
	c   net.Conn
	h   serverHandler
}

func (h *unencryptedHTTP2Request) BaseContext() (rcontext context.Context) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*unencryptedHTTP2Request).BaseContext called on nil"))
	}
	return h.ctx
}

func (h *unencryptedHTTP2Request) ServeHTTP(rw ResponseWriter, req *Request) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*unencryptedHTTP2Request).ServeHTTP called on nil"))
	}
	if req.Body == nil {
		req.Body = &NoBody
	}
	if int32(len(req.RemoteAddr)) == 0 {
		req.RemoteAddr = []byte(h.c.RemoteAddr().String())
	}
	h.h.ServeHTTP(rw, req)
}

type unencryptedNetConnInTLSConn struct {
	net.Conn
	conn net.Conn
}

func (c *unencryptedNetConnInTLSConn) UnencryptedNetConn() (rconn net.Conn) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*unencryptedNetConnInTLSConn).UnencryptedNetConn called on nil"))
	}
	return c.conn
}

func unencryptedTLSConn(c net.Conn) (rconn *tls.Conn) {
	return tls.Client(unencryptedNetConnInTLSConn{conn: c}, nil)
}

var nextProtoUnencryptedHTTP2 = moxierun.Lit("unencrypted_http2")

func (c *conn) maybeServeUnencryptedHTTP2(ctx context.Context) (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*conn).maybeServeUnencryptedHTTP2 called on nil"))
	}
	fn, ok := c.server.TLSNextProto[string(nextProtoUnencryptedHTTP2)]
	_ = fn
	_ = ok
	if !ok {
		return false
	}
	hasPreface := func(c *conn, preface []byte) bool {
		c.r.setReadLimit(int64(int32(len(preface))) - int64(c.bufr.Buffered()))
		got, err := c.bufr.Peek(int32(len(preface)))
		_ = got
		_ = err
		c.r.setInfiniteReadLimit()
		return err == nil && bytes.Equal(got, preface)
	}
	_ = hasPreface
	if !hasPreface(c, moxierun.Lit("PRI * HTTP/2.0")) {
		return false
	}
	if !hasPreface(c, moxierun.Lit("PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n")) {
		return false
	}
	c.setState(c.rwc, StateActive, skipHooks)
	h := unencryptedHTTP2Request{ctx, c.rwc, serverHandler{c.server}}
	_ = h
	fn.serveTLSNextProto(c.server, unencryptedTLSConn(c.rwc), &h)
	return true
}

func (w *response) sendExpectationFailed() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).sendExpectationFailed called on nil"))
	}
	func() {
		__moxie_recv := w.Header()
		_ = __moxie_recv
		__moxie_recv.Set(moxierun.Lit("Connection"), moxierun.Lit("close"))
	}()
	w.WriteHeader(StatusExpectationFailed)
	w.finishRequest()
}

func (w *response) Hijack() (rwc net.Conn, buf *bufio.ReadWriter, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).Hijack called on nil"))
	}
	if w.handlerDone {
		moxierun.Fatal(moxierun.Lit("net/http: Hijack called after ServeHTTP finished"))
	}
	w.disableWriteContinue()
	if w.wroteHeader {
		w.cw.flush()
	}
	c := w.conn
	_ = c

	rwc, buf, err = c.hijackLocked()
	if err == nil {
		putBufioWriter(w.w)
		w.w = nil
	}
	return moxierun.Clone(rwc), buf, err
}

func (w *response) CloseNotify() (rbool <-chan bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).CloseNotify called on nil"))
	}
	if w.handlerDone {
		moxierun.Fatal(moxierun.Lit("net/http: CloseNotify called after ServeHTTP finished"))
	}
	if w.closeNotifyCh == nil {
		w.closeNotifyCh = make(chan bool, 1)
		if w.closeNotifyTriggered {
			w.closeNotifyCh <- true
		}
	}
	return w.closeNotifyCh
}

func (w *response) closeNotify() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*response).closeNotify called on nil"))
	}
	if w.closeNotifyTriggered {
		return
	}
	w.closeNotifyTriggered = true
	if w.closeNotifyCh != nil {
		w.closeNotifyCh <- true
	}
}

type eofSink interface {
	startBackgroundRead()
}

func registerOnHitEOF(rc io.ReadCloser, sink eofSink) {
	switch v := rc.(type) {
	case *expectContinueReader:
		registerOnHitEOF(v.readCloser, sink)
	case *body:
		v.registerOnHitEOF(sink)
	default:
		moxierun.Fatal(moxierun.Lit("unexpected body reader type"))
	}
}

func requestBodyRemains(rc io.ReadCloser) (rok bool) {
	if rc == NoBody {
		return false
	}
	switch v := rc.(type) {
	case *expectContinueReader:
		return requestBodyRemains(v.readCloser)
	case *body:
		return v.bodyRemains()
	default:
		moxierun.Fatal(moxierun.Lit("unexpected body reader type"))
	}
	panic("moxie: unreachable")
}

type HandlerFunc func(ResponseWriter, *Request)

func (f *HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*HandlerFunc).ServeHTTP called on nil"))
	}
	(*f)(w, r)
}

func Error(w ResponseWriter, errMsg []byte, code int32) {
	h := w.Header()
	_ = h

	h.Del(moxierun.Lit("Content-Length"))

	h.Set(moxierun.Lit("Content-Type"), moxierun.Lit("text/plain; charset=utf-8"))
	h.Set(moxierun.Lit("X-Content-Type-Options"), moxierun.Lit("nosniff"))
	w.WriteHeader(code)
	fmt.Fprintln(w, moxierun.AsStringer(errMsg))
}

func NotFound(w ResponseWriter, r *Request) {
	Error(w, moxierun.Lit("404 page not found"), StatusNotFound)
}

func NotFoundHandler() (rhandler Handler) {
	return func() Handler {
		__moxie_iface_tmp := HandlerFunc(NotFound)
		return &__moxie_iface_tmp
	}()
}

type stripPrefixHandler struct {
	prefix []byte
	h      Handler
}

func (x *stripPrefixHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*stripPrefixHandler).ServeHTTP called on nil"))
	}
	p := bytes.TrimPrefix([]byte(r.URL.Path), []byte(x.prefix))
	_ = p
	rp := bytes.TrimPrefix([]byte(r.URL.RawPath), []byte(x.prefix))
	_ = rp
	if int32(len(p)) < int32(len(r.URL.Path)) && (int32(len(r.URL.RawPath)) == 0 || int32(len(rp)) < int32(len(r.URL.RawPath))) {
		r2 := &Request{}
		_ = r2
		*r2 = *r
		r2.URL = &url.URL{}
		*r2.URL = *r.URL
		r2.URL.Path = p
		r2.URL.RawPath = rp
		x.h.ServeHTTP(w, r2)
	} else {
		NotFound(w, r)
	}
}

func StripPrefix(prefix []byte, h Handler) (rhandler Handler) {
	if int32(len(prefix)) == 0 {
		return h
	}
	return &stripPrefixHandler{prefix: []byte(prefix), h: h}
}

type methodNotAllowedHandler struct {
	allowed [][]byte
}

func (x *methodNotAllowedHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*methodNotAllowedHandler).ServeHTTP called on nil"))
	}
	func() {
		__moxie_recv := w.Header()
		_ = __moxie_recv
		__moxie_recv.Set(moxierun.Lit("Allow"), bytes.Join(x.allowed, moxierun.Lit(", ")))
	}()
	Error(w, StatusText(StatusMethodNotAllowed), StatusMethodNotAllowed)
}

func Redirect(w ResponseWriter, r *Request, ur2 []byte, code int32) {
	if u, err := urlpkg.Parse([]byte(ur2)); err == nil {

		if int32(len(u.Scheme)) == 0 && int32(len(u.Host)) == 0 {
			oldpath := []byte(r.URL.Path)
			_ = oldpath
			if int32(len(oldpath)) == 0 {

				oldpath = moxierun.Lit("/")
			}

			if int32(len(ur2)) == 0 || ur2[0] != '/' {

				olddir, _ := path.Split([]byte(oldpath))
				_ = olddir
				ur2 = moxierun.Concat([]byte(olddir), []byte(ur2))
			}
			var query []byte
			_ = query
			if i := bytes.Index([]byte(ur2), moxierun.Lit("?")); i != -1 {
				ur2, query = ur2[:i], ur2[i:]
			}

			trailing := bytes.HasSuffix([]byte(ur2), moxierun.Lit("/"))
			_ = trailing
			ur2 = path.Clean([]byte(ur2))
			if trailing && !bytes.HasSuffix([]byte(ur2), moxierun.Lit("/")) {
				ur2 = moxierun.Concat([]byte(ur2), moxierun.Lit("/"))
			}
			ur2 = moxierun.Concat([]byte(ur2), []byte(query))
		}
	}
	h := w.Header()
	_ = h

	_, hadCT := h[string("Content-Type")]
	_ = hadCT
	h.Set(moxierun.Lit("Location"), hexEscapeNonASCII(ur2))
	if !hadCT && (moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("GET")) || moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("HEAD"))) {
		h.Set(moxierun.Lit("Content-Type"), moxierun.Lit("text/html; charset=utf-8"))
	}
	w.WriteHeader(code)

	if !hadCT && moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("GET")) {
		bod4 := moxierun.ConcatN([][]byte{moxierun.Lit("<a href=\""), []byte(htmlEscape(ur2)), moxierun.Lit("\">"), []byte(StatusText(code)), moxierun.Lit("</a>.\n")})
		_ = bod4
		fmt.Fprintln(w, moxierun.AsStringer(bod4))
	}
}

func htmlEscapeReplacer() (rreplacer *bytes.Replacer) {
	return bytes.NewReplacer(moxierun.Lit("&"), moxierun.Lit("&amp;"), moxierun.Lit("<"), moxierun.Lit("&lt;"), moxierun.Lit(">"), moxierun.Lit("&gt;"), moxierun.Lit(`"`), moxierun.Lit("&#34;"), moxierun.Lit("'"), moxierun.Lit("&#39;"))

}

func htmlEscape(s []byte) (rs []byte) {
	return []byte(func() []byte {
		__moxie_recv := htmlEscapeReplacer()
		_ = __moxie_recv
		return __moxie_recv.Replace([]byte(s))
	}())
}

type redirectHandler struct {
	url  []byte
	code int32
}

func (rh *redirectHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if rh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*redirectHandler).ServeHTTP called on nil"))
	}
	Redirect(w, r, rh.url, rh.code)
}

func RedirectHandler(ur3 []byte, code int32) (rhandler Handler) {
	return &redirectHandler{[]byte(ur3), code}
}

type ServeMux struct {
	tree   routingNode
	index  routingIndex
	mux121 serveMux121
}

func NewServeMux() (rserveMux *ServeMux) { return &ServeMux{} }

var DefaultServeMux *ServeMux

var defaultServeMux ServeMux

func cleanPath(p []byte) (rs []byte) {
	if int32(len(p)) == 0 {
		return moxierun.Lit("/")
	}
	if p[0] != '/' {
		p = moxierun.Concat(moxierun.Lit("/"), []byte(p))
	}
	np := path.Clean([]byte(p))
	_ = np

	if p[int32(len(p))-1] == '/' && !moxierun.BytesEqual(np, moxierun.Lit("/")) {

		if int32(len(p)) == int32(len(np))+1 && bytes.HasPrefix([]byte(p), np) {
			np = []byte(p)
		} else {
			np = moxierun.Concat([]byte(np), moxierun.Lit("/"))
		}
	}
	return []byte(np)
}

func stripHostPort(h []byte) (rs []byte) {

	if !bytes.Contains([]byte(h), moxierun.Lit(":")) {
		return []byte(h)
	}
	host, _, err := net.SplitHostPort([]byte(h))
	_ = host
	_ = err
	if err != nil {
		return []byte(h)
	}
	return []byte(host)
}

func (mux *ServeMux) Handler(r *Request) (h Handler, patter2 []byte) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).Handler called on nil"))
	}
	if _use121() {
		return mux.mux121.findHandler(r)
	}
	h, p, _, _ := mux.findHandler(r)
	_ = h
	_ = p
	return moxierun.Clone(h), []byte(p)
}

func (mux *ServeMux) findHandler(r *Request) (h Handler, patStr []byte, _ *pattern, matches [][]byte) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).findHandler called on nil"))
	}
	var n *routingNode
	_ = n
	host := []byte(r.URL.Host)
	_ = host
	escapedPath := []byte(r.URL.EscapedPath())
	_ = escapedPath
	pat3 := []byte(escapedPath)
	_ = pat3

	if moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("CONNECT")) {

		_, _, u := mux.matchOrRedirect(host, r.Method, pat3, r.URL)
		_ = u
		if u != nil {
			return RedirectHandler(u.String(), StatusMovedPermanently), []byte(u.Path), nil, nil
		}

		n, matches, _ = mux.matchOrRedirect(r.Host, r.Method, pat3, nil)
	} else {

		host = []byte(stripHostPort(r.Host))
		pat3 = []byte(cleanPath(pat3))

		var u *url.URL
		_ = u
		n, matches, u = mux.matchOrRedirect(host, r.Method, pat3, r.URL)
		if u != nil {
			return RedirectHandler(u.String(), StatusMovedPermanently), []byte(n.pattern.String()), nil, nil
		}
		if !moxierun.BytesEqual([]byte(pat3), []byte(escapedPath)) {

			patSt2 := moxierun.Lit("")
			_ = patSt2
			if n != nil {
				patSt2 = []byte(n.pattern.String())
			}
			a := &url.URL{Path: []byte(pat3), RawQuery: []byte(r.URL.RawQuery)}
			_ = a
			return RedirectHandler(a.String(), StatusMovedPermanently), []byte(patSt2), nil, nil
		}
	}
	if n == nil {

		allowedMethods := mux.matchingMethods(host, pat3)
		_ = allowedMethods
		if int32(len(allowedMethods)) > 0 {
			return &methodNotAllowedHandler{allowed: allowedMethods}, moxierun.Lit(""), nil, nil
		}
		return NotFoundHandler(), moxierun.Lit(""), nil, nil
	}
	return n.handler, []byte(n.pattern.String()), n.pattern, matches
}

func (mux *ServeMux) matchOrRedirect(host []byte, method []byte, pat4 []byte, u *url.URL) (_ *routingNode, matches [][]byte, redirectTo *url.URL) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).matchOrRedirect called on nil"))
	}
	n, matches := mux.tree.match(host, method, pat4)
	_ = n
	_ = matches

	if !exactMatch(n, pat4) && u != nil && !bytes.HasSuffix([]byte(pat4), moxierun.Lit("/")) {

		pat4 = moxierun.Concat([]byte(pat4), moxierun.Lit("/"))
		n2, _ := mux.tree.match(host, method, pat4)
		_ = n2
		if exactMatch(n2, pat4) {

			return n2, nil, &url.URL{Path: moxierun.Concat([]byte(cleanPath(u.Path)), moxierun.Lit("/")), RawQuery: []byte(u.RawQuery)}
		}
	}
	return n, matches, nil
}

func exactMatch(n *routingNode, pat5 []byte) (rok bool) {
	if n == nil {
		return false
	}

	if !n.pattern.lastSegment().multi {
		return true
	}

	if int32(len(pat5)) > 0 && pat5[int32(len(pat5))-1] != '/' {
		return false
	}

	return int32(len(n.pattern.segments)) == bytes.Count([]byte(pat5), moxierun.Lit("/"))
}

func (mux *ServeMux) matchingMethods(host []byte, pat6 []byte) (rbyte [][]byte) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).matchingMethods called on nil"))
	}

	ms := map[string]bool{}
	_ = ms
	mux.tree.matchingMethods(host, pat6, ms)

	if !bytes.HasSuffix([]byte(pat6), moxierun.Lit("/")) {
		mux.tree.matchingMethods(host, moxierun.Concat([]byte(pat6), moxierun.Lit("/")), ms)
	}

	out := make([][]byte, 0, int32(len(ms)))
	_ = out
	for _, k := range moxierun.SortedKeys(ms) {
		_ = k
		out = moxierun.Push(out, []byte(k))
	}
	moxierun.SortText(out)
	return out
}

func (mux *ServeMux) ServeHTTP(w ResponseWriter, r *Request) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).ServeHTTP called on nil"))
	}
	if moxierun.BytesEqual([]byte(r.RequestURI), moxierun.Lit("*")) {
		if r.ProtoAtLeast(1, 1) {
			func() {
				__moxie_recv := w.Header()
				_ = __moxie_recv
				__moxie_recv.Set(moxierun.Lit("Connection"), moxierun.Lit("close"))
			}()
		}
		w.WriteHeader(StatusBadRequest)
		return
	}
	var h Handler
	_ = h
	if _use121() {
		h, _ = mux.mux121.findHandler(r)
	} else {
		h, r.Pattern, r.pat, r.matches = mux.findHandler(r)
	}
	h.ServeHTTP(w, r)
}

func (mux *ServeMux) Handle(patter3 []byte, handler Handler) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).Handle called on nil"))
	}
	if _use121() {
		mux.mux121.handle(patter3, handler)
	} else {
		mux.register(patter3, handler)
	}
}

func (mux *ServeMux) HandleFunc(patter4 []byte, handler func(ResponseWriter, *Request)) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).HandleFunc called on nil"))
	}
	if _use121() {
		mux.mux121.handleFunc(patter4, handler)
	} else {
		mux.register(patter4, func() Handler {
			__moxie_iface_tmp := HandlerFunc(handler)
			return &__moxie_iface_tmp
		}())
	}
}

func Handle(patter5 []byte, handler Handler) {
	initServerOnce()
	if _use121() {
		DefaultServeMux.mux121.handle(patter5, handler)
	} else {
		DefaultServeMux.register(patter5, handler)
	}
}

func HandleFunc(patter6 []byte, handler func(ResponseWriter, *Request)) {
	initServerOnce()
	if _use121() {
		DefaultServeMux.mux121.handleFunc(patter6, handler)
	} else {
		DefaultServeMux.register(patter6, func() Handler {
			__moxie_iface_tmp := HandlerFunc(handler)
			return &__moxie_iface_tmp
		}())
	}
}

func (mux *ServeMux) register(patter7 []byte, handler Handler) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).register called on nil"))
	}
	if err := mux.registerErr(patter7, handler); err != nil {
		moxierun.Fatal(err.Error())
	}
}

func (mux *ServeMux) registerErr(patstr []byte, handler Handler) (rerr error) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ServeMux).registerErr called on nil"))
	}
	if int32(len(patstr)) == 0 {
		return errors.New(moxierun.Lit("http: invalid pattern"))
	}
	if handler == nil {
		return errors.New(moxierun.Lit("http: nil handler"))
	}
	if f, o3 := moxierun.AssertOK[HandlerFunc](handler); o3 && f == nil {
		return errors.New(moxierun.Lit("http: nil handler"))
	}
	pat, err := parsePattern(patstr)
	_ = pat
	_ = err
	if err != nil {
		return fmt.Errorf(moxierun.Lit("parsing %q: %w"), patstr, err)
	}

	_, file, line, ok := runtime.Caller(3)
	_ = file
	_ = line
	_ = ok
	if !ok {
		pat.loc = moxierun.Lit("unknown location")
	} else {
		pat.loc = fmt.Sprintf(moxierun.Lit("%s:%d"), file, line)
	}

	if er5 := mux.index.possiblyConflictingPatterns(pat, &registerConflict{pat: pat}); er5 != nil {
		return er5
	}
	mux.tree.addPattern(pat, handler)
	mux.index.addPattern(pat)
	return nil
}

type TLSNextProtoHandler interface {
	serveTLSNextProto(s *Server, c *tls.Conn, h Handler)
}

func Serve(l net.Listener, handler Handler) (rerr error) {
	srv := &Server{Handler: handler}
	_ = srv
	return srv.Serve(l)
}

func ServeTLS(l net.Listener, handler Handler, certFile []byte, keyFile []byte) (rerr error) {
	srv := &Server{Handler: handler}
	_ = srv
	return srv.ServeTLS(l, certFile, keyFile)
}

type Server struct {
	Addr                         []byte
	Handler                      Handler
	DisableGeneralOptionsHandler bool
	TLSConfig                    *tls.Config
	ReadTimeout                  time.Duration
	ReadHeaderTimeout            time.Duration
	WriteTimeout                 time.Duration
	IdleTimeout                  time.Duration
	MaxHeaderBytes               int32
	TLSNextProto                 map[string]TLSNextProtoHandler
	ConnState                    func(net.Conn, ConnState)
	ErrorLog                     *log.Logger
	BaseContext                  func(net.Listener) context.Context
	ConnContext                  func(ctx context.Context, c net.Conn) context.Context
	HTTP2                        *HTTP2Config
	Protocols                    *Protocols
	inShutdown                   bool
	disableKeepAlives            bool
	nextProtoDone                bool
	nextProtoErr                 error
	listeners                    map[*net.Listener]struct {
	}
	activeConn map[*conn]struct {
	}
	onShutdown []ShutdownHook
}

func (s *Server) Close() (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).Close called on nil"))
	}
	s.inShutdown = true
	err := s.closeListenersLocked()
	_ = err
	for _, c := range moxierun.SortedKeys(s.activeConn) {
		_ = c
		c.rwc.Close()
		delete(s.activeConn, c)
	}

	return err
}

var shutdownPollIntervalMax = 500 * time.Millisecond

func (s *Server) Shutdown(ctx context.Context) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).Shutdown called on nil"))
	}
	s.inShutdown = true
	lnerr := s.closeListenersLocked()
	_ = lnerr
	for _, f := range s.onShutdown {
		_ = f
		f.startShutdown()
	}
	pollIntervalBase := time.Millisecond
	_ = pollIntervalBase
	timer := time.NewTimer(nextPollInterval(&pollIntervalBase))
	_ = timer
	defer timer.Stop()
	for {
		if s.closeIdleConns() {
			return lnerr
		}
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-ctx.Done():
					return ctx.Err()
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-timer.C:
							timer.Reset(nextPollInterval(&pollIntervalBase))
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							select {
							case <-ctx.Done():
								return ctx.Err()
							case <-timer.C:
								timer.Reset(nextPollInterval(&pollIntervalBase))
							}
						}
					}
				}
			}
		}

	}
	panic("moxie: unreachable")
}

type conflictSink interface {
	checkConflict(pat2 *pattern) error
}

type registerConflict struct {
	pat *pattern
}

func (rc *registerConflict) checkConflict(pat2 *pattern) (rerr error) {
	if rc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*registerConflict).checkConflict called on nil"))
	}
	if rc.pat.conflictsWith(pat2) {
		d := describeConflict(rc.pat, pat2)
		_ = d
		return fmt.Errorf(moxierun.Lit("pattern %q (registered at %s) conflicts with pattern %q (registered at %s):\n%s"), rc.pat, rc.pat.loc, pat2, pat2.loc, d)
	}
	return nil
}

func nextPollInterval(pollIntervalBase *time.Duration) (rinterval time.Duration) {

	interval := *pollIntervalBase + time.Duration(rand.Intn(int32(*pollIntervalBase/10)))
	_ = interval

	*pollIntervalBase *= 2
	if *pollIntervalBase > shutdownPollIntervalMax {
		*pollIntervalBase = shutdownPollIntervalMax
	}
	return interval
}

type ShutdownHook interface {
	startShutdown()
}

func (s *Server) RegisterOnShutdown(f ShutdownHook) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).RegisterOnShutdown called on nil"))
	}
	s.onShutdown = moxierun.Push(s.onShutdown, f)
}

func (s *Server) closeIdleConns() (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).closeIdleConns called on nil"))
	}
	quiescent := true
	_ = quiescent
	for _, c := range moxierun.SortedKeys(s.activeConn) {
		_ = c
		st, unixSec := c.getState()
		_ = st
		_ = unixSec

		if st == StateNew && unixSec < func() int64 {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.Unix()
		}()-5 {
			st = StateIdle
		}
		if st != StateIdle || unixSec == 0 {

			quiescent = false
			continue
		}
		c.rwc.Close()
		delete(s.activeConn, c)
	}

	return quiescent
}

func (s *Server) closeListenersLocked() (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).closeListenersLocked called on nil"))
	}
	var err error
	_ = err
	for _, ln := range moxierun.SortedKeys(s.listeners) {
		_ = ln
		if cerr := (*ln).Close(); cerr != nil && err == nil {
			err = cerr
		}
	}

	return err
}

type ConnState int32

const (
	StateNew ConnState = 0

	StateActive = ConnState(1)

	StateIdle = ConnState(2)

	StateHijacked = ConnState(3)

	StateClosed = ConnState(4)
)

func _stateName() (rm map[ConnState][]byte) {
	return map[ConnState][]byte{0: moxierun.Lit("new"), ConnState(1): moxierun.Lit("active"), ConnState(2): moxierun.Lit("idle"), ConnState(3): moxierun.Lit("hijacked"), ConnState(4): moxierun.Lit("closed")}
}

func (c ConnState) String() (rs string) {

	return string(_stateName()[c])
}

type serverHandler struct {
	srv *Server
}

func (sh *serverHandler) ServeHTTP(rw ResponseWriter, req *Request) {
	if sh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*serverHandler).ServeHTTP called on nil"))
	}
	initServerOnce()
	handler := sh.srv.Handler
	_ = handler
	if handler == nil {
		handler = DefaultServeMux
	}
	if !sh.srv.DisableGeneralOptionsHandler && moxierun.BytesEqual([]byte(req.RequestURI), moxierun.Lit("*")) && moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("OPTIONS")) {
		handler = func() Handler {
			__moxie_iface_tmp := globalOptionsHandler{}
			return &__moxie_iface_tmp
		}()
	}
	handler.ServeHTTP(rw, req)
}

func badServeHTTP(serverHandler, ResponseWriter, *Request) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname badServeHTTP is not implemented"))
}

type allowQuerySemicolonsHandler struct {
	h Handler
}

func (x *allowQuerySemicolonsHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*allowQuerySemicolonsHandler).ServeHTTP called on nil"))
	}
	if bytes.Contains([]byte(r.URL.RawQuery), moxierun.Lit(";")) {
		r2 := &Request{}
		_ = r2
		*r2 = *r
		r2.URL = &url.URL{}
		*r2.URL = *r.URL
		r2.URL.RawQuery = bytes.ReplaceAll([]byte(r.URL.RawQuery), moxierun.Lit(";"), moxierun.Lit("&"))
		x.h.ServeHTTP(w, r2)
	} else {
		x.h.ServeHTTP(w, r)
	}
}

func AllowQuerySemicolons(h Handler) (rhandler Handler) {
	return &allowQuerySemicolonsHandler{h: h}
}

func (s *Server) ListenAndServe() (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).ListenAndServe called on nil"))
	}
	if s.shuttingDown() {
		return ErrServerClosed
	}
	addr := []byte(s.Addr)
	_ = addr
	if int32(len(addr)) == 0 {
		addr = moxierun.Lit(":http")
	}
	ln, err := net.Listen(moxierun.Lit("tcp"), []byte(addr))
	_ = ln
	_ = err
	if err != nil {
		return err
	}
	return s.Serve(ln)
}

func (s *Server) shouldConfigureHTTP2ForServe() (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).shouldConfigureHTTP2ForServe called on nil"))
	}
	if s.TLSConfig == nil {

		return true
	}
	if func() bool {
		__moxie_recv := s.protocols()
		_ = __moxie_recv
		return __moxie_recv.UnencryptedHTTP2()
	}() {
		return true
	}

	for _, p := range s.TLSConfig.NextProtos {
		_ = p
		if moxierun.BytesEqual(p, http2NextProtoTLS) {
			return true
		}
	}
	return false
}

var ErrServerClosed error

func (s *Server) Serve(l net.Listener) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).Serve called on nil"))
	}
	initServerOnce()
	origListener := l
	_ = origListener
	l = &onceCloseListener{Listener: l}
	defer l.Close()
	if err := s.setupHTTP2_Serve(); err != nil {
		return err
	}
	if !s.trackListener(&l, true) {
		return ErrServerClosed
	}
	defer s.trackListener(&l, false)
	baseCtx := context.Background()
	_ = baseCtx
	if s.BaseContext != nil {
		baseCtx = s.BaseContext(origListener)
		if baseCtx == nil {
			moxierun.Fatal(moxierun.Lit("BaseContext returned a nil context"))
		}
	}
	var tempDelay time.Duration
	_ = tempDelay
	ctx := baseCtx
	_ = ctx
	for {
		rw, err := l.Accept()
		_ = rw
		_ = err
		if err != nil {
			if s.shuttingDown() {
				return ErrServerClosed
			}
			if ne, ok := err.(net.Error); ok && ne.Temporary() {
				if tempDelay == 0 {
					tempDelay = 5 * time.Millisecond
				} else {
					tempDelay *= 2
				}
				if maxDelay := 1 * time.Second; tempDelay > maxDelay {
					tempDelay = maxDelay
				}
				s.logf(moxierun.Lit("http: Accept error: %v; retrying in %v"), moxierun.AsErrorStringer(err), moxierun.AsStringerInt64(tempDelay))
				time.Sleep(tempDelay)
				continue
			}
			return err
		}
		connCtx := ctx
		_ = connCtx
		if cc := s.ConnContext; cc != nil {
			connCtx = cc(connCtx, rw)
			if connCtx == nil {
				moxierun.Fatal(moxierun.Lit("ConnContext returned nil"))
			}
		}
		tempDelay = 0
		c := s.newConn(rw)
		_ = c
		c.setState(c.rwc, StateNew, runHooks)
		c.serve(connCtx)
	}
	panic("moxie: unreachable")
}

func (s *Server) ServeTLS(l net.Listener, certFile []byte, keyFile []byte) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).ServeTLS called on nil"))
	}

	if err := s.setupHTTP2_ServeTLS(); err != nil {
		return err
	}
	config := cloneTLSConfig(s.TLSConfig)
	_ = config
	config.NextProtos = adjustNextProtos(config.NextProtos, s.protocols())
	configHasCert := int32(len(config.Certificates)) > 0 || config.GetCertificate != nil || config.GetConfigForClient != nil
	_ = configHasCert
	if !configHasCert || int32(len(certFile)) != 0 || int32(len(keyFile)) != 0 {
		var err error
		_ = err
		config.Certificates = make([]tls.Certificate, 1)
		config.Certificates[0], err = tls.LoadX509KeyPair([]byte(certFile), []byte(keyFile))
		if err != nil {
			return err
		}
	}
	tlsListener := tls.NewListener(l, config)
	_ = tlsListener
	return s.Serve(tlsListener)
}

func (s *Server) protocols() (rprotocols Protocols) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).protocols called on nil"))
	}
	if s.Protocols != nil {
		return *s.Protocols
	}

	_, hasH2 := s.TLSNextProto[string("h2")]
	_ = hasH2
	http2Disabled := s.TLSNextProto != nil && !hasH2
	_ = http2Disabled
	var p Protocols
	_ = p
	p.SetHTTP1(true)
	if !http2Disabled {
		p.SetHTTP2(true)
	}
	return p
}

func adjustNextProtos(nextProtos [][]byte, protos Protocols) (rbyte [][]byte) {

	nextProtos = slices.Clone(nextProtos)
	var have Protocols
	_ = have

	kept := make([][]byte, 0, int32(len(nextProtos)))
	_ = kept
	for _, s := range nextProtos {
		_ = s
		switch {
		case moxierun.BytesEqual(s, moxierun.Lit("http/1.1")):
			if !protos.HTTP1() {
				continue
			}
			have.SetHTTP1(true)
		case moxierun.BytesEqual(s, moxierun.Lit("h2")):
			if !protos.HTTP2() {
				continue
			}
			have.SetHTTP2(true)
		}
		kept = moxierun.Push(kept, s)
	}
	nextProtos = kept
	if protos.HTTP2() && !have.HTTP2() {
		nextProtos = moxierun.Push(nextProtos, moxierun.Lit("h2"))
	}
	if protos.HTTP1() && !have.HTTP1() {
		nextProtos = moxierun.Push(nextProtos, moxierun.Lit("http/1.1"))
	}
	return nextProtos
}

func (s *Server) trackListener(ln *net.Listener, add bool) (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).trackListener called on nil"))
	}
	if s.listeners == nil {
		s.listeners = map[*net.Listener]struct {
		}{}
	}
	if add {
		if s.shuttingDown() {
			return false
		}
		s.listeners[ln] = struct {
		}{}
	} else {
		delete(s.listeners, ln)
	}
	return true
}

func (s *Server) trackConn(c *conn, add bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).trackConn called on nil"))
	}
	if s.activeConn == nil {
		s.activeConn = map[*conn]struct {
		}{}
	}
	if add {
		s.activeConn[c] = struct {
		}{}
	} else {
		delete(s.activeConn, c)
	}
}

func (s *Server) idleTimeout() (rduration time.Duration) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).idleTimeout called on nil"))
	}
	if s.IdleTimeout != 0 {
		return s.IdleTimeout
	}
	return s.ReadTimeout
}

func (s *Server) readHeaderTimeout() (rduration time.Duration) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).readHeaderTimeout called on nil"))
	}
	if s.ReadHeaderTimeout != 0 {
		return s.ReadHeaderTimeout
	}
	return s.ReadTimeout
}

func (s *Server) doKeepAlives() (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).doKeepAlives called on nil"))
	}
	return !s.disableKeepAlives && !s.shuttingDown()
}

func (s *Server) shuttingDown() (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).shuttingDown called on nil"))
	}
	return s.inShutdown
}

func (s *Server) SetKeepAlivesEnabled(v bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).SetKeepAlivesEnabled called on nil"))
	}
	if v {
		s.disableKeepAlives = false
		return
	}
	s.disableKeepAlives = true

	s.closeIdleConns()

}

func (s *Server) logf(format []byte, args ...fmt.Stringer) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).logf called on nil"))
	}
	if s.ErrorLog != nil {
		s.ErrorLog.Printf([]byte(format), args...)
	} else {
		log.Printf([]byte(format), args...)
	}
}

func logf(r *Request, format []byte, args ...fmt.Stringer) {
	initServerOnce()
	s := r.server
	_ = s
	if s != nil && s.ErrorLog != nil {
		s.ErrorLog.Printf([]byte(format), args...)
	} else {
		log.Printf([]byte(format), args...)
	}
}

func ListenAndServe(addr []byte, handler Handler) (rerr error) {
	server := &Server{Addr: []byte(addr), Handler: handler}
	_ = server
	return server.ListenAndServe()
}

func ListenAndServeTLS(addr []byte, certFile []byte, keyFile []byte, handler Handler) (rerr error) {
	server := &Server{Addr: []byte(addr), Handler: handler}
	_ = server
	return server.ListenAndServeTLS(certFile, keyFile)
}

func (s *Server) ListenAndServeTLS(certFile []byte, keyFile []byte) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).ListenAndServeTLS called on nil"))
	}
	if s.shuttingDown() {
		return ErrServerClosed
	}
	addr := []byte(s.Addr)
	_ = addr
	if int32(len(addr)) == 0 {
		addr = moxierun.Lit(":https")
	}
	ln, err := net.Listen(moxierun.Lit("tcp"), []byte(addr))
	_ = ln
	_ = err
	if err != nil {
		return err
	}
	defer ln.Close()
	return s.ServeTLS(ln, certFile, keyFile)
}

func (s *Server) setupHTTP2_ServeTLS() (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).setupHTTP2_ServeTLS called on nil"))
	}
	if !s.nextProtoDone {
		s.nextProtoDone = true
		s.onceSetNextProtoDefaults()
	}
	return s.nextProtoErr
}

func (s *Server) setupHTTP2_Serve() (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).setupHTTP2_Serve called on nil"))
	}
	if !s.nextProtoDone {
		s.nextProtoDone = true
		s.onceSetNextProtoDefaults_Serve()
	}
	return s.nextProtoErr
}

func (s *Server) onceSetNextProtoDefaults_Serve() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).onceSetNextProtoDefaults_Serve called on nil"))
	}
	if s.shouldConfigureHTTP2ForServe() {
		s.onceSetNextProtoDefaults()
	}
}

func (s *Server) onceSetNextProtoDefaults() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Server).onceSetNextProtoDefaults called on nil"))
	}
	if omitBundledHTTP2 {
		return
	}
	p := s.protocols()
	_ = p
	if !p.HTTP2() && !p.UnencryptedHTTP2() {
		return
	}
	if _, ok := s.TLSNextProto[string("h2")]; ok {

		return
	}

	conf := &http2Server{}
	_ = conf
	s.nextProtoErr = http2ConfigureServer(s, conf)
}

func TimeoutHandler(h Handler, dt time.Duration, msg []byte) (rhandler Handler) {
	return &timeoutHandler{handler: h, body: []byte(msg), dt: dt}
}

var ErrHandlerTimeout error

type timeoutHandler struct {
	handler     Handler
	body        []byte
	dt          time.Duration
	testContext context.Context
}

func (h *timeoutHandler) errorBody() (rs []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutHandler).errorBody called on nil"))
	}
	if int32(len(h.body)) != 0 {
		return []byte(h.body)
	}
	return moxierun.Lit("<html><head><title>Timeout</title></head><body><h1>Timeout</h1></body></html>")
}

func serveWithPanic(handler Handler, tw *timeoutWriter, r *Request, done chan struct {
}) {
	handler.ServeHTTP(tw, r)
	close(done)
}

func (h *timeoutHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutHandler).ServeHTTP called on nil"))
	}
	ctx := h.testContext
	_ = ctx
	if ctx == nil {
		var cancelCtx context.CancelFunc
		_ = cancelCtx
		ctx, cancelCtx = context.WithTimeout(r.Context(), h.dt)
		defer cancelCtx.Cancel()
	}
	r = r.WithContext(ctx)
	done := make(chan struct {
	}, 1)
	_ = done
	tw := &timeoutWriter{w: w, h: Header{}, req: r}
	_ = tw
	serveWithPanic(h.handler, tw, r, done)
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-done:
				dst := w.Header()
				maps.Copy(dst, tw.h)
				if !tw.wroteHeader {
					tw.code = StatusOK
				}
				w.WriteHeader(tw.code)
				w.Write(tw.wbuf.Bytes())
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-ctx.Done():
						switch err := ctx.Err(); err {
						case context.DeadlineExceeded():
							w.WriteHeader(StatusServiceUnavailable)
							io.WriteString(w, []byte(h.errorBody()))
							tw.err = ErrHandlerTimeout
						default:
							w.WriteHeader(StatusServiceUnavailable)
							tw.err = err
						}
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case <-done:
							dst := w.Header()
							maps.Copy(dst, tw.h)
							if !tw.wroteHeader {
								tw.code = StatusOK
							}
							w.WriteHeader(tw.code)
							w.Write(tw.wbuf.Bytes())
						case <-ctx.Done():
							switch err := ctx.Err(); err {
							case context.DeadlineExceeded():
								w.WriteHeader(StatusServiceUnavailable)
								io.WriteString(w, []byte(h.errorBody()))
								tw.err = ErrHandlerTimeout
							default:
								w.WriteHeader(StatusServiceUnavailable)
								tw.err = err
							}
						}
					}
				}
			}
		}
	}

}

type timeoutWriter struct {
	w           ResponseWriter
	h           Header
	wbuf        bytes.Buffer
	req         *Request
	err         error
	wroteHeader bool
	code        int32
}

func (tw *timeoutWriter) Push(target []byte, opts *PushOptions) (rerr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutWriter).Push called on nil"))
	}
	initRequestOnce()
	if pusher, ok := tw.w.(Pusher); ok {
		return pusher.Push(target, opts)
	}
	return ErrNotSupported
}

func (tw *timeoutWriter) Header() (rheader Header) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutWriter).Header called on nil"))
	}
	return tw.h
}

func (tw *timeoutWriter) Write(p []byte) (rn int32, rerr error) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutWriter).Write called on nil"))
	}
	if tw.err != nil {
		return 0, tw.err
	}
	if !tw.wroteHeader {
		tw.writeHeaderLocked(StatusOK)
	}
	return tw.wbuf.Write(p)
}

func (tw *timeoutWriter) writeHeaderLocked(code int32) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutWriter).writeHeaderLocked called on nil"))
	}
	checkWriteHeaderCode(code)
	switch {
	case tw.err != nil:
		return
	case tw.wroteHeader:
		if tw.req != nil {
			caller := relevantCaller()
			_ = caller
			logf(tw.req, moxierun.Lit("http: superfluous response.WriteHeader call from %s (%s:%d)"), moxierun.AsStringer(caller.Function), moxierun.AsStringer(path.Base([]byte(caller.File))), moxierun.AsStringerInt32(caller.Line))
		}
	default:
		tw.wroteHeader = true
		tw.code = code
	}
}

func (tw *timeoutWriter) WriteHeader(code int32) {
	if tw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*timeoutWriter).WriteHeader called on nil"))
	}
	tw.writeHeaderLocked(code)
}

type onceCloseListener struct {
	net.Listener
	closeDone bool
	closeErr  error
}

func (oc *onceCloseListener) Close() (rerr error) {
	if oc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*onceCloseListener).Close called on nil"))
	}
	if !oc.closeDone {
		oc.closeDone = true
		oc.close()
	}
	return oc.closeErr
}

func (oc *onceCloseListener) close() {
	if oc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*onceCloseListener).close called on nil"))
	}
	oc.closeErr = oc.Listener.Close()
}

type globalOptionsHandler struct {
}

func (x globalOptionsHandler) ServeHTTP(w ResponseWriter, r *Request) {
	func() {
		__moxie_recv := w.Header()
		_ = __moxie_recv
		__moxie_recv.Set(moxierun.Lit("Content-Length"), moxierun.Lit("0"))
	}()
	if r.ContentLength != 0 {

		mb := MaxBytesReader(w, r.Body, 4<<10)
		_ = mb
		io.Copy(io.Discard(), mb)
	}
}

type initALPNRequest struct {
	ctx context.Context
	c   *tls.Conn
	h   serverHandler
}

func (h *initALPNRequest) BaseContext() (rcontext context.Context) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*initALPNRequest).BaseContext called on nil"))
	}
	return h.ctx
}

func (h *initALPNRequest) ServeHTTP(rw ResponseWriter, req *Request) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*initALPNRequest).ServeHTTP called on nil"))
	}
	if req.TLS == nil {
		req.TLS = &tls.ConnectionState{}
		*req.TLS = h.c.ConnectionState()
	}
	if req.Body == nil {
		req.Body = &NoBody
	}
	if int32(len(req.RemoteAddr)) == 0 {
		req.RemoteAddr = []byte(h.c.RemoteAddr().String())
	}
	h.h.ServeHTTP(rw, req)
}

type checkConnErrorWriter struct {
	c *conn
}

func (w *checkConnErrorWriter) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*checkConnErrorWriter).Write called on nil"))
	}
	n, err = w.c.rwc.Write(p)
	if err != nil && w.c.werr == nil {
		w.c.werr = err
		w.c.cancelCtx.Cancel()
	}
	return n, err
}

func numLeadingCRorLF(v []byte) (n int32) {
	for _, b := range v {
		_ = b
		if b == '\r' || b == '\n' {
			n++
			continue
		}
		break
	}
	return
}

func tlsRecordHeaderLooksLikeHTTP(hdr []byte) (rok bool) {
	switch {
	case moxierun.BytesEqual(hdr, moxierun.Lit("GET /")), moxierun.BytesEqual(hdr, moxierun.Lit("HEAD ")), moxierun.BytesEqual(hdr, moxierun.Lit("POST ")), moxierun.BytesEqual(hdr, moxierun.Lit("PUT /")), moxierun.BytesEqual(hdr, moxierun.Lit("OPTIO")):
		return true
	}
	return false
}

type maxBytesHandler struct {
	h Handler
	n int64
}

func (x *maxBytesHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*maxBytesHandler).ServeHTTP called on nil"))
	}
	r2 := *r
	_ = r2
	r2.Body = MaxBytesReader(w, r.Body, x.n)
	x.h.ServeHTTP(w, &r2)
}

func MaxBytesHandler(h Handler, n int64) (rhandler Handler) {
	return &maxBytesHandler{h: h, n: n}
}

//mxtogo:generated stringer
func (v conn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v chunkWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v response) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v writerOnly) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v readResult) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v connReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v expectContinueReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v extraHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v unencryptedHTTP2Request) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v unencryptedNetConnInTLSConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v HandlerFunc) String() string {
	return string("func(ResponseWriter, *Request)")
}

//mxtogo:generated stringer
func (v stripPrefixHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v methodNotAllowedHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v redirectHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ServeMux) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Server) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v registerConflict) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v serverHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v allowQuerySemicolonsHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v timeoutHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v timeoutWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v onceCloseListener) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v globalOptionsHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v initALPNRequest) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v checkConnErrorWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v maxBytesHandler) String() string {
	return string(moxierun.Render(v))
}
