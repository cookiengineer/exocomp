package chromium

import "os"
import "testing"

func TestFindChromium_EnvOverride(t *testing.T) {

	t.Setenv("EXOCOMP_CHROMIUM", "/tmp/fake-chromium")

	path, err0 := FindChromium()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if path != "/tmp/fake-chromium" {
		t.Errorf("Expected env override, got %q", path)
	}

	if _, err1 := os.Stat(path); err1 == nil {
		t.Errorf("Expected the fake path not to exist")
	}

}
