package big

func addVV(z []Word, x []Word, y []Word) (c Word) { return addVV_g(z, x, y) }

func subVV(z []Word, x []Word, y []Word) (c Word) { return subVV_g(z, x, y) }

func lshVU(z []Word, x []Word, s uint32) (c Word) { return lshVU_g(z, x, s) }

func rshVU(z []Word, x []Word, s uint32) (c Word) { return rshVU_g(z, x, s) }

func mulAddVWW(z []Word, x []Word, y Word, r Word) (c Word) {
	return mulAddVWW_g(z, x, y, r)
}

func addMulVVWW(z []Word, x []Word, y []Word, m Word, a Word) (c Word) {
	return addMulVVWW_g(z, x, y, m, a)
}
