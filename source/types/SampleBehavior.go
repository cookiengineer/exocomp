package types

import "exocomp/schemas"

type SampleBehavior struct {
	ID            string                 `json:"id"`
	Category      SampleBehaviorCategory `json:"category"`
	Title         string                 `json:"title"`
	Description   string                 `json:"description,omitempty"`
	Trigger       string                 `json:"trigger,omitempty"`
	Preconditions string                 `json:"preconditions,omitempty"`
	Confidence    Confidence             `json:"confidence"`
	ArtifactIDs   []string               `json:"artifact_ids"`
	TTPIDs        []string               `json:"ttp_ids"`
	CreatedAt     schemas.Datetime       `json:"created_at"`
	UpdatedAt     schemas.Datetime       `json:"updated_at"`
}

func (behavior *SampleBehavior) Validate() bool {

	if IsSampleBehaviorID(behavior.ID) == false {
		return false
	} else if behavior.Category.IsValid() == false {
		return false
	} else if behavior.Title == "" {
		return false
	} else if behavior.Confidence.IsValid() == false {
		return false
	} else if len(behavior.Title) > 200 {
		return false
	}

	for _, artifact_id := range behavior.ArtifactIDs {

		if IsSampleArtifactID(artifact_id) == false {
			return false
		}

	}

	for _, ttp_id := range behavior.TTPIDs {

		if IsSampleTTPID(ttp_id) == false {
			return false
		}

	}

	return true

}
