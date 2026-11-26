package types

import "exocomp/schemas"

type Fact struct {
	ID          string           `json:"id"`
	Summary     string           `json:"summary"`
	Detail      string           `json:"detail,omitempty"`
	Kind        FactKind         `json:"kind"`
	Confidence  Confidence       `json:"confidence"`
	Evidence    string           `json:"evidence,omitempty"`
	AssetIDs    []string         `json:"asset_ids,omitempty"`
	FindingIDs  []string         `json:"finding_ids,omitempty"`
	Tags        []string         `json:"tags,omitempty"`
	Source      string           `json:"source,omitempty"`
	CreatedAt   schemas.Datetime `json:"created_at"`
	UpdatedAt   schemas.Datetime `json:"updated_at"`
	ConfirmedAt schemas.Datetime `json:"confirmed_at,omitempty"`
	ConfirmedBy string           `json:"confirmed_by,omitempty"`
}

func (fact *Fact) Validate() bool {

	if IsFactID(fact.ID) == false {
		return false
	} else if fact.Summary == "" {
		return false
	} else if fact.Kind.IsValid() == false {
		return false
	} else if fact.Confidence.IsValid() == false {
		return false
	}

	for _, asset_id := range fact.AssetIDs {

		if IsAssetID(asset_id) == false {
			return false
		}

	}

	for _, finding_id := range fact.FindingIDs {

		if IsFindingID(finding_id) == false {
			return false
		}

	}

	return true

}
