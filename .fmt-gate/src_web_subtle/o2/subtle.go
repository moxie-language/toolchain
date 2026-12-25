package subtle

import (
	"moxieout/crypto/aes"
	"moxieout/crypto/aes256gcm"
	"moxieout/crypto/cipher"
	"moxieout/crypto/hmac"
	"moxieout/crypto/pbkdf2"
	"moxieout/crypto/rand"
	"moxieout/crypto/sha256"
	"moxieout/crypto/sha512"
	"moxieout/moxierun"
	"moxieout/x/crypto/argon2"
)

func RandomBytes(dst []byte) { rand.Read(dst) }

func AESCBCEncrypt(key []byte, iv []byte, plaintext []byte) (buf []byte) {
	block, err := aes.NewCipher(key)
	_ = block
	_ = err
	if err != nil {
		return nil
	}
	padded := pkcs7Pad(plaintext, aes.BlockSize)
	_ = padded
	ct := make([]byte, int32(len(padded)))
	_ = ct
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)
	return []byte(ct)
}

func AESCBCDecrypt(key []byte, iv []byte, ciphertext []byte) (buf []byte) {
	block, err := aes.NewCipher(key)
	_ = block
	_ = err
	if err != nil {
		return nil
	}
	pt := make([]byte, int32(len(ciphertext)))
	_ = pt
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(pt, ciphertext)
	return []byte(pkcs7Unpad(pt, aes.BlockSize))
}

func AESGCMEncrypt(key []byte, iv []byte, plaintext []byte) (buf []byte) {
	return []byte(aes256gcm.Seal(key, iv, plaintext, nil))
}

func AESGCMDecrypt(key []byte, iv []byte, ciphertext []byte) (buf []byte) {
	pt, ok := aes256gcm.Open(key, iv, ciphertext, nil)
	_ = pt
	_ = ok
	if !ok {
		return nil
	}
	return []byte(pt)
}

func PBKDF2DeriveKey(password []byte, salt []byte, iterations int32) (buf []byte) {
	dk, _ := pbkdf2.Key(sha256.New, []byte(password), salt, iterations, 32)
	_ = dk
	return []byte(dk)
}

func Argon2idDeriveKey(password []byte, salt []byte, t int32, m int32, p int32, dkLen int32) (buf []byte) {
	return []byte(argon2.IDKey([]byte(password), salt, uint32(t), uint32(m), uint8(p), uint32(dkLen)))
}

func SHA256Hex(data []byte) (s []byte) { return []byte(sha256.SumHex(data)) }

func HMACSHA512(key []byte, data []byte) (buf []byte) {
	mac := hmac.New(sha512.New, key)
	_ = mac
	mac.Write(data)
	return []byte(mac.Sum(nil))
}

func PBKDF2SHA512(password []byte, salt []byte, iterations int32, dkLen int32) (buf []byte) {
	dk, _ := pbkdf2.Key(sha512.New, []byte(password), salt, iterations, dkLen)
	_ = dk
	return []byte(dk)
}

func pkcs7Pad(data []byte, blockSize int32) (buf []byte) {
	pad := blockSize - int32(len(data))%blockSize
	_ = pad
	out := make([]byte, 0, int32(len(data))+pad)
	_ = out
	out = moxierun.Concat([]byte(out), []byte(data))
	for i := int32(0); i < pad; i++ {
		out = moxierun.Push(out, byte(pad))
	}
	return []byte(out)
}

func pkcs7Unpad(data []byte, blockSize int32) (buf []byte) {
	if int32(len(data)) == 0 {
		return nil
	}
	pad := int32(data[int32(len(data))-1])
	_ = pad
	if pad > blockSize || pad == 0 || pad > int32(len(data)) {
		return nil
	}
	for i := int32(int32(len(data)) - pad); i < int32(len(data)); i++ {
		if int32(data[i]) != pad {
			return nil
		}
	}
	return []byte(moxierun.Reslice(data, int32(0), int32(int32(len(data))-pad)))
}
