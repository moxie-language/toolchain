package sha3

func newDigest(rate int32, outputLen int32, dsbyte byte) (out *Digest) {
	return &Digest{a: make([]byte, 1600/8), rate: rate, outputLen: outputLen, dsbyte: dsbyte}
}

func New224() (ret0 *Digest) { return newDigest(rateK448, 28, dsbyteSHA3) }

func New256() (ret0 *Digest) { return newDigest(rateK512, 32, dsbyteSHA3) }

func New384() (ret0 *Digest) { return newDigest(rateK768, 48, dsbyteSHA3) }

func New512() (ret0 *Digest) { return newDigest(rateK1024, 64, dsbyteSHA3) }

var dsbyteSHA3 byte = 0b00000110

var dsbyteKeccak byte = 0b00000001

var dsbyteShake byte = 0b00011111

var dsbyteCShake byte = 0b00000100

var rateK256 int32 = (1600 - 256) / 8

var rateK448 int32 = (1600 - 448) / 8

var rateK512 int32 = (1600 - 512) / 8

var rateK768 int32 = (1600 - 768) / 8

var rateK1024 int32 = (1600 - 1024) / 8

func NewLegacyKeccak256() (ret0 *Digest) {
	return newDigest(rateK512, 32, dsbyteKeccak)
}

func NewLegacyKeccak512() (ret0 *Digest) {
	return newDigest(rateK1024, 64, dsbyteKeccak)
}
