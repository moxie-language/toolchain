package bech32

import (
	"moxieout/bytes"
	"moxieout/moxierun"
)

var Charset = moxierun.Lit("qpzry9x8gf2tvdw0s3jn54khce6mua7l")

func _gen() (gen []int32) {
	return []int32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
}

func toBytes(chars []byte) (out []byte, derr error) {
	decoded := make([]byte, 0, int32(len(chars)))
	_ = decoded
	for i := int32(0); i < int32(len(chars)); i++ {
		index := bytes.IndexByte(Charset, chars[i])
		_ = index
		if index < 0 {
			nse := ErrNonCharsetChar(chars[i])
			_ = nse
			return nil, &nse
		}
		decoded = moxierun.Push(decoded, byte(index))
	}
	return []byte(decoded), nil
}

func bech32Polymod(hrp []byte, values []byte, checksum []byte) (poly int32) {
	gen := _gen()
	_ = gen
	var check int32 = 1
	_ = check

	for i := int32(0); i < int32(len(hrp)); i++ {
		var b int32 = check >> 25
		_ = b
		hiBits := int32(hrp[i]) >> 5
		_ = hiBits
		check = (check&0x1ffffff)<<5 ^ hiBits
		for j := int32(0); j < 5; j++ {
			if (b>>uint32(j))&1 == 1 {
				check ^= gen[j]
			}
		}
	}
	var top int32 = check >> 25
	_ = top
	check = (check & 0x1ffffff) << 5
	for i := int32(0); i < 5; i++ {
		if (top>>uint32(i))&1 == 1 {
			check ^= gen[i]
		}
	}

	for i := int32(0); i < int32(len(hrp)); i++ {
		var b int32 = check >> 25
		_ = b
		loBits := int32(hrp[i]) & 31
		_ = loBits
		check = (check&0x1ffffff)<<5 ^ loBits
		for j := int32(0); j < 5; j++ {
			if (b>>uint32(j))&1 == 1 {
				check ^= gen[j]
			}
		}
	}

	for _, v := range values {
		_ = v
		var b int32 = check >> 25
		_ = b
		check = (check&0x1ffffff)<<5 ^ int32(v)
		for i := int32(0); i < 5; i++ {
			if (b>>uint32(i))&1 == 1 {
				check ^= gen[i]
			}
		}
	}
	if moxierun.BytesEqual(checksum, nil) {

		for v := int32(0); v < 6; v++ {
			var b int32 = check >> 25
			_ = b
			check = (check & 0x1ffffff) << 5
			for i := int32(0); i < 5; i++ {
				if (b>>uint32(i))&1 == 1 {
					check ^= gen[i]
				}
			}
		}
	} else {

		for _, v := range checksum {
			_ = v
			var b int32 = check >> 25
			_ = b
			check = (check&0x1ffffff)<<5 ^ int32(v)
			for i := int32(0); i < 5; i++ {
				if (b>>uint32(i))&1 == 1 {
					check ^= gen[i]
				}
			}
		}
	}
	return check
}

func writeBech32Checksum(hrp []byte, data []byte, bldr *bytes.Buffer, version Version) {
	bech32Const := int32(VersionToConsts()[version])
	_ = bech32Const
	polymod := bech32Polymod(hrp, data, nil) ^ bech32Const
	_ = polymod
	for i := int32(0); i < 6; i++ {
		b := byte((polymod >> uint32(5*(5-i))) & 31)
		_ = b

		c := Charset[b]
		_ = c
		bldr.WriteByte(c)
	}
}

func bech32VerifyChecksum(hrp []byte, data []byte) (ver Version, valid bool) {
	checksum := moxierun.Reslice(data, int32(int32(len(data))-6), int32(len(data)))
	_ = checksum
	values := moxierun.Reslice(data, int32(0), int32(int32(len(data))-6))
	_ = values
	polymod := bech32Polymod(hrp, values, checksum)
	_ = polymod

	bech32Version, ok := ConstsToVersion()[ChecksumConst(polymod)]
	_ = bech32Version
	_ = ok
	if ok {
		return bech32Version, true
	}
	return VersionUnknown, false
}

func decodeNoLimit(bech []byte) (outHrp []byte, outData []byte, ver Version, derr error) {

	if int32(len(bech)) < 8 {
		ile := ErrInvalidLength(int32(len(bech)))
		_ = ile
		return nil, nil, VersionUnknown, &ile
	}

	var hasLower, hasUpper bool
	_ = hasLower
	_ = hasUpper
	for i := int32(0); i < int32(len(bech)); i++ {
		if bech[i] < 33 || bech[i] > 126 {
			ice := ErrInvalidCharacter(bech[i])
			_ = ice
			return nil, nil, VersionUnknown, &ice
		}

		hasLower = hasLower || (bech[i] >= 97 && bech[i] <= 122)
		hasUpper = hasUpper || (bech[i] >= 65 && bech[i] <= 90)
		if hasLower && hasUpper {
			return nil, nil, VersionUnknown, &ErrMixedCase{}
		}
	}

	if hasUpper {
		bech = bytes.ToLower(bech)
	}

	one := bytes.LastIndexByte(bech, '1')
	_ = one
	if one < 1 || one+7 > int32(len(bech)) {
		ise := ErrInvalidSeparatorIndex(one)
		_ = ise
		return nil, nil, VersionUnknown, &ise
	}

	hrp := moxierun.Reslice(bech, int32(0), int32(one))
	_ = hrp
	data := moxierun.Reslice(bech, int32(one+1), int32(len(bech)))
	_ = data

	decoded, err := toBytes(data)
	_ = decoded
	_ = err
	if err != nil {
		return nil, nil, VersionUnknown, err
	}

	bech32Version, ok := bech32VerifyChecksum(hrp, decoded)
	_ = bech32Version
	_ = ok
	if !ok {

		actual := moxierun.Reslice(bech, int32(int32(len(bech))-6), int32(len(bech)))
		_ = actual
		payload := moxierun.Reslice(decoded, int32(0), int32(int32(len(decoded))-6))
		_ = payload

		var expectedBldr bytes.Buffer
		_ = expectedBldr
		expectedBldr.Grow(6)
		writeBech32Checksum(hrp, payload, &expectedBldr, Version0)
		expectedVersion0 := expectedBldr.String()
		_ = expectedVersion0
		var bM bytes.Buffer
		_ = bM
		bM.Grow(6)
		writeBech32Checksum(hrp, payload, &bM, VersionM)
		expectedVersionM := bM.String()
		_ = expectedVersionM
		err = &ErrInvalidChecksum{Expected: []byte(expectedVersion0), ExpectedM: []byte(expectedVersionM), Actual: actual}
		return nil, nil, VersionUnknown, err
	}

	return []byte(hrp), []byte(moxierun.Reslice(decoded, int32(0), int32(int32(len(decoded))-6))), bech32Version, nil
}

func DecodeNoLimit(bech []byte) (outHrp []byte, outData []byte, derr error) {
	hrp, data, _, err := decodeNoLimit(bech)
	_ = hrp
	_ = data
	_ = err
	return []byte(hrp), []byte(data), err
}

func Decode(bech []byte) (outHrp []byte, outData []byte, derr error) {

	if int32(len(bech)) > 90 {
		ile := ErrInvalidLength(int32(len(bech)))
		_ = ile
		return nil, nil, &ile
	}
	hrp, data, _, err := decodeNoLimit(bech)
	_ = hrp
	_ = data
	_ = err
	return []byte(hrp), []byte(data), err
}

func DecodeGeneric(bech []byte) (outHrp []byte, outData []byte, ver Version, derr error) {

	if int32(len(bech)) > 90 {
		ile := ErrInvalidLength(int32(len(bech)))
		_ = ile
		return nil, nil, VersionUnknown, &ile
	}
	return decodeNoLimit(bech)
}

func encodeGeneric(hrp []byte, data []byte, version Version) (out []byte, derr error) {

	hrp = bytes.ToLower(hrp)
	var bldr bytes.Buffer
	_ = bldr
	bldr.Grow(int32(len(hrp)) + 1 + int32(len(data)) + 6)
	bldr.Write(hrp)
	bldr.WriteString(moxierun.Lit("1"))

	for _, b := range data {
		_ = b
		if int32(b) >= int32(len(Charset)) {
			idb := ErrInvalidDataByte(b)
			_ = idb
			return nil, &idb
		}
		bldr.WriteByte(Charset[b])
	}

	writeBech32Checksum(hrp, data, &bldr, version)
	return []byte(bldr.Bytes()), nil
}

func Encode(hrp []byte, data []byte) (out []byte, derr error) {
	return encodeGeneric(hrp, data, Version0)
}

func EncodeM(hrp []byte, data []byte) (out []byte, derr error) {
	return encodeGeneric(hrp, data, VersionM)
}

func ConvertBits(data []byte, fromBits uint8, toBits uint8, pad bool) (out []byte, derr error) {
	if fromBits < 1 || fromBits > 8 || toBits < 1 || toBits > 8 {
		return nil, &ErrInvalidBitGroups{}
	}
	var maxSize int32 = int32(len(data))*int32(fromBits)/int32(toBits) + 1
	_ = maxSize

	regrouped := make([]byte, 0, maxSize)
	_ = regrouped

	nextByte := byte(0)
	_ = nextByte
	filledBits := uint8(0)
	_ = filledBits
	for _, b := range data {
		_ = b

		b <<= 8 - fromBits

		remFromBits := fromBits
		_ = remFromBits
		for remFromBits > 0 {

			remToBits := toBits - filledBits
			_ = remToBits

			toExtract := remFromBits
			_ = toExtract
			if remToBits < toExtract {
				toExtract = remToBits
			}

			nextByte = (nextByte << toExtract) | (b >> (8 - toExtract))

			b <<= toExtract
			remFromBits -= toExtract
			filledBits += toExtract

			if filledBits == toBits {
				regrouped = moxierun.Push(regrouped, nextByte)
				filledBits = 0
				nextByte = 0
			}
		}
	}

	if pad && filledBits > 0 {
		nextByte <<= toBits - filledBits
		regrouped = moxierun.Push(regrouped, nextByte)
		filledBits = 0
		nextByte = 0
	}

	if filledBits > 0 && (filledBits > 4 || nextByte != 0) {
		return nil, &ErrInvalidIncompleteGroup{}
	}
	return []byte(regrouped), nil
}

func EncodeFromBase256(hrp []byte, data []byte) (out []byte, derr error) {
	converted, err := ConvertBits(data, 8, 5, true)
	_ = converted
	_ = err
	if err != nil {
		return nil, err
	}
	return Encode(hrp, converted)
}

func DecodeToBase256(bech []byte) (outHrp []byte, outData []byte, derr error) {
	hrp, data, err := Decode(bech)
	_ = hrp
	_ = data
	_ = err
	if err != nil {
		return nil, nil, err
	}
	converted, err := ConvertBits(data, 5, 8, false)
	_ = converted
	_ = err
	if err != nil {
		return nil, nil, err
	}
	return []byte(hrp), []byte(converted), nil
}
