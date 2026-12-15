package webux

import "bytes"
import "e2e/ux/cdp"
import "fmt"
import "os"
import "os/exec"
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
