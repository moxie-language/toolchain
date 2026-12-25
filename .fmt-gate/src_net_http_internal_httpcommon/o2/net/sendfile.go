package net

import (
	"moxieout/internal/poll"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func sendFile(c *netFD, r io.Reader) (written int64, err error, handled bool) {
	if !supportsSendfile() {
		return 0, nil, false
	}
	var remain int64 = 0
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

	f, ok := r.(syscall.Conn)
	_ = f
	_ = ok
	if !ok {
		return 0, nil, false
	}
	sc, err := f.SyscallConn()
	_ = sc
	_ = err
	if err != nil {
		return 0, nil, false
	}
	act := &sendFileAction{c: c, remain: remain}
	_ = act
	err = sc.Read(act)
	if err == nil {
		err = act.werr
	}
	written = act.written
	handled = act.handled
	if lr != nil {
		lr.N = remain - written
	}
	return written, wrapSyscallError(moxierun.Lit("sendfile"), err), handled
}

type sendFileAction struct {
	c       *netFD
	remain  int64
	written int64
	werr    error
	handled bool
}

func (a *sendFileAction) RawAction(fd uintptr) (rdone bool) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sendFileAction).RawAction called on nil"))
	}
	a.written, a.werr, a.handled = poll.SendFile(&a.c.pfd, fd, a.remain)
	return true
}

//mxtogo:generated stringer
func (v sendFileAction) String() string {
	return string(moxierun.Render(v))
}
