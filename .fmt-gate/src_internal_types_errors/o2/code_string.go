package errors

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var _Code_name_0 = moxierun.Lit("InvalidSyntaxTree")

var _Code_name_1 = moxierun.Lit("TestBlankPkgNameMismatchedPkgNameInvalidPkgUseBadImportPathBrokenImportImportCRenamedUnusedImportInvalidInitCycleDuplicateDeclInvalidDeclCycleInvalidTypeCycleInvalidConstInitInvalidConstValInvalidConstTypeUntypedNilUseWrongAssignCountUnassignableOperandNoNewVarMultiValAssignOpInvalidIfaceAssignInvalidChanAssignIncompatibleAssignUnaddressableFieldAssignNotATypeInvalidArrayLenBlankIfaceMethodIncomparableMapKey")

var _Code_name_2 = moxierun.Lit("InvalidPtrEmbedBadRecvInvalidRecvDuplicateFieldAndMethodDuplicateMethodInvalidBlankInvalidIotaMissingInitBodyInvalidInitSigInvalidInitDeclInvalidMainDeclTooManyValuesNotAnExprTruncatedFloatNumericOverflowUndefinedOpMismatchedTypesDivByZeroNonNumericIncDecUnaddressableOperandInvalidIndirectionNonIndexableOperandInvalidIndexSwappedSliceIndicesNonSliceableOperandInvalidSliceExprInvalidShiftCountInvalidShiftOperandInvalidReceiveInvalidSendDuplicateLitKeyMissingLitKeyInvalidLitIndexOversizeArrayLitMixedStructLitInvalidStructLitMissingLitFieldDuplicateLitFieldUnexportedLitFieldInvalidLitFieldUntypedLitInvalidLitAmbiguousSelectorUndeclaredImportedNameUnexportedNameUndeclaredNameMissingFieldOrMethodBadDotDotDotSyntaxNonVariadicDotDotDot")

var _Code_name_3 = moxierun.Lit("InvalidDotDotDotUncalledBuiltinInvalidAppendInvalidCapInvalidCloseInvalidCopyInvalidComplexInvalidDeleteInvalidImagInvalidLenSwappedMakeArgsInvalidMakeInvalidRealInvalidAssertImpossibleAssertInvalidConversionInvalidUntypedConversionBadOffsetofSyntaxInvalidOffsetofUnusedExprUnusedVarMissingReturnWrongResultCountOutOfScopeResultInvalidCondInvalidPostDecl")

var _Code_name_4 = moxierun.Lit("InvalidIterVarInvalidRangeExprMisplacedBreakMisplacedContinueMisplacedFallthroughDuplicateCaseDuplicateDefaultBadTypeKeywordInvalidTypeSwitchInvalidExprSwitchInvalidSelectCaseUndeclaredLabelDuplicateLabelMisplacedLabelUnusedLabelJumpOverDeclJumpIntoBlockInvalidMethodExprWrongArgCountInvalidCallUnusedResultsInvalidDeferInvalidGoBadDeclRepeatedDeclInvalidUnsafeAddInvalidUnsafeSliceUnsupportedFeatureNotAGenericTypeWrongTypeArgCountCannotInferTypeArgsInvalidTypeArgInvalidInstanceCycleInvalidUnionMisplacedConstraintIfaceInvalidMethodTypeParamsMisplacedTypeParamInvalidUnsafeSliceDataInvalidUnsafeString")

var _Code_name_5 = moxierun.Lit("InvalidClearTypeTooLargeInvalidMinMaxOperandTooNew")

func (i Code) String() (out string) {
	c := i
	_ = c
	idx1 := __Code_index_1()
	_ = idx1
	idx2 := __Code_index_2()
	_ = idx2
	idx3 := __Code_index_3()
	_ = idx3
	idx4 := __Code_index_4()
	_ = idx4
	idx5 := __Code_index_5()
	_ = idx5
	switch {
	case c == -1:
		return string(_Code_name_0)
	case 1 <= c && c <= 28:
		c -= 1
		return string(moxierun.Reslice(_Code_name_1, int32(idx1[c]), int32(idx1[c+1])))
	case 30 <= c && c <= 78:
		c -= 30
		return string(moxierun.Reslice(_Code_name_2, int32(idx2[c]), int32(idx2[c+1])))
	case 81 <= c && c <= 106:
		c -= 81
		return string(moxierun.Reslice(_Code_name_3, int32(idx3[c]), int32(idx3[c+1])))
	case 108 <= c && c <= 146:
		c -= 108
		return string(moxierun.Reslice(_Code_name_4, int32(idx4[c]), int32(idx4[c+1])))
	case 148 <= c && c <= 151:
		c -= 148
		return string(moxierun.Reslice(_Code_name_5, int32(idx5[c]), int32(idx5[c+1])))
	default:
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("Code("), []byte(strconv.FormatInt(int64(c), 10)), moxierun.Lit(")")}))
	}
	panic("moxie: unreachable")
}

var Code_index_1Tbl []uint16

var Code_index_2Tbl []uint16

var Code_index_3Tbl []uint16

var Code_index_4Tbl []uint16

var Code_index_5Tbl []uint8

func init() {
	Code_index_1Tbl = []uint16{0, 4, 16, 33, 46, 59, 71, 85, 97, 113, 126, 142, 158, 174, 189, 205, 218, 234, 253, 261, 277, 295, 312, 330, 354, 362, 377, 393, 411}
	Code_index_2Tbl = []uint16{0, 15, 22, 33, 56, 71, 83, 94, 109, 123, 138, 153, 166, 175, 189, 204, 215, 230, 239, 255, 275, 293, 312, 324, 343, 362, 378, 395, 414, 428, 439, 454, 467, 482, 498, 512, 528, 543, 560, 578, 593, 603, 613, 630, 652, 666, 680, 700, 718, 738}
	Code_index_3Tbl = []uint16{0, 16, 31, 44, 54, 66, 77, 91, 104, 115, 125, 140, 151, 162, 175, 191, 208, 232, 249, 264, 274, 283, 296, 312, 328, 339, 354}
	Code_index_4Tbl = []uint16{0, 14, 30, 44, 61, 81, 94, 110, 124, 141, 158, 175, 190, 204, 218, 229, 241, 254, 271, 284, 295, 308, 320, 329, 336, 348, 364, 382, 400, 415, 432, 451, 465, 485, 497, 521, 544, 562, 584, 603}
	Code_index_5Tbl = []uint8{0, 12, 24, 44, 50}
}

func __Code_index_1() (r []uint16) { return Code_index_1Tbl }

func __Code_index_2() (r []uint16) { return Code_index_2Tbl }

func __Code_index_3() (r []uint16) { return Code_index_3Tbl }

func __Code_index_4() (r []uint16) { return Code_index_4Tbl }

func __Code_index_5() (r []uint8) { return Code_index_5Tbl }
