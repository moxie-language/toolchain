package syscall

func cmsgAlignOf(salen int32) (rn int32) {
	salign := int32(sizeofPtr)
	_ = salign
	return (salen + salign - 1) & ^(salign - 1)
}
