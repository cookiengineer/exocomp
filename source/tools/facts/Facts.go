package facts

import "exocomp/schemas"
import "exocomp/types"
import utils_chat "exocomp/utils/chat"
import utils_findings "exocomp/utils/findings"
import "encoding/json"
import "fmt"
import "slices"
import "sort"
import "strings"
import "sync"

const (
	factsDefaultLimit = 50
	factsMaxLimit     = 200
	factsMaxSummary   = 240
	factsMaxDetail    = 16 * 1024
	factsMaxEvidence  = 16 * 1024
	factsMaxText      = 1024
	factsMaxTags      = 20
	factsMaxCount     = 2000
)

type Facts struct {
	Methods    []string
	Playground string
	Sandbox    string
	AgentName  string
	mutex      *sync.RWMutex
	contents   map[string]types.Fact
}

func NewFacts(methods []string, playground string, sandbox string, agent_name string) *Facts {

	tool := &Facts{
		Methods:    methods,
		Playground: playground,
		Sandbox:    sandbox,
		AgentName:  agent_name,
		mutex:      &sync.RWMutex{},
		contents:   make(map[string]types.Fact),
	}

	readFactsIndex(tool)

	return tool

}

func (tool *Facts) Name() string {
	return "facts"
}

func (tool *Facts) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == true {

		parsed := utils_chat.Arguments(arguments)

		if method == "Add" {

			return tool.Add(parsed)

		} else if method == "List" {

			return tool.List(parsed)

		} else if method == "Get" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Get(id)
			} else {
				return "", fmt.Errorf("facts.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "Confirm" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Confirm(id, parsed)
			} else {
				return "", fmt.Errorf("facts.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else {
			return "", fmt.Errorf("facts.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("facts.%s: Method not allowed.", method)
	}

}

func (tool *Facts) GetContent(id string) (any, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	if err := readFactsIndex(tool); err == nil {

		fact, ok := tool.contents[id]

		if ok == true {
			return fact, nil
		} else {
			return nil, fmt.Errorf("facts.Get: No fact found with the ID \"%s\".", id)
		}

	} else {
		return nil, fmt.Errorf("facts.Get: Cannot read facts index.")
	}

}

func (tool *Facts) GetContentIdentifiers() []string {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	readFactsIndex(tool)

	result := make([]string, 0, len(tool.contents))

	for id := range tool.contents {
		result = append(result, id)
	}

	sort.Strings(result)

	return result

}

func (tool *Facts) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Facts) MarshalJSON() ([]byte, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	err0 := readFactsIndex(tool)

	if err0 == nil {

		entries := make([]types.Fact, 0, len(tool.contents))

		for _, fact := range tool.contents {
			entries = append(entries, fact)
		}

		sort.Slice(entries, func(a int, b int) bool {

			if entries[a].CreatedAt.Equal(entries[b].CreatedAt.Time) == false {
				return entries[a].CreatedAt.After(entries[b].CreatedAt.Time)
			} else {
				return entries[a].ID < entries[b].ID
			}

		})

		return json.MarshalIndent(entries, "", "\t")

	} else {
		return nil, fmt.Errorf("facts.MarshalJSON: %s", err0.Error())
	}

}

func (tool *Facts) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range FactsSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Facts) Add(arguments utils_chat.Arguments) (string, error) {

	summary_value, ok := arguments.String("summary")

	if ok == true && strings.TrimSpace(summary_value) != "" {

		kind := types.FactKindObservation

		if value, ok := arguments.String("kind"); ok == true {
			kind = types.FactKind(strings.ToLower(strings.TrimSpace(value)))
		}

		confidence := types.ConfidenceInferred

		if value, ok := arguments.String("confidence"); ok == true {
			confidence = types.Confidence(strings.ToLower(strings.TrimSpace(value)))
		}

		evidence := ""

		if value, ok := arguments.String("evidence"); ok == true {
			evidence = utils_findings.LimitText(utils_findings.RedactSecrets(value), factsMaxEvidence)
		}

		if confidence.IsValid() == false {
			return "", fmt.Errorf("facts.Add: Invalid parameter \"confidence\".")
		} else if confidence == types.ConfidenceObserved && evidence == "" {
			return "", fmt.Errorf("facts.Add: Observed facts require evidence.")
		}

		detail := ""

		if value, ok := arguments.String("detail"); ok == true {
			detail = utils_findings.LimitText(utils_findings.RedactSecrets(value), factsMaxDetail)
		}

		asset_ids := make([]string, 0)

		if values, ok := arguments.Strings("asset_ids"); ok == true {
			asset_ids = utils_findings.LimitIdentifiers(values, factsMaxText)
		}

		finding_ids := make([]string, 0)

		if values, ok := arguments.Strings("finding_ids"); ok == true {
			finding_ids = utils_findings.LimitIdentifiers(values, factsMaxText)
		}

		tags := make([]string, 0)

		if values, ok := arguments.Strings("tags"); ok == true {

			for _, value := range values {

				tag := utils_findings.LimitText(utils_findings.RedactSecrets(value), factsMaxText)

				if tag != "" && slices.Contains(tags, tag) == false {
					tags = append(tags, tag)
				}

			}

			if len(tags) > factsMaxTags {
				tags = tags[0:factsMaxTags]
			}

		}

		now := schemas.NewDatetime()

		fact := types.Fact{
			ID:         utils_findings.NewFactID(),
			Summary:    utils_findings.LimitText(utils_findings.RedactSecrets(summary_value), factsMaxSummary),
			Detail:     detail,
			Kind:       kind,
			Confidence: confidence,
			Evidence:   evidence,
			AssetIDs:   asset_ids,
			FindingIDs: finding_ids,
			Tags:       tags,
			Source:     utils_findings.LimitText(tool.AgentName, factsMaxText),
			CreatedAt:  now,
			UpdatedAt:  now,
		}

		if fact.Validate() == true {

			tool.mutex.Lock()

			err0 := utils_findings.WithStateLock(tool.Playground, "facts", func() error {

				if err := readFactsIndex(tool); err == nil {

					if len(tool.contents) < factsMaxCount {

						tool.contents[fact.ID] = fact

						return writeFactsIndex(tool)

					} else {
						return fmt.Errorf("facts.Add: Fact store is full.")
					}

				} else {
					return err
				}

			})

			tool.mutex.Unlock()

			if err0 == nil {
				return fmt.Sprintf("facts.Add: Fact \"%s\" created.", fact.ID), nil
			} else {
				return "", err0
			}

		} else {
			return "", fmt.Errorf("facts.Add: Invalid fact.")
		}

	} else {
		return "", fmt.Errorf("facts.Add: Invalid parameter \"summary\" is not a non-empty string.")
	}

}

func (tool *Facts) List(arguments utils_chat.Arguments) (string, error) {

	query, _ := arguments.String("query")
	kind_filter, has_kind := arguments.String("kind")
	confidence_filter, has_confidence := arguments.String("confidence")
	asset_filter, has_asset := arguments.String("asset_id")
	finding_filter, has_finding := arguments.String("finding_id")
	limit := factLimit(arguments)

	kind_valid := has_kind == false || types.FactKind(strings.ToLower(strings.TrimSpace(kind_filter))).IsValid() == true
	confidence_valid := has_confidence == false || types.Confidence(strings.ToLower(strings.TrimSpace(confidence_filter))).IsValid() == true

	if kind_valid == true && confidence_valid == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readFactsIndex(tool); err == nil {

			matches := make([]types.Fact, 0)

			for _, fact := range tool.contents {

				if has_kind == true && string(fact.Kind) != strings.ToLower(strings.TrimSpace(kind_filter)) {
					continue
				} else if has_confidence == true && string(fact.Confidence) != strings.ToLower(strings.TrimSpace(confidence_filter)) {
					continue
				} else if has_asset == true && slices.Contains(fact.AssetIDs, strings.TrimSpace(asset_filter)) == false {
					continue
				} else if has_finding == true && slices.Contains(fact.FindingIDs, strings.TrimSpace(finding_filter)) == false {
					continue
				} else if query != "" && factMatchesQuery(fact, query) == false {
					continue
				}

				matches = append(matches, fact)

			}

			sort.Slice(matches, func(a int, b int) bool {

				if matches[a].CreatedAt.Equal(matches[b].CreatedAt.Time) == false {
					return matches[a].CreatedAt.After(matches[b].CreatedAt.Time)
				} else {
					return matches[a].ID < matches[b].ID
				}

			})

			total := len(matches)

			if len(matches) > limit {
				matches = matches[0:limit]
			}

			lines := make([]string, 0, len(matches))

			for _, fact := range matches {
				lines = append(lines, formatFactSummary(fact))
			}

			result := make([]string, 0)
			result = append(result, fmt.Sprintf("facts.List: %d facts (showing %d).", total, len(lines)))
			result = append(result, lines...)

			return strings.Join(result, "\n"), nil

		} else {
			return "", fmt.Errorf("facts.List: Cannot read facts index.")
		}

	} else if kind_valid == false {
		return "", fmt.Errorf("facts.List: Invalid parameter \"kind\".")
	} else {
		return "", fmt.Errorf("facts.List: Invalid parameter \"confidence\".")
	}

}

func (tool *Facts) Get(id string) (string, error) {

	if types.IsFactID(id) == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readFactsIndex(tool); err == nil {

			fact, ok := tool.contents[id]

			if ok == true {

				buffer, err1 := json.MarshalIndent(fact, "", "\t")

				if err1 == nil {
					return strings.Join([]string{
						fmt.Sprintf("facts.Get: %s", fact.ID),
						string(buffer),
					}, "\n"), nil
				} else {
					return "", fmt.Errorf("facts.Get: Cannot serialize fact \"%s\".", id)
				}

			} else {
				return "", fmt.Errorf("facts.Get: Fact \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("facts.Get: Cannot read facts index.")
		}

	} else {
		return "", fmt.Errorf("facts.Get: Invalid fact ID \"%s\".", id)
	}

}

func (tool *Facts) Confirm(id string, arguments utils_chat.Arguments) (string, error) {

	if types.IsFactID(id) == true {

		evidence := ""

		if value, ok := arguments.String("evidence"); ok == true {
			evidence = utils_findings.LimitText(utils_findings.RedactSecrets(value), factsMaxEvidence)
		}

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		err0 := utils_findings.WithStateLock(tool.Playground, "facts", func() error {

			if err := readFactsIndex(tool); err == nil {

				fact, ok := tool.contents[id]

				if ok == true {

					if evidence != "" {

						if fact.Evidence != "" {
							fact.Evidence = utils_findings.LimitText(fact.Evidence+"\n\n"+evidence, factsMaxEvidence)
						} else {
							fact.Evidence = evidence
						}

					}

					if fact.Evidence != "" {

						fact.Confidence = types.ConfidenceObserved
						fact.ConfirmedAt = schemas.NewDatetime()
						fact.ConfirmedBy = utils_findings.LimitText(tool.AgentName, factsMaxText)
						fact.UpdatedAt = schemas.NewDatetime()

						if fact.Validate() == true {

							tool.contents[id] = fact

							return writeFactsIndex(tool)

						} else {
							return fmt.Errorf("facts.Confirm: Invalid fact values.")
						}

					} else {
						return fmt.Errorf("facts.Confirm: Evidence is required.")
					}

				} else {
					return fmt.Errorf("facts.Confirm: Fact \"%s\" does not exist.", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("facts.Confirm: Fact \"%s\" confirmed.", id), nil
		} else {
			return "", err0
		}

	} else {
		return "", fmt.Errorf("facts.Confirm: Invalid fact ID \"%s\".", id)
	}

}
