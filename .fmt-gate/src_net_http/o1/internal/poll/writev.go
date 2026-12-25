package poll

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (fd *FD) Writev(v *[][]byte) (rn int64, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Writev called on nil"))
	}
	if werr := fd.writeLock(); werr != nil {
		return 0, werr
	}
	defer fd.writeUnlock()
	if werr := fd.pd.prepareWrite(fd.isFile); werr != nil {
		return 0, werr
	}
	var iovecs []syscall.Iovec
	_ = iovecs
	if fd.iovecs != nil {
		iovecs = *fd.iovecs
	}
	var maxVec int32 = 1024
	_ = maxVec
	var n int64
	_ = n
	var err error
	_ = err

	var wrote uintptr
	_ = wrote
	for int32(len(*v)) > 0 {
		iovecs = moxierun.Resize(iovecs, 0)
		for _, chunk := range *v {
			_ = chunk
			if int32(len(chunk)) == 0 {
				continue
			}
			iovecs = moxierun.Push(iovecs, newIovecWithBase(&chunk[0]))
			if fd.IsStream && int32(len(chunk)) > 1<<30 {
				iovecs[int32(len(iovecs))-1].SetLen(1 << 30)
				break
			}
			iovecs[int32(len(iovecs))-1].SetLen(int32(len(chunk)))
			if int32(len(iovecs)) == maxVec {
				break
			}
		}
		if int32(len(iovecs)) == 0 {
			break
		}
		if fd.iovecs == nil {
			fd.iovecs = &[]syscall.Iovec{}
		}
		*fd.iovecs = iovecs
		wrote, err = writev(fd.Sysfd, iovecs)
		if wrote == ^uintptr(0) {
			wrote = 0
		}
		n += int64(wrote)
		consume(v, int64(wrote))
		clear(iovecs)
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			if err == syscall.EAGAIN {
				if err = fd.pd.waitWrite(fd.isFile); err == nil {
					continue
				}
			}
			break
		}
		if n == 0 {
			err = io.ErrUnexpectedEOF
			break
		}
	}
	return n, err
}
