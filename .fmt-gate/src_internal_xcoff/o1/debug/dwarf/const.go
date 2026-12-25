package dwarf

import "moxieout/moxierun"

//go:generate stringer -type Attr -trimprefix=Attr
type Attr uint32

var AttrSibling Attr = 0x01

var AttrLocation Attr = 0x02

var AttrName Attr = 0x03

var AttrOrdering Attr = 0x09

var AttrByteSize Attr = 0x0B

var AttrBitOffset Attr = 0x0C

var AttrBitSize Attr = 0x0D

var AttrStmtList Attr = 0x10

var AttrLowpc Attr = 0x11

var AttrHighpc Attr = 0x12

var AttrLanguage Attr = 0x13

var AttrDiscr Attr = 0x15

var AttrDiscrValue Attr = 0x16

var AttrVisibility Attr = 0x17

var AttrImport Attr = 0x18

var AttrStringLength Attr = 0x19

var AttrCommonRef Attr = 0x1A

var AttrCompDir Attr = 0x1B

var AttrConstValue Attr = 0x1C

var AttrContainingType Attr = 0x1D

var AttrDefaultValue Attr = 0x1E

var AttrInline Attr = 0x20

var AttrIsOptional Attr = 0x21

var AttrLowerBound Attr = 0x22

var AttrProducer Attr = 0x25

var AttrPrototyped Attr = 0x27

var AttrReturnAddr Attr = 0x2A

var AttrStartScope Attr = 0x2C

var AttrStrideSize Attr = 0x2E

var AttrUpperBound Attr = 0x2F

var AttrAbstractOrigin Attr = 0x31

var AttrAccessibility Attr = 0x32

var AttrAddrClass Attr = 0x33

var AttrArtificial Attr = 0x34

var AttrBaseTypes Attr = 0x35

var AttrCalling Attr = 0x36

var AttrCount Attr = 0x37

var AttrDataMemberLoc Attr = 0x38

var AttrDeclColumn Attr = 0x39

var AttrDeclFile Attr = 0x3A

var AttrDeclLine Attr = 0x3B

var AttrDeclaration Attr = 0x3C

var AttrDiscrList Attr = 0x3D

var AttrEncoding Attr = 0x3E

var AttrExternal Attr = 0x3F

var AttrFrameBase Attr = 0x40

var AttrFriend Attr = 0x41

var AttrIdentifierCase Attr = 0x42

var AttrMacroInfo Attr = 0x43

var AttrNamelistItem Attr = 0x44

var AttrPriority Attr = 0x45

var AttrSegment Attr = 0x46

var AttrSpecification Attr = 0x47

var AttrStaticLink Attr = 0x48

var AttrType Attr = 0x49

var AttrUseLocation Attr = 0x4A

var AttrVarParam Attr = 0x4B

var AttrVirtuality Attr = 0x4C

var AttrVtableElemLoc Attr = 0x4D

var AttrAllocated Attr = 0x4E

var AttrAssociated Attr = 0x4F

var AttrDataLocation Attr = 0x50

var AttrStride Attr = 0x51

var AttrEntrypc Attr = 0x52

var AttrUseUTF8 Attr = 0x53

var AttrExtension Attr = 0x54

var AttrRanges Attr = 0x55

var AttrTrampoline Attr = 0x56

var AttrCallColumn Attr = 0x57

var AttrCallFile Attr = 0x58

var AttrCallLine Attr = 0x59

var AttrDescription Attr = 0x5A

var AttrBinaryScale Attr = 0x5B

var AttrDecimalScale Attr = 0x5C

var AttrSmall Attr = 0x5D

var AttrDecimalSign Attr = 0x5E

var AttrDigitCount Attr = 0x5F

var AttrPictureString Attr = 0x60

var AttrMutable Attr = 0x61

var AttrThreadsScaled Attr = 0x62

var AttrExplicit Attr = 0x63

var AttrObjectPointer Attr = 0x64

var AttrEndianity Attr = 0x65

var AttrElemental Attr = 0x66

var AttrPure Attr = 0x67

var AttrRecursive Attr = 0x68

var AttrSignature Attr = 0x69

var AttrMainSubprogram Attr = 0x6A

var AttrDataBitOffset Attr = 0x6B

var AttrConstExpr Attr = 0x6C

var AttrEnumClass Attr = 0x6D

var AttrLinkageName Attr = 0x6E

var AttrStringLengthBitSize Attr = 0x6F

var AttrStringLengthByteSize Attr = 0x70

var AttrRank Attr = 0x71

var AttrStrOffsetsBase Attr = 0x72

var AttrAddrBase Attr = 0x73

var AttrRnglistsBase Attr = 0x74

var AttrDwoName Attr = 0x76

var AttrReference Attr = 0x77

var AttrRvalueReference Attr = 0x78

var AttrMacros Attr = 0x79

var AttrCallAllCalls Attr = 0x7A

var AttrCallAllSourceCalls Attr = 0x7B

var AttrCallAllTailCalls Attr = 0x7C

var AttrCallReturnPC Attr = 0x7D

var AttrCallValue Attr = 0x7E

var AttrCallOrigin Attr = 0x7F

var AttrCallParameter Attr = 0x80

var AttrCallPC Attr = 0x81

var AttrCallTailCall Attr = 0x82

var AttrCallTarget Attr = 0x83

var AttrCallTargetClobbered Attr = 0x84

var AttrCallDataLocation Attr = 0x85

var AttrCallDataValue Attr = 0x86

var AttrNoreturn Attr = 0x87

var AttrAlignment Attr = 0x88

var AttrExportSymbols Attr = 0x89

var AttrDeleted Attr = 0x8A

var AttrDefaulted Attr = 0x8B

var AttrLoclistsBase Attr = 0x8C

func (a Attr) GoString() (_r0 []byte) {
	v := a
	_ = v
	if str, ok := __Attr_map()[v]; ok {
		return []byte(moxierun.Concat(moxierun.Lit("dwarf.Attr"), []byte(str)))
	}
	return []byte(moxierun.Concat(moxierun.Lit("dwarf."), []byte(a.String())))
}

type format uint32

var formAddr format = 0x01

var formDwarfBlock2 format = 0x03

var formDwarfBlock4 format = 0x04

var formData2 format = 0x05

var formData4 format = 0x06

var formData8 format = 0x07

var formString format = 0x08

var formDwarfBlock format = 0x09

var formDwarfBlock1 format = 0x0A

var formData1 format = 0x0B

var formFlag format = 0x0C

var formSdata format = 0x0D

var formStrp format = 0x0E

var formUdata format = 0x0F

var formRefAddr format = 0x10

var formRef1 format = 0x11

var formRef2 format = 0x12

var formRef4 format = 0x13

var formRef8 format = 0x14

var formRefUdata format = 0x15

var formIndirect format = 0x16

var formSecOffset format = 0x17

var formExprloc format = 0x18

var formFlagPresent format = 0x19

var formRefSig8 format = 0x20

var formStrx format = 0x1A

var formAddrx format = 0x1B

var formRefSup4 format = 0x1C

var formStrpSup format = 0x1D

var formData16 format = 0x1E

var formLineStrp format = 0x1F

var formImplicitConst format = 0x21

var formLoclistx format = 0x22

var formRnglistx format = 0x23

var formRefSup8 format = 0x24

var formStrx1 format = 0x25

var formStrx2 format = 0x26

var formStrx3 format = 0x27

var formStrx4 format = 0x28

var formAddrx1 format = 0x29

var formAddrx2 format = 0x2A

var formAddrx3 format = 0x2B

var formAddrx4 format = 0x2C

var formGnuRefAlt format = 0x1f20

var formGnuStrpAlt format = 0x1f21

//go:generate stringer -type Tag -trimprefix=Tag
type Tag uint32

var TagArrayType Tag = 0x01

var TagClassType Tag = 0x02

var TagEntryPoint Tag = 0x03

var TagEnumerationType Tag = 0x04

var TagFormalParameter Tag = 0x05

var TagImportedDeclaration Tag = 0x08

var TagLabel Tag = 0x0A

var TagLexDwarfBlock Tag = 0x0B

var TagMember Tag = 0x0D

var TagPointerType Tag = 0x0F

var TagReferenceType Tag = 0x10

var TagCompileUnit Tag = 0x11

var TagStringType Tag = 0x12

var TagStructType Tag = 0x13

var TagSubroutineType Tag = 0x15

var TagTypedef Tag = 0x16

var TagUnionType Tag = 0x17

var TagUnspecifiedParameters Tag = 0x18

var TagVariant Tag = 0x19

var TagCommonDwarfBlock Tag = 0x1A

var TagCommonInclusion Tag = 0x1B

var TagInheritance Tag = 0x1C

var TagInlinedSubroutine Tag = 0x1D

var TagModule Tag = 0x1E

var TagPtrToMemberType Tag = 0x1F

var TagSetType Tag = 0x20

var TagSubrangeType Tag = 0x21

var TagWithStmt Tag = 0x22

var TagAccessDeclaration Tag = 0x23

var TagBaseType Tag = 0x24

var TagCatchDwarfBlock Tag = 0x25

var TagConstType Tag = 0x26

var TagConstant Tag = 0x27

var TagEnumerator Tag = 0x28

var TagFileType Tag = 0x29

var TagFriend Tag = 0x2A

var TagNamelist Tag = 0x2B

var TagNamelistItem Tag = 0x2C

var TagPackedType Tag = 0x2D

var TagSubprogram Tag = 0x2E

var TagTemplateTypeParameter Tag = 0x2F

var TagTemplateValueParameter Tag = 0x30

var TagThrownType Tag = 0x31

var TagTryDwarfBlock Tag = 0x32

var TagVariantPart Tag = 0x33

var TagVariable Tag = 0x34

var TagVolatileType Tag = 0x35

var TagDwarfProcedure Tag = 0x36

var TagRestrictType Tag = 0x37

var TagInterfaceType Tag = 0x38

var TagNamespace Tag = 0x39

var TagImportedModule Tag = 0x3A

var TagUnspecifiedType Tag = 0x3B

var TagPartialUnit Tag = 0x3C

var TagImportedUnit Tag = 0x3D

var TagMutableType Tag = 0x3E

var TagCondition Tag = 0x3F

var TagSharedType Tag = 0x40

var TagTypeUnit Tag = 0x41

var TagRvalueReferenceType Tag = 0x42

var TagTemplateAlias Tag = 0x43

var TagCoarrayType Tag = 0x44

var TagGenericSubrange Tag = 0x45

var TagDynamicType Tag = 0x46

var TagAtomicType Tag = 0x47

var TagCallSite Tag = 0x48

var TagCallSiteParameter Tag = 0x49

var TagSkeletonUnit Tag = 0x4A

var TagImmutableType Tag = 0x4B

func (t Tag) GoString() (_r0 []byte) {
	if t <= TagTemplateAlias {
		return []byte(moxierun.Concat(moxierun.Lit("dwarf.Tag"), []byte(t.String())))
	}
	return []byte(moxierun.Concat(moxierun.Lit("dwarf."), []byte(t.String())))
}

var opAddr int32 = 0x03

var opDeref int32 = 0x06

var opConst1u int32 = 0x08

var opConst1s int32 = 0x09

var opConst2u int32 = 0x0A

var opConst2s int32 = 0x0B

var opConst4u int32 = 0x0C

var opConst4s int32 = 0x0D

var opConst8u int32 = 0x0E

var opConst8s int32 = 0x0F

var opConstu int32 = 0x10

var opConsts int32 = 0x11

var opDup int32 = 0x12

var opDrop int32 = 0x13

var opOver int32 = 0x14

var opPick int32 = 0x15

var opSwap int32 = 0x16

var opRot int32 = 0x17

var opXderef int32 = 0x18

var opAbs int32 = 0x19

var opAnd int32 = 0x1A

var opDiv int32 = 0x1B

var opMinus int32 = 0x1C

var opMod int32 = 0x1D

var opMul int32 = 0x1E

var opNeg int32 = 0x1F

var opNot int32 = 0x20

var opOr int32 = 0x21

var opPlus int32 = 0x22

var opPlusUconst int32 = 0x23

var opShl int32 = 0x24

var opShr int32 = 0x25

var opShra int32 = 0x26

var opXor int32 = 0x27

var opSkip int32 = 0x2F

var opBra int32 = 0x28

var opEq int32 = 0x29

var opGe int32 = 0x2A

var opGt int32 = 0x2B

var opLe int32 = 0x2C

var opLt int32 = 0x2D

var opNe int32 = 0x2E

var opLit0 int32 = 0x30

var opReg0 int32 = 0x50

var opBreg0 int32 = 0x70

var opRegx int32 = 0x90

var opFbreg int32 = 0x91

var opBregx int32 = 0x92

var opPiece int32 = 0x93

var opDerefSize int32 = 0x94

var opXderefSize int32 = 0x95

var opNop int32 = 0x96

var opPushObjAddr int32 = 0x97

var opCall2 int32 = 0x98

var opCall4 int32 = 0x99

var opCallRef int32 = 0x9A

var opFormTLSAddress int32 = 0x9B

var opCallFrameCFA int32 = 0x9C

var opBitPiece int32 = 0x9D

var opImplicitValue int32 = 0x9E

var opStackValue int32 = 0x9F

var opImplicitPointer int32 = 0xA0

var opAddrx int32 = 0xA1

var opConstx int32 = 0xA2

var opEntryValue int32 = 0xA3

var opConstType int32 = 0xA4

var opRegvalType int32 = 0xA5

var opDerefType int32 = 0xA6

var opXderefType int32 = 0xA7

var opConvert int32 = 0xA8

var opReinterpret int32 = 0xA9

var encAddress int64 = 0x01

var encBoolean int64 = 0x02

var encComplexFloat int64 = 0x03

var encFloat int64 = 0x04

var encSigned int64 = 0x05

var encSignedChar int64 = 0x06

var encUnsigned int64 = 0x07

var encUnsignedChar int64 = 0x08

var encImaginaryFloat int64 = 0x09

var encPackedDecimal int32 = 0x0A

var encNumericString int32 = 0x0B

var encEdited int32 = 0x0C

var encSignedFixed int32 = 0x0D

var encUnsignedFixed int32 = 0x0E

var encDecimalFloat int32 = 0x0F

var encUTF int64 = 0x10

var encUCS int64 = 0x11

var encASCII int64 = 0x12

var lnsCopy int32 = 1

var lnsAdvancePC int32 = 2

var lnsAdvanceLine int32 = 3

var lnsSetFile int32 = 4

var lnsSetColumn int32 = 5

var lnsNegateStmt int32 = 6

var lnsSetBasicBlock int32 = 7

var lnsConstAddPC int32 = 8

var lnsFixedAdvancePC int32 = 9

var lnsSetPrologueEnd int32 = 10

var lnsSetEpilogueBegin int32 = 11

var lnsSetISA int32 = 12

var lneEndSequence int32 = 1

var lneSetAddress int32 = 2

var lneDefineFile int32 = 3

var lneSetDiscriminator int32 = 4

var lnctPath int32 = 0x01

var lnctDirectoryIndex int32 = 0x02

var lnctTimestamp int32 = 0x03

var lnctSize int32 = 0x04

var lnctMD5 int32 = 0x05

var lleEndOfList int32 = 0x00

var lleBaseAddressx int32 = 0x01

var lleStartxEndx int32 = 0x02

var lleStartxLength int32 = 0x03

var lleOffsetPair int32 = 0x04

var lleDefaultLocation int32 = 0x05

var lleBaseAddress int32 = 0x06

var lleStartEnd int32 = 0x07

var lleStartLength int32 = 0x08

var utCompile uint8 = 0x01

var utType uint8 = 0x02

var utPartial uint8 = 0x03

var utSkeleton uint8 = 0x04

var utSplitCompile uint8 = 0x05

var utSplitType uint8 = 0x06

var rleEndOfList uint8 = 0x0

var rleBaseAddressx uint8 = 0x1

var rleStartxEndx uint8 = 0x2

var rleStartxLength uint8 = 0x3

var rleOffsetPair uint8 = 0x4

var rleBaseAddress uint8 = 0x5

var rleStartEnd uint8 = 0x6

var rleStartLength uint8 = 0x7
