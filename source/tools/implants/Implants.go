package implants

import "exocomp/schemas"
import "exocomp/types"
import utils_c2 "exocomp/utils/c2"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_findings "exocomp/utils/findings"
import "encoding/binary"
import "encoding/json"
import "fmt"
import "io"
import "net"
import "net/url"
import "slices"
import "sort"
import "strconv"
import "sync"
import "time"

type Implants struct {
	Methods      []string
	Playground   string
	Sandbox      string
	AgentName    string
	Capabilities *utils_capabilities.Set
	mutex        *sync.RWMutex
	client       *utils_c2.Client
	proxies      map[string]*localProxy
}

type localProxy struct {
	types.C2Proxy
	listener net.Listener
	closed   chan struct{}
	once     *sync.Once
}

func NewImplants(methods []string, playground string, sandbox string, agent_name string, capabilities *utils_capabilities.Set) *Implants {

	return &Implants{
		Methods:      methods,
		Playground:   playground,
		Sandbox:      sandbox,
		AgentName:    agent_name,
		Capabilities: capabilities,
		mutex:        &sync.RWMutex{},
		proxies:      make(map[string]*localProxy),
	}

}

func (tool *Implants) Name() string {
	return "implants"
}

func (tool *Implants) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Implants) GetContent(id string) (any, error) {
	return nil, nil
}

func (tool *Implants) GetContentIdentifiers() []string {
	return []string{}
}

func (tool *Implants) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range ImplantsSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Implants) Destroy() {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	for id, proxy := range tool.proxies {

		proxy.once.Do(func() {
			close(proxy.closed)
		})
		_ = proxy.listener.Close()
		delete(tool.proxies, id)

	}

}

func (tool *Implants) ensureClient() (*utils_c2.Client, error) {

	if tool.client == nil {

		client, err0 := utils_c2.NewClient(tool.Playground)

		if err0 == nil {

			tool.client = client
			return client, nil

		} else {
			return nil, fmt.Errorf("implants.Client: %s", err0.Error())
		}

	} else {
		return tool.client, nil
	}

}

func (tool *Implants) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == false {
		return "", fmt.Errorf("implants.%s: Method not allowed.", method)
	} else {

		parsed := utils_chat.Arguments(arguments)

		switch method {

		case "List":
			value, err := tool.List(parsed)
			return tool.callJSON(method, value, err)

		case "Get":
			value, err := tool.Get(parsed)
			return tool.callJSON(method, value, err)

		case "Connect":
			value, err := tool.Connect(parsed)
			return tool.callJSON(method, value, err)

		case "Disconnect":
			value, err := tool.Disconnect(parsed)
			return tool.callJSON(method, value, err)

		default:
			return "", fmt.Errorf("implants.%s: Invalid method.", method)

		}

	}
}

func (tool *Implants) callJSON(method string, value any, err error) (string, error) {

	if err == nil {

		buffer, err_json := json.MarshalIndent(value, "", "\t")

		if err_json == nil {
			return fmt.Sprintf("implants.%s: %s", method, string(buffer)), nil
		} else {
			return "", fmt.Errorf("implants.%s: Cannot serialize result.", method)
		}

	} else {
		return "", fmt.Errorf("implants.%s: %s", method, err.Error())
	}

}

func (tool *Implants) hasLateral() bool {

	return tool.Capabilities != nil && len(tool.Capabilities.LateralScopes()) > 0

}

func (tool *Implants) assetInLateralScope(asset_id string) bool {

	if tool.Capabilities != nil {

		assets, err0 := utils_findings.ReadAssetsIndex(tool.Playground)

		if err0 == nil {

			for _, asset := range assets {

				if asset.ID == asset_id {

					if asset.Domain != "" && tool.Capabilities.CanLateral(asset.Domain) == true {
						return true
					} else {

						if asset.IP != "" && tool.Capabilities.CanLateral(asset.IP) == true {
							return true
						} else {

							if asset.Value != "" && tool.Capabilities.CanLateral(asset.Value) == true {
								return true
							} else {

								if asset.URL != "" {

									if parsed, err_parse := url.Parse(asset.URL); err_parse == nil && tool.Capabilities.CanLateral(parsed.Hostname()) == true {
										return true
									}

								}

							}
						}
					}
				}

			}

		}

	}

	return false

}

func (tool *Implants) List(arguments utils_chat.Arguments) ([]map[string]any, error) {

	if tool.hasLateral() == false {
		return nil, fmt.Errorf("implants.Implants: Missing network.Lateral permission.")
	} else {

		client, err0 := tool.ensureClient()

		if err0 == nil {

			implants, err1 := client.ListImplants()

			if err1 == nil {

				tool.mutex.RLock()

				result := make([]map[string]any, 0)

				for _, implant := range implants {

					if tool.assetInLateralScope(implant.AssetID) == true {

						proxies := make([]map[string]any, 0)

						for _, proxy := range tool.proxies {

							if proxy.ImplantID == implant.ID {

								proxies = append(proxies, map[string]any{
									"id":         proxy.ID,
									"local_addr": proxy.LocalAddr,
									"status":     "active",
								})

							}

						}

						result = append(result, map[string]any{
							"id":           implant.ID,
							"asset_id":     implant.AssetID,
							"name":         implant.Name,
							"transport":    implant.Transport,
							"status":       implant.Status,
							"hostname":     implant.Hostname,
							"os":           implant.OS,
							"arch":         implant.Arch,
							"user":         implant.User,
							"install_path": implant.InstallPath,
							"label":        implant.Label,
							"last_seen":    implant.LastSeen,
							"proxies":      proxies,
							"can_route":    true,
						})

					}

				}

				tool.mutex.RUnlock()
				sort.Slice(result, func(a int, b int) bool {
					return result[a]["id"].(string) < result[b]["id"].(string)
				})

				return result, nil

			} else {
				return nil, err1
			}

		} else {
			return nil, err0
		}

	}
}

func (tool *Implants) Get(arguments utils_chat.Arguments) (map[string]any, error) {

	id, _ := arguments.String("id")
	items, err0 := tool.List(arguments)

	if err0 == nil {

		for _, item := range items {

			if item["id"].(string) == id {
				return item, nil
			}

		}

		return nil, fmt.Errorf("implants.Implants: Implant \"%s\" does not exist or is outside the network.Lateral scope.", id)

	} else {
		return nil, err0
	}

}

func (tool *Implants) Connect(arguments utils_chat.Arguments) (map[string]any, error) {

	if tool.hasLateral() == false {
		return nil, fmt.Errorf("implants.Implants: Missing network.Lateral permission.")
	} else {

		if tool.Capabilities == nil || tool.Capabilities.CanConnect("127.0.0.1") == false {
			return nil, fmt.Errorf("implants.Implants: Missing network.Connect permission for 127.0.0.1.")
		} else {

			implant_id, _ := arguments.String("implant_id")
			ttl_seconds, ok_ttl := arguments.Int("ttl_seconds")

			if ok_ttl == false || ttl_seconds < 1 {
				ttl_seconds = 3600
			}

			client, err0 := tool.ensureClient()

			if err0 == nil {

				implants, err1 := client.ListImplants()

				if err1 == nil {

					found := false
					asset_id := ""

					for _, implant := range implants {

						if implant.ID == implant_id {

							found = true
							asset_id = implant.AssetID
							break

						}

					}

					if found == true && tool.assetInLateralScope(asset_id) == true {

						listener, err2 := net.Listen("tcp", "127.0.0.1:0")

						if err2 == nil {

							now := time.Now()
							proxy := &localProxy{
								C2Proxy: types.C2Proxy{
									ID:        utils_c2.NewID("prx"),
									ImplantID: implant_id,
									AssetID:   asset_id,
									Agent:     tool.AgentName,
									LocalAddr: listener.Addr().String(),
									Status:    "active",
									CreatedAt: schemas.NewDatetime(),
									ExpiresAt: schemas.Datetime{Time: now.Add(time.Duration(ttl_seconds) * time.Second)},
								},
								listener: listener,
								closed:   make(chan struct{}),
								once:     &sync.Once{},
							}

							tool.mutex.Lock()
							tool.proxies[proxy.ID] = proxy
							tool.mutex.Unlock()

							go tool.serveProxy(proxy, client)

							return map[string]any{
								"proxy_id":    proxy.ID,
								"implant_id":  implant_id,
								"asset_id":    asset_id,
								"local_addr":  proxy.LocalAddr,
								"socks_url":   "socks5://" + proxy.LocalAddr,
								"status":      "active",
								"ttl_seconds": ttl_seconds,
							}, nil

						} else {
							return nil, fmt.Errorf("implants.Implants: Cannot bind local SOCKS proxy port.")
						}

					} else {
						return nil, fmt.Errorf("implants.Implants: Implant \"%s\" does not exist or is outside the network.Lateral scope.", implant_id)
					}

				} else {
					return nil, err1
				}

			} else {
				return nil, err0
			}

		}
	}
}

func (tool *Implants) Disconnect(arguments utils_chat.Arguments) (bool, error) {

	id, ok := arguments.String("proxy_id")

	if ok == true && id != "" {

		tool.mutex.Lock()

		if proxy, exists := tool.proxies[id]; exists == true {

			proxy.once.Do(func() {
				close(proxy.closed)
			})
			_ = proxy.listener.Close()
			delete(tool.proxies, id)
			tool.mutex.Unlock()
			return true, nil

		} else {

			tool.mutex.Unlock()
			return false, fmt.Errorf("implants.Implants: Proxy \"%s\" does not exist.", id)

		}

	} else {
		return false, fmt.Errorf("implants.Implants: Invalid parameter \"proxy_id\" is not a non-empty string.")
	}

}

func (tool *Implants) serveProxy(proxy *localProxy, client *utils_c2.Client) {

	expiry := time.AfterFunc(time.Until(proxy.ExpiresAt.Time), func() {

		proxy.once.Do(func() {
			close(proxy.closed)
		})
		_ = proxy.listener.Close()

	})

	defer expiry.Stop()

	for {

		conn, err0 := proxy.listener.Accept()

		if err0 == nil {
			go tool.handleSOCKS5(conn, proxy, client)
		} else {
			return
		}

	}

}

func (tool *Implants) handleSOCKS5(conn net.Conn, proxy *localProxy, client *utils_c2.Client) {

	defer conn.Close()
	header := make([]byte, 2)
	_, err0 := io.ReadFull(conn, header)

	if err0 != nil || header[0] != 0x05 {
		return
	}

	methods := make([]byte, int(header[1]))
	_, err1 := io.ReadFull(conn, methods)

	if err1 != nil {
		return
	}

	_, _ = conn.Write([]byte{0x05, 0x00})
	request := make([]byte, 4)
	_, err2 := io.ReadFull(conn, request)

	if err2 != nil || request[0] != 0x05 || request[1] != 0x01 {

		_, _ = conn.Write([]byte{0x05, 0x07, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return

	}

	host := ""
	address_type := request[3]

	if address_type == 0x01 {

		ip_bytes := make([]byte, 4)
		_, _ = io.ReadFull(conn, ip_bytes)
		host = net.IP(ip_bytes).String()

	} else if address_type == 0x03 {

		length := make([]byte, 1)
		_, _ = io.ReadFull(conn, length)
		domain := make([]byte, int(length[0]))
		_, _ = io.ReadFull(conn, domain)
		host = string(domain)

	} else if address_type == 0x04 {

		ip_bytes := make([]byte, 16)
		_, _ = io.ReadFull(conn, ip_bytes)
		host = net.IP(ip_bytes).String()

	} else {

		_, _ = conn.Write([]byte{0x05, 0x08, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return

	}

	port_bytes := make([]byte, 2)
	_, _ = io.ReadFull(conn, port_bytes)
	port := int(binary.BigEndian.Uint16(port_bytes))

	allowed := tool.Capabilities != nil && tool.Capabilities.CanLateral(host)

	if allowed == false && tool.Capabilities != nil {

		if addresses, err_lookup := net.LookupIP(host); err_lookup == nil {

			for _, ip := range addresses {

				if tool.Capabilities.CanLateralIP(ip) == true {

					allowed = true
					break

				}

			}

		}

	}

	if allowed == false {

		_, _ = conn.Write([]byte{0x05, 0x02, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return

	}

	target := net.JoinHostPort(host, strconv.Itoa(port))
	stream_id, err3 := client.ProxyOpen(proxy.ImplantID, target, tool.AgentName)

	if err3 != nil {

		_, _ = conn.Write([]byte{0x05, 0x01, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return

	}

	defer client.ProxyClose(stream_id)
	_, _ = conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
	go func() {

		buffer := make([]byte, 16384)

		for {

			count, err_read := conn.Read(buffer)

			if err_read == nil && count > 0 {
				_ = client.ProxyData(stream_id, buffer[0:count])
			} else {

				_ = client.ProxyClose(stream_id)
				return

			}

		}

	}()

	for {

		data, closed, err_read := client.ProxyRead(stream_id)

		if err_read == nil {

			if closed == true {
				return
			}

			if len(data) > 0 {

				_, err_write := conn.Write(data)

				if err_write != nil {
					return
				}

			}

		} else {
			return
		}

	}

}
