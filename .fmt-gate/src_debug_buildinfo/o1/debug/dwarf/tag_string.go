package dwarf

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var _Tag_name_0 = moxierun.Lit("ArrayTypeClassTypeEntryPointEnumerationTypeFormalParameter")

var _Tag_name_1 = moxierun.Lit("ImportedDeclaration")

var _Tag_name_2 = moxierun.Lit("LabelLexDwarfBlock")

var _Tag_name_3 = moxierun.Lit("Member")

var _Tag_name_4 = moxierun.Lit("PointerTypeReferenceTypeCompileUnitStringTypeStructType")

var _Tag_name_5 = moxierun.Lit("SubroutineTypeTypedefUnionTypeUnspecifiedParametersVariantCommonDwarfBlockCommonInclusionInheritanceInlinedSubroutineModulePtrToMemberTypeSetTypeSubrangeTypeWithStmtAccessDeclarationBaseTypeCatchDwarfBlockConstTypeConstantEnumeratorFileTypeFriendNamelistNamelistItemPackedTypeSubprogramTemplateTypeParameterTemplateValueParameterThrownTypeTryDwarfBlockVariantPartVariableVolatileTypeDwarfProcedureRestrictTypeInterfaceTypeNamespaceImportedModuleUnspecifiedTypePartialUnitImportedUnitMutableTypeConditionSharedTypeTypeUnitRvalueReferenceTypeTemplateAliasCoarrayTypeGenericSubrangeDynamicTypeAtomicTypeCallSiteCallSiteParameterSkeletonUnitImmutableType")

func __Tag_index_0() (_r0 []uint8) { return []uint8{0, 9, 18, 28, 43, 58} }

func __Tag_index_2() (_r0 []uint8) { return []uint8{0, 5, 18} }

func __Tag_index_4() (_r0 []uint8) { return []uint8{0, 11, 24, 35, 45, 55} }

func __Tag_index_5() (_r0 []uint16) {
	return []uint16{0, 14, 21, 30, 51, 58, 74, 89, 100, 117, 123, 138, 145, 157, 165, 182, 190, 205, 214, 222, 232, 240, 246, 254, 266, 276, 286, 307, 329, 339, 352, 363, 371, 383, 397, 409, 422, 431, 445, 460, 471, 483, 494, 503, 513, 521, 540, 553, 564, 579, 590, 600, 608, 625, 637, 650}
}

func (i Tag) String() (_r0 string) {
	v := i
	_ = v
	t0 := __Tag_index_0()
	_ = t0
	t2 := __Tag_index_2()
	_ = t2
	t4 := __Tag_index_4()
	_ = t4
	t5 := __Tag_index_5()
	_ = t5
	switch {
	case 1 <= v && v <= 5:
		v -= 1
		return string(moxierun.Reslice(_Tag_name_0, int32(t0[v]), int32(t0[v+1])))
	case v == 8:
		return string(_Tag_name_1)
	case 10 <= v && v <= 11:
		v -= 10
		return string(moxierun.Reslice(_Tag_name_2, int32(t2[v]), int32(t2[v+1])))
	case v == 13:
		return string(_Tag_name_3)
	case 15 <= v && v <= 19:
		v -= 15
		return string(moxierun.Reslice(_Tag_name_4, int32(t4[v]), int32(t4[v+1])))
	case 21 <= v && v <= 75:
		v -= 21
		return string(moxierun.Reslice(_Tag_name_5, int32(t5[v]), int32(t5[v+1])))
	default:
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("Tag("), []byte(strconv.FormatInt(int64(v), 10)), moxierun.Lit(")")}))
	}
	panic("moxie: unreachable")
}
