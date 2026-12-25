package main

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

type compilerState struct {
	tailDepth     int32
	pendingIface  []ifaceAssign
	coverNames    [][]byte
	coverCount    int32
	lastHolder    []byte
	heldRepoLocks [][]byte
}

var cstate *compilerState

func initCompilerState() {
	cstate = &compilerState{}
}

func (s *compilerState) enterTail() (tooDeep bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*compilerState).enterTail called on nil"))
	}
	s.tailDepth = s.tailDepth + 1
	if s.tailDepth > 40 {
		s.tailDepth = s.tailDepth - 1
		return true
	}
	return false
}

func (s *compilerState) leaveTail() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*compilerState).leaveTail called on nil"))
	}
	s.tailDepth = s.tailDepth - 1
}

func (s *compilerState) resetCover() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*compilerState).resetCover called on nil"))
	}
	s.coverCount = 0
}

func (s *compilerState) addCover(name []byte) (id int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*compilerState).addCover called on nil"))
	}
	a := runtime.RootArena()
	_ = a
	if a == nil || s.coverCount >= maxCoverSites {
		return -1
	}
	if s.coverNames == nil {
		s.coverNames = unsafe.Slice((*[]byte)(unsafe.Pointer(runtime.ArenaAlloc(a, uintptr(maxCoverSites)*unsafe.Sizeof(moxierun.Lit(""))))), maxCoverSites)
	}
	id = s.coverCount
	s.coverNames[id] = rootCopyString(a, []byte(name))
	s.coverCount++
	return id
}

func (s *compilerState) noteLockHolder(pid []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*compilerState).noteLockHolder called on nil"))
	}
	s.lastHolder = []byte(pid)
}

func (s *compilerState) holdRepoLock(mpath []byte, repo []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*compilerState).holdRepoLock called on nil"))
	}
	growStrings(&s.heldRepoLocks, moxierun.ConcatN([][]byte{[]byte(mpath), moxierun.Lit("\x00"), []byte(repo)}))
}

func (s *compilerState) releaseHeldLocks() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*compilerState).releaseHeldLocks called on nil"))
	}
	s.heldRepoLocks = nil
}

//mxtogo:generated stringer
func (v compilerState) String() string {
	return string(moxierun.Render(v))
}
