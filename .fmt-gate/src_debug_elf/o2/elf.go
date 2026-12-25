package elf

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var EI_CLASS int32 = 4

var EI_DATA int32 = 5

var EI_VERSION int32 = 6

var EI_OSABI int32 = 7

var EI_ABIVERSION int32 = 8

var EI_PAD int32 = 9

var EI_NIDENT int32 = 16

var ELFMAG = moxierun.Lit("\177ELF")

type Version byte

var EV_NONE Version = 0

var EV_CURRENT Version = 1

func (i Version) String() (_r0 string) {
	versionStrings := []intName{{0, moxierun.Lit("EV_NONE")}, {1, moxierun.Lit("EV_CURRENT")}}
	_ = versionStrings
	return string(stringName(uint32(i), versionStrings, false))
}

func (i Version) GoString() (_r0 []byte) {
	versionStrings := []intName{{0, moxierun.Lit("EV_NONE")}, {1, moxierun.Lit("EV_CURRENT")}}
	_ = versionStrings
	return []byte(stringName(uint32(i), versionStrings, true))
}

type Class byte

var ELFCLASSNONE Class = 0

var ELFCLASS32 Class = 1

var ELFCLASS64 Class = 2

func (i Class) String() (_r0 string) {
	classStrings := []intName{{0, moxierun.Lit("ELFCLASSNONE")}, {1, moxierun.Lit("ELFCLASS32")}, {2, moxierun.Lit("ELFCLASS64")}}
	_ = classStrings
	return string(stringName(uint32(i), classStrings, false))
}

func (i Class) GoString() (_r0 []byte) {
	classStrings := []intName{{0, moxierun.Lit("ELFCLASSNONE")}, {1, moxierun.Lit("ELFCLASS32")}, {2, moxierun.Lit("ELFCLASS64")}}
	_ = classStrings
	return []byte(stringName(uint32(i), classStrings, true))
}

type Data byte

var ELFDATANONE Data = 0

var ELFDATA2LSB Data = 1

var ELFDATA2MSB Data = 2

func (i Data) String() (_r0 string) {
	dataStrings := []intName{{0, moxierun.Lit("ELFDATANONE")}, {1, moxierun.Lit("ELFDATA2LSB")}, {2, moxierun.Lit("ELFDATA2MSB")}}
	_ = dataStrings
	return string(stringName(uint32(i), dataStrings, false))
}

func (i Data) GoString() (_r0 []byte) {
	dataStrings := []intName{{0, moxierun.Lit("ELFDATANONE")}, {1, moxierun.Lit("ELFDATA2LSB")}, {2, moxierun.Lit("ELFDATA2MSB")}}
	_ = dataStrings
	return []byte(stringName(uint32(i), dataStrings, true))
}

type OSABI byte

var ELFOSABI_NONE OSABI = 0

var ELFOSABI_HPUX OSABI = 1

var ELFOSABI_NETBSD OSABI = 2

var ELFOSABI_LINUX OSABI = 3

var ELFOSABI_HURD OSABI = 4

var ELFOSABI_86OPEN OSABI = 5

var ELFOSABI_SOLARIS OSABI = 6

var ELFOSABI_AIX OSABI = 7

var ELFOSABI_IRIX OSABI = 8

var ELFOSABI_FREEBSD OSABI = 9

var ELFOSABI_TRU64 OSABI = 10

var ELFOSABI_MODESTO OSABI = 11

var ELFOSABI_OPENBSD OSABI = 12

var ELFOSABI_OPENVMS OSABI = 13

var ELFOSABI_NSK OSABI = 14

var ELFOSABI_AROS OSABI = 15

var ELFOSABI_FENIXOS OSABI = 16

var ELFOSABI_CLOUDABI OSABI = 17

var ELFOSABI_ARM OSABI = 97

var ELFOSABI_STANDALONE OSABI = 255

func (i OSABI) String() (_r0 string) {
	osabiStrings := []intName{{0, moxierun.Lit("ELFOSABI_NONE")}, {1, moxierun.Lit("ELFOSABI_HPUX")}, {2, moxierun.Lit("ELFOSABI_NETBSD")}, {3, moxierun.Lit("ELFOSABI_LINUX")}, {4, moxierun.Lit("ELFOSABI_HURD")}, {5, moxierun.Lit("ELFOSABI_86OPEN")}, {6, moxierun.Lit("ELFOSABI_SOLARIS")}, {7, moxierun.Lit("ELFOSABI_AIX")}, {8, moxierun.Lit("ELFOSABI_IRIX")}, {9, moxierun.Lit("ELFOSABI_FREEBSD")}, {10, moxierun.Lit("ELFOSABI_TRU64")}, {11, moxierun.Lit("ELFOSABI_MODESTO")}, {12, moxierun.Lit("ELFOSABI_OPENBSD")}, {13, moxierun.Lit("ELFOSABI_OPENVMS")}, {14, moxierun.Lit("ELFOSABI_NSK")}, {15, moxierun.Lit("ELFOSABI_AROS")}, {16, moxierun.Lit("ELFOSABI_FENIXOS")}, {17, moxierun.Lit("ELFOSABI_CLOUDABI")}, {97, moxierun.Lit("ELFOSABI_ARM")}, {255, moxierun.Lit("ELFOSABI_STANDALONE")}}
	_ = osabiStrings
	return string(stringName(uint32(i), osabiStrings, false))
}

func (i OSABI) GoString() (_r0 []byte) {
	osabiStrings := []intName{{0, moxierun.Lit("ELFOSABI_NONE")}, {1, moxierun.Lit("ELFOSABI_HPUX")}, {2, moxierun.Lit("ELFOSABI_NETBSD")}, {3, moxierun.Lit("ELFOSABI_LINUX")}, {4, moxierun.Lit("ELFOSABI_HURD")}, {5, moxierun.Lit("ELFOSABI_86OPEN")}, {6, moxierun.Lit("ELFOSABI_SOLARIS")}, {7, moxierun.Lit("ELFOSABI_AIX")}, {8, moxierun.Lit("ELFOSABI_IRIX")}, {9, moxierun.Lit("ELFOSABI_FREEBSD")}, {10, moxierun.Lit("ELFOSABI_TRU64")}, {11, moxierun.Lit("ELFOSABI_MODESTO")}, {12, moxierun.Lit("ELFOSABI_OPENBSD")}, {13, moxierun.Lit("ELFOSABI_OPENVMS")}, {14, moxierun.Lit("ELFOSABI_NSK")}, {15, moxierun.Lit("ELFOSABI_AROS")}, {16, moxierun.Lit("ELFOSABI_FENIXOS")}, {17, moxierun.Lit("ELFOSABI_CLOUDABI")}, {97, moxierun.Lit("ELFOSABI_ARM")}, {255, moxierun.Lit("ELFOSABI_STANDALONE")}}
	_ = osabiStrings
	return []byte(stringName(uint32(i), osabiStrings, true))
}

type Type uint16

var ET_NONE Type = 0

var ET_REL Type = 1

var ET_EXEC Type = 2

var ET_DYN Type = 3

var ET_CORE Type = 4

var ET_LOOS Type = 0xfe00

var ET_HIOS Type = 0xfeff

var ET_LOPROC Type = 0xff00

var ET_HIPROC Type = 0xffff

func (i Type) String() (_r0 string) {
	typeStrings := []intName{{0, moxierun.Lit("ET_NONE")}, {1, moxierun.Lit("ET_REL")}, {2, moxierun.Lit("ET_EXEC")}, {3, moxierun.Lit("ET_DYN")}, {4, moxierun.Lit("ET_CORE")}, {0xfe00, moxierun.Lit("ET_LOOS")}, {0xfeff, moxierun.Lit("ET_HIOS")}, {0xff00, moxierun.Lit("ET_LOPROC")}, {0xffff, moxierun.Lit("ET_HIPROC")}}
	_ = typeStrings
	return string(stringName(uint32(i), typeStrings, false))
}

func (i Type) GoString() (_r0 []byte) {
	typeStrings := []intName{{0, moxierun.Lit("ET_NONE")}, {1, moxierun.Lit("ET_REL")}, {2, moxierun.Lit("ET_EXEC")}, {3, moxierun.Lit("ET_DYN")}, {4, moxierun.Lit("ET_CORE")}, {0xfe00, moxierun.Lit("ET_LOOS")}, {0xfeff, moxierun.Lit("ET_HIOS")}, {0xff00, moxierun.Lit("ET_LOPROC")}, {0xffff, moxierun.Lit("ET_HIPROC")}}
	_ = typeStrings
	return []byte(stringName(uint32(i), typeStrings, true))
}

type Machine uint16

var EM_NONE Machine = 0

var EM_M32 Machine = 1

var EM_SPARC Machine = 2

var EM_386 Machine = 3

var EM_68K Machine = 4

var EM_88K Machine = 5

var EM_860 Machine = 7

var EM_MIPS Machine = 8

var EM_S370 Machine = 9

var EM_MIPS_RS3_LE Machine = 10

var EM_PARISC Machine = 15

var EM_VPP500 Machine = 17

var EM_SPARC32PLUS Machine = 18

var EM_960 Machine = 19

var EM_PPC Machine = 20

var EM_PPC64 Machine = 21

var EM_S390 Machine = 22

var EM_V800 Machine = 36

var EM_FR20 Machine = 37

var EM_RH32 Machine = 38

var EM_RCE Machine = 39

var EM_ARM Machine = 40

var EM_SH Machine = 42

var EM_SPARCV9 Machine = 43

var EM_TRICORE Machine = 44

var EM_ARC Machine = 45

var EM_H8_300 Machine = 46

var EM_H8_300H Machine = 47

var EM_H8S Machine = 48

var EM_H8_500 Machine = 49

var EM_IA_64 Machine = 50

var EM_MIPS_X Machine = 51

var EM_COLDFIRE Machine = 52

var EM_68HC12 Machine = 53

var EM_MMA Machine = 54

var EM_PCP Machine = 55

var EM_NCPU Machine = 56

var EM_NDR1 Machine = 57

var EM_STARCORE Machine = 58

var EM_ME16 Machine = 59

var EM_ST100 Machine = 60

var EM_TINYJ Machine = 61

var EM_X86_64 Machine = 62

var EM_PDSP Machine = 63

var EM_PDP10 Machine = 64

var EM_PDP11 Machine = 65

var EM_FX66 Machine = 66

var EM_ST9PLUS Machine = 67

var EM_ST7 Machine = 68

var EM_68HC16 Machine = 69

var EM_68HC11 Machine = 70

var EM_68HC08 Machine = 71

var EM_68HC05 Machine = 72

var EM_SVX Machine = 73

var EM_ST19 Machine = 74

var EM_VAX Machine = 75

var EM_CRIS Machine = 76

var EM_JAVELIN Machine = 77

var EM_FIREPATH Machine = 78

var EM_ZSP Machine = 79

var EM_MMIX Machine = 80

var EM_HUANY Machine = 81

var EM_PRISM Machine = 82

var EM_AVR Machine = 83

var EM_FR30 Machine = 84

var EM_D10V Machine = 85

var EM_D30V Machine = 86

var EM_V850 Machine = 87

var EM_M32R Machine = 88

var EM_MN10300 Machine = 89

var EM_MN10200 Machine = 90

var EM_PJ Machine = 91

var EM_OPENRISC Machine = 92

var EM_ARC_COMPACT Machine = 93

var EM_XTENSA Machine = 94

var EM_VIDEOCORE Machine = 95

var EM_TMM_GPP Machine = 96

var EM_NS32K Machine = 97

var EM_TPC Machine = 98

var EM_SNP1K Machine = 99

var EM_ST200 Machine = 100

var EM_IP2K Machine = 101

var EM_MAX Machine = 102

var EM_CR Machine = 103

var EM_F2MC16 Machine = 104

var EM_MSP430 Machine = 105

var EM_BLACKFIN Machine = 106

var EM_SE_C33 Machine = 107

var EM_SEP Machine = 108

var EM_ARCA Machine = 109

var EM_UNICORE Machine = 110

var EM_EXCESS Machine = 111

var EM_DXP Machine = 112

var EM_ALTERA_NIOS2 Machine = 113

var EM_CRX Machine = 114

var EM_XGATE Machine = 115

var EM_C166 Machine = 116

var EM_M16C Machine = 117

var EM_DSPIC30F Machine = 118

var EM_CE Machine = 119

var EM_M32C Machine = 120

var EM_TSK3000 Machine = 131

var EM_RS08 Machine = 132

var EM_SHARC Machine = 133

var EM_ECOG2 Machine = 134

var EM_SCORE7 Machine = 135

var EM_DSP24 Machine = 136

var EM_VIDEOCORE3 Machine = 137

var EM_LATTICEMICO32 Machine = 138

var EM_SE_C17 Machine = 139

var EM_TI_C6000 Machine = 140

var EM_TI_C2000 Machine = 141

var EM_TI_C5500 Machine = 142

var EM_TI_ARP32 Machine = 143

var EM_TI_PRU Machine = 144

var EM_MMDSP_PLUS Machine = 160

var EM_CYPRESS_M8C Machine = 161

var EM_R32C Machine = 162

var EM_TRIMEDIA Machine = 163

var EM_QDSP6 Machine = 164

var EM_8051 Machine = 165

var EM_STXP7X Machine = 166

var EM_NDS32 Machine = 167

var EM_ECOG1 Machine = 168

var EM_ECOG1X Machine = 168

var EM_MAXQ30 Machine = 169

var EM_XIMO16 Machine = 170

var EM_MANIK Machine = 171

var EM_CRAYNV2 Machine = 172

var EM_RX Machine = 173

var EM_METAG Machine = 174

var EM_MCST_ELBRUS Machine = 175

var EM_ECOG16 Machine = 176

var EM_CR16 Machine = 177

var EM_ETPU Machine = 178

var EM_SLE9X Machine = 179

var EM_L10M Machine = 180

var EM_K10M Machine = 181

var EM_AARCH64 Machine = 183

var EM_AVR32 Machine = 185

var EM_STM8 Machine = 186

var EM_TILE64 Machine = 187

var EM_TILEPRO Machine = 188

var EM_MICROBLAZE Machine = 189

var EM_CUDA Machine = 190

var EM_TILEGX Machine = 191

var EM_CLOUDSHIELD Machine = 192

var EM_COREA_1ST Machine = 193

var EM_COREA_2ND Machine = 194

var EM_ARC_COMPACT2 Machine = 195

var EM_OPEN8 Machine = 196

var EM_RL78 Machine = 197

var EM_VIDEOCORE5 Machine = 198

var EM_78KOR Machine = 199

var EM_56800EX Machine = 200

var EM_BA1 Machine = 201

var EM_BA2 Machine = 202

var EM_XCORE Machine = 203

var EM_MCHP_PIC Machine = 204

var EM_INTEL205 Machine = 205

var EM_INTEL206 Machine = 206

var EM_INTEL207 Machine = 207

var EM_INTEL208 Machine = 208

var EM_INTEL209 Machine = 209

var EM_KM32 Machine = 210

var EM_KMX32 Machine = 211

var EM_KMX16 Machine = 212

var EM_KMX8 Machine = 213

var EM_KVARC Machine = 214

var EM_CDP Machine = 215

var EM_COGE Machine = 216

var EM_COOL Machine = 217

var EM_NORC Machine = 218

var EM_CSR_KALIMBA Machine = 219

var EM_Z80 Machine = 220

var EM_VISIUM Machine = 221

var EM_FT32 Machine = 222

var EM_MOXIE Machine = 223

var EM_AMDGPU Machine = 224

var EM_RISCV Machine = 243

var EM_LANAI Machine = 244

var EM_BPF Machine = 247

var EM_LOONGARCH Machine = 258

var EM_486 Machine = 6

var EM_MIPS_RS4_BE Machine = 10

var EM_ALPHA_STD Machine = 41

var EM_ALPHA Machine = 0x9026

func (i Machine) String() (_r0 string) {
	machineStrings := []intName{{0, moxierun.Lit("EM_NONE")}, {1, moxierun.Lit("EM_M32")}, {2, moxierun.Lit("EM_SPARC")}, {3, moxierun.Lit("EM_386")}, {4, moxierun.Lit("EM_68K")}, {5, moxierun.Lit("EM_88K")}, {7, moxierun.Lit("EM_860")}, {8, moxierun.Lit("EM_MIPS")}, {9, moxierun.Lit("EM_S370")}, {10, moxierun.Lit("EM_MIPS_RS3_LE")}, {15, moxierun.Lit("EM_PARISC")}, {17, moxierun.Lit("EM_VPP500")}, {18, moxierun.Lit("EM_SPARC32PLUS")}, {19, moxierun.Lit("EM_960")}, {20, moxierun.Lit("EM_PPC")}, {21, moxierun.Lit("EM_PPC64")}, {22, moxierun.Lit("EM_S390")}, {36, moxierun.Lit("EM_V800")}, {37, moxierun.Lit("EM_FR20")}, {38, moxierun.Lit("EM_RH32")}, {39, moxierun.Lit("EM_RCE")}, {40, moxierun.Lit("EM_ARM")}, {42, moxierun.Lit("EM_SH")}, {43, moxierun.Lit("EM_SPARCV9")}, {44, moxierun.Lit("EM_TRICORE")}, {45, moxierun.Lit("EM_ARC")}, {46, moxierun.Lit("EM_H8_300")}, {47, moxierun.Lit("EM_H8_300H")}, {48, moxierun.Lit("EM_H8S")}, {49, moxierun.Lit("EM_H8_500")}, {50, moxierun.Lit("EM_IA_64")}, {51, moxierun.Lit("EM_MIPS_X")}, {52, moxierun.Lit("EM_COLDFIRE")}, {53, moxierun.Lit("EM_68HC12")}, {54, moxierun.Lit("EM_MMA")}, {55, moxierun.Lit("EM_PCP")}, {56, moxierun.Lit("EM_NCPU")}, {57, moxierun.Lit("EM_NDR1")}, {58, moxierun.Lit("EM_STARCORE")}, {59, moxierun.Lit("EM_ME16")}, {60, moxierun.Lit("EM_ST100")}, {61, moxierun.Lit("EM_TINYJ")}, {62, moxierun.Lit("EM_X86_64")}, {63, moxierun.Lit("EM_PDSP")}, {64, moxierun.Lit("EM_PDP10")}, {65, moxierun.Lit("EM_PDP11")}, {66, moxierun.Lit("EM_FX66")}, {67, moxierun.Lit("EM_ST9PLUS")}, {68, moxierun.Lit("EM_ST7")}, {69, moxierun.Lit("EM_68HC16")}, {70, moxierun.Lit("EM_68HC11")}, {71, moxierun.Lit("EM_68HC08")}, {72, moxierun.Lit("EM_68HC05")}, {73, moxierun.Lit("EM_SVX")}, {74, moxierun.Lit("EM_ST19")}, {75, moxierun.Lit("EM_VAX")}, {76, moxierun.Lit("EM_CRIS")}, {77, moxierun.Lit("EM_JAVELIN")}, {78, moxierun.Lit("EM_FIREPATH")}, {79, moxierun.Lit("EM_ZSP")}, {80, moxierun.Lit("EM_MMIX")}, {81, moxierun.Lit("EM_HUANY")}, {82, moxierun.Lit("EM_PRISM")}, {83, moxierun.Lit("EM_AVR")}, {84, moxierun.Lit("EM_FR30")}, {85, moxierun.Lit("EM_D10V")}, {86, moxierun.Lit("EM_D30V")}, {87, moxierun.Lit("EM_V850")}, {88, moxierun.Lit("EM_M32R")}, {89, moxierun.Lit("EM_MN10300")}, {90, moxierun.Lit("EM_MN10200")}, {91, moxierun.Lit("EM_PJ")}, {92, moxierun.Lit("EM_OPENRISC")}, {93, moxierun.Lit("EM_ARC_COMPACT")}, {94, moxierun.Lit("EM_XTENSA")}, {95, moxierun.Lit("EM_VIDEOCORE")}, {96, moxierun.Lit("EM_TMM_GPP")}, {97, moxierun.Lit("EM_NS32K")}, {98, moxierun.Lit("EM_TPC")}, {99, moxierun.Lit("EM_SNP1K")}, {100, moxierun.Lit("EM_ST200")}, {101, moxierun.Lit("EM_IP2K")}, {102, moxierun.Lit("EM_MAX")}, {103, moxierun.Lit("EM_CR")}, {104, moxierun.Lit("EM_F2MC16")}, {105, moxierun.Lit("EM_MSP430")}, {106, moxierun.Lit("EM_BLACKFIN")}, {107, moxierun.Lit("EM_SE_C33")}, {108, moxierun.Lit("EM_SEP")}, {109, moxierun.Lit("EM_ARCA")}, {110, moxierun.Lit("EM_UNICORE")}, {111, moxierun.Lit("EM_EXCESS")}, {112, moxierun.Lit("EM_DXP")}, {113, moxierun.Lit("EM_ALTERA_NIOS2")}, {114, moxierun.Lit("EM_CRX")}, {115, moxierun.Lit("EM_XGATE")}, {116, moxierun.Lit("EM_C166")}, {117, moxierun.Lit("EM_M16C")}, {118, moxierun.Lit("EM_DSPIC30F")}, {119, moxierun.Lit("EM_CE")}, {120, moxierun.Lit("EM_M32C")}, {131, moxierun.Lit("EM_TSK3000")}, {132, moxierun.Lit("EM_RS08")}, {133, moxierun.Lit("EM_SHARC")}, {134, moxierun.Lit("EM_ECOG2")}, {135, moxierun.Lit("EM_SCORE7")}, {136, moxierun.Lit("EM_DSP24")}, {137, moxierun.Lit("EM_VIDEOCORE3")}, {138, moxierun.Lit("EM_LATTICEMICO32")}, {139, moxierun.Lit("EM_SE_C17")}, {140, moxierun.Lit("EM_TI_C6000")}, {141, moxierun.Lit("EM_TI_C2000")}, {142, moxierun.Lit("EM_TI_C5500")}, {143, moxierun.Lit("EM_TI_ARP32")}, {144, moxierun.Lit("EM_TI_PRU")}, {160, moxierun.Lit("EM_MMDSP_PLUS")}, {161, moxierun.Lit("EM_CYPRESS_M8C")}, {162, moxierun.Lit("EM_R32C")}, {163, moxierun.Lit("EM_TRIMEDIA")}, {164, moxierun.Lit("EM_QDSP6")}, {165, moxierun.Lit("EM_8051")}, {166, moxierun.Lit("EM_STXP7X")}, {167, moxierun.Lit("EM_NDS32")}, {168, moxierun.Lit("EM_ECOG1")}, {168, moxierun.Lit("EM_ECOG1X")}, {169, moxierun.Lit("EM_MAXQ30")}, {170, moxierun.Lit("EM_XIMO16")}, {171, moxierun.Lit("EM_MANIK")}, {172, moxierun.Lit("EM_CRAYNV2")}, {173, moxierun.Lit("EM_RX")}, {174, moxierun.Lit("EM_METAG")}, {175, moxierun.Lit("EM_MCST_ELBRUS")}, {176, moxierun.Lit("EM_ECOG16")}, {177, moxierun.Lit("EM_CR16")}, {178, moxierun.Lit("EM_ETPU")}, {179, moxierun.Lit("EM_SLE9X")}, {180, moxierun.Lit("EM_L10M")}, {181, moxierun.Lit("EM_K10M")}, {183, moxierun.Lit("EM_AARCH64")}, {185, moxierun.Lit("EM_AVR32")}, {186, moxierun.Lit("EM_STM8")}, {187, moxierun.Lit("EM_TILE64")}, {188, moxierun.Lit("EM_TILEPRO")}, {189, moxierun.Lit("EM_MICROBLAZE")}, {190, moxierun.Lit("EM_CUDA")}, {191, moxierun.Lit("EM_TILEGX")}, {192, moxierun.Lit("EM_CLOUDSHIELD")}, {193, moxierun.Lit("EM_COREA_1ST")}, {194, moxierun.Lit("EM_COREA_2ND")}, {195, moxierun.Lit("EM_ARC_COMPACT2")}, {196, moxierun.Lit("EM_OPEN8")}, {197, moxierun.Lit("EM_RL78")}, {198, moxierun.Lit("EM_VIDEOCORE5")}, {199, moxierun.Lit("EM_78KOR")}, {200, moxierun.Lit("EM_56800EX")}, {201, moxierun.Lit("EM_BA1")}, {202, moxierun.Lit("EM_BA2")}, {203, moxierun.Lit("EM_XCORE")}, {204, moxierun.Lit("EM_MCHP_PIC")}, {205, moxierun.Lit("EM_INTEL205")}, {206, moxierun.Lit("EM_INTEL206")}, {207, moxierun.Lit("EM_INTEL207")}, {208, moxierun.Lit("EM_INTEL208")}, {209, moxierun.Lit("EM_INTEL209")}, {210, moxierun.Lit("EM_KM32")}, {211, moxierun.Lit("EM_KMX32")}, {212, moxierun.Lit("EM_KMX16")}, {213, moxierun.Lit("EM_KMX8")}, {214, moxierun.Lit("EM_KVARC")}, {215, moxierun.Lit("EM_CDP")}, {216, moxierun.Lit("EM_COGE")}, {217, moxierun.Lit("EM_COOL")}, {218, moxierun.Lit("EM_NORC")}, {219, moxierun.Lit("EM_CSR_KALIMBA ")}, {220, moxierun.Lit("EM_Z80 ")}, {221, moxierun.Lit("EM_VISIUM ")}, {222, moxierun.Lit("EM_FT32 ")}, {223, moxierun.Lit("EM_MOXIE")}, {224, moxierun.Lit("EM_AMDGPU")}, {243, moxierun.Lit("EM_RISCV")}, {244, moxierun.Lit("EM_LANAI")}, {247, moxierun.Lit("EM_BPF")}, {258, moxierun.Lit("EM_LOONGARCH")}, {6, moxierun.Lit("EM_486")}, {10, moxierun.Lit("EM_MIPS_RS4_BE")}, {41, moxierun.Lit("EM_ALPHA_STD")}, {0x9026, moxierun.Lit("EM_ALPHA")}}
	_ = machineStrings

	return string(stringName(uint32(i), machineStrings, false))
}

func (i Machine) GoString() (_r0 []byte) {
	machineStrings := []intName{{0, moxierun.Lit("EM_NONE")}, {1, moxierun.Lit("EM_M32")}, {2, moxierun.Lit("EM_SPARC")}, {3, moxierun.Lit("EM_386")}, {4, moxierun.Lit("EM_68K")}, {5, moxierun.Lit("EM_88K")}, {7, moxierun.Lit("EM_860")}, {8, moxierun.Lit("EM_MIPS")}, {9, moxierun.Lit("EM_S370")}, {10, moxierun.Lit("EM_MIPS_RS3_LE")}, {15, moxierun.Lit("EM_PARISC")}, {17, moxierun.Lit("EM_VPP500")}, {18, moxierun.Lit("EM_SPARC32PLUS")}, {19, moxierun.Lit("EM_960")}, {20, moxierun.Lit("EM_PPC")}, {21, moxierun.Lit("EM_PPC64")}, {22, moxierun.Lit("EM_S390")}, {36, moxierun.Lit("EM_V800")}, {37, moxierun.Lit("EM_FR20")}, {38, moxierun.Lit("EM_RH32")}, {39, moxierun.Lit("EM_RCE")}, {40, moxierun.Lit("EM_ARM")}, {42, moxierun.Lit("EM_SH")}, {43, moxierun.Lit("EM_SPARCV9")}, {44, moxierun.Lit("EM_TRICORE")}, {45, moxierun.Lit("EM_ARC")}, {46, moxierun.Lit("EM_H8_300")}, {47, moxierun.Lit("EM_H8_300H")}, {48, moxierun.Lit("EM_H8S")}, {49, moxierun.Lit("EM_H8_500")}, {50, moxierun.Lit("EM_IA_64")}, {51, moxierun.Lit("EM_MIPS_X")}, {52, moxierun.Lit("EM_COLDFIRE")}, {53, moxierun.Lit("EM_68HC12")}, {54, moxierun.Lit("EM_MMA")}, {55, moxierun.Lit("EM_PCP")}, {56, moxierun.Lit("EM_NCPU")}, {57, moxierun.Lit("EM_NDR1")}, {58, moxierun.Lit("EM_STARCORE")}, {59, moxierun.Lit("EM_ME16")}, {60, moxierun.Lit("EM_ST100")}, {61, moxierun.Lit("EM_TINYJ")}, {62, moxierun.Lit("EM_X86_64")}, {63, moxierun.Lit("EM_PDSP")}, {64, moxierun.Lit("EM_PDP10")}, {65, moxierun.Lit("EM_PDP11")}, {66, moxierun.Lit("EM_FX66")}, {67, moxierun.Lit("EM_ST9PLUS")}, {68, moxierun.Lit("EM_ST7")}, {69, moxierun.Lit("EM_68HC16")}, {70, moxierun.Lit("EM_68HC11")}, {71, moxierun.Lit("EM_68HC08")}, {72, moxierun.Lit("EM_68HC05")}, {73, moxierun.Lit("EM_SVX")}, {74, moxierun.Lit("EM_ST19")}, {75, moxierun.Lit("EM_VAX")}, {76, moxierun.Lit("EM_CRIS")}, {77, moxierun.Lit("EM_JAVELIN")}, {78, moxierun.Lit("EM_FIREPATH")}, {79, moxierun.Lit("EM_ZSP")}, {80, moxierun.Lit("EM_MMIX")}, {81, moxierun.Lit("EM_HUANY")}, {82, moxierun.Lit("EM_PRISM")}, {83, moxierun.Lit("EM_AVR")}, {84, moxierun.Lit("EM_FR30")}, {85, moxierun.Lit("EM_D10V")}, {86, moxierun.Lit("EM_D30V")}, {87, moxierun.Lit("EM_V850")}, {88, moxierun.Lit("EM_M32R")}, {89, moxierun.Lit("EM_MN10300")}, {90, moxierun.Lit("EM_MN10200")}, {91, moxierun.Lit("EM_PJ")}, {92, moxierun.Lit("EM_OPENRISC")}, {93, moxierun.Lit("EM_ARC_COMPACT")}, {94, moxierun.Lit("EM_XTENSA")}, {95, moxierun.Lit("EM_VIDEOCORE")}, {96, moxierun.Lit("EM_TMM_GPP")}, {97, moxierun.Lit("EM_NS32K")}, {98, moxierun.Lit("EM_TPC")}, {99, moxierun.Lit("EM_SNP1K")}, {100, moxierun.Lit("EM_ST200")}, {101, moxierun.Lit("EM_IP2K")}, {102, moxierun.Lit("EM_MAX")}, {103, moxierun.Lit("EM_CR")}, {104, moxierun.Lit("EM_F2MC16")}, {105, moxierun.Lit("EM_MSP430")}, {106, moxierun.Lit("EM_BLACKFIN")}, {107, moxierun.Lit("EM_SE_C33")}, {108, moxierun.Lit("EM_SEP")}, {109, moxierun.Lit("EM_ARCA")}, {110, moxierun.Lit("EM_UNICORE")}, {111, moxierun.Lit("EM_EXCESS")}, {112, moxierun.Lit("EM_DXP")}, {113, moxierun.Lit("EM_ALTERA_NIOS2")}, {114, moxierun.Lit("EM_CRX")}, {115, moxierun.Lit("EM_XGATE")}, {116, moxierun.Lit("EM_C166")}, {117, moxierun.Lit("EM_M16C")}, {118, moxierun.Lit("EM_DSPIC30F")}, {119, moxierun.Lit("EM_CE")}, {120, moxierun.Lit("EM_M32C")}, {131, moxierun.Lit("EM_TSK3000")}, {132, moxierun.Lit("EM_RS08")}, {133, moxierun.Lit("EM_SHARC")}, {134, moxierun.Lit("EM_ECOG2")}, {135, moxierun.Lit("EM_SCORE7")}, {136, moxierun.Lit("EM_DSP24")}, {137, moxierun.Lit("EM_VIDEOCORE3")}, {138, moxierun.Lit("EM_LATTICEMICO32")}, {139, moxierun.Lit("EM_SE_C17")}, {140, moxierun.Lit("EM_TI_C6000")}, {141, moxierun.Lit("EM_TI_C2000")}, {142, moxierun.Lit("EM_TI_C5500")}, {143, moxierun.Lit("EM_TI_ARP32")}, {144, moxierun.Lit("EM_TI_PRU")}, {160, moxierun.Lit("EM_MMDSP_PLUS")}, {161, moxierun.Lit("EM_CYPRESS_M8C")}, {162, moxierun.Lit("EM_R32C")}, {163, moxierun.Lit("EM_TRIMEDIA")}, {164, moxierun.Lit("EM_QDSP6")}, {165, moxierun.Lit("EM_8051")}, {166, moxierun.Lit("EM_STXP7X")}, {167, moxierun.Lit("EM_NDS32")}, {168, moxierun.Lit("EM_ECOG1")}, {168, moxierun.Lit("EM_ECOG1X")}, {169, moxierun.Lit("EM_MAXQ30")}, {170, moxierun.Lit("EM_XIMO16")}, {171, moxierun.Lit("EM_MANIK")}, {172, moxierun.Lit("EM_CRAYNV2")}, {173, moxierun.Lit("EM_RX")}, {174, moxierun.Lit("EM_METAG")}, {175, moxierun.Lit("EM_MCST_ELBRUS")}, {176, moxierun.Lit("EM_ECOG16")}, {177, moxierun.Lit("EM_CR16")}, {178, moxierun.Lit("EM_ETPU")}, {179, moxierun.Lit("EM_SLE9X")}, {180, moxierun.Lit("EM_L10M")}, {181, moxierun.Lit("EM_K10M")}, {183, moxierun.Lit("EM_AARCH64")}, {185, moxierun.Lit("EM_AVR32")}, {186, moxierun.Lit("EM_STM8")}, {187, moxierun.Lit("EM_TILE64")}, {188, moxierun.Lit("EM_TILEPRO")}, {189, moxierun.Lit("EM_MICROBLAZE")}, {190, moxierun.Lit("EM_CUDA")}, {191, moxierun.Lit("EM_TILEGX")}, {192, moxierun.Lit("EM_CLOUDSHIELD")}, {193, moxierun.Lit("EM_COREA_1ST")}, {194, moxierun.Lit("EM_COREA_2ND")}, {195, moxierun.Lit("EM_ARC_COMPACT2")}, {196, moxierun.Lit("EM_OPEN8")}, {197, moxierun.Lit("EM_RL78")}, {198, moxierun.Lit("EM_VIDEOCORE5")}, {199, moxierun.Lit("EM_78KOR")}, {200, moxierun.Lit("EM_56800EX")}, {201, moxierun.Lit("EM_BA1")}, {202, moxierun.Lit("EM_BA2")}, {203, moxierun.Lit("EM_XCORE")}, {204, moxierun.Lit("EM_MCHP_PIC")}, {205, moxierun.Lit("EM_INTEL205")}, {206, moxierun.Lit("EM_INTEL206")}, {207, moxierun.Lit("EM_INTEL207")}, {208, moxierun.Lit("EM_INTEL208")}, {209, moxierun.Lit("EM_INTEL209")}, {210, moxierun.Lit("EM_KM32")}, {211, moxierun.Lit("EM_KMX32")}, {212, moxierun.Lit("EM_KMX16")}, {213, moxierun.Lit("EM_KMX8")}, {214, moxierun.Lit("EM_KVARC")}, {215, moxierun.Lit("EM_CDP")}, {216, moxierun.Lit("EM_COGE")}, {217, moxierun.Lit("EM_COOL")}, {218, moxierun.Lit("EM_NORC")}, {219, moxierun.Lit("EM_CSR_KALIMBA ")}, {220, moxierun.Lit("EM_Z80 ")}, {221, moxierun.Lit("EM_VISIUM ")}, {222, moxierun.Lit("EM_FT32 ")}, {223, moxierun.Lit("EM_MOXIE")}, {224, moxierun.Lit("EM_AMDGPU")}, {243, moxierun.Lit("EM_RISCV")}, {244, moxierun.Lit("EM_LANAI")}, {247, moxierun.Lit("EM_BPF")}, {258, moxierun.Lit("EM_LOONGARCH")}, {6, moxierun.Lit("EM_486")}, {10, moxierun.Lit("EM_MIPS_RS4_BE")}, {41, moxierun.Lit("EM_ALPHA_STD")}, {0x9026, moxierun.Lit("EM_ALPHA")}}
	_ = machineStrings

	return []byte(stringName(uint32(i), machineStrings, true))
}

type SectionIndex int32

var SHN_UNDEF SectionIndex = 0

var SHN_LORESERVE SectionIndex = 0xff00

var SHN_LOPROC SectionIndex = 0xff00

var SHN_HIPROC SectionIndex = 0xff1f

var SHN_LOOS SectionIndex = 0xff20

var SHN_HIOS SectionIndex = 0xff3f

var SHN_ABS SectionIndex = 0xfff1

var SHN_COMMON SectionIndex = 0xfff2

var SHN_XINDEX SectionIndex = 0xffff

var SHN_HIRESERVE SectionIndex = 0xffff

func (i SectionIndex) String() (_r0 string) {
	shnStrings := []intName{{0, moxierun.Lit("SHN_UNDEF")}, {0xff00, moxierun.Lit("SHN_LOPROC")}, {0xff20, moxierun.Lit("SHN_LOOS")}, {0xfff1, moxierun.Lit("SHN_ABS")}, {0xfff2, moxierun.Lit("SHN_COMMON")}, {0xffff, moxierun.Lit("SHN_XINDEX")}}
	_ = shnStrings
	return string(stringName(uint32(i), shnStrings, false))
}

func (i SectionIndex) GoString() (_r0 []byte) {
	shnStrings := []intName{{0, moxierun.Lit("SHN_UNDEF")}, {0xff00, moxierun.Lit("SHN_LOPROC")}, {0xff20, moxierun.Lit("SHN_LOOS")}, {0xfff1, moxierun.Lit("SHN_ABS")}, {0xfff2, moxierun.Lit("SHN_COMMON")}, {0xffff, moxierun.Lit("SHN_XINDEX")}}
	_ = shnStrings
	return []byte(stringName(uint32(i), shnStrings, true))
}

type SectionType uint32

var SHT_NULL SectionType = 0

var SHT_PROGBITS SectionType = 1

var SHT_SYMTAB SectionType = 2

var SHT_STRTAB SectionType = 3

var SHT_RELA SectionType = 4

var SHT_HASH SectionType = 5

var SHT_DYNAMIC SectionType = 6

var SHT_NOTE SectionType = 7

var SHT_NOBITS SectionType = 8

var SHT_REL SectionType = 9

var SHT_SHLIB SectionType = 10

var SHT_DYNSYM SectionType = 11

var SHT_INIT_ARRAY SectionType = 14

var SHT_FINI_ARRAY SectionType = 15

var SHT_PREINIT_ARRAY SectionType = 16

var SHT_GROUP SectionType = 17

var SHT_SYMTAB_SHNDX SectionType = 18

var SHT_LOOS SectionType = 0x60000000

var SHT_GNU_ATTRIBUTES SectionType = 0x6ffffff5

var SHT_GNU_HASH SectionType = 0x6ffffff6

var SHT_GNU_LIBLIST SectionType = 0x6ffffff7

var SHT_GNU_VERDEF SectionType = 0x6ffffffd

var SHT_GNU_VERNEED SectionType = 0x6ffffffe

var SHT_GNU_VERSYM SectionType = 0x6fffffff

var SHT_HIOS SectionType = 0x6fffffff

var SHT_LOPROC SectionType = 0x70000000

var SHT_RISCV_ATTRIBUTES SectionType = 0x70000003

var SHT_MIPS_ABIFLAGS SectionType = 0x7000002a

var SHT_HIPROC SectionType = 0x7fffffff

var SHT_LOUSER SectionType = 0x80000000

var SHT_HIUSER SectionType = 0xffffffff

func (i SectionType) String() (_r0 string) {
	shtStrings := []intName{{0, moxierun.Lit("SHT_NULL")}, {1, moxierun.Lit("SHT_PROGBITS")}, {2, moxierun.Lit("SHT_SYMTAB")}, {3, moxierun.Lit("SHT_STRTAB")}, {4, moxierun.Lit("SHT_RELA")}, {5, moxierun.Lit("SHT_HASH")}, {6, moxierun.Lit("SHT_DYNAMIC")}, {7, moxierun.Lit("SHT_NOTE")}, {8, moxierun.Lit("SHT_NOBITS")}, {9, moxierun.Lit("SHT_REL")}, {10, moxierun.Lit("SHT_SHLIB")}, {11, moxierun.Lit("SHT_DYNSYM")}, {14, moxierun.Lit("SHT_INIT_ARRAY")}, {15, moxierun.Lit("SHT_FINI_ARRAY")}, {16, moxierun.Lit("SHT_PREINIT_ARRAY")}, {17, moxierun.Lit("SHT_GROUP")}, {18, moxierun.Lit("SHT_SYMTAB_SHNDX")}, {0x60000000, moxierun.Lit("SHT_LOOS")}, {0x6ffffff5, moxierun.Lit("SHT_GNU_ATTRIBUTES")}, {0x6ffffff6, moxierun.Lit("SHT_GNU_HASH")}, {0x6ffffff7, moxierun.Lit("SHT_GNU_LIBLIST")}, {0x6ffffffd, moxierun.Lit("SHT_GNU_VERDEF")}, {0x6ffffffe, moxierun.Lit("SHT_GNU_VERNEED")}, {0x6fffffff, moxierun.Lit("SHT_GNU_VERSYM")}, {0x70000000, moxierun.Lit("SHT_LOPROC")}, {0x7000002a, moxierun.Lit("SHT_MIPS_ABIFLAGS")}, {0x7fffffff, moxierun.Lit("SHT_HIPROC")}, {0x80000000, moxierun.Lit("SHT_LOUSER")}, {0xffffffff, moxierun.Lit("SHT_HIUSER")}}
	_ = shtStrings

	return string(stringName(uint32(i), shtStrings, false))
}

func (i SectionType) GoString() (_r0 []byte) {
	shtStrings := []intName{{0, moxierun.Lit("SHT_NULL")}, {1, moxierun.Lit("SHT_PROGBITS")}, {2, moxierun.Lit("SHT_SYMTAB")}, {3, moxierun.Lit("SHT_STRTAB")}, {4, moxierun.Lit("SHT_RELA")}, {5, moxierun.Lit("SHT_HASH")}, {6, moxierun.Lit("SHT_DYNAMIC")}, {7, moxierun.Lit("SHT_NOTE")}, {8, moxierun.Lit("SHT_NOBITS")}, {9, moxierun.Lit("SHT_REL")}, {10, moxierun.Lit("SHT_SHLIB")}, {11, moxierun.Lit("SHT_DYNSYM")}, {14, moxierun.Lit("SHT_INIT_ARRAY")}, {15, moxierun.Lit("SHT_FINI_ARRAY")}, {16, moxierun.Lit("SHT_PREINIT_ARRAY")}, {17, moxierun.Lit("SHT_GROUP")}, {18, moxierun.Lit("SHT_SYMTAB_SHNDX")}, {0x60000000, moxierun.Lit("SHT_LOOS")}, {0x6ffffff5, moxierun.Lit("SHT_GNU_ATTRIBUTES")}, {0x6ffffff6, moxierun.Lit("SHT_GNU_HASH")}, {0x6ffffff7, moxierun.Lit("SHT_GNU_LIBLIST")}, {0x6ffffffd, moxierun.Lit("SHT_GNU_VERDEF")}, {0x6ffffffe, moxierun.Lit("SHT_GNU_VERNEED")}, {0x6fffffff, moxierun.Lit("SHT_GNU_VERSYM")}, {0x70000000, moxierun.Lit("SHT_LOPROC")}, {0x7000002a, moxierun.Lit("SHT_MIPS_ABIFLAGS")}, {0x7fffffff, moxierun.Lit("SHT_HIPROC")}, {0x80000000, moxierun.Lit("SHT_LOUSER")}, {0xffffffff, moxierun.Lit("SHT_HIUSER")}}
	_ = shtStrings

	return []byte(stringName(uint32(i), shtStrings, true))
}

type SectionFlag uint32

var SHF_WRITE SectionFlag = 0x1

var SHF_ALLOC SectionFlag = 0x2

var SHF_EXECINSTR SectionFlag = 0x4

var SHF_MERGE SectionFlag = 0x10

var SHF_STRINGS SectionFlag = 0x20

var SHF_INFO_LINK SectionFlag = 0x40

var SHF_LINK_ORDER SectionFlag = 0x80

var SHF_OS_NONCONFORMING SectionFlag = 0x100

var SHF_GROUP SectionFlag = 0x200

var SHF_TLS SectionFlag = 0x400

var SHF_COMPRESSED SectionFlag = 0x800

var SHF_MASKOS SectionFlag = 0x0ff00000

var SHF_MASKPROC SectionFlag = 0xf0000000

func (i SectionFlag) String() (_r0 string) {
	shfStrings := []intName{{0x1, moxierun.Lit("SHF_WRITE")}, {0x2, moxierun.Lit("SHF_ALLOC")}, {0x4, moxierun.Lit("SHF_EXECINSTR")}, {0x10, moxierun.Lit("SHF_MERGE")}, {0x20, moxierun.Lit("SHF_STRINGS")}, {0x40, moxierun.Lit("SHF_INFO_LINK")}, {0x80, moxierun.Lit("SHF_LINK_ORDER")}, {0x100, moxierun.Lit("SHF_OS_NONCONFORMING")}, {0x200, moxierun.Lit("SHF_GROUP")}, {0x400, moxierun.Lit("SHF_TLS")}, {0x800, moxierun.Lit("SHF_COMPRESSED")}}
	_ = shfStrings
	return string(flagName(uint32(i), shfStrings, false))
}

func (i SectionFlag) GoString() (_r0 []byte) {
	shfStrings := []intName{{0x1, moxierun.Lit("SHF_WRITE")}, {0x2, moxierun.Lit("SHF_ALLOC")}, {0x4, moxierun.Lit("SHF_EXECINSTR")}, {0x10, moxierun.Lit("SHF_MERGE")}, {0x20, moxierun.Lit("SHF_STRINGS")}, {0x40, moxierun.Lit("SHF_INFO_LINK")}, {0x80, moxierun.Lit("SHF_LINK_ORDER")}, {0x100, moxierun.Lit("SHF_OS_NONCONFORMING")}, {0x200, moxierun.Lit("SHF_GROUP")}, {0x400, moxierun.Lit("SHF_TLS")}, {0x800, moxierun.Lit("SHF_COMPRESSED")}}
	_ = shfStrings
	return []byte(flagName(uint32(i), shfStrings, true))
}

type CompressionType int32

var COMPRESS_ZLIB CompressionType = 1

var COMPRESS_ZSTD CompressionType = 2

var COMPRESS_LOOS CompressionType = 0x60000000

var COMPRESS_HIOS CompressionType = 0x6fffffff

var COMPRESS_LOPROC CompressionType = 0x70000000

var COMPRESS_HIPROC CompressionType = 0x7fffffff

func (i CompressionType) String() (_r0 string) {
	compressionStrings := []intName{{1, moxierun.Lit("COMPRESS_ZLIB")}, {2, moxierun.Lit("COMPRESS_ZSTD")}, {0x60000000, moxierun.Lit("COMPRESS_LOOS")}, {0x6fffffff, moxierun.Lit("COMPRESS_HIOS")}, {0x70000000, moxierun.Lit("COMPRESS_LOPROC")}, {0x7fffffff, moxierun.Lit("COMPRESS_HIPROC")}}
	_ = compressionStrings
	return string(stringName(uint32(i), compressionStrings, false))
}

func (i CompressionType) GoString() (_r0 []byte) {
	compressionStrings := []intName{{1, moxierun.Lit("COMPRESS_ZLIB")}, {2, moxierun.Lit("COMPRESS_ZSTD")}, {0x60000000, moxierun.Lit("COMPRESS_LOOS")}, {0x6fffffff, moxierun.Lit("COMPRESS_HIOS")}, {0x70000000, moxierun.Lit("COMPRESS_LOPROC")}, {0x7fffffff, moxierun.Lit("COMPRESS_HIPROC")}}
	_ = compressionStrings
	return []byte(stringName(uint32(i), compressionStrings, true))
}

type ProgType int32

var PT_NULL ProgType = 0

var PT_LOAD ProgType = 1

var PT_DYNAMIC ProgType = 2

var PT_INTERP ProgType = 3

var PT_NOTE ProgType = 4

var PT_SHLIB ProgType = 5

var PT_PHDR ProgType = 6

var PT_TLS ProgType = 7

var PT_LOOS ProgType = 0x60000000

var PT_GNU_EH_FRAME ProgType = 0x6474e550

var PT_GNU_STACK ProgType = 0x6474e551

var PT_GNU_RELRO ProgType = 0x6474e552

var PT_GNU_PROPERTY ProgType = 0x6474e553

var PT_GNU_MBIND_LO ProgType = 0x6474e555

var PT_GNU_MBIND_HI ProgType = 0x6474f554

var PT_PAX_FLAGS ProgType = 0x65041580

var PT_OPENBSD_RANDOMIZE ProgType = 0x65a3dbe6

var PT_OPENBSD_WXNEEDED ProgType = 0x65a3dbe7

var PT_OPENBSD_NOBTCFI ProgType = 0x65a3dbe8

var PT_OPENBSD_BOOTDATA ProgType = 0x65a41be6

var PT_SUNW_EH_FRAME ProgType = 0x6474e550

var PT_SUNWSTACK ProgType = 0x6ffffffb

var PT_HIOS ProgType = 0x6fffffff

var PT_LOPROC ProgType = 0x70000000

var PT_ARM_ARCHEXT ProgType = 0x70000000

var PT_ARM_EXIDX ProgType = 0x70000001

var PT_AARCH64_ARCHEXT ProgType = 0x70000000

var PT_AARCH64_UNWIND ProgType = 0x70000001

var PT_MIPS_REGINFO ProgType = 0x70000000

var PT_MIPS_RTPROC ProgType = 0x70000001

var PT_MIPS_OPTIONS ProgType = 0x70000002

var PT_MIPS_ABIFLAGS ProgType = 0x70000003

var PT_RISCV_ATTRIBUTES ProgType = 0x70000003

var PT_S390_PGSTE ProgType = 0x70000000

var PT_HIPROC ProgType = 0x7fffffff

func (i ProgType) String() (_r0 string) {
	ptStrings := []intName{{0, moxierun.Lit("PT_NULL")}, {1, moxierun.Lit("PT_LOAD")}, {2, moxierun.Lit("PT_DYNAMIC")}, {3, moxierun.Lit("PT_INTERP")}, {4, moxierun.Lit("PT_NOTE")}, {5, moxierun.Lit("PT_SHLIB")}, {6, moxierun.Lit("PT_PHDR")}, {7, moxierun.Lit("PT_TLS")}, {0x60000000, moxierun.Lit("PT_LOOS")}, {0x6474e550, moxierun.Lit("PT_GNU_EH_FRAME")}, {0x6474e551, moxierun.Lit("PT_GNU_STACK")}, {0x6474e552, moxierun.Lit("PT_GNU_RELRO")}, {0x6474e553, moxierun.Lit("PT_GNU_PROPERTY")}, {0x65041580, moxierun.Lit("PT_PAX_FLAGS")}, {0x65a3dbe6, moxierun.Lit("PT_OPENBSD_RANDOMIZE")}, {0x65a3dbe7, moxierun.Lit("PT_OPENBSD_WXNEEDED")}, {0x65a41be6, moxierun.Lit("PT_OPENBSD_BOOTDATA")}, {0x6ffffffb, moxierun.Lit("PT_SUNWSTACK")}, {0x6fffffff, moxierun.Lit("PT_HIOS")}, {0x70000000, moxierun.Lit("PT_LOPROC")}, {0x7fffffff, moxierun.Lit("PT_HIPROC")}}
	_ = ptStrings

	return string(stringName(uint32(i), ptStrings, false))
}

func (i ProgType) GoString() (_r0 []byte) {
	ptStrings := []intName{{0, moxierun.Lit("PT_NULL")}, {1, moxierun.Lit("PT_LOAD")}, {2, moxierun.Lit("PT_DYNAMIC")}, {3, moxierun.Lit("PT_INTERP")}, {4, moxierun.Lit("PT_NOTE")}, {5, moxierun.Lit("PT_SHLIB")}, {6, moxierun.Lit("PT_PHDR")}, {7, moxierun.Lit("PT_TLS")}, {0x60000000, moxierun.Lit("PT_LOOS")}, {0x6474e550, moxierun.Lit("PT_GNU_EH_FRAME")}, {0x6474e551, moxierun.Lit("PT_GNU_STACK")}, {0x6474e552, moxierun.Lit("PT_GNU_RELRO")}, {0x6474e553, moxierun.Lit("PT_GNU_PROPERTY")}, {0x65041580, moxierun.Lit("PT_PAX_FLAGS")}, {0x65a3dbe6, moxierun.Lit("PT_OPENBSD_RANDOMIZE")}, {0x65a3dbe7, moxierun.Lit("PT_OPENBSD_WXNEEDED")}, {0x65a41be6, moxierun.Lit("PT_OPENBSD_BOOTDATA")}, {0x6ffffffb, moxierun.Lit("PT_SUNWSTACK")}, {0x6fffffff, moxierun.Lit("PT_HIOS")}, {0x70000000, moxierun.Lit("PT_LOPROC")}, {0x7fffffff, moxierun.Lit("PT_HIPROC")}}
	_ = ptStrings

	return []byte(stringName(uint32(i), ptStrings, true))
}

type ProgFlag uint32

var PF_X ProgFlag = 0x1

var PF_W ProgFlag = 0x2

var PF_R ProgFlag = 0x4

var PF_MASKOS ProgFlag = 0x0ff00000

var PF_MASKPROC ProgFlag = 0xf0000000

func (i ProgFlag) String() (_r0 string) {
	pfStrings := []intName{{0x1, moxierun.Lit("PF_X")}, {0x2, moxierun.Lit("PF_W")}, {0x4, moxierun.Lit("PF_R")}}
	_ = pfStrings
	return string(flagName(uint32(i), pfStrings, false))
}

func (i ProgFlag) GoString() (_r0 []byte) {
	pfStrings := []intName{{0x1, moxierun.Lit("PF_X")}, {0x2, moxierun.Lit("PF_W")}, {0x4, moxierun.Lit("PF_R")}}
	_ = pfStrings
	return []byte(flagName(uint32(i), pfStrings, true))
}

type DynTag int32

var DT_NULL DynTag = 0

var DT_NEEDED DynTag = 1

var DT_PLTRELSZ DynTag = 2

var DT_PLTGOT DynTag = 3

var DT_HASH DynTag = 4

var DT_STRTAB DynTag = 5

var DT_SYMTAB DynTag = 6

var DT_RELA DynTag = 7

var DT_RELASZ DynTag = 8

var DT_RELAENT DynTag = 9

var DT_STRSZ DynTag = 10

var DT_SYMENT DynTag = 11

var DT_INIT DynTag = 12

var DT_FINI DynTag = 13

var DT_SONAME DynTag = 14

var DT_RPATH DynTag = 15

var DT_SYMBOLIC DynTag = 16

var DT_REL DynTag = 17

var DT_RELSZ DynTag = 18

var DT_RELENT DynTag = 19

var DT_PLTREL DynTag = 20

var DT_DEBUG DynTag = 21

var DT_TEXTREL DynTag = 22

var DT_JMPREL DynTag = 23

var DT_BIND_NOW DynTag = 24

var DT_INIT_ARRAY DynTag = 25

var DT_FINI_ARRAY DynTag = 26

var DT_INIT_ARRAYSZ DynTag = 27

var DT_FINI_ARRAYSZ DynTag = 28

var DT_RUNPATH DynTag = 29

var DT_FLAGS DynTag = 30

var DT_ENCODING DynTag = 32

var DT_PREINIT_ARRAY DynTag = 32

var DT_PREINIT_ARRAYSZ DynTag = 33

var DT_SYMTAB_SHNDX DynTag = 34

var DT_LOOS DynTag = 0x6000000d

var DT_HIOS DynTag = 0x6ffff000

var DT_VALRNGLO DynTag = 0x6ffffd00

var DT_GNU_PRELINKED DynTag = 0x6ffffdf5

var DT_GNU_CONFLICTSZ DynTag = 0x6ffffdf6

var DT_GNU_LIBLISTSZ DynTag = 0x6ffffdf7

var DT_CHECKSUM DynTag = 0x6ffffdf8

var DT_PLTPADSZ DynTag = 0x6ffffdf9

var DT_MOVEENT DynTag = 0x6ffffdfa

var DT_MOVESZ DynTag = 0x6ffffdfb

var DT_FEATURE DynTag = 0x6ffffdfc

var DT_POSFLAG_1 DynTag = 0x6ffffdfd

var DT_SYMINSZ DynTag = 0x6ffffdfe

var DT_SYMINENT DynTag = 0x6ffffdff

var DT_VALRNGHI DynTag = 0x6ffffdff

var DT_ADDRRNGLO DynTag = 0x6ffffe00

var DT_GNU_HASH DynTag = 0x6ffffef5

var DT_TLSDESC_PLT DynTag = 0x6ffffef6

var DT_TLSDESC_GOT DynTag = 0x6ffffef7

var DT_GNU_CONFLICT DynTag = 0x6ffffef8

var DT_GNU_LIBLIST DynTag = 0x6ffffef9

var DT_CONFIG DynTag = 0x6ffffefa

var DT_DEPAUDIT DynTag = 0x6ffffefb

var DT_AUDIT DynTag = 0x6ffffefc

var DT_PLTPAD DynTag = 0x6ffffefd

var DT_MOVETAB DynTag = 0x6ffffefe

var DT_SYMINFO DynTag = 0x6ffffeff

var DT_ADDRRNGHI DynTag = 0x6ffffeff

var DT_VERSYM DynTag = 0x6ffffff0

var DT_RELACOUNT DynTag = 0x6ffffff9

var DT_RELCOUNT DynTag = 0x6ffffffa

var DT_FLAGS_1 DynTag = 0x6ffffffb

var DT_VERDEF DynTag = 0x6ffffffc

var DT_VERDEFNUM DynTag = 0x6ffffffd

var DT_VERNEED DynTag = 0x6ffffffe

var DT_VERNEEDNUM DynTag = 0x6fffffff

var DT_LOPROC DynTag = 0x70000000

var DT_MIPS_RLD_VERSION DynTag = 0x70000001

var DT_MIPS_TIME_STAMP DynTag = 0x70000002

var DT_MIPS_ICHECKSUM DynTag = 0x70000003

var DT_MIPS_IVERSION DynTag = 0x70000004

var DT_MIPS_FLAGS DynTag = 0x70000005

var DT_MIPS_BASE_ADDRESS DynTag = 0x70000006

var DT_MIPS_MSYM DynTag = 0x70000007

var DT_MIPS_CONFLICT DynTag = 0x70000008

var DT_MIPS_LIBLIST DynTag = 0x70000009

var DT_MIPS_LOCAL_GOTNO DynTag = 0x7000000a

var DT_MIPS_CONFLICTNO DynTag = 0x7000000b

var DT_MIPS_LIBLISTNO DynTag = 0x70000010

var DT_MIPS_SYMTABNO DynTag = 0x70000011

var DT_MIPS_UNREFEXTNO DynTag = 0x70000012

var DT_MIPS_GOTSYM DynTag = 0x70000013

var DT_MIPS_HIPAGENO DynTag = 0x70000014

var DT_MIPS_RLD_MAP DynTag = 0x70000016

var DT_MIPS_DELTA_CLASS DynTag = 0x70000017

var DT_MIPS_DELTA_CLASS_NO DynTag = 0x70000018

var DT_MIPS_DELTA_INSTANCE DynTag = 0x70000019

var DT_MIPS_DELTA_INSTANCE_NO DynTag = 0x7000001a

var DT_MIPS_DELTA_RELOC DynTag = 0x7000001b

var DT_MIPS_DELTA_RELOC_NO DynTag = 0x7000001c

var DT_MIPS_DELTA_SYM DynTag = 0x7000001d

var DT_MIPS_DELTA_SYM_NO DynTag = 0x7000001e

var DT_MIPS_DELTA_CLASSSYM DynTag = 0x70000020

var DT_MIPS_DELTA_CLASSSYM_NO DynTag = 0x70000021

var DT_MIPS_CXX_FLAGS DynTag = 0x70000022

var DT_MIPS_PIXIE_INIT DynTag = 0x70000023

var DT_MIPS_SYMBOL_LIB DynTag = 0x70000024

var DT_MIPS_LOCALPAGE_GOTIDX DynTag = 0x70000025

var DT_MIPS_LOCAL_GOTIDX DynTag = 0x70000026

var DT_MIPS_HIDDEN_GOTIDX DynTag = 0x70000027

var DT_MIPS_PROTECTED_GOTIDX DynTag = 0x70000028

var DT_MIPS_OPTIONS DynTag = 0x70000029

var DT_MIPS_INTERFACE DynTag = 0x7000002a

var DT_MIPS_DYNSTR_ALIGN DynTag = 0x7000002b

var DT_MIPS_INTERFACE_SIZE DynTag = 0x7000002c

var DT_MIPS_RLD_TEXT_RESOLVE_ADDR DynTag = 0x7000002d

var DT_MIPS_PERF_SUFFIX DynTag = 0x7000002e

var DT_MIPS_COMPACT_SIZE DynTag = 0x7000002f

var DT_MIPS_GP_VALUE DynTag = 0x70000030

var DT_MIPS_AUX_DYNAMIC DynTag = 0x70000031

var DT_MIPS_PLTGOT DynTag = 0x70000032

var DT_MIPS_RWPLT DynTag = 0x70000034

var DT_MIPS_RLD_MAP_REL DynTag = 0x70000035

var DT_PPC_GOT DynTag = 0x70000000

var DT_PPC_OPT DynTag = 0x70000001

var DT_PPC64_GLINK DynTag = 0x70000000

var DT_PPC64_OPD DynTag = 0x70000001

var DT_PPC64_OPDSZ DynTag = 0x70000002

var DT_PPC64_OPT DynTag = 0x70000003

var DT_SPARC_REGISTER DynTag = 0x70000001

var DT_AUXILIARY DynTag = 0x7ffffffd

var DT_USED DynTag = 0x7ffffffe

var DT_FILTER DynTag = 0x7fffffff

var DT_HIPROC DynTag = 0x7fffffff

func (i DynTag) String() (_r0 string) {
	dtStrings := []intName{{0, moxierun.Lit("DT_NULL")}, {1, moxierun.Lit("DT_NEEDED")}, {2, moxierun.Lit("DT_PLTRELSZ")}, {3, moxierun.Lit("DT_PLTGOT")}, {4, moxierun.Lit("DT_HASH")}, {5, moxierun.Lit("DT_STRTAB")}, {6, moxierun.Lit("DT_SYMTAB")}, {7, moxierun.Lit("DT_RELA")}, {8, moxierun.Lit("DT_RELASZ")}, {9, moxierun.Lit("DT_RELAENT")}, {10, moxierun.Lit("DT_STRSZ")}, {11, moxierun.Lit("DT_SYMENT")}, {12, moxierun.Lit("DT_INIT")}, {13, moxierun.Lit("DT_FINI")}, {14, moxierun.Lit("DT_SONAME")}, {15, moxierun.Lit("DT_RPATH")}, {16, moxierun.Lit("DT_SYMBOLIC")}, {17, moxierun.Lit("DT_REL")}, {18, moxierun.Lit("DT_RELSZ")}, {19, moxierun.Lit("DT_RELENT")}, {20, moxierun.Lit("DT_PLTREL")}, {21, moxierun.Lit("DT_DEBUG")}, {22, moxierun.Lit("DT_TEXTREL")}, {23, moxierun.Lit("DT_JMPREL")}, {24, moxierun.Lit("DT_BIND_NOW")}, {25, moxierun.Lit("DT_INIT_ARRAY")}, {26, moxierun.Lit("DT_FINI_ARRAY")}, {27, moxierun.Lit("DT_INIT_ARRAYSZ")}, {28, moxierun.Lit("DT_FINI_ARRAYSZ")}, {29, moxierun.Lit("DT_RUNPATH")}, {30, moxierun.Lit("DT_FLAGS")}, {32, moxierun.Lit("DT_ENCODING")}, {32, moxierun.Lit("DT_PREINIT_ARRAY")}, {33, moxierun.Lit("DT_PREINIT_ARRAYSZ")}, {34, moxierun.Lit("DT_SYMTAB_SHNDX")}, {0x6000000d, moxierun.Lit("DT_LOOS")}, {0x6ffff000, moxierun.Lit("DT_HIOS")}, {0x6ffffd00, moxierun.Lit("DT_VALRNGLO")}, {0x6ffffdf5, moxierun.Lit("DT_GNU_PRELINKED")}, {0x6ffffdf6, moxierun.Lit("DT_GNU_CONFLICTSZ")}, {0x6ffffdf7, moxierun.Lit("DT_GNU_LIBLISTSZ")}, {0x6ffffdf8, moxierun.Lit("DT_CHECKSUM")}, {0x6ffffdf9, moxierun.Lit("DT_PLTPADSZ")}, {0x6ffffdfa, moxierun.Lit("DT_MOVEENT")}, {0x6ffffdfb, moxierun.Lit("DT_MOVESZ")}, {0x6ffffdfc, moxierun.Lit("DT_FEATURE")}, {0x6ffffdfd, moxierun.Lit("DT_POSFLAG_1")}, {0x6ffffdfe, moxierun.Lit("DT_SYMINSZ")}, {0x6ffffdff, moxierun.Lit("DT_SYMINENT")}, {0x6ffffdff, moxierun.Lit("DT_VALRNGHI")}, {0x6ffffe00, moxierun.Lit("DT_ADDRRNGLO")}, {0x6ffffef5, moxierun.Lit("DT_GNU_HASH")}, {0x6ffffef6, moxierun.Lit("DT_TLSDESC_PLT")}, {0x6ffffef7, moxierun.Lit("DT_TLSDESC_GOT")}, {0x6ffffef8, moxierun.Lit("DT_GNU_CONFLICT")}, {0x6ffffef9, moxierun.Lit("DT_GNU_LIBLIST")}, {0x6ffffefa, moxierun.Lit("DT_CONFIG")}, {0x6ffffefb, moxierun.Lit("DT_DEPAUDIT")}, {0x6ffffefc, moxierun.Lit("DT_AUDIT")}, {0x6ffffefd, moxierun.Lit("DT_PLTPAD")}, {0x6ffffefe, moxierun.Lit("DT_MOVETAB")}, {0x6ffffeff, moxierun.Lit("DT_SYMINFO")}, {0x6ffffeff, moxierun.Lit("DT_ADDRRNGHI")}, {0x6ffffff0, moxierun.Lit("DT_VERSYM")}, {0x6ffffff9, moxierun.Lit("DT_RELACOUNT")}, {0x6ffffffa, moxierun.Lit("DT_RELCOUNT")}, {0x6ffffffb, moxierun.Lit("DT_FLAGS_1")}, {0x6ffffffc, moxierun.Lit("DT_VERDEF")}, {0x6ffffffd, moxierun.Lit("DT_VERDEFNUM")}, {0x6ffffffe, moxierun.Lit("DT_VERNEED")}, {0x6fffffff, moxierun.Lit("DT_VERNEEDNUM")}, {0x70000000, moxierun.Lit("DT_LOPROC")}, {0x7ffffffd, moxierun.Lit("DT_AUXILIARY")}, {0x7ffffffe, moxierun.Lit("DT_USED")}, {0x7fffffff, moxierun.Lit("DT_FILTER")}}
	_ = dtStrings

	return string(stringName(uint32(i), dtStrings, false))
}

func (i DynTag) GoString() (_r0 []byte) {
	dtStrings := []intName{{0, moxierun.Lit("DT_NULL")}, {1, moxierun.Lit("DT_NEEDED")}, {2, moxierun.Lit("DT_PLTRELSZ")}, {3, moxierun.Lit("DT_PLTGOT")}, {4, moxierun.Lit("DT_HASH")}, {5, moxierun.Lit("DT_STRTAB")}, {6, moxierun.Lit("DT_SYMTAB")}, {7, moxierun.Lit("DT_RELA")}, {8, moxierun.Lit("DT_RELASZ")}, {9, moxierun.Lit("DT_RELAENT")}, {10, moxierun.Lit("DT_STRSZ")}, {11, moxierun.Lit("DT_SYMENT")}, {12, moxierun.Lit("DT_INIT")}, {13, moxierun.Lit("DT_FINI")}, {14, moxierun.Lit("DT_SONAME")}, {15, moxierun.Lit("DT_RPATH")}, {16, moxierun.Lit("DT_SYMBOLIC")}, {17, moxierun.Lit("DT_REL")}, {18, moxierun.Lit("DT_RELSZ")}, {19, moxierun.Lit("DT_RELENT")}, {20, moxierun.Lit("DT_PLTREL")}, {21, moxierun.Lit("DT_DEBUG")}, {22, moxierun.Lit("DT_TEXTREL")}, {23, moxierun.Lit("DT_JMPREL")}, {24, moxierun.Lit("DT_BIND_NOW")}, {25, moxierun.Lit("DT_INIT_ARRAY")}, {26, moxierun.Lit("DT_FINI_ARRAY")}, {27, moxierun.Lit("DT_INIT_ARRAYSZ")}, {28, moxierun.Lit("DT_FINI_ARRAYSZ")}, {29, moxierun.Lit("DT_RUNPATH")}, {30, moxierun.Lit("DT_FLAGS")}, {32, moxierun.Lit("DT_ENCODING")}, {32, moxierun.Lit("DT_PREINIT_ARRAY")}, {33, moxierun.Lit("DT_PREINIT_ARRAYSZ")}, {34, moxierun.Lit("DT_SYMTAB_SHNDX")}, {0x6000000d, moxierun.Lit("DT_LOOS")}, {0x6ffff000, moxierun.Lit("DT_HIOS")}, {0x6ffffd00, moxierun.Lit("DT_VALRNGLO")}, {0x6ffffdf5, moxierun.Lit("DT_GNU_PRELINKED")}, {0x6ffffdf6, moxierun.Lit("DT_GNU_CONFLICTSZ")}, {0x6ffffdf7, moxierun.Lit("DT_GNU_LIBLISTSZ")}, {0x6ffffdf8, moxierun.Lit("DT_CHECKSUM")}, {0x6ffffdf9, moxierun.Lit("DT_PLTPADSZ")}, {0x6ffffdfa, moxierun.Lit("DT_MOVEENT")}, {0x6ffffdfb, moxierun.Lit("DT_MOVESZ")}, {0x6ffffdfc, moxierun.Lit("DT_FEATURE")}, {0x6ffffdfd, moxierun.Lit("DT_POSFLAG_1")}, {0x6ffffdfe, moxierun.Lit("DT_SYMINSZ")}, {0x6ffffdff, moxierun.Lit("DT_SYMINENT")}, {0x6ffffdff, moxierun.Lit("DT_VALRNGHI")}, {0x6ffffe00, moxierun.Lit("DT_ADDRRNGLO")}, {0x6ffffef5, moxierun.Lit("DT_GNU_HASH")}, {0x6ffffef6, moxierun.Lit("DT_TLSDESC_PLT")}, {0x6ffffef7, moxierun.Lit("DT_TLSDESC_GOT")}, {0x6ffffef8, moxierun.Lit("DT_GNU_CONFLICT")}, {0x6ffffef9, moxierun.Lit("DT_GNU_LIBLIST")}, {0x6ffffefa, moxierun.Lit("DT_CONFIG")}, {0x6ffffefb, moxierun.Lit("DT_DEPAUDIT")}, {0x6ffffefc, moxierun.Lit("DT_AUDIT")}, {0x6ffffefd, moxierun.Lit("DT_PLTPAD")}, {0x6ffffefe, moxierun.Lit("DT_MOVETAB")}, {0x6ffffeff, moxierun.Lit("DT_SYMINFO")}, {0x6ffffeff, moxierun.Lit("DT_ADDRRNGHI")}, {0x6ffffff0, moxierun.Lit("DT_VERSYM")}, {0x6ffffff9, moxierun.Lit("DT_RELACOUNT")}, {0x6ffffffa, moxierun.Lit("DT_RELCOUNT")}, {0x6ffffffb, moxierun.Lit("DT_FLAGS_1")}, {0x6ffffffc, moxierun.Lit("DT_VERDEF")}, {0x6ffffffd, moxierun.Lit("DT_VERDEFNUM")}, {0x6ffffffe, moxierun.Lit("DT_VERNEED")}, {0x6fffffff, moxierun.Lit("DT_VERNEEDNUM")}, {0x70000000, moxierun.Lit("DT_LOPROC")}, {0x7ffffffd, moxierun.Lit("DT_AUXILIARY")}, {0x7ffffffe, moxierun.Lit("DT_USED")}, {0x7fffffff, moxierun.Lit("DT_FILTER")}}
	_ = dtStrings

	return []byte(stringName(uint32(i), dtStrings, true))
}

type DynFlag int32

var DF_ORIGIN DynFlag = 0x0001

var DF_SYMBOLIC DynFlag = 0x0002

var DF_TEXTREL DynFlag = 0x0004

var DF_BIND_NOW DynFlag = 0x0008

var DF_STATIC_TLS DynFlag = 0x0010

func (i DynFlag) String() (_r0 string) {
	dflagStrings := []intName{{0x0001, moxierun.Lit("DF_ORIGIN")}, {0x0002, moxierun.Lit("DF_SYMBOLIC")}, {0x0004, moxierun.Lit("DF_TEXTREL")}, {0x0008, moxierun.Lit("DF_BIND_NOW")}, {0x0010, moxierun.Lit("DF_STATIC_TLS")}}
	_ = dflagStrings
	return string(flagName(uint32(i), dflagStrings, false))
}

func (i DynFlag) GoString() (_r0 []byte) {
	dflagStrings := []intName{{0x0001, moxierun.Lit("DF_ORIGIN")}, {0x0002, moxierun.Lit("DF_SYMBOLIC")}, {0x0004, moxierun.Lit("DF_TEXTREL")}, {0x0008, moxierun.Lit("DF_BIND_NOW")}, {0x0010, moxierun.Lit("DF_STATIC_TLS")}}
	_ = dflagStrings
	return []byte(flagName(uint32(i), dflagStrings, true))
}

type DynFlag1 uint32

var DF_1_NOW DynFlag1 = 0x00000001

var DF_1_GLOBAL DynFlag1 = 0x00000002

var DF_1_GROUP DynFlag1 = 0x00000004

var DF_1_NODELETE DynFlag1 = 0x00000008

var DF_1_LOADFLTR DynFlag1 = 0x00000010

var DF_1_INITFIRST DynFlag1 = 0x00000020

var DF_1_NOOPEN DynFlag1 = 0x00000040

var DF_1_ORIGIN DynFlag1 = 0x00000080

var DF_1_DIRECT DynFlag1 = 0x00000100

var DF_1_TRANS DynFlag1 = 0x00000200

var DF_1_INTERPOSE DynFlag1 = 0x00000400

var DF_1_NODEFLIB DynFlag1 = 0x00000800

var DF_1_NODUMP DynFlag1 = 0x00001000

var DF_1_CONFALT DynFlag1 = 0x00002000

var DF_1_ENDFILTEE DynFlag1 = 0x00004000

var DF_1_DISPRELDNE DynFlag1 = 0x00008000

var DF_1_DISPRELPND DynFlag1 = 0x00010000

var DF_1_NODIRECT DynFlag1 = 0x00020000

var DF_1_IGNMULDEF DynFlag1 = 0x00040000

var DF_1_NOKSYMS DynFlag1 = 0x00080000

var DF_1_NOHDR DynFlag1 = 0x00100000

var DF_1_EDITED DynFlag1 = 0x00200000

var DF_1_NORELOC DynFlag1 = 0x00400000

var DF_1_SYMINTPOSE DynFlag1 = 0x00800000

var DF_1_GLOBAUDIT DynFlag1 = 0x01000000

var DF_1_SINGLETON DynFlag1 = 0x02000000

var DF_1_STUB DynFlag1 = 0x04000000

var DF_1_PIE DynFlag1 = 0x08000000

var DF_1_KMOD DynFlag1 = 0x10000000

var DF_1_WEAKFILTER DynFlag1 = 0x20000000

var DF_1_NOCOMMON DynFlag1 = 0x40000000

func (i DynFlag1) String() (_r0 string) {
	dflag1Strings := []intName{{0x00000001, moxierun.Lit("DF_1_NOW")}, {0x00000002, moxierun.Lit("DF_1_GLOBAL")}, {0x00000004, moxierun.Lit("DF_1_GROUP")}, {0x00000008, moxierun.Lit("DF_1_NODELETE")}, {0x00000010, moxierun.Lit("DF_1_LOADFLTR")}, {0x00000020, moxierun.Lit("DF_1_INITFIRST")}, {0x00000040, moxierun.Lit("DF_1_NOOPEN")}, {0x00000080, moxierun.Lit("DF_1_ORIGIN")}, {0x00000100, moxierun.Lit("DF_1_DIRECT")}, {0x00000200, moxierun.Lit("DF_1_TRANS")}, {0x00000400, moxierun.Lit("DF_1_INTERPOSE")}, {0x00000800, moxierun.Lit("DF_1_NODEFLIB")}, {0x00001000, moxierun.Lit("DF_1_NODUMP")}, {0x00002000, moxierun.Lit("DF_1_CONFALT")}, {0x00004000, moxierun.Lit("DF_1_ENDFILTEE")}, {0x00008000, moxierun.Lit("DF_1_DISPRELDNE")}, {0x00010000, moxierun.Lit("DF_1_DISPRELPND")}, {0x00020000, moxierun.Lit("DF_1_NODIRECT")}, {0x00040000, moxierun.Lit("DF_1_IGNMULDEF")}, {0x00080000, moxierun.Lit("DF_1_NOKSYMS")}, {0x00100000, moxierun.Lit("DF_1_NOHDR")}, {0x00200000, moxierun.Lit("DF_1_EDITED")}, {0x00400000, moxierun.Lit("DF_1_NORELOC")}, {0x00800000, moxierun.Lit("DF_1_SYMINTPOSE")}, {0x01000000, moxierun.Lit("DF_1_GLOBAUDIT")}, {0x02000000, moxierun.Lit("DF_1_SINGLETON")}, {0x04000000, moxierun.Lit("DF_1_STUB")}, {0x08000000, moxierun.Lit("DF_1_PIE")}, {0x10000000, moxierun.Lit("DF_1_KMOD")}, {0x20000000, moxierun.Lit("DF_1_WEAKFILTER")}, {0x40000000, moxierun.Lit("DF_1_NOCOMMON")}}
	_ = dflag1Strings
	return string(flagName(uint32(i), dflag1Strings, false))
}

func (i DynFlag1) GoString() (_r0 []byte) {
	dflag1Strings := []intName{{0x00000001, moxierun.Lit("DF_1_NOW")}, {0x00000002, moxierun.Lit("DF_1_GLOBAL")}, {0x00000004, moxierun.Lit("DF_1_GROUP")}, {0x00000008, moxierun.Lit("DF_1_NODELETE")}, {0x00000010, moxierun.Lit("DF_1_LOADFLTR")}, {0x00000020, moxierun.Lit("DF_1_INITFIRST")}, {0x00000040, moxierun.Lit("DF_1_NOOPEN")}, {0x00000080, moxierun.Lit("DF_1_ORIGIN")}, {0x00000100, moxierun.Lit("DF_1_DIRECT")}, {0x00000200, moxierun.Lit("DF_1_TRANS")}, {0x00000400, moxierun.Lit("DF_1_INTERPOSE")}, {0x00000800, moxierun.Lit("DF_1_NODEFLIB")}, {0x00001000, moxierun.Lit("DF_1_NODUMP")}, {0x00002000, moxierun.Lit("DF_1_CONFALT")}, {0x00004000, moxierun.Lit("DF_1_ENDFILTEE")}, {0x00008000, moxierun.Lit("DF_1_DISPRELDNE")}, {0x00010000, moxierun.Lit("DF_1_DISPRELPND")}, {0x00020000, moxierun.Lit("DF_1_NODIRECT")}, {0x00040000, moxierun.Lit("DF_1_IGNMULDEF")}, {0x00080000, moxierun.Lit("DF_1_NOKSYMS")}, {0x00100000, moxierun.Lit("DF_1_NOHDR")}, {0x00200000, moxierun.Lit("DF_1_EDITED")}, {0x00400000, moxierun.Lit("DF_1_NORELOC")}, {0x00800000, moxierun.Lit("DF_1_SYMINTPOSE")}, {0x01000000, moxierun.Lit("DF_1_GLOBAUDIT")}, {0x02000000, moxierun.Lit("DF_1_SINGLETON")}, {0x04000000, moxierun.Lit("DF_1_STUB")}, {0x08000000, moxierun.Lit("DF_1_PIE")}, {0x10000000, moxierun.Lit("DF_1_KMOD")}, {0x20000000, moxierun.Lit("DF_1_WEAKFILTER")}, {0x40000000, moxierun.Lit("DF_1_NOCOMMON")}}
	_ = dflag1Strings
	return []byte(flagName(uint32(i), dflag1Strings, true))
}

type NType int32

var NT_PRSTATUS NType = 1

var NT_FPREGSET NType = 2

var NT_PRPSINFO NType = 3

func (i NType) String() (_r0 string) {
	ntypeStrings := []intName{{1, moxierun.Lit("NT_PRSTATUS")}, {2, moxierun.Lit("NT_FPREGSET")}, {3, moxierun.Lit("NT_PRPSINFO")}}
	_ = ntypeStrings
	return string(stringName(uint32(i), ntypeStrings, false))
}

func (i NType) GoString() (_r0 []byte) {
	ntypeStrings := []intName{{1, moxierun.Lit("NT_PRSTATUS")}, {2, moxierun.Lit("NT_FPREGSET")}, {3, moxierun.Lit("NT_PRPSINFO")}}
	_ = ntypeStrings
	return []byte(stringName(uint32(i), ntypeStrings, true))
}

type SymBind int32

var STB_LOCAL SymBind = 0

var STB_GLOBAL SymBind = 1

var STB_WEAK SymBind = 2

var STB_LOOS SymBind = 10

var STB_HIOS SymBind = 12

var STB_LOPROC SymBind = 13

var STB_HIPROC SymBind = 15

func (i SymBind) String() (_r0 string) {
	stbStrings := []intName{{0, moxierun.Lit("STB_LOCAL")}, {1, moxierun.Lit("STB_GLOBAL")}, {2, moxierun.Lit("STB_WEAK")}, {10, moxierun.Lit("STB_LOOS")}, {12, moxierun.Lit("STB_HIOS")}, {13, moxierun.Lit("STB_LOPROC")}, {15, moxierun.Lit("STB_HIPROC")}}
	_ = stbStrings
	return string(stringName(uint32(i), stbStrings, false))
}

func (i SymBind) GoString() (_r0 []byte) {
	stbStrings := []intName{{0, moxierun.Lit("STB_LOCAL")}, {1, moxierun.Lit("STB_GLOBAL")}, {2, moxierun.Lit("STB_WEAK")}, {10, moxierun.Lit("STB_LOOS")}, {12, moxierun.Lit("STB_HIOS")}, {13, moxierun.Lit("STB_LOPROC")}, {15, moxierun.Lit("STB_HIPROC")}}
	_ = stbStrings
	return []byte(stringName(uint32(i), stbStrings, true))
}

type SymType int32

var STT_NOTYPE SymType = 0

var STT_OBJECT SymType = 1

var STT_FUNC SymType = 2

var STT_SECTION SymType = 3

var STT_FILE SymType = 4

var STT_COMMON SymType = 5

var STT_TLS SymType = 6

var STT_LOOS SymType = 10

var STT_HIOS SymType = 12

var STT_LOPROC SymType = 13

var STT_HIPROC SymType = 15

var STT_RELC SymType = 8

var STT_SRELC SymType = 9

var STT_GNU_IFUNC SymType = 10

func (i SymType) String() (_r0 string) {
	sttStrings := []intName{{0, moxierun.Lit("STT_NOTYPE")}, {1, moxierun.Lit("STT_OBJECT")}, {2, moxierun.Lit("STT_FUNC")}, {3, moxierun.Lit("STT_SECTION")}, {4, moxierun.Lit("STT_FILE")}, {5, moxierun.Lit("STT_COMMON")}, {6, moxierun.Lit("STT_TLS")}, {8, moxierun.Lit("STT_RELC")}, {9, moxierun.Lit("STT_SRELC")}, {10, moxierun.Lit("STT_LOOS")}, {12, moxierun.Lit("STT_HIOS")}, {13, moxierun.Lit("STT_LOPROC")}, {15, moxierun.Lit("STT_HIPROC")}}
	_ = sttStrings
	return string(stringName(uint32(i), sttStrings, false))
}

func (i SymType) GoString() (_r0 []byte) {
	sttStrings := []intName{{0, moxierun.Lit("STT_NOTYPE")}, {1, moxierun.Lit("STT_OBJECT")}, {2, moxierun.Lit("STT_FUNC")}, {3, moxierun.Lit("STT_SECTION")}, {4, moxierun.Lit("STT_FILE")}, {5, moxierun.Lit("STT_COMMON")}, {6, moxierun.Lit("STT_TLS")}, {8, moxierun.Lit("STT_RELC")}, {9, moxierun.Lit("STT_SRELC")}, {10, moxierun.Lit("STT_LOOS")}, {12, moxierun.Lit("STT_HIOS")}, {13, moxierun.Lit("STT_LOPROC")}, {15, moxierun.Lit("STT_HIPROC")}}
	_ = sttStrings
	return []byte(stringName(uint32(i), sttStrings, true))
}

type SymVis int32

var STV_DEFAULT SymVis = 0x0

var STV_INTERNAL SymVis = 0x1

var STV_HIDDEN SymVis = 0x2

var STV_PROTECTED SymVis = 0x3

func (i SymVis) String() (_r0 string) {
	stvStrings := []intName{{0x0, moxierun.Lit("STV_DEFAULT")}, {0x1, moxierun.Lit("STV_INTERNAL")}, {0x2, moxierun.Lit("STV_HIDDEN")}, {0x3, moxierun.Lit("STV_PROTECTED")}}
	_ = stvStrings
	return string(stringName(uint32(i), stvStrings, false))
}

func (i SymVis) GoString() (_r0 []byte) {
	stvStrings := []intName{{0x0, moxierun.Lit("STV_DEFAULT")}, {0x1, moxierun.Lit("STV_INTERNAL")}, {0x2, moxierun.Lit("STV_HIDDEN")}, {0x3, moxierun.Lit("STV_PROTECTED")}}
	_ = stvStrings
	return []byte(stringName(uint32(i), stvStrings, true))
}

type R_X86_64 int32

var R_X86_64_NONE R_X86_64 = 0

var R_X86_64_64 R_X86_64 = 1

var R_X86_64_PC32 R_X86_64 = 2

var R_X86_64_GOT32 R_X86_64 = 3

var R_X86_64_PLT32 R_X86_64 = 4

var R_X86_64_COPY R_X86_64 = 5

var R_X86_64_GLOB_DAT R_X86_64 = 6

var R_X86_64_JMP_SLOT R_X86_64 = 7

var R_X86_64_RELATIVE R_X86_64 = 8

var R_X86_64_GOTPCREL R_X86_64 = 9

var R_X86_64_32 R_X86_64 = 10

var R_X86_64_32S R_X86_64 = 11

var R_X86_64_16 R_X86_64 = 12

var R_X86_64_PC16 R_X86_64 = 13

var R_X86_64_8 R_X86_64 = 14

var R_X86_64_PC8 R_X86_64 = 15

var R_X86_64_DTPMOD64 R_X86_64 = 16

var R_X86_64_DTPOFF64 R_X86_64 = 17

var R_X86_64_TPOFF64 R_X86_64 = 18

var R_X86_64_TLSGD R_X86_64 = 19

var R_X86_64_TLSLD R_X86_64 = 20

var R_X86_64_DTPOFF32 R_X86_64 = 21

var R_X86_64_GOTTPOFF R_X86_64 = 22

var R_X86_64_TPOFF32 R_X86_64 = 23

var R_X86_64_PC64 R_X86_64 = 24

var R_X86_64_GOTOFF64 R_X86_64 = 25

var R_X86_64_GOTPC32 R_X86_64 = 26

var R_X86_64_GOT64 R_X86_64 = 27

var R_X86_64_GOTPCREL64 R_X86_64 = 28

var R_X86_64_GOTPC64 R_X86_64 = 29

var R_X86_64_GOTPLT64 R_X86_64 = 30

var R_X86_64_PLTOFF64 R_X86_64 = 31

var R_X86_64_SIZE32 R_X86_64 = 32

var R_X86_64_SIZE64 R_X86_64 = 33

var R_X86_64_GOTPC32_TLSDESC R_X86_64 = 34

var R_X86_64_TLSDESC_CALL R_X86_64 = 35

var R_X86_64_TLSDESC R_X86_64 = 36

var R_X86_64_IRELATIVE R_X86_64 = 37

var R_X86_64_RELATIVE64 R_X86_64 = 38

var R_X86_64_PC32_BND R_X86_64 = 39

var R_X86_64_PLT32_BND R_X86_64 = 40

var R_X86_64_GOTPCRELX R_X86_64 = 41

var R_X86_64_REX_GOTPCRELX R_X86_64 = 42

func (i R_X86_64) String() (_r0 string) {
	rx86_64Strings := []intName{{0, moxierun.Lit("R_X86_64_NONE")}, {1, moxierun.Lit("R_X86_64_64")}, {2, moxierun.Lit("R_X86_64_PC32")}, {3, moxierun.Lit("R_X86_64_GOT32")}, {4, moxierun.Lit("R_X86_64_PLT32")}, {5, moxierun.Lit("R_X86_64_COPY")}, {6, moxierun.Lit("R_X86_64_GLOB_DAT")}, {7, moxierun.Lit("R_X86_64_JMP_SLOT")}, {8, moxierun.Lit("R_X86_64_RELATIVE")}, {9, moxierun.Lit("R_X86_64_GOTPCREL")}, {10, moxierun.Lit("R_X86_64_32")}, {11, moxierun.Lit("R_X86_64_32S")}, {12, moxierun.Lit("R_X86_64_16")}, {13, moxierun.Lit("R_X86_64_PC16")}, {14, moxierun.Lit("R_X86_64_8")}, {15, moxierun.Lit("R_X86_64_PC8")}, {16, moxierun.Lit("R_X86_64_DTPMOD64")}, {17, moxierun.Lit("R_X86_64_DTPOFF64")}, {18, moxierun.Lit("R_X86_64_TPOFF64")}, {19, moxierun.Lit("R_X86_64_TLSGD")}, {20, moxierun.Lit("R_X86_64_TLSLD")}, {21, moxierun.Lit("R_X86_64_DTPOFF32")}, {22, moxierun.Lit("R_X86_64_GOTTPOFF")}, {23, moxierun.Lit("R_X86_64_TPOFF32")}, {24, moxierun.Lit("R_X86_64_PC64")}, {25, moxierun.Lit("R_X86_64_GOTOFF64")}, {26, moxierun.Lit("R_X86_64_GOTPC32")}, {27, moxierun.Lit("R_X86_64_GOT64")}, {28, moxierun.Lit("R_X86_64_GOTPCREL64")}, {29, moxierun.Lit("R_X86_64_GOTPC64")}, {30, moxierun.Lit("R_X86_64_GOTPLT64")}, {31, moxierun.Lit("R_X86_64_PLTOFF64")}, {32, moxierun.Lit("R_X86_64_SIZE32")}, {33, moxierun.Lit("R_X86_64_SIZE64")}, {34, moxierun.Lit("R_X86_64_GOTPC32_TLSDESC")}, {35, moxierun.Lit("R_X86_64_TLSDESC_CALL")}, {36, moxierun.Lit("R_X86_64_TLSDESC")}, {37, moxierun.Lit("R_X86_64_IRELATIVE")}, {38, moxierun.Lit("R_X86_64_RELATIVE64")}, {39, moxierun.Lit("R_X86_64_PC32_BND")}, {40, moxierun.Lit("R_X86_64_PLT32_BND")}, {41, moxierun.Lit("R_X86_64_GOTPCRELX")}, {42, moxierun.Lit("R_X86_64_REX_GOTPCRELX")}}
	_ = rx86_64Strings
	return string(stringName(uint32(i), rx86_64Strings, false))
}

func (i R_X86_64) GoString() (_r0 []byte) {
	rx86_64Strings := []intName{{0, moxierun.Lit("R_X86_64_NONE")}, {1, moxierun.Lit("R_X86_64_64")}, {2, moxierun.Lit("R_X86_64_PC32")}, {3, moxierun.Lit("R_X86_64_GOT32")}, {4, moxierun.Lit("R_X86_64_PLT32")}, {5, moxierun.Lit("R_X86_64_COPY")}, {6, moxierun.Lit("R_X86_64_GLOB_DAT")}, {7, moxierun.Lit("R_X86_64_JMP_SLOT")}, {8, moxierun.Lit("R_X86_64_RELATIVE")}, {9, moxierun.Lit("R_X86_64_GOTPCREL")}, {10, moxierun.Lit("R_X86_64_32")}, {11, moxierun.Lit("R_X86_64_32S")}, {12, moxierun.Lit("R_X86_64_16")}, {13, moxierun.Lit("R_X86_64_PC16")}, {14, moxierun.Lit("R_X86_64_8")}, {15, moxierun.Lit("R_X86_64_PC8")}, {16, moxierun.Lit("R_X86_64_DTPMOD64")}, {17, moxierun.Lit("R_X86_64_DTPOFF64")}, {18, moxierun.Lit("R_X86_64_TPOFF64")}, {19, moxierun.Lit("R_X86_64_TLSGD")}, {20, moxierun.Lit("R_X86_64_TLSLD")}, {21, moxierun.Lit("R_X86_64_DTPOFF32")}, {22, moxierun.Lit("R_X86_64_GOTTPOFF")}, {23, moxierun.Lit("R_X86_64_TPOFF32")}, {24, moxierun.Lit("R_X86_64_PC64")}, {25, moxierun.Lit("R_X86_64_GOTOFF64")}, {26, moxierun.Lit("R_X86_64_GOTPC32")}, {27, moxierun.Lit("R_X86_64_GOT64")}, {28, moxierun.Lit("R_X86_64_GOTPCREL64")}, {29, moxierun.Lit("R_X86_64_GOTPC64")}, {30, moxierun.Lit("R_X86_64_GOTPLT64")}, {31, moxierun.Lit("R_X86_64_PLTOFF64")}, {32, moxierun.Lit("R_X86_64_SIZE32")}, {33, moxierun.Lit("R_X86_64_SIZE64")}, {34, moxierun.Lit("R_X86_64_GOTPC32_TLSDESC")}, {35, moxierun.Lit("R_X86_64_TLSDESC_CALL")}, {36, moxierun.Lit("R_X86_64_TLSDESC")}, {37, moxierun.Lit("R_X86_64_IRELATIVE")}, {38, moxierun.Lit("R_X86_64_RELATIVE64")}, {39, moxierun.Lit("R_X86_64_PC32_BND")}, {40, moxierun.Lit("R_X86_64_PLT32_BND")}, {41, moxierun.Lit("R_X86_64_GOTPCRELX")}, {42, moxierun.Lit("R_X86_64_REX_GOTPCRELX")}}
	_ = rx86_64Strings
	return []byte(stringName(uint32(i), rx86_64Strings, true))
}

type R_AARCH64 int32

var R_AARCH64_NONE R_AARCH64 = 0

var R_AARCH64_P32_ABS32 R_AARCH64 = 1

var R_AARCH64_P32_ABS16 R_AARCH64 = 2

var R_AARCH64_P32_PREL32 R_AARCH64 = 3

var R_AARCH64_P32_PREL16 R_AARCH64 = 4

var R_AARCH64_P32_MOVW_UABS_G0 R_AARCH64 = 5

var R_AARCH64_P32_MOVW_UABS_G0_NC R_AARCH64 = 6

var R_AARCH64_P32_MOVW_UABS_G1 R_AARCH64 = 7

var R_AARCH64_P32_MOVW_SABS_G0 R_AARCH64 = 8

var R_AARCH64_P32_LD_PREL_LO19 R_AARCH64 = 9

var R_AARCH64_P32_ADR_PREL_LO21 R_AARCH64 = 10

var R_AARCH64_P32_ADR_PREL_PG_HI21 R_AARCH64 = 11

var R_AARCH64_P32_ADD_ABS_LO12_NC R_AARCH64 = 12

var R_AARCH64_P32_LDST8_ABS_LO12_NC R_AARCH64 = 13

var R_AARCH64_P32_LDST16_ABS_LO12_NC R_AARCH64 = 14

var R_AARCH64_P32_LDST32_ABS_LO12_NC R_AARCH64 = 15

var R_AARCH64_P32_LDST64_ABS_LO12_NC R_AARCH64 = 16

var R_AARCH64_P32_LDST128_ABS_LO12_NC R_AARCH64 = 17

var R_AARCH64_P32_TSTBR14 R_AARCH64 = 18

var R_AARCH64_P32_CONDBR19 R_AARCH64 = 19

var R_AARCH64_P32_JUMP26 R_AARCH64 = 20

var R_AARCH64_P32_CALL26 R_AARCH64 = 21

var R_AARCH64_P32_GOT_LD_PREL19 R_AARCH64 = 25

var R_AARCH64_P32_ADR_GOT_PAGE R_AARCH64 = 26

var R_AARCH64_P32_LD32_GOT_LO12_NC R_AARCH64 = 27

var R_AARCH64_P32_TLSGD_ADR_PAGE21 R_AARCH64 = 81

var R_AARCH64_P32_TLSGD_ADD_LO12_NC R_AARCH64 = 82

var R_AARCH64_P32_TLSIE_ADR_GOTTPREL_PAGE21 R_AARCH64 = 103

var R_AARCH64_P32_TLSIE_LD32_GOTTPREL_LO12_NC R_AARCH64 = 104

var R_AARCH64_P32_TLSIE_LD_GOTTPREL_PREL19 R_AARCH64 = 105

var R_AARCH64_P32_TLSLE_MOVW_TPREL_G1 R_AARCH64 = 106

var R_AARCH64_P32_TLSLE_MOVW_TPREL_G0 R_AARCH64 = 107

var R_AARCH64_P32_TLSLE_MOVW_TPREL_G0_NC R_AARCH64 = 108

var R_AARCH64_P32_TLSLE_ADD_TPREL_HI12 R_AARCH64 = 109

var R_AARCH64_P32_TLSLE_ADD_TPREL_LO12 R_AARCH64 = 110

var R_AARCH64_P32_TLSLE_ADD_TPREL_LO12_NC R_AARCH64 = 111

var R_AARCH64_P32_TLSDESC_LD_PREL19 R_AARCH64 = 122

var R_AARCH64_P32_TLSDESC_ADR_PREL21 R_AARCH64 = 123

var R_AARCH64_P32_TLSDESC_ADR_PAGE21 R_AARCH64 = 124

var R_AARCH64_P32_TLSDESC_LD32_LO12_NC R_AARCH64 = 125

var R_AARCH64_P32_TLSDESC_ADD_LO12_NC R_AARCH64 = 126

var R_AARCH64_P32_TLSDESC_CALL R_AARCH64 = 127

var R_AARCH64_P32_COPY R_AARCH64 = 180

var R_AARCH64_P32_GLOB_DAT R_AARCH64 = 181

var R_AARCH64_P32_JUMP_SLOT R_AARCH64 = 182

var R_AARCH64_P32_RELATIVE R_AARCH64 = 183

var R_AARCH64_P32_TLS_DTPMOD R_AARCH64 = 184

var R_AARCH64_P32_TLS_DTPREL R_AARCH64 = 185

var R_AARCH64_P32_TLS_TPREL R_AARCH64 = 186

var R_AARCH64_P32_TLSDESC R_AARCH64 = 187

var R_AARCH64_P32_IRELATIVE R_AARCH64 = 188

var R_AARCH64_NULL R_AARCH64 = 256

var R_AARCH64_ABS64 R_AARCH64 = 257

var R_AARCH64_ABS32 R_AARCH64 = 258

var R_AARCH64_ABS16 R_AARCH64 = 259

var R_AARCH64_PREL64 R_AARCH64 = 260

var R_AARCH64_PREL32 R_AARCH64 = 261

var R_AARCH64_PREL16 R_AARCH64 = 262

var R_AARCH64_MOVW_UABS_G0 R_AARCH64 = 263

var R_AARCH64_MOVW_UABS_G0_NC R_AARCH64 = 264

var R_AARCH64_MOVW_UABS_G1 R_AARCH64 = 265

var R_AARCH64_MOVW_UABS_G1_NC R_AARCH64 = 266

var R_AARCH64_MOVW_UABS_G2 R_AARCH64 = 267

var R_AARCH64_MOVW_UABS_G2_NC R_AARCH64 = 268

var R_AARCH64_MOVW_UABS_G3 R_AARCH64 = 269

var R_AARCH64_MOVW_SABS_G0 R_AARCH64 = 270

var R_AARCH64_MOVW_SABS_G1 R_AARCH64 = 271

var R_AARCH64_MOVW_SABS_G2 R_AARCH64 = 272

var R_AARCH64_LD_PREL_LO19 R_AARCH64 = 273

var R_AARCH64_ADR_PREL_LO21 R_AARCH64 = 274

var R_AARCH64_ADR_PREL_PG_HI21 R_AARCH64 = 275

var R_AARCH64_ADR_PREL_PG_HI21_NC R_AARCH64 = 276

var R_AARCH64_ADD_ABS_LO12_NC R_AARCH64 = 277

var R_AARCH64_LDST8_ABS_LO12_NC R_AARCH64 = 278

var R_AARCH64_TSTBR14 R_AARCH64 = 279

var R_AARCH64_CONDBR19 R_AARCH64 = 280

var R_AARCH64_JUMP26 R_AARCH64 = 282

var R_AARCH64_CALL26 R_AARCH64 = 283

var R_AARCH64_LDST16_ABS_LO12_NC R_AARCH64 = 284

var R_AARCH64_LDST32_ABS_LO12_NC R_AARCH64 = 285

var R_AARCH64_LDST64_ABS_LO12_NC R_AARCH64 = 286

var R_AARCH64_LDST128_ABS_LO12_NC R_AARCH64 = 299

var R_AARCH64_GOT_LD_PREL19 R_AARCH64 = 309

var R_AARCH64_LD64_GOTOFF_LO15 R_AARCH64 = 310

var R_AARCH64_ADR_GOT_PAGE R_AARCH64 = 311

var R_AARCH64_LD64_GOT_LO12_NC R_AARCH64 = 312

var R_AARCH64_LD64_GOTPAGE_LO15 R_AARCH64 = 313

var R_AARCH64_TLSGD_ADR_PREL21 R_AARCH64 = 512

var R_AARCH64_TLSGD_ADR_PAGE21 R_AARCH64 = 513

var R_AARCH64_TLSGD_ADD_LO12_NC R_AARCH64 = 514

var R_AARCH64_TLSGD_MOVW_G1 R_AARCH64 = 515

var R_AARCH64_TLSGD_MOVW_G0_NC R_AARCH64 = 516

var R_AARCH64_TLSLD_ADR_PREL21 R_AARCH64 = 517

var R_AARCH64_TLSLD_ADR_PAGE21 R_AARCH64 = 518

var R_AARCH64_TLSIE_MOVW_GOTTPREL_G1 R_AARCH64 = 539

var R_AARCH64_TLSIE_MOVW_GOTTPREL_G0_NC R_AARCH64 = 540

var R_AARCH64_TLSIE_ADR_GOTTPREL_PAGE21 R_AARCH64 = 541

var R_AARCH64_TLSIE_LD64_GOTTPREL_LO12_NC R_AARCH64 = 542

var R_AARCH64_TLSIE_LD_GOTTPREL_PREL19 R_AARCH64 = 543

var R_AARCH64_TLSLE_MOVW_TPREL_G2 R_AARCH64 = 544

var R_AARCH64_TLSLE_MOVW_TPREL_G1 R_AARCH64 = 545

var R_AARCH64_TLSLE_MOVW_TPREL_G1_NC R_AARCH64 = 546

var R_AARCH64_TLSLE_MOVW_TPREL_G0 R_AARCH64 = 547

var R_AARCH64_TLSLE_MOVW_TPREL_G0_NC R_AARCH64 = 548

var R_AARCH64_TLSLE_ADD_TPREL_HI12 R_AARCH64 = 549

var R_AARCH64_TLSLE_ADD_TPREL_LO12 R_AARCH64 = 550

var R_AARCH64_TLSLE_ADD_TPREL_LO12_NC R_AARCH64 = 551

var R_AARCH64_TLSDESC_LD_PREL19 R_AARCH64 = 560

var R_AARCH64_TLSDESC_ADR_PREL21 R_AARCH64 = 561

var R_AARCH64_TLSDESC_ADR_PAGE21 R_AARCH64 = 562

var R_AARCH64_TLSDESC_LD64_LO12_NC R_AARCH64 = 563

var R_AARCH64_TLSDESC_ADD_LO12_NC R_AARCH64 = 564

var R_AARCH64_TLSDESC_OFF_G1 R_AARCH64 = 565

var R_AARCH64_TLSDESC_OFF_G0_NC R_AARCH64 = 566

var R_AARCH64_TLSDESC_LDR R_AARCH64 = 567

var R_AARCH64_TLSDESC_ADD R_AARCH64 = 568

var R_AARCH64_TLSDESC_CALL R_AARCH64 = 569

var R_AARCH64_TLSLE_LDST128_TPREL_LO12 R_AARCH64 = 570

var R_AARCH64_TLSLE_LDST128_TPREL_LO12_NC R_AARCH64 = 571

var R_AARCH64_TLSLD_LDST128_DTPREL_LO12 R_AARCH64 = 572

var R_AARCH64_TLSLD_LDST128_DTPREL_LO12_NC R_AARCH64 = 573

var R_AARCH64_COPY R_AARCH64 = 1024

var R_AARCH64_GLOB_DAT R_AARCH64 = 1025

var R_AARCH64_JUMP_SLOT R_AARCH64 = 1026

var R_AARCH64_RELATIVE R_AARCH64 = 1027

var R_AARCH64_TLS_DTPMOD64 R_AARCH64 = 1028

var R_AARCH64_TLS_DTPREL64 R_AARCH64 = 1029

var R_AARCH64_TLS_TPREL64 R_AARCH64 = 1030

var R_AARCH64_TLSDESC R_AARCH64 = 1031

var R_AARCH64_IRELATIVE R_AARCH64 = 1032

func (i R_AARCH64) String() (_r0 string) {
	raarch64Strings := []intName{{0, moxierun.Lit("R_AARCH64_NONE")}, {1, moxierun.Lit("R_AARCH64_P32_ABS32")}, {2, moxierun.Lit("R_AARCH64_P32_ABS16")}, {3, moxierun.Lit("R_AARCH64_P32_PREL32")}, {4, moxierun.Lit("R_AARCH64_P32_PREL16")}, {5, moxierun.Lit("R_AARCH64_P32_MOVW_UABS_G0")}, {6, moxierun.Lit("R_AARCH64_P32_MOVW_UABS_G0_NC")}, {7, moxierun.Lit("R_AARCH64_P32_MOVW_UABS_G1")}, {8, moxierun.Lit("R_AARCH64_P32_MOVW_SABS_G0")}, {9, moxierun.Lit("R_AARCH64_P32_LD_PREL_LO19")}, {10, moxierun.Lit("R_AARCH64_P32_ADR_PREL_LO21")}, {11, moxierun.Lit("R_AARCH64_P32_ADR_PREL_PG_HI21")}, {12, moxierun.Lit("R_AARCH64_P32_ADD_ABS_LO12_NC")}, {13, moxierun.Lit("R_AARCH64_P32_LDST8_ABS_LO12_NC")}, {14, moxierun.Lit("R_AARCH64_P32_LDST16_ABS_LO12_NC")}, {15, moxierun.Lit("R_AARCH64_P32_LDST32_ABS_LO12_NC")}, {16, moxierun.Lit("R_AARCH64_P32_LDST64_ABS_LO12_NC")}, {17, moxierun.Lit("R_AARCH64_P32_LDST128_ABS_LO12_NC")}, {18, moxierun.Lit("R_AARCH64_P32_TSTBR14")}, {19, moxierun.Lit("R_AARCH64_P32_CONDBR19")}, {20, moxierun.Lit("R_AARCH64_P32_JUMP26")}, {21, moxierun.Lit("R_AARCH64_P32_CALL26")}, {25, moxierun.Lit("R_AARCH64_P32_GOT_LD_PREL19")}, {26, moxierun.Lit("R_AARCH64_P32_ADR_GOT_PAGE")}, {27, moxierun.Lit("R_AARCH64_P32_LD32_GOT_LO12_NC")}, {81, moxierun.Lit("R_AARCH64_P32_TLSGD_ADR_PAGE21")}, {82, moxierun.Lit("R_AARCH64_P32_TLSGD_ADD_LO12_NC")}, {103, moxierun.Lit("R_AARCH64_P32_TLSIE_ADR_GOTTPREL_PAGE21")}, {104, moxierun.Lit("R_AARCH64_P32_TLSIE_LD32_GOTTPREL_LO12_NC")}, {105, moxierun.Lit("R_AARCH64_P32_TLSIE_LD_GOTTPREL_PREL19")}, {106, moxierun.Lit("R_AARCH64_P32_TLSLE_MOVW_TPREL_G1")}, {107, moxierun.Lit("R_AARCH64_P32_TLSLE_MOVW_TPREL_G0")}, {108, moxierun.Lit("R_AARCH64_P32_TLSLE_MOVW_TPREL_G0_NC")}, {109, moxierun.Lit("R_AARCH64_P32_TLSLE_ADD_TPREL_HI12")}, {110, moxierun.Lit("R_AARCH64_P32_TLSLE_ADD_TPREL_LO12")}, {111, moxierun.Lit("R_AARCH64_P32_TLSLE_ADD_TPREL_LO12_NC")}, {122, moxierun.Lit("R_AARCH64_P32_TLSDESC_LD_PREL19")}, {123, moxierun.Lit("R_AARCH64_P32_TLSDESC_ADR_PREL21")}, {124, moxierun.Lit("R_AARCH64_P32_TLSDESC_ADR_PAGE21")}, {125, moxierun.Lit("R_AARCH64_P32_TLSDESC_LD32_LO12_NC")}, {126, moxierun.Lit("R_AARCH64_P32_TLSDESC_ADD_LO12_NC")}, {127, moxierun.Lit("R_AARCH64_P32_TLSDESC_CALL")}, {180, moxierun.Lit("R_AARCH64_P32_COPY")}, {181, moxierun.Lit("R_AARCH64_P32_GLOB_DAT")}, {182, moxierun.Lit("R_AARCH64_P32_JUMP_SLOT")}, {183, moxierun.Lit("R_AARCH64_P32_RELATIVE")}, {184, moxierun.Lit("R_AARCH64_P32_TLS_DTPMOD")}, {185, moxierun.Lit("R_AARCH64_P32_TLS_DTPREL")}, {186, moxierun.Lit("R_AARCH64_P32_TLS_TPREL")}, {187, moxierun.Lit("R_AARCH64_P32_TLSDESC")}, {188, moxierun.Lit("R_AARCH64_P32_IRELATIVE")}, {256, moxierun.Lit("R_AARCH64_NULL")}, {257, moxierun.Lit("R_AARCH64_ABS64")}, {258, moxierun.Lit("R_AARCH64_ABS32")}, {259, moxierun.Lit("R_AARCH64_ABS16")}, {260, moxierun.Lit("R_AARCH64_PREL64")}, {261, moxierun.Lit("R_AARCH64_PREL32")}, {262, moxierun.Lit("R_AARCH64_PREL16")}, {263, moxierun.Lit("R_AARCH64_MOVW_UABS_G0")}, {264, moxierun.Lit("R_AARCH64_MOVW_UABS_G0_NC")}, {265, moxierun.Lit("R_AARCH64_MOVW_UABS_G1")}, {266, moxierun.Lit("R_AARCH64_MOVW_UABS_G1_NC")}, {267, moxierun.Lit("R_AARCH64_MOVW_UABS_G2")}, {268, moxierun.Lit("R_AARCH64_MOVW_UABS_G2_NC")}, {269, moxierun.Lit("R_AARCH64_MOVW_UABS_G3")}, {270, moxierun.Lit("R_AARCH64_MOVW_SABS_G0")}, {271, moxierun.Lit("R_AARCH64_MOVW_SABS_G1")}, {272, moxierun.Lit("R_AARCH64_MOVW_SABS_G2")}, {273, moxierun.Lit("R_AARCH64_LD_PREL_LO19")}, {274, moxierun.Lit("R_AARCH64_ADR_PREL_LO21")}, {275, moxierun.Lit("R_AARCH64_ADR_PREL_PG_HI21")}, {276, moxierun.Lit("R_AARCH64_ADR_PREL_PG_HI21_NC")}, {277, moxierun.Lit("R_AARCH64_ADD_ABS_LO12_NC")}, {278, moxierun.Lit("R_AARCH64_LDST8_ABS_LO12_NC")}, {279, moxierun.Lit("R_AARCH64_TSTBR14")}, {280, moxierun.Lit("R_AARCH64_CONDBR19")}, {282, moxierun.Lit("R_AARCH64_JUMP26")}, {283, moxierun.Lit("R_AARCH64_CALL26")}, {284, moxierun.Lit("R_AARCH64_LDST16_ABS_LO12_NC")}, {285, moxierun.Lit("R_AARCH64_LDST32_ABS_LO12_NC")}, {286, moxierun.Lit("R_AARCH64_LDST64_ABS_LO12_NC")}, {299, moxierun.Lit("R_AARCH64_LDST128_ABS_LO12_NC")}, {309, moxierun.Lit("R_AARCH64_GOT_LD_PREL19")}, {310, moxierun.Lit("R_AARCH64_LD64_GOTOFF_LO15")}, {311, moxierun.Lit("R_AARCH64_ADR_GOT_PAGE")}, {312, moxierun.Lit("R_AARCH64_LD64_GOT_LO12_NC")}, {313, moxierun.Lit("R_AARCH64_LD64_GOTPAGE_LO15")}, {512, moxierun.Lit("R_AARCH64_TLSGD_ADR_PREL21")}, {513, moxierun.Lit("R_AARCH64_TLSGD_ADR_PAGE21")}, {514, moxierun.Lit("R_AARCH64_TLSGD_ADD_LO12_NC")}, {515, moxierun.Lit("R_AARCH64_TLSGD_MOVW_G1")}, {516, moxierun.Lit("R_AARCH64_TLSGD_MOVW_G0_NC")}, {517, moxierun.Lit("R_AARCH64_TLSLD_ADR_PREL21")}, {518, moxierun.Lit("R_AARCH64_TLSLD_ADR_PAGE21")}, {539, moxierun.Lit("R_AARCH64_TLSIE_MOVW_GOTTPREL_G1")}, {540, moxierun.Lit("R_AARCH64_TLSIE_MOVW_GOTTPREL_G0_NC")}, {541, moxierun.Lit("R_AARCH64_TLSIE_ADR_GOTTPREL_PAGE21")}, {542, moxierun.Lit("R_AARCH64_TLSIE_LD64_GOTTPREL_LO12_NC")}, {543, moxierun.Lit("R_AARCH64_TLSIE_LD_GOTTPREL_PREL19")}, {544, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G2")}, {545, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G1")}, {546, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G1_NC")}, {547, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G0")}, {548, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G0_NC")}, {549, moxierun.Lit("R_AARCH64_TLSLE_ADD_TPREL_HI12")}, {550, moxierun.Lit("R_AARCH64_TLSLE_ADD_TPREL_LO12")}, {551, moxierun.Lit("R_AARCH64_TLSLE_ADD_TPREL_LO12_NC")}, {560, moxierun.Lit("R_AARCH64_TLSDESC_LD_PREL19")}, {561, moxierun.Lit("R_AARCH64_TLSDESC_ADR_PREL21")}, {562, moxierun.Lit("R_AARCH64_TLSDESC_ADR_PAGE21")}, {563, moxierun.Lit("R_AARCH64_TLSDESC_LD64_LO12_NC")}, {564, moxierun.Lit("R_AARCH64_TLSDESC_ADD_LO12_NC")}, {565, moxierun.Lit("R_AARCH64_TLSDESC_OFF_G1")}, {566, moxierun.Lit("R_AARCH64_TLSDESC_OFF_G0_NC")}, {567, moxierun.Lit("R_AARCH64_TLSDESC_LDR")}, {568, moxierun.Lit("R_AARCH64_TLSDESC_ADD")}, {569, moxierun.Lit("R_AARCH64_TLSDESC_CALL")}, {570, moxierun.Lit("R_AARCH64_TLSLE_LDST128_TPREL_LO12")}, {571, moxierun.Lit("R_AARCH64_TLSLE_LDST128_TPREL_LO12_NC")}, {572, moxierun.Lit("R_AARCH64_TLSLD_LDST128_DTPREL_LO12")}, {573, moxierun.Lit("R_AARCH64_TLSLD_LDST128_DTPREL_LO12_NC")}, {1024, moxierun.Lit("R_AARCH64_COPY")}, {1025, moxierun.Lit("R_AARCH64_GLOB_DAT")}, {1026, moxierun.Lit("R_AARCH64_JUMP_SLOT")}, {1027, moxierun.Lit("R_AARCH64_RELATIVE")}, {1028, moxierun.Lit("R_AARCH64_TLS_DTPMOD64")}, {1029, moxierun.Lit("R_AARCH64_TLS_DTPREL64")}, {1030, moxierun.Lit("R_AARCH64_TLS_TPREL64")}, {1031, moxierun.Lit("R_AARCH64_TLSDESC")}, {1032, moxierun.Lit("R_AARCH64_IRELATIVE")}}
	_ = raarch64Strings
	return string(stringName(uint32(i), raarch64Strings, false))
}

func (i R_AARCH64) GoString() (_r0 []byte) {
	raarch64Strings := []intName{{0, moxierun.Lit("R_AARCH64_NONE")}, {1, moxierun.Lit("R_AARCH64_P32_ABS32")}, {2, moxierun.Lit("R_AARCH64_P32_ABS16")}, {3, moxierun.Lit("R_AARCH64_P32_PREL32")}, {4, moxierun.Lit("R_AARCH64_P32_PREL16")}, {5, moxierun.Lit("R_AARCH64_P32_MOVW_UABS_G0")}, {6, moxierun.Lit("R_AARCH64_P32_MOVW_UABS_G0_NC")}, {7, moxierun.Lit("R_AARCH64_P32_MOVW_UABS_G1")}, {8, moxierun.Lit("R_AARCH64_P32_MOVW_SABS_G0")}, {9, moxierun.Lit("R_AARCH64_P32_LD_PREL_LO19")}, {10, moxierun.Lit("R_AARCH64_P32_ADR_PREL_LO21")}, {11, moxierun.Lit("R_AARCH64_P32_ADR_PREL_PG_HI21")}, {12, moxierun.Lit("R_AARCH64_P32_ADD_ABS_LO12_NC")}, {13, moxierun.Lit("R_AARCH64_P32_LDST8_ABS_LO12_NC")}, {14, moxierun.Lit("R_AARCH64_P32_LDST16_ABS_LO12_NC")}, {15, moxierun.Lit("R_AARCH64_P32_LDST32_ABS_LO12_NC")}, {16, moxierun.Lit("R_AARCH64_P32_LDST64_ABS_LO12_NC")}, {17, moxierun.Lit("R_AARCH64_P32_LDST128_ABS_LO12_NC")}, {18, moxierun.Lit("R_AARCH64_P32_TSTBR14")}, {19, moxierun.Lit("R_AARCH64_P32_CONDBR19")}, {20, moxierun.Lit("R_AARCH64_P32_JUMP26")}, {21, moxierun.Lit("R_AARCH64_P32_CALL26")}, {25, moxierun.Lit("R_AARCH64_P32_GOT_LD_PREL19")}, {26, moxierun.Lit("R_AARCH64_P32_ADR_GOT_PAGE")}, {27, moxierun.Lit("R_AARCH64_P32_LD32_GOT_LO12_NC")}, {81, moxierun.Lit("R_AARCH64_P32_TLSGD_ADR_PAGE21")}, {82, moxierun.Lit("R_AARCH64_P32_TLSGD_ADD_LO12_NC")}, {103, moxierun.Lit("R_AARCH64_P32_TLSIE_ADR_GOTTPREL_PAGE21")}, {104, moxierun.Lit("R_AARCH64_P32_TLSIE_LD32_GOTTPREL_LO12_NC")}, {105, moxierun.Lit("R_AARCH64_P32_TLSIE_LD_GOTTPREL_PREL19")}, {106, moxierun.Lit("R_AARCH64_P32_TLSLE_MOVW_TPREL_G1")}, {107, moxierun.Lit("R_AARCH64_P32_TLSLE_MOVW_TPREL_G0")}, {108, moxierun.Lit("R_AARCH64_P32_TLSLE_MOVW_TPREL_G0_NC")}, {109, moxierun.Lit("R_AARCH64_P32_TLSLE_ADD_TPREL_HI12")}, {110, moxierun.Lit("R_AARCH64_P32_TLSLE_ADD_TPREL_LO12")}, {111, moxierun.Lit("R_AARCH64_P32_TLSLE_ADD_TPREL_LO12_NC")}, {122, moxierun.Lit("R_AARCH64_P32_TLSDESC_LD_PREL19")}, {123, moxierun.Lit("R_AARCH64_P32_TLSDESC_ADR_PREL21")}, {124, moxierun.Lit("R_AARCH64_P32_TLSDESC_ADR_PAGE21")}, {125, moxierun.Lit("R_AARCH64_P32_TLSDESC_LD32_LO12_NC")}, {126, moxierun.Lit("R_AARCH64_P32_TLSDESC_ADD_LO12_NC")}, {127, moxierun.Lit("R_AARCH64_P32_TLSDESC_CALL")}, {180, moxierun.Lit("R_AARCH64_P32_COPY")}, {181, moxierun.Lit("R_AARCH64_P32_GLOB_DAT")}, {182, moxierun.Lit("R_AARCH64_P32_JUMP_SLOT")}, {183, moxierun.Lit("R_AARCH64_P32_RELATIVE")}, {184, moxierun.Lit("R_AARCH64_P32_TLS_DTPMOD")}, {185, moxierun.Lit("R_AARCH64_P32_TLS_DTPREL")}, {186, moxierun.Lit("R_AARCH64_P32_TLS_TPREL")}, {187, moxierun.Lit("R_AARCH64_P32_TLSDESC")}, {188, moxierun.Lit("R_AARCH64_P32_IRELATIVE")}, {256, moxierun.Lit("R_AARCH64_NULL")}, {257, moxierun.Lit("R_AARCH64_ABS64")}, {258, moxierun.Lit("R_AARCH64_ABS32")}, {259, moxierun.Lit("R_AARCH64_ABS16")}, {260, moxierun.Lit("R_AARCH64_PREL64")}, {261, moxierun.Lit("R_AARCH64_PREL32")}, {262, moxierun.Lit("R_AARCH64_PREL16")}, {263, moxierun.Lit("R_AARCH64_MOVW_UABS_G0")}, {264, moxierun.Lit("R_AARCH64_MOVW_UABS_G0_NC")}, {265, moxierun.Lit("R_AARCH64_MOVW_UABS_G1")}, {266, moxierun.Lit("R_AARCH64_MOVW_UABS_G1_NC")}, {267, moxierun.Lit("R_AARCH64_MOVW_UABS_G2")}, {268, moxierun.Lit("R_AARCH64_MOVW_UABS_G2_NC")}, {269, moxierun.Lit("R_AARCH64_MOVW_UABS_G3")}, {270, moxierun.Lit("R_AARCH64_MOVW_SABS_G0")}, {271, moxierun.Lit("R_AARCH64_MOVW_SABS_G1")}, {272, moxierun.Lit("R_AARCH64_MOVW_SABS_G2")}, {273, moxierun.Lit("R_AARCH64_LD_PREL_LO19")}, {274, moxierun.Lit("R_AARCH64_ADR_PREL_LO21")}, {275, moxierun.Lit("R_AARCH64_ADR_PREL_PG_HI21")}, {276, moxierun.Lit("R_AARCH64_ADR_PREL_PG_HI21_NC")}, {277, moxierun.Lit("R_AARCH64_ADD_ABS_LO12_NC")}, {278, moxierun.Lit("R_AARCH64_LDST8_ABS_LO12_NC")}, {279, moxierun.Lit("R_AARCH64_TSTBR14")}, {280, moxierun.Lit("R_AARCH64_CONDBR19")}, {282, moxierun.Lit("R_AARCH64_JUMP26")}, {283, moxierun.Lit("R_AARCH64_CALL26")}, {284, moxierun.Lit("R_AARCH64_LDST16_ABS_LO12_NC")}, {285, moxierun.Lit("R_AARCH64_LDST32_ABS_LO12_NC")}, {286, moxierun.Lit("R_AARCH64_LDST64_ABS_LO12_NC")}, {299, moxierun.Lit("R_AARCH64_LDST128_ABS_LO12_NC")}, {309, moxierun.Lit("R_AARCH64_GOT_LD_PREL19")}, {310, moxierun.Lit("R_AARCH64_LD64_GOTOFF_LO15")}, {311, moxierun.Lit("R_AARCH64_ADR_GOT_PAGE")}, {312, moxierun.Lit("R_AARCH64_LD64_GOT_LO12_NC")}, {313, moxierun.Lit("R_AARCH64_LD64_GOTPAGE_LO15")}, {512, moxierun.Lit("R_AARCH64_TLSGD_ADR_PREL21")}, {513, moxierun.Lit("R_AARCH64_TLSGD_ADR_PAGE21")}, {514, moxierun.Lit("R_AARCH64_TLSGD_ADD_LO12_NC")}, {515, moxierun.Lit("R_AARCH64_TLSGD_MOVW_G1")}, {516, moxierun.Lit("R_AARCH64_TLSGD_MOVW_G0_NC")}, {517, moxierun.Lit("R_AARCH64_TLSLD_ADR_PREL21")}, {518, moxierun.Lit("R_AARCH64_TLSLD_ADR_PAGE21")}, {539, moxierun.Lit("R_AARCH64_TLSIE_MOVW_GOTTPREL_G1")}, {540, moxierun.Lit("R_AARCH64_TLSIE_MOVW_GOTTPREL_G0_NC")}, {541, moxierun.Lit("R_AARCH64_TLSIE_ADR_GOTTPREL_PAGE21")}, {542, moxierun.Lit("R_AARCH64_TLSIE_LD64_GOTTPREL_LO12_NC")}, {543, moxierun.Lit("R_AARCH64_TLSIE_LD_GOTTPREL_PREL19")}, {544, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G2")}, {545, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G1")}, {546, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G1_NC")}, {547, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G0")}, {548, moxierun.Lit("R_AARCH64_TLSLE_MOVW_TPREL_G0_NC")}, {549, moxierun.Lit("R_AARCH64_TLSLE_ADD_TPREL_HI12")}, {550, moxierun.Lit("R_AARCH64_TLSLE_ADD_TPREL_LO12")}, {551, moxierun.Lit("R_AARCH64_TLSLE_ADD_TPREL_LO12_NC")}, {560, moxierun.Lit("R_AARCH64_TLSDESC_LD_PREL19")}, {561, moxierun.Lit("R_AARCH64_TLSDESC_ADR_PREL21")}, {562, moxierun.Lit("R_AARCH64_TLSDESC_ADR_PAGE21")}, {563, moxierun.Lit("R_AARCH64_TLSDESC_LD64_LO12_NC")}, {564, moxierun.Lit("R_AARCH64_TLSDESC_ADD_LO12_NC")}, {565, moxierun.Lit("R_AARCH64_TLSDESC_OFF_G1")}, {566, moxierun.Lit("R_AARCH64_TLSDESC_OFF_G0_NC")}, {567, moxierun.Lit("R_AARCH64_TLSDESC_LDR")}, {568, moxierun.Lit("R_AARCH64_TLSDESC_ADD")}, {569, moxierun.Lit("R_AARCH64_TLSDESC_CALL")}, {570, moxierun.Lit("R_AARCH64_TLSLE_LDST128_TPREL_LO12")}, {571, moxierun.Lit("R_AARCH64_TLSLE_LDST128_TPREL_LO12_NC")}, {572, moxierun.Lit("R_AARCH64_TLSLD_LDST128_DTPREL_LO12")}, {573, moxierun.Lit("R_AARCH64_TLSLD_LDST128_DTPREL_LO12_NC")}, {1024, moxierun.Lit("R_AARCH64_COPY")}, {1025, moxierun.Lit("R_AARCH64_GLOB_DAT")}, {1026, moxierun.Lit("R_AARCH64_JUMP_SLOT")}, {1027, moxierun.Lit("R_AARCH64_RELATIVE")}, {1028, moxierun.Lit("R_AARCH64_TLS_DTPMOD64")}, {1029, moxierun.Lit("R_AARCH64_TLS_DTPREL64")}, {1030, moxierun.Lit("R_AARCH64_TLS_TPREL64")}, {1031, moxierun.Lit("R_AARCH64_TLSDESC")}, {1032, moxierun.Lit("R_AARCH64_IRELATIVE")}}
	_ = raarch64Strings
	return []byte(stringName(uint32(i), raarch64Strings, true))
}

type R_ALPHA int32

var R_ALPHA_NONE R_ALPHA = 0

var R_ALPHA_REFLONG R_ALPHA = 1

var R_ALPHA_REFQUAD R_ALPHA = 2

var R_ALPHA_GPREL32 R_ALPHA = 3

var R_ALPHA_LITERAL R_ALPHA = 4

var R_ALPHA_LITUSE R_ALPHA = 5

var R_ALPHA_GPDISP R_ALPHA = 6

var R_ALPHA_BRADDR R_ALPHA = 7

var R_ALPHA_HINT R_ALPHA = 8

var R_ALPHA_SREL16 R_ALPHA = 9

var R_ALPHA_SREL32 R_ALPHA = 10

var R_ALPHA_SREL64 R_ALPHA = 11

var R_ALPHA_OP_PUSH R_ALPHA = 12

var R_ALPHA_OP_STORE R_ALPHA = 13

var R_ALPHA_OP_PSUB R_ALPHA = 14

var R_ALPHA_OP_PRSHIFT R_ALPHA = 15

var R_ALPHA_GPVALUE R_ALPHA = 16

var R_ALPHA_GPRELHIGH R_ALPHA = 17

var R_ALPHA_GPRELLOW R_ALPHA = 18

var R_ALPHA_IMMED_GP_16 R_ALPHA = 19

var R_ALPHA_IMMED_GP_HI32 R_ALPHA = 20

var R_ALPHA_IMMED_SCN_HI32 R_ALPHA = 21

var R_ALPHA_IMMED_BR_HI32 R_ALPHA = 22

var R_ALPHA_IMMED_LO32 R_ALPHA = 23

var R_ALPHA_COPY R_ALPHA = 24

var R_ALPHA_GLOB_DAT R_ALPHA = 25

var R_ALPHA_JMP_SLOT R_ALPHA = 26

var R_ALPHA_RELATIVE R_ALPHA = 27

func (i R_ALPHA) String() (_r0 string) {
	ralphaStrings := []intName{{0, moxierun.Lit("R_ALPHA_NONE")}, {1, moxierun.Lit("R_ALPHA_REFLONG")}, {2, moxierun.Lit("R_ALPHA_REFQUAD")}, {3, moxierun.Lit("R_ALPHA_GPREL32")}, {4, moxierun.Lit("R_ALPHA_LITERAL")}, {5, moxierun.Lit("R_ALPHA_LITUSE")}, {6, moxierun.Lit("R_ALPHA_GPDISP")}, {7, moxierun.Lit("R_ALPHA_BRADDR")}, {8, moxierun.Lit("R_ALPHA_HINT")}, {9, moxierun.Lit("R_ALPHA_SREL16")}, {10, moxierun.Lit("R_ALPHA_SREL32")}, {11, moxierun.Lit("R_ALPHA_SREL64")}, {12, moxierun.Lit("R_ALPHA_OP_PUSH")}, {13, moxierun.Lit("R_ALPHA_OP_STORE")}, {14, moxierun.Lit("R_ALPHA_OP_PSUB")}, {15, moxierun.Lit("R_ALPHA_OP_PRSHIFT")}, {16, moxierun.Lit("R_ALPHA_GPVALUE")}, {17, moxierun.Lit("R_ALPHA_GPRELHIGH")}, {18, moxierun.Lit("R_ALPHA_GPRELLOW")}, {19, moxierun.Lit("R_ALPHA_IMMED_GP_16")}, {20, moxierun.Lit("R_ALPHA_IMMED_GP_HI32")}, {21, moxierun.Lit("R_ALPHA_IMMED_SCN_HI32")}, {22, moxierun.Lit("R_ALPHA_IMMED_BR_HI32")}, {23, moxierun.Lit("R_ALPHA_IMMED_LO32")}, {24, moxierun.Lit("R_ALPHA_COPY")}, {25, moxierun.Lit("R_ALPHA_GLOB_DAT")}, {26, moxierun.Lit("R_ALPHA_JMP_SLOT")}, {27, moxierun.Lit("R_ALPHA_RELATIVE")}}
	_ = ralphaStrings
	return string(stringName(uint32(i), ralphaStrings, false))
}

func (i R_ALPHA) GoString() (_r0 []byte) {
	ralphaStrings := []intName{{0, moxierun.Lit("R_ALPHA_NONE")}, {1, moxierun.Lit("R_ALPHA_REFLONG")}, {2, moxierun.Lit("R_ALPHA_REFQUAD")}, {3, moxierun.Lit("R_ALPHA_GPREL32")}, {4, moxierun.Lit("R_ALPHA_LITERAL")}, {5, moxierun.Lit("R_ALPHA_LITUSE")}, {6, moxierun.Lit("R_ALPHA_GPDISP")}, {7, moxierun.Lit("R_ALPHA_BRADDR")}, {8, moxierun.Lit("R_ALPHA_HINT")}, {9, moxierun.Lit("R_ALPHA_SREL16")}, {10, moxierun.Lit("R_ALPHA_SREL32")}, {11, moxierun.Lit("R_ALPHA_SREL64")}, {12, moxierun.Lit("R_ALPHA_OP_PUSH")}, {13, moxierun.Lit("R_ALPHA_OP_STORE")}, {14, moxierun.Lit("R_ALPHA_OP_PSUB")}, {15, moxierun.Lit("R_ALPHA_OP_PRSHIFT")}, {16, moxierun.Lit("R_ALPHA_GPVALUE")}, {17, moxierun.Lit("R_ALPHA_GPRELHIGH")}, {18, moxierun.Lit("R_ALPHA_GPRELLOW")}, {19, moxierun.Lit("R_ALPHA_IMMED_GP_16")}, {20, moxierun.Lit("R_ALPHA_IMMED_GP_HI32")}, {21, moxierun.Lit("R_ALPHA_IMMED_SCN_HI32")}, {22, moxierun.Lit("R_ALPHA_IMMED_BR_HI32")}, {23, moxierun.Lit("R_ALPHA_IMMED_LO32")}, {24, moxierun.Lit("R_ALPHA_COPY")}, {25, moxierun.Lit("R_ALPHA_GLOB_DAT")}, {26, moxierun.Lit("R_ALPHA_JMP_SLOT")}, {27, moxierun.Lit("R_ALPHA_RELATIVE")}}
	_ = ralphaStrings
	return []byte(stringName(uint32(i), ralphaStrings, true))
}

type R_ARM int32

var R_ARM_NONE R_ARM = 0

var R_ARM_PC24 R_ARM = 1

var R_ARM_ABS32 R_ARM = 2

var R_ARM_REL32 R_ARM = 3

var R_ARM_PC13 R_ARM = 4

var R_ARM_ABS16 R_ARM = 5

var R_ARM_ABS12 R_ARM = 6

var R_ARM_THM_ABS5 R_ARM = 7

var R_ARM_ABS8 R_ARM = 8

var R_ARM_SBREL32 R_ARM = 9

var R_ARM_THM_PC22 R_ARM = 10

var R_ARM_THM_PC8 R_ARM = 11

var R_ARM_AMP_VCALL9 R_ARM = 12

var R_ARM_SWI24 R_ARM = 13

var R_ARM_THM_SWI8 R_ARM = 14

var R_ARM_XPC25 R_ARM = 15

var R_ARM_THM_XPC22 R_ARM = 16

var R_ARM_TLS_DTPMOD32 R_ARM = 17

var R_ARM_TLS_DTPOFF32 R_ARM = 18

var R_ARM_TLS_TPOFF32 R_ARM = 19

var R_ARM_COPY R_ARM = 20

var R_ARM_GLOB_DAT R_ARM = 21

var R_ARM_JUMP_SLOT R_ARM = 22

var R_ARM_RELATIVE R_ARM = 23

var R_ARM_GOTOFF R_ARM = 24

var R_ARM_GOTPC R_ARM = 25

var R_ARM_GOT32 R_ARM = 26

var R_ARM_PLT32 R_ARM = 27

var R_ARM_CALL R_ARM = 28

var R_ARM_JUMP24 R_ARM = 29

var R_ARM_THM_JUMP24 R_ARM = 30

var R_ARM_BASE_ABS R_ARM = 31

var R_ARM_ALU_PCREL_7_0 R_ARM = 32

var R_ARM_ALU_PCREL_15_8 R_ARM = 33

var R_ARM_ALU_PCREL_23_15 R_ARM = 34

var R_ARM_LDR_SBREL_11_10_NC R_ARM = 35

var R_ARM_ALU_SBREL_19_12_NC R_ARM = 36

var R_ARM_ALU_SBREL_27_20_CK R_ARM = 37

var R_ARM_TARGET1 R_ARM = 38

var R_ARM_SBREL31 R_ARM = 39

var R_ARM_V4BX R_ARM = 40

var R_ARM_TARGET2 R_ARM = 41

var R_ARM_PREL31 R_ARM = 42

var R_ARM_MOVW_ABS_NC R_ARM = 43

var R_ARM_MOVT_ABS R_ARM = 44

var R_ARM_MOVW_PREL_NC R_ARM = 45

var R_ARM_MOVT_PREL R_ARM = 46

var R_ARM_THM_MOVW_ABS_NC R_ARM = 47

var R_ARM_THM_MOVT_ABS R_ARM = 48

var R_ARM_THM_MOVW_PREL_NC R_ARM = 49

var R_ARM_THM_MOVT_PREL R_ARM = 50

var R_ARM_THM_JUMP19 R_ARM = 51

var R_ARM_THM_JUMP6 R_ARM = 52

var R_ARM_THM_ALU_PREL_11_0 R_ARM = 53

var R_ARM_THM_PC12 R_ARM = 54

var R_ARM_ABS32_NOI R_ARM = 55

var R_ARM_REL32_NOI R_ARM = 56

var R_ARM_ALU_PC_G0_NC R_ARM = 57

var R_ARM_ALU_PC_G0 R_ARM = 58

var R_ARM_ALU_PC_G1_NC R_ARM = 59

var R_ARM_ALU_PC_G1 R_ARM = 60

var R_ARM_ALU_PC_G2 R_ARM = 61

var R_ARM_LDR_PC_G1 R_ARM = 62

var R_ARM_LDR_PC_G2 R_ARM = 63

var R_ARM_LDRS_PC_G0 R_ARM = 64

var R_ARM_LDRS_PC_G1 R_ARM = 65

var R_ARM_LDRS_PC_G2 R_ARM = 66

var R_ARM_LDC_PC_G0 R_ARM = 67

var R_ARM_LDC_PC_G1 R_ARM = 68

var R_ARM_LDC_PC_G2 R_ARM = 69

var R_ARM_ALU_SB_G0_NC R_ARM = 70

var R_ARM_ALU_SB_G0 R_ARM = 71

var R_ARM_ALU_SB_G1_NC R_ARM = 72

var R_ARM_ALU_SB_G1 R_ARM = 73

var R_ARM_ALU_SB_G2 R_ARM = 74

var R_ARM_LDR_SB_G0 R_ARM = 75

var R_ARM_LDR_SB_G1 R_ARM = 76

var R_ARM_LDR_SB_G2 R_ARM = 77

var R_ARM_LDRS_SB_G0 R_ARM = 78

var R_ARM_LDRS_SB_G1 R_ARM = 79

var R_ARM_LDRS_SB_G2 R_ARM = 80

var R_ARM_LDC_SB_G0 R_ARM = 81

var R_ARM_LDC_SB_G1 R_ARM = 82

var R_ARM_LDC_SB_G2 R_ARM = 83

var R_ARM_MOVW_BREL_NC R_ARM = 84

var R_ARM_MOVT_BREL R_ARM = 85

var R_ARM_MOVW_BREL R_ARM = 86

var R_ARM_THM_MOVW_BREL_NC R_ARM = 87

var R_ARM_THM_MOVT_BREL R_ARM = 88

var R_ARM_THM_MOVW_BREL R_ARM = 89

var R_ARM_TLS_GOTDESC R_ARM = 90

var R_ARM_TLS_CALL R_ARM = 91

var R_ARM_TLS_DESCSEQ R_ARM = 92

var R_ARM_THM_TLS_CALL R_ARM = 93

var R_ARM_PLT32_ABS R_ARM = 94

var R_ARM_GOT_ABS R_ARM = 95

var R_ARM_GOT_PREL R_ARM = 96

var R_ARM_GOT_BREL12 R_ARM = 97

var R_ARM_GOTOFF12 R_ARM = 98

var R_ARM_GOTRELAX R_ARM = 99

var R_ARM_GNU_VTENTRY R_ARM = 100

var R_ARM_GNU_VTINHERIT R_ARM = 101

var R_ARM_THM_JUMP11 R_ARM = 102

var R_ARM_THM_JUMP8 R_ARM = 103

var R_ARM_TLS_GD32 R_ARM = 104

var R_ARM_TLS_LDM32 R_ARM = 105

var R_ARM_TLS_LDO32 R_ARM = 106

var R_ARM_TLS_IE32 R_ARM = 107

var R_ARM_TLS_LE32 R_ARM = 108

var R_ARM_TLS_LDO12 R_ARM = 109

var R_ARM_TLS_LE12 R_ARM = 110

var R_ARM_TLS_IE12GP R_ARM = 111

var R_ARM_PRIVATE_0 R_ARM = 112

var R_ARM_PRIVATE_1 R_ARM = 113

var R_ARM_PRIVATE_2 R_ARM = 114

var R_ARM_PRIVATE_3 R_ARM = 115

var R_ARM_PRIVATE_4 R_ARM = 116

var R_ARM_PRIVATE_5 R_ARM = 117

var R_ARM_PRIVATE_6 R_ARM = 118

var R_ARM_PRIVATE_7 R_ARM = 119

var R_ARM_PRIVATE_8 R_ARM = 120

var R_ARM_PRIVATE_9 R_ARM = 121

var R_ARM_PRIVATE_10 R_ARM = 122

var R_ARM_PRIVATE_11 R_ARM = 123

var R_ARM_PRIVATE_12 R_ARM = 124

var R_ARM_PRIVATE_13 R_ARM = 125

var R_ARM_PRIVATE_14 R_ARM = 126

var R_ARM_PRIVATE_15 R_ARM = 127

var R_ARM_ME_TOO R_ARM = 128

var R_ARM_THM_TLS_DESCSEQ16 R_ARM = 129

var R_ARM_THM_TLS_DESCSEQ32 R_ARM = 130

var R_ARM_THM_GOT_BREL12 R_ARM = 131

var R_ARM_THM_ALU_ABS_G0_NC R_ARM = 132

var R_ARM_THM_ALU_ABS_G1_NC R_ARM = 133

var R_ARM_THM_ALU_ABS_G2_NC R_ARM = 134

var R_ARM_THM_ALU_ABS_G3 R_ARM = 135

var R_ARM_IRELATIVE R_ARM = 160

var R_ARM_RXPC25 R_ARM = 249

var R_ARM_RSBREL32 R_ARM = 250

var R_ARM_THM_RPC22 R_ARM = 251

var R_ARM_RREL32 R_ARM = 252

var R_ARM_RABS32 R_ARM = 253

var R_ARM_RPC24 R_ARM = 254

var R_ARM_RBASE R_ARM = 255

func (i R_ARM) String() (_r0 string) {
	rarmStrings := []intName{{0, moxierun.Lit("R_ARM_NONE")}, {1, moxierun.Lit("R_ARM_PC24")}, {2, moxierun.Lit("R_ARM_ABS32")}, {3, moxierun.Lit("R_ARM_REL32")}, {4, moxierun.Lit("R_ARM_PC13")}, {5, moxierun.Lit("R_ARM_ABS16")}, {6, moxierun.Lit("R_ARM_ABS12")}, {7, moxierun.Lit("R_ARM_THM_ABS5")}, {8, moxierun.Lit("R_ARM_ABS8")}, {9, moxierun.Lit("R_ARM_SBREL32")}, {10, moxierun.Lit("R_ARM_THM_PC22")}, {11, moxierun.Lit("R_ARM_THM_PC8")}, {12, moxierun.Lit("R_ARM_AMP_VCALL9")}, {13, moxierun.Lit("R_ARM_SWI24")}, {14, moxierun.Lit("R_ARM_THM_SWI8")}, {15, moxierun.Lit("R_ARM_XPC25")}, {16, moxierun.Lit("R_ARM_THM_XPC22")}, {17, moxierun.Lit("R_ARM_TLS_DTPMOD32")}, {18, moxierun.Lit("R_ARM_TLS_DTPOFF32")}, {19, moxierun.Lit("R_ARM_TLS_TPOFF32")}, {20, moxierun.Lit("R_ARM_COPY")}, {21, moxierun.Lit("R_ARM_GLOB_DAT")}, {22, moxierun.Lit("R_ARM_JUMP_SLOT")}, {23, moxierun.Lit("R_ARM_RELATIVE")}, {24, moxierun.Lit("R_ARM_GOTOFF")}, {25, moxierun.Lit("R_ARM_GOTPC")}, {26, moxierun.Lit("R_ARM_GOT32")}, {27, moxierun.Lit("R_ARM_PLT32")}, {28, moxierun.Lit("R_ARM_CALL")}, {29, moxierun.Lit("R_ARM_JUMP24")}, {30, moxierun.Lit("R_ARM_THM_JUMP24")}, {31, moxierun.Lit("R_ARM_BASE_ABS")}, {32, moxierun.Lit("R_ARM_ALU_PCREL_7_0")}, {33, moxierun.Lit("R_ARM_ALU_PCREL_15_8")}, {34, moxierun.Lit("R_ARM_ALU_PCREL_23_15")}, {35, moxierun.Lit("R_ARM_LDR_SBREL_11_10_NC")}, {36, moxierun.Lit("R_ARM_ALU_SBREL_19_12_NC")}, {37, moxierun.Lit("R_ARM_ALU_SBREL_27_20_CK")}, {38, moxierun.Lit("R_ARM_TARGET1")}, {39, moxierun.Lit("R_ARM_SBREL31")}, {40, moxierun.Lit("R_ARM_V4BX")}, {41, moxierun.Lit("R_ARM_TARGET2")}, {42, moxierun.Lit("R_ARM_PREL31")}, {43, moxierun.Lit("R_ARM_MOVW_ABS_NC")}, {44, moxierun.Lit("R_ARM_MOVT_ABS")}, {45, moxierun.Lit("R_ARM_MOVW_PREL_NC")}, {46, moxierun.Lit("R_ARM_MOVT_PREL")}, {47, moxierun.Lit("R_ARM_THM_MOVW_ABS_NC")}, {48, moxierun.Lit("R_ARM_THM_MOVT_ABS")}, {49, moxierun.Lit("R_ARM_THM_MOVW_PREL_NC")}, {50, moxierun.Lit("R_ARM_THM_MOVT_PREL")}, {51, moxierun.Lit("R_ARM_THM_JUMP19")}, {52, moxierun.Lit("R_ARM_THM_JUMP6")}, {53, moxierun.Lit("R_ARM_THM_ALU_PREL_11_0")}, {54, moxierun.Lit("R_ARM_THM_PC12")}, {55, moxierun.Lit("R_ARM_ABS32_NOI")}, {56, moxierun.Lit("R_ARM_REL32_NOI")}, {57, moxierun.Lit("R_ARM_ALU_PC_G0_NC")}, {58, moxierun.Lit("R_ARM_ALU_PC_G0")}, {59, moxierun.Lit("R_ARM_ALU_PC_G1_NC")}, {60, moxierun.Lit("R_ARM_ALU_PC_G1")}, {61, moxierun.Lit("R_ARM_ALU_PC_G2")}, {62, moxierun.Lit("R_ARM_LDR_PC_G1")}, {63, moxierun.Lit("R_ARM_LDR_PC_G2")}, {64, moxierun.Lit("R_ARM_LDRS_PC_G0")}, {65, moxierun.Lit("R_ARM_LDRS_PC_G1")}, {66, moxierun.Lit("R_ARM_LDRS_PC_G2")}, {67, moxierun.Lit("R_ARM_LDC_PC_G0")}, {68, moxierun.Lit("R_ARM_LDC_PC_G1")}, {69, moxierun.Lit("R_ARM_LDC_PC_G2")}, {70, moxierun.Lit("R_ARM_ALU_SB_G0_NC")}, {71, moxierun.Lit("R_ARM_ALU_SB_G0")}, {72, moxierun.Lit("R_ARM_ALU_SB_G1_NC")}, {73, moxierun.Lit("R_ARM_ALU_SB_G1")}, {74, moxierun.Lit("R_ARM_ALU_SB_G2")}, {75, moxierun.Lit("R_ARM_LDR_SB_G0")}, {76, moxierun.Lit("R_ARM_LDR_SB_G1")}, {77, moxierun.Lit("R_ARM_LDR_SB_G2")}, {78, moxierun.Lit("R_ARM_LDRS_SB_G0")}, {79, moxierun.Lit("R_ARM_LDRS_SB_G1")}, {80, moxierun.Lit("R_ARM_LDRS_SB_G2")}, {81, moxierun.Lit("R_ARM_LDC_SB_G0")}, {82, moxierun.Lit("R_ARM_LDC_SB_G1")}, {83, moxierun.Lit("R_ARM_LDC_SB_G2")}, {84, moxierun.Lit("R_ARM_MOVW_BREL_NC")}, {85, moxierun.Lit("R_ARM_MOVT_BREL")}, {86, moxierun.Lit("R_ARM_MOVW_BREL")}, {87, moxierun.Lit("R_ARM_THM_MOVW_BREL_NC")}, {88, moxierun.Lit("R_ARM_THM_MOVT_BREL")}, {89, moxierun.Lit("R_ARM_THM_MOVW_BREL")}, {90, moxierun.Lit("R_ARM_TLS_GOTDESC")}, {91, moxierun.Lit("R_ARM_TLS_CALL")}, {92, moxierun.Lit("R_ARM_TLS_DESCSEQ")}, {93, moxierun.Lit("R_ARM_THM_TLS_CALL")}, {94, moxierun.Lit("R_ARM_PLT32_ABS")}, {95, moxierun.Lit("R_ARM_GOT_ABS")}, {96, moxierun.Lit("R_ARM_GOT_PREL")}, {97, moxierun.Lit("R_ARM_GOT_BREL12")}, {98, moxierun.Lit("R_ARM_GOTOFF12")}, {99, moxierun.Lit("R_ARM_GOTRELAX")}, {100, moxierun.Lit("R_ARM_GNU_VTENTRY")}, {101, moxierun.Lit("R_ARM_GNU_VTINHERIT")}, {102, moxierun.Lit("R_ARM_THM_JUMP11")}, {103, moxierun.Lit("R_ARM_THM_JUMP8")}, {104, moxierun.Lit("R_ARM_TLS_GD32")}, {105, moxierun.Lit("R_ARM_TLS_LDM32")}, {106, moxierun.Lit("R_ARM_TLS_LDO32")}, {107, moxierun.Lit("R_ARM_TLS_IE32")}, {108, moxierun.Lit("R_ARM_TLS_LE32")}, {109, moxierun.Lit("R_ARM_TLS_LDO12")}, {110, moxierun.Lit("R_ARM_TLS_LE12")}, {111, moxierun.Lit("R_ARM_TLS_IE12GP")}, {112, moxierun.Lit("R_ARM_PRIVATE_0")}, {113, moxierun.Lit("R_ARM_PRIVATE_1")}, {114, moxierun.Lit("R_ARM_PRIVATE_2")}, {115, moxierun.Lit("R_ARM_PRIVATE_3")}, {116, moxierun.Lit("R_ARM_PRIVATE_4")}, {117, moxierun.Lit("R_ARM_PRIVATE_5")}, {118, moxierun.Lit("R_ARM_PRIVATE_6")}, {119, moxierun.Lit("R_ARM_PRIVATE_7")}, {120, moxierun.Lit("R_ARM_PRIVATE_8")}, {121, moxierun.Lit("R_ARM_PRIVATE_9")}, {122, moxierun.Lit("R_ARM_PRIVATE_10")}, {123, moxierun.Lit("R_ARM_PRIVATE_11")}, {124, moxierun.Lit("R_ARM_PRIVATE_12")}, {125, moxierun.Lit("R_ARM_PRIVATE_13")}, {126, moxierun.Lit("R_ARM_PRIVATE_14")}, {127, moxierun.Lit("R_ARM_PRIVATE_15")}, {128, moxierun.Lit("R_ARM_ME_TOO")}, {129, moxierun.Lit("R_ARM_THM_TLS_DESCSEQ16")}, {130, moxierun.Lit("R_ARM_THM_TLS_DESCSEQ32")}, {131, moxierun.Lit("R_ARM_THM_GOT_BREL12")}, {132, moxierun.Lit("R_ARM_THM_ALU_ABS_G0_NC")}, {133, moxierun.Lit("R_ARM_THM_ALU_ABS_G1_NC")}, {134, moxierun.Lit("R_ARM_THM_ALU_ABS_G2_NC")}, {135, moxierun.Lit("R_ARM_THM_ALU_ABS_G3")}, {160, moxierun.Lit("R_ARM_IRELATIVE")}, {249, moxierun.Lit("R_ARM_RXPC25")}, {250, moxierun.Lit("R_ARM_RSBREL32")}, {251, moxierun.Lit("R_ARM_THM_RPC22")}, {252, moxierun.Lit("R_ARM_RREL32")}, {253, moxierun.Lit("R_ARM_RABS32")}, {254, moxierun.Lit("R_ARM_RPC24")}, {255, moxierun.Lit("R_ARM_RBASE")}}
	_ = rarmStrings
	return string(stringName(uint32(i), rarmStrings, false))
}

func (i R_ARM) GoString() (_r0 []byte) {
	rarmStrings := []intName{{0, moxierun.Lit("R_ARM_NONE")}, {1, moxierun.Lit("R_ARM_PC24")}, {2, moxierun.Lit("R_ARM_ABS32")}, {3, moxierun.Lit("R_ARM_REL32")}, {4, moxierun.Lit("R_ARM_PC13")}, {5, moxierun.Lit("R_ARM_ABS16")}, {6, moxierun.Lit("R_ARM_ABS12")}, {7, moxierun.Lit("R_ARM_THM_ABS5")}, {8, moxierun.Lit("R_ARM_ABS8")}, {9, moxierun.Lit("R_ARM_SBREL32")}, {10, moxierun.Lit("R_ARM_THM_PC22")}, {11, moxierun.Lit("R_ARM_THM_PC8")}, {12, moxierun.Lit("R_ARM_AMP_VCALL9")}, {13, moxierun.Lit("R_ARM_SWI24")}, {14, moxierun.Lit("R_ARM_THM_SWI8")}, {15, moxierun.Lit("R_ARM_XPC25")}, {16, moxierun.Lit("R_ARM_THM_XPC22")}, {17, moxierun.Lit("R_ARM_TLS_DTPMOD32")}, {18, moxierun.Lit("R_ARM_TLS_DTPOFF32")}, {19, moxierun.Lit("R_ARM_TLS_TPOFF32")}, {20, moxierun.Lit("R_ARM_COPY")}, {21, moxierun.Lit("R_ARM_GLOB_DAT")}, {22, moxierun.Lit("R_ARM_JUMP_SLOT")}, {23, moxierun.Lit("R_ARM_RELATIVE")}, {24, moxierun.Lit("R_ARM_GOTOFF")}, {25, moxierun.Lit("R_ARM_GOTPC")}, {26, moxierun.Lit("R_ARM_GOT32")}, {27, moxierun.Lit("R_ARM_PLT32")}, {28, moxierun.Lit("R_ARM_CALL")}, {29, moxierun.Lit("R_ARM_JUMP24")}, {30, moxierun.Lit("R_ARM_THM_JUMP24")}, {31, moxierun.Lit("R_ARM_BASE_ABS")}, {32, moxierun.Lit("R_ARM_ALU_PCREL_7_0")}, {33, moxierun.Lit("R_ARM_ALU_PCREL_15_8")}, {34, moxierun.Lit("R_ARM_ALU_PCREL_23_15")}, {35, moxierun.Lit("R_ARM_LDR_SBREL_11_10_NC")}, {36, moxierun.Lit("R_ARM_ALU_SBREL_19_12_NC")}, {37, moxierun.Lit("R_ARM_ALU_SBREL_27_20_CK")}, {38, moxierun.Lit("R_ARM_TARGET1")}, {39, moxierun.Lit("R_ARM_SBREL31")}, {40, moxierun.Lit("R_ARM_V4BX")}, {41, moxierun.Lit("R_ARM_TARGET2")}, {42, moxierun.Lit("R_ARM_PREL31")}, {43, moxierun.Lit("R_ARM_MOVW_ABS_NC")}, {44, moxierun.Lit("R_ARM_MOVT_ABS")}, {45, moxierun.Lit("R_ARM_MOVW_PREL_NC")}, {46, moxierun.Lit("R_ARM_MOVT_PREL")}, {47, moxierun.Lit("R_ARM_THM_MOVW_ABS_NC")}, {48, moxierun.Lit("R_ARM_THM_MOVT_ABS")}, {49, moxierun.Lit("R_ARM_THM_MOVW_PREL_NC")}, {50, moxierun.Lit("R_ARM_THM_MOVT_PREL")}, {51, moxierun.Lit("R_ARM_THM_JUMP19")}, {52, moxierun.Lit("R_ARM_THM_JUMP6")}, {53, moxierun.Lit("R_ARM_THM_ALU_PREL_11_0")}, {54, moxierun.Lit("R_ARM_THM_PC12")}, {55, moxierun.Lit("R_ARM_ABS32_NOI")}, {56, moxierun.Lit("R_ARM_REL32_NOI")}, {57, moxierun.Lit("R_ARM_ALU_PC_G0_NC")}, {58, moxierun.Lit("R_ARM_ALU_PC_G0")}, {59, moxierun.Lit("R_ARM_ALU_PC_G1_NC")}, {60, moxierun.Lit("R_ARM_ALU_PC_G1")}, {61, moxierun.Lit("R_ARM_ALU_PC_G2")}, {62, moxierun.Lit("R_ARM_LDR_PC_G1")}, {63, moxierun.Lit("R_ARM_LDR_PC_G2")}, {64, moxierun.Lit("R_ARM_LDRS_PC_G0")}, {65, moxierun.Lit("R_ARM_LDRS_PC_G1")}, {66, moxierun.Lit("R_ARM_LDRS_PC_G2")}, {67, moxierun.Lit("R_ARM_LDC_PC_G0")}, {68, moxierun.Lit("R_ARM_LDC_PC_G1")}, {69, moxierun.Lit("R_ARM_LDC_PC_G2")}, {70, moxierun.Lit("R_ARM_ALU_SB_G0_NC")}, {71, moxierun.Lit("R_ARM_ALU_SB_G0")}, {72, moxierun.Lit("R_ARM_ALU_SB_G1_NC")}, {73, moxierun.Lit("R_ARM_ALU_SB_G1")}, {74, moxierun.Lit("R_ARM_ALU_SB_G2")}, {75, moxierun.Lit("R_ARM_LDR_SB_G0")}, {76, moxierun.Lit("R_ARM_LDR_SB_G1")}, {77, moxierun.Lit("R_ARM_LDR_SB_G2")}, {78, moxierun.Lit("R_ARM_LDRS_SB_G0")}, {79, moxierun.Lit("R_ARM_LDRS_SB_G1")}, {80, moxierun.Lit("R_ARM_LDRS_SB_G2")}, {81, moxierun.Lit("R_ARM_LDC_SB_G0")}, {82, moxierun.Lit("R_ARM_LDC_SB_G1")}, {83, moxierun.Lit("R_ARM_LDC_SB_G2")}, {84, moxierun.Lit("R_ARM_MOVW_BREL_NC")}, {85, moxierun.Lit("R_ARM_MOVT_BREL")}, {86, moxierun.Lit("R_ARM_MOVW_BREL")}, {87, moxierun.Lit("R_ARM_THM_MOVW_BREL_NC")}, {88, moxierun.Lit("R_ARM_THM_MOVT_BREL")}, {89, moxierun.Lit("R_ARM_THM_MOVW_BREL")}, {90, moxierun.Lit("R_ARM_TLS_GOTDESC")}, {91, moxierun.Lit("R_ARM_TLS_CALL")}, {92, moxierun.Lit("R_ARM_TLS_DESCSEQ")}, {93, moxierun.Lit("R_ARM_THM_TLS_CALL")}, {94, moxierun.Lit("R_ARM_PLT32_ABS")}, {95, moxierun.Lit("R_ARM_GOT_ABS")}, {96, moxierun.Lit("R_ARM_GOT_PREL")}, {97, moxierun.Lit("R_ARM_GOT_BREL12")}, {98, moxierun.Lit("R_ARM_GOTOFF12")}, {99, moxierun.Lit("R_ARM_GOTRELAX")}, {100, moxierun.Lit("R_ARM_GNU_VTENTRY")}, {101, moxierun.Lit("R_ARM_GNU_VTINHERIT")}, {102, moxierun.Lit("R_ARM_THM_JUMP11")}, {103, moxierun.Lit("R_ARM_THM_JUMP8")}, {104, moxierun.Lit("R_ARM_TLS_GD32")}, {105, moxierun.Lit("R_ARM_TLS_LDM32")}, {106, moxierun.Lit("R_ARM_TLS_LDO32")}, {107, moxierun.Lit("R_ARM_TLS_IE32")}, {108, moxierun.Lit("R_ARM_TLS_LE32")}, {109, moxierun.Lit("R_ARM_TLS_LDO12")}, {110, moxierun.Lit("R_ARM_TLS_LE12")}, {111, moxierun.Lit("R_ARM_TLS_IE12GP")}, {112, moxierun.Lit("R_ARM_PRIVATE_0")}, {113, moxierun.Lit("R_ARM_PRIVATE_1")}, {114, moxierun.Lit("R_ARM_PRIVATE_2")}, {115, moxierun.Lit("R_ARM_PRIVATE_3")}, {116, moxierun.Lit("R_ARM_PRIVATE_4")}, {117, moxierun.Lit("R_ARM_PRIVATE_5")}, {118, moxierun.Lit("R_ARM_PRIVATE_6")}, {119, moxierun.Lit("R_ARM_PRIVATE_7")}, {120, moxierun.Lit("R_ARM_PRIVATE_8")}, {121, moxierun.Lit("R_ARM_PRIVATE_9")}, {122, moxierun.Lit("R_ARM_PRIVATE_10")}, {123, moxierun.Lit("R_ARM_PRIVATE_11")}, {124, moxierun.Lit("R_ARM_PRIVATE_12")}, {125, moxierun.Lit("R_ARM_PRIVATE_13")}, {126, moxierun.Lit("R_ARM_PRIVATE_14")}, {127, moxierun.Lit("R_ARM_PRIVATE_15")}, {128, moxierun.Lit("R_ARM_ME_TOO")}, {129, moxierun.Lit("R_ARM_THM_TLS_DESCSEQ16")}, {130, moxierun.Lit("R_ARM_THM_TLS_DESCSEQ32")}, {131, moxierun.Lit("R_ARM_THM_GOT_BREL12")}, {132, moxierun.Lit("R_ARM_THM_ALU_ABS_G0_NC")}, {133, moxierun.Lit("R_ARM_THM_ALU_ABS_G1_NC")}, {134, moxierun.Lit("R_ARM_THM_ALU_ABS_G2_NC")}, {135, moxierun.Lit("R_ARM_THM_ALU_ABS_G3")}, {160, moxierun.Lit("R_ARM_IRELATIVE")}, {249, moxierun.Lit("R_ARM_RXPC25")}, {250, moxierun.Lit("R_ARM_RSBREL32")}, {251, moxierun.Lit("R_ARM_THM_RPC22")}, {252, moxierun.Lit("R_ARM_RREL32")}, {253, moxierun.Lit("R_ARM_RABS32")}, {254, moxierun.Lit("R_ARM_RPC24")}, {255, moxierun.Lit("R_ARM_RBASE")}}
	_ = rarmStrings
	return []byte(stringName(uint32(i), rarmStrings, true))
}

type R_386 int32

var R_386_NONE R_386 = 0

var R_386_32 R_386 = 1

var R_386_PC32 R_386 = 2

var R_386_GOT32 R_386 = 3

var R_386_PLT32 R_386 = 4

var R_386_COPY R_386 = 5

var R_386_GLOB_DAT R_386 = 6

var R_386_JMP_SLOT R_386 = 7

var R_386_RELATIVE R_386 = 8

var R_386_GOTOFF R_386 = 9

var R_386_GOTPC R_386 = 10

var R_386_32PLT R_386 = 11

var R_386_TLS_TPOFF R_386 = 14

var R_386_TLS_IE R_386 = 15

var R_386_TLS_GOTIE R_386 = 16

var R_386_TLS_LE R_386 = 17

var R_386_TLS_GD R_386 = 18

var R_386_TLS_LDM R_386 = 19

var R_386_16 R_386 = 20

var R_386_PC16 R_386 = 21

var R_386_8 R_386 = 22

var R_386_PC8 R_386 = 23

var R_386_TLS_GD_32 R_386 = 24

var R_386_TLS_GD_PUSH R_386 = 25

var R_386_TLS_GD_CALL R_386 = 26

var R_386_TLS_GD_POP R_386 = 27

var R_386_TLS_LDM_32 R_386 = 28

var R_386_TLS_LDM_PUSH R_386 = 29

var R_386_TLS_LDM_CALL R_386 = 30

var R_386_TLS_LDM_POP R_386 = 31

var R_386_TLS_LDO_32 R_386 = 32

var R_386_TLS_IE_32 R_386 = 33

var R_386_TLS_LE_32 R_386 = 34

var R_386_TLS_DTPMOD32 R_386 = 35

var R_386_TLS_DTPOFF32 R_386 = 36

var R_386_TLS_TPOFF32 R_386 = 37

var R_386_SIZE32 R_386 = 38

var R_386_TLS_GOTDESC R_386 = 39

var R_386_TLS_DESC_CALL R_386 = 40

var R_386_TLS_DESC R_386 = 41

var R_386_IRELATIVE R_386 = 42

var R_386_GOT32X R_386 = 43

func (i R_386) String() (_r0 string) {
	r386Strings := []intName{{0, moxierun.Lit("R_386_NONE")}, {1, moxierun.Lit("R_386_32")}, {2, moxierun.Lit("R_386_PC32")}, {3, moxierun.Lit("R_386_GOT32")}, {4, moxierun.Lit("R_386_PLT32")}, {5, moxierun.Lit("R_386_COPY")}, {6, moxierun.Lit("R_386_GLOB_DAT")}, {7, moxierun.Lit("R_386_JMP_SLOT")}, {8, moxierun.Lit("R_386_RELATIVE")}, {9, moxierun.Lit("R_386_GOTOFF")}, {10, moxierun.Lit("R_386_GOTPC")}, {11, moxierun.Lit("R_386_32PLT")}, {14, moxierun.Lit("R_386_TLS_TPOFF")}, {15, moxierun.Lit("R_386_TLS_IE")}, {16, moxierun.Lit("R_386_TLS_GOTIE")}, {17, moxierun.Lit("R_386_TLS_LE")}, {18, moxierun.Lit("R_386_TLS_GD")}, {19, moxierun.Lit("R_386_TLS_LDM")}, {20, moxierun.Lit("R_386_16")}, {21, moxierun.Lit("R_386_PC16")}, {22, moxierun.Lit("R_386_8")}, {23, moxierun.Lit("R_386_PC8")}, {24, moxierun.Lit("R_386_TLS_GD_32")}, {25, moxierun.Lit("R_386_TLS_GD_PUSH")}, {26, moxierun.Lit("R_386_TLS_GD_CALL")}, {27, moxierun.Lit("R_386_TLS_GD_POP")}, {28, moxierun.Lit("R_386_TLS_LDM_32")}, {29, moxierun.Lit("R_386_TLS_LDM_PUSH")}, {30, moxierun.Lit("R_386_TLS_LDM_CALL")}, {31, moxierun.Lit("R_386_TLS_LDM_POP")}, {32, moxierun.Lit("R_386_TLS_LDO_32")}, {33, moxierun.Lit("R_386_TLS_IE_32")}, {34, moxierun.Lit("R_386_TLS_LE_32")}, {35, moxierun.Lit("R_386_TLS_DTPMOD32")}, {36, moxierun.Lit("R_386_TLS_DTPOFF32")}, {37, moxierun.Lit("R_386_TLS_TPOFF32")}, {38, moxierun.Lit("R_386_SIZE32")}, {39, moxierun.Lit("R_386_TLS_GOTDESC")}, {40, moxierun.Lit("R_386_TLS_DESC_CALL")}, {41, moxierun.Lit("R_386_TLS_DESC")}, {42, moxierun.Lit("R_386_IRELATIVE")}, {43, moxierun.Lit("R_386_GOT32X")}}
	_ = r386Strings
	return string(stringName(uint32(i), r386Strings, false))
}

func (i R_386) GoString() (_r0 []byte) {
	r386Strings := []intName{{0, moxierun.Lit("R_386_NONE")}, {1, moxierun.Lit("R_386_32")}, {2, moxierun.Lit("R_386_PC32")}, {3, moxierun.Lit("R_386_GOT32")}, {4, moxierun.Lit("R_386_PLT32")}, {5, moxierun.Lit("R_386_COPY")}, {6, moxierun.Lit("R_386_GLOB_DAT")}, {7, moxierun.Lit("R_386_JMP_SLOT")}, {8, moxierun.Lit("R_386_RELATIVE")}, {9, moxierun.Lit("R_386_GOTOFF")}, {10, moxierun.Lit("R_386_GOTPC")}, {11, moxierun.Lit("R_386_32PLT")}, {14, moxierun.Lit("R_386_TLS_TPOFF")}, {15, moxierun.Lit("R_386_TLS_IE")}, {16, moxierun.Lit("R_386_TLS_GOTIE")}, {17, moxierun.Lit("R_386_TLS_LE")}, {18, moxierun.Lit("R_386_TLS_GD")}, {19, moxierun.Lit("R_386_TLS_LDM")}, {20, moxierun.Lit("R_386_16")}, {21, moxierun.Lit("R_386_PC16")}, {22, moxierun.Lit("R_386_8")}, {23, moxierun.Lit("R_386_PC8")}, {24, moxierun.Lit("R_386_TLS_GD_32")}, {25, moxierun.Lit("R_386_TLS_GD_PUSH")}, {26, moxierun.Lit("R_386_TLS_GD_CALL")}, {27, moxierun.Lit("R_386_TLS_GD_POP")}, {28, moxierun.Lit("R_386_TLS_LDM_32")}, {29, moxierun.Lit("R_386_TLS_LDM_PUSH")}, {30, moxierun.Lit("R_386_TLS_LDM_CALL")}, {31, moxierun.Lit("R_386_TLS_LDM_POP")}, {32, moxierun.Lit("R_386_TLS_LDO_32")}, {33, moxierun.Lit("R_386_TLS_IE_32")}, {34, moxierun.Lit("R_386_TLS_LE_32")}, {35, moxierun.Lit("R_386_TLS_DTPMOD32")}, {36, moxierun.Lit("R_386_TLS_DTPOFF32")}, {37, moxierun.Lit("R_386_TLS_TPOFF32")}, {38, moxierun.Lit("R_386_SIZE32")}, {39, moxierun.Lit("R_386_TLS_GOTDESC")}, {40, moxierun.Lit("R_386_TLS_DESC_CALL")}, {41, moxierun.Lit("R_386_TLS_DESC")}, {42, moxierun.Lit("R_386_IRELATIVE")}, {43, moxierun.Lit("R_386_GOT32X")}}
	_ = r386Strings
	return []byte(stringName(uint32(i), r386Strings, true))
}

type R_MIPS int32

var R_MIPS_NONE R_MIPS = 0

var R_MIPS_16 R_MIPS = 1

var R_MIPS_32 R_MIPS = 2

var R_MIPS_REL32 R_MIPS = 3

var R_MIPS_26 R_MIPS = 4

var R_MIPS_HI16 R_MIPS = 5

var R_MIPS_LO16 R_MIPS = 6

var R_MIPS_GPREL16 R_MIPS = 7

var R_MIPS_LITERAL R_MIPS = 8

var R_MIPS_GOT16 R_MIPS = 9

var R_MIPS_PC16 R_MIPS = 10

var R_MIPS_CALL16 R_MIPS = 11

var R_MIPS_GPREL32 R_MIPS = 12

var R_MIPS_SHIFT5 R_MIPS = 16

var R_MIPS_SHIFT6 R_MIPS = 17

var R_MIPS_64 R_MIPS = 18

var R_MIPS_GOT_DISP R_MIPS = 19

var R_MIPS_GOT_PAGE R_MIPS = 20

var R_MIPS_GOT_OFST R_MIPS = 21

var R_MIPS_GOT_HI16 R_MIPS = 22

var R_MIPS_GOT_LO16 R_MIPS = 23

var R_MIPS_SUB R_MIPS = 24

var R_MIPS_INSERT_A R_MIPS = 25

var R_MIPS_INSERT_B R_MIPS = 26

var R_MIPS_DELETE R_MIPS = 27

var R_MIPS_HIGHER R_MIPS = 28

var R_MIPS_HIGHEST R_MIPS = 29

var R_MIPS_CALL_HI16 R_MIPS = 30

var R_MIPS_CALL_LO16 R_MIPS = 31

var R_MIPS_SCN_DISP R_MIPS = 32

var R_MIPS_REL16 R_MIPS = 33

var R_MIPS_ADD_IMMEDIATE R_MIPS = 34

var R_MIPS_PJUMP R_MIPS = 35

var R_MIPS_RELGOT R_MIPS = 36

var R_MIPS_JALR R_MIPS = 37

var R_MIPS_TLS_DTPMOD32 R_MIPS = 38

var R_MIPS_TLS_DTPREL32 R_MIPS = 39

var R_MIPS_TLS_DTPMOD64 R_MIPS = 40

var R_MIPS_TLS_DTPREL64 R_MIPS = 41

var R_MIPS_TLS_GD R_MIPS = 42

var R_MIPS_TLS_LDM R_MIPS = 43

var R_MIPS_TLS_DTPREL_HI16 R_MIPS = 44

var R_MIPS_TLS_DTPREL_LO16 R_MIPS = 45

var R_MIPS_TLS_GOTTPREL R_MIPS = 46

var R_MIPS_TLS_TPREL32 R_MIPS = 47

var R_MIPS_TLS_TPREL64 R_MIPS = 48

var R_MIPS_TLS_TPREL_HI16 R_MIPS = 49

var R_MIPS_TLS_TPREL_LO16 R_MIPS = 50

var R_MIPS_PC32 R_MIPS = 248

func (i R_MIPS) String() (_r0 string) {
	rmipsStrings := []intName{{0, moxierun.Lit("R_MIPS_NONE")}, {1, moxierun.Lit("R_MIPS_16")}, {2, moxierun.Lit("R_MIPS_32")}, {3, moxierun.Lit("R_MIPS_REL32")}, {4, moxierun.Lit("R_MIPS_26")}, {5, moxierun.Lit("R_MIPS_HI16")}, {6, moxierun.Lit("R_MIPS_LO16")}, {7, moxierun.Lit("R_MIPS_GPREL16")}, {8, moxierun.Lit("R_MIPS_LITERAL")}, {9, moxierun.Lit("R_MIPS_GOT16")}, {10, moxierun.Lit("R_MIPS_PC16")}, {11, moxierun.Lit("R_MIPS_CALL16")}, {12, moxierun.Lit("R_MIPS_GPREL32")}, {16, moxierun.Lit("R_MIPS_SHIFT5")}, {17, moxierun.Lit("R_MIPS_SHIFT6")}, {18, moxierun.Lit("R_MIPS_64")}, {19, moxierun.Lit("R_MIPS_GOT_DISP")}, {20, moxierun.Lit("R_MIPS_GOT_PAGE")}, {21, moxierun.Lit("R_MIPS_GOT_OFST")}, {22, moxierun.Lit("R_MIPS_GOT_HI16")}, {23, moxierun.Lit("R_MIPS_GOT_LO16")}, {24, moxierun.Lit("R_MIPS_SUB")}, {25, moxierun.Lit("R_MIPS_INSERT_A")}, {26, moxierun.Lit("R_MIPS_INSERT_B")}, {27, moxierun.Lit("R_MIPS_DELETE")}, {28, moxierun.Lit("R_MIPS_HIGHER")}, {29, moxierun.Lit("R_MIPS_HIGHEST")}, {30, moxierun.Lit("R_MIPS_CALL_HI16")}, {31, moxierun.Lit("R_MIPS_CALL_LO16")}, {32, moxierun.Lit("R_MIPS_SCN_DISP")}, {33, moxierun.Lit("R_MIPS_REL16")}, {34, moxierun.Lit("R_MIPS_ADD_IMMEDIATE")}, {35, moxierun.Lit("R_MIPS_PJUMP")}, {36, moxierun.Lit("R_MIPS_RELGOT")}, {37, moxierun.Lit("R_MIPS_JALR")}, {38, moxierun.Lit("R_MIPS_TLS_DTPMOD32")}, {39, moxierun.Lit("R_MIPS_TLS_DTPREL32")}, {40, moxierun.Lit("R_MIPS_TLS_DTPMOD64")}, {41, moxierun.Lit("R_MIPS_TLS_DTPREL64")}, {42, moxierun.Lit("R_MIPS_TLS_GD")}, {43, moxierun.Lit("R_MIPS_TLS_LDM")}, {44, moxierun.Lit("R_MIPS_TLS_DTPREL_HI16")}, {45, moxierun.Lit("R_MIPS_TLS_DTPREL_LO16")}, {46, moxierun.Lit("R_MIPS_TLS_GOTTPREL")}, {47, moxierun.Lit("R_MIPS_TLS_TPREL32")}, {48, moxierun.Lit("R_MIPS_TLS_TPREL64")}, {49, moxierun.Lit("R_MIPS_TLS_TPREL_HI16")}, {50, moxierun.Lit("R_MIPS_TLS_TPREL_LO16")}, {248, moxierun.Lit("R_MIPS_PC32")}}
	_ = rmipsStrings
	return string(stringName(uint32(i), rmipsStrings, false))
}

func (i R_MIPS) GoString() (_r0 []byte) {
	rmipsStrings := []intName{{0, moxierun.Lit("R_MIPS_NONE")}, {1, moxierun.Lit("R_MIPS_16")}, {2, moxierun.Lit("R_MIPS_32")}, {3, moxierun.Lit("R_MIPS_REL32")}, {4, moxierun.Lit("R_MIPS_26")}, {5, moxierun.Lit("R_MIPS_HI16")}, {6, moxierun.Lit("R_MIPS_LO16")}, {7, moxierun.Lit("R_MIPS_GPREL16")}, {8, moxierun.Lit("R_MIPS_LITERAL")}, {9, moxierun.Lit("R_MIPS_GOT16")}, {10, moxierun.Lit("R_MIPS_PC16")}, {11, moxierun.Lit("R_MIPS_CALL16")}, {12, moxierun.Lit("R_MIPS_GPREL32")}, {16, moxierun.Lit("R_MIPS_SHIFT5")}, {17, moxierun.Lit("R_MIPS_SHIFT6")}, {18, moxierun.Lit("R_MIPS_64")}, {19, moxierun.Lit("R_MIPS_GOT_DISP")}, {20, moxierun.Lit("R_MIPS_GOT_PAGE")}, {21, moxierun.Lit("R_MIPS_GOT_OFST")}, {22, moxierun.Lit("R_MIPS_GOT_HI16")}, {23, moxierun.Lit("R_MIPS_GOT_LO16")}, {24, moxierun.Lit("R_MIPS_SUB")}, {25, moxierun.Lit("R_MIPS_INSERT_A")}, {26, moxierun.Lit("R_MIPS_INSERT_B")}, {27, moxierun.Lit("R_MIPS_DELETE")}, {28, moxierun.Lit("R_MIPS_HIGHER")}, {29, moxierun.Lit("R_MIPS_HIGHEST")}, {30, moxierun.Lit("R_MIPS_CALL_HI16")}, {31, moxierun.Lit("R_MIPS_CALL_LO16")}, {32, moxierun.Lit("R_MIPS_SCN_DISP")}, {33, moxierun.Lit("R_MIPS_REL16")}, {34, moxierun.Lit("R_MIPS_ADD_IMMEDIATE")}, {35, moxierun.Lit("R_MIPS_PJUMP")}, {36, moxierun.Lit("R_MIPS_RELGOT")}, {37, moxierun.Lit("R_MIPS_JALR")}, {38, moxierun.Lit("R_MIPS_TLS_DTPMOD32")}, {39, moxierun.Lit("R_MIPS_TLS_DTPREL32")}, {40, moxierun.Lit("R_MIPS_TLS_DTPMOD64")}, {41, moxierun.Lit("R_MIPS_TLS_DTPREL64")}, {42, moxierun.Lit("R_MIPS_TLS_GD")}, {43, moxierun.Lit("R_MIPS_TLS_LDM")}, {44, moxierun.Lit("R_MIPS_TLS_DTPREL_HI16")}, {45, moxierun.Lit("R_MIPS_TLS_DTPREL_LO16")}, {46, moxierun.Lit("R_MIPS_TLS_GOTTPREL")}, {47, moxierun.Lit("R_MIPS_TLS_TPREL32")}, {48, moxierun.Lit("R_MIPS_TLS_TPREL64")}, {49, moxierun.Lit("R_MIPS_TLS_TPREL_HI16")}, {50, moxierun.Lit("R_MIPS_TLS_TPREL_LO16")}, {248, moxierun.Lit("R_MIPS_PC32")}}
	_ = rmipsStrings
	return []byte(stringName(uint32(i), rmipsStrings, true))
}

type R_LARCH int32

var R_LARCH_NONE R_LARCH = 0

var R_LARCH_32 R_LARCH = 1

var R_LARCH_64 R_LARCH = 2

var R_LARCH_RELATIVE R_LARCH = 3

var R_LARCH_COPY R_LARCH = 4

var R_LARCH_JUMP_SLOT R_LARCH = 5

var R_LARCH_TLS_DTPMOD32 R_LARCH = 6

var R_LARCH_TLS_DTPMOD64 R_LARCH = 7

var R_LARCH_TLS_DTPREL32 R_LARCH = 8

var R_LARCH_TLS_DTPREL64 R_LARCH = 9

var R_LARCH_TLS_TPREL32 R_LARCH = 10

var R_LARCH_TLS_TPREL64 R_LARCH = 11

var R_LARCH_IRELATIVE R_LARCH = 12

var R_LARCH_MARK_LA R_LARCH = 20

var R_LARCH_MARK_PCREL R_LARCH = 21

var R_LARCH_SOP_PUSH_PCREL R_LARCH = 22

var R_LARCH_SOP_PUSH_ABSOLUTE R_LARCH = 23

var R_LARCH_SOP_PUSH_DUP R_LARCH = 24

var R_LARCH_SOP_PUSH_GPREL R_LARCH = 25

var R_LARCH_SOP_PUSH_TLS_TPREL R_LARCH = 26

var R_LARCH_SOP_PUSH_TLS_GOT R_LARCH = 27

var R_LARCH_SOP_PUSH_TLS_GD R_LARCH = 28

var R_LARCH_SOP_PUSH_PLT_PCREL R_LARCH = 29

var R_LARCH_SOP_ASSERT R_LARCH = 30

var R_LARCH_SOP_NOT R_LARCH = 31

var R_LARCH_SOP_SUB R_LARCH = 32

var R_LARCH_SOP_SL R_LARCH = 33

var R_LARCH_SOP_SR R_LARCH = 34

var R_LARCH_SOP_ADD R_LARCH = 35

var R_LARCH_SOP_AND R_LARCH = 36

var R_LARCH_SOP_IF_ELSE R_LARCH = 37

var R_LARCH_SOP_POP_32_S_10_5 R_LARCH = 38

var R_LARCH_SOP_POP_32_U_10_12 R_LARCH = 39

var R_LARCH_SOP_POP_32_S_10_12 R_LARCH = 40

var R_LARCH_SOP_POP_32_S_10_16 R_LARCH = 41

var R_LARCH_SOP_POP_32_S_10_16_S2 R_LARCH = 42

var R_LARCH_SOP_POP_32_S_5_20 R_LARCH = 43

var R_LARCH_SOP_POP_32_S_0_5_10_16_S2 R_LARCH = 44

var R_LARCH_SOP_POP_32_S_0_10_10_16_S2 R_LARCH = 45

var R_LARCH_SOP_POP_32_U R_LARCH = 46

var R_LARCH_ADD8 R_LARCH = 47

var R_LARCH_ADD16 R_LARCH = 48

var R_LARCH_ADD24 R_LARCH = 49

var R_LARCH_ADD32 R_LARCH = 50

var R_LARCH_ADD64 R_LARCH = 51

var R_LARCH_SUB8 R_LARCH = 52

var R_LARCH_SUB16 R_LARCH = 53

var R_LARCH_SUB24 R_LARCH = 54

var R_LARCH_SUB32 R_LARCH = 55

var R_LARCH_SUB64 R_LARCH = 56

var R_LARCH_GNU_VTINHERIT R_LARCH = 57

var R_LARCH_GNU_VTENTRY R_LARCH = 58

var R_LARCH_B16 R_LARCH = 64

var R_LARCH_B21 R_LARCH = 65

var R_LARCH_B26 R_LARCH = 66

var R_LARCH_ABS_HI20 R_LARCH = 67

var R_LARCH_ABS_LO12 R_LARCH = 68

var R_LARCH_ABS64_LO20 R_LARCH = 69

var R_LARCH_ABS64_HI12 R_LARCH = 70

var R_LARCH_PCALA_HI20 R_LARCH = 71

var R_LARCH_PCALA_LO12 R_LARCH = 72

var R_LARCH_PCALA64_LO20 R_LARCH = 73

var R_LARCH_PCALA64_HI12 R_LARCH = 74

var R_LARCH_GOT_PC_HI20 R_LARCH = 75

var R_LARCH_GOT_PC_LO12 R_LARCH = 76

var R_LARCH_GOT64_PC_LO20 R_LARCH = 77

var R_LARCH_GOT64_PC_HI12 R_LARCH = 78

var R_LARCH_GOT_HI20 R_LARCH = 79

var R_LARCH_GOT_LO12 R_LARCH = 80

var R_LARCH_GOT64_LO20 R_LARCH = 81

var R_LARCH_GOT64_HI12 R_LARCH = 82

var R_LARCH_TLS_LE_HI20 R_LARCH = 83

var R_LARCH_TLS_LE_LO12 R_LARCH = 84

var R_LARCH_TLS_LE64_LO20 R_LARCH = 85

var R_LARCH_TLS_LE64_HI12 R_LARCH = 86

var R_LARCH_TLS_IE_PC_HI20 R_LARCH = 87

var R_LARCH_TLS_IE_PC_LO12 R_LARCH = 88

var R_LARCH_TLS_IE64_PC_LO20 R_LARCH = 89

var R_LARCH_TLS_IE64_PC_HI12 R_LARCH = 90

var R_LARCH_TLS_IE_HI20 R_LARCH = 91

var R_LARCH_TLS_IE_LO12 R_LARCH = 92

var R_LARCH_TLS_IE64_LO20 R_LARCH = 93

var R_LARCH_TLS_IE64_HI12 R_LARCH = 94

var R_LARCH_TLS_LD_PC_HI20 R_LARCH = 95

var R_LARCH_TLS_LD_HI20 R_LARCH = 96

var R_LARCH_TLS_GD_PC_HI20 R_LARCH = 97

var R_LARCH_TLS_GD_HI20 R_LARCH = 98

var R_LARCH_32_PCREL R_LARCH = 99

var R_LARCH_RELAX R_LARCH = 100

var R_LARCH_DELETE R_LARCH = 101

var R_LARCH_ALIGN R_LARCH = 102

var R_LARCH_PCREL20_S2 R_LARCH = 103

var R_LARCH_CFA R_LARCH = 104

var R_LARCH_ADD6 R_LARCH = 105

var R_LARCH_SUB6 R_LARCH = 106

var R_LARCH_ADD_ULEB128 R_LARCH = 107

var R_LARCH_SUB_ULEB128 R_LARCH = 108

var R_LARCH_64_PCREL R_LARCH = 109

func (i R_LARCH) String() (_r0 string) {
	rlarchStrings := []intName{{0, moxierun.Lit("R_LARCH_NONE")}, {1, moxierun.Lit("R_LARCH_32")}, {2, moxierun.Lit("R_LARCH_64")}, {3, moxierun.Lit("R_LARCH_RELATIVE")}, {4, moxierun.Lit("R_LARCH_COPY")}, {5, moxierun.Lit("R_LARCH_JUMP_SLOT")}, {6, moxierun.Lit("R_LARCH_TLS_DTPMOD32")}, {7, moxierun.Lit("R_LARCH_TLS_DTPMOD64")}, {8, moxierun.Lit("R_LARCH_TLS_DTPREL32")}, {9, moxierun.Lit("R_LARCH_TLS_DTPREL64")}, {10, moxierun.Lit("R_LARCH_TLS_TPREL32")}, {11, moxierun.Lit("R_LARCH_TLS_TPREL64")}, {12, moxierun.Lit("R_LARCH_IRELATIVE")}, {20, moxierun.Lit("R_LARCH_MARK_LA")}, {21, moxierun.Lit("R_LARCH_MARK_PCREL")}, {22, moxierun.Lit("R_LARCH_SOP_PUSH_PCREL")}, {23, moxierun.Lit("R_LARCH_SOP_PUSH_ABSOLUTE")}, {24, moxierun.Lit("R_LARCH_SOP_PUSH_DUP")}, {25, moxierun.Lit("R_LARCH_SOP_PUSH_GPREL")}, {26, moxierun.Lit("R_LARCH_SOP_PUSH_TLS_TPREL")}, {27, moxierun.Lit("R_LARCH_SOP_PUSH_TLS_GOT")}, {28, moxierun.Lit("R_LARCH_SOP_PUSH_TLS_GD")}, {29, moxierun.Lit("R_LARCH_SOP_PUSH_PLT_PCREL")}, {30, moxierun.Lit("R_LARCH_SOP_ASSERT")}, {31, moxierun.Lit("R_LARCH_SOP_NOT")}, {32, moxierun.Lit("R_LARCH_SOP_SUB")}, {33, moxierun.Lit("R_LARCH_SOP_SL")}, {34, moxierun.Lit("R_LARCH_SOP_SR")}, {35, moxierun.Lit("R_LARCH_SOP_ADD")}, {36, moxierun.Lit("R_LARCH_SOP_AND")}, {37, moxierun.Lit("R_LARCH_SOP_IF_ELSE")}, {38, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_5")}, {39, moxierun.Lit("R_LARCH_SOP_POP_32_U_10_12")}, {40, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_12")}, {41, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_16")}, {42, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_16_S2")}, {43, moxierun.Lit("R_LARCH_SOP_POP_32_S_5_20")}, {44, moxierun.Lit("R_LARCH_SOP_POP_32_S_0_5_10_16_S2")}, {45, moxierun.Lit("R_LARCH_SOP_POP_32_S_0_10_10_16_S2")}, {46, moxierun.Lit("R_LARCH_SOP_POP_32_U")}, {47, moxierun.Lit("R_LARCH_ADD8")}, {48, moxierun.Lit("R_LARCH_ADD16")}, {49, moxierun.Lit("R_LARCH_ADD24")}, {50, moxierun.Lit("R_LARCH_ADD32")}, {51, moxierun.Lit("R_LARCH_ADD64")}, {52, moxierun.Lit("R_LARCH_SUB8")}, {53, moxierun.Lit("R_LARCH_SUB16")}, {54, moxierun.Lit("R_LARCH_SUB24")}, {55, moxierun.Lit("R_LARCH_SUB32")}, {56, moxierun.Lit("R_LARCH_SUB64")}, {57, moxierun.Lit("R_LARCH_GNU_VTINHERIT")}, {58, moxierun.Lit("R_LARCH_GNU_VTENTRY")}, {64, moxierun.Lit("R_LARCH_B16")}, {65, moxierun.Lit("R_LARCH_B21")}, {66, moxierun.Lit("R_LARCH_B26")}, {67, moxierun.Lit("R_LARCH_ABS_HI20")}, {68, moxierun.Lit("R_LARCH_ABS_LO12")}, {69, moxierun.Lit("R_LARCH_ABS64_LO20")}, {70, moxierun.Lit("R_LARCH_ABS64_HI12")}, {71, moxierun.Lit("R_LARCH_PCALA_HI20")}, {72, moxierun.Lit("R_LARCH_PCALA_LO12")}, {73, moxierun.Lit("R_LARCH_PCALA64_LO20")}, {74, moxierun.Lit("R_LARCH_PCALA64_HI12")}, {75, moxierun.Lit("R_LARCH_GOT_PC_HI20")}, {76, moxierun.Lit("R_LARCH_GOT_PC_LO12")}, {77, moxierun.Lit("R_LARCH_GOT64_PC_LO20")}, {78, moxierun.Lit("R_LARCH_GOT64_PC_HI12")}, {79, moxierun.Lit("R_LARCH_GOT_HI20")}, {80, moxierun.Lit("R_LARCH_GOT_LO12")}, {81, moxierun.Lit("R_LARCH_GOT64_LO20")}, {82, moxierun.Lit("R_LARCH_GOT64_HI12")}, {83, moxierun.Lit("R_LARCH_TLS_LE_HI20")}, {84, moxierun.Lit("R_LARCH_TLS_LE_LO12")}, {85, moxierun.Lit("R_LARCH_TLS_LE64_LO20")}, {86, moxierun.Lit("R_LARCH_TLS_LE64_HI12")}, {87, moxierun.Lit("R_LARCH_TLS_IE_PC_HI20")}, {88, moxierun.Lit("R_LARCH_TLS_IE_PC_LO12")}, {89, moxierun.Lit("R_LARCH_TLS_IE64_PC_LO20")}, {90, moxierun.Lit("R_LARCH_TLS_IE64_PC_HI12")}, {91, moxierun.Lit("R_LARCH_TLS_IE_HI20")}, {92, moxierun.Lit("R_LARCH_TLS_IE_LO12")}, {93, moxierun.Lit("R_LARCH_TLS_IE64_LO20")}, {94, moxierun.Lit("R_LARCH_TLS_IE64_HI12")}, {95, moxierun.Lit("R_LARCH_TLS_LD_PC_HI20")}, {96, moxierun.Lit("R_LARCH_TLS_LD_HI20")}, {97, moxierun.Lit("R_LARCH_TLS_GD_PC_HI20")}, {98, moxierun.Lit("R_LARCH_TLS_GD_HI20")}, {99, moxierun.Lit("R_LARCH_32_PCREL")}, {100, moxierun.Lit("R_LARCH_RELAX")}, {101, moxierun.Lit("R_LARCH_DELETE")}, {102, moxierun.Lit("R_LARCH_ALIGN")}, {103, moxierun.Lit("R_LARCH_PCREL20_S2")}, {104, moxierun.Lit("R_LARCH_CFA")}, {105, moxierun.Lit("R_LARCH_ADD6")}, {106, moxierun.Lit("R_LARCH_SUB6")}, {107, moxierun.Lit("R_LARCH_ADD_ULEB128")}, {108, moxierun.Lit("R_LARCH_SUB_ULEB128")}, {109, moxierun.Lit("R_LARCH_64_PCREL")}}
	_ = rlarchStrings
	return string(stringName(uint32(i), rlarchStrings, false))
}

func (i R_LARCH) GoString() (_r0 []byte) {
	rlarchStrings := []intName{{0, moxierun.Lit("R_LARCH_NONE")}, {1, moxierun.Lit("R_LARCH_32")}, {2, moxierun.Lit("R_LARCH_64")}, {3, moxierun.Lit("R_LARCH_RELATIVE")}, {4, moxierun.Lit("R_LARCH_COPY")}, {5, moxierun.Lit("R_LARCH_JUMP_SLOT")}, {6, moxierun.Lit("R_LARCH_TLS_DTPMOD32")}, {7, moxierun.Lit("R_LARCH_TLS_DTPMOD64")}, {8, moxierun.Lit("R_LARCH_TLS_DTPREL32")}, {9, moxierun.Lit("R_LARCH_TLS_DTPREL64")}, {10, moxierun.Lit("R_LARCH_TLS_TPREL32")}, {11, moxierun.Lit("R_LARCH_TLS_TPREL64")}, {12, moxierun.Lit("R_LARCH_IRELATIVE")}, {20, moxierun.Lit("R_LARCH_MARK_LA")}, {21, moxierun.Lit("R_LARCH_MARK_PCREL")}, {22, moxierun.Lit("R_LARCH_SOP_PUSH_PCREL")}, {23, moxierun.Lit("R_LARCH_SOP_PUSH_ABSOLUTE")}, {24, moxierun.Lit("R_LARCH_SOP_PUSH_DUP")}, {25, moxierun.Lit("R_LARCH_SOP_PUSH_GPREL")}, {26, moxierun.Lit("R_LARCH_SOP_PUSH_TLS_TPREL")}, {27, moxierun.Lit("R_LARCH_SOP_PUSH_TLS_GOT")}, {28, moxierun.Lit("R_LARCH_SOP_PUSH_TLS_GD")}, {29, moxierun.Lit("R_LARCH_SOP_PUSH_PLT_PCREL")}, {30, moxierun.Lit("R_LARCH_SOP_ASSERT")}, {31, moxierun.Lit("R_LARCH_SOP_NOT")}, {32, moxierun.Lit("R_LARCH_SOP_SUB")}, {33, moxierun.Lit("R_LARCH_SOP_SL")}, {34, moxierun.Lit("R_LARCH_SOP_SR")}, {35, moxierun.Lit("R_LARCH_SOP_ADD")}, {36, moxierun.Lit("R_LARCH_SOP_AND")}, {37, moxierun.Lit("R_LARCH_SOP_IF_ELSE")}, {38, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_5")}, {39, moxierun.Lit("R_LARCH_SOP_POP_32_U_10_12")}, {40, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_12")}, {41, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_16")}, {42, moxierun.Lit("R_LARCH_SOP_POP_32_S_10_16_S2")}, {43, moxierun.Lit("R_LARCH_SOP_POP_32_S_5_20")}, {44, moxierun.Lit("R_LARCH_SOP_POP_32_S_0_5_10_16_S2")}, {45, moxierun.Lit("R_LARCH_SOP_POP_32_S_0_10_10_16_S2")}, {46, moxierun.Lit("R_LARCH_SOP_POP_32_U")}, {47, moxierun.Lit("R_LARCH_ADD8")}, {48, moxierun.Lit("R_LARCH_ADD16")}, {49, moxierun.Lit("R_LARCH_ADD24")}, {50, moxierun.Lit("R_LARCH_ADD32")}, {51, moxierun.Lit("R_LARCH_ADD64")}, {52, moxierun.Lit("R_LARCH_SUB8")}, {53, moxierun.Lit("R_LARCH_SUB16")}, {54, moxierun.Lit("R_LARCH_SUB24")}, {55, moxierun.Lit("R_LARCH_SUB32")}, {56, moxierun.Lit("R_LARCH_SUB64")}, {57, moxierun.Lit("R_LARCH_GNU_VTINHERIT")}, {58, moxierun.Lit("R_LARCH_GNU_VTENTRY")}, {64, moxierun.Lit("R_LARCH_B16")}, {65, moxierun.Lit("R_LARCH_B21")}, {66, moxierun.Lit("R_LARCH_B26")}, {67, moxierun.Lit("R_LARCH_ABS_HI20")}, {68, moxierun.Lit("R_LARCH_ABS_LO12")}, {69, moxierun.Lit("R_LARCH_ABS64_LO20")}, {70, moxierun.Lit("R_LARCH_ABS64_HI12")}, {71, moxierun.Lit("R_LARCH_PCALA_HI20")}, {72, moxierun.Lit("R_LARCH_PCALA_LO12")}, {73, moxierun.Lit("R_LARCH_PCALA64_LO20")}, {74, moxierun.Lit("R_LARCH_PCALA64_HI12")}, {75, moxierun.Lit("R_LARCH_GOT_PC_HI20")}, {76, moxierun.Lit("R_LARCH_GOT_PC_LO12")}, {77, moxierun.Lit("R_LARCH_GOT64_PC_LO20")}, {78, moxierun.Lit("R_LARCH_GOT64_PC_HI12")}, {79, moxierun.Lit("R_LARCH_GOT_HI20")}, {80, moxierun.Lit("R_LARCH_GOT_LO12")}, {81, moxierun.Lit("R_LARCH_GOT64_LO20")}, {82, moxierun.Lit("R_LARCH_GOT64_HI12")}, {83, moxierun.Lit("R_LARCH_TLS_LE_HI20")}, {84, moxierun.Lit("R_LARCH_TLS_LE_LO12")}, {85, moxierun.Lit("R_LARCH_TLS_LE64_LO20")}, {86, moxierun.Lit("R_LARCH_TLS_LE64_HI12")}, {87, moxierun.Lit("R_LARCH_TLS_IE_PC_HI20")}, {88, moxierun.Lit("R_LARCH_TLS_IE_PC_LO12")}, {89, moxierun.Lit("R_LARCH_TLS_IE64_PC_LO20")}, {90, moxierun.Lit("R_LARCH_TLS_IE64_PC_HI12")}, {91, moxierun.Lit("R_LARCH_TLS_IE_HI20")}, {92, moxierun.Lit("R_LARCH_TLS_IE_LO12")}, {93, moxierun.Lit("R_LARCH_TLS_IE64_LO20")}, {94, moxierun.Lit("R_LARCH_TLS_IE64_HI12")}, {95, moxierun.Lit("R_LARCH_TLS_LD_PC_HI20")}, {96, moxierun.Lit("R_LARCH_TLS_LD_HI20")}, {97, moxierun.Lit("R_LARCH_TLS_GD_PC_HI20")}, {98, moxierun.Lit("R_LARCH_TLS_GD_HI20")}, {99, moxierun.Lit("R_LARCH_32_PCREL")}, {100, moxierun.Lit("R_LARCH_RELAX")}, {101, moxierun.Lit("R_LARCH_DELETE")}, {102, moxierun.Lit("R_LARCH_ALIGN")}, {103, moxierun.Lit("R_LARCH_PCREL20_S2")}, {104, moxierun.Lit("R_LARCH_CFA")}, {105, moxierun.Lit("R_LARCH_ADD6")}, {106, moxierun.Lit("R_LARCH_SUB6")}, {107, moxierun.Lit("R_LARCH_ADD_ULEB128")}, {108, moxierun.Lit("R_LARCH_SUB_ULEB128")}, {109, moxierun.Lit("R_LARCH_64_PCREL")}}
	_ = rlarchStrings
	return []byte(stringName(uint32(i), rlarchStrings, true))
}

type R_PPC int32

var R_PPC_NONE R_PPC = 0

var R_PPC_ADDR32 R_PPC = 1

var R_PPC_ADDR24 R_PPC = 2

var R_PPC_ADDR16 R_PPC = 3

var R_PPC_ADDR16_LO R_PPC = 4

var R_PPC_ADDR16_HI R_PPC = 5

var R_PPC_ADDR16_HA R_PPC = 6

var R_PPC_ADDR14 R_PPC = 7

var R_PPC_ADDR14_BRTAKEN R_PPC = 8

var R_PPC_ADDR14_BRNTAKEN R_PPC = 9

var R_PPC_REL24 R_PPC = 10

var R_PPC_REL14 R_PPC = 11

var R_PPC_REL14_BRTAKEN R_PPC = 12

var R_PPC_REL14_BRNTAKEN R_PPC = 13

var R_PPC_GOT16 R_PPC = 14

var R_PPC_GOT16_LO R_PPC = 15

var R_PPC_GOT16_HI R_PPC = 16

var R_PPC_GOT16_HA R_PPC = 17

var R_PPC_PLTREL24 R_PPC = 18

var R_PPC_COPY R_PPC = 19

var R_PPC_GLOB_DAT R_PPC = 20

var R_PPC_JMP_SLOT R_PPC = 21

var R_PPC_RELATIVE R_PPC = 22

var R_PPC_LOCAL24PC R_PPC = 23

var R_PPC_UADDR32 R_PPC = 24

var R_PPC_UADDR16 R_PPC = 25

var R_PPC_REL32 R_PPC = 26

var R_PPC_PLT32 R_PPC = 27

var R_PPC_PLTREL32 R_PPC = 28

var R_PPC_PLT16_LO R_PPC = 29

var R_PPC_PLT16_HI R_PPC = 30

var R_PPC_PLT16_HA R_PPC = 31

var R_PPC_SDAREL16 R_PPC = 32

var R_PPC_SECTOFF R_PPC = 33

var R_PPC_SECTOFF_LO R_PPC = 34

var R_PPC_SECTOFF_HI R_PPC = 35

var R_PPC_SECTOFF_HA R_PPC = 36

var R_PPC_TLS R_PPC = 67

var R_PPC_DTPMOD32 R_PPC = 68

var R_PPC_TPREL16 R_PPC = 69

var R_PPC_TPREL16_LO R_PPC = 70

var R_PPC_TPREL16_HI R_PPC = 71

var R_PPC_TPREL16_HA R_PPC = 72

var R_PPC_TPREL32 R_PPC = 73

var R_PPC_DTPREL16 R_PPC = 74

var R_PPC_DTPREL16_LO R_PPC = 75

var R_PPC_DTPREL16_HI R_PPC = 76

var R_PPC_DTPREL16_HA R_PPC = 77

var R_PPC_DTPREL32 R_PPC = 78

var R_PPC_GOT_TLSGD16 R_PPC = 79

var R_PPC_GOT_TLSGD16_LO R_PPC = 80

var R_PPC_GOT_TLSGD16_HI R_PPC = 81

var R_PPC_GOT_TLSGD16_HA R_PPC = 82

var R_PPC_GOT_TLSLD16 R_PPC = 83

var R_PPC_GOT_TLSLD16_LO R_PPC = 84

var R_PPC_GOT_TLSLD16_HI R_PPC = 85

var R_PPC_GOT_TLSLD16_HA R_PPC = 86

var R_PPC_GOT_TPREL16 R_PPC = 87

var R_PPC_GOT_TPREL16_LO R_PPC = 88

var R_PPC_GOT_TPREL16_HI R_PPC = 89

var R_PPC_GOT_TPREL16_HA R_PPC = 90

var R_PPC_EMB_NADDR32 R_PPC = 101

var R_PPC_EMB_NADDR16 R_PPC = 102

var R_PPC_EMB_NADDR16_LO R_PPC = 103

var R_PPC_EMB_NADDR16_HI R_PPC = 104

var R_PPC_EMB_NADDR16_HA R_PPC = 105

var R_PPC_EMB_SDAI16 R_PPC = 106

var R_PPC_EMB_SDA2I16 R_PPC = 107

var R_PPC_EMB_SDA2REL R_PPC = 108

var R_PPC_EMB_SDA21 R_PPC = 109

var R_PPC_EMB_MRKREF R_PPC = 110

var R_PPC_EMB_RELSEC16 R_PPC = 111

var R_PPC_EMB_RELST_LO R_PPC = 112

var R_PPC_EMB_RELST_HI R_PPC = 113

var R_PPC_EMB_RELST_HA R_PPC = 114

var R_PPC_EMB_BIT_FLD R_PPC = 115

var R_PPC_EMB_RELSDA R_PPC = 116

func (i R_PPC) String() (_r0 string) {
	rppcStrings := []intName{{0, moxierun.Lit("R_PPC_NONE")}, {1, moxierun.Lit("R_PPC_ADDR32")}, {2, moxierun.Lit("R_PPC_ADDR24")}, {3, moxierun.Lit("R_PPC_ADDR16")}, {4, moxierun.Lit("R_PPC_ADDR16_LO")}, {5, moxierun.Lit("R_PPC_ADDR16_HI")}, {6, moxierun.Lit("R_PPC_ADDR16_HA")}, {7, moxierun.Lit("R_PPC_ADDR14")}, {8, moxierun.Lit("R_PPC_ADDR14_BRTAKEN")}, {9, moxierun.Lit("R_PPC_ADDR14_BRNTAKEN")}, {10, moxierun.Lit("R_PPC_REL24")}, {11, moxierun.Lit("R_PPC_REL14")}, {12, moxierun.Lit("R_PPC_REL14_BRTAKEN")}, {13, moxierun.Lit("R_PPC_REL14_BRNTAKEN")}, {14, moxierun.Lit("R_PPC_GOT16")}, {15, moxierun.Lit("R_PPC_GOT16_LO")}, {16, moxierun.Lit("R_PPC_GOT16_HI")}, {17, moxierun.Lit("R_PPC_GOT16_HA")}, {18, moxierun.Lit("R_PPC_PLTREL24")}, {19, moxierun.Lit("R_PPC_COPY")}, {20, moxierun.Lit("R_PPC_GLOB_DAT")}, {21, moxierun.Lit("R_PPC_JMP_SLOT")}, {22, moxierun.Lit("R_PPC_RELATIVE")}, {23, moxierun.Lit("R_PPC_LOCAL24PC")}, {24, moxierun.Lit("R_PPC_UADDR32")}, {25, moxierun.Lit("R_PPC_UADDR16")}, {26, moxierun.Lit("R_PPC_REL32")}, {27, moxierun.Lit("R_PPC_PLT32")}, {28, moxierun.Lit("R_PPC_PLTREL32")}, {29, moxierun.Lit("R_PPC_PLT16_LO")}, {30, moxierun.Lit("R_PPC_PLT16_HI")}, {31, moxierun.Lit("R_PPC_PLT16_HA")}, {32, moxierun.Lit("R_PPC_SDAREL16")}, {33, moxierun.Lit("R_PPC_SECTOFF")}, {34, moxierun.Lit("R_PPC_SECTOFF_LO")}, {35, moxierun.Lit("R_PPC_SECTOFF_HI")}, {36, moxierun.Lit("R_PPC_SECTOFF_HA")}, {67, moxierun.Lit("R_PPC_TLS")}, {68, moxierun.Lit("R_PPC_DTPMOD32")}, {69, moxierun.Lit("R_PPC_TPREL16")}, {70, moxierun.Lit("R_PPC_TPREL16_LO")}, {71, moxierun.Lit("R_PPC_TPREL16_HI")}, {72, moxierun.Lit("R_PPC_TPREL16_HA")}, {73, moxierun.Lit("R_PPC_TPREL32")}, {74, moxierun.Lit("R_PPC_DTPREL16")}, {75, moxierun.Lit("R_PPC_DTPREL16_LO")}, {76, moxierun.Lit("R_PPC_DTPREL16_HI")}, {77, moxierun.Lit("R_PPC_DTPREL16_HA")}, {78, moxierun.Lit("R_PPC_DTPREL32")}, {79, moxierun.Lit("R_PPC_GOT_TLSGD16")}, {80, moxierun.Lit("R_PPC_GOT_TLSGD16_LO")}, {81, moxierun.Lit("R_PPC_GOT_TLSGD16_HI")}, {82, moxierun.Lit("R_PPC_GOT_TLSGD16_HA")}, {83, moxierun.Lit("R_PPC_GOT_TLSLD16")}, {84, moxierun.Lit("R_PPC_GOT_TLSLD16_LO")}, {85, moxierun.Lit("R_PPC_GOT_TLSLD16_HI")}, {86, moxierun.Lit("R_PPC_GOT_TLSLD16_HA")}, {87, moxierun.Lit("R_PPC_GOT_TPREL16")}, {88, moxierun.Lit("R_PPC_GOT_TPREL16_LO")}, {89, moxierun.Lit("R_PPC_GOT_TPREL16_HI")}, {90, moxierun.Lit("R_PPC_GOT_TPREL16_HA")}, {101, moxierun.Lit("R_PPC_EMB_NADDR32")}, {102, moxierun.Lit("R_PPC_EMB_NADDR16")}, {103, moxierun.Lit("R_PPC_EMB_NADDR16_LO")}, {104, moxierun.Lit("R_PPC_EMB_NADDR16_HI")}, {105, moxierun.Lit("R_PPC_EMB_NADDR16_HA")}, {106, moxierun.Lit("R_PPC_EMB_SDAI16")}, {107, moxierun.Lit("R_PPC_EMB_SDA2I16")}, {108, moxierun.Lit("R_PPC_EMB_SDA2REL")}, {109, moxierun.Lit("R_PPC_EMB_SDA21")}, {110, moxierun.Lit("R_PPC_EMB_MRKREF")}, {111, moxierun.Lit("R_PPC_EMB_RELSEC16")}, {112, moxierun.Lit("R_PPC_EMB_RELST_LO")}, {113, moxierun.Lit("R_PPC_EMB_RELST_HI")}, {114, moxierun.Lit("R_PPC_EMB_RELST_HA")}, {115, moxierun.Lit("R_PPC_EMB_BIT_FLD")}, {116, moxierun.Lit("R_PPC_EMB_RELSDA")}}
	_ = rppcStrings
	return string(stringName(uint32(i), rppcStrings, false))
}

func (i R_PPC) GoString() (_r0 []byte) {
	rppcStrings := []intName{{0, moxierun.Lit("R_PPC_NONE")}, {1, moxierun.Lit("R_PPC_ADDR32")}, {2, moxierun.Lit("R_PPC_ADDR24")}, {3, moxierun.Lit("R_PPC_ADDR16")}, {4, moxierun.Lit("R_PPC_ADDR16_LO")}, {5, moxierun.Lit("R_PPC_ADDR16_HI")}, {6, moxierun.Lit("R_PPC_ADDR16_HA")}, {7, moxierun.Lit("R_PPC_ADDR14")}, {8, moxierun.Lit("R_PPC_ADDR14_BRTAKEN")}, {9, moxierun.Lit("R_PPC_ADDR14_BRNTAKEN")}, {10, moxierun.Lit("R_PPC_REL24")}, {11, moxierun.Lit("R_PPC_REL14")}, {12, moxierun.Lit("R_PPC_REL14_BRTAKEN")}, {13, moxierun.Lit("R_PPC_REL14_BRNTAKEN")}, {14, moxierun.Lit("R_PPC_GOT16")}, {15, moxierun.Lit("R_PPC_GOT16_LO")}, {16, moxierun.Lit("R_PPC_GOT16_HI")}, {17, moxierun.Lit("R_PPC_GOT16_HA")}, {18, moxierun.Lit("R_PPC_PLTREL24")}, {19, moxierun.Lit("R_PPC_COPY")}, {20, moxierun.Lit("R_PPC_GLOB_DAT")}, {21, moxierun.Lit("R_PPC_JMP_SLOT")}, {22, moxierun.Lit("R_PPC_RELATIVE")}, {23, moxierun.Lit("R_PPC_LOCAL24PC")}, {24, moxierun.Lit("R_PPC_UADDR32")}, {25, moxierun.Lit("R_PPC_UADDR16")}, {26, moxierun.Lit("R_PPC_REL32")}, {27, moxierun.Lit("R_PPC_PLT32")}, {28, moxierun.Lit("R_PPC_PLTREL32")}, {29, moxierun.Lit("R_PPC_PLT16_LO")}, {30, moxierun.Lit("R_PPC_PLT16_HI")}, {31, moxierun.Lit("R_PPC_PLT16_HA")}, {32, moxierun.Lit("R_PPC_SDAREL16")}, {33, moxierun.Lit("R_PPC_SECTOFF")}, {34, moxierun.Lit("R_PPC_SECTOFF_LO")}, {35, moxierun.Lit("R_PPC_SECTOFF_HI")}, {36, moxierun.Lit("R_PPC_SECTOFF_HA")}, {67, moxierun.Lit("R_PPC_TLS")}, {68, moxierun.Lit("R_PPC_DTPMOD32")}, {69, moxierun.Lit("R_PPC_TPREL16")}, {70, moxierun.Lit("R_PPC_TPREL16_LO")}, {71, moxierun.Lit("R_PPC_TPREL16_HI")}, {72, moxierun.Lit("R_PPC_TPREL16_HA")}, {73, moxierun.Lit("R_PPC_TPREL32")}, {74, moxierun.Lit("R_PPC_DTPREL16")}, {75, moxierun.Lit("R_PPC_DTPREL16_LO")}, {76, moxierun.Lit("R_PPC_DTPREL16_HI")}, {77, moxierun.Lit("R_PPC_DTPREL16_HA")}, {78, moxierun.Lit("R_PPC_DTPREL32")}, {79, moxierun.Lit("R_PPC_GOT_TLSGD16")}, {80, moxierun.Lit("R_PPC_GOT_TLSGD16_LO")}, {81, moxierun.Lit("R_PPC_GOT_TLSGD16_HI")}, {82, moxierun.Lit("R_PPC_GOT_TLSGD16_HA")}, {83, moxierun.Lit("R_PPC_GOT_TLSLD16")}, {84, moxierun.Lit("R_PPC_GOT_TLSLD16_LO")}, {85, moxierun.Lit("R_PPC_GOT_TLSLD16_HI")}, {86, moxierun.Lit("R_PPC_GOT_TLSLD16_HA")}, {87, moxierun.Lit("R_PPC_GOT_TPREL16")}, {88, moxierun.Lit("R_PPC_GOT_TPREL16_LO")}, {89, moxierun.Lit("R_PPC_GOT_TPREL16_HI")}, {90, moxierun.Lit("R_PPC_GOT_TPREL16_HA")}, {101, moxierun.Lit("R_PPC_EMB_NADDR32")}, {102, moxierun.Lit("R_PPC_EMB_NADDR16")}, {103, moxierun.Lit("R_PPC_EMB_NADDR16_LO")}, {104, moxierun.Lit("R_PPC_EMB_NADDR16_HI")}, {105, moxierun.Lit("R_PPC_EMB_NADDR16_HA")}, {106, moxierun.Lit("R_PPC_EMB_SDAI16")}, {107, moxierun.Lit("R_PPC_EMB_SDA2I16")}, {108, moxierun.Lit("R_PPC_EMB_SDA2REL")}, {109, moxierun.Lit("R_PPC_EMB_SDA21")}, {110, moxierun.Lit("R_PPC_EMB_MRKREF")}, {111, moxierun.Lit("R_PPC_EMB_RELSEC16")}, {112, moxierun.Lit("R_PPC_EMB_RELST_LO")}, {113, moxierun.Lit("R_PPC_EMB_RELST_HI")}, {114, moxierun.Lit("R_PPC_EMB_RELST_HA")}, {115, moxierun.Lit("R_PPC_EMB_BIT_FLD")}, {116, moxierun.Lit("R_PPC_EMB_RELSDA")}}
	_ = rppcStrings
	return []byte(stringName(uint32(i), rppcStrings, true))
}

type R_PPC64 int32

var R_PPC64_NONE R_PPC64 = 0

var R_PPC64_ADDR32 R_PPC64 = 1

var R_PPC64_ADDR24 R_PPC64 = 2

var R_PPC64_ADDR16 R_PPC64 = 3

var R_PPC64_ADDR16_LO R_PPC64 = 4

var R_PPC64_ADDR16_HI R_PPC64 = 5

var R_PPC64_ADDR16_HA R_PPC64 = 6

var R_PPC64_ADDR14 R_PPC64 = 7

var R_PPC64_ADDR14_BRTAKEN R_PPC64 = 8

var R_PPC64_ADDR14_BRNTAKEN R_PPC64 = 9

var R_PPC64_REL24 R_PPC64 = 10

var R_PPC64_REL14 R_PPC64 = 11

var R_PPC64_REL14_BRTAKEN R_PPC64 = 12

var R_PPC64_REL14_BRNTAKEN R_PPC64 = 13

var R_PPC64_GOT16 R_PPC64 = 14

var R_PPC64_GOT16_LO R_PPC64 = 15

var R_PPC64_GOT16_HI R_PPC64 = 16

var R_PPC64_GOT16_HA R_PPC64 = 17

var R_PPC64_COPY R_PPC64 = 19

var R_PPC64_GLOB_DAT R_PPC64 = 20

var R_PPC64_JMP_SLOT R_PPC64 = 21

var R_PPC64_RELATIVE R_PPC64 = 22

var R_PPC64_UADDR32 R_PPC64 = 24

var R_PPC64_UADDR16 R_PPC64 = 25

var R_PPC64_REL32 R_PPC64 = 26

var R_PPC64_PLT32 R_PPC64 = 27

var R_PPC64_PLTREL32 R_PPC64 = 28

var R_PPC64_PLT16_LO R_PPC64 = 29

var R_PPC64_PLT16_HI R_PPC64 = 30

var R_PPC64_PLT16_HA R_PPC64 = 31

var R_PPC64_SECTOFF R_PPC64 = 33

var R_PPC64_SECTOFF_LO R_PPC64 = 34

var R_PPC64_SECTOFF_HI R_PPC64 = 35

var R_PPC64_SECTOFF_HA R_PPC64 = 36

var R_PPC64_REL30 R_PPC64 = 37

var R_PPC64_ADDR64 R_PPC64 = 38

var R_PPC64_ADDR16_HIGHER R_PPC64 = 39

var R_PPC64_ADDR16_HIGHERA R_PPC64 = 40

var R_PPC64_ADDR16_HIGHEST R_PPC64 = 41

var R_PPC64_ADDR16_HIGHESTA R_PPC64 = 42

var R_PPC64_UADDR64 R_PPC64 = 43

var R_PPC64_REL64 R_PPC64 = 44

var R_PPC64_PLT64 R_PPC64 = 45

var R_PPC64_PLTREL64 R_PPC64 = 46

var R_PPC64_TOC16 R_PPC64 = 47

var R_PPC64_TOC16_LO R_PPC64 = 48

var R_PPC64_TOC16_HI R_PPC64 = 49

var R_PPC64_TOC16_HA R_PPC64 = 50

var R_PPC64_TOC R_PPC64 = 51

var R_PPC64_PLTGOT16 R_PPC64 = 52

var R_PPC64_PLTGOT16_LO R_PPC64 = 53

var R_PPC64_PLTGOT16_HI R_PPC64 = 54

var R_PPC64_PLTGOT16_HA R_PPC64 = 55

var R_PPC64_ADDR16_DS R_PPC64 = 56

var R_PPC64_ADDR16_LO_DS R_PPC64 = 57

var R_PPC64_GOT16_DS R_PPC64 = 58

var R_PPC64_GOT16_LO_DS R_PPC64 = 59

var R_PPC64_PLT16_LO_DS R_PPC64 = 60

var R_PPC64_SECTOFF_DS R_PPC64 = 61

var R_PPC64_SECTOFF_LO_DS R_PPC64 = 62

var R_PPC64_TOC16_DS R_PPC64 = 63

var R_PPC64_TOC16_LO_DS R_PPC64 = 64

var R_PPC64_PLTGOT16_DS R_PPC64 = 65

var R_PPC64_PLTGOT_LO_DS R_PPC64 = 66

var R_PPC64_TLS R_PPC64 = 67

var R_PPC64_DTPMOD64 R_PPC64 = 68

var R_PPC64_TPREL16 R_PPC64 = 69

var R_PPC64_TPREL16_LO R_PPC64 = 70

var R_PPC64_TPREL16_HI R_PPC64 = 71

var R_PPC64_TPREL16_HA R_PPC64 = 72

var R_PPC64_TPREL64 R_PPC64 = 73

var R_PPC64_DTPREL16 R_PPC64 = 74

var R_PPC64_DTPREL16_LO R_PPC64 = 75

var R_PPC64_DTPREL16_HI R_PPC64 = 76

var R_PPC64_DTPREL16_HA R_PPC64 = 77

var R_PPC64_DTPREL64 R_PPC64 = 78

var R_PPC64_GOT_TLSGD16 R_PPC64 = 79

var R_PPC64_GOT_TLSGD16_LO R_PPC64 = 80

var R_PPC64_GOT_TLSGD16_HI R_PPC64 = 81

var R_PPC64_GOT_TLSGD16_HA R_PPC64 = 82

var R_PPC64_GOT_TLSLD16 R_PPC64 = 83

var R_PPC64_GOT_TLSLD16_LO R_PPC64 = 84

var R_PPC64_GOT_TLSLD16_HI R_PPC64 = 85

var R_PPC64_GOT_TLSLD16_HA R_PPC64 = 86

var R_PPC64_GOT_TPREL16_DS R_PPC64 = 87

var R_PPC64_GOT_TPREL16_LO_DS R_PPC64 = 88

var R_PPC64_GOT_TPREL16_HI R_PPC64 = 89

var R_PPC64_GOT_TPREL16_HA R_PPC64 = 90

var R_PPC64_GOT_DTPREL16_DS R_PPC64 = 91

var R_PPC64_GOT_DTPREL16_LO_DS R_PPC64 = 92

var R_PPC64_GOT_DTPREL16_HI R_PPC64 = 93

var R_PPC64_GOT_DTPREL16_HA R_PPC64 = 94

var R_PPC64_TPREL16_DS R_PPC64 = 95

var R_PPC64_TPREL16_LO_DS R_PPC64 = 96

var R_PPC64_TPREL16_HIGHER R_PPC64 = 97

var R_PPC64_TPREL16_HIGHERA R_PPC64 = 98

var R_PPC64_TPREL16_HIGHEST R_PPC64 = 99

var R_PPC64_TPREL16_HIGHESTA R_PPC64 = 100

var R_PPC64_DTPREL16_DS R_PPC64 = 101

var R_PPC64_DTPREL16_LO_DS R_PPC64 = 102

var R_PPC64_DTPREL16_HIGHER R_PPC64 = 103

var R_PPC64_DTPREL16_HIGHERA R_PPC64 = 104

var R_PPC64_DTPREL16_HIGHEST R_PPC64 = 105

var R_PPC64_DTPREL16_HIGHESTA R_PPC64 = 106

var R_PPC64_TLSGD R_PPC64 = 107

var R_PPC64_TLSLD R_PPC64 = 108

var R_PPC64_TOCSAVE R_PPC64 = 109

var R_PPC64_ADDR16_HIGH R_PPC64 = 110

var R_PPC64_ADDR16_HIGHA R_PPC64 = 111

var R_PPC64_TPREL16_HIGH R_PPC64 = 112

var R_PPC64_TPREL16_HIGHA R_PPC64 = 113

var R_PPC64_DTPREL16_HIGH R_PPC64 = 114

var R_PPC64_DTPREL16_HIGHA R_PPC64 = 115

var R_PPC64_REL24_NOTOC R_PPC64 = 116

var R_PPC64_ADDR64_LOCAL R_PPC64 = 117

var R_PPC64_ENTRY R_PPC64 = 118

var R_PPC64_PLTSEQ R_PPC64 = 119

var R_PPC64_PLTCALL R_PPC64 = 120

var R_PPC64_PLTSEQ_NOTOC R_PPC64 = 121

var R_PPC64_PLTCALL_NOTOC R_PPC64 = 122

var R_PPC64_PCREL_OPT R_PPC64 = 123

var R_PPC64_REL24_P9NOTOC R_PPC64 = 124

var R_PPC64_D34 R_PPC64 = 128

var R_PPC64_D34_LO R_PPC64 = 129

var R_PPC64_D34_HI30 R_PPC64 = 130

var R_PPC64_D34_HA30 R_PPC64 = 131

var R_PPC64_PCREL34 R_PPC64 = 132

var R_PPC64_GOT_PCREL34 R_PPC64 = 133

var R_PPC64_PLT_PCREL34 R_PPC64 = 134

var R_PPC64_PLT_PCREL34_NOTOC R_PPC64 = 135

var R_PPC64_ADDR16_HIGHER34 R_PPC64 = 136

var R_PPC64_ADDR16_HIGHERA34 R_PPC64 = 137

var R_PPC64_ADDR16_HIGHEST34 R_PPC64 = 138

var R_PPC64_ADDR16_HIGHESTA34 R_PPC64 = 139

var R_PPC64_REL16_HIGHER34 R_PPC64 = 140

var R_PPC64_REL16_HIGHERA34 R_PPC64 = 141

var R_PPC64_REL16_HIGHEST34 R_PPC64 = 142

var R_PPC64_REL16_HIGHESTA34 R_PPC64 = 143

var R_PPC64_D28 R_PPC64 = 144

var R_PPC64_PCREL28 R_PPC64 = 145

var R_PPC64_TPREL34 R_PPC64 = 146

var R_PPC64_DTPREL34 R_PPC64 = 147

var R_PPC64_GOT_TLSGD_PCREL34 R_PPC64 = 148

var R_PPC64_GOT_TLSLD_PCREL34 R_PPC64 = 149

var R_PPC64_GOT_TPREL_PCREL34 R_PPC64 = 150

var R_PPC64_GOT_DTPREL_PCREL34 R_PPC64 = 151

var R_PPC64_REL16_HIGH R_PPC64 = 240

var R_PPC64_REL16_HIGHA R_PPC64 = 241

var R_PPC64_REL16_HIGHER R_PPC64 = 242

var R_PPC64_REL16_HIGHERA R_PPC64 = 243

var R_PPC64_REL16_HIGHEST R_PPC64 = 244

var R_PPC64_REL16_HIGHESTA R_PPC64 = 245

var R_PPC64_REL16DX_HA R_PPC64 = 246

var R_PPC64_JMP_IREL R_PPC64 = 247

var R_PPC64_IRELATIVE R_PPC64 = 248

var R_PPC64_REL16 R_PPC64 = 249

var R_PPC64_REL16_LO R_PPC64 = 250

var R_PPC64_REL16_HI R_PPC64 = 251

var R_PPC64_REL16_HA R_PPC64 = 252

var R_PPC64_GNU_VTINHERIT R_PPC64 = 253

var R_PPC64_GNU_VTENTRY R_PPC64 = 254

func (i R_PPC64) String() (_r0 string) {
	rppc64Strings := []intName{{0, moxierun.Lit("R_PPC64_NONE")}, {1, moxierun.Lit("R_PPC64_ADDR32")}, {2, moxierun.Lit("R_PPC64_ADDR24")}, {3, moxierun.Lit("R_PPC64_ADDR16")}, {4, moxierun.Lit("R_PPC64_ADDR16_LO")}, {5, moxierun.Lit("R_PPC64_ADDR16_HI")}, {6, moxierun.Lit("R_PPC64_ADDR16_HA")}, {7, moxierun.Lit("R_PPC64_ADDR14")}, {8, moxierun.Lit("R_PPC64_ADDR14_BRTAKEN")}, {9, moxierun.Lit("R_PPC64_ADDR14_BRNTAKEN")}, {10, moxierun.Lit("R_PPC64_REL24")}, {11, moxierun.Lit("R_PPC64_REL14")}, {12, moxierun.Lit("R_PPC64_REL14_BRTAKEN")}, {13, moxierun.Lit("R_PPC64_REL14_BRNTAKEN")}, {14, moxierun.Lit("R_PPC64_GOT16")}, {15, moxierun.Lit("R_PPC64_GOT16_LO")}, {16, moxierun.Lit("R_PPC64_GOT16_HI")}, {17, moxierun.Lit("R_PPC64_GOT16_HA")}, {19, moxierun.Lit("R_PPC64_COPY")}, {20, moxierun.Lit("R_PPC64_GLOB_DAT")}, {21, moxierun.Lit("R_PPC64_JMP_SLOT")}, {22, moxierun.Lit("R_PPC64_RELATIVE")}, {24, moxierun.Lit("R_PPC64_UADDR32")}, {25, moxierun.Lit("R_PPC64_UADDR16")}, {26, moxierun.Lit("R_PPC64_REL32")}, {27, moxierun.Lit("R_PPC64_PLT32")}, {28, moxierun.Lit("R_PPC64_PLTREL32")}, {29, moxierun.Lit("R_PPC64_PLT16_LO")}, {30, moxierun.Lit("R_PPC64_PLT16_HI")}, {31, moxierun.Lit("R_PPC64_PLT16_HA")}, {33, moxierun.Lit("R_PPC64_SECTOFF")}, {34, moxierun.Lit("R_PPC64_SECTOFF_LO")}, {35, moxierun.Lit("R_PPC64_SECTOFF_HI")}, {36, moxierun.Lit("R_PPC64_SECTOFF_HA")}, {37, moxierun.Lit("R_PPC64_REL30")}, {38, moxierun.Lit("R_PPC64_ADDR64")}, {39, moxierun.Lit("R_PPC64_ADDR16_HIGHER")}, {40, moxierun.Lit("R_PPC64_ADDR16_HIGHERA")}, {41, moxierun.Lit("R_PPC64_ADDR16_HIGHEST")}, {42, moxierun.Lit("R_PPC64_ADDR16_HIGHESTA")}, {43, moxierun.Lit("R_PPC64_UADDR64")}, {44, moxierun.Lit("R_PPC64_REL64")}, {45, moxierun.Lit("R_PPC64_PLT64")}, {46, moxierun.Lit("R_PPC64_PLTREL64")}, {47, moxierun.Lit("R_PPC64_TOC16")}, {48, moxierun.Lit("R_PPC64_TOC16_LO")}, {49, moxierun.Lit("R_PPC64_TOC16_HI")}, {50, moxierun.Lit("R_PPC64_TOC16_HA")}, {51, moxierun.Lit("R_PPC64_TOC")}, {52, moxierun.Lit("R_PPC64_PLTGOT16")}, {53, moxierun.Lit("R_PPC64_PLTGOT16_LO")}, {54, moxierun.Lit("R_PPC64_PLTGOT16_HI")}, {55, moxierun.Lit("R_PPC64_PLTGOT16_HA")}, {56, moxierun.Lit("R_PPC64_ADDR16_DS")}, {57, moxierun.Lit("R_PPC64_ADDR16_LO_DS")}, {58, moxierun.Lit("R_PPC64_GOT16_DS")}, {59, moxierun.Lit("R_PPC64_GOT16_LO_DS")}, {60, moxierun.Lit("R_PPC64_PLT16_LO_DS")}, {61, moxierun.Lit("R_PPC64_SECTOFF_DS")}, {62, moxierun.Lit("R_PPC64_SECTOFF_LO_DS")}, {63, moxierun.Lit("R_PPC64_TOC16_DS")}, {64, moxierun.Lit("R_PPC64_TOC16_LO_DS")}, {65, moxierun.Lit("R_PPC64_PLTGOT16_DS")}, {66, moxierun.Lit("R_PPC64_PLTGOT_LO_DS")}, {67, moxierun.Lit("R_PPC64_TLS")}, {68, moxierun.Lit("R_PPC64_DTPMOD64")}, {69, moxierun.Lit("R_PPC64_TPREL16")}, {70, moxierun.Lit("R_PPC64_TPREL16_LO")}, {71, moxierun.Lit("R_PPC64_TPREL16_HI")}, {72, moxierun.Lit("R_PPC64_TPREL16_HA")}, {73, moxierun.Lit("R_PPC64_TPREL64")}, {74, moxierun.Lit("R_PPC64_DTPREL16")}, {75, moxierun.Lit("R_PPC64_DTPREL16_LO")}, {76, moxierun.Lit("R_PPC64_DTPREL16_HI")}, {77, moxierun.Lit("R_PPC64_DTPREL16_HA")}, {78, moxierun.Lit("R_PPC64_DTPREL64")}, {79, moxierun.Lit("R_PPC64_GOT_TLSGD16")}, {80, moxierun.Lit("R_PPC64_GOT_TLSGD16_LO")}, {81, moxierun.Lit("R_PPC64_GOT_TLSGD16_HI")}, {82, moxierun.Lit("R_PPC64_GOT_TLSGD16_HA")}, {83, moxierun.Lit("R_PPC64_GOT_TLSLD16")}, {84, moxierun.Lit("R_PPC64_GOT_TLSLD16_LO")}, {85, moxierun.Lit("R_PPC64_GOT_TLSLD16_HI")}, {86, moxierun.Lit("R_PPC64_GOT_TLSLD16_HA")}, {87, moxierun.Lit("R_PPC64_GOT_TPREL16_DS")}, {88, moxierun.Lit("R_PPC64_GOT_TPREL16_LO_DS")}, {89, moxierun.Lit("R_PPC64_GOT_TPREL16_HI")}, {90, moxierun.Lit("R_PPC64_GOT_TPREL16_HA")}, {91, moxierun.Lit("R_PPC64_GOT_DTPREL16_DS")}, {92, moxierun.Lit("R_PPC64_GOT_DTPREL16_LO_DS")}, {93, moxierun.Lit("R_PPC64_GOT_DTPREL16_HI")}, {94, moxierun.Lit("R_PPC64_GOT_DTPREL16_HA")}, {95, moxierun.Lit("R_PPC64_TPREL16_DS")}, {96, moxierun.Lit("R_PPC64_TPREL16_LO_DS")}, {97, moxierun.Lit("R_PPC64_TPREL16_HIGHER")}, {98, moxierun.Lit("R_PPC64_TPREL16_HIGHERA")}, {99, moxierun.Lit("R_PPC64_TPREL16_HIGHEST")}, {100, moxierun.Lit("R_PPC64_TPREL16_HIGHESTA")}, {101, moxierun.Lit("R_PPC64_DTPREL16_DS")}, {102, moxierun.Lit("R_PPC64_DTPREL16_LO_DS")}, {103, moxierun.Lit("R_PPC64_DTPREL16_HIGHER")}, {104, moxierun.Lit("R_PPC64_DTPREL16_HIGHERA")}, {105, moxierun.Lit("R_PPC64_DTPREL16_HIGHEST")}, {106, moxierun.Lit("R_PPC64_DTPREL16_HIGHESTA")}, {107, moxierun.Lit("R_PPC64_TLSGD")}, {108, moxierun.Lit("R_PPC64_TLSLD")}, {109, moxierun.Lit("R_PPC64_TOCSAVE")}, {110, moxierun.Lit("R_PPC64_ADDR16_HIGH")}, {111, moxierun.Lit("R_PPC64_ADDR16_HIGHA")}, {112, moxierun.Lit("R_PPC64_TPREL16_HIGH")}, {113, moxierun.Lit("R_PPC64_TPREL16_HIGHA")}, {114, moxierun.Lit("R_PPC64_DTPREL16_HIGH")}, {115, moxierun.Lit("R_PPC64_DTPREL16_HIGHA")}, {116, moxierun.Lit("R_PPC64_REL24_NOTOC")}, {117, moxierun.Lit("R_PPC64_ADDR64_LOCAL")}, {118, moxierun.Lit("R_PPC64_ENTRY")}, {119, moxierun.Lit("R_PPC64_PLTSEQ")}, {120, moxierun.Lit("R_PPC64_PLTCALL")}, {121, moxierun.Lit("R_PPC64_PLTSEQ_NOTOC")}, {122, moxierun.Lit("R_PPC64_PLTCALL_NOTOC")}, {123, moxierun.Lit("R_PPC64_PCREL_OPT")}, {124, moxierun.Lit("R_PPC64_REL24_P9NOTOC")}, {128, moxierun.Lit("R_PPC64_D34")}, {129, moxierun.Lit("R_PPC64_D34_LO")}, {130, moxierun.Lit("R_PPC64_D34_HI30")}, {131, moxierun.Lit("R_PPC64_D34_HA30")}, {132, moxierun.Lit("R_PPC64_PCREL34")}, {133, moxierun.Lit("R_PPC64_GOT_PCREL34")}, {134, moxierun.Lit("R_PPC64_PLT_PCREL34")}, {135, moxierun.Lit("R_PPC64_PLT_PCREL34_NOTOC")}, {136, moxierun.Lit("R_PPC64_ADDR16_HIGHER34")}, {137, moxierun.Lit("R_PPC64_ADDR16_HIGHERA34")}, {138, moxierun.Lit("R_PPC64_ADDR16_HIGHEST34")}, {139, moxierun.Lit("R_PPC64_ADDR16_HIGHESTA34")}, {140, moxierun.Lit("R_PPC64_REL16_HIGHER34")}, {141, moxierun.Lit("R_PPC64_REL16_HIGHERA34")}, {142, moxierun.Lit("R_PPC64_REL16_HIGHEST34")}, {143, moxierun.Lit("R_PPC64_REL16_HIGHESTA34")}, {144, moxierun.Lit("R_PPC64_D28")}, {145, moxierun.Lit("R_PPC64_PCREL28")}, {146, moxierun.Lit("R_PPC64_TPREL34")}, {147, moxierun.Lit("R_PPC64_DTPREL34")}, {148, moxierun.Lit("R_PPC64_GOT_TLSGD_PCREL34")}, {149, moxierun.Lit("R_PPC64_GOT_TLSLD_PCREL34")}, {150, moxierun.Lit("R_PPC64_GOT_TPREL_PCREL34")}, {151, moxierun.Lit("R_PPC64_GOT_DTPREL_PCREL34")}, {240, moxierun.Lit("R_PPC64_REL16_HIGH")}, {241, moxierun.Lit("R_PPC64_REL16_HIGHA")}, {242, moxierun.Lit("R_PPC64_REL16_HIGHER")}, {243, moxierun.Lit("R_PPC64_REL16_HIGHERA")}, {244, moxierun.Lit("R_PPC64_REL16_HIGHEST")}, {245, moxierun.Lit("R_PPC64_REL16_HIGHESTA")}, {246, moxierun.Lit("R_PPC64_REL16DX_HA")}, {247, moxierun.Lit("R_PPC64_JMP_IREL")}, {248, moxierun.Lit("R_PPC64_IRELATIVE")}, {249, moxierun.Lit("R_PPC64_REL16")}, {250, moxierun.Lit("R_PPC64_REL16_LO")}, {251, moxierun.Lit("R_PPC64_REL16_HI")}, {252, moxierun.Lit("R_PPC64_REL16_HA")}, {253, moxierun.Lit("R_PPC64_GNU_VTINHERIT")}, {254, moxierun.Lit("R_PPC64_GNU_VTENTRY")}}
	_ = rppc64Strings
	return string(stringName(uint32(i), rppc64Strings, false))
}

func (i R_PPC64) GoString() (_r0 []byte) {
	rppc64Strings := []intName{{0, moxierun.Lit("R_PPC64_NONE")}, {1, moxierun.Lit("R_PPC64_ADDR32")}, {2, moxierun.Lit("R_PPC64_ADDR24")}, {3, moxierun.Lit("R_PPC64_ADDR16")}, {4, moxierun.Lit("R_PPC64_ADDR16_LO")}, {5, moxierun.Lit("R_PPC64_ADDR16_HI")}, {6, moxierun.Lit("R_PPC64_ADDR16_HA")}, {7, moxierun.Lit("R_PPC64_ADDR14")}, {8, moxierun.Lit("R_PPC64_ADDR14_BRTAKEN")}, {9, moxierun.Lit("R_PPC64_ADDR14_BRNTAKEN")}, {10, moxierun.Lit("R_PPC64_REL24")}, {11, moxierun.Lit("R_PPC64_REL14")}, {12, moxierun.Lit("R_PPC64_REL14_BRTAKEN")}, {13, moxierun.Lit("R_PPC64_REL14_BRNTAKEN")}, {14, moxierun.Lit("R_PPC64_GOT16")}, {15, moxierun.Lit("R_PPC64_GOT16_LO")}, {16, moxierun.Lit("R_PPC64_GOT16_HI")}, {17, moxierun.Lit("R_PPC64_GOT16_HA")}, {19, moxierun.Lit("R_PPC64_COPY")}, {20, moxierun.Lit("R_PPC64_GLOB_DAT")}, {21, moxierun.Lit("R_PPC64_JMP_SLOT")}, {22, moxierun.Lit("R_PPC64_RELATIVE")}, {24, moxierun.Lit("R_PPC64_UADDR32")}, {25, moxierun.Lit("R_PPC64_UADDR16")}, {26, moxierun.Lit("R_PPC64_REL32")}, {27, moxierun.Lit("R_PPC64_PLT32")}, {28, moxierun.Lit("R_PPC64_PLTREL32")}, {29, moxierun.Lit("R_PPC64_PLT16_LO")}, {30, moxierun.Lit("R_PPC64_PLT16_HI")}, {31, moxierun.Lit("R_PPC64_PLT16_HA")}, {33, moxierun.Lit("R_PPC64_SECTOFF")}, {34, moxierun.Lit("R_PPC64_SECTOFF_LO")}, {35, moxierun.Lit("R_PPC64_SECTOFF_HI")}, {36, moxierun.Lit("R_PPC64_SECTOFF_HA")}, {37, moxierun.Lit("R_PPC64_REL30")}, {38, moxierun.Lit("R_PPC64_ADDR64")}, {39, moxierun.Lit("R_PPC64_ADDR16_HIGHER")}, {40, moxierun.Lit("R_PPC64_ADDR16_HIGHERA")}, {41, moxierun.Lit("R_PPC64_ADDR16_HIGHEST")}, {42, moxierun.Lit("R_PPC64_ADDR16_HIGHESTA")}, {43, moxierun.Lit("R_PPC64_UADDR64")}, {44, moxierun.Lit("R_PPC64_REL64")}, {45, moxierun.Lit("R_PPC64_PLT64")}, {46, moxierun.Lit("R_PPC64_PLTREL64")}, {47, moxierun.Lit("R_PPC64_TOC16")}, {48, moxierun.Lit("R_PPC64_TOC16_LO")}, {49, moxierun.Lit("R_PPC64_TOC16_HI")}, {50, moxierun.Lit("R_PPC64_TOC16_HA")}, {51, moxierun.Lit("R_PPC64_TOC")}, {52, moxierun.Lit("R_PPC64_PLTGOT16")}, {53, moxierun.Lit("R_PPC64_PLTGOT16_LO")}, {54, moxierun.Lit("R_PPC64_PLTGOT16_HI")}, {55, moxierun.Lit("R_PPC64_PLTGOT16_HA")}, {56, moxierun.Lit("R_PPC64_ADDR16_DS")}, {57, moxierun.Lit("R_PPC64_ADDR16_LO_DS")}, {58, moxierun.Lit("R_PPC64_GOT16_DS")}, {59, moxierun.Lit("R_PPC64_GOT16_LO_DS")}, {60, moxierun.Lit("R_PPC64_PLT16_LO_DS")}, {61, moxierun.Lit("R_PPC64_SECTOFF_DS")}, {62, moxierun.Lit("R_PPC64_SECTOFF_LO_DS")}, {63, moxierun.Lit("R_PPC64_TOC16_DS")}, {64, moxierun.Lit("R_PPC64_TOC16_LO_DS")}, {65, moxierun.Lit("R_PPC64_PLTGOT16_DS")}, {66, moxierun.Lit("R_PPC64_PLTGOT_LO_DS")}, {67, moxierun.Lit("R_PPC64_TLS")}, {68, moxierun.Lit("R_PPC64_DTPMOD64")}, {69, moxierun.Lit("R_PPC64_TPREL16")}, {70, moxierun.Lit("R_PPC64_TPREL16_LO")}, {71, moxierun.Lit("R_PPC64_TPREL16_HI")}, {72, moxierun.Lit("R_PPC64_TPREL16_HA")}, {73, moxierun.Lit("R_PPC64_TPREL64")}, {74, moxierun.Lit("R_PPC64_DTPREL16")}, {75, moxierun.Lit("R_PPC64_DTPREL16_LO")}, {76, moxierun.Lit("R_PPC64_DTPREL16_HI")}, {77, moxierun.Lit("R_PPC64_DTPREL16_HA")}, {78, moxierun.Lit("R_PPC64_DTPREL64")}, {79, moxierun.Lit("R_PPC64_GOT_TLSGD16")}, {80, moxierun.Lit("R_PPC64_GOT_TLSGD16_LO")}, {81, moxierun.Lit("R_PPC64_GOT_TLSGD16_HI")}, {82, moxierun.Lit("R_PPC64_GOT_TLSGD16_HA")}, {83, moxierun.Lit("R_PPC64_GOT_TLSLD16")}, {84, moxierun.Lit("R_PPC64_GOT_TLSLD16_LO")}, {85, moxierun.Lit("R_PPC64_GOT_TLSLD16_HI")}, {86, moxierun.Lit("R_PPC64_GOT_TLSLD16_HA")}, {87, moxierun.Lit("R_PPC64_GOT_TPREL16_DS")}, {88, moxierun.Lit("R_PPC64_GOT_TPREL16_LO_DS")}, {89, moxierun.Lit("R_PPC64_GOT_TPREL16_HI")}, {90, moxierun.Lit("R_PPC64_GOT_TPREL16_HA")}, {91, moxierun.Lit("R_PPC64_GOT_DTPREL16_DS")}, {92, moxierun.Lit("R_PPC64_GOT_DTPREL16_LO_DS")}, {93, moxierun.Lit("R_PPC64_GOT_DTPREL16_HI")}, {94, moxierun.Lit("R_PPC64_GOT_DTPREL16_HA")}, {95, moxierun.Lit("R_PPC64_TPREL16_DS")}, {96, moxierun.Lit("R_PPC64_TPREL16_LO_DS")}, {97, moxierun.Lit("R_PPC64_TPREL16_HIGHER")}, {98, moxierun.Lit("R_PPC64_TPREL16_HIGHERA")}, {99, moxierun.Lit("R_PPC64_TPREL16_HIGHEST")}, {100, moxierun.Lit("R_PPC64_TPREL16_HIGHESTA")}, {101, moxierun.Lit("R_PPC64_DTPREL16_DS")}, {102, moxierun.Lit("R_PPC64_DTPREL16_LO_DS")}, {103, moxierun.Lit("R_PPC64_DTPREL16_HIGHER")}, {104, moxierun.Lit("R_PPC64_DTPREL16_HIGHERA")}, {105, moxierun.Lit("R_PPC64_DTPREL16_HIGHEST")}, {106, moxierun.Lit("R_PPC64_DTPREL16_HIGHESTA")}, {107, moxierun.Lit("R_PPC64_TLSGD")}, {108, moxierun.Lit("R_PPC64_TLSLD")}, {109, moxierun.Lit("R_PPC64_TOCSAVE")}, {110, moxierun.Lit("R_PPC64_ADDR16_HIGH")}, {111, moxierun.Lit("R_PPC64_ADDR16_HIGHA")}, {112, moxierun.Lit("R_PPC64_TPREL16_HIGH")}, {113, moxierun.Lit("R_PPC64_TPREL16_HIGHA")}, {114, moxierun.Lit("R_PPC64_DTPREL16_HIGH")}, {115, moxierun.Lit("R_PPC64_DTPREL16_HIGHA")}, {116, moxierun.Lit("R_PPC64_REL24_NOTOC")}, {117, moxierun.Lit("R_PPC64_ADDR64_LOCAL")}, {118, moxierun.Lit("R_PPC64_ENTRY")}, {119, moxierun.Lit("R_PPC64_PLTSEQ")}, {120, moxierun.Lit("R_PPC64_PLTCALL")}, {121, moxierun.Lit("R_PPC64_PLTSEQ_NOTOC")}, {122, moxierun.Lit("R_PPC64_PLTCALL_NOTOC")}, {123, moxierun.Lit("R_PPC64_PCREL_OPT")}, {124, moxierun.Lit("R_PPC64_REL24_P9NOTOC")}, {128, moxierun.Lit("R_PPC64_D34")}, {129, moxierun.Lit("R_PPC64_D34_LO")}, {130, moxierun.Lit("R_PPC64_D34_HI30")}, {131, moxierun.Lit("R_PPC64_D34_HA30")}, {132, moxierun.Lit("R_PPC64_PCREL34")}, {133, moxierun.Lit("R_PPC64_GOT_PCREL34")}, {134, moxierun.Lit("R_PPC64_PLT_PCREL34")}, {135, moxierun.Lit("R_PPC64_PLT_PCREL34_NOTOC")}, {136, moxierun.Lit("R_PPC64_ADDR16_HIGHER34")}, {137, moxierun.Lit("R_PPC64_ADDR16_HIGHERA34")}, {138, moxierun.Lit("R_PPC64_ADDR16_HIGHEST34")}, {139, moxierun.Lit("R_PPC64_ADDR16_HIGHESTA34")}, {140, moxierun.Lit("R_PPC64_REL16_HIGHER34")}, {141, moxierun.Lit("R_PPC64_REL16_HIGHERA34")}, {142, moxierun.Lit("R_PPC64_REL16_HIGHEST34")}, {143, moxierun.Lit("R_PPC64_REL16_HIGHESTA34")}, {144, moxierun.Lit("R_PPC64_D28")}, {145, moxierun.Lit("R_PPC64_PCREL28")}, {146, moxierun.Lit("R_PPC64_TPREL34")}, {147, moxierun.Lit("R_PPC64_DTPREL34")}, {148, moxierun.Lit("R_PPC64_GOT_TLSGD_PCREL34")}, {149, moxierun.Lit("R_PPC64_GOT_TLSLD_PCREL34")}, {150, moxierun.Lit("R_PPC64_GOT_TPREL_PCREL34")}, {151, moxierun.Lit("R_PPC64_GOT_DTPREL_PCREL34")}, {240, moxierun.Lit("R_PPC64_REL16_HIGH")}, {241, moxierun.Lit("R_PPC64_REL16_HIGHA")}, {242, moxierun.Lit("R_PPC64_REL16_HIGHER")}, {243, moxierun.Lit("R_PPC64_REL16_HIGHERA")}, {244, moxierun.Lit("R_PPC64_REL16_HIGHEST")}, {245, moxierun.Lit("R_PPC64_REL16_HIGHESTA")}, {246, moxierun.Lit("R_PPC64_REL16DX_HA")}, {247, moxierun.Lit("R_PPC64_JMP_IREL")}, {248, moxierun.Lit("R_PPC64_IRELATIVE")}, {249, moxierun.Lit("R_PPC64_REL16")}, {250, moxierun.Lit("R_PPC64_REL16_LO")}, {251, moxierun.Lit("R_PPC64_REL16_HI")}, {252, moxierun.Lit("R_PPC64_REL16_HA")}, {253, moxierun.Lit("R_PPC64_GNU_VTINHERIT")}, {254, moxierun.Lit("R_PPC64_GNU_VTENTRY")}}
	_ = rppc64Strings
	return []byte(stringName(uint32(i), rppc64Strings, true))
}

type R_RISCV int32

var R_RISCV_NONE R_RISCV = 0

var R_RISCV_32 R_RISCV = 1

var R_RISCV_64 R_RISCV = 2

var R_RISCV_RELATIVE R_RISCV = 3

var R_RISCV_COPY R_RISCV = 4

var R_RISCV_JUMP_SLOT R_RISCV = 5

var R_RISCV_TLS_DTPMOD32 R_RISCV = 6

var R_RISCV_TLS_DTPMOD64 R_RISCV = 7

var R_RISCV_TLS_DTPREL32 R_RISCV = 8

var R_RISCV_TLS_DTPREL64 R_RISCV = 9

var R_RISCV_TLS_TPREL32 R_RISCV = 10

var R_RISCV_TLS_TPREL64 R_RISCV = 11

var R_RISCV_BRANCH R_RISCV = 16

var R_RISCV_JAL R_RISCV = 17

var R_RISCV_CALL R_RISCV = 18

var R_RISCV_CALL_PLT R_RISCV = 19

var R_RISCV_GOT_HI20 R_RISCV = 20

var R_RISCV_TLS_GOT_HI20 R_RISCV = 21

var R_RISCV_TLS_GD_HI20 R_RISCV = 22

var R_RISCV_PCREL_HI20 R_RISCV = 23

var R_RISCV_PCREL_LO12_I R_RISCV = 24

var R_RISCV_PCREL_LO12_S R_RISCV = 25

var R_RISCV_HI20 R_RISCV = 26

var R_RISCV_LO12_I R_RISCV = 27

var R_RISCV_LO12_S R_RISCV = 28

var R_RISCV_TPREL_HI20 R_RISCV = 29

var R_RISCV_TPREL_LO12_I R_RISCV = 30

var R_RISCV_TPREL_LO12_S R_RISCV = 31

var R_RISCV_TPREL_ADD R_RISCV = 32

var R_RISCV_ADD8 R_RISCV = 33

var R_RISCV_ADD16 R_RISCV = 34

var R_RISCV_ADD32 R_RISCV = 35

var R_RISCV_ADD64 R_RISCV = 36

var R_RISCV_SUB8 R_RISCV = 37

var R_RISCV_SUB16 R_RISCV = 38

var R_RISCV_SUB32 R_RISCV = 39

var R_RISCV_SUB64 R_RISCV = 40

var R_RISCV_GNU_VTINHERIT R_RISCV = 41

var R_RISCV_GNU_VTENTRY R_RISCV = 42

var R_RISCV_ALIGN R_RISCV = 43

var R_RISCV_RVC_BRANCH R_RISCV = 44

var R_RISCV_RVC_JUMP R_RISCV = 45

var R_RISCV_RVC_LUI R_RISCV = 46

var R_RISCV_GPREL_I R_RISCV = 47

var R_RISCV_GPREL_S R_RISCV = 48

var R_RISCV_TPREL_I R_RISCV = 49

var R_RISCV_TPREL_S R_RISCV = 50

var R_RISCV_RELAX R_RISCV = 51

var R_RISCV_SUB6 R_RISCV = 52

var R_RISCV_SET6 R_RISCV = 53

var R_RISCV_SET8 R_RISCV = 54

var R_RISCV_SET16 R_RISCV = 55

var R_RISCV_SET32 R_RISCV = 56

var R_RISCV_32_PCREL R_RISCV = 57

func (i R_RISCV) String() (_r0 string) {
	rriscvStrings := []intName{{0, moxierun.Lit("R_RISCV_NONE")}, {1, moxierun.Lit("R_RISCV_32")}, {2, moxierun.Lit("R_RISCV_64")}, {3, moxierun.Lit("R_RISCV_RELATIVE")}, {4, moxierun.Lit("R_RISCV_COPY")}, {5, moxierun.Lit("R_RISCV_JUMP_SLOT")}, {6, moxierun.Lit("R_RISCV_TLS_DTPMOD32")}, {7, moxierun.Lit("R_RISCV_TLS_DTPMOD64")}, {8, moxierun.Lit("R_RISCV_TLS_DTPREL32")}, {9, moxierun.Lit("R_RISCV_TLS_DTPREL64")}, {10, moxierun.Lit("R_RISCV_TLS_TPREL32")}, {11, moxierun.Lit("R_RISCV_TLS_TPREL64")}, {16, moxierun.Lit("R_RISCV_BRANCH")}, {17, moxierun.Lit("R_RISCV_JAL")}, {18, moxierun.Lit("R_RISCV_CALL")}, {19, moxierun.Lit("R_RISCV_CALL_PLT")}, {20, moxierun.Lit("R_RISCV_GOT_HI20")}, {21, moxierun.Lit("R_RISCV_TLS_GOT_HI20")}, {22, moxierun.Lit("R_RISCV_TLS_GD_HI20")}, {23, moxierun.Lit("R_RISCV_PCREL_HI20")}, {24, moxierun.Lit("R_RISCV_PCREL_LO12_I")}, {25, moxierun.Lit("R_RISCV_PCREL_LO12_S")}, {26, moxierun.Lit("R_RISCV_HI20")}, {27, moxierun.Lit("R_RISCV_LO12_I")}, {28, moxierun.Lit("R_RISCV_LO12_S")}, {29, moxierun.Lit("R_RISCV_TPREL_HI20")}, {30, moxierun.Lit("R_RISCV_TPREL_LO12_I")}, {31, moxierun.Lit("R_RISCV_TPREL_LO12_S")}, {32, moxierun.Lit("R_RISCV_TPREL_ADD")}, {33, moxierun.Lit("R_RISCV_ADD8")}, {34, moxierun.Lit("R_RISCV_ADD16")}, {35, moxierun.Lit("R_RISCV_ADD32")}, {36, moxierun.Lit("R_RISCV_ADD64")}, {37, moxierun.Lit("R_RISCV_SUB8")}, {38, moxierun.Lit("R_RISCV_SUB16")}, {39, moxierun.Lit("R_RISCV_SUB32")}, {40, moxierun.Lit("R_RISCV_SUB64")}, {41, moxierun.Lit("R_RISCV_GNU_VTINHERIT")}, {42, moxierun.Lit("R_RISCV_GNU_VTENTRY")}, {43, moxierun.Lit("R_RISCV_ALIGN")}, {44, moxierun.Lit("R_RISCV_RVC_BRANCH")}, {45, moxierun.Lit("R_RISCV_RVC_JUMP")}, {46, moxierun.Lit("R_RISCV_RVC_LUI")}, {47, moxierun.Lit("R_RISCV_GPREL_I")}, {48, moxierun.Lit("R_RISCV_GPREL_S")}, {49, moxierun.Lit("R_RISCV_TPREL_I")}, {50, moxierun.Lit("R_RISCV_TPREL_S")}, {51, moxierun.Lit("R_RISCV_RELAX")}, {52, moxierun.Lit("R_RISCV_SUB6")}, {53, moxierun.Lit("R_RISCV_SET6")}, {54, moxierun.Lit("R_RISCV_SET8")}, {55, moxierun.Lit("R_RISCV_SET16")}, {56, moxierun.Lit("R_RISCV_SET32")}, {57, moxierun.Lit("R_RISCV_32_PCREL")}}
	_ = rriscvStrings
	return string(stringName(uint32(i), rriscvStrings, false))
}

func (i R_RISCV) GoString() (_r0 []byte) {
	rriscvStrings := []intName{{0, moxierun.Lit("R_RISCV_NONE")}, {1, moxierun.Lit("R_RISCV_32")}, {2, moxierun.Lit("R_RISCV_64")}, {3, moxierun.Lit("R_RISCV_RELATIVE")}, {4, moxierun.Lit("R_RISCV_COPY")}, {5, moxierun.Lit("R_RISCV_JUMP_SLOT")}, {6, moxierun.Lit("R_RISCV_TLS_DTPMOD32")}, {7, moxierun.Lit("R_RISCV_TLS_DTPMOD64")}, {8, moxierun.Lit("R_RISCV_TLS_DTPREL32")}, {9, moxierun.Lit("R_RISCV_TLS_DTPREL64")}, {10, moxierun.Lit("R_RISCV_TLS_TPREL32")}, {11, moxierun.Lit("R_RISCV_TLS_TPREL64")}, {16, moxierun.Lit("R_RISCV_BRANCH")}, {17, moxierun.Lit("R_RISCV_JAL")}, {18, moxierun.Lit("R_RISCV_CALL")}, {19, moxierun.Lit("R_RISCV_CALL_PLT")}, {20, moxierun.Lit("R_RISCV_GOT_HI20")}, {21, moxierun.Lit("R_RISCV_TLS_GOT_HI20")}, {22, moxierun.Lit("R_RISCV_TLS_GD_HI20")}, {23, moxierun.Lit("R_RISCV_PCREL_HI20")}, {24, moxierun.Lit("R_RISCV_PCREL_LO12_I")}, {25, moxierun.Lit("R_RISCV_PCREL_LO12_S")}, {26, moxierun.Lit("R_RISCV_HI20")}, {27, moxierun.Lit("R_RISCV_LO12_I")}, {28, moxierun.Lit("R_RISCV_LO12_S")}, {29, moxierun.Lit("R_RISCV_TPREL_HI20")}, {30, moxierun.Lit("R_RISCV_TPREL_LO12_I")}, {31, moxierun.Lit("R_RISCV_TPREL_LO12_S")}, {32, moxierun.Lit("R_RISCV_TPREL_ADD")}, {33, moxierun.Lit("R_RISCV_ADD8")}, {34, moxierun.Lit("R_RISCV_ADD16")}, {35, moxierun.Lit("R_RISCV_ADD32")}, {36, moxierun.Lit("R_RISCV_ADD64")}, {37, moxierun.Lit("R_RISCV_SUB8")}, {38, moxierun.Lit("R_RISCV_SUB16")}, {39, moxierun.Lit("R_RISCV_SUB32")}, {40, moxierun.Lit("R_RISCV_SUB64")}, {41, moxierun.Lit("R_RISCV_GNU_VTINHERIT")}, {42, moxierun.Lit("R_RISCV_GNU_VTENTRY")}, {43, moxierun.Lit("R_RISCV_ALIGN")}, {44, moxierun.Lit("R_RISCV_RVC_BRANCH")}, {45, moxierun.Lit("R_RISCV_RVC_JUMP")}, {46, moxierun.Lit("R_RISCV_RVC_LUI")}, {47, moxierun.Lit("R_RISCV_GPREL_I")}, {48, moxierun.Lit("R_RISCV_GPREL_S")}, {49, moxierun.Lit("R_RISCV_TPREL_I")}, {50, moxierun.Lit("R_RISCV_TPREL_S")}, {51, moxierun.Lit("R_RISCV_RELAX")}, {52, moxierun.Lit("R_RISCV_SUB6")}, {53, moxierun.Lit("R_RISCV_SET6")}, {54, moxierun.Lit("R_RISCV_SET8")}, {55, moxierun.Lit("R_RISCV_SET16")}, {56, moxierun.Lit("R_RISCV_SET32")}, {57, moxierun.Lit("R_RISCV_32_PCREL")}}
	_ = rriscvStrings
	return []byte(stringName(uint32(i), rriscvStrings, true))
}

type R_390 int32

var R_390_NONE R_390 = 0

var R_390_8 R_390 = 1

var R_390_12 R_390 = 2

var R_390_16 R_390 = 3

var R_390_32 R_390 = 4

var R_390_PC32 R_390 = 5

var R_390_GOT12 R_390 = 6

var R_390_GOT32 R_390 = 7

var R_390_PLT32 R_390 = 8

var R_390_COPY R_390 = 9

var R_390_GLOB_DAT R_390 = 10

var R_390_JMP_SLOT R_390 = 11

var R_390_RELATIVE R_390 = 12

var R_390_GOTOFF R_390 = 13

var R_390_GOTPC R_390 = 14

var R_390_GOT16 R_390 = 15

var R_390_PC16 R_390 = 16

var R_390_PC16DBL R_390 = 17

var R_390_PLT16DBL R_390 = 18

var R_390_PC32DBL R_390 = 19

var R_390_PLT32DBL R_390 = 20

var R_390_GOTPCDBL R_390 = 21

var R_390_64 R_390 = 22

var R_390_PC64 R_390 = 23

var R_390_GOT64 R_390 = 24

var R_390_PLT64 R_390 = 25

var R_390_GOTENT R_390 = 26

var R_390_GOTOFF16 R_390 = 27

var R_390_GOTOFF64 R_390 = 28

var R_390_GOTPLT12 R_390 = 29

var R_390_GOTPLT16 R_390 = 30

var R_390_GOTPLT32 R_390 = 31

var R_390_GOTPLT64 R_390 = 32

var R_390_GOTPLTENT R_390 = 33

var R_390_GOTPLTOFF16 R_390 = 34

var R_390_GOTPLTOFF32 R_390 = 35

var R_390_GOTPLTOFF64 R_390 = 36

var R_390_TLS_LOAD R_390 = 37

var R_390_TLS_GDCALL R_390 = 38

var R_390_TLS_LDCALL R_390 = 39

var R_390_TLS_GD32 R_390 = 40

var R_390_TLS_GD64 R_390 = 41

var R_390_TLS_GOTIE12 R_390 = 42

var R_390_TLS_GOTIE32 R_390 = 43

var R_390_TLS_GOTIE64 R_390 = 44

var R_390_TLS_LDM32 R_390 = 45

var R_390_TLS_LDM64 R_390 = 46

var R_390_TLS_IE32 R_390 = 47

var R_390_TLS_IE64 R_390 = 48

var R_390_TLS_IEENT R_390 = 49

var R_390_TLS_LE32 R_390 = 50

var R_390_TLS_LE64 R_390 = 51

var R_390_TLS_LDO32 R_390 = 52

var R_390_TLS_LDO64 R_390 = 53

var R_390_TLS_DTPMOD R_390 = 54

var R_390_TLS_DTPOFF R_390 = 55

var R_390_TLS_TPOFF R_390 = 56

var R_390_20 R_390 = 57

var R_390_GOT20 R_390 = 58

var R_390_GOTPLT20 R_390 = 59

var R_390_TLS_GOTIE20 R_390 = 60

func (i R_390) String() (_r0 string) {
	r390Strings := []intName{{0, moxierun.Lit("R_390_NONE")}, {1, moxierun.Lit("R_390_8")}, {2, moxierun.Lit("R_390_12")}, {3, moxierun.Lit("R_390_16")}, {4, moxierun.Lit("R_390_32")}, {5, moxierun.Lit("R_390_PC32")}, {6, moxierun.Lit("R_390_GOT12")}, {7, moxierun.Lit("R_390_GOT32")}, {8, moxierun.Lit("R_390_PLT32")}, {9, moxierun.Lit("R_390_COPY")}, {10, moxierun.Lit("R_390_GLOB_DAT")}, {11, moxierun.Lit("R_390_JMP_SLOT")}, {12, moxierun.Lit("R_390_RELATIVE")}, {13, moxierun.Lit("R_390_GOTOFF")}, {14, moxierun.Lit("R_390_GOTPC")}, {15, moxierun.Lit("R_390_GOT16")}, {16, moxierun.Lit("R_390_PC16")}, {17, moxierun.Lit("R_390_PC16DBL")}, {18, moxierun.Lit("R_390_PLT16DBL")}, {19, moxierun.Lit("R_390_PC32DBL")}, {20, moxierun.Lit("R_390_PLT32DBL")}, {21, moxierun.Lit("R_390_GOTPCDBL")}, {22, moxierun.Lit("R_390_64")}, {23, moxierun.Lit("R_390_PC64")}, {24, moxierun.Lit("R_390_GOT64")}, {25, moxierun.Lit("R_390_PLT64")}, {26, moxierun.Lit("R_390_GOTENT")}, {27, moxierun.Lit("R_390_GOTOFF16")}, {28, moxierun.Lit("R_390_GOTOFF64")}, {29, moxierun.Lit("R_390_GOTPLT12")}, {30, moxierun.Lit("R_390_GOTPLT16")}, {31, moxierun.Lit("R_390_GOTPLT32")}, {32, moxierun.Lit("R_390_GOTPLT64")}, {33, moxierun.Lit("R_390_GOTPLTENT")}, {34, moxierun.Lit("R_390_GOTPLTOFF16")}, {35, moxierun.Lit("R_390_GOTPLTOFF32")}, {36, moxierun.Lit("R_390_GOTPLTOFF64")}, {37, moxierun.Lit("R_390_TLS_LOAD")}, {38, moxierun.Lit("R_390_TLS_GDCALL")}, {39, moxierun.Lit("R_390_TLS_LDCALL")}, {40, moxierun.Lit("R_390_TLS_GD32")}, {41, moxierun.Lit("R_390_TLS_GD64")}, {42, moxierun.Lit("R_390_TLS_GOTIE12")}, {43, moxierun.Lit("R_390_TLS_GOTIE32")}, {44, moxierun.Lit("R_390_TLS_GOTIE64")}, {45, moxierun.Lit("R_390_TLS_LDM32")}, {46, moxierun.Lit("R_390_TLS_LDM64")}, {47, moxierun.Lit("R_390_TLS_IE32")}, {48, moxierun.Lit("R_390_TLS_IE64")}, {49, moxierun.Lit("R_390_TLS_IEENT")}, {50, moxierun.Lit("R_390_TLS_LE32")}, {51, moxierun.Lit("R_390_TLS_LE64")}, {52, moxierun.Lit("R_390_TLS_LDO32")}, {53, moxierun.Lit("R_390_TLS_LDO64")}, {54, moxierun.Lit("R_390_TLS_DTPMOD")}, {55, moxierun.Lit("R_390_TLS_DTPOFF")}, {56, moxierun.Lit("R_390_TLS_TPOFF")}, {57, moxierun.Lit("R_390_20")}, {58, moxierun.Lit("R_390_GOT20")}, {59, moxierun.Lit("R_390_GOTPLT20")}, {60, moxierun.Lit("R_390_TLS_GOTIE20")}}
	_ = r390Strings
	return string(stringName(uint32(i), r390Strings, false))
}

func (i R_390) GoString() (_r0 []byte) {
	r390Strings := []intName{{0, moxierun.Lit("R_390_NONE")}, {1, moxierun.Lit("R_390_8")}, {2, moxierun.Lit("R_390_12")}, {3, moxierun.Lit("R_390_16")}, {4, moxierun.Lit("R_390_32")}, {5, moxierun.Lit("R_390_PC32")}, {6, moxierun.Lit("R_390_GOT12")}, {7, moxierun.Lit("R_390_GOT32")}, {8, moxierun.Lit("R_390_PLT32")}, {9, moxierun.Lit("R_390_COPY")}, {10, moxierun.Lit("R_390_GLOB_DAT")}, {11, moxierun.Lit("R_390_JMP_SLOT")}, {12, moxierun.Lit("R_390_RELATIVE")}, {13, moxierun.Lit("R_390_GOTOFF")}, {14, moxierun.Lit("R_390_GOTPC")}, {15, moxierun.Lit("R_390_GOT16")}, {16, moxierun.Lit("R_390_PC16")}, {17, moxierun.Lit("R_390_PC16DBL")}, {18, moxierun.Lit("R_390_PLT16DBL")}, {19, moxierun.Lit("R_390_PC32DBL")}, {20, moxierun.Lit("R_390_PLT32DBL")}, {21, moxierun.Lit("R_390_GOTPCDBL")}, {22, moxierun.Lit("R_390_64")}, {23, moxierun.Lit("R_390_PC64")}, {24, moxierun.Lit("R_390_GOT64")}, {25, moxierun.Lit("R_390_PLT64")}, {26, moxierun.Lit("R_390_GOTENT")}, {27, moxierun.Lit("R_390_GOTOFF16")}, {28, moxierun.Lit("R_390_GOTOFF64")}, {29, moxierun.Lit("R_390_GOTPLT12")}, {30, moxierun.Lit("R_390_GOTPLT16")}, {31, moxierun.Lit("R_390_GOTPLT32")}, {32, moxierun.Lit("R_390_GOTPLT64")}, {33, moxierun.Lit("R_390_GOTPLTENT")}, {34, moxierun.Lit("R_390_GOTPLTOFF16")}, {35, moxierun.Lit("R_390_GOTPLTOFF32")}, {36, moxierun.Lit("R_390_GOTPLTOFF64")}, {37, moxierun.Lit("R_390_TLS_LOAD")}, {38, moxierun.Lit("R_390_TLS_GDCALL")}, {39, moxierun.Lit("R_390_TLS_LDCALL")}, {40, moxierun.Lit("R_390_TLS_GD32")}, {41, moxierun.Lit("R_390_TLS_GD64")}, {42, moxierun.Lit("R_390_TLS_GOTIE12")}, {43, moxierun.Lit("R_390_TLS_GOTIE32")}, {44, moxierun.Lit("R_390_TLS_GOTIE64")}, {45, moxierun.Lit("R_390_TLS_LDM32")}, {46, moxierun.Lit("R_390_TLS_LDM64")}, {47, moxierun.Lit("R_390_TLS_IE32")}, {48, moxierun.Lit("R_390_TLS_IE64")}, {49, moxierun.Lit("R_390_TLS_IEENT")}, {50, moxierun.Lit("R_390_TLS_LE32")}, {51, moxierun.Lit("R_390_TLS_LE64")}, {52, moxierun.Lit("R_390_TLS_LDO32")}, {53, moxierun.Lit("R_390_TLS_LDO64")}, {54, moxierun.Lit("R_390_TLS_DTPMOD")}, {55, moxierun.Lit("R_390_TLS_DTPOFF")}, {56, moxierun.Lit("R_390_TLS_TPOFF")}, {57, moxierun.Lit("R_390_20")}, {58, moxierun.Lit("R_390_GOT20")}, {59, moxierun.Lit("R_390_GOTPLT20")}, {60, moxierun.Lit("R_390_TLS_GOTIE20")}}
	_ = r390Strings
	return []byte(stringName(uint32(i), r390Strings, true))
}

type R_SPARC int32

var R_SPARC_NONE R_SPARC = 0

var R_SPARC_8 R_SPARC = 1

var R_SPARC_16 R_SPARC = 2

var R_SPARC_32 R_SPARC = 3

var R_SPARC_DISP8 R_SPARC = 4

var R_SPARC_DISP16 R_SPARC = 5

var R_SPARC_DISP32 R_SPARC = 6

var R_SPARC_WDISP30 R_SPARC = 7

var R_SPARC_WDISP22 R_SPARC = 8

var R_SPARC_HI22 R_SPARC = 9

var R_SPARC_22 R_SPARC = 10

var R_SPARC_13 R_SPARC = 11

var R_SPARC_LO10 R_SPARC = 12

var R_SPARC_GOT10 R_SPARC = 13

var R_SPARC_GOT13 R_SPARC = 14

var R_SPARC_GOT22 R_SPARC = 15

var R_SPARC_PC10 R_SPARC = 16

var R_SPARC_PC22 R_SPARC = 17

var R_SPARC_WPLT30 R_SPARC = 18

var R_SPARC_COPY R_SPARC = 19

var R_SPARC_GLOB_DAT R_SPARC = 20

var R_SPARC_JMP_SLOT R_SPARC = 21

var R_SPARC_RELATIVE R_SPARC = 22

var R_SPARC_UA32 R_SPARC = 23

var R_SPARC_PLT32 R_SPARC = 24

var R_SPARC_HIPLT22 R_SPARC = 25

var R_SPARC_LOPLT10 R_SPARC = 26

var R_SPARC_PCPLT32 R_SPARC = 27

var R_SPARC_PCPLT22 R_SPARC = 28

var R_SPARC_PCPLT10 R_SPARC = 29

var R_SPARC_10 R_SPARC = 30

var R_SPARC_11 R_SPARC = 31

var R_SPARC_64 R_SPARC = 32

var R_SPARC_OLO10 R_SPARC = 33

var R_SPARC_HH22 R_SPARC = 34

var R_SPARC_HM10 R_SPARC = 35

var R_SPARC_LM22 R_SPARC = 36

var R_SPARC_PC_HH22 R_SPARC = 37

var R_SPARC_PC_HM10 R_SPARC = 38

var R_SPARC_PC_LM22 R_SPARC = 39

var R_SPARC_WDISP16 R_SPARC = 40

var R_SPARC_WDISP19 R_SPARC = 41

var R_SPARC_GLOB_JMP R_SPARC = 42

var R_SPARC_7 R_SPARC = 43

var R_SPARC_5 R_SPARC = 44

var R_SPARC_6 R_SPARC = 45

var R_SPARC_DISP64 R_SPARC = 46

var R_SPARC_PLT64 R_SPARC = 47

var R_SPARC_HIX22 R_SPARC = 48

var R_SPARC_LOX10 R_SPARC = 49

var R_SPARC_H44 R_SPARC = 50

var R_SPARC_M44 R_SPARC = 51

var R_SPARC_L44 R_SPARC = 52

var R_SPARC_REGISTER R_SPARC = 53

var R_SPARC_UA64 R_SPARC = 54

var R_SPARC_UA16 R_SPARC = 55

func (i R_SPARC) String() (_r0 string) {
	rsparcStrings := []intName{{0, moxierun.Lit("R_SPARC_NONE")}, {1, moxierun.Lit("R_SPARC_8")}, {2, moxierun.Lit("R_SPARC_16")}, {3, moxierun.Lit("R_SPARC_32")}, {4, moxierun.Lit("R_SPARC_DISP8")}, {5, moxierun.Lit("R_SPARC_DISP16")}, {6, moxierun.Lit("R_SPARC_DISP32")}, {7, moxierun.Lit("R_SPARC_WDISP30")}, {8, moxierun.Lit("R_SPARC_WDISP22")}, {9, moxierun.Lit("R_SPARC_HI22")}, {10, moxierun.Lit("R_SPARC_22")}, {11, moxierun.Lit("R_SPARC_13")}, {12, moxierun.Lit("R_SPARC_LO10")}, {13, moxierun.Lit("R_SPARC_GOT10")}, {14, moxierun.Lit("R_SPARC_GOT13")}, {15, moxierun.Lit("R_SPARC_GOT22")}, {16, moxierun.Lit("R_SPARC_PC10")}, {17, moxierun.Lit("R_SPARC_PC22")}, {18, moxierun.Lit("R_SPARC_WPLT30")}, {19, moxierun.Lit("R_SPARC_COPY")}, {20, moxierun.Lit("R_SPARC_GLOB_DAT")}, {21, moxierun.Lit("R_SPARC_JMP_SLOT")}, {22, moxierun.Lit("R_SPARC_RELATIVE")}, {23, moxierun.Lit("R_SPARC_UA32")}, {24, moxierun.Lit("R_SPARC_PLT32")}, {25, moxierun.Lit("R_SPARC_HIPLT22")}, {26, moxierun.Lit("R_SPARC_LOPLT10")}, {27, moxierun.Lit("R_SPARC_PCPLT32")}, {28, moxierun.Lit("R_SPARC_PCPLT22")}, {29, moxierun.Lit("R_SPARC_PCPLT10")}, {30, moxierun.Lit("R_SPARC_10")}, {31, moxierun.Lit("R_SPARC_11")}, {32, moxierun.Lit("R_SPARC_64")}, {33, moxierun.Lit("R_SPARC_OLO10")}, {34, moxierun.Lit("R_SPARC_HH22")}, {35, moxierun.Lit("R_SPARC_HM10")}, {36, moxierun.Lit("R_SPARC_LM22")}, {37, moxierun.Lit("R_SPARC_PC_HH22")}, {38, moxierun.Lit("R_SPARC_PC_HM10")}, {39, moxierun.Lit("R_SPARC_PC_LM22")}, {40, moxierun.Lit("R_SPARC_WDISP16")}, {41, moxierun.Lit("R_SPARC_WDISP19")}, {42, moxierun.Lit("R_SPARC_GLOB_JMP")}, {43, moxierun.Lit("R_SPARC_7")}, {44, moxierun.Lit("R_SPARC_5")}, {45, moxierun.Lit("R_SPARC_6")}, {46, moxierun.Lit("R_SPARC_DISP64")}, {47, moxierun.Lit("R_SPARC_PLT64")}, {48, moxierun.Lit("R_SPARC_HIX22")}, {49, moxierun.Lit("R_SPARC_LOX10")}, {50, moxierun.Lit("R_SPARC_H44")}, {51, moxierun.Lit("R_SPARC_M44")}, {52, moxierun.Lit("R_SPARC_L44")}, {53, moxierun.Lit("R_SPARC_REGISTER")}, {54, moxierun.Lit("R_SPARC_UA64")}, {55, moxierun.Lit("R_SPARC_UA16")}}
	_ = rsparcStrings
	return string(stringName(uint32(i), rsparcStrings, false))
}

func (i R_SPARC) GoString() (_r0 []byte) {
	rsparcStrings := []intName{{0, moxierun.Lit("R_SPARC_NONE")}, {1, moxierun.Lit("R_SPARC_8")}, {2, moxierun.Lit("R_SPARC_16")}, {3, moxierun.Lit("R_SPARC_32")}, {4, moxierun.Lit("R_SPARC_DISP8")}, {5, moxierun.Lit("R_SPARC_DISP16")}, {6, moxierun.Lit("R_SPARC_DISP32")}, {7, moxierun.Lit("R_SPARC_WDISP30")}, {8, moxierun.Lit("R_SPARC_WDISP22")}, {9, moxierun.Lit("R_SPARC_HI22")}, {10, moxierun.Lit("R_SPARC_22")}, {11, moxierun.Lit("R_SPARC_13")}, {12, moxierun.Lit("R_SPARC_LO10")}, {13, moxierun.Lit("R_SPARC_GOT10")}, {14, moxierun.Lit("R_SPARC_GOT13")}, {15, moxierun.Lit("R_SPARC_GOT22")}, {16, moxierun.Lit("R_SPARC_PC10")}, {17, moxierun.Lit("R_SPARC_PC22")}, {18, moxierun.Lit("R_SPARC_WPLT30")}, {19, moxierun.Lit("R_SPARC_COPY")}, {20, moxierun.Lit("R_SPARC_GLOB_DAT")}, {21, moxierun.Lit("R_SPARC_JMP_SLOT")}, {22, moxierun.Lit("R_SPARC_RELATIVE")}, {23, moxierun.Lit("R_SPARC_UA32")}, {24, moxierun.Lit("R_SPARC_PLT32")}, {25, moxierun.Lit("R_SPARC_HIPLT22")}, {26, moxierun.Lit("R_SPARC_LOPLT10")}, {27, moxierun.Lit("R_SPARC_PCPLT32")}, {28, moxierun.Lit("R_SPARC_PCPLT22")}, {29, moxierun.Lit("R_SPARC_PCPLT10")}, {30, moxierun.Lit("R_SPARC_10")}, {31, moxierun.Lit("R_SPARC_11")}, {32, moxierun.Lit("R_SPARC_64")}, {33, moxierun.Lit("R_SPARC_OLO10")}, {34, moxierun.Lit("R_SPARC_HH22")}, {35, moxierun.Lit("R_SPARC_HM10")}, {36, moxierun.Lit("R_SPARC_LM22")}, {37, moxierun.Lit("R_SPARC_PC_HH22")}, {38, moxierun.Lit("R_SPARC_PC_HM10")}, {39, moxierun.Lit("R_SPARC_PC_LM22")}, {40, moxierun.Lit("R_SPARC_WDISP16")}, {41, moxierun.Lit("R_SPARC_WDISP19")}, {42, moxierun.Lit("R_SPARC_GLOB_JMP")}, {43, moxierun.Lit("R_SPARC_7")}, {44, moxierun.Lit("R_SPARC_5")}, {45, moxierun.Lit("R_SPARC_6")}, {46, moxierun.Lit("R_SPARC_DISP64")}, {47, moxierun.Lit("R_SPARC_PLT64")}, {48, moxierun.Lit("R_SPARC_HIX22")}, {49, moxierun.Lit("R_SPARC_LOX10")}, {50, moxierun.Lit("R_SPARC_H44")}, {51, moxierun.Lit("R_SPARC_M44")}, {52, moxierun.Lit("R_SPARC_L44")}, {53, moxierun.Lit("R_SPARC_REGISTER")}, {54, moxierun.Lit("R_SPARC_UA64")}, {55, moxierun.Lit("R_SPARC_UA16")}}
	_ = rsparcStrings
	return []byte(stringName(uint32(i), rsparcStrings, true))
}

var ARM_MAGIC_TRAMP_NUMBER int32 = 0x5c000003

type Section32 struct {
	Name      uint32
	Type      uint32
	Flags     uint32
	Addr      uint32
	Off       uint32
	Size      uint32
	Link      uint32
	Info      uint32
	Addralign uint32
	Entsize   uint32
}

type Prog32 struct {
	Type   uint32
	Off    uint32
	Vaddr  uint32
	Paddr  uint32
	Filesz uint32
	Memsz  uint32
	Flags  uint32
	Align  uint32
}

type Dyn32 struct {
	Tag int32
	Val uint32
}

type Chdr32 struct {
	Type      uint32
	Size      uint32
	Addralign uint32
}

type Rel32 struct {
	Off  uint32
	Info uint32
}

type Rela32 struct {
	Off    uint32
	Info   uint32
	Addend int32
}

func R_SYM32(info uint32) (_r0 uint32) { return info >> 8 }

func R_TYPE32(info uint32) (_r0 uint32) { return info & 0xff }

func R_INFO32(sym uint32, typ uint32) (_r0 uint32) { return sym<<8 | typ }

type Sym32 struct {
	Name  uint32
	Value uint32
	Size  uint32
	Info  uint8
	Other uint8
	Shndx uint16
}

var Sym32Size int32 = 16

func ST_BIND(info uint8) (_r0 SymBind) { return SymBind(info >> 4) }

func ST_TYPE(info uint8) (_r0 SymType) { return SymType(info & 0xF) }

func ST_INFO(bind SymBind, typ SymType) (_r0 uint8) {
	return uint8(bind)<<4 | uint8(typ)&0xf
}

func ST_VISIBILITY(other uint8) (_r0 SymVis) { return SymVis(other & 3) }

type Section64 struct {
	Name      uint32
	Type      uint32
	Flags     uint64
	Addr      uint64
	Off       uint64
	Size      uint64
	Link      uint32
	Info      uint32
	Addralign uint64
	Entsize   uint64
}

type Prog64 struct {
	Type   uint32
	Flags  uint32
	Off    uint64
	Vaddr  uint64
	Paddr  uint64
	Filesz uint64
	Memsz  uint64
	Align  uint64
}

type Dyn64 struct {
	Tag int64
	Val uint64
}

type Chdr64 struct {
	Type      uint32
	_         uint32
	Size      uint64
	Addralign uint64
}

type Rel64 struct {
	Off  uint64
	Info uint64
}

type Rela64 struct {
	Off    uint64
	Info   uint64
	Addend int64
}

func R_SYM64(info uint64) (_r0 uint32) { return uint32(info >> 32) }

func R_TYPE64(info uint64) (_r0 uint32) { return uint32(info) }

func R_INFO(sym uint32, typ uint32) (_r0 uint64) {
	return uint64(sym)<<32 | uint64(typ)
}

type Sym64 struct {
	Name  uint32
	Info  uint8
	Other uint8
	Shndx uint16
	Value uint64
	Size  uint64
}

var Sym64Size int32 = 24

type intName struct {
	i uint32
	s []byte
}

type DynamicVersionFlag uint16

var VER_FLG_BASE DynamicVersionFlag = 0x1

var VER_FLG_WEAK DynamicVersionFlag = 0x2

var VER_FLG_INFO DynamicVersionFlag = 0x4

func stringName(i uint32, names []intName, goSyntax bool) (_r0 []byte) {
	for _, n := range names {
		_ = n
		if n.i == i {
			if goSyntax {
				return []byte(moxierun.Concat(moxierun.Lit("elf."), []byte(n.s)))
			}
			return []byte(n.s)
		}
	}

	for j := int32(int32(len(names)) - 1); j >= 0; j-- {
		n := names[j]
		_ = n
		if n.i < i {
			s := n.s
			_ = s
			if goSyntax {
				s = moxierun.Concat(moxierun.Lit("elf."), []byte(s))
			}
			return []byte(moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("+"), []byte(strconv.FormatUint(uint64(i-n.i), 10))}))
		}
	}
	return []byte(strconv.FormatUint(uint64(i), 10))
}

func flagName(i uint32, names []intName, goSyntax bool) (_r0 []byte) {
	s := moxierun.Lit("")
	_ = s
	for _, n := range names {
		_ = n
		if n.i&i == n.i {
			if int32(len(s)) > 0 {
				s = moxierun.Concat([]byte(s), moxierun.Lit("+"))
			}
			if goSyntax {
				s = moxierun.Concat([]byte(s), moxierun.Lit("elf."))
			}
			s = moxierun.Concat([]byte(s), []byte(n.s))
			i -= n.i
		}
	}
	if int32(len(s)) == 0 {
		return []byte(moxierun.Concat(moxierun.Lit("0x"), []byte(strconv.FormatUint(uint64(i), 16))))
	}
	if i != 0 {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("+0x"), []byte(strconv.FormatUint(uint64(i), 16))})
	}
	return []byte(s)
}

//mxtogo:generated stringer
func (v Section32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Prog32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Dyn32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Chdr32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Rel32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Rela32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Sym32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Section64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Prog64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Dyn64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Chdr64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Rel64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Rela64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Sym64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v intName) String() string {
	return string(moxierun.Render(v))
}
