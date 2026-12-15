package webux

import "bytes"
import "e2e/ux/cdp"
import "fmt"
import "os"
import "os/exec"
import "path/filepath"
import "strings"
import "syscall"
import "time"

func StartChromium(binary string, width int, height int) (*Driver, error) {

	profile, err0 := os.MkdirTemp("", "exocomp-chromium-profile-*")

	if err0 == nil {

		output := &bytes.Buffer{}

		arguments := []string{

			"--headless=new",
			"--no-sandbox",
			"--disable-gpu",
			"--disable-dev-shm-usage",
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-background-networking",
			"--disable-component-update",
			"--remote-debugging-port=0",
			"--remote-allow-origins=*",
			// Keep credentials and cookies in the temporary profile without
			// touching the desktop keyring or prompting for its password.
			"--password-store=basic",
			"--use-mock-keychain",
			"--user-data-dir=" + profile,
			fmt.Sprintf("--window-size=%d,%d", width, height),
			"about:blank",
		}

		cmd := exec.Command(binary, arguments...)
		cmd.Stdout = output
		cmd.Stderr = output
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

		if err := cmd.Start(); err != nil {

			os.RemoveAll(profile)
			return nil, fmt.Errorf("webux.StartChromium: %w", err)

		}

		driver := &Driver{

			cmd:     cmd,
			profile: profile,
			output:  output,
		}

		port_file := filepath.Join(profile, "DevToolsActivePort")
		deadline := time.Now().Add(10 * time.Second)
		var port string
		var path string

		for time.Now().Before(deadline) == true {

			content, err := os.ReadFile(port_file)

			if err == nil {

				lines := strings.Split(strings.TrimSpace(string(content)), "\n")

				if len(lines) >= 2 {

					port = strings.TrimSpace(lines[0])
					path = strings.TrimSpace(lines[1])
					break

				}

			}

			time.Sleep(20 * time.Millisecond)

		}

		if port == "" || path == "" {

			driver.Close()
			return nil, fmt.Errorf("webux.StartChromium: DevTools endpoint did not start: %s", output.String())

		}

		client, err := cdp.Dial("ws://127.0.0.1:" + port + path)

		if err != nil {

			driver.Close()
			return nil, err

		}

		page, err := client.NewPage()

		if err != nil {

			client.Close()
			driver.Close()
			return nil, err

		}

		driver.client = client
		driver.Page = page
		return driver, nil

	} else {
		return nil, fmt.Errorf("webux.StartChromium: Cannot create temporary browser profile: %w", err0)
	}

}
