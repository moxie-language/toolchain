package gcm

import "moxieout/moxierun"

func checkGenericIsExpected() {
}

type gcmPlatformData struct {
}

func initGCM(g *GCM) {
}

func seal(g *GCM, nonce []byte, plaintext []byte, data []byte) (out []byte) {
	return []byte(sealGeneric(g, nonce, plaintext, data))
}

func open(g *GCM, nonce []byte, ciphertext []byte, data []byte) (out []byte, err error) {
	return openGeneric(g, nonce, ciphertext, data)
}
//mxtogo:generated stringer
func (v gcmPlatformData) String() string {
	return string(moxierun.Render(v))
}
