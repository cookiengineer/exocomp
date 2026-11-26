package jobs

import "fmt"

func formatJobSummary(job Job) string {

	return fmt.Sprintf(
		"- ID: %s, Owner: %s, Kind: %s, Status: %s, Program: %q, Container: %q, PID: %d, TTL: %ds",
		job.ID,
		job.Owner,
		job.Kind,
		job.Status,
		job.Program,
		job.Container,
		job.PID,
		job.TTLSeconds,
	)

}
