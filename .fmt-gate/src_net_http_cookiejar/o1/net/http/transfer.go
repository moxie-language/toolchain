package http

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/maps"
	"moxieout/moxierun"
	"moxieout/net/http/httptrace"
	"moxieout/net/http/internal"
	"moxieout/net/http/internal/ascii"
	"moxieout/net/textproto"

	"moxieout/strconv"
	"moxieout/time"

	"moxieout/x/net/http/httpguts"
)

var ErrLineTooLong error

type httpMsg interface {
	httpMsg()
}

func (*Request) httpMsg() {
}

func (*Response) httpMsg() {
}

type errorReader struct {
	err error
}

func (r *errorReader) Read(p []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*errorReader).Read called on nil"))
	}
	return 0, r.err
}

type byteReader struct {
	b    byte
	done bool
}

func (br *byteReader) Read(p []byte) (n int32, err error) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*byteReader).Read called on nil"))
	}
	if br.done {
		return 0, io.EOF
	}
	if int32(len(p)) == 0 {
		return 0, nil
	}
	br.done = true
	p[0] = br.b
	return 1, io.EOF
}

type transferWriter struct {
	Method           []byte
	Body             io.Reader
	BodyCloser       io.Closer
	ResponseToHEAD   bool
	ContentLength    int64
	Close            bool
	TransferEncoding [][]byte
	Header           Header
	Trailer          Header
	IsResponse       bool
	bodyReadError    error
	FlushHeaders     bool
	ByteReadCh       chan readResult
}

func newTransferWriter(r httpMsg) (t *transferWriter, err error) {
	t = &transferWriter{}

	atLeastHTTP11 := false
	_ = atLeastHTTP11
	switch rr := r.(type) {
	case *Request:
		if rr.ContentLength != 0 && rr.Body == nil {
			return nil, fmt.Errorf(moxierun.Lit("http: Request.ContentLength=%d with nil Body"), rr.ContentLength)
		}
		t.Method = []byte(valueOrDefault(rr.Method, moxierun.Lit("GET")))
		t.Close = rr.Close
		t.TransferEncoding = rr.TransferEncoding
		t.Header = rr.Header
		t.Trailer = rr.Trailer
		t.Body = rr.Body
		t.BodyCloser = rr.Body
		t.ContentLength = rr.outgoingLength()
		if t.ContentLength < 0 && int32(len(t.TransferEncoding)) == 0 && t.shouldSendChunkedRequestBody() {
			t.TransferEncoding = [][]byte{moxierun.Lit("chunked")}
		}

		if t.ContentLength != 0 && !isKnownInMemoryReader(t.Body) {
			t.FlushHeaders = true
		}
		atLeastHTTP11 = true
	case *Response:
		t.IsResponse = true
		if rr.Request != nil {
			t.Method = []byte(rr.Request.Method)
		}
		t.Body = rr.Body
		t.BodyCloser = rr.Body
		t.ContentLength = rr.ContentLength
		t.Close = rr.Close
		t.TransferEncoding = rr.TransferEncoding
		t.Header = rr.Header
		t.Trailer = rr.Trailer
		atLeastHTTP11 = rr.ProtoAtLeast(1, 1)
		t.ResponseToHEAD = noResponseBodyExpected(t.Method)
	}

	if t.ResponseToHEAD {
		t.Body = nil
		if chunked(t.TransferEncoding) {
			t.ContentLength = -1
		}
	} else {
		if !atLeastHTTP11 || t.Body == nil {
			t.TransferEncoding = nil
		}
		if chunked(t.TransferEncoding) {
			t.ContentLength = -1
		} else if t.Body == nil {

			t.ContentLength = 0
		}
	}

	if !chunked(t.TransferEncoding) {
		t.Trailer = nil
	}
	return t, nil
}

func (t *transferWriter) shouldSendChunkedRequestBody() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferWriter).shouldSendChunkedRequestBody called on nil"))
	}

	if t.ContentLength >= 0 || t.Body == nil {

		return false
	}
	if moxierun.BytesEqual([]byte(t.Method), moxierun.Lit("CONNECT")) {
		return false
	}
	if requestMethodUsuallyLacksBody(t.Method) {

		t.probeRequestBody()
		return t.Body != nil
	}

	return true
}

func (t *transferWriter) probeRequestBody() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferWriter).probeRequestBody called on nil"))
	}
	t.ByteReadCh = make(chan readResult, 1)
	probeRequestBodyRead(t, t.Body)
	timer := time.NewTimer(200 * time.Millisecond)
	_ = timer
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case rres := <-t.ByteReadCh:
				timer.Stop()
				if rres.n == 0 && rres.err == io.EOF {

					t.Body = nil
					t.ContentLength = 0
				} else if rres.n == 1 {
					if rres.err != nil {
						t.Body = io.MultiReader(&byteReader{b: rres.b}, func() io.Reader {
							__moxie_iface_tmp := errorReader{rres.err}
							return &__moxie_iface_tmp
						}())
					} else {
						t.Body = io.MultiReader(&byteReader{b: rres.b}, t.Body)
					}
				} else if rres.err != nil {
					t.Body = func() io.Reader {
						__moxie_iface_tmp := errorReader{rres.err}
						return &__moxie_iface_tmp
					}()
				}
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-timer.C:

						t.Body = io.MultiReader(func() io.Reader {
							__moxie_iface_tmp := finishAsyncByteRead{t}
							return &__moxie_iface_tmp
						}(), t.Body)

						t.FlushHeaders = true
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case rres := <-t.ByteReadCh:
							timer.Stop()
							if rres.n == 0 && rres.err == io.EOF {

								t.Body = nil
								t.ContentLength = 0
							} else if rres.n == 1 {
								if rres.err != nil {
									t.Body = io.MultiReader(&byteReader{b: rres.b}, func() io.Reader {
										__moxie_iface_tmp := errorReader{rres.err}
										return &__moxie_iface_tmp
									}())
								} else {
									t.Body = io.MultiReader(&byteReader{b: rres.b}, t.Body)
								}
							} else if rres.err != nil {
								t.Body = func() io.Reader {
									__moxie_iface_tmp := errorReader{rres.err}
									return &__moxie_iface_tmp
								}()
							}
						case <-timer.C:

							t.Body = io.MultiReader(func() io.Reader {
								__moxie_iface_tmp := finishAsyncByteRead{t}
								return &__moxie_iface_tmp
							}(), t.Body)

							t.FlushHeaders = true
						}
					}
				}
			}
		}
	}

}

func probeRequestBodyRead(t *transferWriter, rdr io.Reader) {
	buf := make([]byte, 1)
	_ = buf
	var rres readResult
	_ = rres
	rres.n, rres.err = rdr.Read(buf)
	if rres.n == 1 {
		rres.b = buf[0]
	}
	t.ByteReadCh <- rres
	close(t.ByteReadCh)
}

func noResponseBodyExpected(requestMethod []byte) (rok bool) {
	return moxierun.BytesEqual([]byte(requestMethod), moxierun.Lit("HEAD"))
}

func (t *transferWriter) shouldSendContentLength() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferWriter).shouldSendContentLength called on nil"))
	}
	if chunked(t.TransferEncoding) {
		return false
	}
	if t.ContentLength > 0 {
		return true
	}
	if t.ContentLength < 0 {
		return false
	}

	if moxierun.BytesEqual([]byte(t.Method), moxierun.Lit("POST")) || moxierun.BytesEqual([]byte(t.Method), moxierun.Lit("PUT")) || moxierun.BytesEqual([]byte(t.Method), moxierun.Lit("PATCH")) {
		return true
	}
	if t.ContentLength == 0 && isIdentity(t.TransferEncoding) {
		if moxierun.BytesEqual([]byte(t.Method), moxierun.Lit("GET")) || moxierun.BytesEqual([]byte(t.Method), moxierun.Lit("HEAD")) {
			return false
		}
		return true
	}
	return false
}

func (t *transferWriter) writeHeader(w io.Writer, trace *httptrace.ClientTrace) (rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferWriter).writeHeader called on nil"))
	}
	if t.Close && !hasToken(headerGet(t.Header, moxierun.Lit("Connection")), moxierun.Lit("close")) {
		if _, err := io.WriteString(w, moxierun.Lit("Connection: close\r\n")); err != nil {
			return err
		}
		if trace != nil {
			httptrace.WroteHeaderField(trace, moxierun.Lit("Connection"), [][]byte{moxierun.Lit("close")})
		}
	}

	if t.shouldSendContentLength() {
		if _, err := io.WriteString(w, moxierun.Lit("Content-Length: ")); err != nil {
			return err
		}
		if _, err := io.WriteString(w, moxierun.Concat([]byte(strconv.FormatInt(t.ContentLength, 10)), moxierun.Lit("\r\n"))); err != nil {
			return err
		}
		if trace != nil {
			httptrace.WroteHeaderField(trace, moxierun.Lit("Content-Length"), [][]byte{strconv.FormatInt(t.ContentLength, 10)})
		}
	} else if chunked(t.TransferEncoding) {
		if _, err := io.WriteString(w, moxierun.Lit("Transfer-Encoding: chunked\r\n")); err != nil {
			return err
		}
		if trace != nil {
			httptrace.WroteHeaderField(trace, moxierun.Lit("Transfer-Encoding"), [][]byte{moxierun.Lit("chunked")})
		}
	}

	if t.Trailer != nil {
		keys := make([][]byte, 0, int32(len(t.Trailer)))
		_ = keys
		for _, k := range moxierun.SortedKeys(t.Trailer) {
			_ = k
			k = string(CanonicalHeaderKey(k))
			switch {
			case moxierun.BytesEqual([]byte(k), moxierun.Lit("Transfer-Encoding")), moxierun.BytesEqual([]byte(k), moxierun.Lit("Trailer")), moxierun.BytesEqual([]byte(k), moxierun.Lit("Content-Length")):
				return badStringError(moxierun.Lit("invalid Trailer key"), k)
			}
			keys = moxierun.Push(keys, []byte(k))
		}

		if int32(len(keys)) > 0 {

			for si := int32(1); si < int32(len(keys)); si++ {
				for sj := int32(si); sj > 0 && moxierun.BytesLess(keys[sj], keys[sj-1]); sj-- {
					keys[sj], keys[sj-1] = keys[sj-1], keys[sj]
				}
			}

			if _, err := io.WriteString(w, moxierun.ConcatN([][]byte{moxierun.Lit("Trailer: "), []byte(bytes.Join(keys, moxierun.Lit(","))), moxierun.Lit("\r\n")})); err != nil {
				return err
			}
			if trace != nil {
				httptrace.WroteHeaderField(trace, moxierun.Lit("Trailer"), keys)
			}
		}
	}
	return nil
}

func closeBodyIfNeeded(t *transferWriter, closed *bool, err *error) {
	if *closed || t.BodyCloser == nil {
		return
	}
	if closeErr := t.BodyCloser.Close(); closeErr != nil && *err == nil {
		*err = closeErr
	}
}

func (t *transferWriter) writeBody(w io.Writer) (err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferWriter).writeBody called on nil"))
	}
	var ncopy int64
	_ = ncopy
	closed := false
	_ = closed
	defer closeBodyIfNeeded(t, &closed, &err)

	if !t.ResponseToHEAD && t.Body != nil {
		var bod2 = t.unwrapBody()
		_ = bod2
		if chunked(t.TransferEncoding) {
			if bw, ok := w.(*bufio.Writer); ok && !t.IsResponse {
				w = &internal.FlushAfterChunkWriter{Writer: bw}
			}
			cw := internal.NewChunkedWriter(w)
			_ = cw
			_, err = t.doBodyCopy(cw, bod2)
			if err == nil {
				err = cw.Close()
			}
		} else if t.ContentLength == -1 {
			dst := w
			_ = dst
			if moxierun.BytesEqual([]byte(t.Method), moxierun.Lit("CONNECT")) {
				dst = func() io.Writer {
					__moxie_iface_tmp := bufioFlushWriter{dst}
					return &__moxie_iface_tmp
				}()
			}
			ncopy, err = t.doBodyCopy(dst, bod2)
		} else {
			ncopy, err = t.doBodyCopy(w, io.LimitReader(bod2, t.ContentLength))
			if err != nil {
				return err
			}
			var nextra int64
			_ = nextra
			nextra, err = t.doBodyCopy(io.Discard(), bod2)
			ncopy += nextra
		}
		if err != nil {
			return err
		}
	}
	if t.BodyCloser != nil {
		closed = true
		if er2 := t.BodyCloser.Close(); er2 != nil {
			return er2
		}
	}
	if !t.ResponseToHEAD && t.ContentLength != -1 && t.ContentLength != ncopy {
		return fmt.Errorf(moxierun.Lit("http: ContentLength=%d with Body length %d"), t.ContentLength, ncopy)
	}
	if !t.ResponseToHEAD && chunked(t.TransferEncoding) {

		if t.Trailer != nil {
			if er3 := t.Trailer.Write(w); er3 != nil {
				return er3
			}
		}

		_, err = io.WriteString(w, moxierun.Lit("\r\n"))
	}
	return err
}

func (t *transferWriter) doBodyCopy(dst io.Writer, src io.Reader) (n int64, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferWriter).doBodyCopy called on nil"))
	}
	buf := getCopyBuf()
	_ = buf
	defer putCopyBuf(buf)
	n, err = io.CopyBuffer(dst, src, buf)
	if err != nil && err != io.EOF {
		t.bodyReadError = err
	}
	return n, err
}

func (t *transferWriter) unwrapBody() (rreader io.Reader) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferWriter).unwrapBody called on nil"))
	}
	if r, ok := unwrapNopCloser(t.Body); ok {
		return r
	}
	if r, ok := t.Body.(*readTrackingBody); ok {
		r.didRead = true
		return r.ReadCloser
	}
	return t.Body
}

type transferReader struct {
	Header        Header
	StatusCode    int32
	RequestMethod []byte
	ProtoMajor    int32
	ProtoMinor    int32
	Body          io.ReadCloser
	ContentLength int64
	Chunked       bool
	Close         bool
	Trailer       Header
}

func (t *transferReader) protoAtLeast(m int32, n int32) (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferReader).protoAtLeast called on nil"))
	}
	return t.ProtoMajor > m || (t.ProtoMajor == m && t.ProtoMinor >= n)
}

func bodyAllowedForStatus(status int32) (rok bool) {
	switch {
	case status >= 100 && status <= 199:
		return false
	case status == 204:
		return false
	case status == 304:
		return false
	}
	return true
}

func _suppressedHeaders304() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("Content-Type"), moxierun.Lit("Content-Length"), moxierun.Lit("Transfer-Encoding")}
}

func _suppressedHeadersNoBody() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("Content-Length"), moxierun.Lit("Transfer-Encoding")}
}

func _excludedHeadersNoBody() (rm map[string]bool) {
	return map[string]bool{"Content-Length": true, "Transfer-Encoding": true}
}

func suppressedHeaders(status int32) (rbyte [][]byte) {
	switch {
	case status == 304:

		return _suppressedHeaders304()
	case !bodyAllowedForStatus(status):
		return _suppressedHeadersNoBody()
	}
	return nil
}

func readTransfer(msg httpMsg, r *bufio.Reader) (err error) {
	t := &transferReader{RequestMethod: moxierun.Lit("GET")}
	_ = t

	isResponse := false
	_ = isResponse
	switch rr := msg.(type) {
	case *Response:
		t.Header = rr.Header
		t.StatusCode = rr.StatusCode
		t.ProtoMajor = rr.ProtoMajor
		t.ProtoMinor = rr.ProtoMinor
		t.Close = shouldClose(t.ProtoMajor, t.ProtoMinor, t.Header, true)
		isResponse = true
		if rr.Request != nil {
			t.RequestMethod = []byte(rr.Request.Method)
		}
	case *Request:
		t.Header = rr.Header
		t.RequestMethod = []byte(rr.Method)
		t.ProtoMajor = rr.ProtoMajor
		t.ProtoMinor = rr.ProtoMinor

		t.StatusCode = 200
		t.Close = rr.Close
	default:
		moxierun.Fatal(moxierun.Lit("unexpected type"))
	}

	if t.ProtoMajor == 0 && t.ProtoMinor == 0 {
		t.ProtoMajor, t.ProtoMinor = 1, 1
	}

	if er4 := t.parseTransferEncoding(); er4 != nil {
		return er4
	}
	realLength, err := fixLength(isResponse, t.StatusCode, t.RequestMethod, t.Header, t.Chunked)
	_ = realLength
	_ = err
	if err != nil {
		return err
	}
	if isResponse && moxierun.BytesEqual([]byte(t.RequestMethod), moxierun.Lit("HEAD")) {
		if n, er5 := parseContentLength(t.Header[string("Content-Length")]); er5 != nil {
			return er5
		} else {
			t.ContentLength = n
		}
	} else {
		t.ContentLength = realLength
	}

	t.Trailer, err = fixTrailer(t.Header, t.Chunked)
	if err != nil {
		return err
	}

	switch msg.(type) {
	case *Response:
		if realLength == -1 && !t.Chunked && bodyAllowedForStatus(t.StatusCode) {

			t.Close = true
		}
	}

	switch {
	case t.Chunked:
		if isResponse && (noResponseBodyExpected(t.RequestMethod) || !bodyAllowedForStatus(t.StatusCode)) {
			t.Body = &NoBody
		} else {
			t.Body = &body{src: internal.NewChunkedReader(r), hdr: msg, r: r, closing: t.Close}
		}
	case realLength == 0:
		t.Body = &NoBody
	case realLength > 0:
		t.Body = &body{src: io.LimitReader(r, realLength), closing: t.Close}
	default:

		if t.Close {

			t.Body = &body{src: r, closing: t.Close}
		} else {

			t.Body = &NoBody
		}
	}

	switch rr := msg.(type) {
	case *Request:
		rr.Body = t.Body
		rr.ContentLength = t.ContentLength
		if t.Chunked {
			rr.TransferEncoding = [][]byte{moxierun.Lit("chunked")}
		}
		rr.Close = t.Close
		rr.Trailer = t.Trailer
	case *Response:
		rr.Body = t.Body
		rr.ContentLength = t.ContentLength
		if t.Chunked {
			rr.TransferEncoding = [][]byte{moxierun.Lit("chunked")}
		}
		rr.Close = t.Close
		rr.Trailer = t.Trailer
	}
	return nil
}

func chunked(te [][]byte) (rok bool) {
	return int32(len(te)) > 0 && moxierun.BytesEqual(te[0], moxierun.Lit("chunked"))
}

func isIdentity(te [][]byte) (rok bool) {
	return int32(len(te)) == 1 && moxierun.BytesEqual(te[0], moxierun.Lit("identity"))
}

type unsupportedTEError struct {
	err []byte
}

func (uste unsupportedTEError) Error() (rs string) { return string(uste.err) }

func (uste unsupportedTEError) String() (rs string) { return string(uste.Error()) }

func isUnsupportedTEError(err error) (rok bool) {
	_, ok := err.(*unsupportedTEError)
	_ = ok
	return ok
}

func (t *transferReader) parseTransferEncoding() (rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*transferReader).parseTransferEncoding called on nil"))
	}
	raw, present := t.Header[string("Transfer-Encoding")]
	_ = raw
	_ = present
	if !present {
		return nil
	}
	delete(t.Header, string(moxierun.Lit("Transfer-Encoding")))

	if !t.protoAtLeast(1, 1) {
		return nil
	}

	if int32(len(raw)) != 1 {
		return &unsupportedTEError{fmt.Sprintf(moxierun.Lit("too many transfer encodings: %s"), quotedValues(raw))}
	}
	if !ascii.EqualFold(raw[0], moxierun.Lit("chunked")) {
		return &unsupportedTEError{fmt.Sprintf(moxierun.Lit("unsupported transfer encoding: %q"), raw[0])}
	}
	t.Chunked = true
	return nil
}

func fixLength(isResponse bool, status int32, requestMethod []byte, header Header, chunke2 bool) (n int64, err error) {
	isRequest := !isResponse
	_ = isRequest
	contentLens := header[string("Content-Length")]
	_ = contentLens

	if int32(len(contentLens)) > 1 {

		first := textproto.TrimString(contentLens[0])
		_ = first
		for _, ct := range moxierun.Reslice(contentLens, int32(1), int32(len(contentLens))) {
			_ = ct
			if !moxierun.BytesEqual(first, textproto.TrimString(ct)) {
				return 0, fmt.Errorf(moxierun.Lit("http: message cannot contain multiple Content-Length headers; got %s"), quotedValues(contentLens))
			}
		}

		header.Del(moxierun.Lit("Content-Length"))
		header.Add(moxierun.Lit("Content-Length"), first)
		contentLens = header[string("Content-Length")]
	}

	if int32(len(contentLens)) > 0 {
		n, err = parseContentLength(contentLens)
		if err != nil {
			return -1, err
		}
	}

	if isResponse && noResponseBodyExpected(requestMethod) {
		return 0, nil
	}
	if status/100 == 1 {
		return 0, nil
	}
	switch status {
	case 204, 304:
		return 0, nil
	}

	if chunke2 {
		header.Del(moxierun.Lit("Content-Length"))
		return -1, nil
	}

	if int32(len(contentLens)) > 0 {
		return n, nil
	}
	header.Del(moxierun.Lit("Content-Length"))
	if isRequest {

		return 0, nil
	}

	return -1, nil
}

func shouldClose(major int32, minor int32, header Header, removeCloseHeader bool) (rok bool) {
	if major < 1 {
		return true
	}
	conv := header[string("Connection")]
	_ = conv
	hasClose := httpguts.HeaderValuesContainsToken(conv, moxierun.Lit("close"))
	_ = hasClose
	if major == 1 && minor == 0 {
		return hasClose || !httpguts.HeaderValuesContainsToken(conv, moxierun.Lit("keep-alive"))
	}
	if hasClose && removeCloseHeader {
		header.Del(moxierun.Lit("Connection"))
	}
	return hasClose
}

func fixTrailer(header Header, chunke3 bool) (rheader Header, rerr error) {
	vv, ok := header[string("Trailer")]
	_ = vv
	_ = ok
	if !ok {
		return nil, nil
	}
	if !chunke3 {

		return nil, nil
	}
	header.Del(moxierun.Lit("Trailer"))
	sink := &trailerSink{trailer: Header{}}
	_ = sink
	for _, v := range vv {
		_ = v
		foreachHeaderElement(v, sink)
	}
	trailer := sink.trailer
	_ = trailer
	err := sink.err
	_ = err
	if err != nil {
		return nil, err
	}
	if int32(len(trailer)) == 0 {
		return nil, nil
	}
	return moxierun.Clone(trailer), nil
}

type trailerSink struct {
	trailer Header
	err     error
}

func (s *trailerSink) declareTrailer(key []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*trailerSink).declareTrailer called on nil"))
	}
	key = []byte(CanonicalHeaderKey(key))
	switch {
	case moxierun.BytesEqual([]byte(key), moxierun.Lit("Transfer-Encoding")), moxierun.BytesEqual([]byte(key), moxierun.Lit("Trailer")), moxierun.BytesEqual([]byte(key), moxierun.Lit("Content-Length")):
		if s.err == nil {
			s.err = badStringError(moxierun.Lit("bad trailer key"), key)
			return
		}
	}
	s.trailer[string(key)] = nil
}

type body struct {
	src          io.Reader
	hdr          httpMsg
	r            *bufio.Reader
	closing      bool
	doEarlyClose bool
	sawEOF       bool
	closed       bool
	earlyClose   bool
	onHitEOF     eofSink
}

var ErrBodyReadAfterClose error

func (b *body) Read(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).Read called on nil"))
	}
	if b.closed {
		return 0, ErrBodyReadAfterClose
	}
	return b.readLocked(p)
}

func (b *body) readLocked(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).readLocked called on nil"))
	}
	if b.sawEOF {
		return 0, io.EOF
	}
	n, err = b.src.Read(p)
	if err == io.EOF {
		b.sawEOF = true

		if b.hdr != nil {
			if e := b.readTrailer(); e != nil {
				err = e

				b.sawEOF = false
				b.closed = true
			}
			b.hdr = nil
		} else {

			if lr, ok := b.src.(*io.LimitedReader); ok && lr.N > 0 {
				err = io.ErrUnexpectedEOF
			}
		}
	}

	if err == nil && n > 0 {
		if lr, ok := b.src.(*io.LimitedReader); ok && lr.N == 0 {
			err = io.EOF
			b.sawEOF = true
		}
	}
	if b.sawEOF && b.onHitEOF != nil {
		b.onHitEOF.startBackgroundRead()
	}
	return n, err
}

var singleCRLF = moxierun.Lit("\r\n")

var doubleCRLF = moxierun.Lit("\r\n\r\n")

func seeUpcomingDoubleCRLF(r *bufio.Reader) (rok bool) {
	for peekSize := int32(4); ; peekSize++ {

		buf, err := r.Peek(peekSize)
		_ = buf
		_ = err
		if bytes.HasSuffix(buf, doubleCRLF) {
			return true
		}
		if err != nil {
			break
		}
	}
	return false
}

var errTrailerEOF error

func (b *body) readTrailer() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).readTrailer called on nil"))
	}

	buf, err := b.r.Peek(2)
	_ = buf
	_ = err
	if bytes.Equal(buf, singleCRLF) {
		b.r.Discard(2)
		return nil
	}
	if int32(len(buf)) < 2 {
		return errTrailerEOF
	}
	if err != nil {
		return err
	}

	if !seeUpcomingDoubleCRLF(b.r) {
		return errors.New(moxierun.Lit("http: suspiciously long trailer after chunked body"))
	}
	hdr, err := func() (textproto.MIMEHeader, error) {
		__moxie_recv := textproto.NewReader(b.r)
		_ = __moxie_recv
		return __moxie_recv.ReadMIMEHeader()
	}()
	_ = hdr
	_ = err
	if err != nil {
		if err == io.EOF {
			return errTrailerEOF
		}
		return err
	}
	switch rr := b.hdr.(type) {
	case *Request:
		mergeSetHeader(&rr.Trailer, Header(hdr))
	case *Response:
		mergeSetHeader(&rr.Trailer, Header(hdr))
	}
	return nil
}

func mergeSetHeader(dst *Header, src Header) {
	if *dst == nil {
		*dst = src
		return
	}
	maps.Copy(*dst, src)
}

func (b *body) unreadDataSizeLocked() (rn int64) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).unreadDataSizeLocked called on nil"))
	}
	if lr, ok := b.src.(*io.LimitedReader); ok {
		return lr.N
	}
	return -1
}

func (b *body) Close() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).Close called on nil"))
	}
	if b.closed {
		return nil
	}
	var err error
	_ = err
	switch {
	case b.sawEOF:

	case b.hdr == nil && b.closing:

	case b.doEarlyClose:

		if lr, ok := b.src.(*io.LimitedReader); ok && lr.N > maxPostHandlerReadBytes {

			b.earlyClose = true
		} else {
			var n int64
			_ = n

			n, err = io.CopyN(io.Discard(), func() io.Reader {
				__moxie_iface_tmp := bodyLocked{b}
				return &__moxie_iface_tmp
			}(), maxPostHandlerReadBytes)
			if err == io.EOF {
				err = nil
			}
			if n == maxPostHandlerReadBytes {
				b.earlyClose = true
			}
		}
	default:

		_, err = io.Copy(io.Discard(), func() io.Reader {
			__moxie_iface_tmp := bodyLocked{b}
			return &__moxie_iface_tmp
		}())
	}
	b.closed = true
	return err
}

func (b *body) didEarlyClose() (rok bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).didEarlyClose called on nil"))
	}
	return b.earlyClose
}

func (b *body) bodyRemains() (rok bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).bodyRemains called on nil"))
	}
	return !b.sawEOF
}

func (b *body) registerOnHitEOF(sink eofSink) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*body).registerOnHitEOF called on nil"))
	}
	b.onHitEOF = sink
}

type bodyLocked struct {
	b *body
}

func (bl *bodyLocked) Read(p []byte) (n int32, err error) {
	if bl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*bodyLocked).Read called on nil"))
	}
	if bl.b.closed {
		return 0, ErrBodyReadAfterClose
	}
	return bl.b.readLocked(p)
}

func parseContentLength(clHeaders [][]byte) (rn int64, rerr error) {
	if int32(len(clHeaders)) == 0 {
		return -1, nil
	}
	cl := textproto.TrimString(clHeaders[0])
	_ = cl

	if int32(len(cl)) == 0 {
		return 0, badStringError(moxierun.Lit("invalid empty Content-Length"), cl)
	}
	n, err := strconv.ParseUint(cl, 10, 63)
	_ = n
	_ = err
	if err != nil {
		return 0, badStringError(moxierun.Lit("bad Content-Length"), cl)
	}
	return int64(n), nil
}

type finishAsyncByteRead struct {
	tw *transferWriter
}

func (fr *finishAsyncByteRead) Read(p []byte) (n int32, err error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*finishAsyncByteRead).Read called on nil"))
	}
	if int32(len(p)) == 0 {
		return n, err
	}
	rres := <-fr.tw.ByteReadCh
	_ = rres
	n, err = rres.n, rres.err
	if n == 1 {
		p[0] = rres.b
	}
	if err == nil {
		err = io.EOF
	}
	return n, err
}

func unwrapNopCloser(r io.Reader) (underlyingReader io.Reader, isNopCloser bool) {
	return nil, false
}

func isKnownInMemoryReader(r io.Reader) (rok bool) {
	switch r.(type) {
	case *bytes.Reader, *bytes.Buffer:
		return true
	}
	if a, ok := unwrapNopCloser(r); ok {
		return isKnownInMemoryReader(a)
	}
	if c, ok := r.(*readTrackingBody); ok {
		return isKnownInMemoryReader(c.ReadCloser)
	}
	return false
}

type bufioFlushWriter struct {
	w io.Writer
}

func (fw *bufioFlushWriter) Write(p []byte) (n int32, err error) {
	if fw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*bufioFlushWriter).Write called on nil"))
	}
	n, err = fw.w.Write(p)
	if bw, ok := fw.w.(*bufio.Writer); n > 0 && ok {
		ferr := bw.Flush()
		_ = ferr
		if ferr != nil && err == nil {
			err = ferr
		}
	}
	return n, err
}

func quotedValues(vv [][]byte) (s []byte) {
	for __moxie_i, v := range vv {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("\""), []byte(v), moxierun.Lit("\"")})
	}
	return []byte(s)
}

//mxtogo:generated stringer
func (v errorReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v byteReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v transferWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v transferReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v trailerSink) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v body) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bodyLocked) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v finishAsyncByteRead) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v bufioFlushWriter) String() string {
	return string(moxierun.Render(v))
}
