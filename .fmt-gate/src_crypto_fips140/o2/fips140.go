package fips140

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/check"
	"moxieout/moxierun"
)

func Enabled() (ok bool) {
	if fips140.Enabled && !check.Verified {
		moxierun.Fatal(moxierun.Lit("crypto/fips140: FIPS 140-3 mode enabled, but integrity check didn't pass"))
	}
	return fips140.Enabled
}
