package cpu

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

func parseRelease(rel []byte) (major int32, minor int32, patch int32, ok bool) {

	for i := range int32(len(rel)) {
		_ = i
		if rel[i] == '-' || rel[i] == '+' {
			rel = moxierun.Resize(rel, i)
			break
		}
	}
	next := func() (int32, bool) {
		for i := range int32(len(rel)) {
			_ = i
			if rel[i] == '.' {
				v, e := strconv.Atoi(moxierun.Reslice(rel, int32(0), int32(i)))
				_ = v
				_ = e
				rel = moxierun.Reslice(rel, int32(i+1), int32(len(rel)))
				return v, e == nil
			}
		}
		ver, err := strconv.Atoi(rel)
		_ = ver
		_ = err
		rel = moxierun.Lit("")
		return ver, err == nil
	}
	_ = next
	if major, ok = next(); !ok || int32(len(rel)) == 0 {
		return major, minor, patch, ok
	}
	if minor, ok = next(); !ok || int32(len(rel)) == 0 {
		return major, minor, patch, ok
	}
	patch, ok = next()
	return major, minor, patch, ok
}
