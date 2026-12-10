package harness

import net_url "net/url"

func mockURL(raw string) *net_url.URL {

	parsed, err := net_url.Parse(raw)

	if err == nil {
		return parsed
	} else {
		return nil
	}

}
