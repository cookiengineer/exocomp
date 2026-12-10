package sarif

func ResultViews(data []byte, sandbox string) ([]View, int, error) {

	document, err0 := Unmarshal(data)

	if err0 == nil {

		result, invalid := Views(document, sandbox)
		return result, invalid, nil

	} else {
		return nil, 0, err0
	}

}
