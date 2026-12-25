package net

import (
	"moxieout/internal/itoa"
	"moxieout/moxierun"
	"moxieout/time"
)

type Interface struct {
	Index        int32
	MTU          int32
	Name         []byte
	HardwareAddr HardwareAddr
	Flags        Flags
}

type Flags uint32

const (
	FlagUp           Flags = 1 << 0
	FlagBroadcast          = Flags(1 << 1)
	FlagLoopback           = Flags(1 << 2)
	FlagPointToPoint       = Flags(1 << 3)
	FlagMulticast          = Flags(1 << 4)
	FlagRunning            = Flags(1 << 5)
)

func (f Flags) String() (rs string) {
	s := moxierun.Lit("")
	_ = s
	fn := _flagNames()
	_ = fn
	for __moxie_i, name := range fn {
		_ = __moxie_i
		_ = name
		var i int32 = int32(__moxie_i)
		_ = i
		if f&(1<<uint32(i)) != 0 {
			if int32(len(s)) != 0 {
				s = moxierun.Concat([]byte(s), moxierun.Lit("|"))
			}
			s = moxierun.Concat([]byte(s), []byte(name))
		}
	}
	if int32(len(s)) == 0 {
		s = moxierun.Lit("0")
	}
	return string(s)
}

func (ifi *Interface) Addrs() (raddr []Addr, rerr error) {
	if ifi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Interface).Addrs called on nil"))
	}
	if ifi == nil {
		return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: errInvalidInterface}
	}
	ifat, err := interfaceAddrTable(ifi)
	_ = ifat
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: err}
	}
	return moxierun.Clone(ifat), err
}

func (ifi *Interface) MulticastAddrs() (raddr []Addr, rerr error) {
	if ifi == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Interface).MulticastAddrs called on nil"))
	}
	if ifi == nil {
		return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: errInvalidInterface}
	}
	ifat, err := interfaceMulticastAddrTable(ifi)
	_ = ifat
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: err}
	}
	return moxierun.Clone(ifat), err
}

func Interfaces() (rinterface []Interface, rerr error) {
	ift, err := interfaceTable(0)
	_ = ift
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: err}
	}
	if int32(len(ift)) != 0 {
		func() bool {
			__moxie_recv := _zoneCache()
			_ = __moxie_recv
			return __moxie_recv.update(ift, false)
		}()
	}
	return moxierun.Clone(ift), nil
}

func InterfaceAddrs() (raddr []Addr, rerr error) {
	ifat, err := interfaceAddrTable(nil)
	_ = ifat
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: err}
	}
	return moxierun.Clone(ifat), err
}

func InterfaceByIndex(index int32) (rinterface *Interface, rerr error) {
	if index <= 0 {
		return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: errInvalidInterfaceIndex}
	}
	ift, err := interfaceTable(index)
	_ = ift
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: err}
	}
	ifi, err := interfaceByIndex(ift, index)
	_ = ifi
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: err}
	}
	return ifi, err
}

func interfaceByIndex(ift []Interface, index int32) (rinterface *Interface, rerr error) {
	for _, ifi := range ift {
		_ = ifi
		if index == ifi.Index {
			return &ifi, nil
		}
	}
	return nil, errNoSuchInterface
}

func InterfaceByName(name []byte) (rinterface *Interface, rerr error) {
	if int32(len(name)) == 0 {
		return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: errInvalidInterfaceName}
	}
	ift, err := interfaceTable(0)
	_ = ift
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: err}
	}
	if int32(len(ift)) != 0 {
		func() bool {
			__moxie_recv := _zoneCache()
			_ = __moxie_recv
			return __moxie_recv.update(ift, false)
		}()
	}
	for _, ifi := range ift {
		_ = ifi
		if moxierun.BytesEqual(name, ifi.Name) {
			return &ifi, nil
		}
	}
	return nil, &OpError{Op: moxierun.Lit("route"), Net: moxierun.Lit("ip+net"), Source: nil, Addr: nil, Err: errNoSuchInterface}
}

type ipv6ZoneCache struct {
	lastFetched time.Time
	toIndex     map[string]int32
	toName      map[int32][]byte
}

var zoneCache ipv6ZoneCache

type zoneCacheDoneState struct {
	done bool
}

var zoneCacheDone = &zoneCacheDoneState{}

func initZoneCache() {
	zoneCache.toIndex = map[string]int32{}
	zoneCache.toName = map[int32][]byte{}
}

func _zoneCache() (ripv6ZoneCache *ipv6ZoneCache) {
	if !zoneCacheDone.done {
		zoneCacheDone.done = true
		initZoneCache()
	}
	return &zoneCache
}

func (zc *ipv6ZoneCache) update(ift []Interface, force bool) (updated bool) {
	if zc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ipv6ZoneCache).update called on nil"))
	}
	now := time.Now()
	_ = now
	if !force && zc.lastFetched.After(now.Add(-60*time.Second)) {
		return false
	}
	zc.lastFetched = now
	if int32(len(ift)) == 0 {
		var err error
		_ = err
		if ift, err = interfaceTable(0); err != nil {
			return false
		}
	}
	zc.toIndex = map[string]int32{}
	zc.toName = map[int32][]byte{}
	for _, ifi := range ift {
		_ = ifi
		if int32(len(ifi.Name)) != 0 {
			zc.toIndex[string(ifi.Name)] = ifi.Index
			if _, ok := zc.toName[ifi.Index]; !ok {
				zc.toName[ifi.Index] = ifi.Name
			}
		}
	}
	return true
}

func (zc *ipv6ZoneCache) name(index int32) (rb []byte) {
	if zc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ipv6ZoneCache).name called on nil"))
	}
	if index == 0 {
		return moxierun.Lit("")
	}
	updated := zc.update(nil, false)
	_ = updated
	name, ok := zc.toName[index]
	_ = name
	_ = ok
	if !ok && !updated {
		zc.update(nil, true)
		name, ok = zc.toName[index]
	}
	if !ok {

		name = []byte(itoa.Uitoa(uint32(index)))
	}
	return []byte(name)
}

func (zc *ipv6ZoneCache) index(name []byte) (rn int32) {
	if zc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ipv6ZoneCache).index called on nil"))
	}
	if int32(len(name)) == 0 {
		return 0
	}
	updated := zc.update(nil, false)
	_ = updated
	index, ok := zc.toIndex[string(name)]
	_ = index
	_ = ok
	if !ok && !updated {
		zc.update(nil, true)
		index, ok = zc.toIndex[string(name)]
	}
	if !ok {

		index, _, _ = dtoi(name)
	}
	return index
}

var flagNamesTbl [][]byte

func _flagNames() (r [][]byte) { return flagNamesTbl }

//mxtogo:generated stringer
func (v Interface) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ipv6ZoneCache) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v zoneCacheDoneState) String() string {
	return string(moxierun.Render(v))
}
