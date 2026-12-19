package tools

import "exocomp/blueprints"
import "exocomp/tools/agents"
import "exocomp/tools/assets"
import "exocomp/tools/browser"
import "exocomp/tools/bugs"
import tools_c2 "exocomp/tools/c2"
import "exocomp/tools/changelog"
import "exocomp/tools/containers"
import "exocomp/tools/facts"
import "exocomp/tools/files"
import "exocomp/tools/findings"
import tools_harnesses "exocomp/tools/harnesses"
import "exocomp/tools/humans"
import "exocomp/tools/implants"
import "exocomp/tools/processes"
import "exocomp/tools/programs"
import "exocomp/tools/requirements"
import "exocomp/tools/samples"
import "exocomp/tools/shell"
import "exocomp/tools/skills"
import "exocomp/tools/websites"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import net_url "net/url"
import "strings"

func Toolset(
	store *blueprints.Store,
	playground string,
	sandbox string,
	model string,
	url *net_url.URL,
	is_debug bool,
	harness *types.Harness,
	agent_name string,
	capabilities *utils_capabilities.Set,
) []types.Tool {

	filtered_by_methods := make(map[string][]string, 0)
	filtered_by_tool := make(map[string]types.Tool)

	allowed_programs := make([]string, 0)
	allowed_images := make([]string, 0)
	allowed_tools := make([]string, 0)

	if harness != nil {

		allowed_programs = harness.AllowedPrograms
		allowed_images = harness.AllowedImages
		allowed_tools = harness.AllowedTools

	}

	for _, tool_name := range allowed_tools {

		if strings.Contains(tool_name, ".") == true {

			tmp1 := strings.TrimSpace(tool_name[0:strings.Index(tool_name, ".")])
			tmp2 := strings.TrimSpace(tool_name[strings.Index(tool_name, ".")+1:])

			name := strings.ToLower(tmp1)
			method := strings.ToUpper(tmp2[0:1]) + tmp2[1:]

			_, ok := filtered_by_methods[name]

			if ok == false {
				filtered_by_methods[name] = make([]string, 0)
			}

			filtered_by_methods[name] = append(filtered_by_methods[name], method)

		}

	}

	for tool_name, allowed_methods := range filtered_by_methods {

		var tool types.Tool = nil

		switch tool_name {

		case "agents":
			tool = agents.NewAgentsWithBlueprints(store, allowed_methods, playground, sandbox, model, url, is_debug, capabilities)

		case "assets":
			tool = assets.NewAssets(allowed_methods, playground, sandbox)

		case "browser":
			tool = browser.NewBrowser(allowed_methods, playground, sandbox, agent_name, capabilities)

		case "bugs":
			tool = bugs.NewBugs(allowed_methods, playground, sandbox)

		case "c2":
			tool = tools_c2.NewC2(allowed_methods, playground, sandbox, agent_name, capabilities)

		case "changelog":
			tool = changelog.NewChangelog(allowed_methods, playground, sandbox)

		case "containers":
			tool = containers.NewContainers(allowed_methods, playground, sandbox, allowed_images)

		case "facts":
			tool = facts.NewFacts(allowed_methods, playground, sandbox, agent_name)

		case "files":
			tool = files.NewFilesWithCapabilities(allowed_methods, playground, sandbox, capabilities)

		case "findings":
			tool = findings.NewFindings(allowed_methods, playground, sandbox, agent_name)

		case "harnesses":
			tool = tools_harnesses.NewHarnessesWithBlueprints(store, allowed_methods, playground, sandbox, capabilities)

		case "humans":
			tool = humans.NewHumansWithCapabilities(allowed_methods, playground, sandbox, agent_name, capabilities)

		case "implants":
			tool = implants.NewImplants(allowed_methods, playground, sandbox, agent_name, capabilities)

		case "processes":
			tool = processes.NewProcesses(allowed_methods, playground, sandbox, allowed_programs, agent_name, capabilities)

		case "programs":
			tool = programs.NewProgramsWithBlueprints(store, allowed_methods, playground, sandbox, allowed_programs, capabilities)

		case "requirements":
			tool = requirements.NewRequirements(allowed_methods, playground, sandbox)

		case "samples":
			tool = samples.NewSamples(allowed_methods, playground, sandbox, agent_name)

		case "shell":
			tool = shell.NewShellWithCapabilities(allowed_methods, playground, sandbox, allowed_programs, capabilities)

		case "skills":
			tool = skills.NewSkillsWithCapabilities(allowed_methods, playground, sandbox, allowed_programs, allowed_tools, capabilities)

		case "websites":
			tool = websites.NewWebsitesWithCapabilities(allowed_methods, playground, sandbox, capabilities)

		}

		if tool != nil {
			filtered_by_tool[tool_name] = tool
		}

	}

	result := make([]types.Tool, 0)

	for _, tool := range filtered_by_tool {
		result = append(result, tool)
	}

	return result

}
