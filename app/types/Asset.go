package types

import app_schemas "exocomp-app/schemas"

type Asset struct {
	ID         string               `json:"id"`
	Type       string               `json:"type"`
	Value      string               `json:"value"`
	ParentID   string               `json:"parent_id,omitempty"`
	Domain     string               `json:"domain,omitempty"`
	IP         string               `json:"ip,omitempty"`
	Port       int                  `json:"port,omitempty"`
	URL        string               `json:"url,omitempty"`
	Endpoint   string               `json:"endpoint,omitempty"`
	Technology []string             `json:"technology,omitempty"`
	Props      map[string]string    `json:"props,omitempty"`
	Source     string               `json:"source,omitempty"`
	Confidence string               `json:"confidence,omitempty"`
	FirstSeen  app_schemas.Datetime `json:"first_seen"`
	LastSeen   app_schemas.Datetime `json:"last_seen"`
	InScope    bool                 `json:"in_scope"`
	Tested     bool                 `json:"tested"`
	Tags       []string             `json:"tags,omitempty"`
}
