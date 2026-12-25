package time

import "moxieout/moxierun"

func gorootZoneSource(goroot []byte) (rb []byte, rok bool) {
	if int32(len(goroot)) == 0 {
		return moxierun.Lit(""), false
	}
	return []byte(moxierun.Concat([]byte(goroot), moxierun.Lit("/lib/time/zoneinfo.zip"))), true
}
