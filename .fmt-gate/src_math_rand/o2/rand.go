package rand

import "moxieout/moxierun"

type Source interface {
	Int63() int64
	Seed(seed int64)
}

type Source64 interface {
	Source
	Uint64() uint64
}

func NewSource(seed int64) (rsource Source) { return newSource(seed) }

func newSource(seed int64) (rrngSource *rngSource) {
	var rng rngSource
	_ = rng
	rng.Seed(seed)
	return &rng
}

type Rand struct {
	src     Source
	s64     Source64
	readVal int64
	readPos int8
}

func New(src Source) (rrand *Rand) {
	var s64 Source64
	_ = s64
	if okv, okok := src.(Source64); okok {
		s64 = okv
	}
	return &Rand{src: src, s64: s64}
}

func (r *Rand) Seed(seed int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Seed called on nil"))
	}
	if lk, ok := r.src.(*lockedSource); ok {
		lk.seedPos(seed, &r.readPos)
		return
	}
	r.src.Seed(seed)
	r.readPos = 0
}

func (r *Rand) Int63() (rn int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int63 called on nil"))
	}
	return r.src.Int63()
}

func (r *Rand) Uint32() (rn uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Uint32 called on nil"))
	}
	return uint32(r.Int63() >> 31)
}

func (r *Rand) Uint64() (rn uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Uint64 called on nil"))
	}
	if r.s64 != nil {
		return r.s64.Uint64()
	}
	return uint64(r.Int63())>>31 | uint64(r.Int63())<<32
}

func (r *Rand) Int31() (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int31 called on nil"))
	}
	return int32(r.Int63() >> 32)
}

func (r *Rand) Int() (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int called on nil"))
	}
	u := uint32(r.Int63())
	_ = u
	return int32(u << 1 >> 1)
}

func (r *Rand) Int63n(n int64) (rn int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int63n called on nil"))
	}
	if n <= 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Int63n"))
	}
	if n&(n-1) == 0 {

		return r.Int63() & (n - 1)
	}
	maxVal := int64((1 << 63) - 1 - (1<<63)%uint64(n))
	_ = maxVal
	v := r.Int63()
	_ = v
	for v > maxVal {
		v = r.Int63()
	}
	return v % n
}

func (r *Rand) Int31n(n int32) (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Int31n called on nil"))
	}
	if n <= 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Int31n"))
	}
	if n&(n-1) == 0 {

		return r.Int31() & (n - 1)
	}
	maxVal := int32((1 << 31) - 1 - (1<<31)%uint32(n))
	_ = maxVal
	v := r.Int31()
	_ = v
	for v > maxVal {
		v = r.Int31()
	}
	return v % n
}

func (r *Rand) int31n(n int32) (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).int31n called on nil"))
	}
	v := r.Uint32()
	_ = v
	prod := uint64(v) * uint64(n)
	_ = prod
	low := uint32(prod)
	_ = low
	if low < uint32(n) {
		thresh := uint32(-n) % uint32(n)
		_ = thresh
		for low < thresh {
			v = r.Uint32()
			prod = uint64(v) * uint64(n)
			low = uint32(prod)
		}
	}
	return int32(prod >> 32)
}

func (r *Rand) Intn(n int32) (rn int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Intn called on nil"))
	}
	if n <= 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Intn"))
	}
	if n <= 1<<31-1 {
		return int32(r.Int31n(int32(n)))
	}
	return int32(r.Int63n(int64(n)))
}

func (r *Rand) Float64() (rfloat64 float64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Float64 called on nil"))
	}

again:
	f := float64(r.Int63()) / (1 << 63)
	if f == 1 {
		goto again
	}
	return f
}

func (r *Rand) Float32() (rfloat32 float32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Float32 called on nil"))
	}

again:
	f := float32(r.Float64())
	if f == 1 {
		goto again
	}
	return f
}

func (r *Rand) Perm(n int32) (rint32 []int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Perm called on nil"))
	}
	m := make([]int32, n)
	_ = m

	for i := int32(0); i < n; i++ {
		j := r.Intn(i + 1)
		_ = j
		m[i] = m[j]
		m[j] = i
	}
	return m
}

func (r *Rand) Shuffle(n int32, swap func(idx int32, j int32)) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Shuffle called on nil"))
	}
	if n < 0 {
		moxierun.Fatal(moxierun.Lit("invalid argument to Shuffle"))
	}

	i := n - 1
	_ = i
	for ; i > 1<<31-1-1; i-- {
		j := int32(r.Int63n(int64(i + 1)))
		_ = j
		swap(i, j)
	}
	for ; i > 0; i-- {
		j := int32(r.int31n(int32(i + 1)))
		_ = j
		swap(i, j)
	}
}

func (r *Rand) Read(p []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Rand).Read called on nil"))
	}
	switch src := r.src.(type) {
	case *lockedSource:
		return src.read(p, &r.readVal, &r.readPos)
	case *runtimeSource:
		return src.read(p, &r.readVal, &r.readPos)
	}
	return read(p, r.src, &r.readVal, &r.readPos)
}

func read(p []byte, src Source, readVal *int64, readPos *int8) (n int32, err error) {
	pos := *readPos
	_ = pos
	val := *readVal
	_ = val
	var rng *rngSource
	_ = rng
	if okv, okok := src.(*rngSource); okok {
		rng = okv
	}
	for n = 0; n < int32(len(p)); n++ {
		if pos == 0 {
			if rng != nil {
				val = rng.Int63()
			} else {
				val = src.Int63()
			}
			pos = 7
		}
		p[n] = byte(val)
		val >>= 8
		pos--
	}
	*readPos = pos
	*readVal = val
	return n, err
}

var globalRandGen struct {
	Done bool
	Val  *Rand
}

func initGlobalRand() (rrand *Rand) {
	if !globalRandGen.Done {
		globalRandGen.Done = true
		globalRandGen.Val = &Rand{src: &runtimeSource{}, s64: &runtimeSource{}}
	}
	return globalRandGen.Val
}

func runtime_rand() (rn uint64) {
	__moxie_rand_state ^= __moxie_rand_state << 13
	__moxie_rand_state ^= __moxie_rand_state >> 7
	__moxie_rand_state ^= __moxie_rand_state << 17
	return __moxie_rand_state
}

type runtimeSource struct {
}

func (*runtimeSource) Int63() (rn int64) {
	return int64(runtime_rand() & rngMask)
}

func (*runtimeSource) Seed(int64) {
	moxierun.Fatal(moxierun.Lit("internal error: call to runtimeSource.Seed"))
}

func (*runtimeSource) Uint64() (rn uint64) { return runtime_rand() }

func (fs *runtimeSource) read(p []byte, readVal *int64, readPos *int8) (n int32, err error) {
	if fs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*runtimeSource).read called on nil"))
	}
	n, err = read(p, fs, readVal, readPos)
	return n, err
}

func Seed(seed int64) {

}

func Int63() (rn int64) {
	return func() int64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int63()
	}()
}

func Uint32() (rn uint32) {
	return func() uint32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Uint32()
	}()
}

func Uint64() (rn uint64) {
	return func() uint64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Uint64()
	}()
}

func Int31() (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int31()
	}()
}

func Int() (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int()
	}()
}

func Int63n(n int64) (rn int64) {
	return func() int64 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int63n(n)
	}()
}

func Int31n(n int32) (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Int31n(n)
	}()
}

func Intn(n int32) (rn int32) {
	return func() int32 {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Intn(n)
	}()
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

func Read(p []byte) (n int32, err error) {
	return func() (int32, error) {
		__moxie_recv := initGlobalRand()
		_ = __moxie_recv
		return __moxie_recv.Read(p)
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

type lockedSource struct {
	s *rngSource
}

func (r *lockedSource) Int63() (n int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*lockedSource).Int63 called on nil"))
	}
	n = r.s.Int63()
	return
}

func (r *lockedSource) Uint64() (n uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*lockedSource).Uint64 called on nil"))
	}
	n = r.s.Uint64()
	return
}

func (r *lockedSource) Seed(seed int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*lockedSource).Seed called on nil"))
	}
	r.seed(seed)
}

func (r *lockedSource) seedPos(seed int64, readPos *int8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*lockedSource).seedPos called on nil"))
	}
	r.seed(seed)
	*readPos = 0
}

func (r *lockedSource) seed(seed int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*lockedSource).seed called on nil"))
	}
	if r.s == nil {
		r.s = newSource(seed)
	} else {
		r.s.Seed(seed)
	}
}

func (r *lockedSource) read(p []byte, readVal *int64, readPos *int8) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*lockedSource).read called on nil"))
	}
	n, err = read(p, r.s, readVal, readPos)
	return n, err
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
//mxtogo:generated stringer
func (v lockedSource) String() string {
	return string(moxierun.Render(v))
}
