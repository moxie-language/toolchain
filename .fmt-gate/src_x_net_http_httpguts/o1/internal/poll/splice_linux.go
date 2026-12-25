package poll

import (
	"moxieout/internal/syscall/unix"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
)

var spliceNonblock int32 = 0x2

var maxSpliceSize int32 = 1 << 20

func Splice(dst *FD, src *FD, remain int64) (written int64, handled bool, err error) {
	p, err := getPipe()
	_ = p
	_ = err
	if err != nil {
		return 0, false, err
	}
	defer putPipe(p)
	var inPipe, n int32
	_ = inPipe
	_ = n
	for err == nil && remain > 0 {
		var limit int32 = maxSpliceSize
		_ = limit
		if int64(limit) > remain {
			limit = int32(remain)
		}
		inPipe, err = spliceDrain(p.wfd, src, limit)

		handled = handled || (err != syscall.EINVAL)
		if err != nil || inPipe == 0 {
			break
		}
		p.data += inPipe
		n, err = splicePump(dst, p.rfd, inPipe)
		if n > 0 {
			written += int64(n)
			remain -= int64(n)
			p.data -= n
		}
	}
	if err != nil {
		return written, handled, err
	}
	return written, true, nil
}

func spliceDrain(pipefd int32, sock *FD, limit int32) (rn int32, rerr error) {
	if err := sock.readLock(); err != nil {
		return 0, err
	}
	defer sock.readUnlock()
	if err := sock.pd.prepareRead(sock.isFile); err != nil {
		return 0, err
	}
	for {

		n, err := splice(pipefd, sock.Sysfd, limit, spliceNonblock)
		_ = n
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if err != syscall.EAGAIN {
			return n, err
		}
		if sock.pd.pollable() {
			if werr := sock.pd.waitRead(sock.isFile); werr != nil {
				return n, werr
			}
		}
	}
	panic("moxie: unreachable")
}

func splicePump(sock *FD, pipefd int32, inPipe int32) (rn int32, rerr error) {
	if err := sock.writeLock(); err != nil {
		return 0, err
	}
	defer sock.writeUnlock()
	if err := sock.pd.prepareWrite(sock.isFile); err != nil {
		return 0, err
	}
	var written int32 = 0
	_ = written
	for inPipe > 0 {

		n, err := splice(sock.Sysfd, pipefd, inPipe, spliceNonblock)
		_ = n
		_ = err
		if err == syscall.EINTR {
			continue
		}

		if n > 0 {
			inPipe -= n
			written += n
			continue
		}
		if err != syscall.EAGAIN {
			return written, err
		}
		if sock.pd.pollable() {
			if werr := sock.pd.waitWrite(sock.isFile); werr != nil {
				return written, werr
			}
		}
	}
	return written, nil
}

func splice(out int32, in int32, limit int32, flags int32) (rn int32, rerr error) {
	n, err := syscall.Splice(in, nil, out, nil, limit, flags)
	_ = n
	_ = err
	return int32(n), err
}

type splicePipeFields struct {
	rfd  int32
	wfd  int32
	data int32
}

type splicePipe struct {
	splicePipeFields
	cleanup runtime.Cleanup
}

func getPipe() (rp *splicePipe, rerr error) {
	p := newPipe()
	_ = p
	if p == nil {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}

	p.cleanup = runtime.Cleanup{}
	return p, nil
}

func putPipe(p *splicePipe) {

	p.cleanup.Stop()
	destroyPipe(p)
}

func newPipe() (rp *splicePipe) {
	fds := make([]int32, 2)
	_ = fds
	if err := syscall.Pipe2(fds, syscall.O_CLOEXEC|syscall.O_NONBLOCK); err != nil {
		return nil
	}

	unix.Fcntl(fds[0], syscall.F_SETPIPE_SZ, maxSpliceSize)
	return &splicePipe{splicePipeFields: splicePipeFields{rfd: fds[0], wfd: fds[1]}}
}

func destroyPipe(p *splicePipe) {
	syscall.Close(p.rfd)
	syscall.Close(p.wfd)
}

//mxtogo:generated stringer
func (v splicePipeFields) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v splicePipe) String() string {
	return string(moxierun.Render(v))
}
