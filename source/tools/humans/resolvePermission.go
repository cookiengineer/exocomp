package humans

import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import "fmt"

func resolvePermission(tool *Humans, question *types.Question, missing []types.Capability) (string, error) {

	tool.mutex.RLock()
	answer_text := question.Answer
	tool.mutex.RUnlock()

	answer, err0 := utils_capabilities.ParseAnswer(answer_text)

	if err0 == nil {

		requested := make(map[string]types.Capability, len(missing))

		for _, capability := range missing {
			requested[capability.Key()] = capability
		}

		granted := make([]types.Capability, 0)
		denied := make([]types.Capability, 0)
		granted_keys := make(map[string]bool, len(answer))

		for _, capability := range answer {

			normalized, err1 := utils_capabilities.Normalize(capability)

			if err1 == nil {

				if requested_capability, ok := requested[normalized.Key()]; ok == true && granted_keys[normalized.Key()] == false {

					granted = append(granted, requested_capability)
					granted_keys[normalized.Key()] = true

				}

			}

		}

		for _, capability := range missing {

			if granted_keys[capability.Key()] == false {
				denied = append(denied, capability)
			}

		}

		if len(granted) > 0 {

			err2 := tool.Capabilities.Grant(granted)

			if err2 == nil {
				return permissionSummary(granted, denied), nil
			} else {
				return "", fmt.Errorf("humans.AskPermission: %s", err2.Error())
			}

		} else {
			return permissionSummary(granted, denied), nil
		}

	} else {
		return "", fmt.Errorf("humans.AskPermission: Invalid permission answer.")
	}

}
