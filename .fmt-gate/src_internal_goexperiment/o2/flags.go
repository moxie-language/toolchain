package goexperiment

import "moxieout/moxierun"

//go:generate go run mkconsts.go

type Flags struct {
	FieldTrack        bool
	PreemptibleLoops  bool
	StaticLockRanking bool
	BoringCrypto      bool
	RegabiWrappers    bool
	RegabiArgs        bool
	HeapMinimum512KiB bool
	Arenas            bool
	CgoCheck2         bool
	LoopVar           bool
	CacheProg         bool
	NewInliner        bool
	RangeFunc         bool
	AliasTypeParams   bool
	SwissMap          bool
	SyncHashTrieMap   bool
	Synctest          bool
	Dwarf5            bool
	JSONv2            bool
	GreenTeaGC        bool
}

func (v Flags) String() string {
	return string(moxierun.Render(v))
}
