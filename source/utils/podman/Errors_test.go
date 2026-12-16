package podman

import "testing"

func TestSanitizeErrorRecognizesExportedSentinels(t *testing.T) {

	if err := sanitizeError("sandbox", "", "", ErrorTimeout); err == nil || err.Error() != "podman.Command: Command timed out." {
		t.Errorf("Expected timeout error, got %v", err)
	}

	if err := sanitizeError("sandbox", "", "", ErrorIdle); err == nil || err.Error() != "podman.Command: Command timed out." {
		t.Errorf("Expected idle timeout error, got %v", err)
	}

	if err := sanitizeError("sandbox", "", "", ErrorTruncated); err == nil || err.Error() != "podman.Command: Output exceeded 16MB limit." {
		t.Errorf("Expected truncated error, got %v", err)
	}

	if err := sanitizeError("sandbox", "", "", ErrorNotOwned); err == nil || err.Error() != "podman.Command: Container \"sandbox\" does not exist." {
		t.Errorf("Expected not-owned error, got %v", err)
	}

}
