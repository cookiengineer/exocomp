package sarif

func limitText(value string, maximum int) string {

	if maximum <= 0 || len(value) <= maximum {
		return value
	} else {
		return value[0:maximum]
	}

}
