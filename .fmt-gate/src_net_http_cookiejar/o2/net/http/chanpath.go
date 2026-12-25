package http

import (
	"moxieout/bufio"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/os"
	"moxieout/strconv"
	"moxieout/time"
	"unsafe"

	"moxieout/runtime"
)

var DispatchInline = int32(0)

var DispatchSpawned = int32(1)

var chanSovDrainBudget = int32(4)

type Req struct {
	Method  []byte
	Path    []byte
	Proto   []byte
	Headers Header
	Body    []byte
}

type Resp struct {
	Status  int32
	Headers Header
	Body    []byte
}

type ChanHandler interface {
	Handle(req *Req) (resp *Resp)
}

type chanRoute struct {
	pattern []byte
	h       ChanHandler
}

type ChanMux struct {
	routes []chanRoute
}

func NewChanMux() (mux *ChanMux) { return &ChanMux{} }

func (mux *ChanMux) Handle(pat []byte, h ChanHandler) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ChanMux).Handle called on nil"))
	}
	mux.routes = moxierun.Push(mux.routes, chanRoute{pattern: []byte(pat), h: h})
}

func (mux *ChanMux) Match(reqPath []byte) (id int32, h ChanHandler) {
	if mux == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ChanMux).Match called on nil"))
	}
	return chanMatchRoutes(mux.routes, reqPath)
}

func chanMatchRoutes(routes []chanRoute, reqPath []byte) (id int32, h ChanHandler) {
	best := int32(-1)
	_ = best
	id = -1
	for i := int32(0); i < int32(len(routes)); i++ {
		r := routes[i]
		_ = r
		if !chanRouteMatch(r.pattern, reqPath) {
			continue
		}
		if int32(int32(len(r.pattern))) > best {
			best = int32(int32(len(r.pattern)))
			id = int32(i)
			h = r.h
		}
	}
	return id, moxierun.Clone(h)
}

func chanRouteMatch(pat []byte, reqPath []byte) (ok bool) {
	if int32(len(pat)) == 0 {
		return false
	}
	if pat[int32(len(pat))-1] == '/' {
		if int32(len(pat)) == 1 {
			return true
		}
		return mxutil.HasPrefix([]byte(reqPath), []byte(pat))
	}
	return moxierun.BytesEqual([]byte(pat), []byte(reqPath))
}

func chanReadBody(r io.Reader) (payload []byte, drained bool) {
	buf := make([]byte, 4096)
	_ = buf
	for {
		n, err := r.Read(buf)
		_ = n
		_ = err
		if n > 0 {
			payload = appendBytes(payload, moxierun.Reslice(buf, int32(0), int32(n)))
		}
		if err != nil {
			return []byte(payload), err == io.EOF
		}
	}
	panic("moxie: unreachable")
}

func appendBytes(dst []byte, src []byte) (out []byte) {
	out = dst
	for i := int32(0); i < int32(len(src)); i++ {
		out = moxierun.Push(out, src[i])
	}
	return []byte(out)
}

func chanKeepAlive(req *Request, drained bool) (ok bool) {
	if !drained {
		return false
	}
	if !req.ProtoAtLeast(1, 1) {
		return false
	}
	if moxierun.BytesEqual([]byte(req.Header.Get(moxierun.Lit("Connection"))), moxierun.Lit("close")) {
		return false
	}
	return true
}

func chanWriteResponse(bw *bufio.Writer, resp *Resp, keepAlive bool) (ok bool) {
	if resp == nil {
		return false
	}
	status := resp.Status
	_ = status
	if status == 0 {
		status = StatusOK
	}
	bw.WriteString(moxierun.Lit("HTTP/1.1 "))
	bw.WriteString(strconv.Itoa(status))
	bw.WriteByte(' ')
	bw.Write(StatusText(status))
	bw.WriteString(moxierun.Lit("\r\n"))
	bw.WriteString(moxierun.Lit("Content-Length: "))
	bw.WriteString(strconv.Itoa(int32(int32(len(resp.Body)))))
	bw.WriteString(moxierun.Lit("\r\n"))
	if keepAlive {
		bw.WriteString(moxierun.Lit("Connection: keep-alive\r\n"))
	} else {
		bw.WriteString(moxierun.Lit("Connection: close\r\n"))
	}
	if resp.Headers != nil {
		for _, k := range moxierun.SortedKeys(resp.Headers) {
			_ = k
			vv := resp.Headers[k]
			_ = vv
			for _, v := range vv {
				_ = v
				bw.WriteString([]byte(k))
				bw.WriteString(moxierun.Lit(": "))
				bw.Write(v)
				bw.WriteString(moxierun.Lit("\r\n"))
			}
		}

	}
	bw.WriteString(moxierun.Lit("\r\n"))
	if int32(len(resp.Body)) > 0 {
		bw.Write(resp.Body)
	}
	return true
}

func chanServeRequest(bw *bufio.Writer, req *Request, routeID int32, h ChanHandler, pool *chanPool) (keepAlive bool) {
	rq := &Req{Method: []byte(req.Method), Path: []byte(req.URL.Path), Proto: []byte(req.Proto), Headers: req.Header}
	_ = rq
	payload, drained := chanReadBody(req.Body)
	_ = payload
	_ = drained
	rq.Body = payload
	keep := chanKeepAlive(req, drained)
	_ = keep
	var resp *Resp
	_ = resp
	if pool != nil {

		resp = pool.call(routeID, rq)
	} else {
		resp = h.Handle(rq)
	}
	wrote := chanWriteResponse(bw, resp, keep)
	_ = wrote
	return keep && wrote
}

func ChanServe(addr []byte, mux *ChanMux) (err error) {
	return ChanServeMode(addr, mux, DispatchInline, 0)
}

func ChanServeMode(addr []byte, mux *ChanMux, mode int32, workers int32) (err error) {
	return ChanServeTimeout(addr, mux, mode, workers, 0)
}

func ChanServeTimeout(addr []byte, mux *ChanMux, mode int32, workers int32, idle time.Duration) (err error) {
	var pool *chanPool
	_ = pool
	if mode == DispatchSpawned {
		n := workers
		_ = n
		if n < 1 {
			n = 1
		}

		chanPkg.mux = mux
		chanPkg.buf = runtime.SharedBuffer(chanSlotCount * chanSlotBytes)
		chanSlotPrefault()
		slotPtr := uintptr(unsafe.Pointer(unsafe.SliceData(chanPkg.buf)))
		_ = slotPtr
		muxPtr := uintptr(unsafe.Pointer(mux))
		_ = muxPtr
		pool = &chanPool{mux: mux}
		for i := int32(0); i < n; i++ {
			j := make(chan int32, 1)
			_ = j
			r := make(chan int32, 1)
			_ = r
			pool.jobs = moxierun.Push(pool.jobs, j)
			pool.results = moxierun.Push(pool.results, r)
			closed := moxierun.Spawn(func(closed chan struct {
			}) {
				chanWorkerLoop(j, r, slotPtr, muxPtr, closed)
			})
			_ = closed
			pool.breakers = moxierun.Push(pool.breakers, closed)
		}
	}
	ln, lerr := net.Listen(moxierun.Lit("tcp"), []byte(addr))
	_ = ln
	_ = lerr
	if lerr != nil {
		pool.closeBreakers()
		return lerr
	}
	for {
		if aerr := serveNextConn(ln, mux, pool, idle); aerr != nil {
			pool.closeBreakers()
			return aerr
		}
	}
	panic("moxie: unreachable")
}

func serveNextConn(ln net.Listener, mux *ChanMux, pool *chanPool, idle time.Duration) (err error) {
	c, aerr := ln.Accept()
	_ = c
	_ = aerr
	if aerr != nil {
		return aerr
	}
	serveChanConn(c, mux, pool, idle)
	return nil
}

func serveChanConn(c net.Conn, mux *ChanMux, pool *chanPool, idle time.Duration) {
	br := bufio.NewReader(c)
	_ = br
	bw := bufio.NewWriter(c)
	_ = bw
	keep := true
	_ = keep
	for keep {
		keep = chanHandleOne(c, br, bw, mux, pool, idle)
		bw.Flush()

		runtime.SovDrainCompactions(chanSovDrainBudget)
	}
	c.Close()
}

func chanHandleOne(c net.Conn, br *bufio.Reader, bw *bufio.Writer, mux *ChanMux, pool *chanPool, idle time.Duration) (keep bool) {
	return chanHandleInner(c, br, bw, mux, pool, idle)
}

func chanHandleInner(c net.Conn, br *bufio.Reader, bw *bufio.Writer, mux *ChanMux, pool *chanPool, idle time.Duration) (keep bool) {
	if idle > 0 {
		c.SetReadDeadline(func() time.Time {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.Add(idle)
		}())
	}
	req, rerr := readRequest(br)
	_ = req
	_ = rerr
	if rerr != nil {
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			return false
		}

		chanWritePlain(bw, StatusBadRequest)
		return false
	}
	if idle > 0 {
		c.SetWriteDeadline(func() time.Time {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.Add(idle)
		}())
	}
	id, h := mux.Match(req.URL.Path)
	_ = id
	_ = h
	if h == nil {
		chanWritePlain(bw, StatusNotFound)
		return false
	}
	return chanServeRequest(bw, req, id, h, pool)
}

func chanWritePlain(bw *bufio.Writer, status int32) {
	bw.WriteString(moxierun.Lit("HTTP/1.1 "))
	bw.WriteString(strconv.Itoa(status))
	bw.WriteByte(' ')
	bw.Write(StatusText(status))
	bw.WriteString(moxierun.Lit("\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"))
}

var errChanNoRoute error

func chanReportAbort(cause error) {
	fmt.Fprintf(os.Stderr, moxierun.Lit("http: channel handler aborted: %v\n"), cause)
}

//mxtogo:generated stringer
func (v Req) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Resp) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v chanRoute) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ChanMux) String() string {
	return string(moxierun.Render(v))
}
