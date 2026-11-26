package processes

import "fmt"

func formatProcessSummary(process Process) string {

	return fmt.Sprintf(
		"- ID: %s, Owner: %s, Status: %s, Program: %q, PID: %d, TTL: %ds",
		process.ID,
		process.Owner,
		process.Status,
		process.Program,
		process.PID,
		process.TTLSeconds,
	)

}
