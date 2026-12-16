package samples

import "exocomp/types"
import "encoding/json"
import "os"
import "path/filepath"
import "testing"

func TestStore_ImportVerifyAndTamper(t *testing.T) {

	playground := t.TempDir()
	store := NewStore(playground)
	source := filepath.Join(playground, "sample.bin")

	if err := os.WriteFile(source, []byte("sample bytes"), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	sha256_value, size, err0 := store.ImportFile(source)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, err0.Error())
	} else if size != int64(len("sample bytes")) {
		t.Errorf("Expected size %d, got %d", len("sample bytes"), size)
	}

	buffer, err1 := store.ReadObject(sha256_value)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err1, err1.Error())
	} else if string(buffer) != "sample bytes" {
		t.Errorf("Expected stored bytes, got %q", string(buffer))
	}

	object_path, err2 := store.objectPath(sha256_value)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if err := os.WriteFile(object_path, []byte("tampered data"), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	_, err3 := store.ReadObject(sha256_value)

	if err3 == nil {
		t.Errorf("Expected tampered object to fail integrity verification")
	}

}

func TestStore_ReadWriteSample(t *testing.T) {

	playground := t.TempDir()
	store := NewStore(playground)
	source := filepath.Join(playground, "sample.bin")

	if err := os.WriteFile(source, []byte("sample bytes"), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	sha256_value, size, err0 := store.ImportFile(source)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	sample := types.Sample{
		ID:                 NewSampleID(),
		SHA256:             sha256_value,
		Size:               size,
		Filename:           "sample.bin",
		Format:             "text",
		OriginalArtifactID: NewSampleArtifactID(),
		Artifacts: []types.SampleArtifact{{
			ID:          NewSampleArtifactID(),
			Kind:        types.SampleArtifactKindOriginal,
			Title:       "sample.bin",
			Filename:    "sample.bin",
			ContentType: "text/plain",
			SHA256:      sha256_value,
			Size:        size,
		}},
	}

	sample.Artifacts[0].ID = sample.OriginalArtifactID
	sample.Tags = make([]string, 0)
	sample.AssetIDs = make([]string, 0)
	sample.FindingIDs = make([]string, 0)

	if sample.Validate() == false {
		t.Fatalf("Expected sample to validate")
	}

	if err := store.WriteSample(sample); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	read, err1 := store.ReadSample(sample.ID)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	buffer, err2 := json.Marshal(read)

	if err2 != nil || string(buffer) == "" {
		t.Errorf("Expected serialized sample")
	}

}
