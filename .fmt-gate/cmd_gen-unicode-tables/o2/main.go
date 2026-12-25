package main

import (
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/unicode"
)

func writeFile(path []byte, data []byte) { os.WriteFile(path, data, 0644) }

func le16(v uint16) []byte { return []byte([]byte{byte(v), byte(v >> 8)}) }

func le32(v uint32) []byte {
	return []byte([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)})
}

func encodeR16(ranges []unicode.Range16) []byte {
	out := make([]byte, 0, int32(len(ranges))*6)
	_ = out
	for _, r := range ranges {
		_ = r
		out = moxierun.Push(out, le16(r.Lo)...)
		out = moxierun.Push(out, le16(r.Hi)...)
		out = moxierun.Push(out, le16(r.Stride)...)
	}
	return []byte(out)
}

func encodeR32(ranges []unicode.Range32) []byte {
	out := make([]byte, 0, int32(len(ranges))*12)
	_ = out
	for _, r := range ranges {
		_ = r
		out = moxierun.Push(out, le32(r.Lo)...)
		out = moxierun.Push(out, le32(r.Hi)...)
		out = moxierun.Push(out, le32(r.Stride)...)
	}
	return []byte(out)
}

func writeTable(dir []byte, name []byte, t *unicode.RangeTable) {
	if t == nil {
		return
	}
	writeFile(moxierun.ConcatN([][]byte{[]byte(dir), moxierun.Lit("/"), []byte(name), moxierun.Lit("_r16.bin")}), encodeR16(t.R16))
	writeFile(moxierun.ConcatN([][]byte{[]byte(dir), moxierun.Lit("/"), []byte(name), moxierun.Lit("_r32.bin")}), encodeR32(t.R32))
	moxierun.Println(moxierun.Concat(moxierun.Lit("  "), []byte(name)))
}

func main() {
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-moxierun.Shutdown():
				return
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
				}
			}
		}
	}

	catDir := moxierun.Lit("src/unicode/data/cat")
	_ = catDir
	os.MkdirAll(catDir, 0755)
	moxierun.Println(moxierun.Lit("categories:"))
	writeTable(catDir, moxierun.Lit("C"), unicode.C())
	writeTable(catDir, moxierun.Lit("Cc"), unicode.Cc())
	writeTable(catDir, moxierun.Lit("Cf"), unicode.Cf())
	writeTable(catDir, moxierun.Lit("Cn"), unicode.Cn())
	writeTable(catDir, moxierun.Lit("Co"), unicode.Co())
	writeTable(catDir, moxierun.Lit("Cs"), unicode.Cs())
	writeTable(catDir, moxierun.Lit("L"), unicode.L())
	writeTable(catDir, moxierun.Lit("LC"), unicode.LC())
	writeTable(catDir, moxierun.Lit("Ll"), unicode.Ll())
	writeTable(catDir, moxierun.Lit("Lm"), unicode.Lm())
	writeTable(catDir, moxierun.Lit("Lo"), unicode.Lo())
	writeTable(catDir, moxierun.Lit("Lt"), unicode.Lt())
	writeTable(catDir, moxierun.Lit("Lu"), unicode.Lu())
	writeTable(catDir, moxierun.Lit("M"), unicode.M())
	writeTable(catDir, moxierun.Lit("Mc"), unicode.Mc())
	writeTable(catDir, moxierun.Lit("Me"), unicode.Me())
	writeTable(catDir, moxierun.Lit("Mn"), unicode.Mn())
	writeTable(catDir, moxierun.Lit("N"), unicode.N())
	writeTable(catDir, moxierun.Lit("Nd"), unicode.Nd())
	writeTable(catDir, moxierun.Lit("Nl"), unicode.Nl())
	writeTable(catDir, moxierun.Lit("No"), unicode.No())
	writeTable(catDir, moxierun.Lit("P"), unicode.P())
	writeTable(catDir, moxierun.Lit("Pc"), unicode.Pc())
	writeTable(catDir, moxierun.Lit("Pd"), unicode.Pd())
	writeTable(catDir, moxierun.Lit("Pe"), unicode.Pe())
	writeTable(catDir, moxierun.Lit("Pf"), unicode.Pf())
	writeTable(catDir, moxierun.Lit("Pi"), unicode.Pi())
	writeTable(catDir, moxierun.Lit("Po"), unicode.Po())
	writeTable(catDir, moxierun.Lit("Ps"), unicode.Ps())
	writeTable(catDir, moxierun.Lit("S"), unicode.S())
	writeTable(catDir, moxierun.Lit("Sc"), unicode.Sc())
	writeTable(catDir, moxierun.Lit("Sk"), unicode.Sk())
	writeTable(catDir, moxierun.Lit("Sm"), unicode.Sm())
	writeTable(catDir, moxierun.Lit("So"), unicode.So())
	writeTable(catDir, moxierun.Lit("Z"), unicode.Z())
	writeTable(catDir, moxierun.Lit("Zl"), unicode.Zl())
	writeTable(catDir, moxierun.Lit("Zp"), unicode.Zp())
	writeTable(catDir, moxierun.Lit("Zs"), unicode.Zs())
	writeTable(catDir, moxierun.Lit("White_Space"), unicode.Space())
	moxierun.Println(moxierun.Lit("done"))
}
