package browser

import "fmt"
import "net/url"

func urlHost(value string) (string, error) {

	parsed, err0 := url.Parse(value)

	if err0 == nil && parsed.Hostname() != "" {
		return parsed.Hostname(), nil
	} else {
		return "", fmt.Errorf("Invalid URL.")
	}

}
