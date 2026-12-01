package packaging

import "fmt"

func ArchName(architecture string) (string, error) {

	switch architecture {

	case "amd64":
		return "x86_64", nil

	case "arm64":
		return "aarch64", nil

	case "386":
		return "i686", nil

	case "arm":
		return "armv7h", nil

	default:
		return "", fmt.Errorf("packaging.ArchName: Unsupported architecture %q.", architecture)

	}

}
