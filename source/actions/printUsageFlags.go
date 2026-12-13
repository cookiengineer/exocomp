package actions

import "exocomp/agents"
import "exocomp/harnesses"
import "fmt"
import "os"
import "sort"
import "strconv"
import "strings"

func printUsageFlags() {

	default_name := strconv.Quote("Peanut Hamper")
	default_role := strconv.Quote("software-lead")
	default_model := strconv.Quote("deepseek-v4-pro:cloud")
	default_prompt := "unset"
	default_temperature := "unset"
	default_sandbox := "current working directory"
	default_url := strconv.Quote("http://localhost:11434/v1")

	default_harness := "unset"

	options_role := make([]string, 0)

	for _, role := range agents.BuiltinNames() {
		options_role = append(options_role, strconv.Quote(role))
	}

	options_harness := harnesses.BuiltinNames()
	options_model := []string{
		strconv.Quote("deepseek-v4-pro:cloud"),
		strconv.Quote("huihui_ai/Qwen3.8-abliterated:27b"),
	}
	options_temperature := []string{
		strconv.FormatFloat(0.1, 'f', 1, 64),
		strconv.FormatFloat(1.0, 'f', 1, 64),
	}

	sort.Strings(options_role)
	sort.Strings(options_model)

	fmt.Fprint(os.Stdout, "Flags:\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --name string          LLM agent name\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_name+")\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --role string          LLM agent role\n")
	fmt.Fprint(os.Stdout, "                         (options: "+strings.Join(options_role, ", ")+")\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_role+")\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --harness string       Harness tool surface override\n")
	fmt.Fprint(os.Stdout, "                         (options: "+strings.Join(options_harness, ", ")+")\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_harness+")\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --model string         LLM agent model\n")
	fmt.Fprint(os.Stdout, "                         (options: "+strings.Join(options_model, ", ")+")\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_model+")\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --temperature float    LLM agent sampling temperature\n")
	fmt.Fprint(os.Stdout, "                         (options: "+strings.Join(options_temperature, "-")+")\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_temperature+")\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --prompt string        Initial LLM instructions prompt\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_prompt+")\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --sandbox string       Path to sandbox directory\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_sandbox+")\n")
	fmt.Fprint(os.Stdout, "\n")
	fmt.Fprint(os.Stdout, "  --url string           OpenAI API endpoint for LLM backend\n")
	fmt.Fprint(os.Stdout, "                         (default: "+default_url+")\n")
	fmt.Fprint(os.Stdout, "\n")

}
