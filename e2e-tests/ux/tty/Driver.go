package ttyux

import "e2e/ux/terminal"
import "fmt"
import "os"
import "os/exec"
import "strings"
import "sync"
import "time"

import "github.com/creack/pty"

type Driver struct {
	mutex  sync.Mutex
	Screen *terminal.Screen
	cmd    *exec.Cmd
	ptmx   *os.File
	done   chan struct{}
}

func (driver *Driver) Type(text string) error {

	_, err := driver.ptmx.Write([]byte(text))
	return err

}

func (driver *Driver) Press(key string) error {

	sequence, ok := keySequences[key]

	if ok == false {

		return fmt.Errorf("ttyux.Press: Unknown key %q", key)

	} else {

		_, err := driver.ptmx.Write([]byte(sequence))
		return err

	}

}

func (driver *Driver) Resize(width int, height int) error {

	driver.Screen.Resize(width, height)
	return pty.Setsize(driver.ptmx, &pty.Winsize{Rows: uint16(height), Cols: uint16(width)})

}

func (driver *Driver) WaitText(fragment string, timeout time.Duration) error {

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) == true {

		if strings.Contains(driver.Screen.Text(), fragment) == true {

			return nil

		} else {

			select {

			case <-driver.done:
				return fmt.Errorf("ttyux.WaitText: Process exited before %q appeared.\n%s", fragment, driver.Screen.Text())

			case <-time.After(20 * time.Millisecond):

			}

		}

	}

	return fmt.Errorf("ttyux.WaitText: Timed out waiting for %q.\n%s", fragment, driver.Screen.Text())

}

func (driver *Driver) Close() {

	if driver.cmd != nil && driver.cmd.Process != nil {

		_ = driver.cmd.Process.Kill()
		_ = driver.cmd.Wait()

	}

	if driver.ptmx != nil {

		_ = driver.ptmx.Close()

	}

}

var keySequences = map[string]string{

	"tab":    "\t",
	"escape": "\x1b",
	"enter":  "\r",
	"up":     "\x1b[A",
	"down":   "\x1b[B",
	"ctrl+s": "\x13",
	"ctrl+q": "\x11",
}

func (driver *Driver) WaitNoText(fragment string, timeout time.Duration) error {

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) == true {

		if strings.Contains(driver.Screen.Text(), fragment) == false {
			return nil
		} else {

			select {

			case <-driver.done:
				return fmt.Errorf("ttyux.WaitNoText: Process exited while %q was still present.\n%s", fragment, driver.Screen.Text())

			case <-time.After(20 * time.Millisecond):

			}

		}

	}

	return fmt.Errorf("ttyux.WaitNoText: Timed out waiting for %q to disappear.\n%s", fragment, driver.Screen.Text())

}
