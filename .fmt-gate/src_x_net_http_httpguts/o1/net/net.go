package net

import (
	"moxieout/context"
	"moxieout/errors"
	"moxieout/internal/poll"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
	"moxieout/time"
)

type Addr interface {
	Network() []byte
	String() string
}

type Conn interface {
	Read(b []byte) (n int32, err error)
	Write(b []byte) (n int32, err error)
	Close() error
	LocalAddr() Addr
	RemoteAddr() Addr
	SetDeadline(t time.Time) error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
}

type conn struct {
	fd *netFD
}

func (c *conn) ok() (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).ok called on nil"))
	}
	return c != nil && c.fd != nil
}

func (c *conn) Read(b []byte) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).Read called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, err := c.fd.Read(b)
	_ = n
	_ = err
	if err != nil && err != io.EOF {
		err = &OpError{Op: moxierun.Lit("read"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, err
}

func (c *conn) Write(b []byte) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).Write called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, err := c.fd.Write(b)
	_ = n
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("write"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, err
}

func (c *conn) Close() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).Close called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	err := c.fd.Close()
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("close"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return err
}

func (c *conn) LocalAddr() (raddr2 Addr) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).LocalAddr called on nil"))
	}
	if !c.ok() {
		return nil
	}
	return c.fd.laddr
}

func (c *conn) RemoteAddr() (raddr2 Addr) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).RemoteAddr called on nil"))
	}
	if !c.ok() {
		return nil
	}
	return c.fd.raddr
}

func (c *conn) SetDeadline(t time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).SetDeadline called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := c.fd.SetDeadline(t); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: nil, Addr: c.fd.laddr, Err: err}
	}
	return nil
}

func (c *conn) SetReadDeadline(t time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).SetReadDeadline called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := c.fd.SetReadDeadline(t); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: nil, Addr: c.fd.laddr, Err: err}
	}
	return nil
}

func (c *conn) SetWriteDeadline(t time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).SetWriteDeadline called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := c.fd.SetWriteDeadline(t); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: nil, Addr: c.fd.laddr, Err: err}
	}
	return nil
}

func (c *conn) SetReadBuffer(bytes int32) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).SetReadBuffer called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := setReadBuffer(c.fd, bytes); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: nil, Addr: c.fd.laddr, Err: err}
	}
	return nil
}

func (c *conn) SetWriteBuffer(bytes int32) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).SetWriteBuffer called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := setWriteBuffer(c.fd, bytes); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: nil, Addr: c.fd.laddr, Err: err}
	}
	return nil
}

func (c *conn) File() (f *os.File, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).File called on nil"))
	}
	f, err = c.fd.dup()
	if err != nil {
		err = &OpError{Op: moxierun.Lit("file"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return f, err
}

type PacketConn interface {
	ReadFrom(p []byte) (n int32, addr Addr, err error)
	WriteTo(p []byte, addr Addr) (n int32, err error)
	Close() error
	LocalAddr() Addr
	SetDeadline(t time.Time) error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
}

type listenerBacklogCacheState struct {
	done bool
	val  int32
}

var listenerBacklogCache = &listenerBacklogCacheState{}

func listenerBacklog() (rn int32) {
	if !listenerBacklogCache.done {
		listenerBacklogCache.done = true
		listenerBacklogCache.val = maxListenerBacklog()
	}
	return listenerBacklogCache.val
}

type Listener interface {
	Accept() (Conn, error)
	Close() error
	Addr() Addr
}

type Error interface {
	error
	Timeout() bool
	Temporary() bool
}

func errCanceled() (rerr error) {
	return func() error {
		__moxie_iface := canceledError{}
		return &__moxie_iface
	}()
}

type canceledError struct {
}

func (x canceledError) Error() (rs string) { return string(moxierun.Lit("operation was canceled")) }

func (x canceledError) String() (rs string) {
	return string(func() string {
		__moxie_recv := canceledError{}
		_ = __moxie_recv
		return __moxie_recv.Error()
	}())
}

func (x canceledError) Is(err error) (rok bool) {
	return err == context.Canceled
}

func mapErr(err error) (rerr error) {
	switch err {
	case context.Canceled:
		return errCanceled()
	case context.DeadlineExceeded():
		return errTimeout()
	default:
		return err
	}
	panic("moxie: unreachable")
}

type OpError struct {
	Op     []byte
	Net    []byte
	Source Addr
	Addr   Addr
	Err    error
}

func (e *OpError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*OpError).Unwrap called on nil"))
	}
	return e.Err
}

func (e *OpError) Error() (rs string) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*OpError).Error called on nil"))
	}
	if e == nil {
		return string(moxierun.Lit("<nil>"))
	}
	s := []byte(e.Op)
	_ = s
	if int32(len(e.Net)) != 0 {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" "), []byte(e.Net)})
	}
	if e.Source != nil {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" "), []byte(e.Source.String())})
	}
	if e.Addr != nil {
		if e.Source != nil {
			s = moxierun.Concat([]byte(s), moxierun.Lit("->"))
		} else {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(e.Addr.String()))
	}
	s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(": "), []byte(e.Err.Error())})
	return string(s)
}

func (e OpError) String() (rs string) { return string(e.Error()) }

func aLongTimeAgo() (rtime time.Time) { return time.Unix(1, 0) }

func noDeadline() (rtime time.Time) { return time.Time{} }

type timeoutIface interface {
	Timeout() bool
}

func (e *OpError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*OpError).Timeout called on nil"))
	}
	if ne, ok3 := e.Err.(*os.SyscallError); ok3 {
		t1, ok1 := ne.Err.(timeoutIface)
		_ = t1
		_ = ok1
		return ok1 && t1.Timeout()
	}
	t2, ok2 := e.Err.(timeoutIface)
	_ = t2
	_ = ok2
	return ok2 && t2.Timeout()
}

type temporary interface {
	Temporary() bool
}

func (e *OpError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*OpError).Temporary called on nil"))
	}

	if moxierun.BytesEqual([]byte(e.Op), moxierun.Lit("accept")) && isConnError(e.Err) {
		return true
	}
	if ne, ok3 := e.Err.(*os.SyscallError); ok3 {
		t1, ok1 := ne.Err.(temporary)
		_ = t1
		_ = ok1
		return ok1 && t1.Temporary()
	}
	t2, ok2 := e.Err.(temporary)
	_ = t2
	_ = ok2
	return ok2 && t2.Temporary()
}

type ParseError struct {
	Type []byte
	Text []byte
}

func (e ParseError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("invalid "), []byte(e.Type), moxierun.Lit(": "), []byte(e.Text)}))
}

func (e ParseError) String() (rs string) { return string(e.Error()) }

func (e *ParseError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ParseError).Timeout called on nil"))
	}
	return false
}

func (e *ParseError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ParseError).Temporary called on nil"))
	}
	return false
}

type AddrError struct {
	Err  []byte
	Addr []byte
}

func (e *AddrError) Error() (rs string) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*AddrError).Error called on nil"))
	}
	if e == nil {
		return string(moxierun.Lit("<nil>"))
	}
	s := []byte(e.Err)
	_ = s
	if int32(len(e.Addr)) != 0 {
		s = moxierun.ConcatN([][]byte{moxierun.Lit("address "), []byte(e.Addr), moxierun.Lit(": "), []byte(s)})
	}
	return string(s)
}

func (e AddrError) String() (rs string) { return string(e.Error()) }

func (e *AddrError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*AddrError).Timeout called on nil"))
	}
	return false
}

func (e *AddrError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*AddrError).Temporary called on nil"))
	}
	return false
}

type UnknownNetworkError []byte

func (e UnknownNetworkError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("unknown network "), []byte(e)))
}

func (e UnknownNetworkError) String() (rs string) { return string(e.Error()) }

func (e UnknownNetworkError) Timeout() (rok bool) { return false }

func (e UnknownNetworkError) Temporary() (rok bool) { return false }

type InvalidAddrError []byte

func (e InvalidAddrError) Error() (rs string) { return string(e) }

func (e InvalidAddrError) String() (rs string) { return string(e.Error()) }

func (e InvalidAddrError) Timeout() (rok bool) { return false }

func (e InvalidAddrError) Temporary() (rok bool) { return false }

func errTimeout() (rerr error) { return &timeoutError{} }

type timeoutError struct {
}

func (e timeoutError) Error() (rs string) { return string(moxierun.Lit("i/o timeout")) }

func (e timeoutError) String() (rs string) { return string(e.Error()) }

func (e timeoutError) Timeout() (rok bool) { return true }

func (e timeoutError) Temporary() (rok bool) { return true }

func (e timeoutError) Is(err error) (rok bool) {
	return err == context.DeadlineExceeded()
}

type DNSConfigError struct {
	Err error
}

func (e *DNSConfigError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*DNSConfigError).Unwrap called on nil"))
	}
	return e.Err
}

func (e DNSConfigError) Error() (rs string) {
	return string(moxierun.Concat(moxierun.Lit("error reading DNS config: "), []byte(e.Err.Error())))
}

func (e DNSConfigError) String() (rs string) { return string(e.Error()) }

func (e *DNSConfigError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*DNSConfigError).Timeout called on nil"))
	}
	return false
}

func (e *DNSConfigError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*DNSConfigError).Temporary called on nil"))
	}
	return false
}

func errNoSuchHost() (rerr error) { return &notFoundError{moxierun.Lit("no such host")} }

func errUnknownPort() (rerr error) { return &notFoundError{moxierun.Lit("unknown port")} }

type notFoundError struct {
	s []byte
}

func (e notFoundError) Error() (rs string) { return string(e.s) }

func (e notFoundError) String() (rs string) { return string(e.Error()) }

type temporaryError struct {
	s []byte
}

func (e temporaryError) Error() (rs string) { return string(e.s) }

func (e temporaryError) String() (rs string) { return string(e.Error()) }

func (e *temporaryError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*temporaryError).Temporary called on nil"))
	}
	return true
}

func (e *temporaryError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*temporaryError).Timeout called on nil"))
	}
	return false
}

type DNSError struct {
	UnwrapErr   error
	Err         []byte
	Name        []byte
	Server      []byte
	IsTimeout   bool
	IsTemporary bool
	IsNotFound  bool
}

func newDNSError(err error, name []byte, server []byte) (rdNSError *DNSError) {
	var (
		isTimeout   bool
		isTemporary bool
		unwrapErr   error
	)
	_ = isTimeout
	_ = isTemporary
	_ = unwrapErr

	if err1, ok := err.(Error); ok {
		isTimeout = err1.Timeout()
		isTemporary = err1.Temporary()
	}

	if errors.Is(err, context.DeadlineExceeded()) || errors.Is(err, context.Canceled) {
		unwrapErr = err
	}
	_, isNotFound := err.(*notFoundError)
	_ = isNotFound
	return &DNSError{UnwrapErr: unwrapErr, Err: []byte(err.Error()), Name: []byte(name), Server: []byte(server), IsTimeout: isTimeout, IsTemporary: isTemporary, IsNotFound: isNotFound}
}

func (e *DNSError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*DNSError).Unwrap called on nil"))
	}
	return e.UnwrapErr
}

func (e *DNSError) Error() (rs string) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*DNSError).Error called on nil"))
	}
	if e == nil {
		return string(moxierun.Lit("<nil>"))
	}
	s := moxierun.Concat(moxierun.Lit("lookup "), []byte(e.Name))
	_ = s
	if int32(len(e.Server)) != 0 {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" on "), []byte(e.Server)})
	}
	s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(": "), []byte(e.Err)})
	return string(s)
}

func (e DNSError) String() (rs string) { return string(e.Error()) }

func (e *DNSError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*DNSError).Timeout called on nil"))
	}
	return e.IsTimeout
}

func (e *DNSError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*DNSError).Temporary called on nil"))
	}
	return e.IsTimeout || e.IsTemporary
}

func ErrClosed() (rerr error) { return poll.ErrNetClosing() }

type noReadFrom struct {
}

func (x noReadFrom) ReadFrom(io.Reader) (rn int64, rerr error) {
	moxierun.Fatal(moxierun.Lit("can't happen"))
	panic("moxie: unreachable")
}

type tcpConnWithoutReadFrom struct {
	noReadFrom
	*TCPConn
}

func genericReadFrom(c *TCPConn, r io.Reader) (n int64, err error) {

	return io.Copy(func() io.Writer {
		__moxie_iface_tmp := tcpConnWithoutReadFrom{TCPConn: c}
		return &__moxie_iface_tmp
	}(), r)
}

type noWriteTo struct {
}

func (x noWriteTo) WriteTo(io.Writer) (rn int64, rerr error) {
	moxierun.Fatal(moxierun.Lit("can't happen"))
	panic("moxie: unreachable")
}

type tcpConnWithoutWriteTo struct {
	noWriteTo
	*TCPConn
}

func genericWriteTo(c *TCPConn, w io.Writer) (n int64, err error) {

	return io.Copy(w, func() io.Reader {
		__moxie_iface_tmp := tcpConnWithoutWriteTo{TCPConn: c}
		return &__moxie_iface_tmp
	}())
}

var threadLimit chan struct {
}

type threadOnceDoneState struct {
	done bool
}

var threadOnceDone = &threadOnceDoneState{}

func initThreadLimit() {
	threadLimit = make(chan struct {
	}, concurrentThreadsLimit())
}

func acquireThread(ctx context.Context) (rerr error) {
	if !threadOnceDone.done {
		threadOnceDone.done = true
		initThreadLimit()
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case threadLimit <- struct {
			}{}:
				return nil
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-ctx.Done():
						return ctx.Err()
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case threadLimit <- struct {
						}{}:
							return nil
						case <-ctx.Done():
							return ctx.Err()
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

func releaseThread() { <-threadLimit }

type buffersWriter interface {
	writeBuffers(*Buffers) (int64, error)
}

type Buffers [][]byte

func (v *Buffers) WriteTo(w io.Writer) (n int64, err error) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Buffers).WriteTo called on nil"))
	}
	if wv, ok := w.(buffersWriter); ok {
		return wv.writeBuffers(v)
	}

	var nb int32
	_ = nb
	var err1 error
	_ = err1
	for _, b := range *v {
		_ = b
		nb, err1 = w.Write(b)
		n += int64(nb)
		if err1 != nil {
			v.consume(n)
			return n, err1
		}
	}
	v.consume(n)
	return n, nil
}

func (v *Buffers) Read(p []byte) (n int32, err error) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Buffers).Read called on nil"))
	}

	var n0 int32
	_ = n0
	for n < int32(int32(len(p))) && int32(len(*v)) > 0 {
		n0 = mxutil.CopyAt(p, n, (*v)[0])
		v.consume(int64(n0))
		n += n0
	}
	if int32(len(*v)) == 0 {
		err = io.EOF
	}
	return n, err
}

func (v *Buffers) consume(n int64) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Buffers).consume called on nil"))
	}

	var ln0 int64
	_ = ln0
	for int32(len(*v)) > 0 {
		ln0 = int64(int32(len((*v)[0])))
		if ln0 > n {
			(*v)[0] = moxierun.Reslice((*v)[0], int32(n), int32(len((*v)[0])))
			return
		}
		n -= ln0
		(*v)[0] = nil
		*v = moxierun.Reslice((*v), int32(1), int32(len((*v))))
	}
}

//mxtogo:generated stringer
func (v conn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v listenerBacklogCacheState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v noReadFrom) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tcpConnWithoutReadFrom) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v noWriteTo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v tcpConnWithoutWriteTo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v threadOnceDoneState) String() string {
	return string(moxierun.Render(v))
}
