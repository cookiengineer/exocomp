package samples

import "exocomp/types"
import "crypto/sha256"
import "debug/elf"
import "debug/macho"
import "debug/pe"
import "encoding/hex"
import "fmt"
import "io"
import "math"
import "os"
import "strings"
import "unicode/utf8"

const inspectMaxSectionBytes = 4 * 1024 * 1024
const inspectMaxListedValues = 500

type inspector struct {
	file     *os.File
	artifact types.SampleArtifact
	warnings []string
}

func (inspector *inspector) inspect() (map[string]any, error) {

	stat, err0 := inspector.file.Stat()

	if err0 == nil {

		size := stat.Size()
		hash_reader := io.NewSectionReader(inspector.file, 0, size)
		hasher := sha256.New()
		_, err1 := io.Copy(hasher, hash_reader)

		if err1 == nil {

			sha256_value := hex.EncodeToString(hasher.Sum(nil))
			if sha256_value == inspector.artifact.SHA256 && size == inspector.artifact.Size {

				header := make([]byte, 512)
				count, _ := inspector.file.ReadAt(header, 0)
				header = header[0:count]
				format := inspector.detectFormat(header)

				result := map[string]any{
					"artifact_id":  inspector.artifact.ID,
					"kind":         inspector.artifact.Kind,
					"filename":     inspector.artifact.Filename,
					"content_type": inspector.artifact.ContentType,
					"sha256":       sha256_value,
					"size":         size,
					"format":       format,
				}

				entropy_limit := size

				if entropy_limit > inspectMaxSectionBytes {
					entropy_limit = inspectMaxSectionBytes
				}

				entropy, entropy_bytes := inspector.entropyReader(io.NewSectionReader(inspector.file, 0, entropy_limit), entropy_limit)
				result["entropy"] = entropy
				result["entropy_bytes"] = entropy_bytes

				if format == "pe" {
					result["pe"] = inspector.inspectPE()
				} else if format == "elf" {
					result["elf"] = inspector.inspectELF()
				} else if format == "macho" {
					result["macho"] = inspector.inspectMachO()
				}

				if len(inspector.warnings) > 0 {
					result["warnings"] = inspector.warnings
				}

				return result, nil

			} else {
				return nil, fmt.Errorf("samples.Inspect: Stored artifact failed integrity verification.")
			}

		} else {
			return nil, fmt.Errorf("samples.Inspect: Cannot hash stored artifact.")
		}

	} else {
		return nil, fmt.Errorf("samples.Inspect: Cannot stat stored artifact.")
	}

}

func (inspector *inspector) detectFormat(header []byte) string {

	if len(header) >= 2 && header[0] == 'M' && header[1] == 'Z' {
		return "pe"
	} else if len(header) >= 4 && header[0] == 0x7f && header[1] == 'E' && header[2] == 'L' && header[3] == 'F' {
		return "elf"
	} else if len(header) >= 4 {

		magic := hex.EncodeToString(header[0:4])

		if magic == "feedface" || magic == "cefaedfe" || magic == "feedfacf" || magic == "cffaedfe" {
			return "macho"
		}

	}

	if len(header) > 0 && utf8.Valid(header) == true && strings.ContainsRune(string(header), '\x00') == false {
		return "text"
	} else {
		return "unknown"
	}

}

func (inspector *inspector) inspectPE() map[string]any {

	file, err0 := pe.NewFile(inspector.file)

	if err0 == nil {

		result := map[string]any{
			"machine":      fmt.Sprintf("0x%x", file.Machine),
			"machine_name": inspector.peMachineName(file.Machine),
			"timestamp":    file.TimeDateStamp,
			"sections":     make([]map[string]any, 0),
		}

		sections := make([]map[string]any, 0, len(file.Sections))

		for _, section := range file.Sections {

			entropy := 0.0
			entropy_bytes := int64(0)

			if section.Size > 0 {

				limit := int64(section.Size)

				if limit > inspectMaxSectionBytes {
					limit = inspectMaxSectionBytes
				}

				entropy, entropy_bytes = inspector.entropyReader(io.NewSectionReader(inspector.file, int64(section.Offset), limit), limit)

			}

			sections = append(sections, map[string]any{
				"name":          section.Name,
				"virtual_size":  section.VirtualSize,
				"raw_size":      section.Size,
				"offset":        section.Offset,
				"entropy":       entropy,
				"entropy_bytes": entropy_bytes,
			})

		}

		result["sections"] = sections

		if file.OptionalHeader != nil {

			if header32, ok := file.OptionalHeader.(*pe.OptionalHeader32); ok == true {

				result["subsystem"] = header32.Subsystem
				result["entry_point"] = header32.AddressOfEntryPoint
				result["image_base"] = header32.ImageBase
				result["security_flags"] = inspector.peSecurityFlags(header32.DllCharacteristics)

			} else if header64, ok := file.OptionalHeader.(*pe.OptionalHeader64); ok == true {

				result["subsystem"] = header64.Subsystem
				result["entry_point"] = header64.AddressOfEntryPoint
				result["image_base"] = header64.ImageBase
				result["security_flags"] = inspector.peSecurityFlags(header64.DllCharacteristics)

			}

		}

		libraries, err1 := file.ImportedLibraries()

		if err1 == nil {
			result["imported_libraries"] = inspector.limitStrings(libraries)
		} else {
			inspector.warnings = append(inspector.warnings, "PE imported libraries could not be parsed.")
		}

		imports, err2 := file.ImportedSymbols()

		if err2 == nil {

			result["imported_symbols"] = inspector.limitStrings(imports)
			result["imported_symbol_count"] = len(imports)

		} else {
			inspector.warnings = append(inspector.warnings, "PE imported symbols could not be parsed.")
		}

		return result

	} else {

		inspector.warnings = append(inspector.warnings, "PE structure could not be parsed.")
		return map[string]any{}

	}

}

func (inspector *inspector) inspectELF() map[string]any {

	file, err0 := elf.NewFile(inspector.file)

	if err0 == nil {

		result := map[string]any{
			"class":    file.Class.String(),
			"data":     file.Data.String(),
			"os_abi":   file.OSABI.String(),
			"type":     file.Type.String(),
			"machine":  file.Machine.String(),
			"entry":    file.Entry,
			"sections": make([]map[string]any, 0),
			"segments": make([]map[string]any, 0),
		}

		sections := make([]map[string]any, 0, len(file.Sections))

		for _, section := range file.Sections {

			entropy := 0.0
			entropy_bytes := int64(0)

			if section.Size > 0 {

				reader := section.Open()
				limit := int64(section.Size)

				if limit > inspectMaxSectionBytes {
					limit = inspectMaxSectionBytes
				}

				entropy, entropy_bytes = inspector.entropyReader(reader, limit)

			}

			sections = append(sections, map[string]any{
				"name":          section.Name,
				"type":          section.Type.String(),
				"size":          section.Size,
				"address":       section.Addr,
				"flags":         fmt.Sprintf("0x%x", section.Flags),
				"entropy":       entropy,
				"entropy_bytes": entropy_bytes,
			})

		}

		result["sections"] = sections

		segments := make([]map[string]any, 0, len(file.Progs))

		for index, segment := range file.Progs {
			if index < inspectMaxListedValues {

				segments = append(segments, map[string]any{
					"type":   segment.Type.String(),
					"flags":  fmt.Sprintf("0x%x", segment.Flags),
					"offset": segment.Off,
					"vaddr":  segment.Vaddr,
					"filesz": segment.Filesz,
					"memsz":  segment.Memsz,
				})
			} else {

				inspector.warnings = append(inspector.warnings, "ELF program headers were truncated.")
				break

			}

		}

		result["segments"] = segments

		libraries, err1 := file.ImportedLibraries()

		if err1 == nil {
			result["imported_libraries"] = inspector.limitStrings(libraries)
		} else {
			inspector.warnings = append(inspector.warnings, "ELF imported libraries could not be parsed.")
		}

		imports, err2 := file.ImportedSymbols()

		if err2 == nil {

			names := make([]string, 0, len(imports))

			for _, imported := range imports {
				names = append(names, imported.Name)
			}

			result["imported_symbols"] = inspector.limitStrings(names)
			result["imported_symbol_count"] = len(names)

		} else {
			inspector.warnings = append(inspector.warnings, "ELF imported symbols could not be parsed.")
		}

		dynamic_symbols, err3 := file.DynamicSymbols()

		if err3 == nil {

			exports := make([]string, 0)

			for _, symbol := range dynamic_symbols {

				if symbol.Section != elf.SHN_UNDEF && symbol.Name != "" {
					exports = append(exports, symbol.Name)
				}

			}

			result["exported_symbols"] = inspector.limitStrings(exports)
			result["exported_symbol_count"] = len(exports)

		} else {
			inspector.warnings = append(inspector.warnings, "ELF dynamic symbols could not be parsed.")
		}

		return result

	} else {

		inspector.warnings = append(inspector.warnings, "ELF structure could not be parsed.")
		return map[string]any{}

	}

}

func (inspector *inspector) inspectMachO() map[string]any {

	file, err0 := macho.NewFile(inspector.file)

	if err0 == nil {

		result := map[string]any{
			"cpu":      file.Cpu.String(),
			"sub_cpu":  file.SubCpu,
			"type":     file.Type.String(),
			"flags":    fmt.Sprintf("0x%x", file.Flags),
			"sections": make([]map[string]any, 0),
		}

		sections := make([]map[string]any, 0, len(file.Sections))

		for _, section := range file.Sections {

			entropy := 0.0
			entropy_bytes := int64(0)

			if section.Size > 0 {

				limit := int64(section.Size)

				if limit > inspectMaxSectionBytes {
					limit = inspectMaxSectionBytes
				}

				entropy, entropy_bytes = inspector.entropyReader(io.NewSectionReader(inspector.file, int64(section.Offset), limit), limit)

			}

			sections = append(sections, map[string]any{
				"seg":           section.Seg,
				"name":          section.Name,
				"size":          section.Size,
				"address":       section.Addr,
				"offset":        section.Offset,
				"flags":         fmt.Sprintf("0x%x", section.Flags),
				"entropy":       entropy,
				"entropy_bytes": entropy_bytes,
			})

		}

		result["sections"] = sections

		libraries, err1 := file.ImportedLibraries()

		if err1 == nil {
			result["imported_libraries"] = inspector.limitStrings(libraries)
		} else {
			inspector.warnings = append(inspector.warnings, "Mach-O imported libraries could not be parsed.")
		}

		imports, err2 := file.ImportedSymbols()

		if err2 == nil {

			result["imported_symbols"] = inspector.limitStrings(imports)
			result["imported_symbol_count"] = len(imports)

		} else {
			inspector.warnings = append(inspector.warnings, "Mach-O imported symbols could not be parsed.")
		}

		if file.Symtab != nil {

			symbols := make([]string, 0, len(file.Symtab.Syms))

			for _, symbol := range file.Symtab.Syms {

				if symbol.Name != "" {
					symbols = append(symbols, symbol.Name)
				}

			}

			result["symbols"] = inspector.limitStrings(symbols)
			result["symbol_count"] = len(symbols)

		}

		return result

	} else {

		inspector.warnings = append(inspector.warnings, "Mach-O structure could not be parsed.")
		return map[string]any{}

	}

}

func (inspector *inspector) peMachineName(machine uint16) string {

	switch machine {

	case pe.IMAGE_FILE_MACHINE_I386:
		return "x86"

	case pe.IMAGE_FILE_MACHINE_AMD64:
		return "x86_64"

	case pe.IMAGE_FILE_MACHINE_ARM:
		return "arm"

	case pe.IMAGE_FILE_MACHINE_ARM64:
		return "arm64"

	default:
		return "unknown"

	}

}

func (inspector *inspector) peSecurityFlags(characteristics uint16) map[string]bool {

	return map[string]bool{
		"high_entropy_va":   characteristics&0x0020 != 0,
		"dynamic_base_aslr": characteristics&0x0040 != 0,
		"nx_compat":         characteristics&0x0100 != 0,
		"guard_cf":          characteristics&0x4000 != 0,
	}

}

func (inspector *inspector) limitStrings(values []string) []string {

	if len(values) > inspectMaxListedValues {

		inspector.warnings = append(inspector.warnings, "Listed values were truncated to 500 entries.")
		return append([]string{}, values[0:inspectMaxListedValues]...)

	} else {
		return append([]string{}, values...)
	}

}

func (inspector *inspector) entropyReader(reader io.Reader, limit int64) (float64, int64) {

	buffer := make([]byte, 32*1024)
	counts := [256]int{}
	total := int64(0)
	remaining := limit

	for remaining > 0 {

		chunk := int64(len(buffer))

		if remaining < chunk {
			chunk = remaining
		}

		count, err := reader.Read(buffer[0:chunk])

		if count > 0 {

			for _, value := range buffer[0:count] {
				counts[value]++
			}

			total += int64(count)
			remaining -= int64(count)

		}

		if err == nil {

			if count == 0 {
				break
			}

		} else {
			break
		}

	}

	entropy := 0.0

	if total > 0 {

		for _, count := range counts {

			if count > 0 {

				probability := float64(count) / float64(total)
				entropy -= probability * math.Log2(probability)

			}

		}

	}

	return math.Round(entropy*10000) / 10000, total

}
