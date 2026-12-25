package poll

import "moxieout/moxierun"

type fdMutex struct {
	state uint64
	rsema uint32
	wsema uint32
}

var mutexClosed uint64 = 1 << 0

var mutexRLock uint64 = 1 << 1

var mutexWLock uint64 = 1 << 2

var mutexRef uint64 = 1 << 3

var mutexRefMask uint64 = (1<<20 - 1) << 3

var mutexRWait uint64 = 1 << 23

var mutexRMask uint64 = (1<<20 - 1) << 23

var mutexWWait uint64 = 1 << 43

var mutexWMask uint64 = (1<<20 - 1) << 43

var overflowMsg = moxierun.Lit("too many concurrent operations on a single file or socket (max 1048575)")

func (mu *fdMutex) incref() (okay bool) {
	if mu == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*fdMutex).incref called on nil"))
	}
	if mu.state&mutexClosed != 0 {
		return false
	}
	mu.state += mutexRef
	if mu.state&mutexRefMask == 0 {
		moxierun.Fatal(overflowMsg)
	}
	return true
}

func (mu *fdMutex) increfAndClose() (okay bool) {
	if mu == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*fdMutex).increfAndClose called on nil"))
	}
	old := mu.state
	_ = old
	if old&mutexClosed != 0 {
		return false
	}

	new := (old | mutexClosed) + mutexRef
	_ = new
	if new&mutexRefMask == 0 {
		moxierun.Fatal(overflowMsg)
	}

	new &^= mutexRMask | mutexWMask
	mu.state = new

	for old&mutexRMask != 0 {
		old -= mutexRWait
		runtime_Semrelease(&mu.rsema)
	}
	for old&mutexWMask != 0 {
		old -= mutexWWait
		runtime_Semrelease(&mu.wsema)
	}
	return true
}

func (mu *fdMutex) decref() (okay bool) {
	if mu == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*fdMutex).decref called on nil"))
	}
	if mu.state&mutexRefMask == 0 {
		moxierun.Fatal(moxierun.Lit("inconsistent poll.fdMutex"))
	}
	mu.state -= mutexRef
	return mu.state&(mutexClosed|mutexRefMask) == mutexClosed
}

func (mu *fdMutex) rwlock(read bool) (okay bool) {
	if mu == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*fdMutex).rwlock called on nil"))
	}
	var mutexBit, mutexWait, mutexMask uint64
	_ = mutexBit
	_ = mutexWait
	_ = mutexMask
	var mutexSema *uint32
	_ = mutexSema
	if read {
		mutexBit = mutexRLock
		mutexWait = mutexRWait
		mutexMask = mutexRMask
		mutexSema = &mu.rsema
	} else {
		mutexBit = mutexWLock
		mutexWait = mutexWWait
		mutexMask = mutexWMask
		mutexSema = &mu.wsema
	}
	if mu.state&mutexClosed != 0 {
		return false
	}
	if mu.state&mutexBit == 0 {

		mu.state = (mu.state | mutexBit) + mutexRef
		if mu.state&mutexRefMask == 0 {
			moxierun.Fatal(overflowMsg)
		}
		return true
	}

	mu.state += mutexWait
	if mu.state&mutexMask == 0 {
		moxierun.Fatal(overflowMsg)
	}
	runtime_Semacquire(mutexSema)

	_ = mutexSema
	return mu.state&mutexClosed == 0
}

func (mu *fdMutex) rwunlock(read bool) (okay bool) {
	if mu == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*fdMutex).rwunlock called on nil"))
	}
	var mutexBit, mutexWait, mutexMask uint64
	_ = mutexBit
	_ = mutexWait
	_ = mutexMask
	var mutexSema *uint32
	_ = mutexSema
	if read {
		mutexBit = mutexRLock
		mutexWait = mutexRWait
		mutexMask = mutexRMask
		mutexSema = &mu.rsema
	} else {
		mutexBit = mutexWLock
		mutexWait = mutexWWait
		mutexMask = mutexWMask
		mutexSema = &mu.wsema
	}
	if mu.state&mutexBit == 0 || mu.state&mutexRefMask == 0 {
		moxierun.Fatal(moxierun.Lit("inconsistent poll.fdMutex"))
	}
	hadWaiters := mu.state&mutexMask != 0
	_ = hadWaiters

	mu.state = (mu.state &^ mutexBit) - mutexRef
	if hadWaiters {
		mu.state -= mutexWait
	}
	if hadWaiters {
		runtime_Semrelease(mutexSema)
	}
	return mu.state&(mutexClosed|mutexRefMask) == mutexClosed
}

func runtime_Semacquire(sema *uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_Semacquire is not implemented"))
}

func runtime_Semrelease(sema *uint32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtime_Semrelease is not implemented"))
}

func (fd *FD) incref() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).incref called on nil"))
	}
	if !fd.fdmu.incref() {
		return errClosing(fd.isFile)
	}
	return nil
}

func (fd *FD) decref() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).decref called on nil"))
	}
	if fd.fdmu.decref() {
		return fd.destroy()
	}
	return nil
}

func (fd *FD) readLock() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).readLock called on nil"))
	}
	if !fd.fdmu.rwlock(true) {
		return errClosing(fd.isFile)
	}
	return nil
}

func (fd *FD) readUnlock() {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).readUnlock called on nil"))
	}
	if fd.fdmu.rwunlock(true) {
		fd.destroy()
	}
}

func (fd *FD) writeLock() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).writeLock called on nil"))
	}
	if !fd.fdmu.rwlock(false) {
		return errClosing(fd.isFile)
	}
	return nil
}

func (fd *FD) writeUnlock() {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).writeUnlock called on nil"))
	}
	if fd.fdmu.rwunlock(false) {
		fd.destroy()
	}
}

func (fd *FD) closing() (okay bool) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).closing called on nil"))
	}
	return fd.fdmu.state&mutexClosed != 0
}
//mxtogo:generated stringer
func (v fdMutex) String() string {
	return string(moxierun.Render(v))
}
