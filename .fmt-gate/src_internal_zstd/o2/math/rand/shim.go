package rand

// math/rand with Moxie's int32 surface.

import (
	gorand "math/rand"
)

func Intn(n int32) int32 { return int32(gorand.Intn(int(n))) }

func Int31n(n int32) int32 { return int32(gorand.Int31n(n)) }

func Float64() float64 { return gorand.Float64() }

func Float32() float32 { return gorand.Float32() }

func Int31() int32 { return int32(gorand.Int31()) }

func Int63() int64 { return gorand.Int63() }

func Uint32() uint32 { return gorand.Uint32() }

func Uint64() uint64 { return gorand.Uint64() }

func Seed(seed int64) { gorand.Seed(seed) }

type Rand = gorand.Rand

type Source = gorand.Source

func NewSource(seed int64) Source { return gorand.NewSource(seed) }

func New(src Source) *Rand { return gorand.New(src) }

func Perm(n int32) []int32 {
	p := gorand.Perm(int(n))
	out := make([]int32, len(p))
	for i, v := range p {
		out[i] = int32(v)
	}
	return out
}
