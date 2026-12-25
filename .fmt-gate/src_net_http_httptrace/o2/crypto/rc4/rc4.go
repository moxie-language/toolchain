package rc4

import (
	"moxieout/crypto/internal/fips140/alias"
	"moxieout/crypto/internal/fips140only"
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Cipher struct {
	s []uint32
	i uint8
	j uint8
}

type KeySizeError int32

func (k KeySizeError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("crypto/rc4: invalid key size "), []byte(strconv.Itoa(int32(k)))))
}

func (k KeySizeError) String() (msg string) { return string(k.Error()) }

func NewCipher(key []byte) (out *Cipher, err error) {
	if fips140only.Enabled {
		return nil, errors.New(moxierun.Lit("crypto/rc4: use of RC4 is not allowed in FIPS 140-only mode"))
	}
	var k int32 = int32(len(key))
	_ = k
	if k < 1 || k > 256 {
		ke := KeySizeError(k)
		_ = ke
		return nil, &ke
	}
	var c Cipher
	_ = c
	c.s = make([]uint32, 256)
	for i := int32(0); i < 256; i++ {
		c.s[i] = uint32(i)
	}
	var j uint8 = 0
	_ = j
	for i := int32(0); i < 256; i++ {
		j += uint8(c.s[i]) + key[i%k]
		c.s[i], c.s[j] = c.s[j], c.s[i]
	}
	return &c, nil
}

func (c *Cipher) Reset() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rc4.(*Cipher).Reset called on nil"))
	}
	for __moxie_i := range c.s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		c.s[i] = 0
	}
	c.i, c.j = 0, 0
}

func (c *Cipher) XORKeyStream(dst []byte, src []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rc4.(*Cipher).XORKeyStream called on nil"))
	}
	if int32(len(src)) == 0 {
		return
	}

	if alias.InexactOverlapLen(dst, int32(len(src)), src, int32(len(src))) {
		moxierun.Fatal(moxierun.Lit("crypto/rc4: invalid buffer overlap"))
	}
	i, j := c.i, c.j
	_ = i
	_ = j
	var n int32 = int32(len(src))
	_ = n

	var x, y uint8
	_ = x
	_ = y
	for k := int32(0); k < n; k++ {
		i += 1
		x = uint8(c.s[i])
		j += uint8(x)
		y = uint8(c.s[j])

		c.s[i], c.s[j] = uint32(y), uint32(x)
		dst[k] = src[k] ^ uint8(c.s[uint8(x+y)])
	}
	c.i, c.j = i, j
}

//mxtogo:generated stringer
func (v Cipher) String() string {
	return string(moxierun.Render(v))
}
