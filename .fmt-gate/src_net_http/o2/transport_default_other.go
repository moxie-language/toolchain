package http

import (
	"moxieout/context"
	"moxieout/moxierun"
	"moxieout/net"
)

type dialerDialContext struct {
	dialer *net.Dialer
}

func (d *dialerDialContext) dialContext(ctx context.Context, network []byte, addr []byte) (rconn net.Conn, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*dialerDialContext).dialContext called on nil"))
	}
	return d.dialer.DialContext(ctx, network, addr)
}

func defaultTransportDialContext(dialer *net.Dialer) (rdc DialContextFunc) {
	return &dialerDialContext{dialer: dialer}
}

//mxtogo:generated stringer
func (v dialerDialContext) String() string {
	return string(moxierun.Render(v))
}
