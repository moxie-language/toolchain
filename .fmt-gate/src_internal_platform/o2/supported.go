package platform

import "moxieout/moxierun"

type OSArch struct {
	GOOS   []byte
	GOARCH []byte
}

func (p OSArch) String() (s string) {
	return string(moxierun.ConcatN([][]byte{[]byte(p.GOOS), moxierun.Lit("/"), []byte(p.GOARCH)}))
}

func RaceDetectorSupported(goos []byte, goarch []byte) (supported bool) {
	switch {
	case moxierun.BytesEqual(goos, moxierun.Lit("linux")):
		return moxierun.BytesEqual(goarch, moxierun.Lit("amd64")) || moxierun.BytesEqual(goarch, moxierun.Lit("arm64"))
	default:
		return false
	}
	panic("moxie: unreachable")
}

func MSanSupported(goos []byte, goarch []byte) (supported bool) {
	switch {
	case moxierun.BytesEqual(goos, moxierun.Lit("linux")):
		return moxierun.BytesEqual(goarch, moxierun.Lit("amd64")) || moxierun.BytesEqual(goarch, moxierun.Lit("arm64"))
	default:
		return false
	}
	panic("moxie: unreachable")
}

func ASanSupported(goos []byte, goarch []byte) (supported bool) {
	switch {
	case moxierun.BytesEqual(goos, moxierun.Lit("linux")):
		return moxierun.BytesEqual(goarch, moxierun.Lit("arm64")) || moxierun.BytesEqual(goarch, moxierun.Lit("amd64"))
	default:
		return false
	}
	panic("moxie: unreachable")
}

func FuzzSupported(goos []byte, goarch []byte) (supported bool) {
	switch {
	case moxierun.BytesEqual(goos, moxierun.Lit("linux")):
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

func FuzzInstrumented(goos []byte, goarch []byte) (instrumented bool) {
	switch {
	case moxierun.BytesEqual(goarch, moxierun.Lit("amd64")), moxierun.BytesEqual(goarch, moxierun.Lit("arm64")):
		return FuzzSupported(goos, goarch)
	default:
		return false
	}
	panic("moxie: unreachable")
}

func MustLinkExternal(goos []byte, goarch []byte, withCgo bool) (external bool) {
	return false
}

func BuildModeSupported(compiler []byte, buildmode []byte, goos []byte, goarch []byte) (supported bool) {
	if moxierun.BytesEqual(compiler, moxierun.Lit("gccgo")) {
		return true
	}
	di := _distInfo()
	_ = di
	if _, ok := di.GetOK(OSArch{goos, goarch}); !ok {
		return false
	}
	platform := moxierun.ConcatN([][]byte{[]byte(goos), moxierun.Lit("/"), []byte(goarch)})
	_ = platform
	switch {
	case moxierun.BytesEqual(buildmode, moxierun.Lit("archive")):
		return true
	case moxierun.BytesEqual(buildmode, moxierun.Lit("c-archive")):
		if moxierun.BytesEqual(goos, moxierun.Lit("linux")) {
			return moxierun.BytesEqual(goarch, moxierun.Lit("amd64")) || moxierun.BytesEqual(goarch, moxierun.Lit("arm64"))
		}
		return false
	case moxierun.BytesEqual(buildmode, moxierun.Lit("c-shared")):
		switch {
		case moxierun.BytesEqual(platform, moxierun.Lit("linux/amd64")), moxierun.BytesEqual(platform, moxierun.Lit("linux/arm64")):
			return true
		}
		return false
	case moxierun.BytesEqual(buildmode, moxierun.Lit("default")):
		return true
	case moxierun.BytesEqual(buildmode, moxierun.Lit("exe")):
		return true
	case moxierun.BytesEqual(buildmode, moxierun.Lit("pie")):
		switch {
		case moxierun.BytesEqual(platform, moxierun.Lit("linux/amd64")), moxierun.BytesEqual(platform, moxierun.Lit("linux/arm64")):
			return true
		}
		return false
	case moxierun.BytesEqual(buildmode, moxierun.Lit("shared")):
		switch {
		case moxierun.BytesEqual(platform, moxierun.Lit("linux/amd64")), moxierun.BytesEqual(platform, moxierun.Lit("linux/arm64")):
			return true
		}
		return false
	case moxierun.BytesEqual(buildmode, moxierun.Lit("plugin")):
		switch {
		case moxierun.BytesEqual(platform, moxierun.Lit("linux/amd64")), moxierun.BytesEqual(platform, moxierun.Lit("linux/arm64")):
			return true
		}
		return false
	default:
		return false
	}
	panic("moxie: unreachable")
}

func InternalLinkPIESupported(goos []byte, goarch []byte) (supported bool) {
	switch {
	case moxierun.BytesEqual(moxierun.Concat(moxierun.Concat([]byte(goos), moxierun.Lit("/")), goarch), moxierun.Lit("linux/amd64")), moxierun.BytesEqual(moxierun.Concat(moxierun.Concat([]byte(goos), moxierun.Lit("/")), goarch), moxierun.Lit("linux/arm64")):
		return true
	}
	return false
}

func DefaultPIE(goos []byte, goarch []byte, isRace bool) (pie bool) {
	return false
}

func ExecutableHasDWARF(goos []byte, goarch []byte) (hasDWARF bool) {
	return true
}

type osArchInfo struct {
	CgoSupported bool
	FirstClass   bool
	Broken       bool
}

func CgoSupported(goos []byte, goarch []byte) (supported bool) {
	return _distInfo().Get(OSArch{goos, goarch}).CgoSupported
}

func FirstClass(goos []byte, goarch []byte) (firstClass bool) {
	return _distInfo().Get(OSArch{goos, goarch}).FirstClass
}

func Broken(goos []byte, goarch []byte) (broken bool) {
	return _distInfo().Get(OSArch{goos, goarch}).Broken
}
//mxtogo:generated stringer
func (v osArchInfo) String() string {
	return string(moxierun.Render(v))
}
