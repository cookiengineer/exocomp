package types

type Provider struct {
	URL     string  `json:"url" yaml:"url"`
	Alias   string  `json:"alias" yaml:"alias"`
	Token   string  `json:"token" yaml:"token"`
	Pricing Pricing `json:"pricing" yaml:"pricing"`
}
