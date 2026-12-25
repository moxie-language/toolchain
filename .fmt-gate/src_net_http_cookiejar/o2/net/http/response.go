package http

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/crypto/tls"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/net/textproto"
	"moxieout/net/url"
	"moxieout/strconv"

	"moxieout/x/net/http/httpguts"
)

func _respExcludeHeader() (rm map[string]bool) {
	return map[string]bool{"Content-Length": true, "Transfer-Encoding": true, "Trailer": true}
}

type Response struct {
	Status           []byte
	StatusCode       int32
	Proto            []byte
	ProtoMajor       int32
	ProtoMinor       int32
	Header           Header
	Body             io.ReadCloser
	ContentLength    int64
	TransferEncoding [][]byte
	Close            bool
	Uncompressed     bool
	Trailer          Header
	Request          *Request
	TLS              *tls.ConnectionState
}

func (r *Response) Cookies() (rcookie []*Cookie) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Response).Cookies called on nil"))
	}
	return readSetCookies(r.Header)
}

var ErrNoLocation error

func (r *Response) Location() (ruRL *url.URL, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Response).Location called on nil"))
	}
	lv := []byte(r.Header.Get(moxierun.Lit("Location")))
	_ = lv
	if int32(len(lv)) == 0 {
		return nil, ErrNoLocation
	}
	if r.Request != nil && r.Request.URL != nil {
		return r.Request.URL.Parse([]byte(lv))
	}
	return url.Parse([]byte(lv))
}

func ReadResponse(r *bufio.Reader, req *Request) (rresponse *Response, rerr error) {
	tp := textproto.NewReader(r)
	_ = tp
	resp := &Response{Request: req}
	_ = resp

	line, err := tp.ReadLine()
	_ = line
	_ = err
	if err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	proto, status, ok := bytes.Cut([]byte(line), moxierun.Lit(" "))
	_ = proto
	_ = status
	_ = ok
	if !ok {
		return nil, badStringError(moxierun.Lit("malformed HTTP response"), line)
	}
	resp.Proto = proto
	resp.Status = bytes.TrimLeft(status, moxierun.Lit(" "))
	statusCode, _, _ := bytes.Cut(resp.Status, moxierun.Lit(" "))
	_ = statusCode
	if int32(len(statusCode)) != 3 {
		return nil, badStringError(moxierun.Lit("malformed HTTP status code"), statusCode)
	}
	resp.StatusCode, err = strconv.Atoi(statusCode)
	if err != nil || resp.StatusCode < 0 {
		return nil, badStringError(moxierun.Lit("malformed HTTP status code"), statusCode)
	}
	if resp.ProtoMajor, resp.ProtoMinor, ok = ParseHTTPVersion(resp.Proto); !ok {
		return nil, badStringError(moxierun.Lit("malformed HTTP version"), resp.Proto)
	}

	mimeHeader, err := tp.ReadMIMEHeader()
	_ = mimeHeader
	_ = err
	if err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	resp.Header = Header(mimeHeader)
	fixPragmaCacheControl(resp.Header)
	err = readTransfer(resp, r)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func fixPragmaCacheControl(header Header) {
	if hp, ok := header[string("Pragma")]; ok && int32(len(hp)) > 0 && moxierun.BytesEqual(hp[0], moxierun.Lit("no-cache")) {
		if _, presentcc := header[string("Cache-Control")]; !presentcc {
			header[string("Cache-Control")] = [][]byte{moxierun.Lit("no-cache")}
		}
	}
}

func (r *Response) ProtoAtLeast(major int32, minor int32) (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Response).ProtoAtLeast called on nil"))
	}
	return r.ProtoMajor > major || r.ProtoMajor == major && r.ProtoMinor >= minor
}

func (r *Response) Write(w io.Writer) (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Response).Write called on nil"))
	}

	text := r.Status
	_ = text
	if int32(len(text)) == 0 {
		text = StatusText(r.StatusCode)
		if int32(len(text)) == 0 {
			text = moxierun.Concat(moxierun.Lit("status code "), []byte(strconv.Itoa(r.StatusCode)))
		}
	} else {

		text = bytes.TrimPrefix(text, moxierun.Concat([]byte(strconv.Itoa(r.StatusCode)), moxierun.Lit(" ")))
	}
	if _, er2 := fmt.Fprintf(w, moxierun.Lit("HTTP/%d.%d %03d %s\r\n"), r.ProtoMajor, r.ProtoMinor, r.StatusCode, text); er2 != nil {
		return er2
	}

	r1 := &Response{}
	_ = r1
	*r1 = *r
	if r1.ContentLength == 0 && r1.Body != nil {

		buf := make([]byte, 1)
		_ = buf
		n, er3 := r1.Body.Read(buf)
		_ = n
		_ = er3
		if er3 != nil && er3 != io.EOF {
			return er3
		}
		if n == 0 {

			r1.Body = &NoBody
		} else {
			r1.ContentLength = -1
			r1.Body = struct {
				io.Reader
				io.Closer
			}{io.MultiReader(bytes.NewReader(moxierun.Reslice(buf, int32(0), int32(1))), r.Body), r.Body}
		}
	}

	if r1.ContentLength == -1 && !r1.Close && r1.ProtoAtLeast(1, 1) && !chunked(r1.TransferEncoding) && !r1.Uncompressed {
		r1.Close = true
	}

	tw, err := newTransferWriter(r1)
	_ = tw
	_ = err
	if err != nil {
		return err
	}
	err = tw.writeHeader(w, nil)
	if err != nil {
		return err
	}

	err = r.Header.WriteSubset(w, _respExcludeHeader())
	if err != nil {
		return err
	}

	contentLengthAlreadySent := tw.shouldSendContentLength()
	_ = contentLengthAlreadySent
	if r1.ContentLength == 0 && !chunked(r1.TransferEncoding) && !contentLengthAlreadySent && bodyAllowedForStatus(r.StatusCode) {
		if _, er4 := io.WriteString(w, moxierun.Lit("Content-Length: 0\r\n")); er4 != nil {
			return er4
		}
	}

	if _, er5 := io.WriteString(w, moxierun.Lit("\r\n")); er5 != nil {
		return er5
	}

	err = tw.writeBody(w)
	if err != nil {
		return err
	}

	return nil
}

func (r *Response) closeBody() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Response).closeBody called on nil"))
	}
	if r.Body != nil {
		r.Body.Close()
	}
}

func (r *Response) bodyIsWritable() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Response).bodyIsWritable called on nil"))
	}
	_, ok := r.Body.(io.Writer)
	_ = ok
	return ok
}

func (r *Response) isProtocolSwitch() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Response).isProtocolSwitch called on nil"))
	}
	return isProtocolSwitchResponse(r.StatusCode, r.Header)
}

func isProtocolSwitchResponse(code int32, h Header) (rok bool) {
	return code == StatusSwitchingProtocols && isProtocolSwitchHeader(h)
}

func isProtocolSwitchHeader(h Header) (rok bool) {
	return int32(len(h.Get(moxierun.Lit("Upgrade")))) != 0 && httpguts.HeaderValuesContainsToken(h[string("Connection")], moxierun.Lit("Upgrade"))
}

//mxtogo:generated stringer
func (v Response) String() string {
	return string(moxierun.Render(v))
}
