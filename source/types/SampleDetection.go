package types

import "exocomp/schemas"

type SampleDetection struct {
	ID          string                `json:"id"`
	Format      SampleDetectionFormat `json:"format"`
	Title       string                `json:"title"`
	Description string                `json:"description,omitempty"`
	ArtifactID  string                `json:"artifact_id"`
	Confidence  Confidence            `json:"confidence"`
	CreatedAt   schemas.Datetime      `json:"created_at"`
	UpdatedAt   schemas.Datetime      `json:"updated_at"`
}

func (detection *SampleDetection) Validate() bool {

	if IsSampleDetectionID(detection.ID) == false {
		return false
	} else if detection.Format.IsValid() == false {
		return false
	} else if detection.Title == "" {
		return false
	} else if IsSampleArtifactID(detection.ArtifactID) == false {
		return false
	} else if detection.Confidence.IsValid() == false {
		return false
	}

	return true

}
