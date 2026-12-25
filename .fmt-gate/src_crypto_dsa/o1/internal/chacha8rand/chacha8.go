package chacha8rand

import (
	"moxieout/internal/byteorder"
	"moxieout/moxierun"
)

var ctrInc uint32 = 4

var ctrMax uint32 = 16

var chunk uint32 = 32

var reseed uint32 = 4

func block(seed []uint64, blocks []uint64, counter uint32) {
	block_generic(seed, blocks, counter)
}

type State struct {
	buf  []uint64
	seed []uint64
	i    uint32
	n    uint32
	c    uint32
}

func (s *State) Next() (x uint64, ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha8rand.(*State).Next called on nil"))
	}
	i := s.i
	_ = i
	if i >= s.n {
		return 0, false
	}
	s.i = i + 1
	return s.buf[i&31], true
}

func (s *State) Init(seed []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha8rand.(*State).Init called on nil"))
	}
	words := make([]uint64, 4)
	_ = words
	for k := int32(0); k < 4; k++ {
		words[k] = byteorder.LEUint64At(seed, k*8)
	}
	s.Init64(words)
}

func (s *State) Init64(seed []uint64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha8rand.(*State).Init64 called on nil"))
	}

	s.seed = make([]uint64, 4)
	s.buf = make([]uint64, 32)
	copy(s.seed, seed)
	block(s.seed, s.buf, 0)
	s.c = 0
	s.i = 0
	s.n = chunk
}

func (s *State) Refill() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha8rand.(*State).Refill called on nil"))
	}
	s.c += ctrInc
	if s.c == ctrMax {

		s.seed[0] = s.buf[int32(len(s.buf))-int32(reseed)+0]
		s.seed[1] = s.buf[int32(len(s.buf))-int32(reseed)+1]
		s.seed[2] = s.buf[int32(len(s.buf))-int32(reseed)+2]
		s.seed[3] = s.buf[int32(len(s.buf))-int32(reseed)+3]
		s.c = 0
	}
	block(s.seed, s.buf, s.c)
	s.i = 0
	s.n = uint32(int32(len(s.buf)))
	if s.c == ctrMax-ctrInc {
		s.n = uint32(int32(len(s.buf))) - reseed
	}
}

func (s *State) Reseed() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha8rand.(*State).Reseed called on nil"))
	}
	seed := make([]uint64, 4)
	_ = seed
	for __moxie_i := range seed {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		seed[i] = s.nextOrRefill()
	}
	s.Init64(seed)
}

func (s *State) nextOrRefill() (x uint64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha8rand.(*State).nextOrRefill called on nil"))
	}
	ready := false
	_ = ready
	for !ready {
		x, ready = s.Next()
		if !ready {
			s.Refill()
		}
	}
	return x
}

func Marshal(s *State) (out []byte) {
	data := make([]byte, 6*8)
	_ = data
	copy(data, moxierun.Lit("chacha8:"))
	used := (s.c/ctrInc)*chunk + s.i
	_ = used
	byteorder.BEPutUint64At(data, 1*8, uint64(used))
	for __moxie_i, seed := range s.seed {
		_ = __moxie_i
		_ = seed
		var i int32 = int32(__moxie_i)
		_ = i
		byteorder.LEPutUint64At(data, (2+i)*8, seed)
	}
	return []byte(data)
}

type errUnmarshalChaCha8 struct {
}

func (*errUnmarshalChaCha8) Error() (msg string) {
	return string(moxierun.Lit("invalid ChaCha8 encoding"))
}

func (*errUnmarshalChaCha8) String() (msg string) {
	return string(func() string {
		__moxie_recv := (&errUnmarshalChaCha8{})
		_ = __moxie_recv
		return __moxie_recv.Error()
	}())
}

func Unmarshal(s *State, data []byte) (err error) {
	if int32(len(data)) != 6*8 || !moxierun.BytesEqual([]byte(moxierun.Reslice(data, int32(0), int32(8))), moxierun.Lit("chacha8:")) {
		return &errUnmarshalChaCha8{}
	}
	used := byteorder.BEUint64At(data, 1*8)
	_ = used
	if used > uint64((ctrMax/ctrInc)*chunk-reseed) {
		return &errUnmarshalChaCha8{}
	}
	s.seed = make([]uint64, 4)
	s.buf = make([]uint64, 32)
	for __moxie_i := range s.seed {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s.seed[i] = byteorder.LEUint64At(data, (2+i)*8)
	}
	s.c = ctrInc * (uint32(used) / chunk)
	block(s.seed, s.buf, s.c)
	s.i = uint32(used) % chunk
	s.n = chunk
	if s.c == ctrMax-ctrInc {
		s.n = chunk - reseed
	}
	return nil
}

//mxtogo:generated stringer
func (v State) String() string {
	return string(moxierun.Render(v))
}
