package agents

import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"

func missingHarnessCapabilities(harness *types.Harness, set *utils_capabilities.Set) ([]types.Capability, error) {

	missing := make([]types.Capability, 0)

	if harness != nil {

		for _, capability := range harness.RequiredCapabilities {

			normalized, err := utils_capabilities.Normalize(capability)

			if err == nil {

				if set == nil || set.Covers(normalized) == false {
					missing = append(missing, normalized)
				}

			} else {
				return nil, err
			}

		}

	}

	return missing, nil

}
