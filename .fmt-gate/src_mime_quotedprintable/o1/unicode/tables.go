package unicode

import "moxieout/moxierun"

var Version = moxierun.Lit("15.0.0")

func Categories() (cats map[string]*RangeTable) {
	return map[string]*RangeTable{"C": C(), "Cc": Cc(), "Cf": Cf(), "Cn": Cn(), "Co": Co(), "Cs": Cs(), "L": L(), "LC": LC(), "Ll": Ll(), "Lm": Lm(), "Lo": Lo(), "Lt": Lt(), "Lu": Lu(), "M": M(), "Mc": Mc(), "Me": Me(), "Mn": Mn(), "N": N(), "Nd": Nd(), "Nl": Nl(), "No": No(), "P": P(), "Pc": Pc(), "Pd": Pd(), "Pe": Pe(), "Pf": Pf(), "Pi": Pi(), "Po": Po(), "Ps": Ps(), "S": S(), "Sc": Sc(), "Sk": Sk(), "Sm": Sm(), "So": So(), "Z": Z(), "Zl": Zl(), "Zp": Zp(), "Zs": Zs()}
}

func CategoryAliases() (aliases map[string][]byte) {
	return map[string][]byte{"Cased_Letter": moxierun.Lit("LC"), "Close_Punctuation": moxierun.Lit("Pe"), "Combining_Mark": moxierun.Lit("M"), "Connector_Punctuation": moxierun.Lit("Pc"), "Control": moxierun.Lit("Cc"), "Currency_Symbol": moxierun.Lit("Sc"), "Dash_Punctuation": moxierun.Lit("Pd"), "Decimal_Number": moxierun.Lit("Nd"), "Enclosing_Mark": moxierun.Lit("Me"), "Final_Punctuation": moxierun.Lit("Pf"), "Format": moxierun.Lit("Cf"), "Initial_Punctuation": moxierun.Lit("Pi"), "Letter": moxierun.Lit("L"), "Letter_Number": moxierun.Lit("Nl"), "Line_Separator": moxierun.Lit("Zl"), "Lowercase_Letter": moxierun.Lit("Ll"), "Mark": moxierun.Lit("M"), "Math_Symbol": moxierun.Lit("Sm"), "Modifier_Letter": moxierun.Lit("Lm"), "Modifier_Symbol": moxierun.Lit("Sk"), "Nonspacing_Mark": moxierun.Lit("Mn"), "Number": moxierun.Lit("N"), "Open_Punctuation": moxierun.Lit("Ps"), "Other": moxierun.Lit("C"), "Other_Letter": moxierun.Lit("Lo"), "Other_Number": moxierun.Lit("No"), "Other_Punctuation": moxierun.Lit("Po"), "Other_Symbol": moxierun.Lit("So"), "Paragraph_Separator": moxierun.Lit("Zp"), "Private_Use": moxierun.Lit("Co"), "Punctuation": moxierun.Lit("P"), "Separator": moxierun.Lit("Z"), "Space_Separator": moxierun.Lit("Zs"), "Spacing_Mark": moxierun.Lit("Mc"), "Surrogate": moxierun.Lit("Cs"), "Symbol": moxierun.Lit("S"), "Titlecase_Letter": moxierun.Lit("Lt"), "Unassigned": moxierun.Lit("Cn"), "Uppercase_Letter": moxierun.Lit("Lu"), "cntrl": moxierun.Lit("Cc"), "digit": moxierun.Lit("Nd"), "punct": moxierun.Lit("P")}
}

var _C_r16 []Range16

var _C_r32 []Range32

func _C() (rt *RangeTable) {
	return &RangeTable{R16: _C_r16, R32: _C_r32, LatinOffset: 2}
}

var _Cc_r16 []Range16

func _Cc() (rt *RangeTable) { return &RangeTable{R16: _Cc_r16, LatinOffset: 2} }

var _Cf_r16 []Range16

var _Cf_r32 []Range32

func _Cf() (rt *RangeTable) { return &RangeTable{R16: _Cf_r16, R32: _Cf_r32} }

var _Cn_r16 []Range16

var _Cn_r32 []Range32

func _Cn() (rt *RangeTable) { return &RangeTable{R16: _Cn_r16, R32: _Cn_r32} }

var _Co_r16 []Range16

var _Co_r32 []Range32

func _Co() (rt *RangeTable) { return &RangeTable{R16: _Co_r16, R32: _Co_r32} }

var _Cs_r16 []Range16

func _Cs() (rt *RangeTable) { return &RangeTable{R16: _Cs_r16} }

var _L_r16 []Range16

var _L_r32 []Range32

func _L() (rt *RangeTable) {
	return &RangeTable{R16: _L_r16, R32: _L_r32, LatinOffset: 6}
}

var _LC_r16 []Range16

var _LC_r32 []Range32

func _LC() (rt *RangeTable) {
	return &RangeTable{R16: _LC_r16, R32: _LC_r32, LatinOffset: 5}
}

var _Ll_r16 []Range16

var _Ll_r32 []Range32

func _Ll() (rt *RangeTable) {
	return &RangeTable{R16: _Ll_r16, R32: _Ll_r32, LatinOffset: 4}
}

var _Lm_r16 []Range16

var _Lm_r32 []Range32

func _Lm() (rt *RangeTable) { return &RangeTable{R16: _Lm_r16, R32: _Lm_r32} }

var _Lo_r16 []Range16

var _Lo_r32 []Range32

func _Lo() (rt *RangeTable) {
	return &RangeTable{R16: _Lo_r16, R32: _Lo_r32, LatinOffset: 1}
}

var _Lt_r16 []Range16

func _Lt() (rt *RangeTable) { return &RangeTable{R16: _Lt_r16} }

var _Lu_r16 []Range16

var _Lu_r32 []Range32

func _Lu() (rt *RangeTable) {
	return &RangeTable{R16: _Lu_r16, R32: _Lu_r32, LatinOffset: 3}
}

var _M_r16 []Range16

var _M_r32 []Range32

func _M() (rt *RangeTable) { return &RangeTable{R16: _M_r16, R32: _M_r32} }

var _Mc_r16 []Range16

var _Mc_r32 []Range32

func _Mc() (rt *RangeTable) { return &RangeTable{R16: _Mc_r16, R32: _Mc_r32} }

var _Me_r16 []Range16

func _Me() (rt *RangeTable) { return &RangeTable{R16: _Me_r16} }

var _Mn_r16 []Range16

var _Mn_r32 []Range32

func _Mn() (rt *RangeTable) { return &RangeTable{R16: _Mn_r16, R32: _Mn_r32} }

var _N_r16 []Range16

var _N_r32 []Range32

func _N() (rt *RangeTable) {
	return &RangeTable{R16: _N_r16, R32: _N_r32, LatinOffset: 4}
}

var _Nd_r16 []Range16

var _Nd_r32 []Range32

func _Nd() (rt *RangeTable) {
	return &RangeTable{R16: _Nd_r16, R32: _Nd_r32, LatinOffset: 1}
}

var _Nl_r16 []Range16

var _Nl_r32 []Range32

func _Nl() (rt *RangeTable) { return &RangeTable{R16: _Nl_r16, R32: _Nl_r32} }

var _No_r16 []Range16

var _No_r32 []Range32

func _No() (rt *RangeTable) {
	return &RangeTable{R16: _No_r16, R32: _No_r32, LatinOffset: 3}
}

var _P_r16 []Range16

var _P_r32 []Range32

func _P() (rt *RangeTable) {
	return &RangeTable{R16: _P_r16, R32: _P_r32, LatinOffset: 11}
}

var _Pc_r16 []Range16

func _Pc() (rt *RangeTable) { return &RangeTable{R16: _Pc_r16} }

var _Pd_r16 []Range16

var _Pd_r32 []Range32

func _Pd() (rt *RangeTable) { return &RangeTable{R16: _Pd_r16, R32: _Pd_r32} }

var _Pe_r16 []Range16

func _Pe() (rt *RangeTable) { return &RangeTable{R16: _Pe_r16, LatinOffset: 1} }

var _Pf_r16 []Range16

func _Pf() (rt *RangeTable) { return &RangeTable{R16: _Pf_r16} }

var _Pi_r16 []Range16

func _Pi() (rt *RangeTable) { return &RangeTable{R16: _Pi_r16} }

var _Po_r16 []Range16

var _Po_r32 []Range32

func _Po() (rt *RangeTable) {
	return &RangeTable{R16: _Po_r16, R32: _Po_r32, LatinOffset: 8}
}

var _Ps_r16 []Range16

func _Ps() (rt *RangeTable) { return &RangeTable{R16: _Ps_r16, LatinOffset: 1} }

var _S_r16 []Range16

var _S_r32 []Range32

func _S() (rt *RangeTable) {
	return &RangeTable{R16: _S_r16, R32: _S_r32, LatinOffset: 10}
}

var _Sc_r16 []Range16

var _Sc_r32 []Range32

func _Sc() (rt *RangeTable) {
	return &RangeTable{R16: _Sc_r16, R32: _Sc_r32, LatinOffset: 2}
}

var _Sk_r16 []Range16

var _Sk_r32 []Range32

func _Sk() (rt *RangeTable) {
	return &RangeTable{R16: _Sk_r16, R32: _Sk_r32, LatinOffset: 3}
}

var _Sm_r16 []Range16

var _Sm_r32 []Range32

func _Sm() (rt *RangeTable) {
	return &RangeTable{R16: _Sm_r16, R32: _Sm_r32, LatinOffset: 5}
}

var _So_r16 []Range16

var _So_r32 []Range32

func _So() (rt *RangeTable) {
	return &RangeTable{R16: _So_r16, R32: _So_r32, LatinOffset: 2}
}

var _Z_r16 []Range16

func _Z() (rt *RangeTable) { return &RangeTable{R16: _Z_r16, LatinOffset: 1} }

var _Zl_r16 []Range16

func _Zl() (rt *RangeTable) { return &RangeTable{R16: _Zl_r16} }

var _Zp_r16 []Range16

func _Zp() (rt *RangeTable) { return &RangeTable{R16: _Zp_r16} }

var _Zs_r16 []Range16

func _Zs() (rt *RangeTable) { return &RangeTable{R16: _Zs_r16, LatinOffset: 1} }

func Cc() (rt *RangeTable) { return _Cc() }

func Cf() (rt *RangeTable) { return _Cf() }

func Cn() (rt *RangeTable) { return _Cn() }

func Co() (rt *RangeTable) { return _Co() }

func Cs() (rt *RangeTable) { return _Cs() }

func Digit() (rt *RangeTable) { return _Nd() }

func Nd() (rt *RangeTable) { return _Nd() }

func LC() (rt *RangeTable) { return _LC() }

func Letter() (rt *RangeTable) { return _L() }

func L() (rt *RangeTable) { return _L() }

func Lm() (rt *RangeTable) { return _Lm() }

func Lo() (rt *RangeTable) { return _Lo() }

func Lower() (rt *RangeTable) { return _Ll() }

func Ll() (rt *RangeTable) { return _Ll() }

func Mark() (rt *RangeTable) { return _M() }

func M() (rt *RangeTable) { return _M() }

func Mc() (rt *RangeTable) { return _Mc() }

func Me() (rt *RangeTable) { return _Me() }

func Mn() (rt *RangeTable) { return _Mn() }

func Nl() (rt *RangeTable) { return _Nl() }

func No() (rt *RangeTable) { return _No() }

func Number() (rt *RangeTable) { return _N() }

func N() (rt *RangeTable) { return _N() }

func Other() (rt *RangeTable) { return _C() }

func C() (rt *RangeTable) { return _C() }

func Pc() (rt *RangeTable) { return _Pc() }

func Pd() (rt *RangeTable) { return _Pd() }

func Pe() (rt *RangeTable) { return _Pe() }

func Pf() (rt *RangeTable) { return _Pf() }

func Pi() (rt *RangeTable) { return _Pi() }

func Po() (rt *RangeTable) { return _Po() }

func Ps() (rt *RangeTable) { return _Ps() }

func Punct() (rt *RangeTable) { return _P() }

func P() (rt *RangeTable) { return _P() }

func Sc() (rt *RangeTable) { return _Sc() }

func Sk() (rt *RangeTable) { return _Sk() }

func Sm() (rt *RangeTable) { return _Sm() }

func So() (rt *RangeTable) { return _So() }

func Space() (rt *RangeTable) { return _Z() }

func Z() (rt *RangeTable) { return _Z() }

func Symbol() (rt *RangeTable) { return _S() }

func S() (rt *RangeTable) { return _S() }

func Title() (rt *RangeTable) { return _Lt() }

func Lt() (rt *RangeTable) { return _Lt() }

func Upper() (rt *RangeTable) { return _Lu() }

func Lu() (rt *RangeTable) { return _Lu() }

func Zl() (rt *RangeTable) { return _Zl() }

func Zp() (rt *RangeTable) { return _Zp() }

func Zs() (rt *RangeTable) { return _Zs() }

func Scripts() (scripts map[string]*RangeTable) {
	return map[string]*RangeTable{"Adlam": Adlam(), "Ahom": Ahom(), "Anatolian_Hieroglyphs": Anatolian_Hieroglyphs(), "Arabic": Arabic(), "Armenian": Armenian(), "Avestan": Avestan(), "Balinese": Balinese(), "Bamum": Bamum(), "Bassa_Vah": Bassa_Vah(), "Batak": Batak(), "Bengali": Bengali(), "Bhaiksuki": Bhaiksuki(), "Bopomofo": Bopomofo(), "Brahmi": Brahmi(), "Braille": Braille(), "Buginese": Buginese(), "Buhid": Buhid(), "Canadian_Aboriginal": Canadian_Aboriginal(), "Carian": Carian(), "Caucasian_Albanian": Caucasian_Albanian(), "Chakma": Chakma(), "Cham": Cham(), "Cherokee": Cherokee(), "Chorasmian": Chorasmian(), "Common": Common(), "Coptic": Coptic(), "Cuneiform": Cuneiform(), "Cypriot": Cypriot(), "Cypro_Minoan": Cypro_Minoan(), "Cyrillic": Cyrillic(), "Deseret": Deseret(), "Devanagari": Devanagari(), "Dives_Akuru": Dives_Akuru(), "Dogra": Dogra(), "Duployan": Duployan(), "Egyptian_Hieroglyphs": Egyptian_Hieroglyphs(), "Elbasan": Elbasan(), "Elymaic": Elymaic(), "Ethiopic": Ethiopic(), "Georgian": Georgian(), "Glagolitic": Glagolitic(), "Gothic": Gothic(), "Grantha": Grantha(), "Greek": Greek(), "Gujarati": Gujarati(), "Gunjala_Gondi": Gunjala_Gondi(), "Gurmukhi": Gurmukhi(), "Han": Han(), "Hangul": Hangul(), "Hanifi_Rohingya": Hanifi_Rohingya(), "Hanunoo": Hanunoo(), "Hatran": Hatran(), "Hebrew": Hebrew(), "Hiragana": Hiragana(), "Imperial_Aramaic": Imperial_Aramaic(), "Inherited": Inherited(), "Inscriptional_Pahlavi": Inscriptional_Pahlavi(), "Inscriptional_Parthian": Inscriptional_Parthian(), "Javanese": Javanese(), "Kaithi": Kaithi(), "Kannada": Kannada(), "Katakana": Katakana(), "Kawi": Kawi(), "Kayah_Li": Kayah_Li(), "Kharoshthi": Kharoshthi(), "Khitan_Small_Script": Khitan_Small_Script(), "Khmer": Khmer(), "Khojki": Khojki(), "Khudawadi": Khudawadi(), "Lao": Lao(), "Latin": Latin(), "Lepcha": Lepcha(), "Limbu": Limbu(), "Linear_A": Linear_A(), "Linear_B": Linear_B(), "Lisu": Lisu(), "Lycian": Lycian(), "Lydian": Lydian(), "Mahajani": Mahajani(), "Makasar": Makasar(), "Malayalam": Malayalam(), "Mandaic": Mandaic(), "Manichaean": Manichaean(), "Marchen": Marchen(), "Masaram_Gondi": Masaram_Gondi(), "Medefaidrin": Medefaidrin(), "Meetei_Mayek": Meetei_Mayek(), "Mende_Kikakui": Mende_Kikakui(), "Meroitic_Cursive": Meroitic_Cursive(), "Meroitic_Hieroglyphs": Meroitic_Hieroglyphs(), "Miao": Miao(), "Modi": Modi(), "Mongolian": Mongolian(), "Mro": Mro(), "Multani": Multani(), "Myanmar": Myanmar(), "Nabataean": Nabataean(), "Nag_Mundari": Nag_Mundari(), "Nandinagari": Nandinagari(), "New_Tai_Lue": New_Tai_Lue(), "Newa": Newa(), "Nko": Nko(), "Nushu": Nushu(), "Nyiakeng_Puachue_Hmong": Nyiakeng_Puachue_Hmong(), "Ogham": Ogham(), "Ol_Chiki": Ol_Chiki(), "Old_Hungarian": Old_Hungarian(), "Old_Italic": Old_Italic(), "Old_North_Arabian": Old_North_Arabian(), "Old_Permic": Old_Permic(), "Old_Persian": Old_Persian(), "Old_Sogdian": Old_Sogdian(), "Old_South_Arabian": Old_South_Arabian(), "Old_Turkic": Old_Turkic(), "Old_Uyghur": Old_Uyghur(), "Oriya": Oriya(), "Osage": Osage(), "Osmanya": Osmanya(), "Pahawh_Hmong": Pahawh_Hmong(), "Palmyrene": Palmyrene(), "Pau_Cin_Hau": Pau_Cin_Hau(), "Phags_Pa": Phags_Pa(), "Phoenician": Phoenician(), "Psalter_Pahlavi": Psalter_Pahlavi(), "Rejang": Rejang(), "Runic": Runic(), "Samaritan": Samaritan(), "Saurashtra": Saurashtra(), "Sharada": Sharada(), "Shavian": Shavian(), "Siddham": Siddham(), "SignWriting": SignWriting(), "Sinhala": Sinhala(), "Sogdian": Sogdian(), "Sora_Sompeng": Sora_Sompeng(), "Soyombo": Soyombo(), "Sundanese": Sundanese(), "Syloti_Nagri": Syloti_Nagri(), "Syriac": Syriac(), "Tagalog": Tagalog(), "Tagbanwa": Tagbanwa(), "Tai_Le": Tai_Le(), "Tai_Tham": Tai_Tham(), "Tai_Viet": Tai_Viet(), "Takri": Takri(), "Tamil": Tamil(), "Tangsa": Tangsa(), "Tangut": Tangut(), "Telugu": Telugu(), "Thaana": Thaana(), "Thai": Thai(), "Tibetan": Tibetan(), "Tifinagh": Tifinagh(), "Tirhuta": Tirhuta(), "Toto": Toto(), "Ugaritic": Ugaritic(), "Vai": Vai(), "Vithkuqi": Vithkuqi(), "Wancho": Wancho(), "Warang_Citi": Warang_Citi(), "Yezidi": Yezidi(), "Yi": Yi(), "Zanabazar_Square": Zanabazar_Square()}
}

var _Adlam_r32 []Range32

func _Adlam() (rt *RangeTable) { return &RangeTable{R32: _Adlam_r32} }

var _Ahom_r32 []Range32

func _Ahom() (rt *RangeTable) { return &RangeTable{R32: _Ahom_r32} }

var _Anatolian_Hieroglyphs_r32 []Range32

func _Anatolian_Hieroglyphs() (rt *RangeTable) {
	return &RangeTable{R32: _Anatolian_Hieroglyphs_r32}
}

var _Arabic_r16 []Range16

var _Arabic_r32 []Range32

func _Arabic() (rt *RangeTable) {
	return &RangeTable{R16: _Arabic_r16, R32: _Arabic_r32}
}

var _Armenian_r16 []Range16

func _Armenian() (rt *RangeTable) { return &RangeTable{R16: _Armenian_r16} }

var _Avestan_r32 []Range32

func _Avestan() (rt *RangeTable) { return &RangeTable{R32: _Avestan_r32} }

var _Balinese_r16 []Range16

func _Balinese() (rt *RangeTable) { return &RangeTable{R16: _Balinese_r16} }

var _Bamum_r16 []Range16

var _Bamum_r32 []Range32

func _Bamum() (rt *RangeTable) {
	return &RangeTable{R16: _Bamum_r16, R32: _Bamum_r32}
}

var _Bassa_Vah_r32 []Range32

func _Bassa_Vah() (rt *RangeTable) { return &RangeTable{R32: _Bassa_Vah_r32} }

var _Batak_r16 []Range16

func _Batak() (rt *RangeTable) { return &RangeTable{R16: _Batak_r16} }

var _Bengali_r16 []Range16

func _Bengali() (rt *RangeTable) { return &RangeTable{R16: _Bengali_r16} }

var _Bhaiksuki_r32 []Range32

func _Bhaiksuki() (rt *RangeTable) { return &RangeTable{R32: _Bhaiksuki_r32} }

var _Bopomofo_r16 []Range16

func _Bopomofo() (rt *RangeTable) { return &RangeTable{R16: _Bopomofo_r16} }

var _Brahmi_r32 []Range32

func _Brahmi() (rt *RangeTable) { return &RangeTable{R32: _Brahmi_r32} }

var _Braille_r16 []Range16

func _Braille() (rt *RangeTable) { return &RangeTable{R16: _Braille_r16} }

var _Buginese_r16 []Range16

func _Buginese() (rt *RangeTable) { return &RangeTable{R16: _Buginese_r16} }

var _Buhid_r16 []Range16

func _Buhid() (rt *RangeTable) { return &RangeTable{R16: _Buhid_r16} }

var _Canadian_Aboriginal_r16 []Range16

var _Canadian_Aboriginal_r32 []Range32

func _Canadian_Aboriginal() (rt *RangeTable) {
	return &RangeTable{R16: _Canadian_Aboriginal_r16, R32: _Canadian_Aboriginal_r32}
}

var _Carian_r32 []Range32

func _Carian() (rt *RangeTable) { return &RangeTable{R32: _Carian_r32} }

var _Caucasian_Albanian_r32 []Range32

func _Caucasian_Albanian() (rt *RangeTable) {
	return &RangeTable{R32: _Caucasian_Albanian_r32}
}

var _Chakma_r32 []Range32

func _Chakma() (rt *RangeTable) { return &RangeTable{R32: _Chakma_r32} }

var _Cham_r16 []Range16

func _Cham() (rt *RangeTable) { return &RangeTable{R16: _Cham_r16} }

var _Cherokee_r16 []Range16

func _Cherokee() (rt *RangeTable) { return &RangeTable{R16: _Cherokee_r16} }

var _Chorasmian_r32 []Range32

func _Chorasmian() (rt *RangeTable) { return &RangeTable{R32: _Chorasmian_r32} }

var _Common_r16 []Range16

var _Common_r32 []Range32

func _Common() (rt *RangeTable) {
	return &RangeTable{R16: _Common_r16, R32: _Common_r32, LatinOffset: 6}
}

var _Coptic_r16 []Range16

func _Coptic() (rt *RangeTable) { return &RangeTable{R16: _Coptic_r16} }

var _Cuneiform_r32 []Range32

func _Cuneiform() (rt *RangeTable) { return &RangeTable{R32: _Cuneiform_r32} }

var _Cypriot_r32 []Range32

func _Cypriot() (rt *RangeTable) { return &RangeTable{R32: _Cypriot_r32} }

var _Cypro_Minoan_r32 []Range32

func _Cypro_Minoan() (rt *RangeTable) {
	return &RangeTable{R32: _Cypro_Minoan_r32}
}

var _Cyrillic_r16 []Range16

var _Cyrillic_r32 []Range32

func _Cyrillic() (rt *RangeTable) {
	return &RangeTable{R16: _Cyrillic_r16, R32: _Cyrillic_r32}
}

var _Deseret_r32 []Range32

func _Deseret() (rt *RangeTable) { return &RangeTable{R32: _Deseret_r32} }

var _Devanagari_r16 []Range16

var _Devanagari_r32 []Range32

func _Devanagari() (rt *RangeTable) {
	return &RangeTable{R16: _Devanagari_r16, R32: _Devanagari_r32}
}

var _Dives_Akuru_r32 []Range32

func _Dives_Akuru() (rt *RangeTable) {
	return &RangeTable{R32: _Dives_Akuru_r32}
}

var _Dogra_r32 []Range32

func _Dogra() (rt *RangeTable) { return &RangeTable{R32: _Dogra_r32} }

var _Duployan_r32 []Range32

func _Duployan() (rt *RangeTable) { return &RangeTable{R32: _Duployan_r32} }

var _Egyptian_Hieroglyphs_r32 []Range32

func _Egyptian_Hieroglyphs() (rt *RangeTable) {
	return &RangeTable{R32: _Egyptian_Hieroglyphs_r32}
}

var _Elbasan_r32 []Range32

func _Elbasan() (rt *RangeTable) { return &RangeTable{R32: _Elbasan_r32} }

var _Elymaic_r32 []Range32

func _Elymaic() (rt *RangeTable) { return &RangeTable{R32: _Elymaic_r32} }

var _Ethiopic_r16 []Range16

var _Ethiopic_r32 []Range32

func _Ethiopic() (rt *RangeTable) {
	return &RangeTable{R16: _Ethiopic_r16, R32: _Ethiopic_r32}
}

var _Georgian_r16 []Range16

func _Georgian() (rt *RangeTable) { return &RangeTable{R16: _Georgian_r16} }

var _Glagolitic_r16 []Range16

var _Glagolitic_r32 []Range32

func _Glagolitic() (rt *RangeTable) {
	return &RangeTable{R16: _Glagolitic_r16, R32: _Glagolitic_r32}
}

var _Gothic_r32 []Range32

func _Gothic() (rt *RangeTable) { return &RangeTable{R32: _Gothic_r32} }

var _Grantha_r32 []Range32

func _Grantha() (rt *RangeTable) { return &RangeTable{R32: _Grantha_r32} }

var _Greek_r16 []Range16

var _Greek_r32 []Range32

func _Greek() (rt *RangeTable) {
	return &RangeTable{R16: _Greek_r16, R32: _Greek_r32}
}

var _Gujarati_r16 []Range16

func _Gujarati() (rt *RangeTable) { return &RangeTable{R16: _Gujarati_r16} }

var _Gunjala_Gondi_r32 []Range32

func _Gunjala_Gondi() (rt *RangeTable) {
	return &RangeTable{R32: _Gunjala_Gondi_r32}
}

var _Gurmukhi_r16 []Range16

func _Gurmukhi() (rt *RangeTable) { return &RangeTable{R16: _Gurmukhi_r16} }

var _Han_r16 []Range16

var _Han_r32 []Range32

func _Han() (rt *RangeTable) {
	return &RangeTable{R16: _Han_r16, R32: _Han_r32}
}

var _Hangul_r16 []Range16

func _Hangul() (rt *RangeTable) { return &RangeTable{R16: _Hangul_r16} }

var _Hanifi_Rohingya_r32 []Range32

func _Hanifi_Rohingya() (rt *RangeTable) {
	return &RangeTable{R32: _Hanifi_Rohingya_r32}
}

var _Hanunoo_r16 []Range16

func _Hanunoo() (rt *RangeTable) { return &RangeTable{R16: _Hanunoo_r16} }

var _Hatran_r32 []Range32

func _Hatran() (rt *RangeTable) { return &RangeTable{R32: _Hatran_r32} }

var _Hebrew_r16 []Range16

func _Hebrew() (rt *RangeTable) { return &RangeTable{R16: _Hebrew_r16} }

var _Hiragana_r16 []Range16

var _Hiragana_r32 []Range32

func _Hiragana() (rt *RangeTable) {
	return &RangeTable{R16: _Hiragana_r16, R32: _Hiragana_r32}
}

var _Imperial_Aramaic_r32 []Range32

func _Imperial_Aramaic() (rt *RangeTable) {
	return &RangeTable{R32: _Imperial_Aramaic_r32}
}

var _Inherited_r16 []Range16

var _Inherited_r32 []Range32

func _Inherited() (rt *RangeTable) {
	return &RangeTable{R16: _Inherited_r16, R32: _Inherited_r32}
}

var _Inscriptional_Pahlavi_r32 []Range32

func _Inscriptional_Pahlavi() (rt *RangeTable) {
	return &RangeTable{R32: _Inscriptional_Pahlavi_r32}
}

var _Inscriptional_Parthian_r32 []Range32

func _Inscriptional_Parthian() (rt *RangeTable) {
	return &RangeTable{R32: _Inscriptional_Parthian_r32}
}

var _Javanese_r16 []Range16

func _Javanese() (rt *RangeTable) { return &RangeTable{R16: _Javanese_r16} }

var _Kaithi_r32 []Range32

func _Kaithi() (rt *RangeTable) { return &RangeTable{R32: _Kaithi_r32} }

var _Kannada_r16 []Range16

func _Kannada() (rt *RangeTable) { return &RangeTable{R16: _Kannada_r16} }

var _Katakana_r16 []Range16

var _Katakana_r32 []Range32

func _Katakana() (rt *RangeTable) {
	return &RangeTable{R16: _Katakana_r16, R32: _Katakana_r32}
}

var _Kawi_r32 []Range32

func _Kawi() (rt *RangeTable) { return &RangeTable{R32: _Kawi_r32} }

var _Kayah_Li_r16 []Range16

func _Kayah_Li() (rt *RangeTable) { return &RangeTable{R16: _Kayah_Li_r16} }

var _Kharoshthi_r32 []Range32

func _Kharoshthi() (rt *RangeTable) { return &RangeTable{R32: _Kharoshthi_r32} }

var _Khitan_Small_Script_r32 []Range32

func _Khitan_Small_Script() (rt *RangeTable) {
	return &RangeTable{R32: _Khitan_Small_Script_r32}
}

var _Khmer_r16 []Range16

func _Khmer() (rt *RangeTable) { return &RangeTable{R16: _Khmer_r16} }

var _Khojki_r32 []Range32

func _Khojki() (rt *RangeTable) { return &RangeTable{R32: _Khojki_r32} }

var _Khudawadi_r32 []Range32

func _Khudawadi() (rt *RangeTable) { return &RangeTable{R32: _Khudawadi_r32} }

var _Lao_r16 []Range16

func _Lao() (rt *RangeTable) { return &RangeTable{R16: _Lao_r16} }

var _Latin_r16 []Range16

var _Latin_r32 []Range32

func _Latin() (rt *RangeTable) {
	return &RangeTable{R16: _Latin_r16, R32: _Latin_r32, LatinOffset: 5}
}

var _Lepcha_r16 []Range16

func _Lepcha() (rt *RangeTable) { return &RangeTable{R16: _Lepcha_r16} }

var _Limbu_r16 []Range16

func _Limbu() (rt *RangeTable) { return &RangeTable{R16: _Limbu_r16} }

var _Linear_A_r32 []Range32

func _Linear_A() (rt *RangeTable) { return &RangeTable{R32: _Linear_A_r32} }

var _Linear_B_r32 []Range32

func _Linear_B() (rt *RangeTable) { return &RangeTable{R32: _Linear_B_r32} }

var _Lisu_r16 []Range16

var _Lisu_r32 []Range32

func _Lisu() (rt *RangeTable) {
	return &RangeTable{R16: _Lisu_r16, R32: _Lisu_r32}
}

var _Lycian_r32 []Range32

func _Lycian() (rt *RangeTable) { return &RangeTable{R32: _Lycian_r32} }

var _Lydian_r32 []Range32

func _Lydian() (rt *RangeTable) { return &RangeTable{R32: _Lydian_r32} }

var _Mahajani_r32 []Range32

func _Mahajani() (rt *RangeTable) { return &RangeTable{R32: _Mahajani_r32} }

var _Makasar_r32 []Range32

func _Makasar() (rt *RangeTable) { return &RangeTable{R32: _Makasar_r32} }

var _Malayalam_r16 []Range16

func _Malayalam() (rt *RangeTable) { return &RangeTable{R16: _Malayalam_r16} }

var _Mandaic_r16 []Range16

func _Mandaic() (rt *RangeTable) { return &RangeTable{R16: _Mandaic_r16} }

var _Manichaean_r32 []Range32

func _Manichaean() (rt *RangeTable) { return &RangeTable{R32: _Manichaean_r32} }

var _Marchen_r32 []Range32

func _Marchen() (rt *RangeTable) { return &RangeTable{R32: _Marchen_r32} }

var _Masaram_Gondi_r32 []Range32

func _Masaram_Gondi() (rt *RangeTable) {
	return &RangeTable{R32: _Masaram_Gondi_r32}
}

var _Medefaidrin_r32 []Range32

func _Medefaidrin() (rt *RangeTable) {
	return &RangeTable{R32: _Medefaidrin_r32}
}

var _Meetei_Mayek_r16 []Range16

func _Meetei_Mayek() (rt *RangeTable) {
	return &RangeTable{R16: _Meetei_Mayek_r16}
}

var _Mende_Kikakui_r32 []Range32

func _Mende_Kikakui() (rt *RangeTable) {
	return &RangeTable{R32: _Mende_Kikakui_r32}
}

var _Meroitic_Cursive_r32 []Range32

func _Meroitic_Cursive() (rt *RangeTable) {
	return &RangeTable{R32: _Meroitic_Cursive_r32}
}

var _Meroitic_Hieroglyphs_r32 []Range32

func _Meroitic_Hieroglyphs() (rt *RangeTable) {
	return &RangeTable{R32: _Meroitic_Hieroglyphs_r32}
}

var _Miao_r32 []Range32

func _Miao() (rt *RangeTable) { return &RangeTable{R32: _Miao_r32} }

var _Modi_r32 []Range32

func _Modi() (rt *RangeTable) { return &RangeTable{R32: _Modi_r32} }

var _Mongolian_r16 []Range16

var _Mongolian_r32 []Range32

func _Mongolian() (rt *RangeTable) {
	return &RangeTable{R16: _Mongolian_r16, R32: _Mongolian_r32}
}

var _Mro_r32 []Range32

func _Mro() (rt *RangeTable) { return &RangeTable{R32: _Mro_r32} }

var _Multani_r32 []Range32

func _Multani() (rt *RangeTable) { return &RangeTable{R32: _Multani_r32} }

var _Myanmar_r16 []Range16

func _Myanmar() (rt *RangeTable) { return &RangeTable{R16: _Myanmar_r16} }

var _Nabataean_r32 []Range32

func _Nabataean() (rt *RangeTable) { return &RangeTable{R32: _Nabataean_r32} }

var _Nag_Mundari_r32 []Range32

func _Nag_Mundari() (rt *RangeTable) {
	return &RangeTable{R32: _Nag_Mundari_r32}
}

var _Nandinagari_r32 []Range32

func _Nandinagari() (rt *RangeTable) {
	return &RangeTable{R32: _Nandinagari_r32}
}

var _New_Tai_Lue_r16 []Range16

func _New_Tai_Lue() (rt *RangeTable) {
	return &RangeTable{R16: _New_Tai_Lue_r16}
}

var _Newa_r32 []Range32

func _Newa() (rt *RangeTable) { return &RangeTable{R32: _Newa_r32} }

var _Nko_r16 []Range16

func _Nko() (rt *RangeTable) { return &RangeTable{R16: _Nko_r16} }

var _Nushu_r32 []Range32

func _Nushu() (rt *RangeTable) { return &RangeTable{R32: _Nushu_r32} }

var _Nyiakeng_Puachue_Hmong_r32 []Range32

func _Nyiakeng_Puachue_Hmong() (rt *RangeTable) {
	return &RangeTable{R32: _Nyiakeng_Puachue_Hmong_r32}
}

var _Ogham_r16 []Range16

func _Ogham() (rt *RangeTable) { return &RangeTable{R16: _Ogham_r16} }

var _Ol_Chiki_r16 []Range16

func _Ol_Chiki() (rt *RangeTable) { return &RangeTable{R16: _Ol_Chiki_r16} }

var _Old_Hungarian_r32 []Range32

func _Old_Hungarian() (rt *RangeTable) {
	return &RangeTable{R32: _Old_Hungarian_r32}
}

var _Old_Italic_r32 []Range32

func _Old_Italic() (rt *RangeTable) { return &RangeTable{R32: _Old_Italic_r32} }

var _Old_North_Arabian_r32 []Range32

func _Old_North_Arabian() (rt *RangeTable) {
	return &RangeTable{R32: _Old_North_Arabian_r32}
}

var _Old_Permic_r32 []Range32

func _Old_Permic() (rt *RangeTable) { return &RangeTable{R32: _Old_Permic_r32} }

var _Old_Persian_r32 []Range32

func _Old_Persian() (rt *RangeTable) {
	return &RangeTable{R32: _Old_Persian_r32}
}

var _Old_Sogdian_r32 []Range32

func _Old_Sogdian() (rt *RangeTable) {
	return &RangeTable{R32: _Old_Sogdian_r32}
}

var _Old_South_Arabian_r32 []Range32

func _Old_South_Arabian() (rt *RangeTable) {
	return &RangeTable{R32: _Old_South_Arabian_r32}
}

var _Old_Turkic_r32 []Range32

func _Old_Turkic() (rt *RangeTable) { return &RangeTable{R32: _Old_Turkic_r32} }

var _Old_Uyghur_r32 []Range32

func _Old_Uyghur() (rt *RangeTable) { return &RangeTable{R32: _Old_Uyghur_r32} }

var _Oriya_r16 []Range16

func _Oriya() (rt *RangeTable) { return &RangeTable{R16: _Oriya_r16} }

var _Osage_r32 []Range32

func _Osage() (rt *RangeTable) { return &RangeTable{R32: _Osage_r32} }

var _Osmanya_r32 []Range32

func _Osmanya() (rt *RangeTable) { return &RangeTable{R32: _Osmanya_r32} }

var _Pahawh_Hmong_r32 []Range32

func _Pahawh_Hmong() (rt *RangeTable) {
	return &RangeTable{R32: _Pahawh_Hmong_r32}
}

var _Palmyrene_r32 []Range32

func _Palmyrene() (rt *RangeTable) { return &RangeTable{R32: _Palmyrene_r32} }

var _Pau_Cin_Hau_r32 []Range32

func _Pau_Cin_Hau() (rt *RangeTable) {
	return &RangeTable{R32: _Pau_Cin_Hau_r32}
}

var _Phags_Pa_r16 []Range16

func _Phags_Pa() (rt *RangeTable) { return &RangeTable{R16: _Phags_Pa_r16} }

var _Phoenician_r32 []Range32

func _Phoenician() (rt *RangeTable) { return &RangeTable{R32: _Phoenician_r32} }

var _Psalter_Pahlavi_r32 []Range32

func _Psalter_Pahlavi() (rt *RangeTable) {
	return &RangeTable{R32: _Psalter_Pahlavi_r32}
}

var _Rejang_r16 []Range16

func _Rejang() (rt *RangeTable) { return &RangeTable{R16: _Rejang_r16} }

var _Runic_r16 []Range16

func _Runic() (rt *RangeTable) { return &RangeTable{R16: _Runic_r16} }

var _Samaritan_r16 []Range16

func _Samaritan() (rt *RangeTable) { return &RangeTable{R16: _Samaritan_r16} }

var _Saurashtra_r16 []Range16

func _Saurashtra() (rt *RangeTable) { return &RangeTable{R16: _Saurashtra_r16} }

var _Sharada_r32 []Range32

func _Sharada() (rt *RangeTable) { return &RangeTable{R32: _Sharada_r32} }

var _Shavian_r32 []Range32

func _Shavian() (rt *RangeTable) { return &RangeTable{R32: _Shavian_r32} }

var _Siddham_r32 []Range32

func _Siddham() (rt *RangeTable) { return &RangeTable{R32: _Siddham_r32} }

var _SignWriting_r32 []Range32

func _SignWriting() (rt *RangeTable) {
	return &RangeTable{R32: _SignWriting_r32}
}

var _Sinhala_r16 []Range16

var _Sinhala_r32 []Range32

func _Sinhala() (rt *RangeTable) {
	return &RangeTable{R16: _Sinhala_r16, R32: _Sinhala_r32}
}

var _Sogdian_r32 []Range32

func _Sogdian() (rt *RangeTable) { return &RangeTable{R32: _Sogdian_r32} }

var _Sora_Sompeng_r32 []Range32

func _Sora_Sompeng() (rt *RangeTable) {
	return &RangeTable{R32: _Sora_Sompeng_r32}
}

var _Soyombo_r32 []Range32

func _Soyombo() (rt *RangeTable) { return &RangeTable{R32: _Soyombo_r32} }

var _Sundanese_r16 []Range16

func _Sundanese() (rt *RangeTable) { return &RangeTable{R16: _Sundanese_r16} }

var _Syloti_Nagri_r16 []Range16

func _Syloti_Nagri() (rt *RangeTable) {
	return &RangeTable{R16: _Syloti_Nagri_r16}
}

var _Syriac_r16 []Range16

func _Syriac() (rt *RangeTable) { return &RangeTable{R16: _Syriac_r16} }

var _Tagalog_r16 []Range16

func _Tagalog() (rt *RangeTable) { return &RangeTable{R16: _Tagalog_r16} }

var _Tagbanwa_r16 []Range16

func _Tagbanwa() (rt *RangeTable) { return &RangeTable{R16: _Tagbanwa_r16} }

var _Tai_Le_r16 []Range16

func _Tai_Le() (rt *RangeTable) { return &RangeTable{R16: _Tai_Le_r16} }

var _Tai_Tham_r16 []Range16

func _Tai_Tham() (rt *RangeTable) { return &RangeTable{R16: _Tai_Tham_r16} }

var _Tai_Viet_r16 []Range16

func _Tai_Viet() (rt *RangeTable) { return &RangeTable{R16: _Tai_Viet_r16} }

var _Takri_r32 []Range32

func _Takri() (rt *RangeTable) { return &RangeTable{R32: _Takri_r32} }

var _Tamil_r16 []Range16

var _Tamil_r32 []Range32

func _Tamil() (rt *RangeTable) {
	return &RangeTable{R16: _Tamil_r16, R32: _Tamil_r32}
}

var _Tangsa_r32 []Range32

func _Tangsa() (rt *RangeTable) { return &RangeTable{R32: _Tangsa_r32} }

var _Tangut_r32 []Range32

func _Tangut() (rt *RangeTable) { return &RangeTable{R32: _Tangut_r32} }

var _Telugu_r16 []Range16

func _Telugu() (rt *RangeTable) { return &RangeTable{R16: _Telugu_r16} }

var _Thaana_r16 []Range16

func _Thaana() (rt *RangeTable) { return &RangeTable{R16: _Thaana_r16} }

var _Thai_r16 []Range16

func _Thai() (rt *RangeTable) { return &RangeTable{R16: _Thai_r16} }

var _Tibetan_r16 []Range16

func _Tibetan() (rt *RangeTable) { return &RangeTable{R16: _Tibetan_r16} }

var _Tifinagh_r16 []Range16

func _Tifinagh() (rt *RangeTable) { return &RangeTable{R16: _Tifinagh_r16} }

var _Tirhuta_r32 []Range32

func _Tirhuta() (rt *RangeTable) { return &RangeTable{R32: _Tirhuta_r32} }

var _Toto_r32 []Range32

func _Toto() (rt *RangeTable) { return &RangeTable{R32: _Toto_r32} }

var _Ugaritic_r32 []Range32

func _Ugaritic() (rt *RangeTable) { return &RangeTable{R32: _Ugaritic_r32} }

var _Vai_r16 []Range16

func _Vai() (rt *RangeTable) { return &RangeTable{R16: _Vai_r16} }

var _Vithkuqi_r32 []Range32

func _Vithkuqi() (rt *RangeTable) { return &RangeTable{R32: _Vithkuqi_r32} }

var _Wancho_r32 []Range32

func _Wancho() (rt *RangeTable) { return &RangeTable{R32: _Wancho_r32} }

var _Warang_Citi_r32 []Range32

func _Warang_Citi() (rt *RangeTable) {
	return &RangeTable{R32: _Warang_Citi_r32}
}

var _Yezidi_r32 []Range32

func _Yezidi() (rt *RangeTable) { return &RangeTable{R32: _Yezidi_r32} }

var _Yi_r16 []Range16

func _Yi() (rt *RangeTable) { return &RangeTable{R16: _Yi_r16} }

var _Zanabazar_Square_r32 []Range32

func _Zanabazar_Square() (rt *RangeTable) {
	return &RangeTable{R32: _Zanabazar_Square_r32}
}

func Adlam() (rt *RangeTable) { return _Adlam() }

func Ahom() (rt *RangeTable) { return _Ahom() }

func Anatolian_Hieroglyphs() (rt *RangeTable) {
	return _Anatolian_Hieroglyphs()
}

func Arabic() (rt *RangeTable) { return _Arabic() }

func Armenian() (rt *RangeTable) { return _Armenian() }

func Avestan() (rt *RangeTable) { return _Avestan() }

func Balinese() (rt *RangeTable) { return _Balinese() }

func Bamum() (rt *RangeTable) { return _Bamum() }

func Bassa_Vah() (rt *RangeTable) { return _Bassa_Vah() }

func Batak() (rt *RangeTable) { return _Batak() }

func Bengali() (rt *RangeTable) { return _Bengali() }

func Bhaiksuki() (rt *RangeTable) { return _Bhaiksuki() }

func Bopomofo() (rt *RangeTable) { return _Bopomofo() }

func Brahmi() (rt *RangeTable) { return _Brahmi() }

func Braille() (rt *RangeTable) { return _Braille() }

func Buginese() (rt *RangeTable) { return _Buginese() }

func Buhid() (rt *RangeTable) { return _Buhid() }

func Canadian_Aboriginal() (rt *RangeTable) { return _Canadian_Aboriginal() }

func Carian() (rt *RangeTable) { return _Carian() }

func Caucasian_Albanian() (rt *RangeTable) { return _Caucasian_Albanian() }

func Chakma() (rt *RangeTable) { return _Chakma() }

func Cham() (rt *RangeTable) { return _Cham() }

func Cherokee() (rt *RangeTable) { return _Cherokee() }

func Chorasmian() (rt *RangeTable) { return _Chorasmian() }

func Common() (rt *RangeTable) { return _Common() }

func Coptic() (rt *RangeTable) { return _Coptic() }

func Cuneiform() (rt *RangeTable) { return _Cuneiform() }

func Cypriot() (rt *RangeTable) { return _Cypriot() }

func Cypro_Minoan() (rt *RangeTable) { return _Cypro_Minoan() }

func Cyrillic() (rt *RangeTable) { return _Cyrillic() }

func Deseret() (rt *RangeTable) { return _Deseret() }

func Devanagari() (rt *RangeTable) { return _Devanagari() }

func Dives_Akuru() (rt *RangeTable) { return _Dives_Akuru() }

func Dogra() (rt *RangeTable) { return _Dogra() }

func Duployan() (rt *RangeTable) { return _Duployan() }

func Egyptian_Hieroglyphs() (rt *RangeTable) { return _Egyptian_Hieroglyphs() }

func Elbasan() (rt *RangeTable) { return _Elbasan() }

func Elymaic() (rt *RangeTable) { return _Elymaic() }

func Ethiopic() (rt *RangeTable) { return _Ethiopic() }

func Georgian() (rt *RangeTable) { return _Georgian() }

func Glagolitic() (rt *RangeTable) { return _Glagolitic() }

func Gothic() (rt *RangeTable) { return _Gothic() }

func Grantha() (rt *RangeTable) { return _Grantha() }

func Greek() (rt *RangeTable) { return _Greek() }

func Gujarati() (rt *RangeTable) { return _Gujarati() }

func Gunjala_Gondi() (rt *RangeTable) { return _Gunjala_Gondi() }

func Gurmukhi() (rt *RangeTable) { return _Gurmukhi() }

func Han() (rt *RangeTable) { return _Han() }

func Hangul() (rt *RangeTable) { return _Hangul() }

func Hanifi_Rohingya() (rt *RangeTable) { return _Hanifi_Rohingya() }

func Hanunoo() (rt *RangeTable) { return _Hanunoo() }

func Hatran() (rt *RangeTable) { return _Hatran() }

func Hebrew() (rt *RangeTable) { return _Hebrew() }

func Hiragana() (rt *RangeTable) { return _Hiragana() }

func Imperial_Aramaic() (rt *RangeTable) { return _Imperial_Aramaic() }

func Inherited() (rt *RangeTable) { return _Inherited() }

func Inscriptional_Pahlavi() (rt *RangeTable) {
	return _Inscriptional_Pahlavi()
}

func Inscriptional_Parthian() (rt *RangeTable) {
	return _Inscriptional_Parthian()
}

func Javanese() (rt *RangeTable) { return _Javanese() }

func Kaithi() (rt *RangeTable) { return _Kaithi() }

func Kannada() (rt *RangeTable) { return _Kannada() }

func Katakana() (rt *RangeTable) { return _Katakana() }

func Kawi() (rt *RangeTable) { return _Kawi() }

func Kayah_Li() (rt *RangeTable) { return _Kayah_Li() }

func Kharoshthi() (rt *RangeTable) { return _Kharoshthi() }

func Khitan_Small_Script() (rt *RangeTable) { return _Khitan_Small_Script() }

func Khmer() (rt *RangeTable) { return _Khmer() }

func Khojki() (rt *RangeTable) { return _Khojki() }

func Khudawadi() (rt *RangeTable) { return _Khudawadi() }

func Lao() (rt *RangeTable) { return _Lao() }

func Latin() (rt *RangeTable) { return _Latin() }

func Lepcha() (rt *RangeTable) { return _Lepcha() }

func Limbu() (rt *RangeTable) { return _Limbu() }

func Linear_A() (rt *RangeTable) { return _Linear_A() }

func Linear_B() (rt *RangeTable) { return _Linear_B() }

func Lisu() (rt *RangeTable) { return _Lisu() }

func Lycian() (rt *RangeTable) { return _Lycian() }

func Lydian() (rt *RangeTable) { return _Lydian() }

func Mahajani() (rt *RangeTable) { return _Mahajani() }

func Makasar() (rt *RangeTable) { return _Makasar() }

func Malayalam() (rt *RangeTable) { return _Malayalam() }

func Mandaic() (rt *RangeTable) { return _Mandaic() }

func Manichaean() (rt *RangeTable) { return _Manichaean() }

func Marchen() (rt *RangeTable) { return _Marchen() }

func Masaram_Gondi() (rt *RangeTable) { return _Masaram_Gondi() }

func Medefaidrin() (rt *RangeTable) { return _Medefaidrin() }

func Meetei_Mayek() (rt *RangeTable) { return _Meetei_Mayek() }

func Mende_Kikakui() (rt *RangeTable) { return _Mende_Kikakui() }

func Meroitic_Cursive() (rt *RangeTable) { return _Meroitic_Cursive() }

func Meroitic_Hieroglyphs() (rt *RangeTable) { return _Meroitic_Hieroglyphs() }

func Miao() (rt *RangeTable) { return _Miao() }

func Modi() (rt *RangeTable) { return _Modi() }

func Mongolian() (rt *RangeTable) { return _Mongolian() }

func Mro() (rt *RangeTable) { return _Mro() }

func Multani() (rt *RangeTable) { return _Multani() }

func Myanmar() (rt *RangeTable) { return _Myanmar() }

func Nabataean() (rt *RangeTable) { return _Nabataean() }

func Nag_Mundari() (rt *RangeTable) { return _Nag_Mundari() }

func Nandinagari() (rt *RangeTable) { return _Nandinagari() }

func New_Tai_Lue() (rt *RangeTable) { return _New_Tai_Lue() }

func Newa() (rt *RangeTable) { return _Newa() }

func Nko() (rt *RangeTable) { return _Nko() }

func Nushu() (rt *RangeTable) { return _Nushu() }

func Nyiakeng_Puachue_Hmong() (rt *RangeTable) {
	return _Nyiakeng_Puachue_Hmong()
}

func Ogham() (rt *RangeTable) { return _Ogham() }

func Ol_Chiki() (rt *RangeTable) { return _Ol_Chiki() }

func Old_Hungarian() (rt *RangeTable) { return _Old_Hungarian() }

func Old_Italic() (rt *RangeTable) { return _Old_Italic() }

func Old_North_Arabian() (rt *RangeTable) { return _Old_North_Arabian() }

func Old_Permic() (rt *RangeTable) { return _Old_Permic() }

func Old_Persian() (rt *RangeTable) { return _Old_Persian() }

func Old_Sogdian() (rt *RangeTable) { return _Old_Sogdian() }

func Old_South_Arabian() (rt *RangeTable) { return _Old_South_Arabian() }

func Old_Turkic() (rt *RangeTable) { return _Old_Turkic() }

func Old_Uyghur() (rt *RangeTable) { return _Old_Uyghur() }

func Oriya() (rt *RangeTable) { return _Oriya() }

func Osage() (rt *RangeTable) { return _Osage() }

func Osmanya() (rt *RangeTable) { return _Osmanya() }

func Pahawh_Hmong() (rt *RangeTable) { return _Pahawh_Hmong() }

func Palmyrene() (rt *RangeTable) { return _Palmyrene() }

func Pau_Cin_Hau() (rt *RangeTable) { return _Pau_Cin_Hau() }

func Phags_Pa() (rt *RangeTable) { return _Phags_Pa() }

func Phoenician() (rt *RangeTable) { return _Phoenician() }

func Psalter_Pahlavi() (rt *RangeTable) { return _Psalter_Pahlavi() }

func Rejang() (rt *RangeTable) { return _Rejang() }

func Runic() (rt *RangeTable) { return _Runic() }

func Samaritan() (rt *RangeTable) { return _Samaritan() }

func Saurashtra() (rt *RangeTable) { return _Saurashtra() }

func Sharada() (rt *RangeTable) { return _Sharada() }

func Shavian() (rt *RangeTable) { return _Shavian() }

func Siddham() (rt *RangeTable) { return _Siddham() }

func SignWriting() (rt *RangeTable) { return _SignWriting() }

func Sinhala() (rt *RangeTable) { return _Sinhala() }

func Sogdian() (rt *RangeTable) { return _Sogdian() }

func Sora_Sompeng() (rt *RangeTable) { return _Sora_Sompeng() }

func Soyombo() (rt *RangeTable) { return _Soyombo() }

func Sundanese() (rt *RangeTable) { return _Sundanese() }

func Syloti_Nagri() (rt *RangeTable) { return _Syloti_Nagri() }

func Syriac() (rt *RangeTable) { return _Syriac() }

func Tagalog() (rt *RangeTable) { return _Tagalog() }

func Tagbanwa() (rt *RangeTable) { return _Tagbanwa() }

func Tai_Le() (rt *RangeTable) { return _Tai_Le() }

func Tai_Tham() (rt *RangeTable) { return _Tai_Tham() }

func Tai_Viet() (rt *RangeTable) { return _Tai_Viet() }

func Takri() (rt *RangeTable) { return _Takri() }

func Tamil() (rt *RangeTable) { return _Tamil() }

func Tangsa() (rt *RangeTable) { return _Tangsa() }

func Tangut() (rt *RangeTable) { return _Tangut() }

func Telugu() (rt *RangeTable) { return _Telugu() }

func Thaana() (rt *RangeTable) { return _Thaana() }

func Thai() (rt *RangeTable) { return _Thai() }

func Tibetan() (rt *RangeTable) { return _Tibetan() }

func Tifinagh() (rt *RangeTable) { return _Tifinagh() }

func Tirhuta() (rt *RangeTable) { return _Tirhuta() }

func Toto() (rt *RangeTable) { return _Toto() }

func Ugaritic() (rt *RangeTable) { return _Ugaritic() }

func Vai() (rt *RangeTable) { return _Vai() }

func Vithkuqi() (rt *RangeTable) { return _Vithkuqi() }

func Wancho() (rt *RangeTable) { return _Wancho() }

func Warang_Citi() (rt *RangeTable) { return _Warang_Citi() }

func Yezidi() (rt *RangeTable) { return _Yezidi() }

func Yi() (rt *RangeTable) { return _Yi() }

func Zanabazar_Square() (rt *RangeTable) { return _Zanabazar_Square() }

func Properties() (props map[string]*RangeTable) {
	return map[string]*RangeTable{"ASCII_Hex_Digit": ASCII_Hex_Digit(), "Bidi_Control": Bidi_Control(), "Dash": Dash(), "Deprecated": Deprecated(), "Diacritic": Diacritic(), "Extender": Extender(), "Hex_Digit": Hex_Digit(), "Hyphen": Hyphen(), "IDS_Binary_Operator": IDS_Binary_Operator(), "IDS_Trinary_Operator": IDS_Trinary_Operator(), "Ideographic": Ideographic(), "Join_Control": Join_Control(), "Logical_Order_Exception": Logical_Order_Exception(), "Noncharacter_Code_Point": Noncharacter_Code_Point(), "Other_Alphabetic": Other_Alphabetic(), "Other_Default_Ignorable_Code_Point": Other_Default_Ignorable_Code_Point(), "Other_Grapheme_Extend": Other_Grapheme_Extend(), "Other_ID_Continue": Other_ID_Continue(), "Other_ID_Start": Other_ID_Start(), "Other_Lowercase": Other_Lowercase(), "Other_Math": Other_Math(), "Other_Uppercase": Other_Uppercase(), "Pattern_Syntax": Pattern_Syntax(), "Pattern_White_Space": Pattern_White_Space(), "Prepended_Concatenation_Mark": Prepended_Concatenation_Mark(), "Quotation_Mark": Quotation_Mark(), "Radical": Radical(), "Regional_Indicator": Regional_Indicator(), "Sentence_Terminal": Sentence_Terminal(), "STerm": Sentence_Terminal(), "Soft_Dotted": Soft_Dotted(), "Terminal_Punctuation": Terminal_Punctuation(), "Unified_Ideograph": Unified_Ideograph(), "Variation_Selector": Variation_Selector(), "White_Space": White_Space()}
}

var _ASCII_Hex_Digit_r16 []Range16

func _ASCII_Hex_Digit() (rt *RangeTable) {
	return &RangeTable{R16: _ASCII_Hex_Digit_r16, LatinOffset: 3}
}

var _Bidi_Control_r16 []Range16

func _Bidi_Control() (rt *RangeTable) {
	return &RangeTable{R16: _Bidi_Control_r16}
}

var _Dash_r16 []Range16

var _Dash_r32 []Range32

func _Dash() (rt *RangeTable) {
	return &RangeTable{R16: _Dash_r16, R32: _Dash_r32}
}

var _Deprecated_r16 []Range16

var _Deprecated_r32 []Range32

func _Deprecated() (rt *RangeTable) {
	return &RangeTable{R16: _Deprecated_r16, R32: _Deprecated_r32}
}

var _Diacritic_r16 []Range16

var _Diacritic_r32 []Range32

func _Diacritic() (rt *RangeTable) {
	return &RangeTable{R16: _Diacritic_r16, R32: _Diacritic_r32, LatinOffset: 3}
}

var _Extender_r16 []Range16

var _Extender_r32 []Range32

func _Extender() (rt *RangeTable) {
	return &RangeTable{R16: _Extender_r16, R32: _Extender_r32}
}

var _Hex_Digit_r16 []Range16

func _Hex_Digit() (rt *RangeTable) {
	return &RangeTable{R16: _Hex_Digit_r16, LatinOffset: 3}
}

var _Hyphen_r16 []Range16

func _Hyphen() (rt *RangeTable) {
	return &RangeTable{R16: _Hyphen_r16, LatinOffset: 1}
}

var _IDS_Binary_Operator_r16 []Range16

func _IDS_Binary_Operator() (rt *RangeTable) {
	return &RangeTable{R16: _IDS_Binary_Operator_r16}
}

var _IDS_Trinary_Operator_r16 []Range16

func _IDS_Trinary_Operator() (rt *RangeTable) {
	return &RangeTable{R16: _IDS_Trinary_Operator_r16}
}

var _Ideographic_r16 []Range16

var _Ideographic_r32 []Range32

func _Ideographic() (rt *RangeTable) {
	return &RangeTable{R16: _Ideographic_r16, R32: _Ideographic_r32}
}

var _Join_Control_r16 []Range16

func _Join_Control() (rt *RangeTable) {
	return &RangeTable{R16: _Join_Control_r16}
}

var _Logical_Order_Exception_r16 []Range16

func _Logical_Order_Exception() (rt *RangeTable) {
	return &RangeTable{R16: _Logical_Order_Exception_r16}
}

var _Noncharacter_Code_Point_r16 []Range16

var _Noncharacter_Code_Point_r32 []Range32

func _Noncharacter_Code_Point() (rt *RangeTable) {
	return &RangeTable{R16: _Noncharacter_Code_Point_r16, R32: _Noncharacter_Code_Point_r32}
}

var _Other_Alphabetic_r16 []Range16

var _Other_Alphabetic_r32 []Range32

func _Other_Alphabetic() (rt *RangeTable) {
	return &RangeTable{R16: _Other_Alphabetic_r16, R32: _Other_Alphabetic_r32}
}

var _Other_Default_Ignorable_Code_Point_r16 []Range16

var _Other_Default_Ignorable_Code_Point_r32 []Range32

func _Other_Default_Ignorable_Code_Point() (rt *RangeTable) {
	return &RangeTable{R16: _Other_Default_Ignorable_Code_Point_r16, R32: _Other_Default_Ignorable_Code_Point_r32}
}

var _Other_Grapheme_Extend_r16 []Range16

var _Other_Grapheme_Extend_r32 []Range32

func _Other_Grapheme_Extend() (rt *RangeTable) {
	return &RangeTable{R16: _Other_Grapheme_Extend_r16, R32: _Other_Grapheme_Extend_r32}
}

var _Other_ID_Continue_r16 []Range16

func _Other_ID_Continue() (rt *RangeTable) {
	return &RangeTable{R16: _Other_ID_Continue_r16}
}

var _Other_ID_Start_r16 []Range16

func _Other_ID_Start() (rt *RangeTable) {
	return &RangeTable{R16: _Other_ID_Start_r16}
}

var _Other_Lowercase_r16 []Range16

var _Other_Lowercase_r32 []Range32

func _Other_Lowercase() (rt *RangeTable) {
	return &RangeTable{R16: _Other_Lowercase_r16, R32: _Other_Lowercase_r32, LatinOffset: 1}
}

var _Other_Math_r16 []Range16

var _Other_Math_r32 []Range32

func _Other_Math() (rt *RangeTable) {
	return &RangeTable{R16: _Other_Math_r16, R32: _Other_Math_r32}
}

var _Other_Uppercase_r16 []Range16

var _Other_Uppercase_r32 []Range32

func _Other_Uppercase() (rt *RangeTable) {
	return &RangeTable{R16: _Other_Uppercase_r16, R32: _Other_Uppercase_r32}
}

var _Pattern_Syntax_r16 []Range16

func _Pattern_Syntax() (rt *RangeTable) {
	return &RangeTable{R16: _Pattern_Syntax_r16, LatinOffset: 10}
}

var _Pattern_White_Space_r16 []Range16

func _Pattern_White_Space() (rt *RangeTable) {
	return &RangeTable{R16: _Pattern_White_Space_r16, LatinOffset: 2}
}

var _Prepended_Concatenation_Mark_r16 []Range16

var _Prepended_Concatenation_Mark_r32 []Range32

func _Prepended_Concatenation_Mark() (rt *RangeTable) {
	return &RangeTable{R16: _Prepended_Concatenation_Mark_r16, R32: _Prepended_Concatenation_Mark_r32}
}

var _Quotation_Mark_r16 []Range16

func _Quotation_Mark() (rt *RangeTable) {
	return &RangeTable{R16: _Quotation_Mark_r16, LatinOffset: 2}
}

var _Radical_r16 []Range16

func _Radical() (rt *RangeTable) { return &RangeTable{R16: _Radical_r16} }

var _Regional_Indicator_r32 []Range32

func _Regional_Indicator() (rt *RangeTable) {
	return &RangeTable{R32: _Regional_Indicator_r32}
}

var _Sentence_Terminal_r16 []Range16

var _Sentence_Terminal_r32 []Range32

func _Sentence_Terminal() (rt *RangeTable) {
	return &RangeTable{R16: _Sentence_Terminal_r16, R32: _Sentence_Terminal_r32, LatinOffset: 1}
}

var _Soft_Dotted_r16 []Range16

var _Soft_Dotted_r32 []Range32

func _Soft_Dotted() (rt *RangeTable) {
	return &RangeTable{R16: _Soft_Dotted_r16, R32: _Soft_Dotted_r32, LatinOffset: 1}
}

var _Terminal_Punctuation_r16 []Range16

var _Terminal_Punctuation_r32 []Range32

func _Terminal_Punctuation() (rt *RangeTable) {
	return &RangeTable{R16: _Terminal_Punctuation_r16, R32: _Terminal_Punctuation_r32, LatinOffset: 3}
}

var _Unified_Ideograph_r16 []Range16

var _Unified_Ideograph_r32 []Range32

func _Unified_Ideograph() (rt *RangeTable) {
	return &RangeTable{R16: _Unified_Ideograph_r16, R32: _Unified_Ideograph_r32}
}

var _Variation_Selector_r16 []Range16

var _Variation_Selector_r32 []Range32

func _Variation_Selector() (rt *RangeTable) {
	return &RangeTable{R16: _Variation_Selector_r16, R32: _Variation_Selector_r32}
}

var _White_Space_r16 []Range16

func _White_Space() (rt *RangeTable) {
	return &RangeTable{R16: _White_Space_r16, LatinOffset: 2}
}

func ASCII_Hex_Digit() (rt *RangeTable) { return _ASCII_Hex_Digit() }

func Bidi_Control() (rt *RangeTable) { return _Bidi_Control() }

func Dash() (rt *RangeTable) { return _Dash() }

func Deprecated() (rt *RangeTable) { return _Deprecated() }

func Diacritic() (rt *RangeTable) { return _Diacritic() }

func Extender() (rt *RangeTable) { return _Extender() }

func Hex_Digit() (rt *RangeTable) { return _Hex_Digit() }

func Hyphen() (rt *RangeTable) { return _Hyphen() }

func IDS_Binary_Operator() (rt *RangeTable) { return _IDS_Binary_Operator() }

func IDS_Trinary_Operator() (rt *RangeTable) { return _IDS_Trinary_Operator() }

func Ideographic() (rt *RangeTable) { return _Ideographic() }

func Join_Control() (rt *RangeTable) { return _Join_Control() }

func Logical_Order_Exception() (rt *RangeTable) {
	return _Logical_Order_Exception()
}

func Noncharacter_Code_Point() (rt *RangeTable) {
	return _Noncharacter_Code_Point()
}

func Other_Alphabetic() (rt *RangeTable) { return _Other_Alphabetic() }

func Other_Default_Ignorable_Code_Point() (rt *RangeTable) {
	return _Other_Default_Ignorable_Code_Point()
}

func Other_Grapheme_Extend() (rt *RangeTable) {
	return _Other_Grapheme_Extend()
}

func Other_ID_Continue() (rt *RangeTable) { return _Other_ID_Continue() }

func Other_ID_Start() (rt *RangeTable) { return _Other_ID_Start() }

func Other_Lowercase() (rt *RangeTable) { return _Other_Lowercase() }

func Other_Math() (rt *RangeTable) { return _Other_Math() }

func Other_Uppercase() (rt *RangeTable) { return _Other_Uppercase() }

func Pattern_Syntax() (rt *RangeTable) { return _Pattern_Syntax() }

func Pattern_White_Space() (rt *RangeTable) { return _Pattern_White_Space() }

func Prepended_Concatenation_Mark() (rt *RangeTable) {
	return _Prepended_Concatenation_Mark()
}

func Quotation_Mark() (rt *RangeTable) { return _Quotation_Mark() }

func Radical() (rt *RangeTable) { return _Radical() }

func Regional_Indicator() (rt *RangeTable) { return _Regional_Indicator() }

func STerm() (rt *RangeTable) { return _Sentence_Terminal() }

func Sentence_Terminal() (rt *RangeTable) { return _Sentence_Terminal() }

func Soft_Dotted() (rt *RangeTable) { return _Soft_Dotted() }

func Terminal_Punctuation() (rt *RangeTable) { return _Terminal_Punctuation() }

func Unified_Ideograph() (rt *RangeTable) { return _Unified_Ideograph() }

func Variation_Selector() (rt *RangeTable) { return _Variation_Selector() }

func White_Space() (rt *RangeTable) { return _White_Space() }

var _caseRangesTable []CaseRange

func CaseRanges() (ranges []CaseRange) { return _caseRangesTable }

func _properties() (p []uint8) {

	a := make([]uint8, 256)
	_ = a
	a[0x00] = pC
	a[0x01] = pC
	a[0x02] = pC
	a[0x03] = pC
	a[0x04] = pC
	a[0x05] = pC
	a[0x06] = pC
	a[0x07] = pC
	a[0x08] = pC
	a[0x09] = pC
	a[0x0A] = pC
	a[0x0B] = pC
	a[0x0C] = pC
	a[0x0D] = pC
	a[0x0E] = pC
	a[0x0F] = pC
	a[0x10] = pC
	a[0x11] = pC
	a[0x12] = pC
	a[0x13] = pC
	a[0x14] = pC
	a[0x15] = pC
	a[0x16] = pC
	a[0x17] = pC
	a[0x18] = pC
	a[0x19] = pC
	a[0x1A] = pC
	a[0x1B] = pC
	a[0x1C] = pC
	a[0x1D] = pC
	a[0x1E] = pC
	a[0x1F] = pC
	a[0x20] = pZ | pp
	a[0x21] = pP | pp
	a[0x22] = pP | pp
	a[0x23] = pP | pp
	a[0x24] = pS | pp
	a[0x25] = pP | pp
	a[0x26] = pP | pp
	a[0x27] = pP | pp
	a[0x28] = pP | pp
	a[0x29] = pP | pp
	a[0x2A] = pP | pp
	a[0x2B] = pS | pp
	a[0x2C] = pP | pp
	a[0x2D] = pP | pp
	a[0x2E] = pP | pp
	a[0x2F] = pP | pp
	a[0x30] = pN | pp
	a[0x31] = pN | pp
	a[0x32] = pN | pp
	a[0x33] = pN | pp
	a[0x34] = pN | pp
	a[0x35] = pN | pp
	a[0x36] = pN | pp
	a[0x37] = pN | pp
	a[0x38] = pN | pp
	a[0x39] = pN | pp
	a[0x3A] = pP | pp
	a[0x3B] = pP | pp
	a[0x3C] = pS | pp
	a[0x3D] = pS | pp
	a[0x3E] = pS | pp
	a[0x3F] = pP | pp
	a[0x40] = pP | pp
	a[0x41] = pLu | pp
	a[0x42] = pLu | pp
	a[0x43] = pLu | pp
	a[0x44] = pLu | pp
	a[0x45] = pLu | pp
	a[0x46] = pLu | pp
	a[0x47] = pLu | pp
	a[0x48] = pLu | pp
	a[0x49] = pLu | pp
	a[0x4A] = pLu | pp
	a[0x4B] = pLu | pp
	a[0x4C] = pLu | pp
	a[0x4D] = pLu | pp
	a[0x4E] = pLu | pp
	a[0x4F] = pLu | pp
	a[0x50] = pLu | pp
	a[0x51] = pLu | pp
	a[0x52] = pLu | pp
	a[0x53] = pLu | pp
	a[0x54] = pLu | pp
	a[0x55] = pLu | pp
	a[0x56] = pLu | pp
	a[0x57] = pLu | pp
	a[0x58] = pLu | pp
	a[0x59] = pLu | pp
	a[0x5A] = pLu | pp
	a[0x5B] = pP | pp
	a[0x5C] = pP | pp
	a[0x5D] = pP | pp
	a[0x5E] = pS | pp
	a[0x5F] = pP | pp
	a[0x60] = pS | pp
	a[0x61] = pLl | pp
	a[0x62] = pLl | pp
	a[0x63] = pLl | pp
	a[0x64] = pLl | pp
	a[0x65] = pLl | pp
	a[0x66] = pLl | pp
	a[0x67] = pLl | pp
	a[0x68] = pLl | pp
	a[0x69] = pLl | pp
	a[0x6A] = pLl | pp
	a[0x6B] = pLl | pp
	a[0x6C] = pLl | pp
	a[0x6D] = pLl | pp
	a[0x6E] = pLl | pp
	a[0x6F] = pLl | pp
	a[0x70] = pLl | pp
	a[0x71] = pLl | pp
	a[0x72] = pLl | pp
	a[0x73] = pLl | pp
	a[0x74] = pLl | pp
	a[0x75] = pLl | pp
	a[0x76] = pLl | pp
	a[0x77] = pLl | pp
	a[0x78] = pLl | pp
	a[0x79] = pLl | pp
	a[0x7A] = pLl | pp
	a[0x7B] = pP | pp
	a[0x7C] = pS | pp
	a[0x7D] = pP | pp
	a[0x7E] = pS | pp
	a[0x7F] = pC
	a[0x80] = pC
	a[0x81] = pC
	a[0x82] = pC
	a[0x83] = pC
	a[0x84] = pC
	a[0x85] = pC
	a[0x86] = pC
	a[0x87] = pC
	a[0x88] = pC
	a[0x89] = pC
	a[0x8A] = pC
	a[0x8B] = pC
	a[0x8C] = pC
	a[0x8D] = pC
	a[0x8E] = pC
	a[0x8F] = pC
	a[0x90] = pC
	a[0x91] = pC
	a[0x92] = pC
	a[0x93] = pC
	a[0x94] = pC
	a[0x95] = pC
	a[0x96] = pC
	a[0x97] = pC
	a[0x98] = pC
	a[0x99] = pC
	a[0x9A] = pC
	a[0x9B] = pC
	a[0x9C] = pC
	a[0x9D] = pC
	a[0x9E] = pC
	a[0x9F] = pC
	a[0xA0] = pZ
	a[0xA1] = pP | pp
	a[0xA2] = pS | pp
	a[0xA3] = pS | pp
	a[0xA4] = pS | pp
	a[0xA5] = pS | pp
	a[0xA6] = pS | pp
	a[0xA7] = pP | pp
	a[0xA8] = pS | pp
	a[0xA9] = pS | pp
	a[0xAA] = pLo | pp
	a[0xAB] = pP | pp
	a[0xAC] = pS | pp
	a[0xAD] = 0
	a[0xAE] = pS | pp
	a[0xAF] = pS | pp
	a[0xB0] = pS | pp
	a[0xB1] = pS | pp
	a[0xB2] = pN | pp
	a[0xB3] = pN | pp
	a[0xB4] = pS | pp
	a[0xB5] = pLl | pp
	a[0xB6] = pP | pp
	a[0xB7] = pP | pp
	a[0xB8] = pS | pp
	a[0xB9] = pN | pp
	a[0xBA] = pLo | pp
	a[0xBB] = pP | pp
	a[0xBC] = pN | pp
	a[0xBD] = pN | pp
	a[0xBE] = pN | pp
	a[0xBF] = pP | pp
	a[0xC0] = pLu | pp
	a[0xC1] = pLu | pp
	a[0xC2] = pLu | pp
	a[0xC3] = pLu | pp
	a[0xC4] = pLu | pp
	a[0xC5] = pLu | pp
	a[0xC6] = pLu | pp
	a[0xC7] = pLu | pp
	a[0xC8] = pLu | pp
	a[0xC9] = pLu | pp
	a[0xCA] = pLu | pp
	a[0xCB] = pLu | pp
	a[0xCC] = pLu | pp
	a[0xCD] = pLu | pp
	a[0xCE] = pLu | pp
	a[0xCF] = pLu | pp
	a[0xD0] = pLu | pp
	a[0xD1] = pLu | pp
	a[0xD2] = pLu | pp
	a[0xD3] = pLu | pp
	a[0xD4] = pLu | pp
	a[0xD5] = pLu | pp
	a[0xD6] = pLu | pp
	a[0xD7] = pS | pp
	a[0xD8] = pLu | pp
	a[0xD9] = pLu | pp
	a[0xDA] = pLu | pp
	a[0xDB] = pLu | pp
	a[0xDC] = pLu | pp
	a[0xDD] = pLu | pp
	a[0xDE] = pLu | pp
	a[0xDF] = pLl | pp
	a[0xE0] = pLl | pp
	a[0xE1] = pLl | pp
	a[0xE2] = pLl | pp
	a[0xE3] = pLl | pp
	a[0xE4] = pLl | pp
	a[0xE5] = pLl | pp
	a[0xE6] = pLl | pp
	a[0xE7] = pLl | pp
	a[0xE8] = pLl | pp
	a[0xE9] = pLl | pp
	a[0xEA] = pLl | pp
	a[0xEB] = pLl | pp
	a[0xEC] = pLl | pp
	a[0xED] = pLl | pp
	a[0xEE] = pLl | pp
	a[0xEF] = pLl | pp
	a[0xF0] = pLl | pp
	a[0xF1] = pLl | pp
	a[0xF2] = pLl | pp
	a[0xF3] = pLl | pp
	a[0xF4] = pLl | pp
	a[0xF5] = pLl | pp
	a[0xF6] = pLl | pp
	a[0xF7] = pS | pp
	a[0xF8] = pLl | pp
	a[0xF9] = pLl | pp
	a[0xFA] = pLl | pp
	a[0xFB] = pLl | pp
	a[0xFC] = pLl | pp
	a[0xFD] = pLl | pp
	a[0xFE] = pLl | pp
	a[0xFF] = pLl | pp
	return a
}

func _asciiFold() (f []uint16) {

	a := make([]uint16, 128)
	_ = a
	a[0] = 0x0000
	a[1] = 0x0001
	a[2] = 0x0002
	a[3] = 0x0003
	a[4] = 0x0004
	a[5] = 0x0005
	a[6] = 0x0006
	a[7] = 0x0007
	a[8] = 0x0008
	a[9] = 0x0009
	a[10] = 0x000A
	a[11] = 0x000B
	a[12] = 0x000C
	a[13] = 0x000D
	a[14] = 0x000E
	a[15] = 0x000F
	a[16] = 0x0010
	a[17] = 0x0011
	a[18] = 0x0012
	a[19] = 0x0013
	a[20] = 0x0014
	a[21] = 0x0015
	a[22] = 0x0016
	a[23] = 0x0017
	a[24] = 0x0018
	a[25] = 0x0019
	a[26] = 0x001A
	a[27] = 0x001B
	a[28] = 0x001C
	a[29] = 0x001D
	a[30] = 0x001E
	a[31] = 0x001F
	a[32] = 0x0020
	a[33] = 0x0021
	a[34] = 0x0022
	a[35] = 0x0023
	a[36] = 0x0024
	a[37] = 0x0025
	a[38] = 0x0026
	a[39] = 0x0027
	a[40] = 0x0028
	a[41] = 0x0029
	a[42] = 0x002A
	a[43] = 0x002B
	a[44] = 0x002C
	a[45] = 0x002D
	a[46] = 0x002E
	a[47] = 0x002F
	a[48] = 0x0030
	a[49] = 0x0031
	a[50] = 0x0032
	a[51] = 0x0033
	a[52] = 0x0034
	a[53] = 0x0035
	a[54] = 0x0036
	a[55] = 0x0037
	a[56] = 0x0038
	a[57] = 0x0039
	a[58] = 0x003A
	a[59] = 0x003B
	a[60] = 0x003C
	a[61] = 0x003D
	a[62] = 0x003E
	a[63] = 0x003F
	a[64] = 0x0040
	a[65] = 0x0061
	a[66] = 0x0062
	a[67] = 0x0063
	a[68] = 0x0064
	a[69] = 0x0065
	a[70] = 0x0066
	a[71] = 0x0067
	a[72] = 0x0068
	a[73] = 0x0069
	a[74] = 0x006A
	a[75] = 0x006B
	a[76] = 0x006C
	a[77] = 0x006D
	a[78] = 0x006E
	a[79] = 0x006F
	a[80] = 0x0070
	a[81] = 0x0071
	a[82] = 0x0072
	a[83] = 0x0073
	a[84] = 0x0074
	a[85] = 0x0075
	a[86] = 0x0076
	a[87] = 0x0077
	a[88] = 0x0078
	a[89] = 0x0079
	a[90] = 0x007A
	a[91] = 0x005B
	a[92] = 0x005C
	a[93] = 0x005D
	a[94] = 0x005E
	a[95] = 0x005F
	a[96] = 0x0060
	a[97] = 0x0041
	a[98] = 0x0042
	a[99] = 0x0043
	a[100] = 0x0044
	a[101] = 0x0045
	a[102] = 0x0046
	a[103] = 0x0047
	a[104] = 0x0048
	a[105] = 0x0049
	a[106] = 0x004A
	a[107] = 0x212A
	a[108] = 0x004C
	a[109] = 0x004D
	a[110] = 0x004E
	a[111] = 0x004F
	a[112] = 0x0050
	a[113] = 0x0051
	a[114] = 0x0052
	a[115] = 0x017F
	a[116] = 0x0054
	a[117] = 0x0055
	a[118] = 0x0056
	a[119] = 0x0057
	a[120] = 0x0058
	a[121] = 0x0059
	a[122] = 0x005A
	a[123] = 0x007B
	a[124] = 0x007C
	a[125] = 0x007D
	a[126] = 0x007E
	a[127] = 0x007F
	return a
}

var _caseOrbitTable []foldPair

func init() {
	_caseOrbitTable = []foldPair{{0x004B, 0x006B}, {0x0053, 0x0073}, {0x006B, 0x212A}, {0x0073, 0x017F}, {0x00B5, 0x039C}, {0x00C5, 0x00E5}, {0x00DF, 0x1E9E}, {0x00E5, 0x212B}, {0x0130, 0x0130}, {0x0131, 0x0131}, {0x017F, 0x0053}, {0x01C4, 0x01C5}, {0x01C5, 0x01C6}, {0x01C6, 0x01C4}, {0x01C7, 0x01C8}, {0x01C8, 0x01C9}, {0x01C9, 0x01C7}, {0x01CA, 0x01CB}, {0x01CB, 0x01CC}, {0x01CC, 0x01CA}, {0x01F1, 0x01F2}, {0x01F2, 0x01F3}, {0x01F3, 0x01F1}, {0x0345, 0x0399}, {0x0392, 0x03B2}, {0x0395, 0x03B5}, {0x0398, 0x03B8}, {0x0399, 0x03B9}, {0x039A, 0x03BA}, {0x039C, 0x03BC}, {0x03A0, 0x03C0}, {0x03A1, 0x03C1}, {0x03A3, 0x03C2}, {0x03A6, 0x03C6}, {0x03A9, 0x03C9}, {0x03B2, 0x03D0}, {0x03B5, 0x03F5}, {0x03B8, 0x03D1}, {0x03B9, 0x1FBE}, {0x03BA, 0x03F0}, {0x03BC, 0x00B5}, {0x03C0, 0x03D6}, {0x03C1, 0x03F1}, {0x03C2, 0x03C3}, {0x03C3, 0x03A3}, {0x03C6, 0x03D5}, {0x03C9, 0x2126}, {0x03D0, 0x0392}, {0x03D1, 0x03F4}, {0x03D5, 0x03A6}, {0x03D6, 0x03A0}, {0x03F0, 0x039A}, {0x03F1, 0x03A1}, {0x03F4, 0x0398}, {0x03F5, 0x0395}, {0x0412, 0x0432}, {0x0414, 0x0434}, {0x041E, 0x043E}, {0x0421, 0x0441}, {0x0422, 0x0442}, {0x042A, 0x044A}, {0x0432, 0x1C80}, {0x0434, 0x1C81}, {0x043E, 0x1C82}, {0x0441, 0x1C83}, {0x0442, 0x1C84}, {0x044A, 0x1C86}, {0x0462, 0x0463}, {0x0463, 0x1C87}, {0x1C80, 0x0412}, {0x1C81, 0x0414}, {0x1C82, 0x041E}, {0x1C83, 0x0421}, {0x1C84, 0x1C85}, {0x1C85, 0x0422}, {0x1C86, 0x042A}, {0x1C87, 0x0462}, {0x1C88, 0xA64A}, {0x1E60, 0x1E61}, {0x1E61, 0x1E9B}, {0x1E9B, 0x1E60}, {0x1E9E, 0x00DF}, {0x1FBE, 0x0345}, {0x2126, 0x03A9}, {0x212A, 0x004B}, {0x212B, 0x00C5}, {0xA64A, 0xA64B}, {0xA64B, 0x1C88}}
}

func _caseOrbit() (orbit []foldPair) { return _caseOrbitTable }

func FoldCategory() (folds map[string]*RangeTable) {
	return map[string]*RangeTable{"L": foldL(), "Ll": foldLl(), "Lt": foldLt(), "Lu": foldLu(), "M": foldM(), "Mn": foldMn()}
}

func foldL() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x0345, 0x0345, 1}}}
}

func foldLl() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x0041, 0x005a, 1}, {0x00c0, 0x00d6, 1}, {0x00d8, 0x00de, 1}, {0x0100, 0x012e, 2}, {0x0132, 0x0136, 2}, {0x0139, 0x0147, 2}, {0x014a, 0x0178, 2}, {0x0179, 0x017d, 2}, {0x0181, 0x0182, 1}, {0x0184, 0x0186, 2}, {0x0187, 0x0189, 2}, {0x018a, 0x018b, 1}, {0x018e, 0x0191, 1}, {0x0193, 0x0194, 1}, {0x0196, 0x0198, 1}, {0x019c, 0x019d, 1}, {0x019f, 0x01a0, 1}, {0x01a2, 0x01a6, 2}, {0x01a7, 0x01a9, 2}, {0x01ac, 0x01ae, 2}, {0x01af, 0x01b1, 2}, {0x01b2, 0x01b3, 1}, {0x01b5, 0x01b7, 2}, {0x01b8, 0x01bc, 4}, {0x01c4, 0x01c5, 1}, {0x01c7, 0x01c8, 1}, {0x01ca, 0x01cb, 1}, {0x01cd, 0x01db, 2}, {0x01de, 0x01ee, 2}, {0x01f1, 0x01f2, 1}, {0x01f4, 0x01f6, 2}, {0x01f7, 0x01f8, 1}, {0x01fa, 0x0232, 2}, {0x023a, 0x023b, 1}, {0x023d, 0x023e, 1}, {0x0241, 0x0243, 2}, {0x0244, 0x0246, 1}, {0x0248, 0x024e, 2}, {0x0345, 0x0370, 43}, {0x0372, 0x0376, 4}, {0x037f, 0x0386, 7}, {0x0388, 0x038a, 1}, {0x038c, 0x038e, 2}, {0x038f, 0x0391, 2}, {0x0392, 0x03a1, 1}, {0x03a3, 0x03ab, 1}, {0x03cf, 0x03d8, 9}, {0x03da, 0x03ee, 2}, {0x03f4, 0x03f7, 3}, {0x03f9, 0x03fa, 1}, {0x03fd, 0x042f, 1}, {0x0460, 0x0480, 2}, {0x048a, 0x04c0, 2}, {0x04c1, 0x04cd, 2}, {0x04d0, 0x052e, 2}, {0x0531, 0x0556, 1}, {0x10a0, 0x10c5, 1}, {0x10c7, 0x10cd, 6}, {0x13a0, 0x13f5, 1}, {0x1c90, 0x1cba, 1}, {0x1cbd, 0x1cbf, 1}, {0x1e00, 0x1e94, 2}, {0x1e9e, 0x1efe, 2}, {0x1f08, 0x1f0f, 1}, {0x1f18, 0x1f1d, 1}, {0x1f28, 0x1f2f, 1}, {0x1f38, 0x1f3f, 1}, {0x1f48, 0x1f4d, 1}, {0x1f59, 0x1f5f, 2}, {0x1f68, 0x1f6f, 1}, {0x1f88, 0x1f8f, 1}, {0x1f98, 0x1f9f, 1}, {0x1fa8, 0x1faf, 1}, {0x1fb8, 0x1fbc, 1}, {0x1fc8, 0x1fcc, 1}, {0x1fd8, 0x1fdb, 1}, {0x1fe8, 0x1fec, 1}, {0x1ff8, 0x1ffc, 1}, {0x2126, 0x212a, 4}, {0x212b, 0x2132, 7}, {0x2183, 0x2c00, 2685}, {0x2c01, 0x2c2f, 1}, {0x2c60, 0x2c62, 2}, {0x2c63, 0x2c64, 1}, {0x2c67, 0x2c6d, 2}, {0x2c6e, 0x2c70, 1}, {0x2c72, 0x2c75, 3}, {0x2c7e, 0x2c80, 1}, {0x2c82, 0x2ce2, 2}, {0x2ceb, 0x2ced, 2}, {0x2cf2, 0xa640, 31054}, {0xa642, 0xa66c, 2}, {0xa680, 0xa69a, 2}, {0xa722, 0xa72e, 2}, {0xa732, 0xa76e, 2}, {0xa779, 0xa77d, 2}, {0xa77e, 0xa786, 2}, {0xa78b, 0xa78d, 2}, {0xa790, 0xa792, 2}, {0xa796, 0xa7aa, 2}, {0xa7ab, 0xa7ae, 1}, {0xa7b0, 0xa7b4, 1}, {0xa7b6, 0xa7c4, 2}, {0xa7c5, 0xa7c7, 1}, {0xa7c9, 0xa7d0, 7}, {0xa7d6, 0xa7d8, 2}, {0xa7f5, 0xff21, 22316}, {0xff22, 0xff3a, 1}}, R32: []Range32{{0x10400, 0x10427, 1}, {0x104b0, 0x104d3, 1}, {0x10570, 0x1057a, 1}, {0x1057c, 0x1058a, 1}, {0x1058c, 0x10592, 1}, {0x10594, 0x10595, 1}, {0x10c80, 0x10cb2, 1}, {0x118a0, 0x118bf, 1}, {0x16e40, 0x16e5f, 1}, {0x1e900, 0x1e921, 1}}, LatinOffset: 3}
}

func foldLt() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x01c4, 0x01c6, 2}, {0x01c7, 0x01c9, 2}, {0x01ca, 0x01cc, 2}, {0x01f1, 0x01f3, 2}, {0x1f80, 0x1f87, 1}, {0x1f90, 0x1f97, 1}, {0x1fa0, 0x1fa7, 1}, {0x1fb3, 0x1fc3, 16}, {0x1ff3, 0x1ff3, 1}}}
}

func foldLu() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x0061, 0x007a, 1}, {0x00b5, 0x00df, 42}, {0x00e0, 0x00f6, 1}, {0x00f8, 0x00ff, 1}, {0x0101, 0x012f, 2}, {0x0133, 0x0137, 2}, {0x013a, 0x0148, 2}, {0x014b, 0x0177, 2}, {0x017a, 0x017e, 2}, {0x017f, 0x0180, 1}, {0x0183, 0x0185, 2}, {0x0188, 0x018c, 4}, {0x0192, 0x0195, 3}, {0x0199, 0x019a, 1}, {0x019e, 0x01a1, 3}, {0x01a3, 0x01a5, 2}, {0x01a8, 0x01ad, 5}, {0x01b0, 0x01b4, 4}, {0x01b6, 0x01b9, 3}, {0x01bd, 0x01bf, 2}, {0x01c5, 0x01c6, 1}, {0x01c8, 0x01c9, 1}, {0x01cb, 0x01cc, 1}, {0x01ce, 0x01dc, 2}, {0x01dd, 0x01ef, 2}, {0x01f2, 0x01f3, 1}, {0x01f5, 0x01f9, 4}, {0x01fb, 0x021f, 2}, {0x0223, 0x0233, 2}, {0x023c, 0x023f, 3}, {0x0240, 0x0242, 2}, {0x0247, 0x024f, 2}, {0x0250, 0x0254, 1}, {0x0256, 0x0257, 1}, {0x0259, 0x025b, 2}, {0x025c, 0x0260, 4}, {0x0261, 0x0265, 2}, {0x0266, 0x0268, 2}, {0x0269, 0x026c, 1}, {0x026f, 0x0271, 2}, {0x0272, 0x0275, 3}, {0x027d, 0x0280, 3}, {0x0282, 0x0283, 1}, {0x0287, 0x028c, 1}, {0x0292, 0x029d, 11}, {0x029e, 0x0345, 167}, {0x0371, 0x0373, 2}, {0x0377, 0x037b, 4}, {0x037c, 0x037d, 1}, {0x03ac, 0x03af, 1}, {0x03b1, 0x03ce, 1}, {0x03d0, 0x03d1, 1}, {0x03d5, 0x03d7, 1}, {0x03d9, 0x03ef, 2}, {0x03f0, 0x03f3, 1}, {0x03f5, 0x03fb, 3}, {0x0430, 0x045f, 1}, {0x0461, 0x0481, 2}, {0x048b, 0x04bf, 2}, {0x04c2, 0x04ce, 2}, {0x04cf, 0x052f, 2}, {0x0561, 0x0586, 1}, {0x10d0, 0x10fa, 1}, {0x10fd, 0x10ff, 1}, {0x13f8, 0x13fd, 1}, {0x1c80, 0x1c88, 1}, {0x1d79, 0x1d7d, 4}, {0x1d8e, 0x1e01, 115}, {0x1e03, 0x1e95, 2}, {0x1e9b, 0x1ea1, 6}, {0x1ea3, 0x1eff, 2}, {0x1f00, 0x1f07, 1}, {0x1f10, 0x1f15, 1}, {0x1f20, 0x1f27, 1}, {0x1f30, 0x1f37, 1}, {0x1f40, 0x1f45, 1}, {0x1f51, 0x1f57, 2}, {0x1f60, 0x1f67, 1}, {0x1f70, 0x1f7d, 1}, {0x1fb0, 0x1fb1, 1}, {0x1fbe, 0x1fd0, 18}, {0x1fd1, 0x1fe0, 15}, {0x1fe1, 0x1fe5, 4}, {0x214e, 0x2184, 54}, {0x2c30, 0x2c5f, 1}, {0x2c61, 0x2c65, 4}, {0x2c66, 0x2c6c, 2}, {0x2c73, 0x2c76, 3}, {0x2c81, 0x2ce3, 2}, {0x2cec, 0x2cee, 2}, {0x2cf3, 0x2d00, 13}, {0x2d01, 0x2d25, 1}, {0x2d27, 0x2d2d, 6}, {0xa641, 0xa66d, 2}, {0xa681, 0xa69b, 2}, {0xa723, 0xa72f, 2}, {0xa733, 0xa76f, 2}, {0xa77a, 0xa77c, 2}, {0xa77f, 0xa787, 2}, {0xa78c, 0xa791, 5}, {0xa793, 0xa794, 1}, {0xa797, 0xa7a9, 2}, {0xa7b5, 0xa7c3, 2}, {0xa7c8, 0xa7ca, 2}, {0xa7d1, 0xa7d7, 6}, {0xa7d9, 0xa7f6, 29}, {0xab53, 0xab70, 29}, {0xab71, 0xabbf, 1}, {0xff41, 0xff5a, 1}}, R32: []Range32{{0x10428, 0x1044f, 1}, {0x104d8, 0x104fb, 1}, {0x10597, 0x105a1, 1}, {0x105a3, 0x105b1, 1}, {0x105b3, 0x105b9, 1}, {0x105bb, 0x105bc, 1}, {0x10cc0, 0x10cf2, 1}, {0x118c0, 0x118df, 1}, {0x16e60, 0x16e7f, 1}, {0x1e922, 0x1e943, 1}}, LatinOffset: 4}
}

func foldM() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x0399, 0x03b9, 32}, {0x1fbe, 0x1fbe, 1}}}
}

func foldMn() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x0399, 0x03b9, 32}, {0x1fbe, 0x1fbe, 1}}}
}

func FoldScript() (folds map[string]*RangeTable) {
	return map[string]*RangeTable{"Common": foldCommon(), "Greek": foldGreek(), "Inherited": foldInherited()}
}

func foldCommon() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x039c, 0x03bc, 32}}}
}

func foldGreek() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x00b5, 0x0345, 656}}}
}

func foldInherited() (rt *RangeTable) {
	return &RangeTable{R16: []Range16{{0x0399, 0x03b9, 32}, {0x1fbe, 0x1fbe, 1}}}
}
