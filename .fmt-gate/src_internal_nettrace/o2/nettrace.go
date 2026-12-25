package nettrace

import (
	"moxieout/moxierun"
	"moxieout/net"
)

type TraceKey struct {
}

type LookupIPAltResolverKey struct {
}

type Trace struct {
	DNSStart     func(name []byte)
	DNSDone      func(netIPs []net.IPAddr, coalesced bool, err error)
	ConnectStart func(network []byte, addr []byte)
	ConnectDone  func(network []byte, addr []byte, err error)
}

//mxtogo:generated stringer
func (v TraceKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LookupIPAltResolverKey) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Trace) String() string {
	return string(moxierun.Render(v))
}
