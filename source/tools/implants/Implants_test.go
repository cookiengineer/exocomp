package implants

import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import "testing"

func TestImplants_PermissionChecks(t *testing.T) {

	playground := t.TempDir()
	caps := utils_capabilities.NewSet()
	tool := NewImplants([]string{"List", "Connect"}, playground, playground, "tester", caps)

	if _, err0 := tool.List(nil); err0 == nil {
		t.Fatalf("Expected missing network.Lateral denial")
	}

	err1 := caps.Grant([]types.Capability{
		{Type: types.CapabilityNetworkLateral, Scope: "10.0.0.0/8"},
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if _, err2 := tool.Connect(nil); err2 == nil {
		t.Fatalf("Expected missing network.Connect denial")
	}

}
