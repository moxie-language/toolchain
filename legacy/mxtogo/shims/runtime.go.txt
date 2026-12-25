// Package runtime is the host shim for the Moxie runtime API that the
// transpiled compiler calls. Arenas are Go byte regions with a bump cursor;
// scheduling, sovereign arenas and the allocation reports are inert because
// the Go runtime owns those concerns here.
package runtime

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"reflect"
	goruntime "runtime"
	"sync"
	"time"
	"unsafe"
)

var (
	GOOS   = []byte(goruntime.GOOS)
	GOARCH = []byte(goruntime.GOARCH)
	GOROOT = []byte(goruntime.GOROOT())
)

// Arena is a bump-allocated set of regions. A region is never moved and never
// reused, so a pointer handed out stays valid while the Arena lives; when one
// region fills, another is added rather than the current one being grown. That
// is what Moxie gets from ArenaAlloc adding a region, and it is the only shape
// that keeps the pointers the compiler already holds correct.
type Arena struct {
	regions [][]byte
	dead    [][]byte // retired regions, kept reachable on purpose
	cur     int    // index of the region being handed out
	used    uintptr // bytes used in regions[cur]
	total   uintptr // bytes handed out across all regions
}

// Kind mirrors the Moxie Kind enum (runtime/typekind.mx).
type Kind uint8

const (
	Invalid Kind = iota
	Bool
	Int
	Int8
	Int16
	Int32
	Int64
	Uint
	Uint8
	Uint16
	Uint32
	Uint64
	Uintptr
	Float32
	Float64
	Complex64
	Complex128
	KindBytes
	KindUnsafePointer
	KindChan
	KindInterface
	KindPointer
	KindSlice
	KindArray
	KindFunc
	KindMap
	KindStruct
)

// RawType is the runtime's view of a type descriptor. The layout matches the
// descriptor box the emitter produces, so the cast from unsafe.Pointer lands on
// the reflect.Type it carries.
type RawType struct{ t reflect.Type }

// Kind reports the Moxie kind of the descriptor.
func (r *RawType) Kind() Kind {
	if r == nil || r.t == nil {
		return Invalid
	}
	switch r.t.Kind() {
	case reflect.Bool:
		return Bool
	case reflect.Int:
		return Int
	case reflect.Int8:
		return Int8
	case reflect.Int16:
		return Int16
	case reflect.Int32:
		return Int32
	case reflect.Int64:
		return Int64
	case reflect.Uint:
		return Uint
	case reflect.Uint8:
		return Uint8
	case reflect.Uint16:
		return Uint16
	case reflect.Uint32:
		return Uint32
	case reflect.Uint64:
		return Uint64
	case reflect.Uintptr:
		return Uintptr
	case reflect.Float32:
		return Float32
	case reflect.Float64:
		return Float64
	case reflect.Complex64:
		return Complex64
	case reflect.Complex128:
		return Complex128
	case reflect.String:
		return KindBytes
	case reflect.UnsafePointer:
		return KindUnsafePointer
	case reflect.Chan:
		return KindChan
	case reflect.Interface:
		return KindInterface
	case reflect.Ptr:
		return KindPointer
	case reflect.Slice:
		return KindSlice
	case reflect.Array:
		return KindArray
	case reflect.Func:
		return KindFunc
	case reflect.Map:
		return KindMap
	case reflect.Struct:
		return KindStruct
	}
	return Invalid
}

var allArenas []*Arena

// retiredRegions holds every region this process has retired or freed. It
// exists so a pointer into released arena memory reads its old bytes instead
// of whatever the Go allocator put there later: the shim's job is to keep a
// program that outlives its arenas readable, and a collected region is not.
var retiredRegions [][]byte

func owningOf(p uintptr) *Arena {
	for i := len(allArenas) - 1; i >= 0; i-- {
		a := allArenas[i]
		for _, buf := range a.regions {
			if len(buf) == 0 {
				continue
			}
			base := uintptr(unsafe.Pointer(&buf[0]))
			if p >= base && p < base+uintptr(len(buf)) {
				return a
			}
		}
	}
	return nil
}

var (
	mu      sync.Mutex
	root    = newArena(64 << 20)
	current = root
	manual  int32
)

func newArena(capacity uintptr) *Arena {
	if capacity < 1<<20 {
		capacity = 1 << 20
	}
	a := &Arena{regions: [][]byte{make([]byte, capacity)}}
	allArenas = append(allArenas, a)
	return a
}

// ArenaNew creates an arena with the requested capacity.
func ArenaNew(capacity uintptr) *Arena { return newArena(capacity) }

// ArenaAlloc returns size bytes aligned to 16.
func ArenaAlloc(a *Arena, size uintptr) unsafe.Pointer {
	if a == nil {
		a = current
	}
	aligned := (a.used + 15) &^ 15
	for aligned+size > uintptr(len(a.regions[a.cur])) {
		// The current region cannot hold the request: add one. The regions
		// already handed out stay where they are, so every pointer the caller
		// holds is still valid.
		if aligned != 0 {
			// The tail of the region stays unused; start the next one at zero.
			a.cur++
			aligned = 0
			if a.cur == len(a.regions) {
				a.regions = append(a.regions, make([]byte, arenaRegion(size)))
			}
			continue
		}
		a.regions = append(a.regions, make([]byte, arenaRegion(size)))
		if a.cur+1 < len(a.regions) {
			a.cur++
		}
	}
	p := unsafe.Pointer(&a.regions[a.cur][aligned])
	a.used = aligned + size
	a.total += size
	return p
}

// arenaRegion sizes a new region: the request rounded up, with a floor so a
// run of small requests does not add a region per allocation.
func arenaRegion(size uintptr) uintptr {
	const floor = 1 << 20
	n := (size + floor - 1) &^ (floor - 1)
	if n < floor {
		n = floor
	}
	return n
}

func ArenaUsed(a *Arena) uint64 {
	if a == nil {
		return 0
	}
	return uint64(a.total)
}

func ArenaCap(a *Arena) uint64 {
	if a == nil {
		return 0
	}
	var total uintptr
	for _, buf := range a.regions {
		total += uintptr(len(buf))
	}
	return uint64(total)
}

func ArenaRegionBase(a *Arena) uintptr {
	if a == nil || len(a.regions) == 0 || len(a.regions[0]) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&a.regions[0][0]))
}

// ArenaReset and ArenaFree retire the region in use instead of rewinding to the
// first one: the Go arena shim keeps the storage because the program may still
// hold a pointer into it, and handing the same bytes out again would let the
// next allocation overwrite a live value.
func ArenaReset(a *Arena) { retireRegion(a) }

func retireRegion(a *Arena) {
	if a == nil {
		return
	}
	// The retired region is KEPT, not dropped: this shim exists so a program
	// that outlives a region can still be read safely, and a program can hold
	// pointers into it. Leaving it out of the live list let Go's GC free and
	// reuse those bytes, so a stale pointer read whatever was allocated there
	// next - measured as a corrupt types.Named whose TArgs field held source
	// text, then SIGSEGV inside llvmType on the compiler's own self-build.
	// Retirement therefore leaks in this shim, deliberately.
	a.dead = append(a.dead, a.regions[a.cur])
	// And keep it reachable from a package-level list as well: the Arena struct
	// itself can become garbage (a temporary arena is ArenaFree'd and its
	// variable goes out of scope), and then the per-arena dead list dies with
	// it and Go's GC recycles region memory a Moxie pointer may still name.
	// One global list means no retired byte is ever collected.
	retiredRegions = append(retiredRegions, a.regions[a.cur])
	a.cur++
	a.used = 0
	if a.cur == len(a.regions) {
		a.regions = append(a.regions, make([]byte, 1<<20))
	}
}

func ArenaFree(a *Arena) { retireRegion(a) }

func ArenaRelease(a *Arena) { ArenaFree(a) }

func CurrentArena() *Arena { return current }


// ArenaOwning reports the arena that owns a pointer, or nil when the pointer is
// outside every arena. The Go arena shim allocates through Go memory, so
// ownership is tracked by keeping the arena that performed the allocation.
func ArenaOwning(p uintptr) *Arena { return owningOf(p) }

func SetCurrentArena(a *Arena) {
	if a != nil {
		current = a
	}
}

func RootArena() *Arena { return root }

func FindContainingArena(addr uintptr) *Arena { return nil }

func ArenaRootUsage() (nregions int32, bytes uint64) { return 1, uint64(root.used) }

func FnStackDepth() int32     { return 0 }

func InitCShared() {}

func ArenaScopeReport() []byte             { return nil }
func LiveArenaCensus() []byte              { return nil }
func LiveArenaTop(n int32) []byte          { return nil }
func BigAllocReport() []byte               { return nil }
func LiveArenaCap() uint64                 { return ArenaCap(root) }
func LiveArenaCount() int32                { return 1 }
func LiveWalkRepeats() uint32              { return 0 }
func CodecEscapeCount() int32              { return 0 }
func CurSwitchCount() int32                { return 0 }
func ResetBigAllocs()                      {}
func ArmAllocStackProbe(step uint64)       {}
func PrintRootArenaTag()                   {}
func SysSetMemoryCeiling(n uint64)         {}
func SysSetMapTrace(n uintptr)             {}
func SysMapTraceOn() bool                  { return false }
func SysMapNet() uint64                    { return 0 }
func AllocHistogram() ([]uint64, []uint64) { return nil, nil }

func CurSwitchAt(k int32) (old, cur uintptr, depth int32, kind uint8) { return 0, 0, 0, 0 }

func NowNano() int64 { return time.Now().UnixNano() }

func RenderValue(t *RawType, p unsafe.Pointer) string { return "" }

func printRawStackWords() {}

func SovPrintStackWords(n int32) {}

// PrintRawStackWords is the exported spelling the emitter uses; Moxie allows
// package-private runtime names, Go does not.
func PrintRawStackWords(n int32) { printRawStackWords() }

// Sovereign arena and compaction hooks are inert on the host.
func SovCheckpoint() bool                             { return false }
func SovDrainCompactions(budget int32) int32          { return 0 }
func SovDomainReport(tag []byte)                      {}
func SovGroupTotals() (live, allocB, capTotal uint64) { return 0, 0, 0 }
func SovereignRegRestore()                            {}
func SovereignRegStable(a *Arena)                     {}
func SovereignRestoreArena(a *Arena)                  {}
func SovereignSetArena(a *Arena)                      {}
func SovereignSlotArena(i int32) uintptr              { return 0 }

// LockOSThread and UnlockOSThread are inert: the transpiled program has no
// per-thread Moxie state to pin.
func LockOSThread()   {}
func UnlockOSThread() {}

func Gosched() { goruntime.Gosched() }

func NumCPU() int32 { return int32(goruntime.NumCPU()) }

var Compiler = []byte("gc")

var buildVersion = []byte(goruntime.Version())

func Version() []byte { return buildVersion }

func Caller(skip int32) (pc uintptr, file []byte, line int32, ok bool) {
	pc, f, l, ok := goruntime.Caller(int(skip) + 1)
	return pc, []byte(f), int32(l), ok
}

func Callers(skip int32, pc []uintptr) int32 {
	return int32(goruntime.Callers(int(skip)+1, pc))
}

type Frame struct {
	PC       uintptr
	Function []byte
	File     []byte
	Line     int32
}

type Frames struct{ f *goruntime.Frames }

func CallersFrames(pc []uintptr) *Frames {
	return &Frames{f: goruntime.CallersFrames(pc)}
}

func (fr *Frames) Next() (Frame, bool) {
	gf, more := fr.f.Next()
	return Frame{PC: gf.PC, Function: []byte(gf.Function), File: []byte(gf.File), Line: int32(gf.Line)}, more
}

// Cleanup is the runtime's finalizer handle. Moxie defines it as an empty
// struct whose Stop is a no-op, because a domain has no GC to run finalizers.
type Cleanup struct{}

func (c *Cleanup) Stop() {}

// SeedRandFromEntropy seeds the runtime PRNG. The process entropy source is
// crypto/rand; a failure falls back to the clock rather than leaving the
// generator unseeded.
func SeedRandFromEntropy() {
	var b [8]byte
	if _, err := cryptorand.Read(b[:]); err != nil {
		seedRand(uint64(time.Now().UnixNano()))
		return
	}
	seedRand(binary.LittleEndian.Uint64(b[:]))
}

var randState uint64

func seedRand(v uint64) { randState = v }

func randUint64() uint64 {
	randState ^= randState << 13
	randState ^= randState >> 7
	randState ^= randState << 17
	return randState
}

// KeepAlive marks its argument as live until the call. Go has the same
// function in its runtime; the Moxie runtime exposes it as part of the
// syscall surface.
func KeepAlive(x any) { goruntime.KeepAlive(x) }

// Goexit terminates the calling coroutine. The Moxie implementation switches
// stacks; the Go build maps it to the Go runtime's Goexit.
func Goexit() { goruntime.Goexit() }

// SharedBuffer returns a byte region shared with the peer domain in Moxie. The
// host build has one address space, so an ordinary allocation is shared.
func SharedBuffer(n int32) []byte { return make([]byte, n) }

// ArenaAcquire creates an arena the caller keeps.
func ArenaAcquire(capacity uintptr) *Arena { return newArena(capacity) }

func Stack(buf []byte, all bool) int32 { return int32(goruntime.Stack(buf, all)) }

// The runtime's debug and verification switches. The transpiled program runs on
// Go, whose allocations and pointers are the Go runtime's business, so these
// have nothing to switch on.
func SetCodecSeenIndex(on bool)  {}
func SetCodecSeenVerify(on bool) {}
func SetPoisonFree(on bool)      {}
func SetProtectFree(on bool)     {}
