package types

import "exocomp/schemas"

type SampleIOC struct {
	ID          string           `json:"id"`
	Type        SampleIOCType    `json:"type"`
	Value       string           `json:"value"`
	Context     string           `json:"context,omitempty"`
	Confidence  Confidence       `json:"confidence"`
	Tags        []string         `json:"tags"`
	ArtifactIDs []string         `json:"artifact_ids"`
	CreatedAt   schemas.Datetime `json:"created_at"`
	UpdatedAt   schemas.Datetime `json:"updated_at"`
}

func (ioc *SampleIOC) Validate() bool {

	if IsSampleIOCID(ioc.ID) == false {
		return false
	} else if ioc.Type.IsValid() == false {
		return false
	} else if ioc.Value == "" {
		return false
	} else if ioc.Confidence.IsValid() == false {
		return false
	}

	for _, artifact_id := range ioc.ArtifactIDs {

		if IsSampleArtifactID(artifact_id) == false {
			return false
		}

	}

	return true

}
