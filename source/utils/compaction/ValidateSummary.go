package compaction

import "fmt"
import "strings"

func ValidateSummary(summary string) error {

	trimmed := strings.TrimSpace(summary)

	if trimmed == "" {

		return fmt.Errorf("compaction.ValidateSummary: Summary must not be empty.")

	} else {

		required := []string{
			"## Objective",
			"## Requirements",
			"## Decisions",
			"## Work State",
			"### Completed",
			"### Active",
			"### Blocked",
			"## Next Move",
			"## Relevant Files",
			"## Important Context",
		}

		lines := strings.Split(trimmed, "\n")

		for _, heading := range required {

			found := false

			for _, line := range lines {

				if strings.TrimSpace(line) == heading {

					found = true
					break

				}

			}

			if found == false {
				return fmt.Errorf("compaction.ValidateSummary: Missing heading \"%s\".", heading)
			}

		}

		for index, line := range lines {

			if strings.TrimSpace(line) == "## Objective" {

				for next := index + 1; next < len(lines); next++ {

					content := strings.TrimSpace(lines[next])

					if strings.HasPrefix(content, "## ") == true {
						break
					} else if content != "" && content != "-" && strings.Trim(content, "- ") != "" {

						if content == "(none)" {
							return fmt.Errorf("compaction.ValidateSummary: Objective must not be empty.")
						} else {
							return nil
						}

					}

				}

				return fmt.Errorf("compaction.ValidateSummary: Objective must not be empty.")

			}

		}

		return fmt.Errorf("compaction.ValidateSummary: Objective must not be empty.")

	}

}
