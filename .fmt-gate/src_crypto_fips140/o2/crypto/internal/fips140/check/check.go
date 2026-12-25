package check

import "moxieout/moxierun"

var Verified = false

//go:linkdata 48 go:fipsinfo
var Linkinfo []byte

var fipsMagic = moxierun.Lit(" Go fipsinfo \xff\x00")
