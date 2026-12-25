package strconv

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type decimal struct {
	d     []byte
	nd    int32
	dp    int32
	neg   bool
	trunc bool
}

func newDecimal() (a *decimal) { return &decimal{d: make([]byte, 800)} }

func (a decimal) String() (ret string) {
	n := 10 + a.nd
	_ = n
	if a.dp > 0 {
		n += a.dp
	}
	if a.dp < 0 {
		n += -a.dp
	}
	buf := make([]byte, n)
	_ = buf
	var w int32 = 0
	_ = w
	switch {
	case a.nd == 0:
		return string(moxierun.Lit("0"))
	case a.dp <= 0:

		buf[w] = '0'
		w++
		buf[w] = '.'
		w++
		w += digitZeroAt(buf, w, -a.dp)
		w += mxutil.CopyAt(buf, w, moxierun.Reslice(a.d, int32(0), int32(a.nd)))
	case a.dp < a.nd:

		w += mxutil.CopyAt(buf, w, moxierun.Reslice(a.d, int32(0), int32(a.dp)))
		buf[w] = '.'
		w++
		w += mxutil.CopyAt(buf, w, moxierun.Reslice(a.d, int32(a.dp), int32(a.nd)))
	default:

		w += mxutil.CopyAt(buf, w, moxierun.Reslice(a.d, int32(0), int32(a.nd)))
		w += digitZeroAt(buf, w, a.dp-a.nd)
	}
	return string(moxierun.Reslice(buf, int32(0), int32(w)))
}

func digitZero(dst []byte) (ret int32) { return digitZeroAt(dst, 0, int32(len(dst))) }

func digitZeroAt(dst []byte, off int32, n int32) (ret int32) {
	for i := int32(0); i < n; i++ {
		dst[off+i] = '0'
	}
	return n
}

func trim(a *decimal) {
	for a.nd > 0 && a.d[a.nd-1] == '0' {
		a.nd--
	}
	if a.nd == 0 {
		a.dp = 0
	}
}

func (a *decimal) Assign(v uint64) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).Assign called on nil"))
	}
	buf := make([]byte, 24)
	_ = buf
	var n int32 = 0
	_ = n
	var v1 uint64
	_ = v1
	for v > 0 {
		v1 = v / 10
		v -= 10 * v1
		buf[n] = byte(v + '0')
		n++
		v = v1
	}

	a.nd = 0
	for n--; n >= 0; n-- {
		a.d[a.nd] = buf[n]
		a.nd++
	}
	a.dp = a.nd
	trim(a)
}

var maxShift int32 = 28

func rightShift(a *decimal, k uint32) {
	var r int32 = 0
	_ = r
	var w int32 = 0
	_ = w

	var n uint32
	_ = n
	for ; n>>k == 0; r++ {
		if r >= a.nd {
			if n == 0 {

				a.nd = 0
				return
			}
			for n>>k == 0 {
				n = n * 10
				r++
			}
			break
		}
		c := uint32(a.d[r])
		_ = c
		n = n*10 + c - '0'
	}
	a.dp -= r - 1
	var mask uint32 = (1 << k) - 1
	_ = mask

	for ; r < a.nd; r++ {
		c := uint32(a.d[r])
		_ = c
		dig := n >> k
		_ = dig
		n &= mask
		a.d[w] = byte(dig + '0')
		w++
		n = n*10 + c - '0'
	}

	for n > 0 {
		dig := n >> k
		_ = dig
		n &= mask
		if w < int32(len(a.d)) {
			a.d[w] = byte(dig + '0')
			w++
		} else if dig > 0 {
			a.trunc = true
		}
		n = n * 10
	}
	a.nd = w
	trim(a)
}

type leftCheat struct {
	delta  int32
	cutoff []byte
}

func prefixIsLessThan(b []byte, s []byte) (okay bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if i >= int32(len(b)) {
			return true
		}
		if b[i] != s[i] {
			return b[i] < s[i]
		}
	}
	return false
}

func leftShift(a *decimal, k uint32) {
	leftcheats := []leftCheat{{0, moxierun.Lit("")}, {1, moxierun.Lit("5")}, {1, moxierun.Lit("25")}, {1, moxierun.Lit("125")}, {2, moxierun.Lit("625")}, {2, moxierun.Lit("3125")}, {2, moxierun.Lit("15625")}, {3, moxierun.Lit("78125")}, {3, moxierun.Lit("390625")}, {3, moxierun.Lit("1953125")}, {4, moxierun.Lit("9765625")}, {4, moxierun.Lit("48828125")}, {4, moxierun.Lit("244140625")}, {4, moxierun.Lit("1220703125")}, {5, moxierun.Lit("6103515625")}, {5, moxierun.Lit("30517578125")}, {5, moxierun.Lit("152587890625")}, {6, moxierun.Lit("762939453125")}, {6, moxierun.Lit("3814697265625")}, {6, moxierun.Lit("19073486328125")}, {7, moxierun.Lit("95367431640625")}, {7, moxierun.Lit("476837158203125")}, {7, moxierun.Lit("2384185791015625")}, {7, moxierun.Lit("11920928955078125")}, {8, moxierun.Lit("59604644775390625")}, {8, moxierun.Lit("298023223876953125")}, {8, moxierun.Lit("1490116119384765625")}, {9, moxierun.Lit("7450580596923828125")}, {9, moxierun.Lit("37252902984619140625")}, {9, moxierun.Lit("186264514923095703125")}, {10, moxierun.Lit("931322574615478515625")}, {10, moxierun.Lit("4656612873077392578125")}, {10, moxierun.Lit("23283064365386962890625")}, {10, moxierun.Lit("116415321826934814453125")}, {11, moxierun.Lit("582076609134674072265625")}, {11, moxierun.Lit("2910383045673370361328125")}, {11, moxierun.Lit("14551915228366851806640625")}, {12, moxierun.Lit("72759576141834259033203125")}, {12, moxierun.Lit("363797880709171295166015625")}, {12, moxierun.Lit("1818989403545856475830078125")}, {13, moxierun.Lit("9094947017729282379150390625")}, {13, moxierun.Lit("45474735088646411895751953125")}, {13, moxierun.Lit("227373675443232059478759765625")}, {13, moxierun.Lit("1136868377216160297393798828125")}, {14, moxierun.Lit("5684341886080801486968994140625")}, {14, moxierun.Lit("28421709430404007434844970703125")}, {14, moxierun.Lit("142108547152020037174224853515625")}, {15, moxierun.Lit("710542735760100185871124267578125")}, {15, moxierun.Lit("3552713678800500929355621337890625")}, {15, moxierun.Lit("17763568394002504646778106689453125")}, {16, moxierun.Lit("88817841970012523233890533447265625")}, {16, moxierun.Lit("444089209850062616169452667236328125")}, {16, moxierun.Lit("2220446049250313080847263336181640625")}, {16, moxierun.Lit("11102230246251565404236316680908203125")}, {17, moxierun.Lit("55511151231257827021181583404541015625")}, {17, moxierun.Lit("277555756156289135105907917022705078125")}, {17, moxierun.Lit("1387778780781445675529539585113525390625")}, {18, moxierun.Lit("6938893903907228377647697925567626953125")}, {18, moxierun.Lit("34694469519536141888238489627838134765625")}, {18, moxierun.Lit("173472347597680709441192448139190673828125")}, {19, moxierun.Lit("867361737988403547205962240695953369140625")}}
	_ = leftcheats

	delta := leftcheats[k].delta
	_ = delta
	if prefixIsLessThan(moxierun.Reslice(a.d, int32(0), int32(a.nd)), leftcheats[k].cutoff) {
		delta--
	}
	r := a.nd
	_ = r
	w := a.nd + delta
	_ = w

	var n uint32
	_ = n
	for r--; r >= 0; r-- {
		n += (uint32(a.d[r]) - '0') << k
		quo := n / 10
		_ = quo
		rem := n - 10*quo
		_ = rem
		w--
		if w < int32(len(a.d)) {
			a.d[w] = byte(rem + '0')
		} else if rem != 0 {
			a.trunc = true
		}
		n = quo
	}

	for n > 0 {
		quo := n / 10
		_ = quo
		rem := n - 10*quo
		_ = rem
		w--
		if w < int32(len(a.d)) {
			a.d[w] = byte(rem + '0')
		} else if rem != 0 {
			a.trunc = true
		}
		n = quo
	}
	a.nd += delta
	if a.nd >= int32(len(a.d)) {
		a.nd = int32(len(a.d))
	}
	a.dp += delta
	trim(a)
}

func (a *decimal) Shift(k int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).Shift called on nil"))
	}
	switch {
	case a.nd == 0:
	case k > 0:
		for k > maxShift {
			leftShift(a, uint32(maxShift))
			k -= maxShift
		}
		leftShift(a, uint32(k))
	case k < 0:
		for k < -maxShift {
			rightShift(a, uint32(maxShift))
			k += maxShift
		}
		rightShift(a, uint32(-k))
	}
}

func shouldRoundUp(a *decimal, nd int32) (okay bool) {
	if nd < 0 || nd >= a.nd {
		return false
	}
	if a.d[nd] == '5' && nd+1 == a.nd {

		if a.trunc {
			return true
		}
		return nd > 0 && (a.d[nd-1]-'0')%2 != 0
	}

	return a.d[nd] >= '5'
}

func (a *decimal) Round(nd int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).Round called on nil"))
	}
	if nd < 0 || nd >= a.nd {
		return
	}
	if shouldRoundUp(a, nd) {
		a.RoundUp(nd)
	} else {
		a.RoundDown(nd)
	}
}

func (a *decimal) RoundDown(nd int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).RoundDown called on nil"))
	}
	if nd < 0 || nd >= a.nd {
		return
	}
	a.nd = nd
	trim(a)
}

func (a *decimal) RoundUp(nd int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).RoundUp called on nil"))
	}
	if nd < 0 || nd >= a.nd {
		return
	}

	var c byte
	_ = c
	for i := nd - 1; i >= 0; i-- {
		c = a.d[i]
		if c < '9' {

			a.d[i]++
			a.nd = i + 1
			return
		}
	}

	a.d[0] = '1'
	a.nd = 1
	a.dp++
}

func (a *decimal) RoundedInteger() (ret uint64) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*decimal).RoundedInteger called on nil"))
	}
	if a.dp > 20 {
		return 0xFFFFFFFFFFFFFFFF
	}
	var i int32
	_ = i
	n := uint64(0)
	_ = n
	for i = 0; i < a.dp && i < a.nd; i++ {
		n = n*10 + uint64(a.d[i]-'0')
	}
	for ; i < a.dp; i++ {
		n *= 10
	}
	if shouldRoundUp(a, a.dp) {
		n++
	}
	return n
}

//mxtogo:generated stringer
func (v leftCheat) String() string {
	return string(moxierun.Render(v))
}
