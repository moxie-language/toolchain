package unique

import (
	"moxieout/moxierun"
	"reflect"
	"unsafe"
)

type handleMapIface interface {
	handleMapIface()
}

type handleMap[T comparable] struct {
	m map[T]Handle[T]
}

func (h *handleMap[T]) handleMapIface() {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unique.(*handleMap[T]).handleMapIface called on nil"))
	}
}

type globalMapStore struct {
	m map[unsafe.Pointer]handleMapIface
}

var globalMaps globalMapStore

func (g *globalMapStore) ensure() {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unique.(*globalMapStore).ensure called on nil"))
	}
	if g.m == nil {
		g.m = map[unsafe.Pointer]handleMapIface{}
	}
}

func (g *globalMapStore) get(typeptr unsafe.Pointer) (hm handleMapIface, ok bool) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unique.(*globalMapStore).get called on nil"))
	}
	hm, ok = g.m[typeptr]
	return hm, ok
}

func (g *globalMapStore) set(typeptr unsafe.Pointer, hm handleMapIface) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unique.(*globalMapStore).set called on nil"))
	}
	g.m[typeptr] = hm
}

type Handle[T any] struct {
	value *T
}

func (h *Handle[T]) Value() (out T) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unique.(*Handle[T]).Value called on nil"))
	}
	return *h.value
}

func Make[T comparable](value T) (out Handle[T]) {

	globalMaps.ensure()

	typeptr := reflect.TypeOf(value)
	_ = typeptr
	var hm handleMap[T]
	_ = hm
	if typeSpecificMapValue, ok := globalMaps.get(typeptr); ok {
		hm = moxierun.Assert[handleMap[T]](typeSpecificMapValue)
	} else {
		hm.m = map[T]Handle[T]{}
		globalMaps.set(typeptr, &hm)
	}

	var handle Handle[T]
	_ = handle
	if h, ok := hm.m[value]; !ok {
		var clone T = value
		_ = clone
		handle.value = &clone
		hm.m[value] = handle
	} else {
		handle = h
	}
	out = handle
	return
}

//mxtogo:generated stringer
func (v globalMapStore) String() string {
	return string(moxierun.Render(v))
}
