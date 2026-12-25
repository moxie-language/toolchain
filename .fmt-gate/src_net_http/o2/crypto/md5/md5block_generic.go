package md5

var haveAsm = false

func block(dig *digest, p []byte) { blockGeneric(dig, p) }
