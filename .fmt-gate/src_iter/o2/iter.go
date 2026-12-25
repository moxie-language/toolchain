package iter

import (
	"moxieout/internal/race"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

type Seq[V any] func(yield func(V) bool)

type Seq2[K any, V any] func(yield func(K, V) bool)

type coro struct {
}

func newcoro(func(*coro)) (out *coro) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname newcoro is not implemented"))
	panic("moxie: unreachable")
}

func coroswitch(*coro) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname coroswitch is not implemented"))
}

func Pull[V any](seq Seq[V]) (next func() (V, bool), stop func()) {
	var pull struct {
		v          V
		ok         bool
		done       bool
		yieldNext  bool
		seqDone    bool
		racer      int32
		panicValue []byte
	}
	_ = pull

	c := newcoro(func(co *coro) {
		race.Acquire(unsafe.Pointer(&pull.racer))
		if pull.done {
			race.Release(unsafe.Pointer(&pull.racer))
			return
		}
		yield := func(v1 V) bool {
			if pull.done {
				return false
			}
			if !pull.yieldNext {
				moxierun.Fatal(moxierun.Lit("iter.Pull: yield called again before next"))
			}
			pull.yieldNext = false
			pull.v, pull.ok = v1, true
			race.Release(unsafe.Pointer(&pull.racer))
			coroswitch(co)
			race.Acquire(unsafe.Pointer(&pull.racer))
			return !pull.done
		}
		_ = yield

		defer func() {
			if !pull.seqDone {
				pull.panicValue = goexitPanicValue
			}
			pull.done = true
			race.Release(unsafe.Pointer(&pull.racer))
		}()
		seq(yield)
		var v0 V
		_ = v0
		pull.v, pull.ok = v0, false
		pull.seqDone = true
	})
	_ = c
	next = func() (v1 V, ok1 bool) {
		race.Write(unsafe.Pointer(&pull.racer))
		if pull.done {
			return
		}
		if pull.yieldNext {
			moxierun.Fatal(moxierun.Lit("iter.Pull: next called again before yield"))
		}
		pull.yieldNext = true
		race.Release(unsafe.Pointer(&pull.racer))
		coroswitch(c)
		race.Acquire(unsafe.Pointer(&pull.racer))

		if int32(len(pull.panicValue)) != 0 {
			if moxierun.BytesEqual([]byte(pull.panicValue), goexitPanicValue) {

				runtime.Goexit()
			} else {
				moxierun.Fatal(pull.panicValue)
			}
		}
		return pull.v, pull.ok
	}
	stop = func() {
		race.Write(unsafe.Pointer(&pull.racer))
		if !pull.done {
			pull.done = true
			race.Release(unsafe.Pointer(&pull.racer))
			coroswitch(c)
			race.Acquire(unsafe.Pointer(&pull.racer))

			if int32(len(pull.panicValue)) != 0 {
				if moxierun.BytesEqual([]byte(pull.panicValue), goexitPanicValue) {

					runtime.Goexit()
				} else {
					moxierun.Fatal(pull.panicValue)
				}
			}
		}
	}
	return next, stop
}

func Pull2[K any, V any](seq Seq2[K, V]) (next func() (K, V, bool), stop func()) {
	var pull struct {
		k          K
		v          V
		ok         bool
		done       bool
		yieldNext  bool
		seqDone    bool
		racer      int32
		panicValue []byte
	}
	_ = pull

	c := newcoro(func(co *coro) {
		race.Acquire(unsafe.Pointer(&pull.racer))
		if pull.done {
			race.Release(unsafe.Pointer(&pull.racer))
			return
		}
		yield := func(k1 K, v1 V) bool {
			if pull.done {
				return false
			}
			if !pull.yieldNext {
				moxierun.Fatal(moxierun.Lit("iter.Pull2: yield called again before next"))
			}
			pull.yieldNext = false
			pull.k, pull.v, pull.ok = k1, v1, true
			race.Release(unsafe.Pointer(&pull.racer))
			coroswitch(co)
			race.Acquire(unsafe.Pointer(&pull.racer))
			return !pull.done
		}
		_ = yield

		defer func() {
			if !pull.seqDone {
				pull.panicValue = goexitPanicValue
			}
			pull.done = true
			race.Release(unsafe.Pointer(&pull.racer))
		}()
		seq(yield)
		var k0 K
		_ = k0
		var v0 V
		_ = v0
		pull.k, pull.v, pull.ok = k0, v0, false
		pull.seqDone = true
	})
	_ = c
	next = func() (k1 K, v1 V, ok1 bool) {
		race.Write(unsafe.Pointer(&pull.racer))
		if pull.done {
			return
		}
		if pull.yieldNext {
			moxierun.Fatal(moxierun.Lit("iter.Pull2: next called again before yield"))
		}
		pull.yieldNext = true
		race.Release(unsafe.Pointer(&pull.racer))
		coroswitch(c)
		race.Acquire(unsafe.Pointer(&pull.racer))

		if int32(len(pull.panicValue)) != 0 {
			if moxierun.BytesEqual([]byte(pull.panicValue), goexitPanicValue) {

				runtime.Goexit()
			} else {
				moxierun.Fatal(pull.panicValue)
			}
		}
		return pull.k, pull.v, pull.ok
	}
	stop = func() {
		race.Write(unsafe.Pointer(&pull.racer))
		if !pull.done {
			pull.done = true
			race.Release(unsafe.Pointer(&pull.racer))
			coroswitch(c)
			race.Acquire(unsafe.Pointer(&pull.racer))

			if int32(len(pull.panicValue)) != 0 {
				if moxierun.BytesEqual([]byte(pull.panicValue), goexitPanicValue) {

					runtime.Goexit()
				} else {
					moxierun.Fatal(pull.panicValue)
				}
			}
		}
	}
	return next, stop
}

var goexitPanicValue = moxierun.Lit("\x00iter.Goexit")

//mxtogo:generated stringer
func (v coro) String() string {
	return string(moxierun.Render(v))
}
