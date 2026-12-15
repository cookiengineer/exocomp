package sidebar

import "time"

type ActivityEntry struct {
	ID          string
	Title       string
	Kind        string
	Date        time.Time
	Type        string
	File        string
	Symbol      string
	Description string
	Fixed       bool
	AssetType   string
	Endpoint    string
	Severity    string
	Status      string
}
