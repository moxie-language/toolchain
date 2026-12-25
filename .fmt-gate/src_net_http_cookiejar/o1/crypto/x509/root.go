package x509

import "moxieout/moxierun"

var rootsDone bool

var systemRoots *CertPool

var systemRootsErr error

var fallbacksSet bool

func systemRootsPool() (rcertPool *CertPool) {
	initSystemRootsOnce()
	return systemRoots
}

func initSystemRootsOnce() {
	if !rootsDone {
		rootsDone = true
		initSystemRoots()
	}
}

func initSystemRoots() {
	systemRoots, systemRootsErr = loadSystemRoots()
	if systemRootsErr != nil {
		systemRoots = nil
	}
}

func SetFallbackRoots(roots *CertPool) {
	if roots == nil {
		moxierun.Fatal(moxierun.Lit("roots must be non-nil"))
	}

	_ = systemRootsPool()
	initSetFallbackRoots(roots)
}

func initSetFallbackRoots(roots *CertPool) {
	if fallbacksSet {
		moxierun.Fatal(moxierun.Lit("SetFallbackRoots has already been called"))
	}
	fallbacksSet = true
	if systemRoots != nil && (systemRoots.len() > 0 || systemRoots.systemPool) {
		return
	}
	systemRoots, systemRootsErr = roots, nil
}
