package chromium

import utils_capabilities "exocomp/utils/capabilities"
import utils_sandbox "exocomp/utils/sandbox"
import utils_shell "exocomp/utils/shell"
import "context"
import "fmt"
import "os"
import "path/filepath"
import "strings"
import "sync"
import "time"

func Open(ctx context.Context, sandbox string, chromium_path string, capabilities *utils_capabilities.Set, session_id string) (*Browser, error) {

	if capabilities == nil || capabilities.AllowsNetworkEgress() == false {
		return nil, fmt.Errorf("chromium.Open: The network.Connect capability is required.")
	} else {

		user_data_dir, err0 := utils_sandbox.ResolvePath(sandbox, filepath.Join(".browser", session_id))

		if err0 == nil {

			err1 := os.MkdirAll(user_data_dir, 0755)

			if err1 == nil {

				log_file, err2 := os.OpenFile(filepath.Join(user_data_dir, "chromium.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)

				if err2 == nil {

					read_paths, write_paths := capabilities.SandboxPaths()
					read_paths = append(read_paths, filepath.Dir(chromium_path), "/proc")
					write_paths = append(write_paths, user_data_dir)

					arguments := []string{
						"--headless",
						"--no-sandbox",
						"--disable-gpu",
						"--disable-dev-shm-usage",
						"--no-first-run",
						"--no-default-browser-check",
						"--remote-allow-origins=*",
						"--remote-debugging-port=0",
						"--user-data-dir=" + user_data_dir,
						"about:blank",
					}

					cmd, err3 := utils_sandbox.CommandContextWithPermissions(
						context.Background(),
						sandbox,
						chromium_path,
						arguments,
						utils_sandbox.Permissions{
							ReadPaths:  read_paths,
							WritePaths: write_paths,
							Network:    true,
						},
					)

					if err3 == nil {

						utils_shell.PrepareProcess(cmd)

						cmd.Stdin = strings.NewReader("")
						cmd.Stdout = log_file
						cmd.Stderr = log_file

						err4 := cmd.Start()

						if err4 == nil {

							log_file.Close()

							port, path, err5 := waitForDevTools(user_data_dir, 10*time.Second)

							if err5 == nil {

								ws_url := fmt.Sprintf("ws://127.0.0.1:%s%s", port, path)
								client, err6 := NewClient(ws_url)

								if err6 == nil {

									target_id, err7 := createTarget(ctx, client)

									if err7 == nil {

										session, err8 := attachToTarget(ctx, client, target_id)

										if err8 == nil {

											browser := &Browser{
												Client:            client,
												Process:           cmd.Process,
												UserDataDir:       user_data_dir,
												PageSessionID:     session,
												TargetID:          target_id,
												network_mutex:     &sync.RWMutex{},
												network:           make(map[string]NetworkEntry),
												network_order:     make([]string, 0),
												intercept_mutex:   &sync.RWMutex{},
												intercept_rules:   make([]InterceptRule, 0),
												intercept_entries: make([]InterceptEntry, 0),
												intercept_queue:   make(chan fetchRequestPaused, 1024),
												intercept_done:    make(chan struct{}),
												intercept_next_id: 1,
											}

											client.SetEventHandler(browser.handleEvent)

											go browser.interceptLoop()

											if err9 := browser.enableDomains(ctx); err9 == nil {
												return browser, nil
											} else {

												browser.Close()
												return nil, err9

											}

										} else {

											client.Close()
											cmd.Process.Kill()
											cmd.Wait()
											return nil, err8

										}

									} else {

										client.Close()
										cmd.Process.Kill()
										cmd.Wait()
										return nil, err7

									}

								} else {

									cmd.Process.Kill()
									cmd.Wait()
									return nil, err6

								}

							} else {

								cmd.Process.Kill()
								cmd.Wait()
								return nil, err5

							}

						} else {

							log_file.Close()
							return nil, fmt.Errorf("chromium.Open: Cannot start Chromium.")

						}

					} else {

						log_file.Close()
						return nil, fmt.Errorf("chromium.Open: %s", err3.Error())

					}

				} else {
					return nil, fmt.Errorf("chromium.Open: Cannot create Chromium log.")
				}

			} else {
				return nil, fmt.Errorf("chromium.Open: Cannot create the browser profile directory.")
			}

		} else {
			return nil, fmt.Errorf("chromium.Open: Cannot resolve the browser profile directory.")
		}

	}

}
