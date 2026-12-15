package engine

import "fmt"

// SessionConflictError reports a saved session that cannot be resumed with the
// requested coordinator identity. Callers should fail before creating a UI or
// modifying the session backup.
type SessionConflictError struct {
	Playground string
	Field      string
	Saved      string
	Requested  string
}

func (err *SessionConflictError) Error() string {

	flag := "--role"

	if err.Field == "name" {
		flag = "--name"
	}

	return fmt.Sprintf(
		"Cannot resume session in %s: saved coordinator %s %q does not match requested %s %q. Use %s=%s to resume it, or choose another --playground to start a separate session.",
		err.Playground,
		err.Field,
		err.Saved,
		err.Field,
		err.Requested,
		flag,
		err.Saved,
	)

}
