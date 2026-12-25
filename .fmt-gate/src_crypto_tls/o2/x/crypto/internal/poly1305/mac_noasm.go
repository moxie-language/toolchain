package poly1305

import "moxieout/moxierun"

type mac struct {
	macGeneric
}
//mxtogo:generated stringer
func (v mac) String() string {
	return string(moxierun.Render(v))
}
