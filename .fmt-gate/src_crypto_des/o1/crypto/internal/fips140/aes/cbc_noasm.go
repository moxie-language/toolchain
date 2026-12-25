package aes

func cryptBlocksEnc(b *Block, civ []byte, dst []byte, src []byte) {
	cryptBlocksEncGeneric(b, civ, dst, src)
}

func cryptBlocksDec(b *Block, civ []byte, dst []byte, src []byte) {
	cryptBlocksDecGeneric(b, civ, dst, src)
}
