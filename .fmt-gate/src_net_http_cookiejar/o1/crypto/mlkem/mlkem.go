package mlkem

import (
	"moxieout/crypto"
	"moxieout/crypto/internal/fips140/mlkem"
	"moxieout/moxierun"
)

var SharedKeySize int32 = 32

var SeedSize int32 = 64

var CiphertextSize768 int32 = 1088

var EncapsulationKeySize768 int32 = 1184

var CiphertextSize1024 int32 = 1568

var EncapsulationKeySize1024 int32 = 1568

type DecapsulationKey768 struct {
	key *mlkem.DecapsulationKey768
}

func GenerateKey768() (out *DecapsulationKey768, derr error) {
	key, err := mlkem.GenerateKey768()
	_ = key
	_ = err
	if err != nil {
		return nil, err
	}
	return &DecapsulationKey768{key}, nil
}

func NewDecapsulationKey768(seed []byte) (out *DecapsulationKey768, derr error) {
	key, err := mlkem.NewDecapsulationKey768(seed)
	_ = key
	_ = err
	if err != nil {
		return nil, err
	}
	return &DecapsulationKey768{key}, nil
}

func (dk *DecapsulationKey768) Bytes() (b []byte) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).Bytes called on nil"))
	}
	return []byte(dk.key.Bytes())
}

func (dk *DecapsulationKey768) Decapsulate(ciphertext []byte) (sharedKey []byte, err error) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).Decapsulate called on nil"))
	}
	return dk.key.Decapsulate(ciphertext)
}

func (dk *DecapsulationKey768) EncapsulationKey() (out *EncapsulationKey768) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).EncapsulationKey called on nil"))
	}
	return &EncapsulationKey768{dk.key.EncapsulationKey()}
}

func (dk *DecapsulationKey768) Encapsulator() (out crypto.Encapsulator) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey768).Encapsulator called on nil"))
	}
	return dk.EncapsulationKey()
}

type EncapsulationKey768 struct {
	key *mlkem.EncapsulationKey768
}

func NewEncapsulationKey768(encapsulationKey []byte) (out *EncapsulationKey768, derr error) {
	key, err := mlkem.NewEncapsulationKey768(encapsulationKey)
	_ = key
	_ = err
	if err != nil {
		return nil, err
	}
	return &EncapsulationKey768{key}, nil
}

func (ek *EncapsulationKey768) Bytes() (b []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).Bytes called on nil"))
	}
	return []byte(ek.key.Bytes())
}

func (ek *EncapsulationKey768) Encapsulate() (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey768).Encapsulate called on nil"))
	}
	return ek.key.Encapsulate()
}

type DecapsulationKey1024 struct {
	key *mlkem.DecapsulationKey1024
}

func GenerateKey1024() (out *DecapsulationKey1024, derr error) {
	key, err := mlkem.GenerateKey1024()
	_ = key
	_ = err
	if err != nil {
		return nil, err
	}
	return &DecapsulationKey1024{key}, nil
}

func NewDecapsulationKey1024(seed []byte) (out *DecapsulationKey1024, derr error) {
	key, err := mlkem.NewDecapsulationKey1024(seed)
	_ = key
	_ = err
	if err != nil {
		return nil, err
	}
	return &DecapsulationKey1024{key}, nil
}

func (dk *DecapsulationKey1024) Bytes() (b []byte) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).Bytes called on nil"))
	}
	return []byte(dk.key.Bytes())
}

func (dk *DecapsulationKey1024) Decapsulate(ciphertext []byte) (sharedKey []byte, err error) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).Decapsulate called on nil"))
	}
	return dk.key.Decapsulate(ciphertext)
}

func (dk *DecapsulationKey1024) EncapsulationKey() (out *EncapsulationKey1024) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).EncapsulationKey called on nil"))
	}
	return &EncapsulationKey1024{dk.key.EncapsulationKey()}
}

func (dk *DecapsulationKey1024) Encapsulator() (out crypto.Encapsulator) {
	if dk == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*DecapsulationKey1024).Encapsulator called on nil"))
	}
	return dk.EncapsulationKey()
}

type EncapsulationKey1024 struct {
	key *mlkem.EncapsulationKey1024
}

func NewEncapsulationKey1024(encapsulationKey []byte) (out *EncapsulationKey1024, derr error) {
	key, err := mlkem.NewEncapsulationKey1024(encapsulationKey)
	_ = key
	_ = err
	if err != nil {
		return nil, err
	}
	return &EncapsulationKey1024{key}, nil
}

func (ek *EncapsulationKey1024) Bytes() (b []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).Bytes called on nil"))
	}
	return []byte(ek.key.Bytes())
}

func (ek *EncapsulationKey1024) Encapsulate() (sharedKey []byte, ciphertext []byte) {
	if ek == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mlkem.(*EncapsulationKey1024).Encapsulate called on nil"))
	}
	return ek.key.Encapsulate()
}

//mxtogo:generated stringer
func (v DecapsulationKey768) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v EncapsulationKey768) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DecapsulationKey1024) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v EncapsulationKey1024) String() string {
	return string(moxierun.Render(v))
}
