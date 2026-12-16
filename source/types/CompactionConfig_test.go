package types

import "testing"

func TestCompactionConfigDefaults(t *testing.T) {

	config := NewCompactionConfig()

	if config.Auto == false {
		t.Errorf("Expected auto compaction enabled by default")
	}

	if config.Keep != 15000 {
		t.Errorf("Expected keep tokens 15000, got %d", config.Keep)
	}

	if config.Buffer != "15%" {
		t.Errorf("Expected buffer 15%%, got %q", config.Buffer)
	}

}

func TestCompactionConfigThreshold(t *testing.T) {

	config := NewCompactionConfig()

	if threshold := config.Threshold(128000); threshold != 108800 {
		t.Errorf("Expected threshold 108800, got %d", threshold)
	}

	if threshold := config.Threshold(32000); threshold != 16000 {
		t.Errorf("Expected minimum buffer threshold 16000, got %d", threshold)
	}

	if threshold := config.Threshold(0); threshold != 0 {
		t.Errorf("Expected disabled threshold for unknown window, got %d", threshold)
	}

}

func TestParseConfig_YAMLCompactionDefaults(t *testing.T) {

	data := []byte(`
name: Test
role: software-lead
model: test-model
`)

	config, err := ParseConfig(data)

	if err != nil {
		t.Fatalf("Expected valid config, got %v", err)
	}

	if config.Compaction.Auto == false || config.Compaction.Keep != 15000 {
		t.Errorf("Expected compaction defaults, got %#v", config.Compaction)
	}

}

func TestParseConfig_YAMLCompactionPartial(t *testing.T) {

	data := []byte(`
name: Test
role: software-lead
model: test-model
compaction:
  auto: false
  keep: 4096
`)

	config, err := ParseConfig(data)

	if err != nil {
		t.Fatalf("Expected valid config, got %v", err)
	}

	if config.Compaction.Auto == true {
		t.Errorf("Expected auto false")
	}

	if config.Compaction.Keep != 4096 {
		t.Errorf("Expected keep tokens 4096, got %d", config.Compaction.Keep)
	}

	if config.Compaction.Buffer != "15%" {
		t.Errorf("Expected default buffer preserved, got %q", config.Compaction.Buffer)
	}

}

func TestConfig_ResolveContextLengthFromProvider(t *testing.T) {

	config := &Config{
		Providers: map[string]Provider{
			"cloud-model": {ContextLength: 128000},
		},
	}

	if length := config.ResolveContextLength("cloud-model"); length != 128000 {
		t.Errorf("Expected 128000, got %d", length)
	}

	if length := config.ResolveContextLength("unknown-model"); length != 0 {
		t.Errorf("Expected 0, got %d", length)
	}

}
