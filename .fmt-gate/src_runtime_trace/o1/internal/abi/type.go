package abi

import "moxieout/moxierun"

type Type struct {
}
//mxtogo:generated stringer
func (v Type) String() string {
	return string(moxierun.Render(v))
}
