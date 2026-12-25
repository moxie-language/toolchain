package unix

import "moxieout/moxierun"

type siErrnoCode struct {
	Errno int32
	Code  int32
}
//mxtogo:generated stringer
func (v siErrnoCode) String() string {
	return string(moxierun.Render(v))
}
