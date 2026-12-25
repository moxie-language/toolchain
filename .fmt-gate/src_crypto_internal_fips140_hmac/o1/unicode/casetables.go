package unicode

func TurkishCase() (sc []CaseRange) { return _TurkishCase() }

func AzeriCase() (sc []CaseRange) { return _TurkishCase() }

func _TurkishCase() (sc []CaseRange) {
	return []CaseRange{CaseRange{0x0049, 0x0049, d{0, 0x131 - 0x49, 0}}, CaseRange{0x0069, 0x0069, d{0x130 - 0x69, 0, 0x130 - 0x69}}, CaseRange{0x0130, 0x0130, d{0, 0x69 - 0x130, 0}}, CaseRange{0x0131, 0x0131, d{0x49 - 0x131, 0, 0x49 - 0x131}}}
}
