package field

func feMul(v *Element, x *Element, y *Element) { feMulGeneric(v, x, y) }

func feSquare(v *Element, x *Element) { feSquareGeneric(v, x) }
