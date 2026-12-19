package c2

import "fmt"
import "os"
import "os/exec"
import "path/filepath"
import "strings"
import "time"

func spawnDaemon(playground string) error {

	store := NewStore(playground)
	_ = store.EnsureDirectories()

	candidates := make([]string, 0)
	configured := strings.TrimSpace(os.Getenv("EXOCOMP_C2D"))

	if configured != "" {
		candidates = append(candidates, configured)
	}

	executable, err0 := os.Executable()

	if err0 == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(executable), "exocomp-c2d"))
	}

	if path, err1 := exec.LookPath("exocomp-c2d"); err1 == nil {
		candidates = append(candidates, path)
	}

	daemon_binary := ""

	for _, candidate := range candidates {

		stat, err_stat := os.Stat(candidate)

		if err_stat == nil && stat.Mode().IsRegular() == true {

			daemon_binary = candidate
			break

		}

	}

	if daemon_binary == "" {
		return fmt.Errorf("c2.SpawnDaemon: exocomp-c2d binary not found.")
	} else {

		log_path := filepath.Join(store.RootDir(), "daemon.log")
		log_file, err_log := os.OpenFile(log_path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)

		if err_log == nil {

			command := exec.Command(daemon_binary, "--playground", playground)
			command.Stdout = log_file
			command.Stderr = log_file
			err_start := command.Start()

			if err_start == nil {

				go func() {

					_ = command.Wait()
					log_file.Close()

				}()

				deadline := time.Now().Add(5 * time.Second)

				for time.Now().Before(deadline) == true {

					if current, err_url := store.ReadAdminURL(); err_url == nil && strings.TrimSpace(current) != "" {
						return nil
					} else {

						time.Sleep(100 * time.Millisecond)

					}
				}

				return fmt.Errorf("c2.SpawnDaemon: Daemon did not become ready.")

			} else {

				log_file.Close()
				return fmt.Errorf("c2.SpawnDaemon: Cannot start exocomp-c2d.")

			}

		} else {
			return fmt.Errorf("c2.SpawnDaemon: Cannot open daemon log.")
		}

	}

}
