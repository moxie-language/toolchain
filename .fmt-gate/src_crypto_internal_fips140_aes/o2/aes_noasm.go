package aes

import "moxieout/moxierun"

type block struct {
	blockExpanded
}

func newBlock(c *Block, key []byte) (ret0 *Block) {
	newBlockExpanded(&c.blockExpanded, key)
	return c
}

func encryptBlock(c *Block, dst []byte, src []byte) {
	encryptBlockGeneric(&c.blockExpanded, dst, src)
}

func decryptBlock(c *Block, dst []byte, src []byte) {
	decryptBlockGeneric(&c.blockExpanded, dst, src)
}

func checkGenericIsExpected() {
}
//mxtogo:generated stringer
func (v block) String() string {
	return string(moxierun.Render(v))
}
