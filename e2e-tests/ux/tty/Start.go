package ttyux

import "e2e/ux/terminal"
import "fmt"
import "io"
import "os"
import "os/exec"

import "github.com/creack/pty"

func Start(binary string, arguments []string, environment []string, width int, height int) (*Driver, error) {

	cmd := exec.Command(binary, arguments...)
	cmd.Env = append(os.Environ(), environment...)
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: uint16(height), Cols: uint16(width)})

	if err == nil {

		driver := &Driver{

			Screen: terminal.NewScreen(width, height),
			cmd:    cmd,
			ptmx:   ptmx,
			done:   make(chan struct{}),
		}

		go func() {

			buffer := make([]byte, 4096)

			for {

				count, read_err := ptmx.Read(buffer)

				if count > 0 {

					driver.Screen.Write(buffer[0:count])

				}

				if read_err != nil {

					if read_err != io.EOF {

						// Linux PTYs return EIO after the child closes its side.

					}
					close(driver.done)
					return

				}

			}

		}()

		return driver, nil

	} else {
		return nil, fmt.Errorf("ttyux.Start: %w", err)
	}

}
