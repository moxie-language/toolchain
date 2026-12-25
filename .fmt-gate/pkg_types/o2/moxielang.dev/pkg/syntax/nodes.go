package syntax

import (
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxielang.dev/pkg/typeapi"
	"moxieout/moxierun"
	"unsafe"
)

type node struct {
	pos token.Pos
}

func (n *node) Pos() (p token.Pos) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*node).Pos called on nil"))
	}
	return n.pos
}

func (n *node) SetPos(pos token.Pos) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*node).SetPos called on nil"))
	}
	n.pos = pos
}

type File struct {
	Pragma    Pragma
	Comments  []*Comment
	PkgName   *Name
	DeclList  []Decl
	EOF       token.Pos
	GoVersion []byte
	node
}

type (
	ImportDecl struct {
		decl
		Group        *Group
		Pragma       Pragma
		LocalPkgName *Name
		Path         *BasicLit
	}

	ConstDecl struct {
		decl
		Group    *Group
		Pragma   Pragma
		Enum     bool
		NameList []*Name
		Type     Expr
		Values   Expr
	}

	TypeDecl struct {
		decl
		Group      *Group
		Pragma     Pragma
		Name       *Name
		TParamList []*Field
		Alias      bool
		Type       Expr
	}

	VarDecl struct {
		decl
		Group    *Group
		Pragma   Pragma
		NameList []*Name
		Type     Expr
		Values   Expr
	}

	FuncDecl struct {
		decl
		Pragma     Pragma
		Recv       *Field
		Name       *Name
		TParamList []*Field
		Type       *FuncType
		Body       *BlockStmt
	}
)

type DeclKind uint8

const (
	DeclNone   DeclKind = 0
	DeclImport          = DeclKind(1)
	DeclConst           = DeclKind(2)
	DeclType            = DeclKind(3)
	DeclVar             = DeclKind(4)
	DeclFunc            = DeclKind(5)
)

type decl struct {
	kind DeclKind
	node
}

type Decl struct {
	p unsafe.Pointer
}

func NewDecl(ptr unsafe.Pointer, k DeclKind) (d Decl) { return declOf(ptr, k) }

func declOf(ptr unsafe.Pointer, k DeclKind) (d Decl) {
	d.p = ptr
	(*decl)(d.p).kind = k
	return d
}

func (d *Decl) Pos() (p token.Pos) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Decl).Pos called on nil"))
	}
	if d.p == nil {
		return token.Pos{}
	}
	return (*decl)(d.p).pos
}

func (d *Decl) SetPos(pos token.Pos) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Decl).SetPos called on nil"))
	}
	if d.p == nil {
		return
	}
	(*decl)(d.p).pos = pos
}

func (d *Decl) IsNil() (ok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Decl).IsNil called on nil"))
	}
	return d.p == nil
}

func (d *Decl) KindOf() (k DeclKind) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Decl).KindOf called on nil"))
	}
	if d.p == nil {
		return DeclNone
	}
	return (*decl)(d.p).kind
}

func AsImportDecl(d Decl) (x *ImportDecl, ok bool) {
	if d.p == nil || (*decl)(d.p).kind != DeclImport {
		return nil, false
	}
	return (*ImportDecl)(d.p), true
}

func AsConstDecl(d Decl) (x *ConstDecl, ok bool) {
	if d.p == nil || (*decl)(d.p).kind != DeclConst {
		return nil, false
	}
	return (*ConstDecl)(d.p), true
}

func AsTypeDecl(d Decl) (x *TypeDecl, ok bool) {
	if d.p == nil || (*decl)(d.p).kind != DeclType {
		return nil, false
	}
	return (*TypeDecl)(d.p), true
}

func AsVarDecl(d Decl) (x *VarDecl, ok bool) {
	if d.p == nil || (*decl)(d.p).kind != DeclVar {
		return nil, false
	}
	return (*VarDecl)(d.p), true
}

func AsFuncDecl(d Decl) (x *FuncDecl, ok bool) {
	if d.p == nil || (*decl)(d.p).kind != DeclFunc {
		return nil, false
	}
	return (*FuncDecl)(d.p), true
}

type Group struct {
	_ int32
}

func (p *Parser) NewName(pos token.Pos, value []byte) (n *Name) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).NewName called on nil"))
	}
	n = (*Name)(p.nodeAlloc(unsafe.Sizeof(Name{})))
	n.pos = pos
	n.Value = p.arenaBytes([]byte(value))
	return n
}

type (
	BadExpr struct {
		expr
	}

	Name struct {
		expr
		Value []byte
	}

	BasicLit struct {
		expr
		Value []byte
		Kind  token.LitKind
		Bad   bool
	}

	CompositeLit struct {
		expr
		Alloc    bool
		AllocLen Expr
		AllocCap Expr
		Type     Expr
		ElemList []Expr
		NKeys    int32
		Rbrace   token.Pos
	}

	KeyValueExpr struct {
		expr
		Key   Expr
		Value Expr
	}

	FuncLit struct {
		expr
		Type *FuncType
		Body *BlockStmt
	}

	ParenExpr struct {
		expr
		X Expr
	}

	SelectorExpr struct {
		expr
		X   Expr
		Sel *Name
	}

	IndexExpr struct {
		expr
		X     Expr
		Index Expr
	}

	SliceExpr struct {
		expr
		X     Expr
		Index []Expr
		Full  bool
	}

	AssertExpr struct {
		expr
		X    Expr
		Type Expr
	}

	TypeSwitchGuard struct {
		expr
		Lhs *Name
		X   Expr
	}

	Operation struct {
		expr
		Op token.Operator
		X  Expr
		Y  Expr
	}

	CallExpr struct {
		expr
		Alloc   bool
		Fun     Expr
		ArgList []Expr
		HasDots bool
	}

	ListExpr struct {
		expr
		ElemList []Expr
	}

	ArrayType struct {
		expr
		Len  Expr
		Elem Expr
	}

	SliceType struct {
		expr
		Elem Expr
	}

	DotsType struct {
		expr
		Elem Expr
	}

	StructType struct {
		expr
		FieldList []*Field
		TagList   []*BasicLit
	}

	Field struct {
		Name *Name
		Type Expr
		node
	}

	InterfaceType struct {
		expr
		MethodList []*Field
	}

	FuncType struct {
		expr
		ParamList  []*Field
		ResultList []*Field
	}

	MapType struct {
		expr
		Key   Expr
		Value Expr
	}

	ChanType struct {
		expr
		Dir  ChanDir
		Elem Expr
	}
)

type TypeAndValue struct {
	Type typeapi.Type
	exprFlags
}

type exprFlags uint16

func (f exprFlags) IsVoid() (ok bool) { return f&1 != 0 }

func (f exprFlags) IsType() (ok bool) { return f&2 != 0 }

func (f exprFlags) IsBuiltin() (ok bool) { return f&4 != 0 }

func (f exprFlags) IsValue() (ok bool) { return f&8 != 0 }

func (f exprFlags) IsNil() (ok bool) { return f&16 != 0 }

func (f exprFlags) Addressable() (ok bool) { return f&32 != 0 }

func (f exprFlags) Assignable() (ok bool) { return f&64 != 0 }

func (f exprFlags) HasOk() (ok bool) { return f&128 != 0 }

func (f exprFlags) IsRuntimeHelper() (ok bool) { return f&256 != 0 }

func (f exprFlags) SetIsVoid() { f |= 1 }

func (f exprFlags) SetIsType() { f |= 2 }

func (f exprFlags) SetIsBuiltin() { f |= 4 }

func (f exprFlags) SetIsValue() { f |= 8 }

func (f exprFlags) SetIsNil() { f |= 16 }

func (f exprFlags) SetAddressable() { f |= 32 }

func (f exprFlags) SetAssignable() { f |= 64 }

func (f exprFlags) SetHasOk() { f |= 128 }

func (f exprFlags) SetIsRuntimeHelper() { f |= 256 }

type typeAndValue struct {
	tv TypeAndValue
}

func (x *typeAndValue) SetTypeInfo(tv TypeAndValue) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*typeAndValue).SetTypeInfo called on nil"))
	}
	x.tv = tv
}

func (x *typeAndValue) GetTypeInfo() (t TypeAndValue) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*typeAndValue).GetTypeInfo called on nil"))
	}
	return x.tv
}

type expr struct {
	kind ExprKind
	node
	typeAndValue
}

func (*expr) aExpr() {
}

type ExprKind uint8

const (
	ExprNone            ExprKind = 0
	ExprBad                      = ExprKind(1)
	ExprName                     = ExprKind(2)
	ExprBasicLit                 = ExprKind(3)
	ExprCompositeLit             = ExprKind(4)
	ExprKeyValue                 = ExprKind(5)
	ExprFuncLit                  = ExprKind(6)
	ExprParen                    = ExprKind(7)
	ExprSelector                 = ExprKind(8)
	ExprIndex                    = ExprKind(9)
	ExprSlice                    = ExprKind(10)
	ExprAssert                   = ExprKind(11)
	ExprTypeSwitchGuard          = ExprKind(12)
	ExprOperation                = ExprKind(13)
	ExprCall                     = ExprKind(14)
	ExprList                     = ExprKind(15)
	ExprArrayType                = ExprKind(16)
	ExprSliceType                = ExprKind(17)
	ExprDots                     = ExprKind(18)
	ExprStructType               = ExprKind(19)
	ExprInterfaceType            = ExprKind(20)
	ExprFuncType                 = ExprKind(21)
	ExprMapType                  = ExprKind(22)
	ExprChanType                 = ExprKind(23)
)

func ExprKindName(k ExprKind) (s []byte) {
	switch k {
	case ExprBad:
		return moxierun.Lit("BadExpr")
	case ExprName:
		return moxierun.Lit("Name")
	case ExprBasicLit:
		return moxierun.Lit("BasicLit")
	case ExprCompositeLit:
		return moxierun.Lit("CompositeLit")
	case ExprKeyValue:
		return moxierun.Lit("KeyValueExpr")
	case ExprFuncLit:
		return moxierun.Lit("FuncLit")
	case ExprParen:
		return moxierun.Lit("ParenExpr")
	case ExprSelector:
		return moxierun.Lit("SelectorExpr")
	case ExprIndex:
		return moxierun.Lit("IndexExpr")
	case ExprSlice:
		return moxierun.Lit("SliceExpr")
	case ExprAssert:
		return moxierun.Lit("AssertExpr")
	case ExprTypeSwitchGuard:
		return moxierun.Lit("TypeSwitchGuard")
	case ExprOperation:
		return moxierun.Lit("Operation")
	case ExprCall:
		return moxierun.Lit("CallExpr")
	case ExprList:
		return moxierun.Lit("ListExpr")
	case ExprArrayType:
		return moxierun.Lit("ArrayType")
	case ExprSliceType:
		return moxierun.Lit("SliceType")
	case ExprDots:
		return moxierun.Lit("DotsType")
	case ExprStructType:
		return moxierun.Lit("StructType")
	case ExprInterfaceType:
		return moxierun.Lit("InterfaceType")
	case ExprFuncType:
		return moxierun.Lit("FuncType")
	case ExprMapType:
		return moxierun.Lit("MapType")
	case ExprChanType:
		return moxierun.Lit("ChanType")
	}
	return moxierun.Lit("Expr")
}

type Expr struct {
	p unsafe.Pointer
}

func NewExpr(ptr unsafe.Pointer, k ExprKind) (e Expr) { return exprOf(ptr, k) }

func exprOf(ptr unsafe.Pointer, k ExprKind) (e Expr) {
	e.p = ptr
	(*expr)(e.p).kind = k
	return e
}

func (e *Expr) Pos() (p token.Pos) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Expr).Pos called on nil"))
	}
	if e.p == nil {
		return token.Pos{}
	}
	return (*expr)(e.p).pos
}

func (e *Expr) SetPos(pos token.Pos) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Expr).SetPos called on nil"))
	}
	if e.p == nil {
		return
	}
	(*expr)(e.p).pos = pos
}

func (e *Expr) IsNil() (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Expr).IsNil called on nil"))
	}
	return e.p == nil
}

func (e *Expr) KindOf() (k ExprKind) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Expr).KindOf called on nil"))
	}
	if e.p == nil {
		return ExprNone
	}
	return (*expr)(e.p).kind
}

func (e *Expr) SetTypeInfo(tv TypeAndValue) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Expr).SetTypeInfo called on nil"))
	}
	if e.p == nil {
		return
	}
	(*expr)(e.p).typeAndValue.tv = tv
}

func (e *Expr) GetTypeInfo() (tv TypeAndValue) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Expr).GetTypeInfo called on nil"))
	}
	if e.p == nil {
		return TypeAndValue{}
	}
	return (*expr)(e.p).typeAndValue.tv
}

func AsBadExpr(e Expr) (x *BadExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprBad {
		return nil, false
	}
	return (*BadExpr)(e.p), true
}

func AsName(e Expr) (x *Name, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprName {
		return nil, false
	}
	return (*Name)(e.p), true
}

func AsBasicLit(e Expr) (x *BasicLit, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprBasicLit {
		return nil, false
	}
	return (*BasicLit)(e.p), true
}

func AsCompositeLit(e Expr) (x *CompositeLit, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprCompositeLit {
		return nil, false
	}
	return (*CompositeLit)(e.p), true
}

func AsKeyValueExpr(e Expr) (x *KeyValueExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprKeyValue {
		return nil, false
	}
	return (*KeyValueExpr)(e.p), true
}

func AsFuncLit(e Expr) (x *FuncLit, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprFuncLit {
		return nil, false
	}
	return (*FuncLit)(e.p), true
}

func AsParenExpr(e Expr) (x *ParenExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprParen {
		return nil, false
	}
	return (*ParenExpr)(e.p), true
}

func AsSelectorExpr(e Expr) (x *SelectorExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprSelector {
		return nil, false
	}
	return (*SelectorExpr)(e.p), true
}

func AsIndexExpr(e Expr) (x *IndexExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprIndex {
		return nil, false
	}
	return (*IndexExpr)(e.p), true
}

func AsSliceExpr(e Expr) (x *SliceExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprSlice {
		return nil, false
	}
	return (*SliceExpr)(e.p), true
}

func AsAssertExpr(e Expr) (x *AssertExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprAssert {
		return nil, false
	}
	return (*AssertExpr)(e.p), true
}

func AsTypeSwitchGuard(e Expr) (x *TypeSwitchGuard, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprTypeSwitchGuard {
		return nil, false
	}
	return (*TypeSwitchGuard)(e.p), true
}

func AsOperation(e Expr) (x *Operation, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprOperation {
		return nil, false
	}
	return (*Operation)(e.p), true
}

func AsCallExpr(e Expr) (x *CallExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprCall {
		return nil, false
	}
	return (*CallExpr)(e.p), true
}

func AsListExpr(e Expr) (x *ListExpr, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprList {
		return nil, false
	}
	return (*ListExpr)(e.p), true
}

func AsArrayType(e Expr) (x *ArrayType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprArrayType {
		return nil, false
	}
	return (*ArrayType)(e.p), true
}

func AsSliceType(e Expr) (x *SliceType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprSliceType {
		return nil, false
	}
	return (*SliceType)(e.p), true
}

func AsDotsType(e Expr) (x *DotsType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprDots {
		return nil, false
	}
	return (*DotsType)(e.p), true
}

func AsStructType(e Expr) (x *StructType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprStructType {
		return nil, false
	}
	return (*StructType)(e.p), true
}

func AsInterfaceType(e Expr) (x *InterfaceType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprInterfaceType {
		return nil, false
	}
	return (*InterfaceType)(e.p), true
}

func AsFuncType(e Expr) (x *FuncType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprFuncType {
		return nil, false
	}
	return (*FuncType)(e.p), true
}

func AsMapType(e Expr) (x *MapType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprMapType {
		return nil, false
	}
	return (*MapType)(e.p), true
}

func AsChanType(e Expr) (x *ChanType, ok bool) {
	if e.p == nil || (*expr)(e.p).kind != ExprChanType {
		return nil, false
	}
	return (*ChanType)(e.p), true
}

type ChanDir uint32

const (
	_        ChanDir = 0
	SendOnly         = ChanDir(1)
	RecvOnly         = ChanDir(2)
)

type (
	EmptyStmt struct {
		simpleStmt
	}

	LabeledStmt struct {
		stmt
		Label *Name
		Stmt  Stmt
	}

	BlockStmt struct {
		stmt
		List       []Stmt
		Rbrace     token.Pos
		HasComment bool
	}

	ExprStmt struct {
		simpleStmt
		X Expr
	}

	SendStmt struct {
		simpleStmt
		Chan  Expr
		Value Expr
	}

	DeclStmt struct {
		stmt
		DeclList []Decl
	}

	AssignStmt struct {
		simpleStmt
		Op  token.Operator
		Lhs Expr
		Rhs Expr
	}

	BranchStmt struct {
		stmt
		Tok    token.Token
		Label  *Name
		Target Stmt
	}

	CallStmt struct {
		stmt
		Tok     token.Token
		Call    Expr
		DeferAt Expr
	}

	ReturnStmt struct {
		stmt
		Results Expr
	}

	IfStmt struct {
		stmt
		Init Stmt
		Cond Expr
		Then *BlockStmt
		Else Stmt
	}

	ForStmt struct {
		stmt
		Init Stmt
		Cond Expr
		Post Stmt
		Body *BlockStmt
	}

	SwitchStmt struct {
		stmt
		Init   Stmt
		Tag    Expr
		Body   []*CaseClause
		Rbrace token.Pos
	}

	SelectStmt struct {
		stmt
		Body   []*CommClause
		Rbrace token.Pos
	}
)

type (
	RangeClause struct {
		simpleStmt
		Lhs Expr
		Def bool
		X   Expr
	}

	CaseClause struct {
		Cases Expr
		Body  []Stmt
		Colon token.Pos
		node
	}

	CommClause struct {
		Comm  Stmt
		Body  []Stmt
		Colon token.Pos
		node
	}
)

type stmt struct {
	kind StmtKind
	node
}

type simpleStmt struct {
	stmt
}

type StmtKind uint8

const (
	StmtNone    StmtKind = 0
	StmtEmpty            = StmtKind(1)
	StmtLabeled          = StmtKind(2)
	StmtBlock            = StmtKind(3)
	StmtExpr             = StmtKind(4)
	StmtSend             = StmtKind(5)
	StmtDecl             = StmtKind(6)
	StmtAssign           = StmtKind(7)
	StmtBranch           = StmtKind(8)
	StmtCall             = StmtKind(9)
	StmtReturn           = StmtKind(10)
	StmtIf               = StmtKind(11)
	StmtFor              = StmtKind(12)
	StmtSwitch           = StmtKind(13)
	StmtSelect           = StmtKind(14)
	StmtRange            = StmtKind(15)
)

func StmtKindName(k StmtKind) (s []byte) {
	switch k {
	case StmtEmpty:
		return moxierun.Lit("EmptyStmt")
	case StmtLabeled:
		return moxierun.Lit("LabeledStmt")
	case StmtBlock:
		return moxierun.Lit("BlockStmt")
	case StmtExpr:
		return moxierun.Lit("ExprStmt")
	case StmtSend:
		return moxierun.Lit("SendStmt")
	case StmtDecl:
		return moxierun.Lit("DeclStmt")
	case StmtAssign:
		return moxierun.Lit("AssignStmt")
	case StmtBranch:
		return moxierun.Lit("BranchStmt")
	case StmtCall:
		return moxierun.Lit("CallStmt")
	case StmtReturn:
		return moxierun.Lit("ReturnStmt")
	case StmtIf:
		return moxierun.Lit("IfStmt")
	case StmtFor:
		return moxierun.Lit("ForStmt")
	case StmtSwitch:
		return moxierun.Lit("SwitchStmt")
	case StmtSelect:
		return moxierun.Lit("SelectStmt")
	case StmtRange:
		return moxierun.Lit("RangeClause")
	}
	return moxierun.Lit("Stmt")
}

type Stmt struct {
	p unsafe.Pointer
}

func NewStmt(ptr unsafe.Pointer, k StmtKind) (st Stmt) { return stmtOf(ptr, k) }

func stmtOf(ptr unsafe.Pointer, k StmtKind) (st Stmt) {
	st.p = ptr
	(*stmt)(st.p).kind = k
	return st
}

func (b *BlockStmt) AsStmt() (st Stmt) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*BlockStmt).AsStmt called on nil"))
	}
	if b == nil {
		return st
	}
	return stmtOf(unsafe.Pointer(b), StmtBlock)
}

func (st *Stmt) Pos() (p token.Pos) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Stmt).Pos called on nil"))
	}
	if st.p == nil {
		return token.Pos{}
	}
	return (*stmt)(st.p).pos
}

func (st *Stmt) SetPos(pos token.Pos) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Stmt).SetPos called on nil"))
	}
	if st.p == nil {
		return
	}
	(*stmt)(st.p).pos = pos
}

func (st *Stmt) IsNil() (ok bool) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Stmt).IsNil called on nil"))
	}
	return st.p == nil
}

func (st *Stmt) KindOf() (k StmtKind) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Stmt).KindOf called on nil"))
	}
	if st.p == nil {
		return StmtNone
	}
	return (*stmt)(st.p).kind
}

func AsEmptyStmt(st Stmt) (x *EmptyStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtEmpty {
		return nil, false
	}
	return (*EmptyStmt)(st.p), true
}

func AsLabeledStmt(st Stmt) (x *LabeledStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtLabeled {
		return nil, false
	}
	return (*LabeledStmt)(st.p), true
}

func AsBlockStmt(st Stmt) (x *BlockStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtBlock {
		return nil, false
	}
	return (*BlockStmt)(st.p), true
}

func AsExprStmt(st Stmt) (x *ExprStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtExpr {
		return nil, false
	}
	return (*ExprStmt)(st.p), true
}

func AsSendStmt(st Stmt) (x *SendStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtSend {
		return nil, false
	}
	return (*SendStmt)(st.p), true
}

func AsDeclStmt(st Stmt) (x *DeclStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtDecl {
		return nil, false
	}
	return (*DeclStmt)(st.p), true
}

func AsAssignStmt(st Stmt) (x *AssignStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtAssign {
		return nil, false
	}
	return (*AssignStmt)(st.p), true
}

func AsBranchStmt(st Stmt) (x *BranchStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtBranch {
		return nil, false
	}
	return (*BranchStmt)(st.p), true
}

func AsCallStmt(st Stmt) (x *CallStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtCall {
		return nil, false
	}
	return (*CallStmt)(st.p), true
}

func AsReturnStmt(st Stmt) (x *ReturnStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtReturn {
		return nil, false
	}
	return (*ReturnStmt)(st.p), true
}

func AsIfStmt(st Stmt) (x *IfStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtIf {
		return nil, false
	}
	return (*IfStmt)(st.p), true
}

func AsForStmt(st Stmt) (x *ForStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtFor {
		return nil, false
	}
	return (*ForStmt)(st.p), true
}

func AsSwitchStmt(st Stmt) (x *SwitchStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtSwitch {
		return nil, false
	}
	return (*SwitchStmt)(st.p), true
}

func AsRangeClause(st Stmt) (x *RangeClause, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtRange {
		return nil, false
	}
	return (*RangeClause)(st.p), true
}

func AsSelectStmt(st Stmt) (x *SelectStmt, ok bool) {
	if st.p == nil || (*stmt)(st.p).kind != StmtSelect {
		return nil, false
	}
	return (*SelectStmt)(st.p), true
}

type CommentKind uint32

const (
	Above CommentKind = 0
	Below             = CommentKind(1)
	Left              = CommentKind(2)
	Right             = CommentKind(3)
)

type Comment struct {
	Slash token.Pos
	Text  []byte
	Kind  CommentKind
	Next  *Comment
}

//mxtogo:generated stringer
func (v node) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v File) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ImportDecl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ConstDecl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v TypeDecl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v VarDecl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FuncDecl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Decl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Group) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v BadExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Name) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v BasicLit) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CompositeLit) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v KeyValueExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FuncLit) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ParenExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SelectorExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v IndexExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SliceExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AssertExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v TypeSwitchGuard) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Operation) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CallExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ListExpr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ArrayType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SliceType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DotsType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v StructType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Field) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v InterfaceType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FuncType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v MapType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ChanType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v TypeAndValue) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typeAndValue) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v expr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Expr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v EmptyStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v LabeledStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v BlockStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ExprStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SendStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v DeclStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AssignStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v BranchStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CallStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ReturnStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v IfStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ForStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SwitchStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SelectStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RangeClause) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CaseClause) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CommClause) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v stmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v simpleStmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Stmt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Comment) String() string {
	return string(moxierun.Render(v))
}
