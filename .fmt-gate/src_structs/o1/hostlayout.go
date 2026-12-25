package structs

import "moxieout/moxierun"

type HostLayout struct {
	_ hostLayout
}

type hostLayout struct {
}
//mxtogo:generated stringer
func (v HostLayout) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v hostLayout) String() string {
	return string(moxierun.Render(v))
}
