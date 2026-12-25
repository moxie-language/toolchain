package syscall

import "moxieout/moxierun"

type rlimitState struct {
	origNofile *Rlimit
	inited     bool
}

var rlimitHolder *rlimitState

func (rs *rlimitState) ensure() {
	if rs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*rlimitState).ensure called on nil"))
	}
	if rs.inited {
		return
	}
	rs.inited = true
	var lim Rlimit
	_ = lim
	if err := Getrlimit(RLIMIT_NOFILE, &lim); err == nil && lim.Max > 0 && lim.Cur < lim.Max-1 {
		rs.origNofile = &lim
		nlim := lim
		_ = nlim
		nlim.Cur = nlim.Max - 1
		adjustFileLimit(&nlim)
		setrlimit(RLIMIT_NOFILE, &nlim)
	}
}

func (rs *rlimitState) clear() {
	if rs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*rlimitState).clear called on nil"))
	}
	rs.origNofile = nil
}

func ensureRlimit() { rlimitHolder.ensure() }

func Setrlimit(resource int32, rlim *Rlimit) (rerr error) {
	if resource == RLIMIT_NOFILE {
		rlimitHolder.clear()
	}
	return setrlimit(resource, rlim)
}
//mxtogo:generated stringer
func (v rlimitState) String() string {
	return string(moxierun.Render(v))
}
