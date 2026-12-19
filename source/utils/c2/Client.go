package c2

import "exocomp/types"
import "bytes"
import "crypto/tls"
import "crypto/x509"
import "encoding/base64"
import "encoding/json"
import "fmt"
import "io"
import "net/http"
import "net/url"
import "os"
import "path/filepath"
import "strings"
import "time"

type Client struct {
	Playground string
	BaseURL    string
	Token      string
	httpClient *http.Client
	store      *Store
}

type createImplantResponse struct {
	Implant  types.C2Implant   `json:"implant"`
	Spec     types.C2BuildSpec `json:"spec"`
	Listener types.C2Listener  `json:"listener"`
}

type proxyReadResponse struct {
	Data   string `json:"data"`
	Closed bool   `json:"closed"`
}

func NewClient(playground string) (*Client, error) {

	store := NewStore(playground)
	_ = store.EnsureDirectories()

	base_url := strings.TrimSpace(os.Getenv("EXOCOMP_C2_ADMIN_URL"))
	token := strings.TrimSpace(os.Getenv("EXOCOMP_C2_ADMIN_TOKEN"))
	ca_path := strings.TrimSpace(os.Getenv("EXOCOMP_C2_ADMIN_CA"))

	if base_url == "" {

		tmp, err0 := store.ReadAdminURL()

		if err0 == nil {
			base_url = strings.TrimSpace(tmp)
		}

	}

	if token == "" {

		tmp, err0 := store.EnsureAdminToken()

		if err0 == nil {
			token = tmp
		}

	}

	if base_url == "" {

		err_spawn := spawnDaemon(playground)

		if err_spawn == nil {

			base_url, _ = store.ReadAdminURL()
			base_url = strings.TrimSpace(base_url)

		}

	}

	if base_url != "" && token != "" {

		if ca_path == "" {
			ca_path = filepath.Join(store.AdminDir(), "server.crt")
		}

		ca_pem, err1 := os.ReadFile(ca_path)

		if err1 == nil {

			pool := x509.NewCertPool()

			if pool.AppendCertsFromPEM(ca_pem) == true {

				transport := &http.Transport{
					TLSClientConfig: &tls.Config{
						RootCAs:    pool,
						MinVersion: tls.VersionTLS13,
					},
				}

				client := &Client{
					Playground: playground,
					BaseURL:    strings.TrimRight(base_url, "/"),
					Token:      token,
					store:      store,
					httpClient: &http.Client{
						Timeout:   60 * time.Second,
						Transport: transport,
					},
				}

				if _, err_health := client.Status(); err_health == nil {
					return client, nil
				} else if strings.TrimSpace(os.Getenv("EXOCOMP_C2_ADMIN_URL")) == "" {

					if err_spawn := spawnDaemon(playground); err_spawn == nil {

						fresh_url, err_read := store.ReadAdminURL()

						if err_read == nil {

							client.BaseURL = strings.TrimRight(strings.TrimSpace(fresh_url), "/")

							if _, err_retry := client.Status(); err_retry == nil {
								return client, nil
							} else {
								return nil, err_retry
							}

						} else {
							return nil, err_read
						}

					} else {
						return nil, err_spawn
					}

				} else {
					return nil, err_health
				}

			} else {
				return nil, fmt.Errorf("c2.NewClient: Invalid admin certificate.")
			}

		} else {
			return nil, fmt.Errorf("c2.NewClient: Cannot read admin certificate.")
		}

	} else {
		return nil, fmt.Errorf("c2.NewClient: Cannot connect to exocomp-c2d. Start exocomp-c2d or install the daemon binary.")
	}

}

func (client *Client) Call(path string, payload map[string]any, result any) error {

	if client == nil || client.httpClient == nil {
		return fmt.Errorf("c2.Client.Call: Client is not initialized.")
	} else {

		if payload == nil {
			payload = make(map[string]any)
		}

		body, err0 := json.Marshal(payload)

		if err0 == nil {

			endpoint := client.BaseURL + path
			request, err1 := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))

			if err1 == nil {

				request.Header.Set("Content-Type", "application/json")
				request.Header.Set("Authorization", "Bearer "+client.Token)
				response, err2 := client.httpClient.Do(request)

				if err2 == nil {

					defer response.Body.Close()
					response_body, err3 := io.ReadAll(io.LimitReader(response.Body, 16*1024*1024))

					if err3 == nil {

						if response.StatusCode == http.StatusOK {

							if result != nil {

								err4 := json.Unmarshal(response_body, result)

								if err4 == nil {
									return nil
								} else {
									return fmt.Errorf("c2.Client.Call: Cannot parse daemon response.")
								}

							} else {
								return nil
							}

						} else {

							message := strings.TrimSpace(string(response_body))

							if message == "" {
								message = response.Status
							}

							return fmt.Errorf("c2.Client.Call: %s", message)

						}

					} else {
						return fmt.Errorf("c2.Client.Call: Cannot read daemon response.")
					}

				} else {
					return fmt.Errorf("c2.Client.Call: Cannot reach exocomp-c2d.")
				}

			} else {
				return fmt.Errorf("c2.Client.Call: Cannot create admin request.")
			}

		} else {
			return fmt.Errorf("c2.Client.Call: Cannot encode admin request.")
		}

	}
}

func (client *Client) Status() (map[string]any, error) {

	result := make(map[string]any)
	err := client.Call("/api/status", map[string]any{}, &result)

	if err == nil {
		return result, nil
	} else {
		return nil, err
	}

}

func (client *Client) StartListener(listener types.C2Listener) (types.C2Listener, error) {

	result := types.C2Listener{}
	payload := make(map[string]any)
	buffer, _ := json.Marshal(listener)
	_ = json.Unmarshal(buffer, &payload)
	err := client.Call("/api/listeners/start", payload, &result)

	if err == nil {
		return result, nil
	} else {
		return types.C2Listener{}, err
	}

}

func (client *Client) StopListener(id string) error {

	result := false
	err := client.Call("/api/listeners/stop", map[string]any{"id": id}, &result)

	if err == nil {
		return nil
	} else {
		return err
	}

}

func (client *Client) ListListeners() ([]types.C2Listener, error) {

	result := make([]types.C2Listener, 0)
	err := client.Call("/api/listeners/list", map[string]any{}, &result)

	if err == nil {
		return result, nil
	} else {
		return nil, err
	}

}

func (client *Client) CreateImplant(asset_id string, name string, label string, install_path string, listener_id string, transport string) (types.C2Implant, types.C2BuildSpec, types.C2Listener, error) {

	result := createImplantResponse{}
	payload := map[string]any{
		"asset_id":     asset_id,
		"name":         name,
		"label":        label,
		"install_path": install_path,
		"listener_id":  listener_id,
		"transport":    transport,
	}
	err := client.Call("/api/implants/create", payload, &result)

	if err == nil {
		return result.Implant, result.Spec, result.Listener, nil
	} else {
		return types.C2Implant{}, types.C2BuildSpec{}, types.C2Listener{}, err
	}

}

func (client *Client) ListImplants() ([]types.C2Implant, error) {

	result := make([]types.C2Implant, 0)
	err := client.Call("/api/implants/list", map[string]any{}, &result)

	if err == nil {
		return result, nil
	} else {
		return nil, err
	}

}

func (client *Client) CreateTask(implant_id string, method string, arguments map[string]any, requested_by string) (types.C2Task, error) {

	result := types.C2Task{}
	payload := map[string]any{
		"implant_id":   implant_id,
		"method":       method,
		"arguments":    arguments,
		"requested_by": requested_by,
	}
	err := client.Call("/api/tasks/create", payload, &result)

	if err == nil {
		return result, nil
	} else {
		return types.C2Task{}, err
	}

}

func (client *Client) GetTask(id string) (types.C2Task, error) {

	result := types.C2Task{}
	err := client.Call("/api/tasks/get", map[string]any{"id": id}, &result)

	if err == nil {
		return result, nil
	} else {
		return types.C2Task{}, err
	}

}

func (client *Client) ListTasks() ([]types.C2Task, error) {

	result := make([]types.C2Task, 0)
	err := client.Call("/api/tasks/list", map[string]any{}, &result)

	if err == nil {
		return result, nil
	} else {
		return nil, err
	}

}

func (client *Client) CancelTask(id string) (types.C2Task, error) {

	result := types.C2Task{}
	err := client.Call("/api/tasks/cancel", map[string]any{"id": id}, &result)

	if err == nil {
		return result, nil
	} else {
		return types.C2Task{}, err
	}

}

func (client *Client) ListAudit() ([]types.C2AuditEvent, error) {

	result := make([]types.C2AuditEvent, 0)
	err := client.Call("/api/audit/list", map[string]any{}, &result)

	if err == nil {
		return result, nil
	} else {
		return nil, err
	}

}

func (client *Client) ListPersistence() ([]types.C2PersistenceEntry, error) {

	result := make([]types.C2PersistenceEntry, 0)
	err := client.Call("/api/persistence/list", map[string]any{}, &result)

	if err == nil {
		return result, nil
	} else {
		return nil, err
	}

}

func (client *Client) ProxyOpen(implant_id string, target string, agent string) (string, error) {

	result := make(map[string]any)
	err := client.Call("/api/proxy/open", map[string]any{
		"implant_id": implant_id,
		"target":     target,
		"agent":      agent,
	}, &result)

	if err == nil {

		id, ok := result["id"].(string)

		if ok == true {
			return id, nil
		} else {
			return "", fmt.Errorf("c2.Client.ProxyOpen: Invalid proxy response.")
		}

	} else {
		return "", err
	}

}

func (client *Client) ProxyData(id string, data []byte) error {

	result := false
	err := client.Call("/api/proxy/data", map[string]any{
		"id":   id,
		"data": base64.StdEncoding.EncodeToString(data),
	}, &result)

	if err == nil {
		return nil
	} else {
		return err
	}

}

func (client *Client) ProxyRead(id string) ([]byte, bool, error) {

	result := proxyReadResponse{}
	err := client.Call("/api/proxy/read", map[string]any{"id": id}, &result)

	if err == nil {

		if result.Closed == true {
			return nil, true, nil
		} else if result.Data != "" {

			buffer, err_data := base64.StdEncoding.DecodeString(result.Data)

			if err_data == nil {
				return buffer, false, nil
			} else {
				return nil, false, fmt.Errorf("c2.Client.ProxyRead: Invalid stream data.")
			}

		} else {
			return nil, false, nil
		}

	} else {
		return nil, false, err
	}

}

func (client *Client) ProxyClose(id string) error {

	result := false
	err := client.Call("/api/proxy/close", map[string]any{"id": id}, &result)

	if err == nil {
		return nil
	} else {
		return err
	}

}

func (client *Client) ParseURL() *url.URL {

	parsed, _ := url.Parse(client.BaseURL)
	return parsed

}
