package agents

import net_url "net/url"
import "path/filepath"
import "slices"
import "strings"
import "testing"

func TestAgents_HireRejectsCoordinatorRoles(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Hire", "Roles"}, playground, sandbox, "test-model", url, false)

	for _, role := range []string{"software-lead", "pentest-lead", "Software-Lead", "Pentest-Lead"} {

		_, err0 := tool.Call("Hire", map[string]any{
			"role":   role,
			"prompt": "test task",
		})

		if err0 == nil {
			t.Fatalf("Expected coordinator role %q to be rejected by Call", role)
		}

		if strings.Contains(err0.Error(), "reserved for the main session") == false {
			t.Errorf("Expected a reserved role error for %q, got %v", role, err0)
		}

	}

	for _, role := range []string{"software-lead", "pentest-lead"} {

		_, err1 := tool.Hire(role, "test task", ".")

		if err1 == nil {
			t.Fatalf("Expected coordinator role %q to be rejected by Hire", role)
		}

		if strings.Contains(err1.Error(), "reserved for the main session") == false {
			t.Errorf("Expected a reserved role error for %q, got %v", role, err1)
		}

	}

	roles, err2 := tool.Roles()

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(roles, "software-lead") == true || strings.Contains(roles, "pentest-lead") == true {
		t.Errorf("Expected coordinator roles to be excluded from agents.Roles, got %s", roles)
	}

	for _, schema := range tool.Schemas() {

		if schema.Function.Name != "agents.Hire" {
			continue
		}

		enum := schema.Function.Parameters.Properties["role"].Enum

		if slices.Contains(enum, "software-lead") == true || slices.Contains(enum, "pentest-lead") == true {
			t.Errorf("Expected coordinator roles to be excluded from agents.Hire schema, got %v", enum)
		}

		return

	}

	t.Fatalf("Expected an agents.Hire schema")

}
