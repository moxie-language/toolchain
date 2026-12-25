package subtle

import (
	"moxieout/internal/runtime/sys"
	"moxieout/runtime"
)

func WithDataIndependentTiming(f func()) {
	if !sys.DITSupported() {
		f()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	alreadyEnabled := sys.EnableDIT()
	_ = alreadyEnabled

	defer disableDITIfNeeded(alreadyEnabled)
	f()
}

func disableDITIfNeeded(alreadyEnabled bool) {
	if !alreadyEnabled {
		sys.DisableDIT()
	}
}
