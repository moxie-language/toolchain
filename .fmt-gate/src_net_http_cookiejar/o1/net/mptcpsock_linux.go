package net

import (
	"moxieout/context"
	"moxieout/errors"
	"moxieout/internal/syscall/unix"
	"moxieout/moxierun"
	"moxieout/syscall"
)

type mptcpDoneState struct {
	done bool
}

var mptcpDone = &mptcpDoneState{}

var mptcpAvailable bool

var hasSOLMPTCP bool

var _IPPROTO_MPTCP int32 = 0x106

var _SOL_MPTCP int32 = 0x11c

var _MPTCP_INFO int32 = 0x1

func supportsMultipathTCP() (rok bool) {
	if !mptcpDone.done {
		mptcpDone.done = true
		initMPTCPavailable()
	}
	return mptcpAvailable
}

func initMPTCPavailable() {
	family := syscall.AF_INET
	_ = family
	if !supportsIPv4() {
		family = syscall.AF_INET6
	}
	s, err := sysSocket(family, syscall.SOCK_STREAM, _IPPROTO_MPTCP)
	_ = s
	_ = err
	switch {
	case errors.Is(err, syscall.EPROTONOSUPPORT):
		return
	case errors.Is(err, syscall.EINVAL):
		return
	case err == nil:
		syscall.Close(s)
		mptcpAvailable = true
	default:

		mptcpAvailable = true
	}
	major, minor := unix.KernelVersion()
	_ = major
	_ = minor

	hasSOLMPTCP = major > 5 || (major == 5 && minor >= 16)
}

func (sd *sysDialer) dialMPTCP(ctx context.Context, laddr *TCPAddr, raddr *TCPAddr) (rtCPConn *TCPConn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialMPTCP called on nil"))
	}
	if supportsMultipathTCP() {
		if conn1, err := sd.doDialTCPProto(ctx, laddr, raddr, _IPPROTO_MPTCP); err == nil {
			return conn1, nil
		}
	}

	return sd.dialTCP(ctx, laddr, raddr)
}

func (sl *sysListener) listenMPTCP(ctx context.Context, laddr *TCPAddr) (rtCPListener *TCPListener, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenMPTCP called on nil"))
	}
	if supportsMultipathTCP() {
		if dial, err := sl.listenTCPProto(ctx, laddr, _IPPROTO_MPTCP); err == nil {
			return dial, nil
		}
	}

	return sl.listenTCP(ctx, laddr)
}

func hasFallenBack(fd *netFD) (rok bool) {
	_, err := fd.pfd.GetsockoptInt(_SOL_MPTCP, _MPTCP_INFO)
	_ = err

	return err == syscall.EOPNOTSUPP || err == syscall.ENOPROTOOPT
}

func isUsingMPTCPProto(fd *netFD) (rok bool) {
	proto, _ := fd.pfd.GetsockoptInt(syscall.SOL_SOCKET, syscall.SO_PROTOCOL)
	_ = proto
	return proto == _IPPROTO_MPTCP
}

func isUsingMultipathTCP(fd *netFD) (rok bool) {
	if !supportsMultipathTCP() {
		return false
	}
	if hasSOLMPTCP {
		return !hasFallenBack(fd)
	}
	return isUsingMPTCPProto(fd)
}

//mxtogo:generated stringer
func (v mptcpDoneState) String() string {
	return string(moxierun.Render(v))
}
