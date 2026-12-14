package blueprints

import agents_roles "exocomp/agents"
import "exocomp/harnesses"
import "exocomp/parsers/yaml"
import "exocomp/types"
import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "os"
import "path/filepath"
import "slices"
import "sort"
import "strings"
import "sync"

// Store owns the built-in, project and runtime blueprint catalogs for one
// playground. All reads and writes are serialized through one mutex.
type Store struct {
	mutex      sync.RWMutex
	playground string
	agents     map[string]AgentEntry
	harnesses  map[string]HarnessEntry
}

// NewStore loads the embedded catalogs and the playground definitions.
func NewStore(playground string) (*Store, error) {

	store := &Store{
		playground: playground,
		agents:     make(map[string]AgentEntry),
		harnesses:  make(map[string]HarnessEntry),
	}

	err := store.Reload(playground)

	return store, err

}

// Reload rebuilds the store from the embedded catalogs and the playground.
func (store *Store) Reload(playground string) error {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.playground = playground
	store.agents = make(map[string]AgentEntry)
	store.harnesses = make(map[string]HarnessEntry)

	for role, agent := range agents_roles.GetBuiltins() {
		store.agents[role] = AgentEntry{Agent: agent, Source: SourceBuiltin, Builtin: true}
	}

	for name, harness := range harnesses.GetBuiltins() {
		store.harnesses[name] = HarnessEntry{Harness: harness, Source: SourceBuiltin, Builtin: true}
	}

	if playground == "" {
		return nil
	} else {

		errors := make([]string, 0)
		errors = append(errors, store.loadHarnessFolderLocked("harnesses", SourceProject)...)
		errors = append(errors, store.loadHarnessFolderLocked(".exocomp/harnesses", SourceRuntime)...)
		errors = append(errors, store.loadAgentFolderLocked("agents", SourceProject)...)
		errors = append(errors, store.loadAgentFolderLocked(".exocomp/agents", SourceRuntime)...)

		if len(errors) > 0 {
			return fmt.Errorf("blueprints.Reload: %s", strings.Join(errors, " | "))
		} else {
			return nil
		}

	}

}

func (store *Store) loadHarnessFolderLocked(relative string, source Source) []string {

	errors := make([]string, 0)
	resolved, err0 := utils_sandbox.ResolveFolder(store.playground, relative)

	if err0 == nil {

		entries, err1 := os.ReadDir(resolved)

		if err1 == nil {

			for _, entry := range entries {

				filename := entry.Name()

				if filepath.Ext(filename) == ".yaml" && entry.IsDir() == false {

					path := filepath.Join(resolved, filename)
					data, err2 := os.ReadFile(path)

					if err2 == nil {

						harness, err3 := types.ParseHarness(data)

						if err3 == nil {

							if err4 := store.setHarnessLocked(harness, source, false); err4 == nil {
								// Registered by setHarnessLocked.
							} else {
								errors = append(errors, fmt.Sprintf("Cannot register harness \"%s\" from \"%s\": %s", harness.Name, filename, err4.Error()))
							}

						} else {
							errors = append(errors, fmt.Sprintf("Cannot parse harness \"%s\".", filename))
						}

					} else {
						errors = append(errors, fmt.Sprintf("Cannot read harness \"%s\".", filename))
					}

				}

			}

		} else if os.IsNotExist(err1) == false {
			errors = append(errors, fmt.Sprintf("Cannot list harness folder \"%s\".", strings.TrimSpace(relative)))
		}

	} else {
		errors = append(errors, err0.Error())
	}

	return errors

}

func (store *Store) loadAgentFolderLocked(relative string, source Source) []string {

	errors := make([]string, 0)
	resolved, err0 := utils_sandbox.ResolveFolder(store.playground, relative)

	if err0 == nil {

		entries, err1 := os.ReadDir(resolved)

		if err1 == nil {

			for _, entry := range entries {

				filename := entry.Name()

				if filepath.Ext(filename) == ".yaml" && entry.IsDir() == false {

					path := filepath.Join(resolved, filename)
					data, err2 := os.ReadFile(path)

					if err2 == nil {

						profile, err3 := types.ParseAgentProfile(data)

						if err3 == nil {

							if err4 := store.setAgentFromProfileLocked(profile, source); err4 == nil {
								// Registered by setAgentFromProfileLocked.
							} else {
								errors = append(errors, fmt.Sprintf("Cannot register agent \"%s\" from \"%s\": %s", profile.Role, filename, err4.Error()))
							}

						} else {
							errors = append(errors, fmt.Sprintf("Cannot parse agent \"%s\".", filename))
						}

					} else {
						errors = append(errors, fmt.Sprintf("Cannot read agent \"%s\".", filename))
					}

				}

			}

		} else if os.IsNotExist(err1) == false {
			errors = append(errors, fmt.Sprintf("Cannot list agents folder \"%s\".", relative))
		}

	} else {
		errors = append(errors, err0.Error())
	}

	return errors

}

func (store *Store) setHarnessLocked(harness *types.Harness, source Source, is_overwrite bool) error {

	if harness == nil {
		return fmt.Errorf("blueprints.SetHarness: Harness is nil.")
	} else if err := harness.Validate(); err != nil {
		return fmt.Errorf("blueprints.SetHarness: %s", err.Error())
	} else if err := store.validateWorkerToolsLocked(harness); err != nil {
		return fmt.Errorf("blueprints.SetHarness: %s", err.Error())
	} else if slices.Contains(harness.AllowedTools, "agents.Quit") == false {
		return fmt.Errorf("blueprints.SetHarness: Worker harnesses must allow \"agents.Quit\".")
	} else {

		existing, exists := store.harnesses[harness.Name]

		if exists == true && existing.Builtin == true {
			return fmt.Errorf("blueprints.SetHarness: Built-in harness \"%s\" cannot be overridden.", harness.Name)
		} else if exists == true && existing.Source == SourceProject && source != SourceRuntime {
			return fmt.Errorf("blueprints.SetHarness: Project harness \"%s\" cannot be overridden.", harness.Name)
		} else if exists == true && existing.Source == SourceRuntime && is_overwrite == false {
			return fmt.Errorf("blueprints.SetHarness: Harness \"%s\" already exists.", harness.Name)
		} else {

			store.harnesses[harness.Name] = HarnessEntry{
				Harness: harness.Clone(),
				Source:  source,
				Builtin: false,
			}

			return nil

		}

	}

}

func (store *Store) setAgentFromProfileLocked(profile *types.AgentProfile, source Source) error {

	if profile == nil {
		return fmt.Errorf("blueprints.SetAgent: Profile is nil.")
	} else if agents_roles.IsCoordinatorRole(profile.Role) == true {
		return fmt.Errorf("blueprints.SetAgent: Role \"%s\" is reserved for the main session.", profile.Role)
	} else {

		agent, err := store.resolveProfileLocked(profile)

		if err == nil && agents_roles.IsCoordinatorAgent(agent) == true {
			return fmt.Errorf("blueprints.SetAgent: Role \"%s\" contains coordinator tools.", profile.Role)
		} else if err == nil {

			existing, exists := store.agents[profile.Role]
			builtin := false

			if exists == true {
				builtin = existing.Builtin
			}

			store.agents[profile.Role] = AgentEntry{
				Agent:   agent,
				Source:  source,
				Builtin: builtin,
			}

			return nil

		} else {
			return err
		}

	}

}

func (store *Store) resolveProfileLocked(profile *types.AgentProfile) (*types.Agent, error) {

	if profile == nil {
		return nil, fmt.Errorf("blueprints.ResolveProfile: Profile is nil.")
	} else {

		var harness *types.Harness = nil

		if profile.Harness != "" {

			entry, ok := store.harnesses[profile.Harness]

			if ok == true {
				harness = entry.Harness.Clone()
			}

		} else {
			harness = types.NewHarnessFromProfile(profile)
		}

		if harness == nil {
			return nil, fmt.Errorf("blueprints.ResolveProfile: Unknown harness \"%s\".", profile.Harness)
		} else {

			agent := types.NewAgentFromProfile(profile, harness)
			err := agent.Validate()

			if err == nil {
				return agent, nil
			} else {
				return nil, fmt.Errorf("blueprints.ResolveProfile: %s", err.Error())
			}

		}

	}

}

// Agent returns a copy of one agent definition.
func (store *Store) Agent(role string) *types.Agent {

	store.mutex.RLock()
	entry, ok := store.agents[role]
	store.mutex.RUnlock()

	if ok == true {
		return entry.Agent.Clone()
	} else {
		return nil
	}

}

// AgentSource returns the source of one agent definition.
func (store *Store) AgentSource(role string) Source {

	store.mutex.RLock()
	entry, ok := store.agents[role]
	store.mutex.RUnlock()

	if ok == true {
		return entry.Source
	} else {
		return ""
	}

}

// IsBuiltinAgent reports whether the role name belongs to the embedded catalog.
func (store *Store) IsBuiltinAgent(role string) bool {

	store.mutex.RLock()
	entry, ok := store.agents[role]
	store.mutex.RUnlock()

	if ok == true {
		return entry.Builtin
	} else {
		return false
	}

}

// AgentNames returns all agent roles sorted by name.
func (store *Store) AgentNames() []string {

	store.mutex.RLock()
	result := make([]string, 0, len(store.agents))

	for role := range store.agents {
		result = append(result, role)
	}

	store.mutex.RUnlock()
	sort.Strings(result)

	return result

}

// Harness returns a copy of one harness definition.
func (store *Store) Harness(name string) *types.Harness {

	store.mutex.RLock()
	entry, ok := store.harnesses[name]
	store.mutex.RUnlock()

	if ok == true {
		return entry.Harness.Clone()
	} else {
		return nil
	}

}

// HarnessSource returns the source of one harness definition.
func (store *Store) HarnessSource(name string) Source {

	store.mutex.RLock()
	entry, ok := store.harnesses[name]
	store.mutex.RUnlock()

	if ok == true {
		return entry.Source
	} else {
		return ""
	}

}

// IsBuiltinHarness reports whether the harness name belongs to the embedded catalog.
func (store *Store) IsBuiltinHarness(name string) bool {

	store.mutex.RLock()
	entry, ok := store.harnesses[name]
	store.mutex.RUnlock()

	if ok == true {
		return entry.Builtin
	} else {
		return false
	}

}

// HarnessNames returns all harness names sorted by name.
func (store *Store) HarnessNames() []string {

	store.mutex.RLock()
	result := make([]string, 0, len(store.harnesses))

	for name := range store.harnesses {
		result = append(result, name)
	}

	store.mutex.RUnlock()
	sort.Strings(result)

	return result

}

// DefineHarness validates, stores and persists a runtime harness.
func (store *Store) DefineHarness(harness *types.Harness, is_overwrite bool) error {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	if harness == nil {
		return fmt.Errorf("blueprints.DefineHarness: Harness is nil.")
	} else if err := harness.Validate(); err != nil {
		return fmt.Errorf("blueprints.DefineHarness: %s", err.Error())
	} else if slices.Contains(harness.AllowedTools, "agents.Quit") == false {
		return fmt.Errorf("blueprints.DefineHarness: Worker harnesses must allow \"agents.Quit\".")
	} else if err := store.validateWorkerToolsLocked(harness); err != nil {
		return err
	} else if err := store.validateHarnessSlotLocked(harness, is_overwrite); err != nil {
		return err
	} else if err := store.validateDelegationLocked(harness); err != nil {
		return err
	} else {

		data, err0 := yaml.Marshal(*harness)

		if err0 == nil {

			path, err1 := utils_sandbox.ResolvePath(store.playground, filepath.Join(".exocomp", "harnesses", harness.Name+".yaml"))

			if err1 == nil {

				err2 := utils_fs.WriteFileAtomic(path, data, 0600)

				if err2 == nil {

					store.harnesses[harness.Name] = HarnessEntry{
						Harness: harness.Clone(),
						Source:  SourceRuntime,
						Builtin: false,
					}

					return nil

				} else {
					return fmt.Errorf("blueprints.DefineHarness: Cannot write harness definition.")
				}

			} else {
				return fmt.Errorf("blueprints.DefineHarness: %s", err1.Error())
			}

		} else {
			return fmt.Errorf("blueprints.DefineHarness: Cannot encode harness definition.")
		}

	}

}

func (store *Store) validateHarnessSlotLocked(harness *types.Harness, is_overwrite bool) error {

	existing, exists := store.harnesses[harness.Name]

	if exists == true && existing.Builtin == true {
		return fmt.Errorf("blueprints.DefineHarness: Built-in harness \"%s\" cannot be redefined.", harness.Name)
	} else if exists == true && existing.Source == SourceProject {
		return fmt.Errorf("blueprints.DefineHarness: Harness \"%s\" is defined by the project and cannot be redefined.", harness.Name)
	} else if exists == true && existing.Source == SourceRuntime && is_overwrite == false {
		return fmt.Errorf("blueprints.DefineHarness: Harness \"%s\" already exists.", harness.Name)
	} else {
		return nil
	}

}

func (store *Store) validateWorkerToolsLocked(harness *types.Harness) error {

	for _, tool_name := range harness.AllowedTools {

		if agents_roles.IsCoordinatorTool(tool_name) == true {
			return fmt.Errorf("blueprints.DefineHarness: Tool \"%s\" is only allowed for the main session.", tool_name)
		}

	}

	for _, capability := range harness.RequiredCapabilities {

		if capability.Type == types.CapabilityHarnessesDefine {
			return fmt.Errorf("blueprints.DefineHarness: Required capability \"%s\" is not allowed in a worker harness.", capability.Type)
		}

	}

	return nil

}

func (store *Store) validateDelegationLocked(harness *types.Harness) error {

	for _, entry := range store.harnesses {

		if entry.Builtin == true || entry.Source == SourceProject {

			if store.harnessWithinLocked(harness, entry.Harness) == true {
				return nil
			}

		}

	}

	return fmt.Errorf("blueprints.DefineHarness: Harness \"%s\" is not a restriction of any built-in or project harness.", harness.Name)

}

func (store *Store) harnessWithinLocked(harness *types.Harness, base *types.Harness) bool {

	if harness == nil || base == nil {
		return false
	} else if harness.Name == base.Name {
		return false
	} else {

		for _, tool_name := range harness.AllowedTools {

			if tool_name == "agents.Quit" {
				continue
			} else if slices.Contains(base.AllowedTools, tool_name) == false {
				return false
			}

		}

		for _, program := range harness.AllowedPrograms {

			if slices.Contains(base.AllowedPrograms, program) == false {
				return false
			}

		}

		for _, image := range harness.AllowedImages {

			if slices.Contains(base.AllowedImages, image) == false {
				return false
			}

		}

		return true

	}

}

// DefineAgent validates, stores and persists a runtime agent profile.
func (store *Store) DefineAgent(profile *types.AgentProfile, is_overwrite bool) error {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	if profile == nil {
		return fmt.Errorf("blueprints.DefineAgent: Profile is nil.")
	} else if agents_roles.IsCoordinatorRole(profile.Role) == true {
		return fmt.Errorf("blueprints.DefineAgent: Role \"%s\" is reserved for the main session.", profile.Role)
	} else {

		existing, exists := store.agents[profile.Role]

		if exists == true && existing.Builtin == true {
			return fmt.Errorf("blueprints.DefineAgent: Built-in role \"%s\" cannot be redefined.", profile.Role)
		} else if exists == true && existing.Source == SourceProject {
			return fmt.Errorf("blueprints.DefineAgent: Role \"%s\" is defined by the project and cannot be redefined.", profile.Role)
		} else if exists == true && existing.Source == SourceRuntime && is_overwrite == false {
			return fmt.Errorf("blueprints.DefineAgent: Role \"%s\" already exists.", profile.Role)
		} else {

			agent, err0 := store.resolveProfileLocked(profile)

			if err0 == nil && agents_roles.IsCoordinatorAgent(agent) == true {
				return fmt.Errorf("blueprints.DefineAgent: Role \"%s\" contains coordinator tools.", profile.Role)
			} else if err0 == nil {

				data, err1 := yaml.Marshal(*profile)

				if err1 == nil {

					path, err2 := utils_sandbox.ResolvePath(store.playground, filepath.Join(".exocomp", "agents", profile.Role+".yaml"))

					if err2 == nil {

						err3 := utils_fs.WriteFileAtomic(path, data, 0600)

						if err3 == nil {

							store.agents[profile.Role] = AgentEntry{
								Agent:   agent,
								Source:  SourceRuntime,
								Builtin: false,
							}

							return nil

						} else {
							return fmt.Errorf("blueprints.DefineAgent: Cannot write agent definition.")
						}

					} else {
						return fmt.Errorf("blueprints.DefineAgent: %s", err2.Error())
					}

				} else {
					return fmt.Errorf("blueprints.DefineAgent: Cannot encode agent definition.")
				}

			} else {
				return err0
			}

		}

	}

}

// RemoveAgent removes one runtime agent definition.
func (store *Store) RemoveAgent(role string) error {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	entry, exists := store.agents[role]

	if exists == false {
		return fmt.Errorf("blueprints.RemoveAgent: Role \"%s\" does not exist.", role)
	} else if entry.Builtin == true {
		return fmt.Errorf("blueprints.RemoveAgent: Built-in role \"%s\" cannot be removed.", role)
	} else if entry.Source != SourceRuntime {
		return fmt.Errorf("blueprints.RemoveAgent: Role \"%s\" is not a runtime-defined role.", role)
	} else {

		path, err0 := utils_sandbox.ResolvePath(store.playground, filepath.Join(".exocomp", "agents", role+".yaml"))

		if err0 == nil {

			err1 := os.Remove(path)

			if err1 == nil || os.IsNotExist(err1) == true {

				delete(store.agents, role)
				return nil

			} else {
				return fmt.Errorf("blueprints.RemoveAgent: Cannot remove role \"%s\".", role)
			}

		} else {
			return fmt.Errorf("blueprints.RemoveAgent: %s", err0.Error())
		}

	}

}

// RemoveHarness removes one runtime harness definition.
func (store *Store) RemoveHarness(name string) error {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	entry, exists := store.harnesses[name]

	if exists == false {
		return fmt.Errorf("blueprints.RemoveHarness: Harness \"%s\" does not exist.", name)
	} else if entry.Builtin == true {
		return fmt.Errorf("blueprints.RemoveHarness: Built-in harness \"%s\" cannot be removed.", name)
	} else if entry.Source != SourceRuntime {
		return fmt.Errorf("blueprints.RemoveHarness: Harness \"%s\" is not a runtime-defined harness.", name)
	} else if store.harnessInUseLocked(name) == true {
		return fmt.Errorf("blueprints.RemoveHarness: Harness \"%s\" is still used by an agent role.", name)
	} else {

		path, err0 := utils_sandbox.ResolvePath(store.playground, filepath.Join(".exocomp", "harnesses", name+".yaml"))

		if err0 == nil {

			err1 := os.Remove(path)

			if err1 == nil || os.IsNotExist(err1) == true {

				delete(store.harnesses, name)
				return nil

			} else {
				return fmt.Errorf("blueprints.RemoveHarness: Cannot remove harness \"%s\".", name)
			}

		} else {
			return fmt.Errorf("blueprints.RemoveHarness: %s", err0.Error())
		}

	}

}

// HarnessInUse reports whether any agent definition references the harness.
func (store *Store) HarnessInUse(name string) bool {

	store.mutex.RLock()
	result := store.harnessInUseLocked(name)
	store.mutex.RUnlock()

	return result

}

func (store *Store) harnessInUseLocked(name string) bool {

	for _, entry := range store.agents {

		if entry.Agent != nil && entry.Agent.Harness != nil && entry.Agent.Harness.Name == name {
			return true
		}

	}

	return false

}

// ReservedProgramNames returns every program name referenced by a harness.
func (store *Store) ReservedProgramNames() []string {

	store.mutex.RLock()
	defer store.mutex.RUnlock()

	seen := make(map[string]bool)
	result := make([]string, 0)

	for _, entry := range store.harnesses {

		for _, program := range entry.Harness.AllowedPrograms {

			if seen[program] == false {

				seen[program] = true
				result = append(result, program)

			}

		}

	}

	sort.Strings(result)

	return result

}

// ValidateDelegation checks that a runtime harness is a restriction of an
// existing built-in or project harness.
func (store *Store) ValidateDelegation(harness *types.Harness) error {

	store.mutex.RLock()
	defer store.mutex.RUnlock()

	if harness == nil {
		return fmt.Errorf("blueprints.ValidateDelegation: Harness is nil.")
	} else {
		return store.validateDelegationLocked(harness)
	}

}

// ResolveProfile resolves an agent profile against the stored harnesses.
func (store *Store) ResolveProfile(profile *types.AgentProfile) (*types.Agent, error) {

	store.mutex.RLock()
	defer store.mutex.RUnlock()

	return store.resolveProfileLocked(profile)

}

// NewAgent resolves the configured role and builds a fresh runtime agent.
func (store *Store) NewAgent(config *types.Config) *types.Agent {

	if config == nil {
		return nil
	} else {

		role := config.Role

		if role == "" {
			role = "software-lead"
		}

		template := store.Agent(role)

		if template == nil {
			return nil
		} else {
			return agents_roles.NewAgent(config, template)
		}

	}

}
