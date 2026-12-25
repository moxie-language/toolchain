package moxie

const (
	PanicStrategyPrint = 0 + 1
	PanicStrategyTrap  = 1 + 1
)

type HashmapAlgorithm uint8

const (
	HashmapAlgorithmBinary    HashmapAlgorithm = 0
	HashmapAlgorithmContent                    = HashmapAlgorithm(1)
	HashmapAlgorithmInterface                  = HashmapAlgorithm(2)
)
