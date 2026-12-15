package engine

import "exocomp/types"
import utils_fmt "exocomp/utils/fmt"
import utils_fs "exocomp/utils/fs"
import "encoding/json"
import "fmt"
import "os"
import "path/filepath"
import "strings"

type Recovery struct {
	Playground string `json:"playground"`
}

func NewRecovery(playground string) *Recovery {

	return &Recovery{
		Playground: playground,
	}

}

func (recovery *Recovery) BackupAgent(agent *types.Agent) error {

	sanitized_name := utils_fmt.FormatAgentName(agent.Name)

	if sanitized_name == agent.Name {

		bytes, err1 := json.MarshalIndent(agent, "", "\t")

		if err1 == nil {

			path := filepath.Join(recovery.Playground, ".exocomp", "agents", fmt.Sprintf("%s.json", agent.Name))
			err2 := os.MkdirAll(filepath.Dir(path), 0755)

			if err2 == nil {

				err3 := utils_fs.WriteFileAtomic(path, bytes, 0600)

				if err3 == nil {
					return nil
				} else {
					return err3
				}

			} else {
				return err2
			}

		} else {
			return err1
		}

	} else {
		return fmt.Errorf("Recovery.BackupAgent: Invalid agent name \"%s\".", agent.Name)
	}

}

func (recovery *Recovery) BackupSession(session *Session) error {

	// NOTE: Strip provider tokens before persisting the session, otherwise
	// stale credentials would be restored from the playground on restart.
	backup := *session

	if backup.Config != nil {
		backup.Config = backup.Config.ForBackup()
	}

	bytes, err1 := json.MarshalIndent(&backup, "", "\t")

	if err1 == nil {

		path := filepath.Join(recovery.Playground, ".exocomp", "session.json")
		err2 := os.MkdirAll(filepath.Dir(path), 0755)

		if err2 == nil {

			err3 := utils_fs.WriteFileAtomic(path, bytes, 0600)

			if err3 == nil {

				// The coordinator is already stored in session.json. Remove
				// legacy coordinator copies from the hired-agent directory so
				// restoring a session cannot expose the same agent twice.
				if session.Agent != nil {

					sanitized_name := utils_fmt.FormatAgentName(session.Agent.Name)
					_ = os.Remove(filepath.Join(recovery.Playground, ".exocomp", "agents", fmt.Sprintf("%s.json", sanitized_name)))

				}

				tool := session.GetTool("agents.List")

				if tool != nil {

					identifiers := tool.GetContentIdentifiers()

					if len(identifiers) > 0 {

						for _, id := range identifiers {

							wrapped, err := tool.GetContent(id)

							if wrapped != nil && err == nil {

								agent, ok := wrapped.(*types.Agent)

								if ok == true {

									if session.Agent != nil && agent.Name == session.Agent.Name {
										continue
									}

									err4 := recovery.BackupAgent(agent)

									if err4 != nil {
										return err4
									}

								}

							}

						}

					}

				}

				return nil

			} else {
				return err3
			}

		} else {
			return err2
		}

	} else {
		return err1
	}

}

func (recovery *Recovery) HasBackup() bool {

	path := filepath.Join(recovery.Playground, ".exocomp", "session.json")
	stat, err1 := os.Stat(path)

	if err1 == nil && stat.IsDir() == false {
		return true
	} else {
		return false
	}

}

func (recovery *Recovery) RestoreAgents() []*types.Agent {

	result := make([]*types.Agent, 0)

	path := filepath.Join(recovery.Playground, ".exocomp", "agents")
	entries, err1 := os.ReadDir(path)

	if err1 == nil {

		for _, entry := range entries {

			filename := entry.Name()
			ext := filepath.Ext(filename)

			if ext == ".json" {

				basename := strings.TrimSpace(strings.TrimSuffix(filename, ext))

				if basename != "" {

					agent := recovery.RestoreAgent(basename)

					if agent != nil {
						result = append(result, agent)
					}

				}

			}

		}

	}

	return result

}

func (recovery *Recovery) RestoreAgent(name string) *types.Agent {

	sanitized_name := utils_fmt.FormatAgentName(name)

	if sanitized_name != "" {

		path := filepath.Join(recovery.Playground, ".exocomp", "agents", fmt.Sprintf("%s.json", sanitized_name))
		bytes, err1 := os.ReadFile(path)

		if err1 == nil {

			agent := types.Agent{}
			err2 := json.Unmarshal(bytes, &agent)

			if err2 == nil {
				return &agent
			} else {
				return nil
			}

		} else {
			return nil
		}

	} else {
		return nil
	}

}

func (recovery *Recovery) RestoreSession(config *types.Config) *Session {

	path := filepath.Join(recovery.Playground, ".exocomp", "session.json")
	bytes, err1 := os.ReadFile(path)

	if err1 == nil {

		tmp := Session{}
		err2 := json.Unmarshal(bytes, &tmp)

		if err2 == nil {
			return RestoreSession(recovery.Playground, tmp, config)
		} else {
			return nil
		}

	}

	return nil

}

func (recovery *Recovery) Snapshot(name string, raw any) error {

	if strings.Contains(name, ".") == false {

		bytes, err1 := json.MarshalIndent(raw, "", "\t")

		if err1 == nil {

			path := filepath.Join(recovery.Playground, ".exocomp", "debug", fmt.Sprintf("%s.json", name))
			err2 := os.MkdirAll(filepath.Dir(path), 0755)

			if err2 == nil {

				err3 := utils_fs.WriteFileAtomic(path, bytes, 0600)

				if err3 == nil {
					return nil
				} else {
					return err3
				}

			} else {
				return err2
			}

		} else {
			return err1
		}

	} else {
		return fmt.Errorf("Recovery.Snapshot: Invalid name \"%s\".", name)
	}

}

func (recovery *Recovery) SnapshotBytes(name string, raw []byte) error {

	if strings.Contains(name, ".") == false {

		var tmp any

		err0 := json.Unmarshal(raw, &tmp)

		if err0 == nil {

			bytes, err1 := json.MarshalIndent(tmp, "", "\t")

			if err1 == nil {

				path := filepath.Join(recovery.Playground, ".exocomp", "debug", fmt.Sprintf("%s.json", name))
				err2 := os.MkdirAll(filepath.Dir(path), 0755)

				if err2 == nil {

					err3 := utils_fs.WriteFileAtomic(path, bytes, 0600)

					if err3 == nil {
						return nil
					} else {
						return err3
					}

				} else {
					return err2
				}

			} else {
				return err1
			}

		} else {
			return err0
		}

	} else {
		return fmt.Errorf("Recovery.SnapshotBytes: Invalid name \"%s\".", name)
	}

}
