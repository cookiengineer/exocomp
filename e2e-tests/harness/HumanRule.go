package harness

import "exocomp/types"

type HumanRule struct {
	Match    string             `json:"match"`
	Answer   string             `json:"answer"`
	GrantAll bool               `json:"grant_all"`
	Grant    []types.Capability `json:"grant"`
}
