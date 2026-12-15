package text

func clusterWidth(cluster string) int {

	runes := []rune(cluster)

	if len(runes) > 0 {

		base := runes[0]

		if base >= 32 && (base < 0x7f || base >= 0xa0) {

			base_width := RuneWidth(base)
			has_emoji_presentation := false
			has_joiner := false

			for _, value := range runes[1:] {

				if value == 0xfe0f || value == 0x20e3 {
					has_emoji_presentation = true
				} else if value == 0x200d {
					has_joiner = true
				}

			}

			if has_emoji_presentation == true || has_joiner == true {
				return max(2, base_width)
			} else {
				return base_width
			}

		} else {
			return 0
		}

	} else {
		return 0
	}

}
