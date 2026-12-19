package c2

import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_samples "exocomp/utils/samples"
import "testing"

func TestC2_BuildImplantBinary(t *testing.T) {

	playground := t.TempDir()
	tool := NewC2([]string{""}, playground, playground, "tester", utils_capabilities.NewSet())
	binary, err0 := tool.buildImplantBinary("linux", "amd64", map[string]any{
		"implant_id":        "imp_test",
		"asset_id":          "ast_12345678",
		"token":             "token",
		"server_public_key": "key",
		"transport":         "https",
		"server_url":        "https://127.0.0.1:1/api/c2/beacon",
		"sleep_seconds":     1,
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, err0.Error())
	}

	if len(binary) < 1000 {
		t.Fatalf("Expected implant binary, got %d bytes", len(binary))
	}

	if string(binary[len(binary)-8:]) != "EXOC2CFG" {
		t.Fatalf("Expected config trailer magic")
	}

}

func TestC2_RegisterArtifactAndDropper(t *testing.T) {

	playground := t.TempDir()
	tool := NewC2([]string{""}, playground, playground, "tester", utils_capabilities.NewSet())
	data := []byte(`print("hello")`)
	sample_id, artifact_id, sha256_value, size, err0 := tool.registerArtifact(types.SampleArtifactKindDropper, "dropper.py", "Dropper", data, "ast_12345678")

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, err0.Error())
	}

	if sample_id == "" || artifact_id == "" || sha256_value == "" || size != int64(len(data)) {
		t.Fatalf("Expected sample metadata, got %s %s %s %d", sample_id, artifact_id, sha256_value, size)
	}

	store := utils_samples.NewStore(playground)
	sample, err1 := store.ReadSample(sample_id)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err1, err1.Error())
	}

	if len(sample.Artifacts) != 1 || sample.Artifacts[0].Kind != types.SampleArtifactKindDropper {
		t.Fatalf("Expected dropper artifact, got %+v", sample.Artifacts)
	}

	if buildDropperScript("php", "AAAA", "/tmp/x") == "" || buildDropperScript("python", "AAAA", "/tmp/x") == "" || buildDropperScript("bash", "AAAA", "/tmp/x") == "" {
		t.Fatalf("Expected all dropper templates")
	}

}

func TestC2_PermissionDenied(t *testing.T) {

	playground := t.TempDir()
	caps := utils_capabilities.NewSet()
	tool := NewC2([]string{"Status", "BuildImplant"}, playground, playground, "tester", caps)

	if _, err0 := tool.Status(); err0 == nil {
		t.Fatalf("Expected missing c2.Operate denial")
	}

	if _, err1 := tool.BuildImplant(utils_chat.Arguments(map[string]any{})); err1 == nil {
		t.Fatalf("Expected missing capability denial")
	}

}
