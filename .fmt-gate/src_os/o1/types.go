package os

import "moxieout/moxierun"

type File struct {
	*file
}
//mxtogo:generated stringer
func (v File) String() string {
	return string(moxierun.Render(v))
}
