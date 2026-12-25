package rand

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type Source interface {
	Uint64() uint64
}

type Rand struct {
	src Source
}

func New(src Source) (rrand *Rand) { return &Rand{src: src} }

func (r *Rand) Int64() (rn int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int64 called on nil"))
	}
	return int64(r.src.Uint64() &^ (1 << 63))
}

func (r *Rand) Uint32() (rn uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Uint32 called on nil"))
	}
	return uint32(r.src.Uint64() >> 32)
}

func (r *Rand) Uint64() (rn uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Uint64 called on nil"))
	}
	return r.src.Uint64()
}

func (r *Rand) Int32() (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int32 called on nil"))
	}
	return int32(r.src.Uint64() >> 33)
}

func (r *Rand) Int() (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int called on nil"))
	}
	return int32(uint32(r.src.Uint64()) << 1 >> 1)
}

func (r *Rand) Uint() (rn uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Uint called on nil"))
	}
	return uint32(r.src.Uint64())
}

func (r *Rand) Int64N(n int64) (rn int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int64N called on nil"))
	}
	if n <= 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Int64N"))
	}
	return int64(r.uint64n(uint64(n)))
}

func (r *Rand) Uint64N(n uint64) (rn uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Uint64N called on nil"))
	}
	if n == 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Uint64N"))
	}
	return r.uint64n(n)
}

func (r *Rand) uint64n(n uint64) (rn uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).uint64n called on nil"))
	}
	if is32bit && uint64(uint32(n)) == n {
		return uint64(r.uint32n(uint32(n)))
	}
	if n&(n-1) == 0 {

		return r.Uint64() & (n - 1)
	}

	hi, lo := bits.Mul64(r.Uint64(), n)
	_ = hi
	_ = lo
	if lo < n {
		thresh := -n % n
		_ = thresh
		for lo < thresh {
			hi, lo = bits.Mul64(r.Uint64(), n)
		}
	}
	return hi
}

func (r *Rand) uint32n(n uint32) (rn uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).uint32n called on nil"))
	}
	if n&(n-1) == 0 {

		return uint32(r.Uint64()) & (n - 1)
	}

	x := r.Uint64()
	_ = x
	lo1a, lo0 := bits.Mul32(uint32(x), n)
	_ = lo1a
	_ = lo0
	hi, lo1b := bits.Mul32(uint32(x>>32), n)
	_ = hi
	_ = lo1b
	lo1, c := bits.Add32(lo1a, lo1b, 0)
	_ = lo1
	_ = c
	hi += c
	if lo1 == 0 && lo0 < uint32(n) {
		n64 := uint64(n)
		_ = n64
		thresh := uint32(-n64 % n64)
		_ = thresh
		for lo1 == 0 && lo0 < thresh {
			next := r.Uint64()
			_ = next
			lo1a, lo0 = bits.Mul32(uint32(next), n)
			hi, lo1b = bits.Mul32(uint32(next>>32), n)
			lo1, c = bits.Add32(lo1a, lo1b, 0)
			hi += c
		}
	}
	return hi
}

func (r *Rand) Int32N(n int32) (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int32N called on nil"))
	}
	if n <= 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Int32N"))
	}
	return int32(r.uint64n(uint64(n)))
}

func (r *Rand) Uint32N(n uint32) (rn uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Uint32N called on nil"))
	}
	if n == 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Uint32N"))
	}
	return uint32(r.uint64n(uint64(n)))
}

var is32bit = true

func (r *Rand) IntN(n int32) (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).IntN called on nil"))
	}
	if n <= 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to IntN"))
	}
	return int32(r.uint64n(uint64(n)))
}

func (r *Rand) UintN(n uint32) (rn uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).UintN called on nil"))
	}
	if n == 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to UintN"))
	}
	return uint32(r.uint64n(uint64(n)))
}

func (r *Rand) Float64() (rfloat64 float64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Float64 called on nil"))
	}

	return float64(r.Uint64()<<11>>11) / (1 << 53)
}

func (r *Rand) Float32() (rfloat32 float32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Float32 called on nil"))
	}

	return float32(r.Uint32()<<8>>8) / (1 << 24)
}

func (r *Rand) Perm(n int32) (rint32 []int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Perm called on nil"))
	}
	p := make([]int32, n)
	_ = p
	for __moxie_i := range p {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		p[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := int32(r.uint64n(uint64(i + 1)))
		_ = j
		p[i], p[j] = p[j], p[i]
	}
	return p
}

func (r *Rand) Shuffle(n int32, swap func(i int32, j int32)) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Shuffle called on nil"))
	}
	if n < 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Shuffle"))
	}

	for i := n - 1; i > 0; i-- {
		j := int32(r.uint64n(uint64(i + 1)))
		_ = j
		swap(i, j)
	}
}

var globalRandVal *Rand

func initGlobalRand() (rrand *Rand) { return globalRandVal }

func runtime_rand() (rn uint64) {
	__moxie_rand_state ^= __moxie_rand_state << 13
	__moxie_rand_state ^= __moxie_rand_state >> 7
	__moxie_rand_state ^= __moxie_rand_state << 17
	return __moxie_rand_state
}

type runtimeSource struct {
}

func (*runtimeSource) Uint64() (rn uint64) { return runtime_rand() }

func Int64() (rn int64) {
	return func() int64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int64()
	}()
}

func Uint32() (rn uint32) {
	return func() uint32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Uint32()
	}()
}

func Uint64N(n uint64) (rn uint64) {
	return func() uint64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Uint64N(n)
	}()
}

func Uint32N(n uint32) (rn uint32) {
	return func() uint32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Uint32N(n)
	}()
}

func Uint64() (rn uint64) {
	return func() uint64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Uint64()
	}()
}

func Int32() (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int32()
	}()
}

func Int() (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int()
	}()
}

func Uint() (rn uint32) {
	return func() uint32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Uint()
	}()
}

func Int64N(n int64) (rn int64) {
	return func() int64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int64N(n)
	}()
}

func Int32N(n int32) (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int32N(n)
	}()
}

func IntN(n int32) (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.IntN(n)
	}()
}

func UintN(n uint32) (rn uint32) {
	return func() uint32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.UintN(n)
	}()
}

func N[T intType](n T) (rt T) {
	if n <= 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to N"))
	}
	return T(func() uint64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.uint64n(uint64(n))
	}())
}

type intType interface {
	~int32 | ~int8 | ~int16 | ~int64 | ~uint32 | ~uint8 | ~uint16 | ~uint64 | ~uintptr
}

func Float64() (rfloat64 float64) {
	return func() float64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Float64()
	}()
}

func Float32() (rfloat32 float32) {
	return func() float32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Float32()
	}()
}

func Perm(n int32) (rint32 []int32) {
	return func() []int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Perm(n)
	}()
}

func Shuffle(n int32, swap func(i int32, j int32)) {
	func() {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		__moxie_recv.Shuffle(n, swap)
	}()
}

func NormFloat64() (rfloat64 float64) {
	return func() float64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.NormFloat64()
	}()
}

func ExpFloat64() (rfloat64 float64) {
	return func() float64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.ExpFloat64()
	}()
}

var __moxie_rand_state uint64 = 88172645463325252

//mxtogo:generated stringer
func (v Rand) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v runtimeSource) String() string {
	return string(moxierun.Render(v))
}
