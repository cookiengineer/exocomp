package samples

import "exocomp/schemas"
import "exocomp/types"
import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "crypto/sha256"
import "encoding/hex"
import "encoding/json"
import "fmt"
import "io"
import "os"
import "path/filepath"
import "sort"
import "strings"
import "unicode/utf8"

const maxObjectSize = 128 * 1024 * 1024

type Store struct {
	Playground string
}

func NewStore(playground string) *Store {
	return &Store{
		Playground: playground,
	}
}

func (store *Store) WithLock(fn func() error) error {

	if store.Playground == "" {
		return fmt.Errorf("samples.WithStateLock: Invalid playground.")
	} else {

		resolved, err0 := utils_sandbox.ResolvePath(store.Playground, filepath.Join(".exocomp", "samples", ".lock"))

		if err0 == nil {

			err1 := utils_fs.WithLock(resolved, fn)

			if err1 == nil {
				return nil
			} else {
				return fmt.Errorf("samples.WithStateLock: %s", err1.Error())
			}

		} else {
			return fmt.Errorf("samples.WithStateLock: Cannot resolve lock path.")
		}

	}

}

func (store *Store) ReadIndex() ([]types.SampleSummary, error) {
	if store.Playground != "" {

		resolved, err0 := utils_sandbox.ResolvePath(store.Playground, filepath.Join(".exocomp", "samples", "index.json"))

		if err0 == nil {

			buffer, err1 := os.ReadFile(resolved)

			if err1 == nil {

				summaries := make([]types.SampleSummary, 0)
				err2 := json.Unmarshal(buffer, &summaries)

				if err2 == nil {
					return summaries, nil
				} else {
					return nil, fmt.Errorf("samples.ReadIndex: Cannot parse samples index.")
				}

			} else if os.IsNotExist(err1) == true {
				return make([]types.SampleSummary, 0), nil
			} else {
				return nil, fmt.Errorf("samples.ReadIndex: Cannot read samples index.")
			}

		} else {
			return nil, fmt.Errorf("samples.ReadIndex: Cannot resolve samples index.")
		}

	} else {
		return nil, fmt.Errorf("samples.ReadIndex: Invalid playground.")
	}

}

func (store *Store) WriteIndex(summaries []types.SampleSummary) error {
	if store.Playground != "" {

		sorted := append([]types.SampleSummary{}, summaries...)

		sort.Slice(sorted, func(a int, b int) bool {

			if sorted[a].UpdatedAt.Equal(sorted[b].UpdatedAt.Time) == false {
				return sorted[a].UpdatedAt.After(sorted[b].UpdatedAt.Time)
			} else {
				return sorted[a].ID < sorted[b].ID
			}

		})

		buffer, err0 := json.MarshalIndent(sorted, "", "\t")

		if err0 == nil {

			resolved, err1 := utils_sandbox.ResolvePath(store.Playground, filepath.Join(".exocomp", "samples", "index.json"))

			if err1 == nil {

				err2 := utils_fs.WriteFileAtomic(resolved, buffer, 0600)

				if err2 == nil {
					return nil
				} else {
					return fmt.Errorf("samples.WriteIndex: Cannot persist samples index.")
				}

			} else {
				return fmt.Errorf("samples.WriteIndex: Cannot resolve samples index.")
			}

		} else {
			return fmt.Errorf("samples.WriteIndex: Cannot serialize samples index.")
		}

	} else {
		return fmt.Errorf("samples.WriteIndex: Invalid playground.")
	}

}

func (store *Store) ReadSample(id string) (types.Sample, error) {
	if types.IsSampleID(id) == true {

		resolved, err0 := utils_sandbox.ResolvePath(store.Playground, filepath.Join(".exocomp", "samples", id, "sample.json"))

		if err0 == nil {

			buffer, err1 := os.ReadFile(resolved)

			if err1 == nil {

				sample := types.Sample{}
				err2 := json.Unmarshal(buffer, &sample)

				if err2 == nil {

					if sample.Validate() == true {
						return sample, nil
					} else {
						return types.Sample{}, fmt.Errorf("samples.ReadSample: Sample \"%s\" is invalid.", id)
					}

				} else {
					return types.Sample{}, fmt.Errorf("samples.ReadSample: Cannot parse sample \"%s\".", id)
				}

			} else if os.IsNotExist(err1) == true {
				return types.Sample{}, fmt.Errorf("samples.ReadSample: Sample \"%s\" does not exist.", id)
			} else {
				return types.Sample{}, fmt.Errorf("samples.ReadSample: Cannot read sample \"%s\".", id)
			}

		} else {
			return types.Sample{}, fmt.Errorf("samples.ReadSample: Cannot resolve sample \"%s\".", id)
		}

	} else {
		return types.Sample{}, fmt.Errorf("samples.ReadSample: Invalid sample ID \"%s\".", id)
	}

}

func (store *Store) WriteSample(sample types.Sample) error {

	if sample.Validate() == false {
		return fmt.Errorf("samples.WriteSample: Sample \"%s\" is invalid.", sample.ID)
	} else {

		resolved, err0 := utils_sandbox.ResolvePath(store.Playground, filepath.Join(".exocomp", "samples", sample.ID, "sample.json"))

		if err0 == nil {

			buffer, err1 := json.MarshalIndent(sample, "", "\t")

			if err1 == nil {

				err2 := utils_fs.WriteFileAtomic(resolved, buffer, 0600)

				if err2 == nil {
					return nil
				} else {
					return fmt.Errorf("samples.WriteSample: Cannot persist sample \"%s\".", sample.ID)
				}

			} else {
				return fmt.Errorf("samples.WriteSample: Cannot serialize sample \"%s\".", sample.ID)
			}

		} else {
			return fmt.Errorf("samples.WriteSample: Cannot resolve sample \"%s\".", sample.ID)
		}

	}

}

func (store *Store) ImportFile(source string) (string, int64, error) {

	stat, err0 := os.Stat(source)

	if err0 == nil && stat.Mode().IsRegular() == true {
		if stat.Size() <= maxObjectSize {

			source_file, err1 := os.Open(source)

			if err1 == nil {

				defer source_file.Close()

				objects_dir, err2 := utils_sandbox.ResolvePath(store.Playground, filepath.Join(".exocomp", "samples", "objects"))

				if err2 == nil && os.MkdirAll(objects_dir, 0755) == nil {

					temp_file, err3 := os.CreateTemp(objects_dir, ".import-*")

					if err3 == nil {

						hasher := sha256.New()
						written, err4 := io.Copy(io.MultiWriter(temp_file, hasher), source_file)

						if err4 == nil && written <= maxObjectSize {

							err5 := temp_file.Sync()
							close_err := temp_file.Close()

							if err5 == nil && close_err == nil {

								sha256_value := hex.EncodeToString(hasher.Sum(nil))
								target := filepath.Join(objects_dir, sha256_value)

								if target_stat, err6 := os.Stat(target); err6 == nil {

									os.Remove(temp_file.Name())

									if target_stat.Size() == written {
										return sha256_value, written, nil
									} else {
										return "", 0, fmt.Errorf("samples.ImportFile: Stored object does not match imported size.")
									}

								} else {

									rename_err := os.Rename(temp_file.Name(), target)

									if rename_err == nil {
										return sha256_value, written, nil
									} else {

										os.Remove(temp_file.Name())
										return "", 0, fmt.Errorf("samples.ImportFile: Cannot persist imported sample.")

									}

								}

							} else {

								temp_file.Close()
								os.Remove(temp_file.Name())
								return "", 0, fmt.Errorf("samples.ImportFile: Cannot persist imported sample.")

							}

						} else {

							temp_file.Close()
							os.Remove(temp_file.Name())

							if err4 == nil {
								return "", 0, fmt.Errorf("samples.ImportFile: Sample exceeds the 128 MiB limit.")
							} else {
								return "", 0, fmt.Errorf("samples.ImportFile: Cannot read source sample.")
							}

						}

					} else {
						return "", 0, fmt.Errorf("samples.ImportFile: Cannot create object file.")
					}

				} else {
					return "", 0, fmt.Errorf("samples.ImportFile: Cannot resolve object store.")
				}

			} else {
				return "", 0, fmt.Errorf("samples.ImportFile: Cannot read source sample.")
			}

		} else {
			return "", 0, fmt.Errorf("samples.ImportFile: Sample exceeds the 128 MiB limit.")
		}

	} else if err0 != nil {
		return "", 0, fmt.Errorf("samples.ImportFile: Sample does not exist.")
	} else {
		return "", 0, fmt.Errorf("samples.ImportFile: Sample is not a regular file.")
	}

}

func (store *Store) objectPath(sha256_value string) (string, error) {
	if len(sha256_value) == 64 {

		_, err0 := hex.DecodeString(sha256_value)

		if err0 == nil {

			resolved, err1 := utils_sandbox.ResolvePath(store.Playground, filepath.Join(".exocomp", "samples", "objects", sha256_value))

			if err1 == nil {
				return resolved, nil
			} else {
				return "", fmt.Errorf("samples.ObjectPath: Cannot resolve object path.")
			}

		} else {
			return "", fmt.Errorf("samples.ObjectPath: Invalid SHA-256 value.")
		}

	} else {
		return "", fmt.Errorf("samples.ObjectPath: Invalid SHA-256 value.")
	}

}

func (store *Store) OpenObject(sha256_value string) (*os.File, error) {

	path, err0 := store.objectPath(sha256_value)

	if err0 == nil {

		file, err1 := os.Open(path)

		if err1 == nil {
			return file, nil
		} else if os.IsNotExist(err1) == true {
			return nil, fmt.Errorf("samples.OpenObject: Object \"%s\" does not exist.", sha256_value)
		} else {
			return nil, fmt.Errorf("samples.OpenObject: Cannot read object \"%s\".", sha256_value)
		}

	} else {
		return nil, err0
	}

}

func (store *Store) ReadObject(sha256_value string) ([]byte, error) {

	file, err0 := store.OpenObject(sha256_value)

	if err0 == nil {

		defer file.Close()

		stat, err1 := file.Stat()

		if err1 == nil && stat.Size() <= maxObjectSize {

			buffer, err2 := io.ReadAll(file)

			if err2 == nil {

				sum := sha256.Sum256(buffer)

				if hex.EncodeToString(sum[:]) == sha256_value {
					return buffer, nil
				} else {
					return nil, fmt.Errorf("samples.ReadObject: Stored object failed integrity verification.")
				}

			} else {
				return nil, fmt.Errorf("samples.ReadObject: Cannot read object.")
			}

		} else if err1 != nil {
			return nil, fmt.Errorf("samples.ReadObject: Cannot stat object.")
		} else {
			return nil, fmt.Errorf("samples.ReadObject: Object exceeds the 128 MiB limit.")
		}

	} else {
		return nil, err0
	}

}

func (store *Store) DetectFormat(sha256_value string) string {

	file, err0 := store.OpenObject(sha256_value)

	if err0 == nil {

		defer file.Close()

		buffer := make([]byte, 512)
		count, _ := file.Read(buffer)
		header := buffer[0:count]

		if len(header) >= 2 && header[0] == 'M' && header[1] == 'Z' {
			return "pe"
		} else if len(header) >= 4 && header[0] == 0x7f && header[1] == 'E' && header[2] == 'L' && header[3] == 'F' {
			return "elf"
		} else if len(header) >= 4 && (hex.EncodeToString(header[0:4]) == "feedface" || hex.EncodeToString(header[0:4]) == "cefaedfe" || hex.EncodeToString(header[0:4]) == "feedfacf" || hex.EncodeToString(header[0:4]) == "cffaedfe") {
			return "macho"
		} else if len(header) >= 4 && header[0] == 'P' && header[1] == 'K' && header[2] == 3 && header[3] == 4 {
			return "zip"
		} else if len(header) >= 2 && header[0] == 0x1f && header[1] == 0x8b {
			return "gzip"
		} else if len(header) >= 4 && string(header[0:4]) == "%PDF" {
			return "pdf"
		} else if len(header) > 0 && utf8.Valid(header) == true && strings.ContainsRune(string(header), '\x00') == false {
			return "text"
		} else {
			return "unknown"
		}

	} else {
		return "unknown"
	}

}

func (store *Store) Inspect(artifact types.SampleArtifact) ([]byte, error) {

	file, err0 := store.OpenObject(artifact.SHA256)

	if err0 == nil {

		defer file.Close()

		inspection := &inspector{
			file:     file,
			artifact: artifact,
			warnings: make([]string, 0),
		}

		result, err1 := inspection.inspect()

		if err1 == nil {

			buffer, err2 := json.MarshalIndent(result, "", "\t")

			if err2 == nil {
				return buffer, nil
			} else {
				return nil, fmt.Errorf("samples.Inspect: Cannot serialize inspection result.")
			}

		} else {
			return nil, err1
		}

	} else {
		return nil, fmt.Errorf("samples.Inspect: %s", err0.Error())
	}

}

func (store *Store) Summarize(sample types.Sample) types.SampleSummary {

	return types.SampleSummary{
		ID:             sample.ID,
		SHA256:         sample.SHA256,
		Size:           sample.Size,
		Filename:       sample.Filename,
		Format:         sample.Format,
		Source:         sample.Source,
		Family:         sample.Family,
		Classification: sample.Classification,
		Tags:           append([]string{}, sample.Tags...),
		ArtifactCount:  len(sample.Artifacts),
		BehaviorCount:  len(sample.Analysis.Behaviors),
		IOCCount:       len(sample.Analysis.IOCs),
		TTPCount:       len(sample.Analysis.TTPs),
		DetectionCount: len(sample.Analysis.Detections),
		CreatedAt:      sample.CreatedAt,
		UpdatedAt:      sample.UpdatedAt,
	}

}

func (store *Store) BuildReportMarkdown(sample types.Sample, generated schemas.Datetime) string {

	builder := strings.Builder{}
	builder.WriteString("# Malware Sample Report\n\n")
	builder.WriteString(fmt.Sprintf("Generated: %s\n\n", generated.Format("2006-01-02 15:04:05")))
	builder.WriteString("## Sample\n\n")
	builder.WriteString(fmt.Sprintf("- ID: %s\n", sample.ID))
	builder.WriteString(fmt.Sprintf("- Filename: %s\n", sample.Filename))
	builder.WriteString(fmt.Sprintf("- SHA-256: %s\n", sample.SHA256))
	builder.WriteString(fmt.Sprintf("- Size: %d B\n", sample.Size))
	builder.WriteString(fmt.Sprintf("- Format: %s\n", sample.Format))

	if sample.Source != "" {
		builder.WriteString(fmt.Sprintf("- Source: %s\n", sample.Source))
	}

	if sample.Scope != "" {
		builder.WriteString(fmt.Sprintf("- Scope: %s\n", sample.Scope))
	}

	if sample.Family != "" {
		builder.WriteString(fmt.Sprintf("- Family: %s\n", sample.Family))
	}

	if sample.Classification != "" {
		builder.WriteString(fmt.Sprintf("- Classification: %s\n", sample.Classification))
	}

	if len(sample.Tags) > 0 {
		builder.WriteString(fmt.Sprintf("- Tags: %s\n", strings.Join(sample.Tags, ", ")))
	}

	if len(sample.AssetIDs) > 0 {
		builder.WriteString(fmt.Sprintf("- Assets: %s\n", strings.Join(sample.AssetIDs, ", ")))
	}

	if len(sample.FindingIDs) > 0 {
		builder.WriteString(fmt.Sprintf("- Findings: %s\n", strings.Join(sample.FindingIDs, ", ")))
	}

	builder.WriteString("\n## Summary\n\n")

	if sample.Analysis.Summary != "" {

		builder.WriteString(sample.Analysis.Summary + "\n\n")
		if sample.Analysis.SummaryConfidence != "" {
			builder.WriteString(fmt.Sprintf("Confidence: %s\n\n", sample.Analysis.SummaryConfidence))
		}

	} else {
		builder.WriteString("No summary recorded.\n\n")
	}

	builder.WriteString("## Artifacts\n\n")

	for _, artifact := range sample.Artifacts {

		builder.WriteString(fmt.Sprintf("- %s: %s (%s, %d B, sha256=%s)\n", artifact.ID, artifact.Title, artifact.Kind, artifact.Size, artifact.SHA256))

		if artifact.ParentArtifactID != "" {
			builder.WriteString(fmt.Sprintf("  - Parent: %s\n", artifact.ParentArtifactID))
		}

	}

	builder.WriteString("\n## Behaviors\n\n")

	if len(sample.Analysis.Behaviors) == 0 {
		builder.WriteString("No behaviors recorded.\n")
	}

	for _, behavior := range sample.Analysis.Behaviors {

		builder.WriteString(fmt.Sprintf("- %s [%s] %s (%s)\n", behavior.ID, behavior.Category, behavior.Title, behavior.Confidence))

		if behavior.Description != "" {
			builder.WriteString(fmt.Sprintf("  - Description: %s\n", behavior.Description))
		}

		if behavior.Trigger != "" {
			builder.WriteString(fmt.Sprintf("  - Trigger: %s\n", behavior.Trigger))
		}

		if behavior.Preconditions != "" {
			builder.WriteString(fmt.Sprintf("  - Preconditions: %s\n", behavior.Preconditions))
		}

		if len(behavior.ArtifactIDs) > 0 {
			builder.WriteString(fmt.Sprintf("  - Artifacts: %s\n", strings.Join(behavior.ArtifactIDs, ", ")))
		}

	}

	builder.WriteString("\n## IOCs\n\n")

	if len(sample.Analysis.IOCs) == 0 {
		builder.WriteString("No IOCs recorded.\n")
	}

	for _, ioc := range sample.Analysis.IOCs {

		builder.WriteString(fmt.Sprintf("- %s [%s] %s (%s)\n", ioc.ID, ioc.Type, ioc.Value, ioc.Confidence))

		if ioc.Context != "" {
			builder.WriteString(fmt.Sprintf("  - Context: %s\n", ioc.Context))
		}

		if len(ioc.ArtifactIDs) > 0 {
			builder.WriteString(fmt.Sprintf("  - Artifacts: %s\n", strings.Join(ioc.ArtifactIDs, ", ")))
		}

	}

	builder.WriteString("\n## ATT&CK Techniques\n\n")

	if len(sample.Analysis.TTPs) == 0 {
		builder.WriteString("No ATT&CK techniques recorded.\n")
	}

	for _, ttp := range sample.Analysis.TTPs {

		builder.WriteString(fmt.Sprintf("- %s %s", ttp.ID, ttp.TechniqueID))

		if ttp.Name != "" {
			builder.WriteString(" " + ttp.Name)
		}

		builder.WriteString(fmt.Sprintf(" (%s)\n", ttp.Confidence))

		if ttp.Description != "" {
			builder.WriteString(fmt.Sprintf("  - Description: %s\n", ttp.Description))
		}

	}

	builder.WriteString("\n## Configuration and C2\n\n")

	if len(sample.Analysis.Configurations) == 0 {
		builder.WriteString("No configuration entries recorded.\n")
	}

	for _, configuration := range sample.Analysis.Configurations {

		builder.WriteString(fmt.Sprintf("- %s [%s] %s (%s)\n", configuration.ID, configuration.Category, configuration.Name, configuration.Confidence))

		if configuration.Description != "" {
			builder.WriteString(fmt.Sprintf("  - Description: %s\n", configuration.Description))
		}

		field_names := make([]string, 0, len(configuration.Fields))

		for key := range configuration.Fields {
			field_names = append(field_names, key)
		}

		sort.Strings(field_names)

		for _, key := range field_names {
			builder.WriteString(fmt.Sprintf("  - %s: %s\n", key, configuration.Fields[key]))
		}

	}

	builder.WriteString("\n## Exploits and Techniques\n\n")

	if len(sample.Analysis.Exploits) == 0 {
		builder.WriteString("No exploit or technique primitives recorded.\n")
	}

	for _, exploit := range sample.Analysis.Exploits {

		builder.WriteString(fmt.Sprintf("- %s [%s] %s (%s)\n", exploit.ID, exploit.Kind, exploit.Title, exploit.Confidence))

		if exploit.Description != "" {
			builder.WriteString(fmt.Sprintf("  - Description: %s\n", exploit.Description))
		}

		if exploit.Trigger != "" {
			builder.WriteString(fmt.Sprintf("  - Trigger: %s\n", exploit.Trigger))
		}

		if exploit.Preconditions != "" {
			builder.WriteString(fmt.Sprintf("  - Preconditions: %s\n", exploit.Preconditions))
		}

		if exploit.PrimitiveClass != "" {
			builder.WriteString(fmt.Sprintf("  - Primitive class: %s\n", exploit.PrimitiveClass))
		}

	}

	builder.WriteString("\n## Detections\n\n")

	if len(sample.Analysis.Detections) == 0 {
		builder.WriteString("No detection rules recorded.\n")
	}

	for _, detection := range sample.Analysis.Detections {

		builder.WriteString(fmt.Sprintf("- %s [%s] %s (%s)\n", detection.ID, detection.Format, detection.Title, detection.Confidence))

		if detection.Description != "" {
			builder.WriteString(fmt.Sprintf("  - Description: %s\n", detection.Description))
		}

		builder.WriteString(fmt.Sprintf("  - Artifact: %s\n", detection.ArtifactID))

	}

	builder.WriteString("\n## Limitations\n\n")

	if len(sample.Analysis.Limitations) == 0 {
		builder.WriteString("No limitations recorded.\n")
	}

	for _, limitation := range sample.Analysis.Limitations {

		builder.WriteString(fmt.Sprintf("- %s: %s (%s)\n", limitation.ID, limitation.Description, limitation.Confidence))

		if limitation.Impact != "" {
			builder.WriteString(fmt.Sprintf("  - Impact: %s\n", limitation.Impact))
		}

	}

	return builder.String()

}
