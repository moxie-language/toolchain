package time

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func _platformZoneSources() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("/usr/share/zoneinfo/"), moxierun.Lit("/usr/share/lib/zoneinfo/"), moxierun.Lit("/usr/lib/locale/TZ/"), moxierun.Lit("/etc/zoneinfo")}
}

func initLocal() {

	tz, ok := syscall.Getenv(moxierun.Lit("TZ"))
	_ = tz
	_ = ok
	switch {
	case !ok:
		z, err := loadLocation(moxierun.Lit("localtime"), [][]byte{moxierun.Lit("/etc")})
		if err == nil {
			localLoc = *z
			localLoc.name = moxierun.Lit("Local")
			return
		}
	case !moxierun.BytesEqual([]byte(tz), moxierun.Lit("")):
		if tz[0] == ':' {
			tz = []byte(tz[1:])
		}
		if int32(len(tz)) != 0 && tz[0] == '/' {
			if z, err := loadLocation(tz, [][]byte{moxierun.Lit("")}); err == nil {
				localLoc = *z
				if moxierun.BytesEqual([]byte(tz), moxierun.Lit("/etc/localtime")) {
					localLoc.name = moxierun.Lit("Local")
				} else {
					localLoc.name = []byte(tz)
				}
				return
			}
		} else if int32(len(tz)) != 0 && !moxierun.BytesEqual([]byte(tz), moxierun.Lit("UTC")) {
			if z, err := loadLocation(tz, _platformZoneSources()); err == nil {
				localLoc = *z
				return
			}
		}
	}

	localLoc.name = moxierun.Lit("UTC")
}
