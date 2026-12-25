package httptrace

import (
	"moxieout/crypto/tls"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/textproto"
	"moxieout/time"
)

type ClientTrace struct {
	prev                 *ClientTrace
	GetConn              func(hostPort []byte, ct *ClientTrace)
	GotConn              func(info GotConnInfo, ct *ClientTrace)
	PutIdleConn          func(err error, ct *ClientTrace)
	GotFirstResponseByte func(ct *ClientTrace)
	Got100Continue       func(ct *ClientTrace)
	Got1xxResponse       func(code int32, header textproto.MIMEHeader, ct *ClientTrace) error
	DNSStart             func(info DNSStartInfo, ct *ClientTrace)
	DNSDone              func(info DNSDoneInfo, ct *ClientTrace)
	ConnectStart         func(network []byte, addr []byte, ct *ClientTrace)
	ConnectDone          func(network []byte, addr []byte, err error, ct *ClientTrace)
	TLSHandshakeStart    func(ct *ClientTrace)
	TLSHandshakeDone     func(state tls.ConnectionState, err error, ct *ClientTrace)
	WroteHeaderField     func(key []byte, value [][]byte, ct *ClientTrace)
	WroteHeaders         func(ct *ClientTrace)
	Wait100Continue      func(ct *ClientTrace)
	WroteRequest         func(info WroteRequestInfo, ct *ClientTrace)
}

type WroteRequestInfo struct {
	Err error
}

func (t *ClientTrace) Compose(old *ClientTrace) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httptrace.(*ClientTrace).Compose called on nil"))
	}
	if old == nil {
		return
	}

	t.prev = old
}

func GetConn(t *ClientTrace, hostPort []byte) {
	for c := t; c != nil; c = c.prev {
		if c.GetConn != nil {
			c.GetConn([]byte(hostPort), c)
		}
	}
}

func GotConn(t *ClientTrace, info GotConnInfo) {
	for c := t; c != nil; c = c.prev {
		if c.GotConn != nil {
			c.GotConn(info, c)
		}
	}
}

func PutIdleConn(t *ClientTrace, err error) {
	for c := t; c != nil; c = c.prev {
		if c.PutIdleConn != nil {
			c.PutIdleConn(err, c)
		}
	}
}

func GotFirstResponseByte(t *ClientTrace) {
	for c := t; c != nil; c = c.prev {
		if c.GotFirstResponseByte != nil {
			c.GotFirstResponseByte(c)
		}
	}
}

func Got100Continue(t *ClientTrace) {
	for c := t; c != nil; c = c.prev {
		if c.Got100Continue != nil {
			c.Got100Continue(c)
		}
	}
}

func HasGot1xxResponse(t *ClientTrace) (ok bool) {
	for c := t; c != nil; c = c.prev {
		if c.Got1xxResponse != nil {
			return true
		}
	}
	return false
}

func Got1xxResponse(t *ClientTrace, code int32, header textproto.MIMEHeader) (err error) {
	for c := t; c != nil; c = c.prev {
		if c.Got1xxResponse != nil {
			if e := c.Got1xxResponse(code, header, c); e != nil {
				return e
			}
		}
	}
	return nil
}

func DNSStart(t *ClientTrace, info DNSStartInfo) {
	for c := t; c != nil; c = c.prev {
		if c.DNSStart != nil {
			c.DNSStart(info, c)
		}
	}
}

func DNSDone(t *ClientTrace, info DNSDoneInfo) {
	for c := t; c != nil; c = c.prev {
		if c.DNSDone != nil {
			c.DNSDone(info, c)
		}
	}
}

func ConnectStart(t *ClientTrace, network []byte, addr []byte) {
	for c := t; c != nil; c = c.prev {
		if c.ConnectStart != nil {
			c.ConnectStart(network, addr, c)
		}
	}
}

func ConnectDone(t *ClientTrace, network []byte, addr []byte, err error) {
	for c := t; c != nil; c = c.prev {
		if c.ConnectDone != nil {
			c.ConnectDone(network, addr, err, c)
		}
	}
}

func TLSHandshakeStart(t *ClientTrace) {
	for c := t; c != nil; c = c.prev {
		if c.TLSHandshakeStart != nil {
			c.TLSHandshakeStart(c)
		}
	}
}

func TLSHandshakeDone(t *ClientTrace, state tls.ConnectionState, err error) {
	for c := t; c != nil; c = c.prev {
		if c.TLSHandshakeDone != nil {
			c.TLSHandshakeDone(state, err, c)
		}
	}
}

func WroteHeaderField(t *ClientTrace, key []byte, value [][]byte) {
	for c := t; c != nil; c = c.prev {
		if c.WroteHeaderField != nil {
			c.WroteHeaderField([]byte(key), value, c)
		}
	}
}

func WroteHeaders(t *ClientTrace) {
	for c := t; c != nil; c = c.prev {
		if c.WroteHeaders != nil {
			c.WroteHeaders(c)
		}
	}
}

func Wait100Continue(t *ClientTrace) {
	for c := t; c != nil; c = c.prev {
		if c.Wait100Continue != nil {
			c.Wait100Continue(c)
		}
	}
}

func WroteRequest(t *ClientTrace, info WroteRequestInfo) {
	for c := t; c != nil; c = c.prev {
		if c.WroteRequest != nil {
			c.WroteRequest(info, c)
		}
	}
}

type DNSStartInfo struct {
	Host []byte
}

type DNSDoneInfo struct {
	Addrs     []net.IPAddr
	Err       error
	Coalesced bool
}

type GotConnInfo struct {
	Conn     net.Conn
	Reused   bool
	WasIdle  bool
	IdleTime time.Duration
}

//mxtogo:generated stringer
func (v ClientTrace) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v WroteRequestInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DNSStartInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DNSDoneInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v GotConnInfo) String() string {
	return string(moxierun.Render(v))
}
