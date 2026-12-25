package gcm

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/fips140/aes"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type CounterKDF struct {
	mac CMAC
}

func NewCounterKDF(b *aes.Block) (ret0 *CounterKDF) {
	return &CounterKDF{mac: *NewCMAC(b)}
}

func (kdf *CounterKDF) DeriveKey(label byte, context []byte) (ret0 []byte) {
	if kdf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gcm.(*CounterKDF).DeriveKey called on nil"))
	}
	fips140.RecordApproved()
	output := make([]byte, 2*aes.BlockSize)
	_ = output
	input := make([]byte, aes.BlockSize)
	_ = input
	input[2] = label
	mxutil.CopyAt(input, 4, context)
	input[1] = 0x01
	K1 := kdf.mac.MAC(input)
	_ = K1
	input[1] = 0x02
	K2 := kdf.mac.MAC(input)
	_ = K2
	mxutil.CopyAt(output, 0, K1)
	mxutil.CopyAt(output, aes.BlockSize, K2)
	return []byte(output)
}

//mxtogo:generated stringer
func (v CounterKDF) String() string {
	return string(moxierun.Render(v))
}
