package net

import (
	"moxieout/context"
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
	"moxieout/syscall"
	"moxieout/time"
)

var defaultTCPKeepAliveIdle = 15 * time.Second

var defaultTCPKeepAliveInterval = 15 * time.Second

var defaultTCPKeepAliveCount int32 = 9

var defaultMPTCPEnabledListen = true

var defaultMPTCPEnabledDial = false

type mptcpStatusDial uint8

const (
	mptcpUseDefaultDial mptcpStatusDial = 0
	mptcpEnabledDial                    = mptcpStatusDial(1)
	mptcpDisabledDial                   = mptcpStatusDial(2)
)

func (m mptcpStatusDial) get() (rok bool) {
	switch m {
	case mptcpEnabledDial:
		return true
	case mptcpDisabledDial:
		return false
	}
	return defaultMPTCPEnabledDial
}

func (m mptcpStatusDial) set(use bool) {
	if use {
		m = mptcpEnabledDial
	} else {
		m = mptcpDisabledDial
	}
}

type mptcpStatusListen uint8

const (
	mptcpUseDefaultListen mptcpStatusListen = 0
	mptcpEnabledListen                      = mptcpStatusListen(1)
	mptcpDisabledListen                     = mptcpStatusListen(2)
)

func (m mptcpStatusListen) get() (rok bool) {
	switch m {
	case mptcpEnabledListen:
		return true
	case mptcpDisabledListen:
		return false
	}
	return defaultMPTCPEnabledListen
}

func (m mptcpStatusListen) set(use bool) {
	if use {
		m = mptcpEnabledListen
	} else {
		m = mptcpDisabledListen
	}
}

type Dialer struct {
	Timeout         time.Duration
	Deadline        time.Time
	LocalAddr       Addr
	DualStack       bool
	FallbackDelay   time.Duration
	KeepAlive       time.Duration
	KeepAliveConfig KeepAliveConfig
	Resolver        *Resolver
	Cancel          <-chan struct {
	}
	ControlContext func(ctx context.Context, network []byte, address []byte, c syscall.RawConn) error
	mptcpStatus    mptcpStatusDial
}

func (d *Dialer) dualStack() (rok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).dualStack called on nil"))
	}
	return d.FallbackDelay >= 0
}

func minNonzeroTime(a time.Time, b time.Time) (rtime time.Time) {
	if a.IsZero() {
		return b
	}
	if b.IsZero() || a.Before(b) {
		return a
	}
	return b
}

func (d *Dialer) deadline(ctx context.Context, now time.Time) (earliest time.Time) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).deadline called on nil"))
	}
	if d.Timeout != 0 {

		earliest = now.Add(d.Timeout)
	}
	if d1, ok := ctx.Deadline(); ok {
		earliest = minNonzeroTime(earliest, d1)
	}
	return minNonzeroTime(earliest, d.Deadline)
}

func (d *Dialer) resolver() (rresolver *Resolver) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).resolver called on nil"))
	}
	if d.Resolver != nil {
		return d.Resolver
	}
	return DefaultResolver()
}

func partialDeadline(now time.Time, deadline time.Time, addrsRemaining int32) (rtime time.Time, rerr error) {
	if deadline.IsZero() {
		return deadline, nil
	}
	timeRemaining := deadline.Sub(now)
	_ = timeRemaining
	if timeRemaining <= 0 {
		return time.Time{}, errTimeout()
	}

	timeout1 := timeRemaining / time.Duration(addrsRemaining)
	_ = timeout1

	var saneMinimum = 2 * time.Second
	_ = saneMinimum
	if timeout1 < saneMinimum {
		if timeRemaining < saneMinimum {
			timeout1 = timeRemaining
		} else {
			timeout1 = saneMinimum
		}
	}
	return now.Add(timeout1), nil
}

func (d *Dialer) fallbackDelay() (rduration time.Duration) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).fallbackDelay called on nil"))
	}
	if d.FallbackDelay > 0 {
		return d.FallbackDelay
	} else {
		return 300 * time.Millisecond
	}
	panic("moxie: unreachable")
}

func parseNetwork(ctx context.Context, network []byte, needsProto bool) (afnet []byte, proto int32, err error) {
	i2 := bytealg.LastIndexByteString([]byte(network), ':')
	_ = i2
	if i2 < 0 {

		switch {
		case moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp6")):
		case moxierun.BytesEqual([]byte(network), moxierun.Lit("udp")), moxierun.BytesEqual([]byte(network), moxierun.Lit("udp4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("udp6")):
		case moxierun.BytesEqual([]byte(network), moxierun.Lit("ip")), moxierun.BytesEqual([]byte(network), moxierun.Lit("ip4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("ip6")):
			if needsProto {
				return moxierun.Lit(""), 0, func() error {
					__moxie_iface := UnknownNetworkError(network)
					return &__moxie_iface
				}()
			}
		case moxierun.BytesEqual([]byte(network), moxierun.Lit("unix")), moxierun.BytesEqual([]byte(network), moxierun.Lit("unixgram")), moxierun.BytesEqual([]byte(network), moxierun.Lit("unixpacket")):
		default:
			return moxierun.Lit(""), 0, func() error {
				__moxie_iface := UnknownNetworkError(network)
				return &__moxie_iface
			}()
		}
		return []byte(network), 0, nil
	}
	afnet = []byte(network[:i2])
	switch {
	case moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip4")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip6")):
		protostr := []byte(network[i2+1:])
		proto1, i1, ok := dtoi(protostr)
		if !ok || i1 != int32(len(protostr)) {
			proto1, err = lookupProtocol(ctx, protostr)
			if err != nil {
				return moxierun.Lit(""), 0, err
			}
		}
		return []byte(afnet), proto1, nil
	}
	return moxierun.Lit(""), 0, func() error {
		__moxie_iface := UnknownNetworkError(network)
		return &__moxie_iface
	}()
}

func (r *Resolver) resolveAddrList(ctx context.Context, op []byte, network []byte, addr []byte, hint Addr) (raddrList []Addr, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).resolveAddrList called on nil"))
	}
	afnet, _, err3 := parseNetwork(ctx, network, true)
	_ = afnet
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	if moxierun.BytesEqual([]byte(op), moxierun.Lit("dial")) && int32(len(addr)) == 0 {
		return nil, errMissingAddress
	}
	switch {
	case moxierun.BytesEqual([]byte(afnet), moxierun.Lit("unix")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("unixgram")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("unixpacket")):
		addr2, err1 := ResolveUnixAddr(afnet, addr)
		if err1 != nil {
			return nil, err1
		}
		if moxierun.BytesEqual([]byte(op), moxierun.Lit("dial")) && hint != nil && !moxierun.BytesEqual(addr2.Network(), hint.Network()) {
			return nil, &AddrError{Err: moxierun.Lit("mismatched local address type"), Addr: []byte(hint.String())}
		}
		return moxierun.Clone([]Addr{addr2}), nil
	}
	addrs, err2 := r.internetAddrList(ctx, afnet, addr)
	_ = addrs
	_ = err2
	if err2 != nil || !moxierun.BytesEqual([]byte(op), moxierun.Lit("dial")) || hint == nil {
		return moxierun.Clone(addrs), err2
	}
	var (
		tcp      *TCPAddr
		udp      *UDPAddr
		ip       *IPAddr
		wildcard bool
	)
	_ = tcp
	_ = udp
	_ = ip
	_ = wildcard

	switch hintV := hint.(type) {
	case *TCPAddr:
		tcp = hintV
		wildcard = tcp.isWildcard()
	case *UDPAddr:
		udp = hintV
		wildcard = udp.isWildcard()
	case *IPAddr:
		ip = hintV
		wildcard = ip.isWildcard()
	}
	naddrs := moxierun.Resize(addrs, 0)
	_ = naddrs
	for _, addr3 := range addrs {
		_ = addr3
		if !moxierun.BytesEqual(addr3.Network(), hint.Network()) {
			return nil, &AddrError{Err: moxierun.Lit("mismatched local address type"), Addr: []byte(hint.String())}
		}
		switch addr1 := addr3.(type) {
		case *TCPAddr:
			if !wildcard && !addr1.isWildcard() && !ipMatchAddrFamily(addr1.IP, tcp.IP) {
				continue
			}
			naddrs = moxierun.Push(naddrs, Addr(addr1))
		case *UDPAddr:
			if !wildcard && !addr1.isWildcard() && !ipMatchAddrFamily(addr1.IP, udp.IP) {
				continue
			}
			naddrs = moxierun.Push(naddrs, Addr(addr1))
		case *IPAddr:
			if !wildcard && !addr1.isWildcard() && !ipMatchAddrFamily(addr1.IP, ip.IP) {
				continue
			}
			naddrs = moxierun.Push(naddrs, Addr(addr1))
		}
	}
	if int32(len(naddrs)) == 0 {
		return nil, &AddrError{Err: []byte(errNoSuitableAddress.Error()), Addr: []byte(hint.String())}
	}
	return moxierun.Clone(naddrs), nil
}

func (d *Dialer) MultipathTCP() (rok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).MultipathTCP called on nil"))
	}
	return d.mptcpStatus.get()
}

func (d *Dialer) SetMultipathTCP(use bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).SetMultipathTCP called on nil"))
	}
	d.mptcpStatus.set(use)
}

func Dial(network []byte, address []byte) (rconn Conn, rerr error) {
	var d Dialer
	_ = d
	return d.Dial(network, address)
}

func DialTimeout(network []byte, address []byte, timeout time.Duration) (rconn Conn, rerr error) {
	d := Dialer{Timeout: timeout}
	_ = d
	return d.Dial(network, address)
}

type sysDialer struct {
	Dialer
	network []byte
	address []byte
}

func (d *Dialer) Dial(network []byte, address []byte) (rconn Conn, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).Dial called on nil"))
	}
	return d.DialContext(context.Background(), network, address)
}

func (d *Dialer) DialContext(ctx context.Context, network []byte, address []byte) (rconn Conn, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Dialer).DialContext called on nil"))
	}
	if ctx == nil {
		moxierun.Fatal(moxierun.Lit("nil context"))
	}
	deadline := d.deadline(ctx, time.Now())
	_ = deadline
	if !deadline.IsZero() {
		if d1, ok := ctx.Deadline(); !ok || deadline.Before(d1) {
			subCtx, cancel := context.WithDeadline(ctx, deadline)
			_ = subCtx
			_ = cancel
			defer cancel.Cancel()
			ctx = subCtx
		}
	}
	if oldCancel := d.Cancel; oldCancel != nil {
		subCtx, cancel := context.WithCancel(ctx)
		_ = subCtx
		_ = cancel
		defer cancel.Cancel()
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-oldCancel:
					cancel.Cancel()
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
					}
				}
			}
		}

		ctx = subCtx
	}

	addrs, err := func() ([]Addr, error) {
		__moxie_recv := d.resolver()
		_ = __moxie_recv
		return __moxie_recv.resolveAddrList(ctx, moxierun.Lit("dial"), network, address, d.LocalAddr)
	}()
	_ = addrs
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: []byte(network), Source: nil, Addr: nil, Err: err}
	}
	sd := &sysDialer{Dialer: *d, network: []byte(network), address: []byte(address)}
	_ = sd
	var primaries, fallbacks []Addr
	_ = primaries
	_ = fallbacks
	if d.dualStack() && moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp")) {
		primaries, fallbacks = addrListPartition(addrs, isIPv4)
	} else {
		primaries = addrs
	}
	return sd.dialParallel(ctx, primaries, fallbacks)
}

func (sd *sysDialer) dialParallel(ctx context.Context, primaries []Addr, fallbacks []Addr) (rconn Conn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialParallel called on nil"))
	}
	c, err := sd.dialSerial(ctx, primaries)
	_ = c
	_ = err
	if err == nil {
		return moxierun.Clone(c), nil
	}
	if int32(len(fallbacks)) == 0 {
		return nil, err
	}
	return sd.dialSerial(ctx, fallbacks)
}

func (sd *sysDialer) dialSerial(ctx context.Context, ras []Addr) (rconn Conn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialSerial called on nil"))
	}
	var firstErr error
	_ = firstErr
	for __moxie_i, ra := range ras {
		_ = __moxie_i
		_ = ra
		var i int32 = int32(__moxie_i)
		_ = i
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-ctx.Done():
					return nil, &OpError{Op: moxierun.Lit("dial"), Net: []byte(sd.network), Source: sd.LocalAddr, Addr: ra, Err: mapErr(ctx.Err())}
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
					}
				}
			}
		}

		dialCtx := ctx
		_ = dialCtx
		if deadline, hasDeadline := ctx.Deadline(); hasDeadline {
			partialDeadline1, err1 := partialDeadline(time.Now(), deadline, int32(len(ras))-i)
			_ = partialDeadline1
			_ = err1
			if err1 != nil {

				if firstErr == nil {
					firstErr = &OpError{Op: moxierun.Lit("dial"), Net: []byte(sd.network), Source: sd.LocalAddr, Addr: ra, Err: err1}
				}
				break
			}
			if partialDeadline1.Before(deadline) {
				var cancel context.CancelFunc
				_ = cancel
				dialCtx, cancel = context.WithDeadline(ctx, partialDeadline1)
				defer cancel.Cancel()
			}
		}
		c, err2 := sd.dialSingle(dialCtx, ra)
		_ = c
		_ = err2
		if err2 == nil {
			return moxierun.Clone(c), nil
		}
		if firstErr == nil {
			firstErr = err2
		}
	}
	if firstErr == nil {
		firstErr = &OpError{Op: moxierun.Lit("dial"), Net: []byte(sd.network), Source: nil, Addr: nil, Err: errMissingAddress}
	}
	return nil, firstErr
}

func (sd *sysDialer) dialSingle(ctx context.Context, ra Addr) (c Conn, err error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialSingle called on nil"))
	}
	la := sd.LocalAddr
	_ = la
	switch raV := ra.(type) {
	case *TCPAddr:
		var tcpLA *TCPAddr
		if okv, okok := la.(*TCPAddr); okok {
			tcpLA = okv
		}
		if sd.MultipathTCP() {
			c, err = sd.dialMPTCP(ctx, tcpLA, raV)
		} else {
			c, err = sd.dialTCP(ctx, tcpLA, raV)
		}
	case *UDPAddr:
		var udpLA *UDPAddr
		if okv, okok := la.(*UDPAddr); okok {
			udpLA = okv
		}
		c, err = sd.dialUDP(ctx, udpLA, raV)
	case *IPAddr:
		var ipLA *IPAddr
		if okv, okok := la.(*IPAddr); okok {
			ipLA = okv
		}
		c, err = sd.dialIP(ctx, ipLA, raV)
	case *UnixAddr:
		var unixLA *UnixAddr
		if okv, okok := la.(*UnixAddr); okok {
			unixLA = okv
		}
		c, err = sd.dialUnix(ctx, unixLA, raV)
	default:
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: []byte(sd.network), Source: la, Addr: raV, Err: &AddrError{Err: moxierun.Lit("unexpected address type"), Addr: []byte(sd.address)}}
	}
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: []byte(sd.network), Source: la, Addr: ra, Err: err}
	}
	return moxierun.Clone(c), nil
}

type ListenConfig struct {
	ControlContext  func(ctx context.Context, network []byte, address []byte, c syscall.RawConn) error
	KeepAlive       time.Duration
	KeepAliveConfig KeepAliveConfig
	mptcpStatus     mptcpStatusListen
}

func (lc *ListenConfig) MultipathTCP() (rok bool) {
	if lc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ListenConfig).MultipathTCP called on nil"))
	}
	return lc.mptcpStatus.get()
}

func (lc *ListenConfig) SetMultipathTCP(use bool) {
	if lc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ListenConfig).SetMultipathTCP called on nil"))
	}
	lc.mptcpStatus.set(use)
}

func (lc *ListenConfig) Listen(ctx context.Context, network []byte, address []byte) (rlistener Listener, rerr error) {
	if lc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ListenConfig).Listen called on nil"))
	}
	addrs, err := func() ([]Addr, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.resolveAddrList(ctx, moxierun.Lit("listen"), network, address, nil)
	}()
	_ = addrs
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: []byte(network), Source: nil, Addr: nil, Err: err}
	}
	sl := &sysListener{ListenConfig: *lc, network: []byte(network), address: []byte(address)}
	_ = sl
	var l Listener
	_ = l
	la := addrListFirst(addrs, isIPv4)
	_ = la
	switch laV := la.(type) {
	case *TCPAddr:
		if sl.MultipathTCP() {
			l, err = sl.listenMPTCP(ctx, laV)
		} else {
			l, err = sl.listenTCP(ctx, laV)
		}
	case *UnixAddr:
		l, err = sl.listenUnix(ctx, laV)
	default:
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: []byte(sl.network), Source: nil, Addr: laV, Err: &AddrError{Err: moxierun.Lit("unexpected address type"), Addr: []byte(address)}}
	}
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: []byte(sl.network), Source: nil, Addr: la, Err: err}
	}
	return moxierun.Clone(l), nil
}

func (lc *ListenConfig) ListenPacket(ctx context.Context, network []byte, address []byte) (rpacketConn PacketConn, rerr error) {
	if lc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ListenConfig).ListenPacket called on nil"))
	}
	addrs, err := func() ([]Addr, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.resolveAddrList(ctx, moxierun.Lit("listen"), network, address, nil)
	}()
	_ = addrs
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: []byte(network), Source: nil, Addr: nil, Err: err}
	}
	sl := &sysListener{ListenConfig: *lc, network: []byte(network), address: []byte(address)}
	_ = sl
	var c PacketConn
	_ = c
	la := addrListFirst(addrs, isIPv4)
	_ = la
	switch laV := la.(type) {
	case *UDPAddr:
		c, err = sl.listenUDP(ctx, laV)
	case *IPAddr:
		c, err = sl.listenIP(ctx, laV)
	case *UnixAddr:
		c, err = sl.listenUnixgram(ctx, laV)
	default:
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: []byte(sl.network), Source: nil, Addr: laV, Err: &AddrError{Err: moxierun.Lit("unexpected address type"), Addr: []byte(address)}}
	}
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: []byte(sl.network), Source: nil, Addr: la, Err: err}
	}
	return moxierun.Clone(c), nil
}

type sysListener struct {
	ListenConfig
	network []byte
	address []byte
}

func Listen(network []byte, address []byte) (rlistener Listener, rerr error) {
	var lc ListenConfig
	_ = lc
	return lc.Listen(context.Background(), network, address)
}

func ListenPacket(network []byte, address []byte) (rpacketConn PacketConn, rerr error) {
	var lc ListenConfig
	_ = lc
	return lc.ListenPacket(context.Background(), network, address)
}

//mxtogo:generated stringer
func (v Dialer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sysDialer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ListenConfig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sysListener) String() string {
	return string(moxierun.Render(v))
}
