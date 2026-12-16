package samples

import "exocomp/schemas"
import "exocomp/types"
import utils_chat "exocomp/utils/chat"
import utils_findings "exocomp/utils/findings"
import utils_http "exocomp/utils/http"
import utils_samples "exocomp/utils/samples"
import utils_sandbox "exocomp/utils/sandbox"
import "crypto/sha256"
import "encoding/hex"
import "encoding/json"
import "fmt"
import "path/filepath"
import "slices"
import "sort"
import "strings"
import "sync"

const (
	samplesDefaultLimit      = 50
	samplesMaxLimit          = 200
	samplesMaxTitle          = 200
	samplesMaxIdentifier     = 256
	samplesMaxValue          = 2048
	samplesMaxText           = 16 * 1024
	samplesMaxTags           = 20
	samplesMaxTagLength      = 64
	samplesMaxFields         = 64
	samplesMaxFieldKey       = 128
	samplesMaxFieldValue     = 2048
	samplesMaxArtifacts      = 256
	samplesMaxBehaviors      = 512
	samplesMaxIOCs           = 1024
	samplesMaxTTPs           = 512
	samplesMaxConfigurations = 256
	samplesMaxExploits       = 256
	samplesMaxDetections     = 256
	samplesMaxLimitations    = 256
)

type Samples struct {
	Methods    []string
	Playground string
	Sandbox    string
	AgentName  string
	mutex      *sync.RWMutex
	store      *utils_samples.Store
}

func NewSamples(methods []string, playground string, sandbox string, agent_name string) *Samples {

	return &Samples{
		Methods:    methods,
		Playground: playground,
		Sandbox:    sandbox,
		AgentName:  agent_name,
		mutex:      &sync.RWMutex{},
		store:      utils_samples.NewStore(playground),
	}

}

func (tool *Samples) Name() string {
	return "samples"
}

func (tool *Samples) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == true {

		parsed := utils_chat.Arguments(arguments)

		if method == "Register" {
			return tool.Register(parsed)
		} else if method == "Get" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Get(id)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "List" {
			return tool.List(parsed)
		} else if method == "Search" {
			return tool.Search(parsed)
		} else if method == "Export" {
			return tool.Export(parsed)
		} else if method == "UpdateSample" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.UpdateSample(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "AddArtifact" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddArtifact(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "ListArtifacts" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.ListArtifacts(sample_id)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "Inspect" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.Inspect(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "SetSummary" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.SetSummary(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "GetAnalysis" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.GetAnalysis(sample_id)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "AddBehavior" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddBehavior(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "UpdateBehavior" {

			sample_id, ok1 := parsed.String("sample_id")
			id, ok2 := parsed.String("id")

			if ok1 == true && ok2 == true {
				return tool.UpdateBehavior(sample_id, id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameters \"sample_id\" and \"id\".", method)
			}

		} else if method == "AddIOC" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddIOC(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "UpdateIOC" {

			sample_id, ok1 := parsed.String("sample_id")
			id, ok2 := parsed.String("id")

			if ok1 == true && ok2 == true {
				return tool.UpdateIOC(sample_id, id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameters \"sample_id\" and \"id\".", method)
			}

		} else if method == "AddTTP" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddTTP(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "UpdateTTP" {

			sample_id, ok1 := parsed.String("sample_id")
			id, ok2 := parsed.String("id")

			if ok1 == true && ok2 == true {
				return tool.UpdateTTP(sample_id, id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameters \"sample_id\" and \"id\".", method)
			}

		} else if method == "AddConfiguration" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddConfiguration(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "UpdateConfiguration" {

			sample_id, ok1 := parsed.String("sample_id")
			id, ok2 := parsed.String("id")

			if ok1 == true && ok2 == true {
				return tool.UpdateConfiguration(sample_id, id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameters \"sample_id\" and \"id\".", method)
			}

		} else if method == "AddExploit" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddExploit(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "UpdateExploit" {

			sample_id, ok1 := parsed.String("sample_id")
			id, ok2 := parsed.String("id")

			if ok1 == true && ok2 == true {
				return tool.UpdateExploit(sample_id, id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameters \"sample_id\" and \"id\".", method)
			}

		} else if method == "AddDetection" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddDetection(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "UpdateDetection" {

			sample_id, ok1 := parsed.String("sample_id")
			id, ok2 := parsed.String("id")

			if ok1 == true && ok2 == true {
				return tool.UpdateDetection(sample_id, id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameters \"sample_id\" and \"id\".", method)
			}

		} else if method == "AddLimitation" {

			sample_id, ok := parsed.String("sample_id")

			if ok == true {
				return tool.AddLimitation(sample_id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameter \"sample_id\" is not a string.", method)
			}

		} else if method == "UpdateLimitation" {

			sample_id, ok1 := parsed.String("sample_id")
			id, ok2 := parsed.String("id")

			if ok1 == true && ok2 == true {
				return tool.UpdateLimitation(sample_id, id, parsed)
			} else {
				return "", fmt.Errorf("samples.%s: Invalid parameters \"sample_id\" and \"id\".", method)
			}

		} else {
			return "", fmt.Errorf("samples.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("samples.%s: Method not allowed.", method)
	}

}

func (tool *Samples) GetContent(id string) (any, error) {

	sample, err0 := tool.store.ReadSample(id)

	if err0 == nil {
		return sample, nil
	} else {
		return nil, fmt.Errorf("samples.GetContent: %s", err0.Error())
	}

}

func (tool *Samples) GetContentIdentifiers() []string {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	summaries, err0 := tool.store.ReadIndex()

	if err0 == nil {

		result := make([]string, 0, len(summaries))

		for _, summary := range summaries {
			result = append(result, summary.ID)
		}

		sort.Strings(result)

		return result

	} else {
		return make([]string, 0)
	}

}

func (tool *Samples) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Samples) MarshalJSON() ([]byte, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	summaries, err0 := tool.store.ReadIndex()

	if err0 == nil {
		return json.MarshalIndent(summaries, "", "\t")
	} else {
		return nil, fmt.Errorf("samples.MarshalJSON: %s", err0.Error())
	}

}

func (tool *Samples) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range SamplesSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Samples) effectiveSandbox() string {

	if tool.Sandbox != "" {
		return tool.Sandbox
	} else {
		return tool.Playground
	}

}

func (tool *Samples) limitText(value string, maximum int) string {
	return utils_findings.LimitText(utils_findings.RedactSecrets(strings.TrimSpace(value)), maximum)
}

func (tool *Samples) parseTags(arguments utils_chat.Arguments, key string) ([]string, bool, error) {

	values, provided := arguments.Strings(key)

	if provided == false {
		return make([]string, 0), false, nil
	} else if len(values) > samplesMaxTags {
		return nil, true, fmt.Errorf("Invalid parameter \"%s\": too many values.", key)
	} else {

		result := make([]string, 0, len(values))

		for _, value := range values {

			value = tool.limitText(value, samplesMaxTagLength)

			if value != "" && slices.Contains(result, value) == false {
				result = append(result, value)
			}

		}

		return result, true, nil

	}

}

func (tool *Samples) parseIdentifiers(arguments utils_chat.Arguments, key string, kind string) ([]string, bool, error) {

	values, provided := arguments.Strings(key)

	if provided == false {
		return make([]string, 0), false, nil
	} else {

		result := make([]string, 0, len(values))

		for _, value := range values {

			value = strings.TrimSpace(value)

			valid := false

			if kind == "asset" {
				valid = types.IsAssetID(value)
			} else if kind == "finding" {
				valid = types.IsFindingID(value)
			} else if kind == "artifact" {
				valid = types.IsSampleArtifactID(value)
			} else if kind == "behavior" {
				valid = types.IsSampleBehaviorID(value)
			} else if kind == "ttp" {
				valid = types.IsSampleTTPID(value)
			}

			if valid == true && slices.Contains(result, value) == false {
				result = append(result, value)
			} else if valid == false {
				return nil, true, fmt.Errorf("Invalid identifier in \"%s\" for kind \"%s\".", key, kind)
			}

		}

		return result, true, nil

	}

}

func (tool *Samples) parseConfidence(arguments utils_chat.Arguments, default_value types.Confidence) (types.Confidence, error) {

	value, has_value := arguments.String("confidence")

	if has_value == false {
		return default_value, nil
	} else {

		confidence := types.Confidence(strings.ToLower(strings.TrimSpace(value)))

		if confidence.IsValid() == true {
			return confidence, nil
		} else {
			return "", fmt.Errorf("Invalid parameter \"confidence\".")
		}

	}

}

func (tool *Samples) parseFields(arguments utils_chat.Arguments) (map[string]string, bool, error) {

	raw, provided := arguments.Map("fields")

	if provided == false {
		return make(map[string]string), false, nil
	} else if len(raw) > samplesMaxFields {
		return nil, true, fmt.Errorf("Invalid parameter \"fields\": too many fields.")
	} else {

		result := make(map[string]string, len(raw))

		for key, value := range raw {

			key = tool.limitText(key, samplesMaxFieldKey)
			if key != "" {

				result[key] = tool.limitText(value, samplesMaxFieldValue)
			} else {
				return nil, true, fmt.Errorf("Invalid parameter \"fields\": empty key.")
			}

		}

		return result, true, nil

	}

}

func (tool *Samples) sanitizeFilename(value string) string {

	filename := filepath.Base(strings.TrimSpace(value))
	if filename != "" && filename != "." && filename != string(filepath.Separator) {

		filename = strings.Map(func(character rune) rune {

			if character >= 'a' && character <= 'z' {
				return character
			} else if character >= 'A' && character <= 'Z' {
				return character
			} else if character >= '0' && character <= '9' {
				return character
			} else if character == '.' || character == '-' || character == '_' {
				return character
			} else {
				return '-'
			}

		}, filename)

		if filename == "" || filename == "." {
			return "sample.bin"
		} else {
			return filename
		}

	} else {
		return "sample.bin"
	}

}

func (tool *Samples) checkArtifactReferences(sample types.Sample, artifact_ids []string) error {

	for _, artifact_id := range artifact_ids {

		found := false

		for _, artifact := range sample.Artifacts {

			if artifact.ID == artifact_id {

				found = true
				break

			}

		}

		if found == false {
			return fmt.Errorf("Unknown artifact identifier \"%s\".", artifact_id)
		}

	}

	return nil

}

func (tool *Samples) checkBehaviorReferences(sample types.Sample, behavior_ids []string) error {

	for _, behavior_id := range behavior_ids {

		found := false

		for _, behavior := range sample.Analysis.Behaviors {

			if behavior.ID == behavior_id {

				found = true
				break

			}

		}

		if found == false {
			return fmt.Errorf("Unknown behavior identifier \"%s\".", behavior_id)
		}

	}

	return nil

}

func (tool *Samples) checkTTPReferences(sample types.Sample, ttp_ids []string) error {

	for _, ttp_id := range ttp_ids {

		found := false

		for _, ttp := range sample.Analysis.TTPs {

			if ttp.ID == ttp_id {

				found = true
				break

			}

		}

		if found == false {
			return fmt.Errorf("Unknown TTP identifier \"%s\".", ttp_id)
		}

	}

	return nil

}

func (tool *Samples) checkDetectionArtifact(sample types.Sample, artifact_id string, format types.SampleDetectionFormat) error {

	found := false
	matching_kind := false

	for _, artifact := range sample.Artifacts {

		if artifact.ID == artifact_id {

			found = true

			if format == types.SampleDetectionFormatYARA {
				matching_kind = artifact.Kind == types.SampleArtifactKindYARA
			} else if format == types.SampleDetectionFormatSigma {
				matching_kind = artifact.Kind == types.SampleArtifactKindSigma
			} else {
				matching_kind = true
			}

			break

		}

	}

	if found == false {
		return fmt.Errorf("Unknown artifact identifier \"%s\".", artifact_id)
	} else if matching_kind == false {
		return fmt.Errorf("Detection artifact kind does not match format \"%s\".", format)
	} else {
		return nil
	}

}

func (tool *Samples) persistSample(sample *types.Sample) error {

	sample.UpdatedAt = schemas.NewDatetime()
	if sample.Validate() == true {

		err0 := tool.store.WriteSample(*sample)

		if err0 == nil {

			index, err1 := tool.store.ReadIndex()

			if err1 == nil {

				updated := false

				for position := range index {

					if index[position].ID == sample.ID {

						index[position] = tool.store.Summarize(*sample)
						updated = true
						break

					}

				}

				if updated == false {
					index = append(index, tool.store.Summarize(*sample))
				}

				err2 := tool.store.WriteIndex(index)

				if err2 == nil {
					return nil
				} else {
					return fmt.Errorf("samples.WriteIndex: %s", err2.Error())
				}

			} else {
				return fmt.Errorf("samples.ReadIndex: %s", err1.Error())
			}

		} else {
			return fmt.Errorf("samples.WriteSample: %s", err0.Error())
		}

	} else {
		return fmt.Errorf("Sample \"%s\" is invalid.", sample.ID)
	}

}

func (tool *Samples) Register(arguments utils_chat.Arguments) (string, error) {

	path, ok := arguments.String("path")
	if ok == true && strings.TrimSpace(path) != "" {

		sandbox := tool.effectiveSandbox()
		resolved, err0 := utils_sandbox.ResolvePath(sandbox, path)
		if err0 == nil {

			filename := tool.sanitizeFilename(filepath.Base(resolved))

			source, _ := arguments.String("source")
			scope, _ := arguments.String("scope")
			family, _ := arguments.String("family")
			classification, _ := arguments.String("classification")

			tags, _, err1 := tool.parseTags(arguments, "tags")
			if err1 == nil {

				asset_ids, _, err2 := tool.parseIdentifiers(arguments, "asset_ids", "asset")
				if err2 == nil {

					finding_ids, _, err3 := tool.parseIdentifiers(arguments, "finding_ids", "finding")
					if err3 == nil {

						existing_id := ""
						created_id := ""
						created_sha256 := ""
						created_size := int64(0)
						created_format := ""
						original_artifact_id := ""

						err4 := tool.store.WithLock(func() error {

							sha256_value, size, err_import := tool.store.ImportFile(resolved)

							if err_import == nil {

								index, err_index := tool.store.ReadIndex()

								if err_index == nil {

									for _, summary := range index {

										if summary.SHA256 == sha256_value {

											existing_id = summary.ID
											created_sha256 = sha256_value
											return nil

										}

									}

									now := schemas.NewDatetime()
									artifact_id := utils_samples.NewSampleArtifactID()
									sample_id := utils_samples.NewSampleID()

									artifact := types.SampleArtifact{
										ID:          artifact_id,
										Kind:        types.SampleArtifactKindOriginal,
										Title:       filename,
										Filename:    filename,
										ContentType: utils_http.ContentTypeForPath(resolved),
										SHA256:      sha256_value,
										Size:        size,
										Tags:        make([]string, 0),
										CreatedAt:   now,
									}

									sample := types.Sample{
										ID:                 sample_id,
										SHA256:             sha256_value,
										Size:               size,
										Filename:           filename,
										Format:             tool.store.DetectFormat(sha256_value),
										Source:             tool.limitText(source, samplesMaxText),
										Scope:              tool.limitText(scope, samplesMaxText),
										Family:             tool.limitText(family, samplesMaxTitle),
										Classification:     tool.limitText(classification, samplesMaxTitle),
										Tags:               tags,
										AssetIDs:           asset_ids,
										FindingIDs:         finding_ids,
										OriginalArtifactID: artifact_id,
										Artifacts:          []types.SampleArtifact{artifact},
										Analysis: types.SampleAnalysis{
											Behaviors:      make([]types.SampleBehavior, 0),
											IOCs:           make([]types.SampleIOC, 0),
											TTPs:           make([]types.SampleTTP, 0),
											Configurations: make([]types.SampleConfiguration, 0),
											Exploits:       make([]types.SampleExploit, 0),
											Detections:     make([]types.SampleDetection, 0),
											Limitations:    make([]types.SampleLimitation, 0),
										},
										CreatedAt: now,
										UpdatedAt: now,
									}

									err_persist := tool.persistSample(&sample)

									if err_persist == nil {

										created_id = sample.ID
										created_sha256 = sample.SHA256
										created_size = sample.Size
										created_format = sample.Format
										original_artifact_id = artifact_id
										return nil

									} else {
										return err_persist
									}

								} else {
									return fmt.Errorf("samples.ReadIndex: %s", err_index.Error())
								}

							} else {
								return err_import
							}

						})

						if err4 == nil {

							if existing_id != "" {
								return fmt.Sprintf("samples.Register: Sample \"%s\" already exists for SHA-256 %s.", existing_id, created_sha256), nil
							} else {
								return fmt.Sprintf("samples.Register: Sample \"%s\" registered (sha256=%s size=%d format=%s original_artifact_id=%s).", created_id, created_sha256, created_size, created_format, original_artifact_id), nil
							}

						} else {
							return "", fmt.Errorf("samples.Register: %s", err4.Error())
						}

					} else {
						return "", fmt.Errorf("samples.Register: %s", err3.Error())
					}

				} else {
					return "", fmt.Errorf("samples.Register: %s", err2.Error())
				}

			} else {
				return "", fmt.Errorf("samples.Register: %s", err1.Error())
			}

		} else {
			return "", fmt.Errorf("samples.Register: Invalid parameter \"path\".")
		}

	} else {
		return "", fmt.Errorf("samples.Register: Invalid parameter \"path\".")
	}

}

func (tool *Samples) Get(id string) (string, error) {

	sample, err0 := tool.store.ReadSample(id)

	if err0 == nil {

		buffer, err1 := json.MarshalIndent(sample, "", "\t")

		if err1 == nil {
			return strings.Join([]string{
				fmt.Sprintf("samples.Get: %s", sample.ID),
				string(buffer),
			}, "\n"), nil
		} else {
			return "", fmt.Errorf("samples.Get: Cannot serialize sample \"%s\".", id)
		}

	} else {
		return "", fmt.Errorf("samples.Get: %s", err0.Error())
	}

}

func (tool *Samples) formatSummaryLine(summary types.SampleSummary) string {

	flags := []string{fmt.Sprintf("format=%s", summary.Format), fmt.Sprintf("artifacts=%d", summary.ArtifactCount)}

	if summary.Family != "" {
		flags = append(flags, "family="+summary.Family)
	}

	if summary.Classification != "" {
		flags = append(flags, "classification="+summary.Classification)
	}

	if summary.BehaviorCount > 0 {
		flags = append(flags, fmt.Sprintf("behaviors=%d", summary.BehaviorCount))
	}

	if summary.IOCCount > 0 {
		flags = append(flags, fmt.Sprintf("iocs=%d", summary.IOCCount))
	}

	if summary.TTPCount > 0 {
		flags = append(flags, fmt.Sprintf("ttps=%d", summary.TTPCount))
	}

	if summary.DetectionCount > 0 {
		flags = append(flags, fmt.Sprintf("detections=%d", summary.DetectionCount))
	}

	return fmt.Sprintf("- \"%s\" [%s] %s (sha256=%s, size=%d)", summary.ID, strings.Join(flags, ", "), summary.Filename, summary.SHA256, summary.Size)

}

func (tool *Samples) List(arguments utils_chat.Arguments) (string, error) {

	family_filter, has_family := arguments.String("family")
	format_filter, has_format := arguments.String("format")
	tag_filter, has_tag := arguments.String("tag")
	asset_filter, has_asset := arguments.String("asset_id")
	finding_filter, has_finding := arguments.String("finding_id")
	limit := samplesDefaultLimit

	if value, ok := arguments.Int("limit"); ok == true && value > 0 {
		limit = value
	}

	if limit > samplesMaxLimit {
		limit = samplesMaxLimit
	}

	summaries, err0 := tool.store.ReadIndex()

	if err0 == nil {

		filtered := make([]types.SampleSummary, 0)

		for _, summary := range summaries {

			if has_family == true && strings.Contains(strings.ToLower(summary.Family), strings.ToLower(strings.TrimSpace(family_filter))) == false {
				continue
			} else if has_format == true && strings.ToLower(summary.Format) != strings.ToLower(strings.TrimSpace(format_filter)) {
				continue
			} else if has_tag == true && slices.Contains(summary.Tags, strings.TrimSpace(tag_filter)) == false {
				continue
			}

			if has_asset == true || has_finding == true {

				sample, err_sample := tool.store.ReadSample(summary.ID)

				if err_sample == nil {

					if has_asset == true && slices.Contains(sample.AssetIDs, strings.TrimSpace(asset_filter)) == false {
						continue
					} else if has_finding == true && slices.Contains(sample.FindingIDs, strings.TrimSpace(finding_filter)) == false {
						continue
					}

				} else {
					continue
				}

			}

			filtered = append(filtered, summary)

		}

		sort.Slice(filtered, func(a int, b int) bool {

			if filtered[a].UpdatedAt.Equal(filtered[b].UpdatedAt.Time) == false {
				return filtered[a].UpdatedAt.After(filtered[b].UpdatedAt.Time)
			} else {
				return filtered[a].ID < filtered[b].ID
			}

		})

		if len(filtered) > limit {
			filtered = filtered[0:limit]
		}

		lines := make([]string, 0, len(filtered)+1)
		lines = append(lines, fmt.Sprintf("samples.List: %d samples", len(filtered)))

		for _, summary := range filtered {
			lines = append(lines, tool.formatSummaryLine(summary))
		}

		return strings.Join(lines, "\n"), nil

	} else {
		return "", fmt.Errorf("samples.List: %s", err0.Error())
	}

}

func (tool *Samples) sampleMatchesQuery(sample types.Sample, query string) bool {

	values := []string{
		sample.ID,
		sample.SHA256,
		sample.Filename,
		sample.Format,
		sample.Source,
		sample.Scope,
		sample.Family,
		sample.Classification,
		strings.Join(sample.Tags, " "),
		sample.Analysis.Summary,
	}

	for _, artifact := range sample.Artifacts {
		values = append(values, artifact.ID, string(artifact.Kind), artifact.Title, artifact.Filename, artifact.SHA256)
	}

	for _, behavior := range sample.Analysis.Behaviors {
		values = append(values, behavior.ID, string(behavior.Category), behavior.Title, behavior.Description, behavior.Trigger, behavior.Preconditions)
	}

	for _, ioc := range sample.Analysis.IOCs {
		values = append(values, ioc.ID, string(ioc.Type), ioc.Value, ioc.Context)
	}

	for _, ttp := range sample.Analysis.TTPs {
		values = append(values, ttp.ID, ttp.TechniqueID, ttp.Name, ttp.Description)
	}

	for _, configuration := range sample.Analysis.Configurations {

		values = append(values, configuration.ID, string(configuration.Category), configuration.Name, configuration.Description)

		for key, value := range configuration.Fields {
			values = append(values, key, value)
		}

	}

	for _, exploit := range sample.Analysis.Exploits {
		values = append(values, exploit.ID, string(exploit.Kind), exploit.Title, exploit.Description, exploit.Trigger, exploit.Preconditions, exploit.PrimitiveClass)
	}

	for _, detection := range sample.Analysis.Detections {
		values = append(values, detection.ID, string(detection.Format), detection.Title, detection.Description, detection.ArtifactID)
	}

	for _, limitation := range sample.Analysis.Limitations {
		values = append(values, limitation.ID, limitation.Description, limitation.Impact)
	}

	for _, value := range values {

		if strings.Contains(strings.ToLower(value), query) == true {
			return true
		}

	}

	return false

}

func (tool *Samples) Search(arguments utils_chat.Arguments) (string, error) {

	query, ok := arguments.String("query")
	if ok == true && strings.TrimSpace(query) != "" {

		limit := samplesDefaultLimit

		if value, ok := arguments.Int("limit"); ok == true && value > 0 {
			limit = value
		}

		if limit > samplesMaxLimit {
			limit = samplesMaxLimit
		}

		query = strings.ToLower(strings.TrimSpace(query))
		summaries, err0 := tool.store.ReadIndex()

		if err0 == nil {

			matches := make([]types.SampleSummary, 0)

			for _, summary := range summaries {

				sample, err_sample := tool.store.ReadSample(summary.ID)

				if err_sample == nil && tool.sampleMatchesQuery(sample, query) == true {
					matches = append(matches, summary)
				}

			}

			if len(matches) > limit {
				matches = matches[0:limit]
			}

			lines := make([]string, 0, len(matches)+1)
			lines = append(lines, fmt.Sprintf("samples.Search: %d samples", len(matches)))

			for _, summary := range matches {
				lines = append(lines, tool.formatSummaryLine(summary))
			}

			return strings.Join(lines, "\n"), nil

		} else {
			return "", fmt.Errorf("samples.Search: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.Search: Invalid parameter \"query\".")
	}

}

func (tool *Samples) UpdateSample(sample_id string, arguments utils_chat.Arguments) (string, error) {

	err0 := tool.store.WithLock(func() error {

		sample, err := tool.store.ReadSample(sample_id)
		if err == nil {

			if value, ok := arguments.String("source"); ok == true {
				sample.Source = tool.limitText(value, samplesMaxText)
			}

			if value, ok := arguments.String("scope"); ok == true {
				sample.Scope = tool.limitText(value, samplesMaxText)
			}

			if value, ok := arguments.String("family"); ok == true {
				sample.Family = tool.limitText(value, samplesMaxTitle)
			}

			if value, ok := arguments.String("classification"); ok == true {
				sample.Classification = tool.limitText(value, samplesMaxTitle)
			}

			tags, has_tags, err_tags := tool.parseTags(arguments, "tags")

			if err_tags == nil {

				if has_tags == true {

					sample.Tags = tags

				}

			} else {
				return err_tags

			}

			asset_ids, has_asset_ids, err_asset_ids := tool.parseIdentifiers(arguments, "asset_ids", "asset")

			if err_asset_ids == nil {

				if has_asset_ids == true {

					sample.AssetIDs = asset_ids

				}

			} else {
				return err_asset_ids

			}

			finding_ids, has_finding_ids, err_finding_ids := tool.parseIdentifiers(arguments, "finding_ids", "finding")

			if err_finding_ids == nil {

				if has_finding_ids == true {

					sample.FindingIDs = finding_ids

				}

			} else {
				return err_finding_ids

			}

			return tool.persistSample(&sample)

		} else {
			return err
		}

	})

	if err0 == nil {
		return fmt.Sprintf("samples.UpdateSample: Sample \"%s\" updated.", sample_id), nil
	} else {
		return "", fmt.Errorf("samples.UpdateSample: %s", err0.Error())
	}

}

func (tool *Samples) AddArtifact(sample_id string, arguments utils_chat.Arguments) (string, error) {

	path, has_path := arguments.String("path")
	kind_value, has_kind := arguments.String("kind")

	if has_path == false || strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("samples.AddArtifact: Invalid parameter \"path\".")
	} else if has_kind == false {
		return "", fmt.Errorf("samples.AddArtifact: Invalid parameter \"kind\".")
	}

	kind := types.SampleArtifactKind(strings.ToLower(strings.TrimSpace(kind_value)))
	if kind.IsValid() == true {

		sandbox := tool.effectiveSandbox()
		resolved, err0 := utils_sandbox.ResolvePath(sandbox, path)
		if err0 == nil {

			filename := tool.sanitizeFilename(filepath.Base(resolved))
			title, has_title := arguments.String("title")

			if has_title == false || strings.TrimSpace(title) == "" {
				title = filename
			} else {
				title = tool.limitText(title, samplesMaxTitle)
			}

			parent_id, _ := arguments.String("parent_artifact_id")
			parent_id = strings.TrimSpace(parent_id)

			tags, _, err1 := tool.parseTags(arguments, "tags")
			if err1 == nil {

				result_id := ""
				duplicate := false

				err2 := tool.store.WithLock(func() error {

					sample, err := tool.store.ReadSample(sample_id)
					if err == nil {
						if len(sample.Artifacts) < samplesMaxArtifacts {

							if parent_id != "" {
								if types.IsSampleArtifactID(parent_id) == true {

									err_parent := tool.checkArtifactReferences(sample, []string{parent_id})

									if err_parent != nil {
										return err_parent
									}

								} else {
									return fmt.Errorf("samples.AddArtifact: Invalid parameter \"parent_artifact_id\".")
								}

							}

							sha256_value, size, err_import := tool.store.ImportFile(resolved)
							if err_import == nil {

								for _, artifact := range sample.Artifacts {

									if artifact.SHA256 == sha256_value && artifact.Kind == kind && artifact.ParentArtifactID == parent_id {

										result_id = artifact.ID
										duplicate = true
										return nil

									}

								}

								now := schemas.NewDatetime()
								artifact := types.SampleArtifact{
									ID:               utils_samples.NewSampleArtifactID(),
									Kind:             kind,
									Title:            title,
									Filename:         filename,
									ContentType:      utils_http.ContentTypeForPath(resolved),
									SHA256:           sha256_value,
									Size:             size,
									ParentArtifactID: parent_id,
									Tags:             tags,
									CreatedAt:        now,
								}
								if artifact.Validate() == true {

									sample.Artifacts = append(sample.Artifacts, artifact)
									err_persist := tool.persistSample(&sample)

									if err_persist == nil {

										result_id = artifact.ID
										return nil

									} else {
										return err_persist
									}

								} else {
									return fmt.Errorf("samples.AddArtifact: Artifact is invalid.")
								}

							} else {
								return err_import
							}

						} else {
							return fmt.Errorf("samples.AddArtifact: Sample \"%s\" already has %d artifacts.", sample.ID, samplesMaxArtifacts)
						}
					} else {
						return err
					}

				})

				if err2 == nil {

					if duplicate == true {
						return fmt.Sprintf("samples.AddArtifact: Artifact \"%s\" already exists.", result_id), nil
					} else {
						return fmt.Sprintf("samples.AddArtifact: Artifact \"%s\" added to sample \"%s\".", result_id, sample_id), nil
					}

				} else {
					return "", fmt.Errorf("samples.AddArtifact: %s", err2.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddArtifact: %s", err1.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddArtifact: Invalid parameter \"path\".")
		}

	} else {
		return "", fmt.Errorf("samples.AddArtifact: Invalid parameter \"kind\".")
	}

}

func (tool *Samples) ListArtifacts(sample_id string) (string, error) {

	sample, err0 := tool.store.ReadSample(sample_id)

	if err0 == nil {

		lines := make([]string, 0, len(sample.Artifacts)+1)
		lines = append(lines, fmt.Sprintf("samples.ListArtifacts: %d artifacts", len(sample.Artifacts)))

		for _, artifact := range sample.Artifacts {

			line := fmt.Sprintf("- \"%s\" [%s] %s (%s, size=%d, sha256=%s)", artifact.ID, artifact.Kind, artifact.Title, artifact.Filename, artifact.Size, artifact.SHA256)

			if artifact.ParentArtifactID != "" {
				line = line + fmt.Sprintf(" parent=%s", artifact.ParentArtifactID)
			}

			lines = append(lines, line)

		}

		return strings.Join(lines, "\n"), nil

	} else {
		return "", fmt.Errorf("samples.ListArtifacts: %s", err0.Error())
	}

}

func (tool *Samples) Inspect(sample_id string, arguments utils_chat.Arguments) (string, error) {

	sample, err0 := tool.store.ReadSample(sample_id)
	if err0 == nil {

		artifact_id, has_artifact_id := arguments.String("artifact_id")

		if has_artifact_id == false || strings.TrimSpace(artifact_id) == "" {
			artifact_id = sample.OriginalArtifactID
		} else {
			artifact_id = strings.TrimSpace(artifact_id)
		}
		if types.IsSampleArtifactID(artifact_id) == true {

			found := false
			var artifact types.SampleArtifact

			for _, entry := range sample.Artifacts {

				if entry.ID == artifact_id {

					artifact = entry
					found = true
					break

				}

			}
			if found == true {

				buffer, err1 := tool.store.Inspect(artifact)

				if err1 == nil {
					return strings.Join([]string{
						fmt.Sprintf("samples.Inspect: %s %s", sample.ID, artifact.ID),
						string(buffer),
					}, "\n"), nil
				} else {
					return "", fmt.Errorf("samples.Inspect: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("samples.Inspect: Unknown artifact identifier \"%s\".", artifact_id)
			}

		} else {
			return "", fmt.Errorf("samples.Inspect: Invalid parameter \"artifact_id\".")
		}

	} else {
		return "", fmt.Errorf("samples.Inspect: %s", err0.Error())
	}

}

func (tool *Samples) Export(arguments utils_chat.Arguments) (string, error) {

	type_value, has_type := arguments.String("type")
	id, has_id := arguments.String("id")
	format_value, has_format := arguments.String("format")
	if has_type == true && has_id == true {

		export_type := strings.ToLower(strings.TrimSpace(type_value))
		format := "markdown"

		if has_format == true && strings.TrimSpace(format_value) != "" {
			format = strings.ToLower(strings.TrimSpace(format_value))
		}
		if format == "markdown" || format == "json" {

			sample, err0 := tool.store.ReadSample(id)
			if err0 == nil {

				data := make([]byte, 0)
				default_path := ""
				content_type := ""

				if export_type == "sample" {

					read, err_read := tool.store.ReadObject(sample.SHA256)

					if err_read == nil {

						data = read
						default_path = filepath.Join("work", "samples", sample.ID, sample.Filename)
						content_type = utils_http.ContentTypeForPath(sample.Filename)

					} else {
						return "", fmt.Errorf("samples.Export: %s", err_read.Error())
					}

				} else if export_type == "artifact" {

					artifact_id, has_artifact_id := arguments.String("artifact_id")
					if has_artifact_id == true {

						found := false
						var artifact types.SampleArtifact

						for _, entry := range sample.Artifacts {

							if entry.ID == strings.TrimSpace(artifact_id) {

								artifact = entry
								found = true
								break

							}

						}
						if found == true {

							read, err_read := tool.store.ReadObject(artifact.SHA256)

							if err_read == nil {

								data = read
								default_path = filepath.Join("work", "samples", sample.ID, artifact.ID+"-"+artifact.Filename)
								content_type = artifact.ContentType

							} else {
								return "", fmt.Errorf("samples.Export: %s", err_read.Error())
							}

						} else {
							return "", fmt.Errorf("samples.Export: Unknown artifact identifier.")
						}

					} else {
						return "", fmt.Errorf("samples.Export: Invalid parameter \"artifact_id\".")
					}

				} else if export_type == "analysis" {

					buffer, err_marshal := json.MarshalIndent(sample.Analysis, "", "\t")

					if err_marshal == nil {

						data = buffer
						default_path = filepath.Join("work", "samples", sample.ID, "analysis.json")
						content_type = "application/json"

					} else {
						return "", fmt.Errorf("samples.Export: Cannot serialize sample analysis.")
					}

				} else if export_type == "report" {

					if format == "json" {

						buffer, err_marshal := json.MarshalIndent(sample, "", "\t")

						if err_marshal == nil {

							data = buffer
							default_path = filepath.Join("work", "samples", sample.ID, "report.json")
							content_type = "application/json"

						} else {
							return "", fmt.Errorf("samples.Export: Cannot serialize sample report.")
						}

					} else {

						data = []byte(tool.store.BuildReportMarkdown(sample, schemas.NewDatetime()))
						default_path = filepath.Join("work", "samples", sample.ID, "report.md")
						content_type = "text/markdown"

					}

				} else {
					return "", fmt.Errorf("samples.Export: Invalid parameter \"type\".")
				}

				if path, has_path := arguments.String("path"); has_path == true && strings.TrimSpace(path) != "" {
					default_path = path
				}

				sandbox := tool.effectiveSandbox()
				if utils_sandbox.IsReservedPath(sandbox, default_path) != true {

					resolved, display, err1 := utils_sandbox.WriteFile(sandbox, default_path, data, 0644)
					if err1 == nil {

						if content_type == "" {
							content_type = utils_http.ContentTypeForPath(resolved)
						}

						sum := sha256.Sum256(data)
						return fmt.Sprintf("samples.Export: type=%s path=\"%s\" sha256=%s size=%d content_type=%s", export_type, display, hex.EncodeToString(sum[:]), len(data), content_type), nil

					} else {
						return "", fmt.Errorf("samples.Export: %s", err1.Error())
					}

				} else {
					return "", fmt.Errorf("samples.Export: Path is reserved for internal state.")
				}

			} else {
				return "", fmt.Errorf("samples.Export: %s", err0.Error())
			}

		} else {
			return "", fmt.Errorf("samples.Export: Invalid parameter \"format\".")
		}

	} else {
		return "", fmt.Errorf("samples.Export: Invalid parameters \"type\" and \"id\".")
	}

}

func (tool *Samples) SetSummary(sample_id string, arguments utils_chat.Arguments) (string, error) {

	summary, ok := arguments.String("summary")
	if ok == true && strings.TrimSpace(summary) != "" {

		confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
		if err0 == nil {

			err1 := tool.store.WithLock(func() error {

				sample, err := tool.store.ReadSample(sample_id)
				if err == nil {

					sample.Analysis.Summary = tool.limitText(summary, samplesMaxText)
					sample.Analysis.SummaryConfidence = confidence
					return tool.persistSample(&sample)

				} else {
					return err
				}

			})

			if err1 == nil {
				return fmt.Sprintf("samples.SetSummary: Summary updated for sample \"%s\".", sample_id), nil
			} else {
				return "", fmt.Errorf("samples.SetSummary: %s", err1.Error())
			}

		} else {
			return "", fmt.Errorf("samples.SetSummary: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.SetSummary: Invalid parameter \"summary\".")
	}

}

func (tool *Samples) GetAnalysis(sample_id string) (string, error) {

	sample, err0 := tool.store.ReadSample(sample_id)

	if err0 == nil {

		buffer, err1 := json.MarshalIndent(sample.Analysis, "", "\t")

		if err1 == nil {
			return strings.Join([]string{
				fmt.Sprintf("samples.GetAnalysis: %s", sample.ID),
				string(buffer),
			}, "\n"), nil
		} else {
			return "", fmt.Errorf("samples.GetAnalysis: Cannot serialize sample analysis.")
		}

	} else {
		return "", fmt.Errorf("samples.GetAnalysis: %s", err0.Error())
	}

}

func (tool *Samples) AddBehavior(sample_id string, arguments utils_chat.Arguments) (string, error) {

	category_value, has_category := arguments.String("category")
	title, has_title := arguments.String("title")
	if has_category == true && has_title == true && strings.TrimSpace(title) != "" {

		category := types.SampleBehaviorCategory(strings.ToLower(strings.TrimSpace(category_value)))
		if category.IsValid() == true {

			confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
			if err0 == nil {

				description, _ := arguments.String("description")
				trigger, _ := arguments.String("trigger")
				preconditions, _ := arguments.String("preconditions")

				artifact_ids, _, err1 := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")
				if err1 == nil {

					ttp_ids, _, err2 := tool.parseIdentifiers(arguments, "ttp_ids", "ttp")
					if err2 == nil {

						result_id := ""

						err3 := tool.store.WithLock(func() error {

							sample, err := tool.store.ReadSample(sample_id)
							if err == nil {
								if len(sample.Analysis.Behaviors) < samplesMaxBehaviors {

									err_first := tool.checkArtifactReferences(sample, artifact_ids)
									if err_first == nil {

										err_second := tool.checkTTPReferences(sample, ttp_ids)
										if err_second == nil {

											now := schemas.NewDatetime()
											behavior := types.SampleBehavior{
												ID:            utils_samples.NewSampleBehaviorID(),
												Category:      category,
												Title:         tool.limitText(title, samplesMaxTitle),
												Description:   tool.limitText(description, samplesMaxText),
												Trigger:       tool.limitText(trigger, samplesMaxText),
												Preconditions: tool.limitText(preconditions, samplesMaxText),
												Confidence:    confidence,
												ArtifactIDs:   artifact_ids,
												TTPIDs:        ttp_ids,
												CreatedAt:     now,
												UpdatedAt:     now,
											}
											if behavior.Validate() == true {

												sample.Analysis.Behaviors = append(sample.Analysis.Behaviors, behavior)
												err_persist := tool.persistSample(&sample)

												if err_persist == nil {

													result_id = behavior.ID
													return nil

												} else {
													return err_persist
												}

											} else {
												return fmt.Errorf("samples.AddBehavior: Behavior is invalid.")
											}

										} else {
											return err_second
										}

									} else {
										return err_first
									}

								} else {
									return fmt.Errorf("samples.AddBehavior: Sample \"%s\" already has %d behaviors.", sample.ID, samplesMaxBehaviors)
								}
							} else {
								return err
							}

						})

						if err3 == nil {
							return fmt.Sprintf("samples.AddBehavior: Behavior \"%s\" added to sample \"%s\".", result_id, sample_id), nil
						} else {
							return "", fmt.Errorf("samples.AddBehavior: %s", err3.Error())
						}

					} else {
						return "", fmt.Errorf("samples.AddBehavior: %s", err2.Error())
					}

				} else {
					return "", fmt.Errorf("samples.AddBehavior: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddBehavior: %s", err0.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddBehavior: Invalid parameter \"category\".")
		}

	} else {
		return "", fmt.Errorf("samples.AddBehavior: Invalid parameters \"category\" and \"title\".")
	}

}

func (tool *Samples) UpdateBehavior(sample_id string, id string, arguments utils_chat.Arguments) (string, error) {
	if types.IsSampleBehaviorID(id) == true {

		err0 := tool.store.WithLock(func() error {

			sample, err := tool.store.ReadSample(sample_id)
			if err == nil {

				index := -1

				for position := range sample.Analysis.Behaviors {

					if sample.Analysis.Behaviors[position].ID == id {

						index = position
						break

					}

				}
				if index >= 0 {

					behavior := sample.Analysis.Behaviors[index]

					if value, ok := arguments.String("category"); ok == true {

						behavior.Category = types.SampleBehaviorCategory(strings.ToLower(strings.TrimSpace(value)))

						if behavior.Category.IsValid() == false {
							return fmt.Errorf("samples.UpdateBehavior: Invalid parameter \"category\".")
						}

					}

					if value, ok := arguments.String("title"); ok == true {
						if strings.TrimSpace(value) != "" {

							behavior.Title = tool.limitText(value, samplesMaxTitle)
						} else {
							return fmt.Errorf("samples.UpdateBehavior: Invalid parameter \"title\".")
						}

					}

					if value, ok := arguments.String("description"); ok == true {
						behavior.Description = tool.limitText(value, samplesMaxText)
					}

					if value, ok := arguments.String("trigger"); ok == true {
						behavior.Trigger = tool.limitText(value, samplesMaxText)
					}

					if value, ok := arguments.String("preconditions"); ok == true {
						behavior.Preconditions = tool.limitText(value, samplesMaxText)
					}

					confidence, err_conf := tool.parseConfidence(arguments, behavior.Confidence)
					if err_conf == nil {

						behavior.Confidence = confidence
						artifact_ids, has_artifacts, err_artifacts := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")

						if err_artifacts == nil {

							if has_artifacts == true {

								behavior.ArtifactIDs = artifact_ids

							}

						} else {
							return err_artifacts

						}

						ttp_ids, has_ttps, err_ttps := tool.parseIdentifiers(arguments, "ttp_ids", "ttp")

						if err_ttps == nil {

							if has_ttps == true {

								behavior.TTPIDs = ttp_ids

							}

						} else {
							return err_ttps

						}
						err_first := tool.checkArtifactReferences(sample, behavior.ArtifactIDs)
						if err_first == nil {

							err_second := tool.checkTTPReferences(sample, behavior.TTPIDs)
							if err_second == nil {

								behavior.UpdatedAt = schemas.NewDatetime()
								if behavior.Validate() == true {

									sample.Analysis.Behaviors[index] = behavior
									return tool.persistSample(&sample)

								} else {
									return fmt.Errorf("samples.UpdateBehavior: Behavior is invalid.")
								}

							} else {
								return err_second
							}

						} else {
							return err_first
						}

					} else {
						return err_conf
					}

				} else {
					return fmt.Errorf("samples.UpdateBehavior: Unknown behavior identifier \"%s\".", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("samples.UpdateBehavior: Behavior \"%s\" updated.", id), nil
		} else {
			return "", fmt.Errorf("samples.UpdateBehavior: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.UpdateBehavior: Invalid parameter \"id\".")
	}

}

func (tool *Samples) AddIOC(sample_id string, arguments utils_chat.Arguments) (string, error) {

	type_value, has_type := arguments.String("type")
	value, has_value := arguments.String("value")
	if has_type == true && has_value == true && strings.TrimSpace(value) != "" {

		ioc_type := types.SampleIOCType(strings.ToLower(strings.TrimSpace(type_value)))
		if ioc_type.IsValid() == true {

			confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
			if err0 == nil {

				context, _ := arguments.String("context")
				tags, _, err1 := tool.parseTags(arguments, "tags")
				if err1 == nil {

					artifact_ids, _, err2 := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")
					if err2 == nil {

						result_id := ""

						err3 := tool.store.WithLock(func() error {

							sample, err := tool.store.ReadSample(sample_id)
							if err == nil {
								if len(sample.Analysis.IOCs) < samplesMaxIOCs {

									err_refs := tool.checkArtifactReferences(sample, artifact_ids)
									if err_refs == nil {

										now := schemas.NewDatetime()
										ioc := types.SampleIOC{
											ID:          utils_samples.NewSampleIOCID(),
											Type:        ioc_type,
											Value:       tool.limitText(value, samplesMaxValue),
											Context:     tool.limitText(context, samplesMaxText),
											Confidence:  confidence,
											Tags:        tags,
											ArtifactIDs: artifact_ids,
											CreatedAt:   now,
											UpdatedAt:   now,
										}
										if ioc.Validate() == true {

											sample.Analysis.IOCs = append(sample.Analysis.IOCs, ioc)
											err_persist := tool.persistSample(&sample)

											if err_persist == nil {

												result_id = ioc.ID
												return nil

											} else {
												return err_persist
											}

										} else {
											return fmt.Errorf("samples.AddIOC: IOC is invalid.")
										}

									} else {
										return err_refs
									}

								} else {
									return fmt.Errorf("samples.AddIOC: Sample \"%s\" already has %d IOCs.", sample.ID, samplesMaxIOCs)
								}
							} else {
								return err
							}

						})

						if err3 == nil {
							return fmt.Sprintf("samples.AddIOC: IOC \"%s\" added to sample \"%s\".", result_id, sample_id), nil
						} else {
							return "", fmt.Errorf("samples.AddIOC: %s", err3.Error())
						}

					} else {
						return "", fmt.Errorf("samples.AddIOC: %s", err2.Error())
					}

				} else {
					return "", fmt.Errorf("samples.AddIOC: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddIOC: %s", err0.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddIOC: Invalid parameter \"type\".")
		}

	} else {
		return "", fmt.Errorf("samples.AddIOC: Invalid parameters \"type\" and \"value\".")
	}

}

func (tool *Samples) UpdateIOC(sample_id string, id string, arguments utils_chat.Arguments) (string, error) {
	if types.IsSampleIOCID(id) == true {

		err0 := tool.store.WithLock(func() error {

			sample, err := tool.store.ReadSample(sample_id)
			if err == nil {

				index := -1

				for position := range sample.Analysis.IOCs {

					if sample.Analysis.IOCs[position].ID == id {

						index = position
						break

					}

				}
				if index >= 0 {

					ioc := sample.Analysis.IOCs[index]

					if value, ok := arguments.String("type"); ok == true {

						ioc.Type = types.SampleIOCType(strings.ToLower(strings.TrimSpace(value)))

						if ioc.Type.IsValid() == false {
							return fmt.Errorf("samples.UpdateIOC: Invalid parameter \"type\".")
						}

					}

					if value, ok := arguments.String("value"); ok == true {
						if strings.TrimSpace(value) != "" {

							ioc.Value = tool.limitText(value, samplesMaxValue)
						} else {
							return fmt.Errorf("samples.UpdateIOC: Invalid parameter \"value\".")
						}

					}

					if value, ok := arguments.String("context"); ok == true {
						ioc.Context = tool.limitText(value, samplesMaxText)
					}

					confidence, err_conf := tool.parseConfidence(arguments, ioc.Confidence)
					if err_conf == nil {

						ioc.Confidence = confidence
						tags, has_tags, err_tags := tool.parseTags(arguments, "tags")

						if err_tags == nil {

							if has_tags == true {

								ioc.Tags = tags

							}

						} else {
							return err_tags

						}

						artifact_ids, has_artifacts, err_artifacts := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")

						if err_artifacts == nil {

							if has_artifacts == true {

								ioc.ArtifactIDs = artifact_ids

							}

						} else {
							return err_artifacts

						}
						err_refs := tool.checkArtifactReferences(sample, ioc.ArtifactIDs)
						if err_refs == nil {

							ioc.UpdatedAt = schemas.NewDatetime()
							if ioc.Validate() == true {

								sample.Analysis.IOCs[index] = ioc
								return tool.persistSample(&sample)

							} else {
								return fmt.Errorf("samples.UpdateIOC: IOC is invalid.")
							}

						} else {
							return err_refs
						}

					} else {
						return err_conf
					}

				} else {
					return fmt.Errorf("samples.UpdateIOC: Unknown IOC identifier \"%s\".", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("samples.UpdateIOC: IOC \"%s\" updated.", id), nil
		} else {
			return "", fmt.Errorf("samples.UpdateIOC: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.UpdateIOC: Invalid parameter \"id\".")
	}

}

func (tool *Samples) AddTTP(sample_id string, arguments utils_chat.Arguments) (string, error) {

	technique_value, has_technique := arguments.String("technique_id")
	if has_technique == true {

		technique_id := strings.ToUpper(strings.TrimSpace(technique_value))
		if types.IsAttackTechniqueID(technique_id) == true {

			confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
			if err0 == nil {

				name, _ := arguments.String("name")
				description, _ := arguments.String("description")

				artifact_ids, _, err1 := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")
				if err1 == nil {

					behavior_ids, _, err2 := tool.parseIdentifiers(arguments, "behavior_ids", "behavior")
					if err2 == nil {

						result_id := ""

						err3 := tool.store.WithLock(func() error {

							sample, err := tool.store.ReadSample(sample_id)
							if err == nil {
								if len(sample.Analysis.TTPs) < samplesMaxTTPs {

									err_first := tool.checkArtifactReferences(sample, artifact_ids)
									if err_first == nil {

										err_second := tool.checkBehaviorReferences(sample, behavior_ids)
										if err_second == nil {

											now := schemas.NewDatetime()
											ttp := types.SampleTTP{
												ID:          utils_samples.NewSampleTTPID(),
												TechniqueID: technique_id,
												Name:        tool.limitText(name, samplesMaxTitle),
												Description: tool.limitText(description, samplesMaxText),
												Confidence:  confidence,
												ArtifactIDs: artifact_ids,
												BehaviorIDs: behavior_ids,
												CreatedAt:   now,
												UpdatedAt:   now,
											}
											if ttp.Validate() == true {

												sample.Analysis.TTPs = append(sample.Analysis.TTPs, ttp)
												err_persist := tool.persistSample(&sample)

												if err_persist == nil {

													result_id = ttp.ID
													return nil

												} else {
													return err_persist
												}

											} else {
												return fmt.Errorf("samples.AddTTP: TTP is invalid.")
											}

										} else {
											return err_second
										}

									} else {
										return err_first
									}

								} else {
									return fmt.Errorf("samples.AddTTP: Sample \"%s\" already has %d TTPs.", sample.ID, samplesMaxTTPs)
								}
							} else {
								return err
							}

						})

						if err3 == nil {
							return fmt.Sprintf("samples.AddTTP: TTP \"%s\" added to sample \"%s\".", result_id, sample_id), nil
						} else {
							return "", fmt.Errorf("samples.AddTTP: %s", err3.Error())
						}

					} else {
						return "", fmt.Errorf("samples.AddTTP: %s", err2.Error())
					}

				} else {
					return "", fmt.Errorf("samples.AddTTP: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddTTP: %s", err0.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddTTP: Invalid parameter \"technique_id\".")
		}

	} else {
		return "", fmt.Errorf("samples.AddTTP: Invalid parameter \"technique_id\".")
	}

}

func (tool *Samples) UpdateTTP(sample_id string, id string, arguments utils_chat.Arguments) (string, error) {
	if types.IsSampleTTPID(id) == true {

		err0 := tool.store.WithLock(func() error {

			sample, err := tool.store.ReadSample(sample_id)
			if err == nil {

				index := -1

				for position := range sample.Analysis.TTPs {

					if sample.Analysis.TTPs[position].ID == id {

						index = position
						break

					}

				}
				if index >= 0 {

					ttp := sample.Analysis.TTPs[index]

					if value, ok := arguments.String("technique_id"); ok == true {

						ttp.TechniqueID = strings.ToUpper(strings.TrimSpace(value))

						if types.IsAttackTechniqueID(ttp.TechniqueID) == false {
							return fmt.Errorf("samples.UpdateTTP: Invalid parameter \"technique_id\".")
						}

					}

					if value, ok := arguments.String("name"); ok == true {
						ttp.Name = tool.limitText(value, samplesMaxTitle)
					}

					if value, ok := arguments.String("description"); ok == true {
						ttp.Description = tool.limitText(value, samplesMaxText)
					}

					confidence, err_conf := tool.parseConfidence(arguments, ttp.Confidence)
					if err_conf == nil {

						ttp.Confidence = confidence
						artifact_ids, has_artifacts, err_artifacts := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")

						if err_artifacts == nil {

							if has_artifacts == true {

								ttp.ArtifactIDs = artifact_ids

							}

						} else {
							return err_artifacts

						}

						behavior_ids, has_behaviors, err_behaviors := tool.parseIdentifiers(arguments, "behavior_ids", "behavior")

						if err_behaviors == nil {

							if has_behaviors == true {

								ttp.BehaviorIDs = behavior_ids

							}

						} else {
							return err_behaviors

						}
						err_first := tool.checkArtifactReferences(sample, ttp.ArtifactIDs)
						if err_first == nil {

							err_second := tool.checkBehaviorReferences(sample, ttp.BehaviorIDs)
							if err_second == nil {

								ttp.UpdatedAt = schemas.NewDatetime()
								if ttp.Validate() == true {

									sample.Analysis.TTPs[index] = ttp
									return tool.persistSample(&sample)

								} else {
									return fmt.Errorf("samples.UpdateTTP: TTP is invalid.")
								}

							} else {
								return err_second
							}

						} else {
							return err_first
						}

					} else {
						return err_conf
					}

				} else {
					return fmt.Errorf("samples.UpdateTTP: Unknown TTP identifier \"%s\".", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("samples.UpdateTTP: TTP \"%s\" updated.", id), nil
		} else {
			return "", fmt.Errorf("samples.UpdateTTP: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.UpdateTTP: Invalid parameter \"id\".")
	}

}

func (tool *Samples) AddConfiguration(sample_id string, arguments utils_chat.Arguments) (string, error) {

	category_value, has_category := arguments.String("category")
	name, has_name := arguments.String("name")
	if has_category == true && has_name == true && strings.TrimSpace(name) != "" {

		category := types.SampleConfigurationCategory(strings.ToLower(strings.TrimSpace(category_value)))
		if category.IsValid() == true {

			confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
			if err0 == nil {

				description, _ := arguments.String("description")
				fields, _, err1 := tool.parseFields(arguments)
				if err1 == nil {

					artifact_ids, _, err2 := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")
					if err2 == nil {

						result_id := ""

						err3 := tool.store.WithLock(func() error {

							sample, err := tool.store.ReadSample(sample_id)
							if err == nil {
								if len(sample.Analysis.Configurations) < samplesMaxConfigurations {

									err_refs := tool.checkArtifactReferences(sample, artifact_ids)
									if err_refs == nil {

										now := schemas.NewDatetime()
										configuration := types.SampleConfiguration{
											ID:          utils_samples.NewSampleConfigurationID(),
											Category:    category,
											Name:        tool.limitText(name, samplesMaxTitle),
											Description: tool.limitText(description, samplesMaxText),
											Fields:      fields,
											Confidence:  confidence,
											ArtifactIDs: artifact_ids,
											CreatedAt:   now,
											UpdatedAt:   now,
										}
										if configuration.Validate() == true {

											sample.Analysis.Configurations = append(sample.Analysis.Configurations, configuration)
											err_persist := tool.persistSample(&sample)

											if err_persist == nil {

												result_id = configuration.ID
												return nil

											} else {
												return err_persist
											}

										} else {
											return fmt.Errorf("samples.AddConfiguration: Configuration entry is invalid.")
										}

									} else {
										return err_refs
									}

								} else {
									return fmt.Errorf("samples.AddConfiguration: Sample \"%s\" already has %d configuration entries.", sample.ID, samplesMaxConfigurations)
								}
							} else {
								return err
							}

						})

						if err3 == nil {
							return fmt.Sprintf("samples.AddConfiguration: Configuration \"%s\" added to sample \"%s\".", result_id, sample_id), nil
						} else {
							return "", fmt.Errorf("samples.AddConfiguration: %s", err3.Error())
						}

					} else {
						return "", fmt.Errorf("samples.AddConfiguration: %s", err2.Error())
					}

				} else {
					return "", fmt.Errorf("samples.AddConfiguration: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddConfiguration: %s", err0.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddConfiguration: Invalid parameter \"category\".")
		}

	} else {
		return "", fmt.Errorf("samples.AddConfiguration: Invalid parameters \"category\" and \"name\".")
	}

}

func (tool *Samples) UpdateConfiguration(sample_id string, id string, arguments utils_chat.Arguments) (string, error) {
	if types.IsSampleConfigurationID(id) == true {

		err0 := tool.store.WithLock(func() error {

			sample, err := tool.store.ReadSample(sample_id)
			if err == nil {

				index := -1

				for position := range sample.Analysis.Configurations {

					if sample.Analysis.Configurations[position].ID == id {

						index = position
						break

					}

				}
				if index >= 0 {

					configuration := sample.Analysis.Configurations[index]

					if value, ok := arguments.String("category"); ok == true {

						configuration.Category = types.SampleConfigurationCategory(strings.ToLower(strings.TrimSpace(value)))

						if configuration.Category.IsValid() == false {
							return fmt.Errorf("samples.UpdateConfiguration: Invalid parameter \"category\".")
						}

					}

					if value, ok := arguments.String("name"); ok == true {
						if strings.TrimSpace(value) != "" {

							configuration.Name = tool.limitText(value, samplesMaxTitle)
						} else {
							return fmt.Errorf("samples.UpdateConfiguration: Invalid parameter \"name\".")
						}

					}

					if value, ok := arguments.String("description"); ok == true {
						configuration.Description = tool.limitText(value, samplesMaxText)
					}

					fields, has_fields, err_fields := tool.parseFields(arguments)

					if err_fields == nil {

						if has_fields == true {

							configuration.Fields = fields

						}

					} else {
						return err_fields

					}

					confidence, err_conf := tool.parseConfidence(arguments, configuration.Confidence)
					if err_conf == nil {

						configuration.Confidence = confidence
						artifact_ids, has_artifacts, err_artifacts := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")

						if err_artifacts == nil {

							if has_artifacts == true {

								configuration.ArtifactIDs = artifact_ids

							}

						} else {
							return err_artifacts

						}
						err_refs := tool.checkArtifactReferences(sample, configuration.ArtifactIDs)
						if err_refs == nil {

							configuration.UpdatedAt = schemas.NewDatetime()
							if configuration.Validate() == true {

								sample.Analysis.Configurations[index] = configuration
								return tool.persistSample(&sample)

							} else {
								return fmt.Errorf("samples.UpdateConfiguration: Configuration entry is invalid.")
							}

						} else {
							return err_refs
						}

					} else {
						return err_conf
					}

				} else {
					return fmt.Errorf("samples.UpdateConfiguration: Unknown configuration identifier \"%s\".", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("samples.UpdateConfiguration: Configuration \"%s\" updated.", id), nil
		} else {
			return "", fmt.Errorf("samples.UpdateConfiguration: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.UpdateConfiguration: Invalid parameter \"id\".")
	}

}

func (tool *Samples) AddExploit(sample_id string, arguments utils_chat.Arguments) (string, error) {

	kind_value, has_kind := arguments.String("kind")
	title, has_title := arguments.String("title")
	if has_kind == true && has_title == true && strings.TrimSpace(title) != "" {

		kind := types.SampleExploitKind(strings.ToLower(strings.TrimSpace(kind_value)))
		if kind.IsValid() == true {

			confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
			if err0 == nil {

				description, _ := arguments.String("description")
				trigger, _ := arguments.String("trigger")
				preconditions, _ := arguments.String("preconditions")
				primitive_class, _ := arguments.String("primitive_class")

				artifact_ids, _, err1 := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")
				if err1 == nil {

					behavior_ids, _, err2 := tool.parseIdentifiers(arguments, "behavior_ids", "behavior")
					if err2 == nil {

						result_id := ""

						err3 := tool.store.WithLock(func() error {

							sample, err := tool.store.ReadSample(sample_id)
							if err == nil {
								if len(sample.Analysis.Exploits) < samplesMaxExploits {

									err_first := tool.checkArtifactReferences(sample, artifact_ids)
									if err_first == nil {

										err_second := tool.checkBehaviorReferences(sample, behavior_ids)
										if err_second == nil {

											now := schemas.NewDatetime()
											exploit := types.SampleExploit{
												ID:             utils_samples.NewSampleExploitID(),
												Kind:           kind,
												Title:          tool.limitText(title, samplesMaxTitle),
												Description:    tool.limitText(description, samplesMaxText),
												Trigger:        tool.limitText(trigger, samplesMaxText),
												Preconditions:  tool.limitText(preconditions, samplesMaxText),
												PrimitiveClass: tool.limitText(primitive_class, samplesMaxTitle),
												Confidence:     confidence,
												ArtifactIDs:    artifact_ids,
												BehaviorIDs:    behavior_ids,
												CreatedAt:      now,
												UpdatedAt:      now,
											}
											if exploit.Validate() == true {

												sample.Analysis.Exploits = append(sample.Analysis.Exploits, exploit)
												err_persist := tool.persistSample(&sample)

												if err_persist == nil {

													result_id = exploit.ID
													return nil

												} else {
													return err_persist
												}

											} else {
												return fmt.Errorf("samples.AddExploit: Exploit entry is invalid.")
											}

										} else {
											return err_second
										}

									} else {
										return err_first
									}

								} else {
									return fmt.Errorf("samples.AddExploit: Sample \"%s\" already has %d exploit entries.", sample.ID, samplesMaxExploits)
								}
							} else {
								return err
							}

						})

						if err3 == nil {
							return fmt.Sprintf("samples.AddExploit: Exploit \"%s\" added to sample \"%s\".", result_id, sample_id), nil
						} else {
							return "", fmt.Errorf("samples.AddExploit: %s", err3.Error())
						}

					} else {
						return "", fmt.Errorf("samples.AddExploit: %s", err2.Error())
					}

				} else {
					return "", fmt.Errorf("samples.AddExploit: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddExploit: %s", err0.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddExploit: Invalid parameter \"kind\".")
		}

	} else {
		return "", fmt.Errorf("samples.AddExploit: Invalid parameters \"kind\" and \"title\".")
	}

}

func (tool *Samples) UpdateExploit(sample_id string, id string, arguments utils_chat.Arguments) (string, error) {
	if types.IsSampleExploitID(id) == true {

		err0 := tool.store.WithLock(func() error {

			sample, err := tool.store.ReadSample(sample_id)
			if err == nil {

				index := -1

				for position := range sample.Analysis.Exploits {

					if sample.Analysis.Exploits[position].ID == id {

						index = position
						break

					}

				}
				if index >= 0 {

					exploit := sample.Analysis.Exploits[index]

					if value, ok := arguments.String("kind"); ok == true {

						exploit.Kind = types.SampleExploitKind(strings.ToLower(strings.TrimSpace(value)))

						if exploit.Kind.IsValid() == false {
							return fmt.Errorf("samples.UpdateExploit: Invalid parameter \"kind\".")
						}

					}

					if value, ok := arguments.String("title"); ok == true {
						if strings.TrimSpace(value) != "" {

							exploit.Title = tool.limitText(value, samplesMaxTitle)
						} else {
							return fmt.Errorf("samples.UpdateExploit: Invalid parameter \"title\".")
						}

					}

					if value, ok := arguments.String("description"); ok == true {
						exploit.Description = tool.limitText(value, samplesMaxText)
					}

					if value, ok := arguments.String("trigger"); ok == true {
						exploit.Trigger = tool.limitText(value, samplesMaxText)
					}

					if value, ok := arguments.String("preconditions"); ok == true {
						exploit.Preconditions = tool.limitText(value, samplesMaxText)
					}

					if value, ok := arguments.String("primitive_class"); ok == true {
						exploit.PrimitiveClass = tool.limitText(value, samplesMaxTitle)
					}

					confidence, err_conf := tool.parseConfidence(arguments, exploit.Confidence)
					if err_conf == nil {

						exploit.Confidence = confidence
						artifact_ids, has_artifacts, err_artifacts := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")

						if err_artifacts == nil {

							if has_artifacts == true {

								exploit.ArtifactIDs = artifact_ids

							}

						} else {
							return err_artifacts

						}

						behavior_ids, has_behaviors, err_behaviors := tool.parseIdentifiers(arguments, "behavior_ids", "behavior")

						if err_behaviors == nil {

							if has_behaviors == true {

								exploit.BehaviorIDs = behavior_ids

							}

						} else {
							return err_behaviors

						}
						err_first := tool.checkArtifactReferences(sample, exploit.ArtifactIDs)
						if err_first == nil {

							err_second := tool.checkBehaviorReferences(sample, exploit.BehaviorIDs)
							if err_second == nil {

								exploit.UpdatedAt = schemas.NewDatetime()
								if exploit.Validate() == true {

									sample.Analysis.Exploits[index] = exploit
									return tool.persistSample(&sample)

								} else {
									return fmt.Errorf("samples.UpdateExploit: Exploit entry is invalid.")
								}

							} else {
								return err_second
							}

						} else {
							return err_first
						}

					} else {
						return err_conf
					}

				} else {
					return fmt.Errorf("samples.UpdateExploit: Unknown exploit identifier \"%s\".", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("samples.UpdateExploit: Exploit \"%s\" updated.", id), nil
		} else {
			return "", fmt.Errorf("samples.UpdateExploit: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.UpdateExploit: Invalid parameter \"id\".")
	}

}

func (tool *Samples) AddDetection(sample_id string, arguments utils_chat.Arguments) (string, error) {

	format_value, has_format := arguments.String("format")
	title, has_title := arguments.String("title")
	artifact_id, has_artifact := arguments.String("artifact_id")
	if has_format == true && has_title == true && strings.TrimSpace(title) != "" && has_artifact == true {

		format := types.SampleDetectionFormat(strings.ToLower(strings.TrimSpace(format_value)))
		if format.IsValid() == true {

			confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
			if err0 == nil {

				description, _ := arguments.String("description")
				artifact_id = strings.TrimSpace(artifact_id)

				result_id := ""

				err1 := tool.store.WithLock(func() error {

					sample, err := tool.store.ReadSample(sample_id)
					if err == nil {
						if len(sample.Analysis.Detections) < samplesMaxDetections {

							err_refs := tool.checkDetectionArtifact(sample, artifact_id, format)
							if err_refs == nil {

								now := schemas.NewDatetime()
								detection := types.SampleDetection{
									ID:          utils_samples.NewSampleDetectionID(),
									Format:      format,
									Title:       tool.limitText(title, samplesMaxTitle),
									Description: tool.limitText(description, samplesMaxText),
									ArtifactID:  artifact_id,
									Confidence:  confidence,
									CreatedAt:   now,
									UpdatedAt:   now,
								}
								if detection.Validate() == true {

									sample.Analysis.Detections = append(sample.Analysis.Detections, detection)
									err_persist := tool.persistSample(&sample)

									if err_persist == nil {

										result_id = detection.ID
										return nil

									} else {
										return err_persist
									}

								} else {
									return fmt.Errorf("samples.AddDetection: Detection entry is invalid.")
								}

							} else {
								return err_refs
							}

						} else {
							return fmt.Errorf("samples.AddDetection: Sample \"%s\" already has %d detections.", sample.ID, samplesMaxDetections)
						}
					} else {
						return err
					}

				})

				if err1 == nil {
					return fmt.Sprintf("samples.AddDetection: Detection \"%s\" added to sample \"%s\".", result_id, sample_id), nil
				} else {
					return "", fmt.Errorf("samples.AddDetection: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddDetection: %s", err0.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddDetection: Invalid parameter \"format\".")
		}

	} else {
		return "", fmt.Errorf("samples.AddDetection: Invalid parameters \"format\", \"title\" and \"artifact_id\".")
	}

}

func (tool *Samples) UpdateDetection(sample_id string, id string, arguments utils_chat.Arguments) (string, error) {
	if types.IsSampleDetectionID(id) == true {

		err0 := tool.store.WithLock(func() error {

			sample, err := tool.store.ReadSample(sample_id)
			if err == nil {

				index := -1

				for position := range sample.Analysis.Detections {

					if sample.Analysis.Detections[position].ID == id {

						index = position
						break

					}

				}
				if index >= 0 {

					detection := sample.Analysis.Detections[index]

					if value, ok := arguments.String("format"); ok == true {

						detection.Format = types.SampleDetectionFormat(strings.ToLower(strings.TrimSpace(value)))

						if detection.Format.IsValid() == false {
							return fmt.Errorf("samples.UpdateDetection: Invalid parameter \"format\".")
						}

					}

					if value, ok := arguments.String("title"); ok == true {
						if strings.TrimSpace(value) != "" {

							detection.Title = tool.limitText(value, samplesMaxTitle)
						} else {
							return fmt.Errorf("samples.UpdateDetection: Invalid parameter \"title\".")
						}

					}

					if value, ok := arguments.String("description"); ok == true {
						detection.Description = tool.limitText(value, samplesMaxText)
					}

					if value, ok := arguments.String("artifact_id"); ok == true {
						detection.ArtifactID = strings.TrimSpace(value)
					}

					confidence, err_conf := tool.parseConfidence(arguments, detection.Confidence)
					if err_conf == nil {

						detection.Confidence = confidence
						err_refs := tool.checkDetectionArtifact(sample, detection.ArtifactID, detection.Format)
						if err_refs == nil {

							detection.UpdatedAt = schemas.NewDatetime()
							if detection.Validate() == true {

								sample.Analysis.Detections[index] = detection
								return tool.persistSample(&sample)

							} else {
								return fmt.Errorf("samples.UpdateDetection: Detection entry is invalid.")
							}

						} else {
							return err_refs
						}

					} else {
						return err_conf
					}

				} else {
					return fmt.Errorf("samples.UpdateDetection: Unknown detection identifier \"%s\".", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("samples.UpdateDetection: Detection \"%s\" updated.", id), nil
		} else {
			return "", fmt.Errorf("samples.UpdateDetection: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.UpdateDetection: Invalid parameter \"id\".")
	}

}

func (tool *Samples) AddLimitation(sample_id string, arguments utils_chat.Arguments) (string, error) {

	description, has_description := arguments.String("description")
	if has_description == true && strings.TrimSpace(description) != "" {

		confidence, err0 := tool.parseConfidence(arguments, types.ConfidenceInferred)
		if err0 == nil {

			impact, _ := arguments.String("impact")
			artifact_ids, _, err1 := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")
			if err1 == nil {

				result_id := ""

				err2 := tool.store.WithLock(func() error {

					sample, err := tool.store.ReadSample(sample_id)
					if err == nil {
						if len(sample.Analysis.Limitations) < samplesMaxLimitations {

							err_refs := tool.checkArtifactReferences(sample, artifact_ids)
							if err_refs == nil {

								now := schemas.NewDatetime()
								limitation := types.SampleLimitation{
									ID:          utils_samples.NewSampleLimitationID(),
									Description: tool.limitText(description, samplesMaxText),
									Impact:      tool.limitText(impact, samplesMaxText),
									Confidence:  confidence,
									ArtifactIDs: artifact_ids,
									CreatedAt:   now,
									UpdatedAt:   now,
								}
								if limitation.Validate() == true {

									sample.Analysis.Limitations = append(sample.Analysis.Limitations, limitation)
									err_persist := tool.persistSample(&sample)

									if err_persist == nil {

										result_id = limitation.ID
										return nil

									} else {
										return err_persist
									}

								} else {
									return fmt.Errorf("samples.AddLimitation: Limitation entry is invalid.")
								}

							} else {
								return err_refs
							}

						} else {
							return fmt.Errorf("samples.AddLimitation: Sample \"%s\" already has %d limitations.", sample.ID, samplesMaxLimitations)
						}
					} else {
						return err
					}

				})

				if err2 == nil {
					return fmt.Sprintf("samples.AddLimitation: Limitation \"%s\" added to sample \"%s\".", result_id, sample_id), nil
				} else {
					return "", fmt.Errorf("samples.AddLimitation: %s", err2.Error())
				}

			} else {
				return "", fmt.Errorf("samples.AddLimitation: %s", err1.Error())
			}

		} else {
			return "", fmt.Errorf("samples.AddLimitation: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.AddLimitation: Invalid parameter \"description\".")
	}

}

func (tool *Samples) UpdateLimitation(sample_id string, id string, arguments utils_chat.Arguments) (string, error) {
	if types.IsSampleLimitationID(id) == true {

		err0 := tool.store.WithLock(func() error {

			sample, err := tool.store.ReadSample(sample_id)
			if err == nil {

				index := -1

				for position := range sample.Analysis.Limitations {

					if sample.Analysis.Limitations[position].ID == id {

						index = position
						break

					}

				}
				if index >= 0 {

					limitation := sample.Analysis.Limitations[index]

					if value, ok := arguments.String("description"); ok == true {
						if strings.TrimSpace(value) != "" {

							limitation.Description = tool.limitText(value, samplesMaxText)
						} else {
							return fmt.Errorf("samples.UpdateLimitation: Invalid parameter \"description\".")
						}

					}

					if value, ok := arguments.String("impact"); ok == true {
						limitation.Impact = tool.limitText(value, samplesMaxText)
					}

					confidence, err_conf := tool.parseConfidence(arguments, limitation.Confidence)
					if err_conf == nil {

						limitation.Confidence = confidence
						artifact_ids, has_artifacts, err_artifacts := tool.parseIdentifiers(arguments, "artifact_ids", "artifact")

						if err_artifacts == nil {

							if has_artifacts == true {

								limitation.ArtifactIDs = artifact_ids

							}

						} else {
							return err_artifacts

						}
						err_refs := tool.checkArtifactReferences(sample, limitation.ArtifactIDs)
						if err_refs == nil {

							limitation.UpdatedAt = schemas.NewDatetime()
							if limitation.Validate() == true {

								sample.Analysis.Limitations[index] = limitation
								return tool.persistSample(&sample)

							} else {
								return fmt.Errorf("samples.UpdateLimitation: Limitation entry is invalid.")
							}

						} else {
							return err_refs
						}

					} else {
						return err_conf
					}

				} else {
					return fmt.Errorf("samples.UpdateLimitation: Unknown limitation identifier \"%s\".", id)
				}

			} else {
				return err
			}

		})

		if err0 == nil {
			return fmt.Sprintf("samples.UpdateLimitation: Limitation \"%s\" updated.", id), nil
		} else {
			return "", fmt.Errorf("samples.UpdateLimitation: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("samples.UpdateLimitation: Invalid parameter \"id\".")
	}

}
