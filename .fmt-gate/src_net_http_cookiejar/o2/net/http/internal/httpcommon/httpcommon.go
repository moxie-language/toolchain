package httpcommon

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net/http/httptrace"
	"moxieout/net/textproto"
	"moxieout/net/url"
	"moxieout/sort"
	"moxieout/strconv"

	"moxieout/x/net/http/httpguts"
	"moxieout/x/net/http2/hpack"
)

func asciiEqualFold(s []byte, t []byte) (rok bool) {
	if int32(len(s)) != int32(len(t)) {
		return false
	}
	for i := int32(0); i < int32(len(s)); i++ {
		if lower(s[i]) != lower(t[i]) {
			return false
		}
	}
	return true
}

func lower(b byte) (rn byte) {
	if 'A' <= b && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func isASCIIPrint(s []byte) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] < ' ' || s[i] > '~' {
			return false
		}
	}
	return true
}

func asciiToLower(s []byte) (lowered []byte, ok bool) {
	if !isASCIIPrint([]byte(s)) {
		return moxierun.Lit(""), false
	}
	return []byte(bytes.ToLower([]byte(s))), true
}

type commonBuildDoneState struct {
	done bool
}

var commonBuildDone = &commonBuildDoneState{}

var commonLowerHeader map[string][]byte

var commonCanonHeader map[string][]byte

func buildCommonHeaderMapsOnce() {
	if !commonBuildDone.done {
		commonBuildDone.done = true
		initCommonHeaderMaps()
	}
}

func initCommonHeaderMaps() {
	common := [][]byte{moxierun.Lit("accept"), moxierun.Lit("accept-charset"), moxierun.Lit("accept-encoding"), moxierun.Lit("accept-language"), moxierun.Lit("accept-ranges"), moxierun.Lit("age"), moxierun.Lit("access-control-allow-credentials"), moxierun.Lit("access-control-allow-headers"), moxierun.Lit("access-control-allow-methods"), moxierun.Lit("access-control-allow-origin"), moxierun.Lit("access-control-expose-headers"), moxierun.Lit("access-control-max-age"), moxierun.Lit("access-control-request-headers"), moxierun.Lit("access-control-request-method"), moxierun.Lit("allow"), moxierun.Lit("authorization"), moxierun.Lit("cache-control"), moxierun.Lit("content-disposition"), moxierun.Lit("content-encoding"), moxierun.Lit("content-language"), moxierun.Lit("content-length"), moxierun.Lit("content-location"), moxierun.Lit("content-range"), moxierun.Lit("content-type"), moxierun.Lit("cookie"), moxierun.Lit("date"), moxierun.Lit("etag"), moxierun.Lit("expect"), moxierun.Lit("expires"), moxierun.Lit("from"), moxierun.Lit("host"), moxierun.Lit("if-match"), moxierun.Lit("if-modified-since"), moxierun.Lit("if-none-match"), moxierun.Lit("if-unmodified-since"), moxierun.Lit("last-modified"), moxierun.Lit("link"), moxierun.Lit("location"), moxierun.Lit("max-forwards"), moxierun.Lit("origin"), moxierun.Lit("proxy-authenticate"), moxierun.Lit("proxy-authorization"), moxierun.Lit("range"), moxierun.Lit("referer"), moxierun.Lit("refresh"), moxierun.Lit("retry-after"), moxierun.Lit("server"), moxierun.Lit("set-cookie"), moxierun.Lit("strict-transport-security"), moxierun.Lit("trailer"), moxierun.Lit("transfer-encoding"), moxierun.Lit("user-agent"), moxierun.Lit("vary"), moxierun.Lit("via"), moxierun.Lit("www-authenticate"), moxierun.Lit("x-forwarded-for"), moxierun.Lit("x-forwarded-proto")}
	_ = common
	commonLowerHeader = map[string][]byte{}
	commonCanonHeader = map[string][]byte{}
	for _, v := range common {
		_ = v
		chk := []byte(textproto.CanonicalMIMEHeaderKey(v))
		_ = chk
		commonLowerHeader[string(chk)] = v
		commonCanonHeader[string(v)] = chk
	}
}

func LowerHeader(v []byte) (lowered []byte, ascii bool) {
	buildCommonHeaderMapsOnce()
	if s, ok := commonLowerHeader[string(v)]; ok {
		return []byte(s), true
	}
	return asciiToLower([]byte(v))
}

func CanonicalHeader(v []byte) (rs []byte) {
	buildCommonHeaderMapsOnce()
	if s, ok := commonCanonHeader[string(v)]; ok {
		return []byte(s)
	}
	return []byte(textproto.CanonicalMIMEHeaderKey([]byte(v)))
}

func CachedCanonicalHeader(v []byte) (rs []byte, rok bool) {
	buildCommonHeaderMapsOnce()
	s, ok := commonCanonHeader[string(v)]
	_ = s
	_ = ok
	return []byte(s), ok
}

type Request struct {
	URL                 *url.URL
	Method              []byte
	Host                []byte
	Header              map[string][][]byte
	Trailer             map[string][][]byte
	ActualContentLength int64
}

type EncodeHeadersParam struct {
	Request               Request
	AddGzipHeader         bool
	PeerMaxHeaderListSize uint64
	DefaultUserAgent      []byte
}

type EncodeHeadersResult struct {
	HasBody     bool
	HasTrailers bool
}

type HeaderSink interface {
	WriteHeader(name []byte, value []byte)
}

func EncodeHeaders(trace *httptrace.ClientTrace, param EncodeHeadersParam, sink HeaderSink) (res EncodeHeadersResult, _ error) {
	req := param.Request
	_ = req

	if cerr := checkConnHeaders(req.Header); cerr != nil {
		return res, cerr
	}
	if req.URL == nil {
		return res, errors.New(moxierun.Lit("Request.URL is nil"))
	}
	host := []byte(req.Host)
	_ = host
	if int32(len(host)) == 0 {
		host = []byte(req.URL.Host)
	}
	host, err := httpguts.PunycodeHostPort([]byte(host))
	_ = host
	_ = err
	if err != nil {
		return res, err
	}
	if !httpguts.ValidHostHeader([]byte(host)) {
		return res, errors.New(moxierun.Lit("invalid Host header"))
	}

	isNormalConnect := false
	_ = isNormalConnect
	var protocol []byte
	_ = protocol
	if vv := req.Header[string(":protocol")]; int32(len(vv)) > 0 {
		protocol = vv[0]
	}
	if moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("CONNECT")) && int32(len(protocol)) == 0 {
		isNormalConnect = true
	} else if int32(len(protocol)) != 0 && !moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("CONNECT")) {
		return res, errors.New(moxierun.Lit("invalid :protocol header in non-CONNECT request"))
	}

	var path []byte
	_ = path
	if !isNormalConnect {
		path = []byte(req.URL.RequestURI())
		if !validPseudoPath([]byte(path)) {
			orig := []byte(path)
			_ = orig
			path = bytes.TrimPrefix([]byte(path), moxierun.ConcatN([][]byte{[]byte(req.URL.Scheme), moxierun.Lit("://"), []byte(host)}))
			if !validPseudoPath([]byte(path)) {
				if int32(len(req.URL.Opaque)) != 0 {
					return res, fmt.Errorf(moxierun.Lit("invalid request :path %q from URL.Opaque = %q"), orig, req.URL.Opaque)
				} else {
					return res, fmt.Errorf(moxierun.Lit("invalid request :path %q"), orig)
				}
			}
		}
	}

	if herr := []byte(validateHeaders(req.Header)); int32(len(herr)) != 0 {
		return res, fmt.Errorf(moxierun.Lit("invalid HTTP header %s"), herr)
	}
	if terr := []byte(validateHeaders(req.Trailer)); int32(len(terr)) != 0 {
		return res, fmt.Errorf(moxierun.Lit("invalid HTTP trailer %s"), terr)
	}
	trailers, err := commaSeparatedTrailers(req.Trailer)
	_ = trailers
	_ = err
	if err != nil {
		return res, err
	}

	if param.PeerMaxHeaderListSize > 0 {
		counter := &headerSizeCounter{}
		_ = counter
		enumerateRequestHeaders(req, []byte(host), []byte(path), []byte(protocol), []byte(trailers), isNormalConnect, param, counter)
		if counter.size > param.PeerMaxHeaderListSize {
			return res, ErrRequestHeaderListSize
		}
	}

	enumerateRequestHeaders(req, []byte(host), []byte(path), []byte(protocol), []byte(trailers), isNormalConnect, param, &requestHeaderWriter{sink: sink, trace: trace})
	res.HasBody = req.ActualContentLength != 0
	res.HasTrailers = int32(len(trailers)) != 0
	return res, nil
}

func enumerateRequestHeaders(req Request, host []byte, path []byte, protocol []byte, trailers []byte, isNormalConnect bool, param EncodeHeadersParam, em HeaderEmitter) {

	em.emitHeader(moxierun.Lit(":authority"), []byte(host))
	m := []byte(req.Method)
	_ = m
	if int32(len(m)) == 0 {
		m = moxierun.Lit("GET")
	}
	em.emitHeader(moxierun.Lit(":method"), []byte(m))
	if !isNormalConnect {
		em.emitHeader(moxierun.Lit(":path"), []byte(path))
		em.emitHeader(moxierun.Lit(":scheme"), []byte(req.URL.Scheme))
	}
	if int32(len(protocol)) != 0 {
		em.emitHeader(moxierun.Lit(":protocol"), []byte(protocol))
	}
	if int32(len(trailers)) != 0 {
		em.emitHeader(moxierun.Lit("trailer"), []byte(trailers))
	}
	var didUA bool
	_ = didUA
	for _, k := range moxierun.SortedKeys(req.Header) {
		_ = k
		vv := req.Header[k]
		_ = vv
		if asciiEqualFold([]byte(k), moxierun.Lit("host")) || asciiEqualFold([]byte(k), moxierun.Lit("content-length")) {

			continue
		} else if asciiEqualFold([]byte(k), moxierun.Lit("connection")) || asciiEqualFold([]byte(k), moxierun.Lit("proxy-connection")) || asciiEqualFold([]byte(k), moxierun.Lit("transfer-encoding")) || asciiEqualFold([]byte(k), moxierun.Lit("upgrade")) || asciiEqualFold([]byte(k), moxierun.Lit("keep-alive")) {

			continue
		} else if asciiEqualFold([]byte(k), moxierun.Lit("user-agent")) {

			didUA = true
			if int32(len(vv)) < 1 {
				continue
			}
			vv = moxierun.Resize(vv, 1)
			if int32(len(vv[0])) == 0 {
				continue
			}
		} else if asciiEqualFold([]byte(k), moxierun.Lit("cookie")) {

			for _, v := range vv {
				_ = v
				for {
					p := bytes.IndexByte(v, ';')
					_ = p
					if p < 0 {
						break
					}
					em.emitHeader(moxierun.Lit("cookie"), moxierun.Reslice(v, int32(0), int32(p)))
					p++

					for p+1 <= int32(len(v)) && v[p] == ' ' {
						p++
					}
					v = moxierun.Reslice(v, int32(p), int32(len(v)))
				}
				if int32(len(v)) > 0 {
					em.emitHeader(moxierun.Lit("cookie"), v)
				}
			}
			continue
		} else if moxierun.BytesEqual([]byte(k), moxierun.Lit(":protocol")) {

			continue
		}
		for _, v := range vv {
			_ = v
			em.emitHeader([]byte(k), v)
		}
	}

	if shouldSendReqContentLength([]byte(req.Method), req.ActualContentLength) {
		em.emitHeader(moxierun.Lit("content-length"), strconv.FormatInt(req.ActualContentLength, 10))
	}
	if param.AddGzipHeader {
		em.emitHeader(moxierun.Lit("accept-encoding"), moxierun.Lit("gzip"))
	}
	if !didUA {
		em.emitHeader(moxierun.Lit("user-agent"), []byte(param.DefaultUserAgent))
	}
}

type HeaderEmitter interface {
	emitHeader(name []byte, value []byte)
}

type headerSizeCounter struct {
	size uint64
}

func (c *headerSizeCounter) emitHeader(name []byte, value []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpcommon.(*headerSizeCounter).emitHeader called on nil"))
	}
	hf := hpack.HeaderField{Name: []byte(name), Value: []byte(value)}
	_ = hf
	c.size += uint64(hf.Size())
}

type requestHeaderWriter struct {
	sink  HeaderSink
	trace *httptrace.ClientTrace
}

func (w *requestHeaderWriter) emitHeader(name []byte, value []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpcommon.(*requestHeaderWriter).emitHeader called on nil"))
	}
	name, ascii := LowerHeader([]byte(name))
	_ = name
	_ = ascii
	if !ascii {

		return
	}
	w.sink.WriteHeader([]byte(name), []byte(value))
	if w.trace != nil && w.trace.WroteHeaderField != nil {
		httptrace.WroteHeaderField(w.trace, []byte(name), [][]byte{[]byte(value)})
	}
}

func IsRequestGzip(method []byte, header map[string][][]byte, disableCompression bool) (rok bool) {

	if !disableCompression && int32(len(header[string("Accept-Encoding")])) == 0 && int32(len(header[string("Range")])) == 0 && !moxierun.BytesEqual([]byte(method), moxierun.Lit("HEAD")) {

		return true
	}
	return false
}

func checkConnHeaders(h map[string][][]byte) (rerr error) {
	if vv := h[string("Upgrade")]; int32(len(vv)) > 0 && (int32(len(vv[0])) != 0 && !moxierun.BytesEqual(vv[0], moxierun.Lit("chunked"))) {
		return fmt.Errorf(moxierun.Lit("invalid Upgrade request header: %s"), quotedValues(vv))
	}
	if vv := h[string("Transfer-Encoding")]; int32(len(vv)) > 0 && (int32(len(vv)) > 1 || int32(len(vv[0])) != 0 && !moxierun.BytesEqual(vv[0], moxierun.Lit("chunked"))) {
		return fmt.Errorf(moxierun.Lit("invalid Transfer-Encoding request header: %s"), quotedValues(vv))
	}
	if vv := h[string("Connection")]; int32(len(vv)) > 0 && (int32(len(vv)) > 1 || int32(len(vv[0])) != 0 && !asciiEqualFold(vv[0], moxierun.Lit("close")) && !asciiEqualFold(vv[0], moxierun.Lit("keep-alive"))) {
		return fmt.Errorf(moxierun.Lit("invalid Connection request header: %s"), quotedValues(vv))
	}
	return nil
}

func commaSeparatedTrailers(trailer map[string][][]byte) (rs []byte, rerr error) {
	keys := make([][]byte, 0, int32(len(trailer)))
	_ = keys
	for _, k := range moxierun.SortedKeys(trailer) {
		_ = k
		k = string(CanonicalHeader([]byte(k)))
		switch {
		case moxierun.BytesEqual([]byte(k), moxierun.Lit("Transfer-Encoding")), moxierun.BytesEqual([]byte(k), moxierun.Lit("Trailer")), moxierun.BytesEqual([]byte(k), moxierun.Lit("Content-Length")):
			return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("invalid Trailer key %q"), k)
		}
		keys = moxierun.Push(keys, []byte(k))
	}

	if int32(len(keys)) > 0 {
		sort.Strings(keys)
		return []byte(bytes.Join(keys, moxierun.Lit(","))), nil
	}
	return moxierun.Lit(""), nil
}

func validPseudoPath(v []byte) (rok bool) {
	return (int32(len(v)) > 0 && v[0] == '/') || moxierun.BytesEqual([]byte(v), moxierun.Lit("*"))
}

func validateHeaders(hdrs map[string][][]byte) (rs []byte) {
	for _, k := range moxierun.SortedKeys(hdrs) {
		_ = k
		vv := hdrs[k]
		_ = vv
		if !httpguts.ValidHeaderFieldName([]byte(k)) && !moxierun.BytesEqual([]byte(k), moxierun.Lit(":protocol")) {
			return []byte(fmt.Sprintf(moxierun.Lit("name %q"), k))
		}
		for _, v := range vv {
			_ = v
			if !httpguts.ValidHeaderFieldValue(v) {

				return []byte(fmt.Sprintf(moxierun.Lit("value for header %q"), k))
			}
		}
	}

	return moxierun.Lit("")
}

func shouldSendReqContentLength(method []byte, contentLength int64) (rok bool) {
	if contentLength > 0 {
		return true
	}
	if contentLength < 0 {
		return false
	}

	switch {
	case moxierun.BytesEqual([]byte(method), moxierun.Lit("POST")), moxierun.BytesEqual([]byte(method), moxierun.Lit("PUT")), moxierun.BytesEqual([]byte(method), moxierun.Lit("PATCH")):
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

type ServerRequestParam struct {
	Method    []byte
	Scheme    []byte
	Authority []byte
	Path      []byte
	Protocol  []byte
	Header    map[string][][]byte
}

type ServerRequestResult struct {
	URL           *url.URL
	RequestURI    []byte
	Trailer       map[string][][]byte
	NeedsContinue bool
	InvalidReason []byte
}

func NewServerRequest(rp ServerRequestParam) (rserverRequestResult ServerRequestResult) {
	needsContinue := httpguts.HeaderValuesContainsToken(rp.Header[string("Expect")], moxierun.Lit("100-continue"))
	_ = needsContinue
	if needsContinue {
		delete(rp.Header, string(moxierun.Lit("Expect")))
	}

	if cookies := rp.Header[string("Cookie")]; int32(len(cookies)) > 1 {
		rp.Header[string("Cookie")] = [][]byte{bytes.Join(cookies, moxierun.Lit("; "))}
	}

	var trailer map[string][][]byte
	_ = trailer
	for _, v := range rp.Header[string("Trailer")] {
		_ = v
		for _, key := range bytes.Split(v, moxierun.Lit(",")) {
			_ = key
			key = []byte(textproto.CanonicalMIMEHeaderKey(textproto.TrimString(key)))
			switch {
			case moxierun.BytesEqual(key, moxierun.Lit("Transfer-Encoding")), moxierun.BytesEqual(key, moxierun.Lit("Trailer")), moxierun.BytesEqual(key, moxierun.Lit("Content-Length")):

			default:
				if trailer == nil {
					trailer = map[string][][]byte{}
				}
				trailer[string(key)] = nil
			}
		}
	}
	delete(rp.Header, string(moxierun.Lit("Trailer")))

	if bytes.IndexByte([]byte(rp.Authority), '@') != -1 && (moxierun.BytesEqual([]byte(rp.Scheme), moxierun.Lit("http")) || moxierun.BytesEqual([]byte(rp.Scheme), moxierun.Lit("https"))) {
		return ServerRequestResult{InvalidReason: moxierun.Lit("userinfo_in_authority")}
	}
	var url_ *url.URL
	_ = url_
	var requestURI []byte
	_ = requestURI
	if moxierun.BytesEqual([]byte(rp.Method), moxierun.Lit("CONNECT")) && int32(len(rp.Protocol)) == 0 {
		url_ = &url.URL{Host: []byte(rp.Authority)}
		requestURI = []byte(rp.Authority)
	} else {
		var err error
		_ = err
		url_, err = url.ParseRequestURI([]byte(rp.Path))
		if err != nil {
			return ServerRequestResult{InvalidReason: moxierun.Lit("bad_path")}
		}
		requestURI = []byte(rp.Path)
	}
	return ServerRequestResult{URL: url_, NeedsContinue: needsContinue, RequestURI: []byte(requestURI), Trailer: trailer}
}

var ErrRequestHeaderListSize error

func init() {
	ErrRequestHeaderListSize = errors.New(moxierun.Lit("request header list larger than peer's advertised limit"))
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
func (v commonBuildDoneState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Request) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v EncodeHeadersParam) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v EncodeHeadersResult) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v headerSizeCounter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v requestHeaderWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ServerRequestParam) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ServerRequestResult) String() string {
	return string(moxierun.Render(v))
}
