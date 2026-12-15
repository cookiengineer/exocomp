package markdown

func stringTable(element *Element) string {

	if element == nil {
		return ""
	} else {
		return ParseTable(element.Text).String()
	}

}
