package token

import "moxieout/moxierun"

type Token uint32

const (
	_            Token = 0
	EOF                = Token(1)
	NameType           = Token(2)
	Literal            = Token(3)
	OperatorType       = Token(4)
	AssignOp           = Token(5)
	IncOp              = Token(6)
	Assign             = Token(7)
	Define             = Token(8)
	Arrow              = Token(9)
	Star               = Token(10)
	Lparen             = Token(11)
	Lbrack             = Token(12)
	Lbrace             = Token(13)
	Rparen             = Token(14)
	Rbrack             = Token(15)
	Rbrace             = Token(16)
	Comma              = Token(17)
	Semi               = Token(18)
	Colon              = Token(19)
	Dot                = Token(20)
	DotDotDot          = Token(21)
	Break              = Token(22)
	Case               = Token(23)
	Chan               = Token(24)
	Const              = Token(25)
	Continue           = Token(26)
	Default            = Token(27)
	Defer              = Token(28)
	Else               = Token(29)
	Enum               = Token(30)
	For                = Token(31)
	Func               = Token(32)
	Goto               = Token(33)
	If                 = Token(34)
	Import             = Token(35)
	Interface          = Token(36)
	Iota               = Token(37)
	Map                = Token(38)
	Package            = Token(39)
	Range              = Token(40)
	Return             = Token(41)
	Select             = Token(42)
	Struct             = Token(43)
	Switch             = Token(44)
	TypeType           = Token(45)
	Var                = Token(46)
	tokenCount         = Token(47)
)

var _ uint64 = 1 << (tokenCount - 1)

func Contains(tokset uint64, tok Token) (ok bool) {
	var bit uint64 = 1
	_ = bit
	bit = bit << tok
	return tokset&bit != 0
}

type LitKind uint8

const (
	IntLit    LitKind = 0
	FloatLit          = LitKind(1)
	ImagLit           = LitKind(2)
	RuneLit           = LitKind(3)
	StringLit         = LitKind(4)
)

type Operator uint32

const (
	_      Operator = 0
	Def             = Operator(1)
	Not             = Operator(2)
	Recv            = Operator(3)
	Tilde           = Operator(4)
	OrOr            = Operator(5)
	AndAnd          = Operator(6)
	Eql             = Operator(7)
	Neq             = Operator(8)
	Lss             = Operator(9)
	Leq             = Operator(10)
	Gtr             = Operator(11)
	Geq             = Operator(12)
	Add             = Operator(13)
	Sub             = Operator(14)
	Or              = Operator(15)
	Xor             = Operator(16)
	Mul             = Operator(17)
	Div             = Operator(18)
	Rem             = Operator(19)
	And             = Operator(20)
	AndNot          = Operator(21)
	Shl             = Operator(22)
	Shr             = Operator(23)
)

const (
	_          = 0
	PrecOrOr   = 1
	PrecAndAnd = 2
	PrecCmp    = 3
	PrecAdd    = 4
	PrecMul    = 5
)

func Itoa(n int32) (s []byte) { return []byte(simpleItoa64(int64(n))) }

func Itoa64(n int64) (s []byte) { return []byte(simpleItoa64(n)) }

func simpleItoa64(n int64) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	buf := make([]byte, 0, 20)
	_ = buf
	for n > 0 {
		growU8s(&buf, byte('0'+n%10))
		n /= 10
	}
	if neg {
		growU8s(&buf, '-')
	}
	for i, j := int32(0), int32(int32(len(buf)))-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return []byte(buf)
}

var Token_name = moxierun.Lit("EOFnameliteralopop=opop=:=<-*([{)]},;:....breakcasechanconstcontinuedefaultdeferelseenumforfuncgotoifimportinterfaceiotamappackagerangereturnselectstructswitchtypevar")

func (t Token) String() (s string) {
	idx := []uint8{0, 3, 7, 14, 16, 19, 23, 24, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 47, 51, 55, 60, 68, 75, 80, 84, 88, 91, 95, 99, 101, 107, 116, 120, 123, 130, 135, 141, 147, 153, 159, 163, 166}
	_ = idx
	i := t - 1
	_ = i
	if i >= Token(int32(len(idx))-1) {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("token("), []byte(simpleItoa64(int64(i + 1))), moxierun.Lit(")")}))
	}
	return string(moxierun.Reslice(Token_name, int32(idx[i]), int32(idx[i+1])))
}

var _Operator_name = moxierun.Lit(":!<-~||&&==!=<<=>>=+-|^*/%&&^<<>>")

func (i Operator) String() (s string) {
	idx := []uint8{0, 1, 2, 4, 5, 7, 9, 11, 13, 14, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 29, 31, 33}
	_ = idx
	o := i - 1
	_ = o
	if o >= Operator(int32(len(idx))-1) {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("Operator("), []byte(simpleItoa64(int64(o + 1))), moxierun.Lit(")")}))
	}
	return string(moxierun.Reslice(_Operator_name, int32(idx[o]), int32(idx[o+1])))
}
