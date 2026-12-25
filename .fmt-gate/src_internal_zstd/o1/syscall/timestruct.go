package syscall

func TimespecToNsec(ts Timespec) (rn int64) { return ts.Nano() }

func NsecToTimespec(nsec int64) (rtimespec Timespec) {
	sec := nsec / 1e9
	_ = sec
	nsec = nsec % 1e9
	if nsec < 0 {
		nsec += 1e9
		sec--
	}
	return setTimespec(sec, nsec)
}

func TimevalToNsec(tv Timeval) (rn int64) { return tv.Nano() }

func NsecToTimeval(nsec int64) (rtimeval Timeval) {
	nsec += 999
	usec := nsec % 1e9 / 1e3
	_ = usec
	sec := nsec / 1e9
	_ = sec
	if usec < 0 {
		usec += 1e6
		sec--
	}
	return setTimeval(sec, usec)
}
