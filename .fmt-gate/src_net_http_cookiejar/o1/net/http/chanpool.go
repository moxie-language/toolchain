package http

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

type chanPkgState struct {
	mux       *ChanMux
	buf       []byte
	flight    int32
	flightMax int32
}

var chanPkg = &chanPkgState{}

func chanRouteHandler(id int32) (h ChanHandler) {
	if chanPkg.mux == nil || id < 0 || id >= int32(int32(len(chanPkg.mux.routes))) {
		return nil
	}
	return chanPkg.mux.routes[id].h
}

var chanSlotCount = int32(4)

var chanSlotBytes = int32(64 << 10)

var chanSlotFrame = int32(32)

func chanSlotBase(i int32) (off int32) { return i * chanSlotBytes }

func chanSlotPutI32(b []byte, off int32, v int32) {
	b[off] = byte(v)
	b[off+1] = byte(v >> 8)
	b[off+2] = byte(v >> 16)
	b[off+3] = byte(v >> 24)
}

func chanSlotGetI32(b []byte, off int32) (v int32) {
	return int32(b[off]) | int32(b[off+1])<<8 | int32(b[off+2])<<16 | int32(b[off+3])<<24
}

func chanSlotPutRaw(b []byte, off int32, s []byte) (next int32) {
	n := int32(int32(len(s)))
	_ = n
	chanSlotPutI32(b, off, n)
	off = off + 4
	for i := int32(0); i < n; i++ {
		b[off+i] = s[i]
	}
	return off + n
}

func chanSlotGetRaw(b []byte, off int32) (s []byte, next int32) {
	n := chanSlotGetI32(b, off)
	_ = n
	off = off + 4
	s = make([]byte, n)
	for i := int32(0); i < n; i++ {
		s[i] = b[off+i]
	}
	return []byte(s), off + n
}

func chanSlotPutHeaders(b []byte, off int32, h Header) (next int32) {
	off = off
	n := int32(0)
	_ = n
	if h != nil {
		n = int32(int32(len(h)))
	}
	chanSlotPutI32(b, off, n)
	off = off + 4
	for _, k := range moxierun.SortedKeys(h) {
		_ = k
		vv := h[k]
		_ = vv
		off = chanSlotPutRaw(b, off, k)
		chanSlotPutI32(b, off, int32(int32(len(vv))))
		off = off + 4
		for i := int32(0); i < int32(len(vv)); i++ {
			off = chanSlotPutRaw(b, off, vv[i])
		}
	}

	return off
}

func chanSlotGetHeaders(b []byte, off int32) (h Header, next int32) {
	n := chanSlotGetI32(b, off)
	_ = n
	off = off + 4
	if n == 0 {
		return nil, off
	}
	h = Header{}
	for i := int32(0); i < n; i++ {
		var k []byte
		_ = k
		k, off = chanSlotGetRaw(b, off)
		vn := chanSlotGetI32(b, off)
		_ = vn
		off = off + 4
		vv := make([][]byte, vn)
		_ = vv
		for j := int32(0); j < vn; j++ {
			vv[j], off = chanSlotGetRaw(b, off)
		}
		h[string(k)] = vv
	}
	return moxierun.Clone(h), off
}

func chanSlotWindow(base int32) (slot []byte) {
	if base < 0 || base+chanSlotBytes > int32(int32(len(chanPkg.buf))) {
		moxierun.Fatal(moxierun.Lit("chanpool: slot window out of range"))
	}
	p := unsafe.Add(unsafe.Pointer(unsafe.SliceData(chanPkg.buf)), uintptr(base))
	_ = p
	return []byte(unsafe.Slice((*byte)(p), chanSlotBytes))
}

func chanSlotPutReq(slot []byte, routeID int32, rq *Req) (n int32) {
	off := chanSlotFrame
	_ = off
	off = chanSlotPutRaw(slot, off, rq.Method)
	off = chanSlotPutRaw(slot, off, rq.Path)
	off = chanSlotPutRaw(slot, off, rq.Proto)
	off = chanSlotPutRaw(slot, off, rq.Body)
	off = chanSlotPutHeaders(slot, off, rq.Headers)
	if off > int32(int32(len(slot))) {
		moxierun.Fatal(moxierun.Lit("chanpool: request frame exceeds the slot"))
	}
	chanSlotPutI32(slot, 0, off)
	chanSlotPutI32(slot, 4, 0)
	chanSlotPutI32(slot, 8, routeID)
	return off
}

func chanSlotGetReq(slot []byte) (routeID int32, rq *Req, ok bool) {
	n := chanSlotGetI32(slot, 0)
	_ = n
	if n <= chanSlotFrame || n > int32(int32(len(slot))) {
		return -1, nil, false
	}
	routeID = chanSlotGetI32(slot, 8)
	off := chanSlotFrame
	_ = off
	rq = &Req{}
	rq.Method, off = chanSlotGetRaw(slot, off)
	rq.Path, off = chanSlotGetRaw(slot, off)
	rq.Proto, off = chanSlotGetRaw(slot, off)
	rq.Body, off = chanSlotGetRaw(slot, off)
	rq.Headers, off = chanSlotGetHeaders(slot, off)
	return routeID, rq, true
}

func chanSlotPutResp(slot []byte, resp *Resp) (n int32) {
	off := chanSlotFrame
	_ = off
	off = chanSlotPutRaw(slot, off, resp.Body)
	off = chanSlotPutHeaders(slot, off, resp.Headers)
	if off > int32(int32(len(slot))) {
		moxierun.Fatal(moxierun.Lit("chanpool: response frame exceeds the slot"))
	}
	chanSlotPutI32(slot, 0, off)
	chanSlotPutI32(slot, 4, resp.Status)
	chanSlotPutI32(slot, 8, 0)
	return off
}

func chanSlotPutAbort(slot []byte, reason []byte) (n int32) {
	off := chanSlotFrame
	_ = off
	off = chanSlotPutRaw(slot, off, reason)
	chanSlotPutI32(slot, 0, off)
	chanSlotPutI32(slot, 4, 0)
	chanSlotPutI32(slot, 8, -1)
	return off
}

func chanSlotGetResp(slot []byte) (resp *Resp, ok bool) {
	n := chanSlotGetI32(slot, 0)
	_ = n
	if n <= chanSlotFrame || n > int32(int32(len(slot))) {
		return nil, false
	}
	status := chanSlotGetI32(slot, 4)
	_ = status
	off := chanSlotFrame
	_ = off
	if status == 0 && chanSlotGetI32(slot, 8) == -1 {
		reason, _ := chanSlotGetRaw(slot, off)
		_ = reason
		chanReportAbort(errors.New(reason))
		return nil, false
	}
	resp = &Resp{}
	resp.Status = status
	resp.Body, off = chanSlotGetRaw(slot, off)
	resp.Headers, off = chanSlotGetHeaders(slot, off)
	return resp, true
}

func chanWorkerLoop(jobs chan int32, results chan int32, slotPtr uintptr, muxPtr uintptr, closed chan struct {
}) {

	chanPkg.buf = unsafe.Slice((*byte)(unsafe.Pointer(slotPtr)), chanSlotCount*chanSlotBytes)
	chanPkg.mux = (*ChanMux)(unsafe.Pointer(muxPtr))

	for {
		if !chanWorkerStep(jobs, results, closed) {
			break
		}

		runtime.SovDrainCompactions(chanSovDrainBudget)
	}
	return
}

func chanWorkerStep(jobs chan int32, results chan int32, closed chan struct {
}) (keep bool) {

	var i int32
	_ = i
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-closed:
				return false
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case j := <-jobs:
						i = j
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case <-closed:
							return false
						case j := <-jobs:
							i = j
						}
					}
				}
			}
		}
	}

	if i < 0 {
		return false
	}
	if i >= chanSlotCount {
		moxierun.Fatal(moxierun.Lit("chanpool: slot index out of range"))
	}
	slot := chanSlotWindow(chanSlotBase(i))
	_ = slot
	routeID, rq, ok := chanSlotGetReq(slot)
	_ = routeID
	_ = rq
	_ = ok
	h := chanRouteHandler(routeID)
	_ = h
	var resp *Resp
	_ = resp
	if ok && h != nil {
		resp = h.Handle(rq)
	}
	if resp == nil {
		chanSlotPutAbort(slot, moxierun.Lit("http: channel handler: no route"))
	} else {
		chanSlotPutResp(slot, resp)
	}

	results <- i
	return true
}

type chanPool struct {
	mux      *ChanMux
	jobs     []chan int32
	results  []chan int32
	breakers []chan struct {
	}
	next int32
}

func (p *chanPool) closeBreakers() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*chanPool).closeBreakers called on nil"))
	}
	if p == nil {
		return
	}
	for i := int32(0); i < int32(int32(len(p.breakers))); i++ {
		close(p.breakers[i])
	}
	p.breakers = nil
}

func (p *chanPool) pick() (i int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*chanPool).pick called on nil"))
	}
	i = p.next % int32(int32(len(p.jobs)))
	p.next = p.next + 1
	return i
}

func (p *chanPool) call(routeID int32, rq *Req) (resp *Resp) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*chanPool).call called on nil"))
	}
	i := p.pick()
	_ = i
	chanPkg.flight++
	if chanPkg.flight > chanPkg.flightMax {
		chanPkg.flightMax = chanPkg.flight
	}
	slot := chanSlotWindow(chanSlotBase(i))
	_ = slot
	chanSlotPutReq(slot, routeID, rq)
	p.jobs[i] <- i
	j := <-p.results[i]
	_ = j
	if j < 0 || j >= chanSlotCount {
		moxierun.Fatal(moxierun.Lit("chanpool: slot index out of range"))
	}
	out := chanSlotWindow(chanSlotBase(j))
	_ = out
	resp, _ = chanSlotGetResp(out)
	chanPkg.flight--
	return resp
}

func chanSlotPrefault() {
	if int32(len(chanPkg.buf)) == 0 {
		return
	}
	var page int32 = 4096
	_ = page
	for off := int32(0); off < int32(len(chanPkg.buf)); off = off + page {
		chanPkg.buf[off] = 0
	}
}

func ChanSlotMaxInFlight() (n int32) { return chanPkg.flightMax }

func ChanSlotCommittedBytes() (n int32) { return chanSlotCount * chanSlotBytes }

//mxtogo:generated stringer
func (v chanPkgState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v chanPool) String() string {
	return string(moxierun.Render(v))
}
