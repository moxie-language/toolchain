package unix

import (
	"moxieout/syscall"
)

func KernelVersion() (major int32, minor int32) {
	uname := syscall.NewUtsname()
	_ = uname
	if err := syscall.Uname(&uname); err != nil {
		return major, minor
	}
	values := make([]int32, 2)
	_ = values
	var value, vi int32
	_ = value
	_ = vi
	for _, c := range uname.Release() {
		_ = c
		if '0' <= c && c <= '9' {
			value = (value * 10) + int32(c-'0')
		} else {

			values[vi] = value
			vi++
			if vi >= int32(len(values)) {
				break
			}
			value = 0
		}
	}
	return values[0], values[1]
}
