package types

import "moxieout/moxierun"

type TCTypeAndValue struct {
	Type  Type
	Value ConstVal
	mode  exprMode
}

type exprMode uint8

const (
	modeInvalid exprMode = 0
	modeVoid             = exprMode(1)
	modeValue            = exprMode(2)
	modeVar              = exprMode(3)
	modeConst            = exprMode(4)
	modeType             = exprMode(5)
	modeBuiltin          = exprMode(6)
	modePkg              = exprMode(7)
	modeNil              = exprMode(8)
)

func (tv *TCTypeAndValue) IsValue() (ok bool) {
	if tv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCTypeAndValue).IsValue called on nil"))
	}
	return tv.mode == modeValue || tv.mode == modeVar || tv.mode == modeConst || tv.mode == modeNil
}

func (tv *TCTypeAndValue) IsType() (ok bool) {
	if tv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCTypeAndValue).IsType called on nil"))
	}
	return tv.mode == modeType
}

func (tv *TCTypeAndValue) IsBuiltin() (ok bool) {
	if tv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCTypeAndValue).IsBuiltin called on nil"))
	}
	return tv.mode == modeBuiltin
}

func (tv *TCTypeAndValue) IsConst() (ok bool) {
	if tv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCTypeAndValue).IsConst called on nil"))
	}
	return tv.mode == modeConst
}

func (tv *TCTypeAndValue) Addressable() (ok bool) {
	if tv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCTypeAndValue).Addressable called on nil"))
	}
	return tv.mode == modeVar
}

type Selection struct {
	Kind  SelectionKind
	Recv  Type
	Obj   Object
	Index []int32
	Indir bool
}

type SelectionKind int32

const (
	FieldVal   SelectionKind = 0
	MethodVal                = SelectionKind(1)
	MethodExpr               = SelectionKind(2)
)

func (s *Selection) Indirect() (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Selection).Indirect called on nil"))
	}
	return s.Indir
}

func (s *Selection) SelType() (t Type) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Selection).SelType called on nil"))
	}
	switch s.Kind {
	case FieldVal:
		return ObjectType(s.Obj)
	case MethodVal:
		sig := func() *Signature {
			__moxie_recv := AsTCFunc(s.Obj)
			_ = __moxie_recv
			return __moxie_recv.Signature()
		}()

		return func() Type {
			__moxie_recv := NewSignature(nil, sig.Params, sig.Results, sig.Variadic)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case MethodExpr:

		return func() Type {
			__moxie_recv := func() *Signature {
				__moxie_recv := AsTCFunc(s.Obj)
				return __moxie_recv.Signature()
			}()
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	return nil
}
//mxtogo:generated stringer
func (v TCTypeAndValue) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Selection) String() string {
	return string(moxierun.Render(v))
}
