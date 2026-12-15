package engine

import "encoding/json"
import "errors"
import "os"
import "path/filepath"
import "testing"

func writeRecoveryCoordinator(t *testing.T, playground string, name string, role string) {

	t.Helper()
	path := filepath.Join(playground, ".exocomp", "session.json")
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	payload, _ := json.Marshal(map[string]any{"agent": map[string]any{"name": name, "role": role}})
	_ = os.WriteFile(path, payload, 0600)

}

func TestValidateRecoveryConflicts(t *testing.T) {

	playground := t.TempDir()
	writeRecoveryCoordinator(t, playground, "Planner", "software-lead")

	err := ValidateRecovery(playground, "pentest-lead", "Planner", false)

	var conflict *SessionConflictError

	if errors.As(err, &conflict) == false || conflict.Field != "role" || conflict.Saved != "software-lead" || conflict.Requested != "pentest-lead" {
		t.Fatalf("expected role conflict, got %#v", err)
	}

	err = ValidateRecovery(playground, "software-lead", "Renamed", true)

	if errors.As(err, &conflict) == false || conflict.Field != "name" {
		t.Fatalf("expected explicit name conflict, got %#v", err)
	}

	if ValidateRecovery(playground, "software-lead", "Default Name", false) != nil {
		t.Fatal("expected omitted name to allow resume")
	}

	if ValidateRecovery(playground, "software-lead", "Planner", true) != nil {
		t.Fatal("expected matching explicit name to allow resume")
	}

}

func TestValidateRecoveryWithoutSession(t *testing.T) {

	if ValidateRecovery(t.TempDir(), "software-lead", "Planner", true) != nil {
		t.Fatal("expected fresh playground to pass validation")
	}

}
