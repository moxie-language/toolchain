package socktest

import (
	"moxieout/fmt"
	"moxieout/moxierun"
)

type Switch struct {
	done  bool
	fltab map[FilterType]Filter
	sotab map[int32]Status
	stats map[Cookie]*Stat
}

func (sw *Switch) init() {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).init called on nil"))
	}
	sw.fltab = map[FilterType]Filter{}
	sw.sotab = map[int32]Status{}
	sw.stats = map[Cookie]*Stat{}
}

func (sw *Switch) Stats() (rstat []Stat) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Stats called on nil"))
	}
	var st []Stat
	_ = st
	for _, __moxie_key := range moxierun.SortedKeys(sw.stats) {
		_ = __moxie_key
		s := sw.stats[__moxie_key]
		_ = s
		ns := *s
		_ = ns
		st = moxierun.Push(st, ns)
	}

	return st
}

func (sw *Switch) Sockets() (rsockets map[int32]Status) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Sockets called on nil"))
	}
	tab := map[int32]Status{}
	_ = tab
	for _, i := range moxierun.SortedKeys(sw.sotab) {
		_ = i
		s := sw.sotab[i]
		_ = s
		tab[i] = s
	}
	return tab
}

type Cookie uint64

func (c Cookie) Family() (rn int32) { return int32(c >> 48) }

func (c Cookie) Type() (rn int32) { return int32(c << 16 >> 32) }

func (c Cookie) Protocol() (rn int32) { return int32(c & 0xff) }

func cookie(family int32, sotype int32, proto int32) (rcookie Cookie) {
	return Cookie(family)<<48 | Cookie(sotype)&0xffffffff<<16 | Cookie(proto)&0xff
}

type Status struct {
	Cookie    Cookie
	Err       error
	SocketErr error
}

func (so Status) String() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("(%s, %s, %s): syscallerr=%v socketerr=%v"), familyString(so.Cookie.Family()), typeString(so.Cookie.Type()), protocolString(so.Cookie.Protocol()), so.Err, so.SocketErr))
}

type Stat struct {
	Family        int32
	Type          int32
	Protocol      int32
	Opened        uint64
	Connected     uint64
	Listened      uint64
	Accepted      uint64
	Closed        uint64
	OpenFailed    uint64
	ConnectFailed uint64
	ListenFailed  uint64
	AcceptFailed  uint64
	CloseFailed   uint64
}

func (st Stat) String() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("(%s, %s, %s): opened=%d connected=%d listened=%d accepted=%d closed=%d openfailed=%d connectfailed=%d listenfailed=%d acceptfailed=%d closefailed=%d"), familyString(st.Family), typeString(st.Type), protocolString(st.Protocol), st.Opened, st.Connected, st.Listened, st.Accepted, st.Closed, st.OpenFailed, st.ConnectFailed, st.ListenFailed, st.AcceptFailed, st.CloseFailed))
}

func statsGetLocked(st map[Cookie]*Stat, c Cookie) (rstat *Stat) {
	s, ok := st[c]
	_ = s
	_ = ok
	if !ok {
		s = &Stat{Family: c.Family(), Type: c.Type(), Protocol: c.Protocol()}
		st[c] = s
	}
	return s
}

type FilterType int32

const (
	FilterSocket        FilterType = 0
	FilterConnect                  = FilterType(1)
	FilterListen                   = FilterType(2)
	FilterAccept                   = FilterType(3)
	FilterGetsockoptInt            = FilterType(4)
	FilterClose                    = FilterType(5)
)

type Filter func(*Status) (AfterFilter, error)

func (f *Filter) apply(st *Status) (rafterFilter AfterFilter, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Filter).apply called on nil"))
	}
	if *f == nil {
		return nil, nil
	}
	return (*f)(st)
}

type AfterFilter func(*Status) error

func (f *AfterFilter) apply(st *Status) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*AfterFilter).apply called on nil"))
	}
	if *f == nil {
		return nil
	}
	return (*f)(st)
}

func (sw *Switch) Set(t FilterType, f Filter) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Set called on nil"))
	}
	if !sw.done {
		sw.done = true
		sw.init()
	}
	sw.fltab[t] = f
}

//mxtogo:generated stringer
func (v Switch) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Filter) String() string {
	return string("func(*Status) (AfterFilter, error)")
}

//mxtogo:generated stringer
func (v AfterFilter) String() string {
	return string("func(*Status) error")
}
