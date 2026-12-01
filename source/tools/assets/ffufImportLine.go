package assets

type ffufImportLine struct {
	Input            map[string]string `json:"input"`
	Status           int               `json:"status"`
	Length           int               `json:"length"`
	Words            int               `json:"words"`
	Lines            int               `json:"lines"`
	ContentType      string            `json:"content-type"`
	RedirectLocation string            `json:"redirectlocation"`
	Duration         int64             `json:"duration"`
	URL              string            `json:"url"`
	Host             string            `json:"host"`
}
