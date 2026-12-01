package packaging

import "fmt"

func DebianArchName(architecture string) (string, error) {

	switch architecture {

	case "amd64":
		return "amd64", nil

	case "arm64":
		return "arm64", nil

	case "386":
		return "i386", nil

	case "arm":
		return "armhf", nil

	default:
		return "", fmt.Errorf("packaging.DebianArchName: Unsupported architecture %q.", architecture)

	}

}
