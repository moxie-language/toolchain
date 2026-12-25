package http

import (
	"moxieout/context"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/strconv"
	"moxieout/time"
)

func _socksnoDeadline() (rtime time.Time) { return time.Time{} }

func _socksaLongTimeAgo() (rtime time.Time) { return time.Unix(1, 0) }

func finishSocksConnect(done chan struct {
}, ctxErr *error, errCh chan error) {
	close(done)
	if *ctxErr == nil {
		*ctxErr = <-errCh
	}
}

func (d *socksDialer) connect(ctx context.Context, c net.Conn, address []byte) (_ net.Addr, ctxErr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksDialer).connect called on nil"))
	}
	host, port, err := sockssplitHostPort(address)
	_ = host
	_ = port
	_ = err
	if err != nil {
		return nil, err
	}
	if deadline, ok := ctx.Deadline(); ok && !deadline.IsZero() {
		c.SetDeadline(deadline)
		defer c.SetDeadline(_socksnoDeadline())
	}
	if ctx != context.Background() {
		errCh := make(chan error, 1)
		_ = errCh
		done := make(chan struct {
		}, 1)
		_ = done
		defer finishSocksConnect(done, &ctxErr, errCh)
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-ctx.Done():
					c.SetDeadline(_socksaLongTimeAgo())
					errCh <- ctx.Err()
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-done:
							errCh <- nil
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							select {
							case <-ctx.Done():
								c.SetDeadline(_socksaLongTimeAgo())
								errCh <- ctx.Err()
							case <-done:
								errCh <- nil
							}
						}
					}
				}
			}
		}

	}
	b := make([]byte, 0, 6+int32(len(host)))
	_ = b
	b = moxierun.Push(b, socksVersion5)
	if int32(len(d.AuthMethods)) == 0 || d.Authenticate == nil {
		b = moxierun.Push(b, 1, byte(socksAuthMethodNotRequired))
	} else {
		ams := d.AuthMethods
		_ = ams
		if int32(len(ams)) > 255 {
			return nil, errors.New(moxierun.Lit("too many authentication methods"))
		}
		b = moxierun.Push(b, byte(int32(len(ams))))
		for _, a2 := range ams {
			_ = a2
			b = moxierun.Push(b, byte(a2))
		}
	}
	if _, ctxErr = c.Write(b); ctxErr != nil {
		return
	}
	if _, ctxErr = io.ReadFullIntoN(c, b, 0, 2); ctxErr != nil {
		return
	}
	if b[0] != socksVersion5 {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("unexpected protocol version "), []byte(strconv.Itoa(int32(b[0])))))
	}
	am := socksAuthMethod(b[1])
	_ = am
	if am == socksAuthMethodNoAcceptableMethods {
		return nil, errors.New(moxierun.Lit("no acceptable authentication methods"))
	}
	if d.Authenticate != nil {
		if ctxErr = d.Authenticate.authenticate(ctx, c, am); ctxErr != nil {
			return
		}
	}
	b = moxierun.Resize(b, 0)
	b = moxierun.Push(b, socksVersion5, byte(d.cmd), 0)
	if ip := net.ParseIP([]byte(host)); !moxierun.BytesEqual(ip, nil) {
		if ip4 := ip.To4(); !moxierun.BytesEqual(ip4, nil) {
			b = moxierun.Push(b, socksAddrTypeIPv4)
			b = moxierun.Push(b, []byte(ip4)...)
		} else if ip6 := ip.To16(); !moxierun.BytesEqual(ip6, nil) {
			b = moxierun.Push(b, socksAddrTypeIPv6)
			b = moxierun.Push(b, []byte(ip6)...)
		} else {
			return nil, errors.New(moxierun.Lit("unknown address type"))
		}
	} else {
		if int32(len(host)) > 255 {
			return nil, errors.New(moxierun.Lit("FQDN too long"))
		}
		b = moxierun.Push(b, socksAddrTypeFQDN)
		b = moxierun.Push(b, byte(int32(len(host))))
		b = moxierun.Push(b, []byte(host)...)
	}
	b = moxierun.Push(b, byte(port>>8), byte(port))
	if _, ctxErr = c.Write(b); ctxErr != nil {
		return
	}
	if _, ctxErr = io.ReadFullIntoN(c, b, 0, 4); ctxErr != nil {
		return
	}
	if b[0] != socksVersion5 {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("unexpected protocol version "), []byte(strconv.Itoa(int32(b[0])))))
	}
	if cmdErr := socksReply(b[1]); cmdErr != socksStatusSucceeded {
		return nil, errors.New(moxierun.Concat(moxierun.Lit("unknown error "), []byte(cmdErr.String())))
	}
	if b[2] != 0 {
		return nil, errors.New(moxierun.Lit("non-zero reserved field"))
	}
	var l int32 = 2
	_ = l
	var a socksAddr
	_ = a
	switch b[3] {
	case socksAddrTypeIPv4:
		l += net.IPv4len
		a.IP = make([]byte, net.IPv4len)
	case socksAddrTypeIPv6:
		l += net.IPv6len
		a.IP = make([]byte, net.IPv6len)
	case socksAddrTypeFQDN:
		if _, er2 := io.ReadFullIntoN(c, b, 0, 1); er2 != nil {
			return nil, er2
		}
		l += int32(b[0])
	default:
		return nil, errors.New(moxierun.Concat(moxierun.Lit("unknown address type "), []byte(strconv.Itoa(int32(b[3])))))
	}
	if int32(cap(b)) < l {
		b = make([]byte, l)
	} else {
		b = moxierun.Resize(b, l)
	}
	if _, ctxErr = io.ReadFull(c, b); ctxErr != nil {
		return
	}
	if !moxierun.BytesEqual(a.IP, nil) {
		copy(a.IP, b)
	} else {
		a.Name = moxierun.Reslice(b, int32(0), int32(int32(len(b))-2))
	}
	a.Port = int32(b[int32(len(b))-2])<<8 | int32(b[int32(len(b))-1])
	return &a, nil
}

func sockssplitHostPort(address []byte) (rs []byte, rn int32, rerr error) {
	host, port, err := net.SplitHostPort([]byte(address))
	_ = host
	_ = port
	_ = err
	if err != nil {
		return moxierun.Lit(""), 0, err
	}
	portnum, err := strconv.Atoi(port)
	_ = portnum
	_ = err
	if err != nil {
		return moxierun.Lit(""), 0, err
	}
	if 1 > portnum || portnum > 0xffff {
		return moxierun.Lit(""), 0, errors.New(moxierun.Concat(moxierun.Lit("port number out of range "), []byte(port)))
	}
	return []byte(host), portnum, nil
}

type socksCommand int32

func (cmd socksCommand) String() (rs string) {
	switch cmd {
	case socksCmdConnect:
		return string(moxierun.Lit("socks connect"))
	case sockscmdBind:
		return string(moxierun.Lit("socks bind"))
	default:
		return string(moxierun.Concat(moxierun.Lit("socks "), []byte(strconv.Itoa(int32(cmd)))))
	}
	panic("moxie: unreachable")
}

type socksAuthMethod int32

type socksReply int32

func (code socksReply) String() (rs string) {
	switch code {
	case socksStatusSucceeded:
		return string(moxierun.Lit("succeeded"))
	case 0x01:
		return string(moxierun.Lit("general SOCKS server failure"))
	case 0x02:
		return string(moxierun.Lit("connection not allowed by ruleset"))
	case 0x03:
		return string(moxierun.Lit("network unreachable"))
	case 0x04:
		return string(moxierun.Lit("host unreachable"))
	case 0x05:
		return string(moxierun.Lit("connection refused"))
	case 0x06:
		return string(moxierun.Lit("TTL expired"))
	case 0x07:
		return string(moxierun.Lit("command not supported"))
	case 0x08:
		return string(moxierun.Lit("address type not supported"))
	default:
		return string(moxierun.Concat(moxierun.Lit("unknown code: "), []byte(strconv.Itoa(int32(code)))))
	}
	panic("moxie: unreachable")
}

var socksVersion5 byte = 0x05

var socksAddrTypeIPv4 byte = 0x01

var socksAddrTypeFQDN byte = 0x03

var socksAddrTypeIPv6 byte = 0x04

var socksCmdConnect socksCommand = 0x01

var sockscmdBind socksCommand = 0x02

var socksAuthMethodNotRequired socksAuthMethod = 0x00

var socksAuthMethodUsernamePassword socksAuthMethod = 0x02

var socksAuthMethodNoAcceptableMethods socksAuthMethod = 0xff

var socksStatusSucceeded socksReply = 0x00

type socksAddr struct {
	Name []byte
	IP   net.IP
	Port int32
}

func (a *socksAddr) Network() (rb []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksAddr).Network called on nil"))
	}
	return moxierun.Lit("socks")
}

func (a *socksAddr) String() (rs string) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksAddr).String called on nil"))
	}
	if a == nil {
		return string(moxierun.Lit("<nil>"))
	}
	port := strconv.Itoa(a.Port)
	_ = port
	if moxierun.BytesEqual(a.IP, nil) {
		return string(net.JoinHostPort([]byte(a.Name), port))
	}
	return string(net.JoinHostPort([]byte(a.IP.String()), port))
}

type socksConn struct {
	net.Conn
	boundAddr net.Addr
}

func (c *socksConn) BoundAddr() (raddr net.Addr) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksConn).BoundAddr called on nil"))
	}
	if c == nil {
		return nil
	}
	return c.boundAddr
}

type socksDialer struct {
	cmd          socksCommand
	proxyNetwork []byte
	proxyAddress []byte
	ProxyDial    func(context.Context, []byte, []byte) (net.Conn, error)
	AuthMethods  []socksAuthMethod
	Authenticate socksAuthenticator
}

type socksAuthenticator interface {
	authenticate(ctx context.Context, rw io.ReadWriter, method socksAuthMethod) error
}

func (d *socksDialer) DialContext(ctx context.Context, network []byte, address []byte) (rconn net.Conn, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksDialer).DialContext called on nil"))
	}
	if er3 := d.validateTarget(network, address); er3 != nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: er3}
	}
	if ctx == nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: errors.New(moxierun.Lit("nil context"))}
	}
	var err error
	_ = err
	var c net.Conn
	_ = c
	if d.ProxyDial != nil {
		c, err = d.ProxyDial(ctx, []byte(d.proxyNetwork), []byte(d.proxyAddress))
	} else {
		var dd net.Dialer
		_ = dd
		c, err = dd.DialContext(ctx, []byte(d.proxyNetwork), []byte(d.proxyAddress))
	}
	if err != nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: err}
	}
	a, err := d.connect(ctx, c, address)
	_ = a
	_ = err
	if err != nil {
		c.Close()
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: err}
	}
	return &socksConn{Conn: c, boundAddr: a}, nil
}

func (d *socksDialer) DialWithConn(ctx context.Context, c net.Conn, network []byte, address []byte) (raddr net.Addr, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksDialer).DialWithConn called on nil"))
	}
	if er4 := d.validateTarget(network, address); er4 != nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: er4}
	}
	if ctx == nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: errors.New(moxierun.Lit("nil context"))}
	}
	a, err := d.connect(ctx, c, address)
	_ = a
	_ = err
	if err != nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: err}
	}
	return moxierun.Clone(a), nil
}

func (d *socksDialer) Dial(network []byte, address []byte) (rconn net.Conn, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksDialer).Dial called on nil"))
	}
	if er5 := d.validateTarget(network, address); er5 != nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: er5}
	}
	var err error
	_ = err
	var c net.Conn
	_ = c
	if d.ProxyDial != nil {
		c, err = d.ProxyDial(context.Background(), []byte(d.proxyNetwork), []byte(d.proxyAddress))
	} else {
		c, err = net.Dial([]byte(d.proxyNetwork), []byte(d.proxyAddress))
	}
	if err != nil {
		proxy, dst, _ := d.pathAddrs(address)
		_ = proxy
		_ = dst
		return nil, &net.OpError{Op: []byte(d.cmd.String()), Net: []byte(network), Source: proxy, Addr: dst, Err: err}
	}
	if _, er6 := d.DialWithConn(context.Background(), c, network, address); er6 != nil {
		c.Close()
		return nil, er6
	}
	return moxierun.Clone(c), nil
}

func (d *socksDialer) validateTarget(network []byte, address []byte) (rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksDialer).validateTarget called on nil"))
	}
	switch {
	case moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp6")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp4")):
	default:
		return errors.New(moxierun.Lit("network not implemented"))
	}
	switch d.cmd {
	case socksCmdConnect, sockscmdBind:
	default:
		return errors.New(moxierun.Lit("command not implemented"))
	}
	return nil
}

func (d *socksDialer) pathAddrs(address []byte) (proxy net.Addr, dst net.Addr, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksDialer).pathAddrs called on nil"))
	}
	for __moxie_i, s := range [][]byte{[]byte(d.proxyAddress), []byte(address)} {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		host, port, er7 := sockssplitHostPort(s)
		_ = host
		_ = port
		_ = er7
		if er7 != nil {
			return nil, nil, er7
		}
		a := &socksAddr{Port: port}
		_ = a
		a.IP = net.ParseIP([]byte(host))
		if moxierun.BytesEqual(a.IP, nil) {
			a.Name = []byte(host)
		}
		if i == 0 {
			proxy = a
		} else {
			dst = a
		}
	}
	return proxy, dst, err
}

func socksNewDialer(network []byte, address []byte) (rsocksDialer *socksDialer) {
	return &socksDialer{proxyNetwork: []byte(network), proxyAddress: []byte(address), cmd: socksCmdConnect}
}

var socksauthUsernamePasswordVersion byte = 0x01

var socksauthStatusSucceeded byte = 0x00

type socksUsernamePassword struct {
	Username []byte
	Password []byte
}

func (up *socksUsernamePassword) authenticate(ctx context.Context, rw io.ReadWriter, auth socksAuthMethod) (rerr error) {
	if up == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*socksUsernamePassword).authenticate called on nil"))
	}
	switch auth {
	case socksAuthMethodNotRequired:
		return nil
	case socksAuthMethodUsernamePassword:
		if int32(len(up.Username)) == 0 || int32(len(up.Username)) > 255 || int32(len(up.Password)) > 255 {
			return errors.New(moxierun.Lit("invalid username/password"))
		}
		b := []byte{socksauthUsernamePasswordVersion}
		b = moxierun.Push(b, byte(int32(len(up.Username))))
		b = moxierun.Push(b, []byte(up.Username)...)
		b = moxierun.Push(b, byte(int32(len(up.Password))))
		b = moxierun.Push(b, []byte(up.Password)...)

		if _, err := rw.Write(b); err != nil {
			return err
		}
		if _, err := io.ReadFullIntoN(rw, b, 0, 2); err != nil {
			return err
		}
		if b[0] != socksauthUsernamePasswordVersion {
			return errors.New(moxierun.Lit("invalid username/password version"))
		}
		if b[1] != socksauthStatusSucceeded {
			return errors.New(moxierun.Lit("username/password authentication failed"))
		}
		return nil
	}
	return errors.New(moxierun.Concat(moxierun.Lit("unsupported authentication method "), []byte(strconv.Itoa(int32(auth)))))
}

//mxtogo:generated stringer
func (v socksConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v socksDialer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v socksUsernamePassword) String() string {
	return string(moxierun.Render(v))
}
