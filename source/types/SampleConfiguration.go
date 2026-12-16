package types

import "exocomp/schemas"

type SampleConfiguration struct {
	ID          string                      `json:"id"`
	Category    SampleConfigurationCategory `json:"category"`
	Name        string                      `json:"name"`
	Description string                      `json:"description,omitempty"`
	Fields      map[string]string           `json:"fields"`
	Confidence  Confidence                  `json:"confidence"`
	ArtifactIDs []string                    `json:"artifact_ids"`
	CreatedAt   schemas.Datetime            `json:"created_at"`
	UpdatedAt   schemas.Datetime            `json:"updated_at"`
}

func (configuration *SampleConfiguration) Validate() bool {

	if IsSampleConfigurationID(configuration.ID) == false {
		return false
	} else if configuration.Category.IsValid() == false {
		return false
	} else if configuration.Name == "" {
		return false
	} else if configuration.Confidence.IsValid() == false {
		return false
	}

	for _, artifact_id := range configuration.ArtifactIDs {

		if IsSampleArtifactID(artifact_id) == false {
			return false
		}

	}

	return true

}
