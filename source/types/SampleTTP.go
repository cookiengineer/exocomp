package types

import "exocomp/schemas"

type SampleTTP struct {
	ID          string           `json:"id"`
	TechniqueID string           `json:"technique_id"`
	Name        string           `json:"name,omitempty"`
	Description string           `json:"description,omitempty"`
	Confidence  Confidence       `json:"confidence"`
	ArtifactIDs []string         `json:"artifact_ids"`
	BehaviorIDs []string         `json:"behavior_ids"`
	CreatedAt   schemas.Datetime `json:"created_at"`
	UpdatedAt   schemas.Datetime `json:"updated_at"`
}

func (ttp *SampleTTP) Validate() bool {

	if IsSampleTTPID(ttp.ID) == false {
		return false
	} else if IsAttackTechniqueID(ttp.TechniqueID) == false {
		return false
	} else if ttp.Confidence.IsValid() == false {
		return false
	}

	for _, artifact_id := range ttp.ArtifactIDs {

		if IsSampleArtifactID(artifact_id) == false {
			return false
		}

	}

	for _, behavior_id := range ttp.BehaviorIDs {

		if IsSampleBehaviorID(behavior_id) == false {
			return false
		}

	}

	return true

}
