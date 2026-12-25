package big

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/math"
	"moxieout/math/bits"
	"moxieout/moxierun"
	"moxieout/slices"
)

var digits = moxierun.Lit("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

var MaxBase = 10 + ('z' - 'a' + 1) + ('Z' - 'A' + 1)

var maxBaseSmall = 10 + ('z' - 'a' + 1)

func maxPow(b Word) (p Word, n int32) {
	p, n = b, 1
	for limit := _M / b; p <= limit; {

		p *= b
		n++
	}

	return p, n
}

func pow(x Word, n int32) (p Word) {

	p = 1
	for n > 0 {
		if n&1 != 0 {
			p *= x
		}
		x *= x
		n >>= 1
	}
	return
}

func natScan(z []Word, r io.ByteScanner, base int32, fracOk bool) (res []Word, b int32, count int32, err error) {

	baseOk := base == 0 || !fracOk && 2 <= base && base <= MaxBase || fracOk && (base == 2 || base == 8 || base == 10 || base == 16)
	_ = baseOk
	if !baseOk {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("invalid number base %d"), base))
	}

	prev := '.'
	_ = prev
	invalSep := false
	_ = invalSep

	var ch byte
	_ = ch
	ch, err = r.ReadByte()

	b, prefix := base, 0
	_ = b
	_ = prefix
	if base == 0 {

		b = 10
		if err == nil && ch == '0' {
			prev = '0'
			count = 1
			ch, err = r.ReadByte()
			if err == nil {

				switch ch {
				case 'b', 'B':
					b, prefix = 2, 'b'
				case 'o', 'O':
					b, prefix = 8, 'o'
				case 'x', 'X':
					b, prefix = 16, 'x'
				default:
					if !fracOk {
						b, prefix = 8, '0'
					}
				}
				if prefix != 0 {
					count = 0
					if prefix != '0' {
						ch, err = r.ReadByte()
					}
				}
			}
		}
	}

	z = moxierun.Resize(z, 0)
	b1 := Word(b)
	_ = b1
	var bn Word
	_ = bn
	var n int32
	_ = n
	switch b {
	case 2:
		n = _W
	case 4:
		n = _W / 2
	case 16:
		n = _W / 4
	default:
		bn, n = maxPow(b1)
	}
	di := Word(0)
	_ = di
	var i int32 = 0
	_ = i
	var dp int32 = -1
	_ = dp
	for err == nil {
		if ch == '.' && fracOk {
			fracOk = false
			if prev == '_' {
				invalSep = true
			}
			prev = '.'
			dp = count
		} else if ch == '_' && base == 0 {
			if prev != '0' {
				invalSep = true
			}
			prev = '_'
		} else {

			var d1 Word
			_ = d1
			switch {
			case '0' <= ch && ch <= '9':
				d1 = Word(ch - '0')
			case 'a' <= ch && ch <= 'z':
				d1 = Word(ch - 'a' + 10)
			case 'A' <= ch && ch <= 'Z':
				if b <= maxBaseSmall {
					d1 = Word(ch - 'A' + 10)
				} else {
					d1 = Word(ch) - 65 + Word(maxBaseSmall)
				}
			default:
				d1 = Word(MaxBase + 1)
			}
			if d1 >= b1 {
				r.UnreadByte()
				break
			}
			prev = '0'
			count++

			di = di*b1 + d1
			i++

			if i == n {
				if bn == 0 {
					z = moxierun.Push(z, di)
				} else {
					z = natMulAddWW(z, z, bn, di)
				}
				di = 0
				i = 0
			}
		}
		ch, err = r.ReadByte()
	}
	if err == io.EOF {
		err = nil
	}

	if err == nil && (invalSep || prev == '_') {
		err = errInvalSep
	}
	if count == 0 {

		if prefix == '0' {

			return moxierun.Clone(moxierun.Resize(z, 0)), 10, 1, err
		}
		err = errNoDigits
	}
	if bn == 0 {
		if i > 0 {

			z = moxierun.Push(z, di*pow(b1, n-i))
		}
		slices.Reverse(z)
		z = natNorm(z)
		if i > 0 {
			z = natRsh(z, z, uint32(n-i)*uint32(_W/n))
		}
	} else {
		if i > 0 {

			z = natMulAddWW(z, z, pow(b1, i), di)
		}
	}
	res = z

	if dp >= 0 {

		count = dp - count
	}
	return res, b, count, err
}

func natUtoa(x []Word, base int32) (rb []byte) {
	return []byte(natItoa(x, false, base))
}

func natItoa(x []Word, neg bool, base int32) (rb []byte) {
	if base < 2 || base > MaxBase {
		moxierun.Fatal(moxierun.Lit("invalid base"))
	}

	if int32(len(x)) == 0 {
		return moxierun.Lit("0")
	}

	i := int32(float64(natBitLen(x))/math.Log2(float64(base))) + 1
	_ = i
	if neg {
		i++
	}
	s := make([]byte, i)
	_ = s

	if b := Word(base); b == b&-b {

		shift := uint32(bits.TrailingZeros(uint32(b)))
		_ = shift
		mask := Word(1<<shift - 1)
		_ = mask
		w := x[0]
		_ = w
		nbits := uint32(_W)
		_ = nbits

		for k := int32(1); k < int32(len(x)); k++ {

			for nbits >= shift {
				i--
				s[i] = digits[w&mask]
				w >>= shift
				nbits -= shift
			}

			if nbits == 0 {

				w = x[k]
				nbits = uint32(_W)
			} else {

				w |= x[k] << nbits
				i--
				s[i] = digits[w&mask]

				w = x[k] >> (shift - nbits)
				nbits = uint32(_W) - (shift - nbits)
			}
		}

		for w != 0 {
			i--
			s[i] = digits[w&mask]
			w >>= shift
		}
	} else {
		stk := getStack()
		_ = stk
		defer stk.free()
		bb, ndigits := maxPow(b)
		_ = bb
		_ = ndigits

		table := divisors(stk, int32(len(x)), b, ndigits, bb)
		_ = table

		q := natSet([]Word(nil), x)
		_ = q

		natConvertWords(q, stk, s, b, ndigits, bb, table)

		i = 0
		for s[i] == '0' {
			i++
		}
	}
	if neg {
		i--
		s[i] = '-'
	}
	return []byte(moxierun.Reslice(s, int32(i), int32(len(s))))
}

func natConvertWords(q []Word, stk *stack, s []byte, b Word, ndigits int32, bb Word, table []divisor) {
	natConvertWordsAt(q, stk, s, 0, int32(len(s)), b, ndigits, bb, table)
}

func natConvertWordsAt(q []Word, stk *stack, s []byte, so int32, sn int32, b Word, ndigits int32, bb Word, table []divisor) {

	if table != nil {

		var rn []Word
		_ = rn
		var index int32 = int32(len(table)) - 1
		_ = index
		for int32(len(q)) > leafSize {

			maxLength := natBitLen(q)
			_ = maxLength
			minLength := maxLength >> 1
			_ = minLength
			for index > 0 && table[index-1].nbits > minLength {
				index--
			}
			if table[index].nbits >= maxLength && natCmp(table[index].bbb, q) >= 0 {
				index--
				if index < 0 {
					moxierun.Fatal(moxierun.Lit("internal inconsistency"))
				}
			}

			q, rn = natDiv(q, stk, rn, q, table[index].bbb)

			h := sn - table[index].ndigits
			_ = h
			natConvertWordsAt(rn, stk, s, so+h, sn-h, b, ndigits, bb, moxierun.Reslice(table, int32(0), int32(index)))
			sn = h
		}
	}

	i := so + sn
	_ = i
	var r Word
	_ = r
	if b == 10 {

		for int32(len(q)) > 0 {

			q, r = natDivW(q, q, bb)
			for j := int32(0); j < ndigits && i > so; j++ {
				i--

				t := r / 10
				_ = t
				s[i] = '0' + byte(r-t*10)
				r = t
			}
		}
	} else {
		for int32(len(q)) > 0 {

			q, r = natDivW(q, q, bb)
			for j := int32(0); j < ndigits && i > so; j++ {
				i--
				s[i] = digits[r%b]
				r /= b
			}
		}
	}

	for i > so {

		i--
		s[i] = '0'
	}
}

var leafSize int32 = 8

type divisor struct {
	bbb     []Word
	nbits   int32
	ndigits int32
}

func natExpWW(z []Word, stk *stack, x Word, y Word) (rnat []Word) {
	return natExpNN(z, stk, natSetWord([]Word(nil), x), natSetWord([]Word(nil), y), nil, false)
}

var maxDivisorEntries int32 = 64

func divisors(stk *stack, m int32, b Word, ndigits int32, bb Word) (rdivisor []divisor) {

	if leafSize == 0 || m <= leafSize {
		return nil
	}
	var k int32 = 1
	_ = k
	for words := int32(leafSize); words < m>>1 && k < maxDivisorEntries; words <<= 1 {
		k++
	}

	table := make([]divisor, k)
	_ = table
	var larger []Word
	_ = larger
	for i := int32(0); i < k; i++ {
		if i == 0 {
			table[0].bbb = natExpWW([]Word(nil), stk, bb, Word(leafSize))
			table[0].ndigits = ndigits * leafSize
		} else {
			table[i].bbb = natSqr([]Word(nil), stk, table[i-1].bbb)
			table[i].ndigits = 2 * table[i-1].ndigits
		}

		larger = natSet([]Word(nil), table[i].bbb)
		for mulAddVWW(larger, larger, b, 0) == 0 {
			table[i].bbb = natSet(table[i].bbb, larger)
			table[i].ndigits++
		}
		table[i].nbits = natBitLen(table[i].bbb)
	}
	return table
}

var errInvalSep error

var errNoDigits error

func init() {
	errNoDigits = errors.New(moxierun.Lit("number has no digits"))
	errInvalSep = errors.New(moxierun.Lit("'_' must separate successive digits"))
}

//mxtogo:generated stringer
func (v divisor) String() string {
	return string(moxierun.Render(v))
}
