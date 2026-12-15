package text

func isWideRune(value rune) bool {

	return (value >= 0x1100 && value <= 0x115f) ||
		(value >= 0x231a && value <= 0x231b) ||
		value == 0x2329 ||
		value == 0x232a ||
		(value >= 0x23e9 && value <= 0x23ec) ||
		value == 0x23f0 ||
		value == 0x23f3 ||
		(value >= 0x25fd && value <= 0x25fe) ||
		(value >= 0x2614 && value <= 0x2615) ||
		(value >= 0x2648 && value <= 0x2653) ||
		value == 0x267f ||
		value == 0x2693 ||
		value == 0x26a1 ||
		(value >= 0x26aa && value <= 0x26ab) ||
		(value >= 0x26bd && value <= 0x26be) ||
		(value >= 0x26c4 && value <= 0x26c5) ||
		value == 0x26ce ||
		value == 0x26d4 ||
		value == 0x26ea ||
		(value >= 0x26f2 && value <= 0x26f3) ||
		value == 0x26f5 ||
		value == 0x26fa ||
		value == 0x26fd ||
		value == 0x2705 ||
		(value >= 0x270a && value <= 0x270b) ||
		value == 0x2728 ||
		value == 0x274c ||
		value == 0x274e ||
		(value >= 0x2753 && value <= 0x2755) ||
		value == 0x2757 ||
		(value >= 0x2795 && value <= 0x2797) ||
		value == 0x27b0 ||
		value == 0x27bf ||
		(value >= 0x2b1b && value <= 0x2b1c) ||
		value == 0x2b50 ||
		value == 0x2b55 ||
		(value >= 0x2e80 && value <= 0xa4cf && value != 0x303f) ||
		(value >= 0xac00 && value <= 0xd7a3) ||
		(value >= 0xf900 && value <= 0xfaff) ||
		(value >= 0xfe10 && value <= 0xfe19) ||
		(value >= 0xfe30 && value <= 0xfe6f) ||
		(value >= 0xff00 && value <= 0xff60) ||
		(value >= 0xffe0 && value <= 0xffe6) ||
		(value >= 0x1f004 && value <= 0x1f004) ||
		value == 0x1f0cf ||
		(value >= 0x1f18e && value <= 0x1f19a) ||
		(value >= 0x1f1e6 && value <= 0x1f1ff) ||
		(value >= 0x1f200 && value <= 0x1f2ff) ||
		(value >= 0x1f300 && value <= 0x1f64f) ||
		(value >= 0x1f680 && value <= 0x1f6ff) ||
		(value >= 0x1f780 && value <= 0x1f7ff) ||
		(value >= 0x1f900 && value <= 0x1f9ff) ||
		(value >= 0x1fa00 && value <= 0x1faff) ||
		(value >= 0x20000 && value <= 0x3fffd)

}
