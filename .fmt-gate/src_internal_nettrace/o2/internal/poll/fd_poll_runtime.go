package poll

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/syscall"
	"moxieout/time"
)

func runtimeNano() (out int64) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtimeNano is not implemented"))
	panic("moxie: unreachable")
}

func runtime_pollServerInit() {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollServerInit is not implemented"))
}

func runtime_pollOpen(fd uintptr) (rctx uintptr, rerrno int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollOpen is not implemented"))
	panic("moxie: unreachable")
}

func runtime_pollClose(ctx uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollClose is not implemented"))
}

func runtime_pollWait(ctx uintptr, mode int32) (rres int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollWait is not implemented"))
	panic("moxie: unreachable")
}

func runtime_pollWaitCanceled(ctx uintptr, mode int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollWaitCanceled is not implemented"))
}

func runtime_pollReset(ctx uintptr, mode int32) (rres int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollReset is not implemented"))
	panic("moxie: unreachable")
}

func runtime_pollSetDeadline(ctx uintptr, d int64, mode int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollSetDeadline is not implemented"))
}

func runtime_pollUnblock(ctx uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_pollUnblock is not implemented"))
}

func runtime_isPollServerDescriptor(fd uintptr) (okay bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_isPollServerDescriptor is not implemented"))
	panic("moxie: unreachable")
}

type pollDesc struct {
	runtimeCtx uintptr
}

var serverInitDone bool

func initPollServer() {
	if !serverInitDone {
		serverInitDone = true
		runtime_pollServerInit()
	}
}

func (pd *pollDesc) init(fd *FD) (rerr error) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).init called on nil"))
	}
	initPollServer()
	ctx, errno := runtime_pollOpen(uintptr(fd.Sysfd))
	_ = ctx
	_ = errno
	if errno != 0 {
		return errnoErr(syscall.Errno(errno))
	}
	pd.runtimeCtx = ctx
	return nil
}

func (pd *pollDesc) close() {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).close called on nil"))
	}
	if pd.runtimeCtx == 0 {
		return
	}
	runtime_pollClose(pd.runtimeCtx)
	pd.runtimeCtx = 0
}

func (pd *pollDesc) evict() {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).evict called on nil"))
	}
	if pd.runtimeCtx == 0 {
		return
	}
	runtime_pollUnblock(pd.runtimeCtx)
}

func (pd *pollDesc) prepare(mode int32, isFile bool) (rerr error) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).prepare called on nil"))
	}
	if pd.runtimeCtx == 0 {
		return nil
	}
	res := runtime_pollReset(pd.runtimeCtx, mode)
	_ = res
	return convertErr(res, isFile)
}

func (pd *pollDesc) prepareRead(isFile bool) (rerr error) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).prepareRead called on nil"))
	}
	return pd.prepare('r', isFile)
}

func (pd *pollDesc) prepareWrite(isFile bool) (rerr error) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).prepareWrite called on nil"))
	}
	return pd.prepare('w', isFile)
}

func (pd *pollDesc) wait(mode int32, isFile bool) (rerr error) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).wait called on nil"))
	}
	if pd.runtimeCtx == 0 {
		return errors.New(moxierun.Lit("waiting for unsupported file type"))
	}
	res := runtime_pollWait(pd.runtimeCtx, mode)
	_ = res
	return convertErr(res, isFile)
}

func (pd *pollDesc) waitRead(isFile bool) (rerr error) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).waitRead called on nil"))
	}
	return pd.wait('r', isFile)
}

func (pd *pollDesc) waitWrite(isFile bool) (rerr error) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).waitWrite called on nil"))
	}
	return pd.wait('w', isFile)
}

func (pd *pollDesc) waitCanceled(mode int32) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).waitCanceled called on nil"))
	}
	if pd.runtimeCtx == 0 {
		return
	}
	runtime_pollWaitCanceled(pd.runtimeCtx, mode)
}

func (pd *pollDesc) pollable() (okay bool) {
	if pd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*pollDesc).pollable called on nil"))
	}
	return pd.runtimeCtx != 0
}

var pollNoError int32 = 0

var pollErrClosing int32 = 1

var pollErrTimeout int32 = 2

var pollErrNotPollable int32 = 3

func convertErr(res int32, isFile bool) (rerr error) {
	switch res {
	case pollNoError:
		return nil
	case pollErrClosing:
		return errClosing(isFile)
	case pollErrTimeout:
		return ErrDeadlineExceeded()
	case pollErrNotPollable:
		return ErrNotPollable
	}
	moxierun.Println(moxierun.Lit("unreachable: "), res)
	moxierun.Fatal(moxierun.Lit("unreachable"))
	panic("moxie: unreachable")
}

func (fd *FD) SetDeadline(t time.Time) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetDeadline called on nil"))
	}
	return setDeadlineImpl(fd, t, 'r'+'w')
}

func (fd *FD) SetReadDeadline(t time.Time) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetReadDeadline called on nil"))
	}
	return setDeadlineImpl(fd, t, 'r')
}

func (fd *FD) SetWriteDeadline(t time.Time) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetWriteDeadline called on nil"))
	}
	return setDeadlineImpl(fd, t, 'w')
}

func setDeadlineImpl(fd *FD, t time.Time, mode int32) (rerr error) {
	var d int64
	_ = d
	if !t.IsZero() {
		d = int64(time.Until(t))
		if d == 0 {
			d = -1
		}
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	if fd.pd.runtimeCtx == 0 {
		return ErrNoDeadline
	}
	runtime_pollSetDeadline(fd.pd.runtimeCtx, d, mode)
	return nil
}

func IsPollDescriptor(fd uintptr) (okay bool) {
	return runtime_isPollServerDescriptor(fd)
}

//mxtogo:generated stringer
func (v pollDesc) String() string {
	return string(moxierun.Render(v))
}
