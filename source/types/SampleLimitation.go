package types

import "exocomp/schemas"

type SampleLimitation struct {
	ID          string           `json:"id"`
	Description string           `json:"description"`
	Impact      string           `json:"impact,omitempty"`
	Confidence  Confidence       `json:"confidence"`
	ArtifactIDs []string         `json:"artifact_ids"`
	CreatedAt   schemas.Datetime `json:"created_at"`
	UpdatedAt   schemas.Datetime `json:"updated_at"`
}

func (limitation *SampleLimitation) Validate() bool {

	if IsSampleLimitationID(limitation.ID) == false {
		return false
	} else if limitation.Description == "" {
		return false
	} else if limitation.Confidence.IsValid() == false {
		return false
	}

	for _, artifact_id := range limitation.ArtifactIDs {

		if IsSampleArtifactID(artifact_id) == false {
			return false
		}

	}

	return true

}
