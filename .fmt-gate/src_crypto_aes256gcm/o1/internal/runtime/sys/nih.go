package sys

import "moxieout/moxierun"

type nih struct {
}

type NotInHeap struct {
	_ nih
}
//mxtogo:generated stringer
func (v nih) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v NotInHeap) String() string {
	return string(moxierun.Render(v))
}
