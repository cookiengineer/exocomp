package harness

import "path/filepath"
import "testing"

// PrepareSessionFixture copies a session fixture workspace into an isolated
// temporary directory so tests never mutate the checked-in fixture.
func PrepareSessionFixture(t *testing.T, fixture_dir string) string {

	t.Helper()

	workspace := mustWorkspace(t, filepath.Base(fixture_dir))
	mustCopyWorkspace(t, filepath.Join(fixture_dir, "workspace"), workspace)

	return workspace

}
