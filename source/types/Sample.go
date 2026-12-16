package types

import "exocomp/schemas"

type Sample struct {
	ID                 string           `json:"id"`
	SHA256             string           `json:"sha256"`
	Size               int64            `json:"size"`
	Filename           string           `json:"filename"`
	Format             string           `json:"format"`
	Source             string           `json:"source,omitempty"`
	Scope              string           `json:"scope,omitempty"`
	Family             string           `json:"family,omitempty"`
	Classification     string           `json:"classification,omitempty"`
	Tags               []string         `json:"tags"`
	AssetIDs           []string         `json:"asset_ids"`
	FindingIDs         []string         `json:"finding_ids"`
	OriginalArtifactID string           `json:"original_artifact_id"`
	Artifacts          []SampleArtifact `json:"artifacts"`
	Analysis           SampleAnalysis   `json:"analysis"`
	CreatedAt          schemas.Datetime `json:"created_at"`
	UpdatedAt          schemas.Datetime `json:"updated_at"`
}

func (sample *Sample) Validate() bool {

	if IsSampleID(sample.ID) == false {
		return false
	} else if isSHA256Hex(sample.SHA256) == false {
		return false
	} else if sample.Size < 0 {
		return false
	} else if sample.Filename == "" {
		return false
	} else if IsSampleArtifactID(sample.OriginalArtifactID) == false {
		return false
	} else if sample.Analysis.Validate() == false {
		return false
	}

	for _, asset_id := range sample.AssetIDs {

		if IsAssetID(asset_id) == false {
			return false
		}

	}

	for _, finding_id := range sample.FindingIDs {

		if IsFindingID(finding_id) == false {
			return false
		}

	}

	artifact_ids := make(map[string]bool, len(sample.Artifacts))
	behavior_ids := make(map[string]bool, len(sample.Analysis.Behaviors))
	ttp_ids := make(map[string]bool, len(sample.Analysis.TTPs))

	for index := range sample.Artifacts {

		artifact := sample.Artifacts[index]

		if artifact.Validate() == false {
			return false
		} else if artifact_ids[artifact.ID] == true {
			return false
		} else {
			artifact_ids[artifact.ID] = true
		}

	}
	if artifact_ids[sample.OriginalArtifactID] == true {

		for index := range sample.Artifacts {

			artifact := sample.Artifacts[index]

			if artifact.ParentArtifactID != "" && artifact_ids[artifact.ParentArtifactID] == false {
				return false
			}

		}

		for index := range sample.Analysis.Behaviors {

			behavior := sample.Analysis.Behaviors[index]

			if behavior_ids[behavior.ID] == true {
				return false
			} else {
				behavior_ids[behavior.ID] = true
			}

		}

		for index := range sample.Analysis.TTPs {

			ttp := sample.Analysis.TTPs[index]

			if ttp_ids[ttp.ID] == true {
				return false
			} else {
				ttp_ids[ttp.ID] = true
			}

		}

		seen_iocs := make(map[string]bool, len(sample.Analysis.IOCs))

		for index := range sample.Analysis.IOCs {

			ioc := sample.Analysis.IOCs[index]

			if seen_iocs[ioc.ID] == true {
				return false
			} else {
				seen_iocs[ioc.ID] = true
			}

		}

		seen_configurations := make(map[string]bool, len(sample.Analysis.Configurations))

		for index := range sample.Analysis.Configurations {

			configuration := sample.Analysis.Configurations[index]

			if seen_configurations[configuration.ID] == true {
				return false
			} else {
				seen_configurations[configuration.ID] = true
			}

		}

		seen_exploits := make(map[string]bool, len(sample.Analysis.Exploits))

		for index := range sample.Analysis.Exploits {

			exploit := sample.Analysis.Exploits[index]

			if seen_exploits[exploit.ID] == true {
				return false
			} else {
				seen_exploits[exploit.ID] = true
			}

		}

		seen_detections := make(map[string]bool, len(sample.Analysis.Detections))

		for index := range sample.Analysis.Detections {

			detection := sample.Analysis.Detections[index]

			if seen_detections[detection.ID] == true {
				return false
			} else {
				seen_detections[detection.ID] = true
			}

		}

		seen_limitations := make(map[string]bool, len(sample.Analysis.Limitations))

		for index := range sample.Analysis.Limitations {

			limitation := sample.Analysis.Limitations[index]

			if seen_limitations[limitation.ID] == true {
				return false
			} else {
				seen_limitations[limitation.ID] = true
			}

		}

		for index := range sample.Analysis.Behaviors {

			behavior := sample.Analysis.Behaviors[index]

			for _, artifact_id := range behavior.ArtifactIDs {

				if artifact_ids[artifact_id] == false {
					return false
				}

			}

			for _, ttp_id := range behavior.TTPIDs {

				if ttp_ids[ttp_id] == false {
					return false
				}

			}

		}

		for index := range sample.Analysis.IOCs {

			for _, artifact_id := range sample.Analysis.IOCs[index].ArtifactIDs {

				if artifact_ids[artifact_id] == false {
					return false
				}

			}

		}

		for index := range sample.Analysis.TTPs {

			ttp := sample.Analysis.TTPs[index]

			for _, artifact_id := range ttp.ArtifactIDs {

				if artifact_ids[artifact_id] == false {
					return false
				}

			}

			for _, behavior_id := range ttp.BehaviorIDs {

				if behavior_ids[behavior_id] == false {
					return false
				}

			}

		}

		for index := range sample.Analysis.Configurations {

			for _, artifact_id := range sample.Analysis.Configurations[index].ArtifactIDs {

				if artifact_ids[artifact_id] == false {
					return false
				}

			}

		}

		for index := range sample.Analysis.Exploits {

			exploit := sample.Analysis.Exploits[index]

			for _, artifact_id := range exploit.ArtifactIDs {

				if artifact_ids[artifact_id] == false {
					return false
				}

			}

			for _, behavior_id := range exploit.BehaviorIDs {

				if behavior_ids[behavior_id] == false {
					return false
				}

			}

		}

		for index := range sample.Analysis.Detections {

			if artifact_ids[sample.Analysis.Detections[index].ArtifactID] == false {
				return false
			}

		}

		for index := range sample.Analysis.Limitations {

			for _, artifact_id := range sample.Analysis.Limitations[index].ArtifactIDs {

				if artifact_ids[artifact_id] == false {
					return false
				}

			}

		}

		return true

	} else {
		return false
	}

}
