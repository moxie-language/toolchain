package bech32

type ChecksumConst int32

var Version0Const ChecksumConst = 1

var VersionMConst ChecksumConst = 0x2bc830a3

type Version uint8

const (
	Version0 Version = 0

	VersionM = Version(1)

	VersionUnknown = Version(2)
)

func VersionToConsts() (consts map[Version]ChecksumConst) {
	return map[Version]ChecksumConst{0: Version0Const, Version(1): VersionMConst}
}

func ConstsToVersion() (versions map[ChecksumConst]Version) {
	return map[ChecksumConst]Version{1: Version0, 0x2bc830a3: VersionM}
}
