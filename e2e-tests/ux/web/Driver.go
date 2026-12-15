package webux

import "bytes"
import "e2e/ux/cdp"
import "fmt"
import "os"
import "os/exec"
import "path/filepath"
import "syscall"
import "time"

type Driver struct {
	Page    *cdp.Page
	client  *cdp.Client
	cmd     *exec.Cmd
	profile string
	output  *bytes.Buffer
}

func (driver *Driver) WaitEval(expression string, timeout time.Duration) error {

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) == true {

		if value, err := driver.Page.Eval(expression); err == nil && value != "" && value != "false" && value != "null" {

			return nil

		} else {

			time.Sleep(25 * time.Millisecond)

		}

	}

	value, _ := driver.Page.Eval(expression)
	body, _ := driver.Page.Eval("document.body.innerText.slice(0, 500)")
	return fmt.Errorf("webux.WaitEval: Timed out waiting for %s (last value %q, body %q)", expression, value, body)

}

// Screenshot saves the current page when EXOCOMP_UX_SCREENSHOT_DIR is set.
// The screenshots are development artifacts and are never committed.
func (driver *Driver) Screenshot(name string) error {

	dir := os.Getenv("EXOCOMP_UX_SCREENSHOT_DIR")

	if dir == "" {
		return nil
	} else {

		if err := os.MkdirAll(dir, 0755); err == nil {
			return driver.Page.CaptureScreenshot(filepath.Join(dir, name))
		} else {
			return err
		}

	}

}

func (driver *Driver) Close() {

	if driver.Page != nil {

		driver.client.Close()

	}

	if driver.cmd != nil && driver.cmd.Process != nil {

		_ = syscall.Kill(-driver.cmd.Process.Pid, syscall.SIGKILL)
		_ = driver.cmd.Wait()

	}

	if driver.profile != "" {

		_ = os.RemoveAll(driver.profile)
		driver.profile = ""

	}

}
