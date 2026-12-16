package samples

import utils_chat "exocomp/utils/chat"
import "encoding/binary"
import "os"
import "path/filepath"
import "strings"
import "testing"

func newTestSamples(t *testing.T) (*Samples, string) {

	t.Helper()

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "sandbox")

	if err := os.MkdirAll(sandbox, 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	tool := NewSamples([]string{
		"Register", "Get", "List", "Search", "UpdateSample", "AddArtifact", "ListArtifacts", "Inspect", "Export",
		"SetSummary", "GetAnalysis", "AddBehavior", "UpdateBehavior", "AddIOC", "UpdateIOC", "AddTTP", "UpdateTTP",
		"AddConfiguration", "UpdateConfiguration", "AddExploit", "UpdateExploit", "AddDetection", "UpdateDetection",
		"AddLimitation", "UpdateLimitation",
	}, playground, sandbox, "Peanut Reverser")

	return tool, sandbox

}

func extractSampleID(t *testing.T, result string) string {

	t.Helper()

	parts := strings.Split(result, "\"")

	if len(parts) >= 2 {
		return parts[1]
	}

	t.Fatalf("Expected quoted ID in %q", result)
	return ""

}

func extractEntryID(t *testing.T, result string) string {

	t.Helper()

	return extractSampleID(t, result)

}

func writeSampleFile(t *testing.T, sandbox string, name string, data []byte) string {

	t.Helper()

	relative := filepath.Join("work", "samples", name)
	path := filepath.Join(sandbox, relative)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	return relative

}

func minimalELF() []byte {

	buffer := make([]byte, 64)
	copy(buffer[0:4], []byte{0x7f, 'E', 'L', 'F'})
	buffer[4] = 2
	buffer[5] = 1
	buffer[6] = 1
	binary.LittleEndian.PutUint16(buffer[16:18], 2)
	binary.LittleEndian.PutUint16(buffer[18:20], 0x3e)
	binary.LittleEndian.PutUint32(buffer[20:24], 1)
	binary.LittleEndian.PutUint64(buffer[24:32], 0x400000)
	binary.LittleEndian.PutUint64(buffer[40:48], 0)
	binary.LittleEndian.PutUint16(buffer[52:54], 64)
	binary.LittleEndian.PutUint16(buffer[54:56], 56)
	binary.LittleEndian.PutUint16(buffer[56:58], 0)
	binary.LittleEndian.PutUint16(buffer[58:60], 64)
	binary.LittleEndian.PutUint16(buffer[60:62], 0)

	return buffer

}

func minimalPE() []byte {

	buffer := make([]byte, 0x200)
	buffer[0] = 'M'
	buffer[1] = 'Z'
	binary.LittleEndian.PutUint32(buffer[0x3c:0x40], 0x40)
	copy(buffer[0x40:0x44], []byte{'P', 'E', 0, 0})
	binary.LittleEndian.PutUint16(buffer[0x44:0x46], 0x8664)
	binary.LittleEndian.PutUint16(buffer[0x46:0x48], 0)
	binary.LittleEndian.PutUint16(buffer[0x54:0x56], 0xf0)
	binary.LittleEndian.PutUint16(buffer[0x58:0x5a], 0x20b)
	binary.LittleEndian.PutUint32(buffer[0x58+16:0x58+20], 0x1000)
	binary.LittleEndian.PutUint64(buffer[0x58+24:0x58+32], 0x140000000)
	binary.LittleEndian.PutUint16(buffer[0x58+68:0x58+70], 3)
	binary.LittleEndian.PutUint16(buffer[0x58+70:0x58+72], 0x40)

	return buffer

}

func minimalMachO() []byte {

	buffer := make([]byte, 32)
	binary.LittleEndian.PutUint32(buffer[0:4], 0xfeedfacf)
	binary.LittleEndian.PutUint32(buffer[4:8], 0x01000007)
	binary.LittleEndian.PutUint32(buffer[8:12], 3)
	binary.LittleEndian.PutUint32(buffer[12:16], 2)
	binary.LittleEndian.PutUint32(buffer[16:20], 0)
	binary.LittleEndian.PutUint32(buffer[20:24], 0)
	binary.LittleEndian.PutUint32(buffer[24:28], 0)
	binary.LittleEndian.PutUint32(buffer[28:32], 0)

	return buffer

}

func TestSamples_RegisterDeduplicatesAndExport(t *testing.T) {

	tool, sandbox := newTestSamples(t)
	path := writeSampleFile(t, sandbox, "sample.txt", []byte("print('hello')\n"))

	result1, err0 := tool.Register(utils_chat.Arguments{"path": path, "source": "unit-test", "family": "demo"})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result1)
	}

	sample_id := extractSampleID(t, result1)

	result2, err1 := tool.Register(utils_chat.Arguments{"path": path})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err1, result2)
	} else if strings.Contains(result2, "already exists") == false || strings.Contains(result2, sample_id) == false {
		t.Errorf("Expected duplicate registration to return existing ID, got %q", result2)
	}

	if len(tool.GetContentIdentifiers()) != 1 {
		t.Errorf("Expected one deduplicated sample")
	}

	view, err2 := tool.Get(sample_id)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err2, view)
	} else if strings.Contains(view, "sha256") == false || strings.Contains(view, "demo") == false {
		t.Errorf("Expected sample details in %q", view)
	}

	export_result, err3 := tool.Export(utils_chat.Arguments{
		"type": "sample",
		"id":   sample_id,
		"path": "./work/exported-sample.txt",
	})

	if err3 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err3, export_result)
	}

	exported, err4 := os.ReadFile(filepath.Join(sandbox, "work", "exported-sample.txt"))

	if err4 != nil {
		t.Fatalf("Expected %v to be nil", err4)
	} else if string(exported) != "print('hello')\n" {
		t.Errorf("Expected exported sample content, got %q", string(exported))
	}

	list, err5 := tool.List(utils_chat.Arguments{"family": "demo"})

	if err5 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err5, list)
	} else if strings.Contains(list, sample_id) == false {
		t.Errorf("Expected sample in list, got %q", list)
	}

	search, err6 := tool.Search(utils_chat.Arguments{"query": "demo"})

	if err6 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err6, search)
	} else if strings.Contains(search, sample_id) == false {
		t.Errorf("Expected sample in search, got %q", search)
	}

}

func TestSamples_ArtifactsAndAnalysis(t *testing.T) {

	tool, sandbox := newTestSamples(t)
	sample_path := writeSampleFile(t, sandbox, "sample.txt", []byte("echo hello\n"))
	register, err0 := tool.Register(utils_chat.Arguments{"path": sample_path})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, register)
	}

	sample_id := extractSampleID(t, register)

	updated, err1 := tool.UpdateSample(sample_id, utils_chat.Arguments{
		"family":      "test-family",
		"tags":        []any{"loader"},
		"asset_ids":   []any{"ast_01234567"},
		"finding_ids": []any{"fnd_89abcdef"},
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err1, updated)
	}

	_, err_bad_id := tool.UpdateSample(sample_id, utils_chat.Arguments{"asset_ids": []any{"nope"}})

	if err_bad_id == nil {
		t.Errorf("Expected invalid asset identifier to fail")
	}

	artifact_path := writeSampleFile(t, sandbox, "formatted.txt", []byte("echo hello\nformatted\n"))
	artifact_result, err2 := tool.AddArtifact(sample_id, utils_chat.Arguments{
		"path": artifact_path,
		"kind": "formatted",
	})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err2, artifact_result)
	}

	artifact_id := extractEntryID(t, artifact_result)

	artifacts, err3 := tool.ListArtifacts(sample_id)

	if err3 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err3, artifacts)
	} else if strings.Contains(artifacts, artifact_id) == false {
		t.Errorf("Expected artifact in list, got %q", artifacts)
	}

	summary_result, err4 := tool.SetSummary(sample_id, utils_chat.Arguments{
		"summary":    "Test sample behavior summary.",
		"confidence": "observed",
	})

	if err4 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err4, summary_result)
	}

	behavior_result, err5 := tool.AddBehavior(sample_id, utils_chat.Arguments{
		"category":     "execution",
		"title":        "Runs a shell command",
		"description":  "Calls echo during execution.",
		"confidence":   "observed",
		"artifact_ids": []any{artifact_id},
	})

	if err5 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err5, behavior_result)
	}

	behavior_id := extractEntryID(t, behavior_result)

	_, err_bad_ref := tool.AddBehavior(sample_id, utils_chat.Arguments{
		"category":     "execution",
		"title":        "Invalid reference",
		"artifact_ids": []any{"art_deadbeef"},
	})

	if err_bad_ref == nil {
		t.Errorf("Expected unknown artifact reference to fail")
	}

	ttp_result, err6 := tool.AddTTP(sample_id, utils_chat.Arguments{
		"technique_id": "T1059.004",
		"name":         "Unix Shell",
		"behavior_ids": []any{behavior_id},
	})

	if err6 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err6, ttp_result)
	}

	ttp_id := extractEntryID(t, ttp_result)

	_, err7 := tool.UpdateBehavior(sample_id, behavior_id, utils_chat.Arguments{
		"ttp_ids": []any{ttp_id},
	})

	if err7 != nil {
		t.Errorf("Expected behavior update to succeed, got %v", err7)
	}

	ioc_result, err8 := tool.AddIOC(sample_id, utils_chat.Arguments{
		"type":         "domain",
		"value":        "c2.example.test",
		"context":      "Observed command argument",
		"artifact_ids": []any{artifact_id},
	})

	if err8 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err8, ioc_result)
	}

	ioc_id := extractEntryID(t, ioc_result)

	_, err9 := tool.UpdateIOC(sample_id, ioc_id, utils_chat.Arguments{"context": "Updated context"})

	if err9 != nil {
		t.Errorf("Expected IOC update to succeed, got %v", err9)
	}

	config_result, err10 := tool.AddConfiguration(sample_id, utils_chat.Arguments{
		"category": "c2",
		"name":     "HTTP beacon",
		"fields":   map[string]any{"protocol": "https", "port": "443"},
	})

	if err10 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err10, config_result)
	}

	config_id := extractEntryID(t, config_result)

	_, err11 := tool.UpdateConfiguration(sample_id, config_id, utils_chat.Arguments{
		"description": "Beacon configuration.",
	})

	if err11 != nil {
		t.Errorf("Expected configuration update to succeed, got %v", err11)
	}

	exploit_result, err12 := tool.AddExploit(sample_id, utils_chat.Arguments{
		"kind":         "technique",
		"title":        "Command execution",
		"behavior_ids": []any{behavior_id},
	})

	if err12 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err12, exploit_result)
	}

	exploit_id := extractEntryID(t, exploit_result)

	_, err13 := tool.UpdateExploit(sample_id, exploit_id, utils_chat.Arguments{"primitive_class": "command_execution"})

	if err13 != nil {
		t.Errorf("Expected exploit update to succeed, got %v", err13)
	}

	rule_path := writeSampleFile(t, sandbox, "rule.yar", []byte("rule demo { condition: true }\n"))
	rule_result, err14 := tool.AddArtifact(sample_id, utils_chat.Arguments{"path": rule_path, "kind": "yara"})

	if err14 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err14, rule_result)
	}

	rule_id := extractEntryID(t, rule_result)

	detection_result, err15 := tool.AddDetection(sample_id, utils_chat.Arguments{
		"format":      "yara",
		"title":       "Demo rule",
		"artifact_id": rule_id,
	})

	if err15 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err15, detection_result)
	}

	detection_id := extractEntryID(t, detection_result)

	_, err_bad_detection := tool.AddDetection(sample_id, utils_chat.Arguments{
		"format":      "yara",
		"title":       "Wrong artifact kind",
		"artifact_id": artifact_id,
	})

	if err_bad_detection == nil {
		t.Errorf("Expected mismatched detection artifact kind to fail")
	}

	_, err16 := tool.UpdateDetection(sample_id, detection_id, utils_chat.Arguments{"description": "Updated rule description"})

	if err16 != nil {
		t.Errorf("Expected detection update to succeed, got %v", err16)
	}

	limitation_result, err17 := tool.AddLimitation(sample_id, utils_chat.Arguments{
		"description":  "Dynamic behavior not observed.",
		"confidence":   "unverified",
		"artifact_ids": []any{artifact_id},
	})

	if err17 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err17, limitation_result)
	}

	limitation_id := extractEntryID(t, limitation_result)

	_, err18 := tool.UpdateLimitation(sample_id, limitation_id, utils_chat.Arguments{"impact": "Lower confidence in behavior."})

	if err18 != nil {
		t.Errorf("Expected limitation update to succeed, got %v", err18)
	}

	analysis, err19 := tool.GetAnalysis(sample_id)

	if err19 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err19, analysis)
	}

	for _, expected := range []string{"Test sample behavior summary.", "Runs a shell command", "c2.example.test", "T1059.004", "HTTP beacon", "Command execution", "Demo rule", "Dynamic behavior not observed."} {
		if strings.Contains(analysis, expected) == false {
			t.Errorf("Expected %q in analysis, got %q", expected, analysis)
		}
	}

	report_result, err20 := tool.Export(utils_chat.Arguments{
		"type": "report",
		"id":   sample_id,
		"path": "./work/sample-report.md",
	})

	if err20 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err20, report_result)
	}

	report, err21 := os.ReadFile(filepath.Join(sandbox, "work", "sample-report.md"))

	if err21 != nil {
		t.Fatalf("Expected %v to be nil", err21)
	} else if strings.Contains(string(report), "T1059.004") == false || strings.Contains(string(report), "c2.example.test") == false {
		t.Errorf("Expected report contents, got %q", string(report))
	}

	json_report_result, err22 := tool.Export(utils_chat.Arguments{
		"type":   "report",
		"id":     sample_id,
		"format": "json",
		"path":   "./work/sample-report.json",
	})

	if err22 != nil {
		t.Errorf("Expected JSON report export to succeed, got %s", json_report_result)
	}

	_, err_reserved := tool.Export(utils_chat.Arguments{
		"type": "analysis",
		"id":   sample_id,
		"path": "./.exocomp/analysis.json",
	})

	if err_reserved == nil {
		t.Errorf("Expected export into .exocomp to fail")
	}

}

func TestSamples_InspectFormats(t *testing.T) {

	tool, sandbox := newTestSamples(t)
	fixtures := []struct {
		name   string
		data   []byte
		format string
	}{
		{"sample.elf", minimalELF(), "elf"},
		{"sample.exe", minimalPE(), "pe"},
		{"sample.macho", minimalMachO(), "macho"},
		{"sample.txt", []byte("hello world\n"), "text"},
	}

	for _, fixture := range fixtures {

		path := writeSampleFile(t, sandbox, fixture.name, fixture.data)
		register, err0 := tool.Register(utils_chat.Arguments{"path": path})

		if err0 != nil {
			t.Fatalf("Expected %v to be nil, got %s", err0, register)
		}

		sample_id := extractSampleID(t, register)
		result, err1 := tool.Inspect(sample_id, utils_chat.Arguments{})

		if err1 != nil {
			t.Fatalf("Expected %v to be nil, got %s", err1, result)
		} else if strings.Contains(result, "\"format\": \""+fixture.format+"\"") == false {
			t.Errorf("Expected format %s in inspection result, got %q", fixture.format, result)
		}

	}

}
