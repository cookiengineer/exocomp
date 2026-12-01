package chromium

import "fmt"
import "os"
import "os/exec"

func FindChromium() (string, error) {

	if value := os.Getenv("EXOCOMP_CHROMIUM"); value != "" {
		return value, nil
	} else {

		names := []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "chrome"}

		for _, name := range names {

			path, err0 := exec.LookPath(name)

			if err0 == nil {
				return path, nil
			}

		}

		paths := []string{
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/usr/bin/google-chrome",
			"/snap/bin/chromium",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		}

		for _, path := range paths {

			stat, err0 := os.Stat(path)

			if err0 == nil && stat.IsDir() == false {
				return path, nil
			}

		}

		return "", fmt.Errorf("chromium.FindChromium: Chromium is not installed. Set EXOCOMP_CHROMIUM to the browser binary.")

	}

}
