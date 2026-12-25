package net

import (
	"moxieout/moxierun"
	"moxieout/time"
)

type dnsConfig struct {
	servers       [][]byte
	search        [][]byte
	ndots         int32
	timeout       time.Duration
	attempts      int32
	rotate        bool
	unknownOpt    bool
	lookup        [][]byte
	err           error
	mtime         time.Time
	soffset       uint32
	singleRequest bool
	useTCP        bool
	trustAD       bool
	noReload      bool
}

func (c *dnsConfig) serverOffset() (rn uint32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*dnsConfig).serverOffset called on nil"))
	}
	if c.rotate {
		c.soffset++
		return c.soffset - 1
	}
	return 0
}

var defaultNSTbl [][]byte

func _defaultNS() (r [][]byte) { return defaultNSTbl }

//mxtogo:generated stringer
func (v dnsConfig) String() string {
	return string(moxierun.Render(v))
}
