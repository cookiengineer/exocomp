package capabilities

import "testing"

func TestNormalizeProgramSource(t *testing.T) {

	clean, err0 := Normalize(Capability{Type: CapabilityProgramsDefine, Scope: "./work/tools/jwt/main.go"})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if clean.Scope != "work/tools/jwt/main.go" {
		t.Errorf("Expected cleaned relative path, got %q", clean.Scope)
	}

	for _, scope := range []string{"/tmp/main.go", "../main.go", ".", "work/.exocomp/main.go"} {

		if _, err1 := Normalize(Capability{Type: CapabilityProgramsDefine, Scope: scope}); err1 == nil {
			t.Errorf("Expected scope %q to be rejected", scope)
		}

	}

}
