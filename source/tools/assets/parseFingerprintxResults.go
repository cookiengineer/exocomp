package assets

import "exocomp/types"
import "encoding/json"
import "net"
import "strconv"
import "strings"

func parseFingerprintxResults(data []byte, in_scope bool) ([]types.Asset, int, error) {

	trimmed := strings.TrimSpace(string(data))

	if trimmed == "" {
		return make([]types.Asset, 0), 0, nil
	} else {

		result := make([]types.Asset, 0)
		invalid := 0

		for _, raw := range strings.Split(trimmed, "\n") {

			raw = strings.TrimSpace(raw)

			if raw == "" || strings.HasPrefix(raw, "#") == true {
				continue
			}

			parsed := fingerprintxImportLine{}

			if err := json.Unmarshal([]byte(raw), &parsed); err != nil {

				invalid++
				continue

			}

			if net.ParseIP(parsed.IP) == nil || parsed.Port <= 0 || parsed.Port > 65535 || parsed.Service == "" {

				invalid++
				continue

			}

			host_port := net.JoinHostPort(parsed.IP, strconv.Itoa(parsed.Port))

			port_asset := newImportedAsset(types.AssetTypePort, host_port, "fingerprintx", in_scope)
			port_asset.IP = parsed.IP
			port_asset.Port = parsed.Port
			port_asset.Props = map[string]string{
				"service": parsed.Service,
			}

			if parsed.Transport != "" {
				port_asset.Props["transport"] = parsed.Transport
			}

			if parsed.Service == "https" || parsed.Service == "tls" {
				port_asset.Props["tls"] = "true"
			}

			service_value := parsed.Service + "://" + host_port
			service_asset := newImportedAsset(types.AssetTypeService, service_value, "fingerprintx", in_scope)
			service_asset.IP = parsed.IP
			service_asset.Port = parsed.Port
			service_asset.Props = map[string]string{
				"service": parsed.Service,
			}

			if parsed.Transport != "" {
				service_asset.Props["transport"] = parsed.Transport
			}

			if parsed.Metadata.Version != "" {
				service_asset.Props["version"] = parsed.Metadata.Version
			}

			if parsed.Metadata.Status != "" {
				service_asset.Props["status"] = parsed.Metadata.Status
			}

			if parsed.Metadata.StatusCode > 0 {
				service_asset.Props["status_code"] = strconv.Itoa(parsed.Metadata.StatusCode)
			}

			server := firstHeaderValue(parsed.Metadata.ResponseHeaders, "Server")

			if server != "" {
				service_asset.Props["server"] = server
			}

			result = append(result, port_asset, service_asset)

			if parsed.Service == "http" || parsed.Service == "https" {

				scheme := parsed.Service
				url_value := scheme + "://" + host_port
				url_asset := newImportedAsset(types.AssetTypeURL, url_value, "fingerprintx", in_scope)
				url_asset.URL = url_value
				url_asset.IP = parsed.IP
				url_asset.Port = parsed.Port
				url_asset.Props = map[string]string{}

				if parsed.Metadata.StatusCode > 0 {
					url_asset.Props["status_code"] = strconv.Itoa(parsed.Metadata.StatusCode)
				}

				result = append(result, url_asset)

			}

			if server != "" {

				technology_asset := newImportedAsset(types.AssetTypeTechnology, server, "fingerprintx", in_scope)
				technology_asset.IP = parsed.IP
				technology_asset.Port = parsed.Port
				technology_asset.Props = map[string]string{
					"service": parsed.Service,
				}

				result = append(result, technology_asset)

			}

		}

		return result, invalid, nil

	}

}
