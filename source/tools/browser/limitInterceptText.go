package browser

func limitInterceptText(value string) string {

	if len(value) <= 256 {
		return value
	} else {
		return value[0:256] + "..."
	}

}
