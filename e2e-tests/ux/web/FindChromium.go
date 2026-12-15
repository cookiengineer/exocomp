package webux

import "fmt"
import "os"
import "os/exec"

func FindChromium() (string, error) {

	candidates := []string{

		os.Getenv("EXOCOMP_CHROMIUM"),
		os.Getenv("CHROMIUM"),
	}

	for _, candidate := range candidates {

		if candidate != "" {

			return candidate, nil

		}

	}

	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {

		if path, err := exec.LookPath(name); err == nil {

			return path, nil

		}

	}

	return "", fmt.Errorf("webux.FindChromium: Chromium is not installed")

}
