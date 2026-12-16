package types

import "exocomp/schemas"

type SampleArtifact struct {
	ID               string             `json:"id"`
	Kind             SampleArtifactKind `json:"kind"`
	Title            string             `json:"title"`
	Filename         string             `json:"filename"`
	ContentType      string             `json:"content_type"`
	SHA256           string             `json:"sha256"`
	Size             int64              `json:"size"`
	ParentArtifactID string             `json:"parent_artifact_id,omitempty"`
	Tags             []string           `json:"tags"`
	CreatedAt        schemas.Datetime   `json:"created_at"`
}

func (artifact *SampleArtifact) Validate() bool {

	if IsSampleArtifactID(artifact.ID) == false {
		return false
	} else if artifact.Kind.IsValid() == false {
		return false
	} else if artifact.Title == "" {
		return false
	} else if artifact.Filename == "" {
		return false
	} else if isSHA256Hex(artifact.SHA256) == false {
		return false
	} else if artifact.Size < 0 {
		return false
	} else if artifact.ParentArtifactID != "" && IsSampleArtifactID(artifact.ParentArtifactID) == false {
		return false
	}

	return true

}
