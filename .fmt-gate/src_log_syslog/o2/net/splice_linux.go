package net

import (
	"moxieout/internal/poll"
	"moxieout/io"
	"moxieout/moxierun"
)

func spliceFrom(c *netFD, r io.Reader) (written int64, err error, handled bool) {
	var remain int64 = 1<<63 - 1
	_ = remain
	lr, ok := r.(*io.LimitedReader)
	_ = lr
	_ = ok
	if ok {
		remain, r = lr.N, lr.R
		if remain <= 0 {
			return 0, nil, true
		}
	}
	var s *netFD
	_ = s
	switch v := r.(type) {
	case *TCPConn:
		s = v.fd
	case *tcpConnWithoutWriteTo:
		s = (*v).fd
	case *UnixConn:
		if !moxierun.BytesEqual(v.fd.net, moxierun.Lit("unix")) {
			return 0, nil, false
		}
		s = v.fd
	default:
		return 0, nil, false
	}
	written, handled, err = poll.Splice(&c.pfd, &s.pfd, remain)
	if lr != nil {
		lr.N -= written
	}
	return written, wrapSyscallError(moxierun.Lit("splice"), err), handled
}

func spliceTo(w io.Writer, c *netFD) (written int64, err error, handled bool) {
	uc, ok := w.(*UnixConn)
	_ = uc
	_ = ok
	if !ok || !moxierun.BytesEqual(uc.fd.net, moxierun.Lit("unix")) {
		return written, err, handled
	}
	written, handled, err = poll.Splice(&uc.fd.pfd, &c.pfd, 1<<63-1)
	return written, wrapSyscallError(moxierun.Lit("splice"), err), handled
}
