package http

import (
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxierun"
)

type fileTransport struct {
	fh fileHandler
}

func NewFileTransport(f2 FileSystem) (rroundTripper RoundTripper) {
	return func() RoundTripper {
		__moxie_iface_tmp := fileTransport{fileHandler{f2}}
		return &__moxie_iface_tmp
	}()
}

func NewFileTransportFS(fsys fs.FS) (rroundTripper RoundTripper) {
	return NewFileTransport(FS(fsys))
}

func (t *fileTransport) RoundTrip(req *Request) (resp *Response, err error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*fileTransport).RoundTrip called on nil"))
	}

	rw, resc := newPopulateResponseWriter()
	_ = rw
	_ = resc
	t.fh.ServeHTTP(rw, req)
	rw.finish()
	return <-resc, nil
}

func newPopulateResponseWriter() (rpopulateResponse *populateResponse, rresponse <-chan *Response) {
	pr, pw := io.Pipe()
	_ = pr
	_ = pw
	rw := &populateResponse{ch: make(chan *Response, 1), pw: pw, res: &Response{Proto: moxierun.Lit("HTTP/1.0"), ProtoMajor: 1, Header: Header{}, Close: true, Body: pr}}
	_ = rw
	return rw, rw.ch
}

type populateResponse struct {
	res          *Response
	ch           chan *Response
	wroteHeader  bool
	hasContent   bool
	sentResponse bool
	pw           *io.PipeWriter
}

func (pr *populateResponse) finish() {
	if pr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*populateResponse).finish called on nil"))
	}
	if !pr.wroteHeader {
		pr.WriteHeader(500)
	}
	if !pr.sentResponse {
		pr.sendResponse()
	}
	pr.pw.Close()
}

func (pr *populateResponse) sendResponse() {
	if pr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*populateResponse).sendResponse called on nil"))
	}
	if pr.sentResponse {
		return
	}
	pr.sentResponse = true
	if pr.hasContent {
		pr.res.ContentLength = -1
	}
	pr.ch <- pr.res
}

func (pr *populateResponse) Header() (rheader Header) {
	if pr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*populateResponse).Header called on nil"))
	}
	return pr.res.Header
}

func (pr *populateResponse) WriteHeader(code int32) {
	if pr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*populateResponse).WriteHeader called on nil"))
	}
	if pr.wroteHeader {
		return
	}
	pr.wroteHeader = true
	pr.res.StatusCode = code
	pr.res.Status = fmt.Sprintf(moxierun.Lit("%d %s"), code, StatusText(code))
}

func (pr *populateResponse) Write(p []byte) (n int32, err error) {
	if pr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*populateResponse).Write called on nil"))
	}
	if !pr.wroteHeader {
		pr.WriteHeader(StatusOK)
	}
	pr.hasContent = true
	if !pr.sentResponse {
		pr.sendResponse()
	}
	return pr.pw.Write(p)
}

//mxtogo:generated stringer
func (v fileTransport) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v populateResponse) String() string {
	return string(moxierun.Render(v))
}
