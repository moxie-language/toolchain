package chainhash

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/crypto/sha256"
	"moxieout/encoding/hex"
)

var HashSize int32 = 32

var MaxHashStringSize int32 = HashSize * 2

var TagBIP0340Challenge = moxierun.Lit("BIP0340/challenge")

var TagBIP0340Aux = moxierun.Lit("BIP0340/aux")

var TagBIP0340Nonce = moxierun.Lit("BIP0340/nonce")

var TagTapSighash = moxierun.Lit("TapSighash")

var TagTapLeaf = moxierun.Lit("TapLeaf")

var TagTapBranch = moxierun.Lit("TapBranch")

var TagTapTweak = moxierun.Lit("TapTweak")

func _precomputedTags() (m map[string]Hash) {
	return map[string]Hash{"BIP0340/challenge": hashOf(sha256.Sum256(TagBIP0340Challenge)), "BIP0340/aux": hashOf(sha256.Sum256(TagBIP0340Aux)), "BIP0340/nonce": hashOf(sha256.Sum256(TagBIP0340Nonce)), "TapSighash": hashOf(sha256.Sum256(TagTapSighash)), "TapLeaf": hashOf(sha256.Sum256(TagTapLeaf)), "TapBranch": hashOf(sha256.Sum256(TagTapBranch)), "TapTweak": hashOf(sha256.Sum256(TagTapTweak))}
}

var ErrHashStrSize error

type Hash []byte

func hashOf(b []byte) (h Hash) {
	h = make([]byte, HashSize)
	copy(h, b)
	return h
}

func (hash Hash) String() (s string) {
	rev := hash.CloneBytes()
	_ = rev
	for i := int32(0); i < HashSize/2; i++ {
		rev[i], rev[HashSize-1-i] = rev[HashSize-1-i], rev[i]
	}
	return string(hex.EncodeToString(rev))
}

func (hash *Hash) CloneBytes() (b []byte) {
	if hash == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chainhash.(*Hash).CloneBytes called on nil"))
	}
	newHash := make([]byte, HashSize)
	_ = newHash
	copy(newHash, *hash)
	return []byte(newHash)
}

func (hash *Hash) SetBytes(newHash []byte) (derr error) {
	if hash == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chainhash.(*Hash).SetBytes called on nil"))
	}
	var nhlen int32 = int32(len(newHash))
	_ = nhlen
	if nhlen != HashSize {
		return fmt.Errorf(moxierun.Lit("invalid hash length of %v, want %v"), nhlen, HashSize)
	}
	*hash = make([]byte, HashSize)
	copy(*hash, newHash)
	return nil
}

func (hash *Hash) IsEqual(target *Hash) (ok bool) {
	if hash == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chainhash.(*Hash).IsEqual called on nil"))
	}
	if moxierun.BytesEqual(*hash, nil) && target == nil {
		return true
	}
	if moxierun.BytesEqual(*hash, nil) || target == nil {
		return false
	}
	return moxierun.BytesEqual(*hash, *target)
}

func (hash *Hash) MarshalJSON() (buf []byte, derr error) {
	if hash == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chainhash.(*Hash).MarshalJSON called on nil"))
	}
	s := hash.String()
	_ = s
	b := make([]byte, 0, int32(len(s))+2)
	_ = b
	b = moxierun.Push(b, '"')
	b = moxierun.Push(b, []byte(s)...)
	b = moxierun.Push(b, '"')
	return []byte(b), nil
}

func (hash *Hash) UnmarshalJSON(input []byte) (derr error) {
	if hash == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chainhash.(*Hash).UnmarshalJSON called on nil"))
	}
	if int32(len(input)) > 0 && input[0] == '[' {
		return decodeLegacy(hash, input)
	}

	if int32(len(input)) >= 2 && input[0] == '"' && input[int32(len(input))-1] == '"' {
		input = moxierun.Reslice(input, int32(1), int32(int32(len(input))-1))
	}
	newHash, err := NewHashFromStr(input)
	_ = newHash
	_ = err
	if err != nil {
		return err
	}
	return hash.SetBytes(*newHash)
}

func NewHash(newHash []byte) (out *Hash, derr error) {
	var sh Hash
	_ = sh
	err := sh.SetBytes(newHash)
	_ = err
	if err != nil {
		return nil, err
	}
	return &sh, err
}

func TaggedHash(tag []byte, msgs ...[]byte) (out *Hash) {

	shaTag, ok := _precomputedTags()[string(tag)]
	_ = shaTag
	_ = ok
	if !ok {
		shaTag = hashOf(sha256.Sum256(tag))
	}

	h := sha256.New()
	_ = h
	h.Write(moxierun.Reslice(shaTag, int32(0), int32(len(shaTag))))
	h.Write(moxierun.Reslice(shaTag, int32(0), int32(len(shaTag))))
	for _, msg := range msgs {
		_ = msg
		h.Write(msg)
	}
	taggedHash := h.Sum(nil)
	_ = taggedHash

	hash, _ := NewHash(taggedHash)
	_ = hash
	return hash
}

func NewHashFromStr(hash []byte) (out *Hash, derr error) {
	var h Hash
	_ = h
	ret := &h
	_ = ret
	err := Decode(ret, []byte(hash))
	_ = err
	if err != nil {
		return nil, err
	}
	return ret, nil
}

func Decode(dst *Hash, src []byte) (derr error) {
	*dst = make([]byte, HashSize)

	if int32(len(src)) > MaxHashStringSize {
		return ErrHashStrSize
	}

	var srcBytes []byte
	_ = srcBytes
	if int32(len(src))%2 == 0 {
		srcBytes = []byte(src)
	} else {
		srcBytes = make([]byte, 1+int32(len(src)))
		srcBytes[0] = '0'
		mxutil.CopyAt(srcBytes, 1, []byte(src))
	}

	reversedHash := make([]byte, HashSize)
	_ = reversedHash
	n := hex.DecodedLen(int32(len(srcBytes)))
	_ = n
	decoded := make([]byte, n)
	_ = decoded
	_, err := hex.Decode(decoded, srcBytes)
	_ = err
	mxutil.CopyAt(reversedHash, HashSize-n, decoded)
	if err != nil {
		return err
	}

	for __moxie_i, b := range moxierun.Reslice(reversedHash, int32(0), int32(HashSize/2)) {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		(*dst)[i], (*dst)[HashSize-1-i] = reversedHash[HashSize-1-i], b
	}
	return nil
}

func decodeLegacy(dst *Hash, src []byte) (derr error) {

	if int32(len(src)) < 2 || src[0] != '[' || src[int32(len(src))-1] != ']' {
		return fmt.Errorf(moxierun.Lit("invalid legacy hash encoding"))
	}

	pos := int32(1)
	_ = pos
	end := int32(int32(len(src))) - 1
	_ = end
	hashBytes := make([]byte, HashSize)
	_ = hashBytes
	var idx int32 = 0
	_ = idx
	for pos < end && idx < HashSize {

		for pos < end && (src[pos] == ',' || src[pos] == ' ') {
			pos++
		}
		if pos >= end {
			break
		}

		var n int32
		_ = n
		for pos < end && src[pos] >= '0' && src[pos] <= '9' {
			n = n*10 + int32(src[pos]-'0')
			pos++
		}
		hashBytes[idx] = byte(n)
		idx++
	}
	if idx != HashSize {
		return ErrHashStrSize
	}
	return dst.SetBytes(moxierun.Reslice(hashBytes, int32(0), int32(len(hashBytes))))
}

func init() {
	ErrHashStrSize = errors.New(moxierun.Lit("max hash string length is 64 bytes"))
}
