package types

import app_schemas "exocomp-app/schemas"

type SampleSummary struct {
	ID             string               `json:"id"`
	SHA256         string               `json:"sha256"`
	Size           int64                `json:"size"`
	Filename       string               `json:"filename"`
	Format         string               `json:"format"`
	Source         string               `json:"source,omitempty"`
	Family         string               `json:"family,omitempty"`
	Classification string               `json:"classification,omitempty"`
	Tags           []string             `json:"tags"`
	ArtifactCount  int                  `json:"artifact_count"`
	BehaviorCount  int                  `json:"behavior_count"`
	IOCCount       int                  `json:"ioc_count"`
	TTPCount       int                  `json:"ttp_count"`
	DetectionCount int                  `json:"detection_count"`
	CreatedAt      app_schemas.Datetime `json:"created_at"`
	UpdatedAt      app_schemas.Datetime `json:"updated_at"`
}
