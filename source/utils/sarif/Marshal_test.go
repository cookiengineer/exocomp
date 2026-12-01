package sarif

import "testing"

func TestMarshal(t *testing.T) {

	document := Document{
		Version: "2.1.0",
		Runs: []Run{{
			Tool: Tool{Driver: Driver{Name: "gosec"}},
		}},
	}

	data, err0 := Marshal(document)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	parsed, err1 := Unmarshal(data)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if parsed.Version != "2.1.0" {
		t.Errorf("Expected version 2.1.0, got %q", parsed.Version)
	}

	if len(parsed.Runs) != 1 || parsed.Runs[0].Tool.Driver.Name != "gosec" {
		t.Errorf("Expected round-tripped document, got %v", parsed)
	}

}
