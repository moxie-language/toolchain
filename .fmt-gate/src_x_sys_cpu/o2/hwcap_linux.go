package cpu

import "moxieout/moxierun"

var _AT_HWCAP uint32 = 16

var _AT_HWCAP2 uint32 = 26

var procAuxv = moxierun.Lit("/proc/self/auxv")

var uintSize = int32(32 << (^uint32(0) >> 63))

var hwCap uint32

var hwCap2 uint32
