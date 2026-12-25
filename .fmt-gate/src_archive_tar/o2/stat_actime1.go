package tar

import (
	"moxieout/syscall"
	"moxieout/time"
)

func statAtime(st *syscall.Stat_t) (t time.Time) {
	return time.Unix(st.Atim.Unix())
}

func statCtime(st *syscall.Stat_t) (t time.Time) {
	return time.Unix(st.Ctim.Unix())
}
