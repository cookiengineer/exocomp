package interaction

type Item struct {
	Kind        string
	Value       string
	Description string
	Type        string
	Required    bool
}

// Label is the text shown in the completion's first column.
func (item Item) Label() string {

	if item.Kind == "parameter" {

		if item.Required == true {
			return item.Value + "=*"
		} else {
			return item.Value + "="
		}

	} else if item.Kind == "tool" {
		return "/" + item.Value
	} else {
		return item.Value
	}

}

// DescriptionLine is the text shown in the completion's second column.
func (item Item) DescriptionLine() string {

	if item.Type != "" {
		return "[" + item.Type + "] " + item.Description
	} else {
		return item.Description
	}

}
