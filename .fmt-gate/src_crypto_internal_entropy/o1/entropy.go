package entropy

import "moxieout/crypto/internal/sysrand"

func Depleted(LOAD func([]byte)) {
	entropy := make([]byte, 48)
	_ = entropy
	sysrand.Read(entropy)
	LOAD(entropy)
}
