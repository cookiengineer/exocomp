package sarif

type Rule struct {
	ID                   string        `json:"id"`
	Name                 string        `json:"name"`
	ShortDescription     Message       `json:"shortDescription"`
	FullDescription      Message       `json:"fullDescription"`
	Help                 Message       `json:"help"`
	Properties           Properties    `json:"properties"`
	DefaultConfiguration Configuration `json:"defaultConfiguration"`
}
