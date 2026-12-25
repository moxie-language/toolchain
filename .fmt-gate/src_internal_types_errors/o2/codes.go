package errors

//go:generate go run golang.org/x/tools/cmd/stringer@latest -type Code codes.go
type Code int32

var InvalidSyntaxTree Code = -1

const (
	_ Code = 0

	Test = Code(1)

	BlankPkgName = Code(2)

	MismatchedPkgName = Code(3)

	InvalidPkgUse = Code(4)

	BadImportPath = Code(5)

	BrokenImport = Code(6)

	ImportCRenamed = Code(7)

	UnusedImport = Code(8)

	InvalidInitCycle = Code(9)

	DuplicateDecl = Code(10)

	InvalidDeclCycle = Code(11)

	InvalidTypeCycle = Code(12)

	InvalidConstInit = Code(13)

	InvalidConstVal = Code(14)

	InvalidConstType = Code(15)

	UntypedNilUse = Code(16)

	WrongAssignCount = Code(17)

	UnassignableOperand = Code(18)

	NoNewVar = Code(19)

	MultiValAssignOp = Code(20)

	InvalidIfaceAssign = Code(21)

	InvalidChanAssign = Code(22)

	IncompatibleAssign = Code(23)

	UnaddressableFieldAssign = Code(24)

	NotAType = Code(25)

	InvalidArrayLen = Code(26)

	BlankIfaceMethod = Code(27)

	IncomparableMapKey = Code(28)

	_ = Code(29)

	InvalidPtrEmbed = Code(30)

	BadRecv = Code(31)

	InvalidRecv = Code(32)

	DuplicateFieldAndMethod = Code(33)

	DuplicateMethod = Code(34)

	InvalidBlank = Code(35)

	InvalidIota = Code(36)

	MissingInitBody = Code(37)

	InvalidInitSig = Code(38)

	InvalidInitDecl = Code(39)

	InvalidMainDecl = Code(40)

	TooManyValues = Code(41)

	NotAnExpr = Code(42)

	TruncatedFloat = Code(43)

	NumericOverflow = Code(44)

	UndefinedOp = Code(45)

	MismatchedTypes = Code(46)

	DivByZero = Code(47)

	NonNumericIncDec = Code(48)

	UnaddressableOperand = Code(49)

	InvalidIndirection = Code(50)

	NonIndexableOperand = Code(51)

	InvalidIndex = Code(52)

	SwappedSliceIndices = Code(53)

	NonSliceableOperand = Code(54)

	InvalidSliceExpr = Code(55)

	InvalidShiftCount = Code(56)

	InvalidShiftOperand = Code(57)

	InvalidReceive = Code(58)

	InvalidSend = Code(59)

	DuplicateLitKey = Code(60)

	MissingLitKey = Code(61)

	InvalidLitIndex = Code(62)

	OversizeArrayLit = Code(63)

	MixedStructLit = Code(64)

	InvalidStructLit = Code(65)

	MissingLitField = Code(66)

	DuplicateLitField = Code(67)

	UnexportedLitField = Code(68)

	InvalidLitField = Code(69)

	UntypedLit = Code(70)

	InvalidLit = Code(71)

	AmbiguousSelector = Code(72)

	UndeclaredImportedName = Code(73)

	UnexportedName = Code(74)

	UndeclaredName = Code(75)

	MissingFieldOrMethod = Code(76)

	BadDotDotDotSyntax = Code(77)

	NonVariadicDotDotDot = Code(78)

	_ = Code(79)
	_ = Code(80)

	InvalidDotDotDot = Code(81)

	UncalledBuiltin = Code(82)

	InvalidAppend = Code(83)

	InvalidCap = Code(84)

	InvalidClose = Code(85)

	InvalidCopy = Code(86)

	InvalidComplex = Code(87)

	InvalidDelete = Code(88)

	InvalidImag = Code(89)

	InvalidLen = Code(90)

	SwappedMakeArgs = Code(91)

	InvalidMake = Code(92)

	InvalidReal = Code(93)

	InvalidAssert = Code(94)

	ImpossibleAssert = Code(95)

	InvalidConversion = Code(96)

	InvalidUntypedConversion = Code(97)

	BadOffsetofSyntax = Code(98)

	InvalidOffsetof = Code(99)

	UnusedExpr = Code(100)

	UnusedVar = Code(101)

	MissingReturn = Code(102)

	WrongResultCount = Code(103)

	OutOfScopeResult = Code(104)

	InvalidCond = Code(105)

	InvalidPostDecl = Code(106)
	_               = Code(107)

	InvalidIterVar = Code(108)

	InvalidRangeExpr = Code(109)

	MisplacedBreak = Code(110)

	MisplacedContinue = Code(111)

	MisplacedFallthrough = Code(112)

	DuplicateCase = Code(113)

	DuplicateDefault = Code(114)

	BadTypeKeyword = Code(115)

	InvalidTypeSwitch = Code(116)

	InvalidExprSwitch = Code(117)

	InvalidSelectCase = Code(118)

	UndeclaredLabel = Code(119)

	DuplicateLabel = Code(120)

	MisplacedLabel = Code(121)

	UnusedLabel = Code(122)

	JumpOverDecl = Code(123)

	JumpIntoBlock = Code(124)

	InvalidMethodExpr = Code(125)

	WrongArgCount = Code(126)

	InvalidCall = Code(127)

	UnusedResults = Code(128)

	InvalidDefer = Code(129)

	InvalidGo = Code(130)

	BadDecl = Code(131)

	RepeatedDecl = Code(132)

	InvalidUnsafeAdd = Code(133)

	InvalidUnsafeSlice = Code(134)

	UnsupportedFeature = Code(135)

	NotAGenericType = Code(136)

	WrongTypeArgCount = Code(137)

	CannotInferTypeArgs = Code(138)

	InvalidTypeArg = Code(139)

	InvalidInstanceCycle = Code(140)

	InvalidUnion = Code(141)

	MisplacedConstraintIface = Code(142)

	InvalidMethodTypeParams = Code(143)

	MisplacedTypeParam = Code(144)

	InvalidUnsafeSliceData = Code(145)

	InvalidUnsafeString = Code(146)

	_ = Code(147)

	InvalidClear = Code(148)

	TypeTooLarge = Code(149)

	InvalidMinMaxOperand = Code(150)

	TooNew = Code(151)
)
