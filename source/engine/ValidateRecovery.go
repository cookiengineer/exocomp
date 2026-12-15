package engine

import "exocomp/types"
import "encoding/json"
import "os"
import "path/filepath"

// ValidateRecovery rejects a saved session whose coordinator identity differs
// from the current startup identity. Runtime settings such as model, URL and
// prompt may change when resuming; role and an explicit name may not.
func ValidateRecovery(playground string, role string, name string, is_name_explicit bool) error {

	path := filepath.Join(playground, ".exocomp", "session.json")
	data, err := os.ReadFile(path)

	if err == nil {

		var backup struct {
			Agent *types.Agent `json:"agent"`
		}

		if json.Unmarshal(data, &backup) == nil && backup.Agent != nil {

			if backup.Agent.Role != role {
				return &SessionConflictError{
					Playground: playground,
					Field:      "role",
					Saved:      backup.Agent.Role,
					Requested:  role,
				}
			} else if is_name_explicit == true && backup.Agent.Name != name {
				return &SessionConflictError{
					Playground: playground,
					Field:      "name",
					Saved:      backup.Agent.Name,
					Requested:  name,
				}
			}

		}

	}

	return nil

}
