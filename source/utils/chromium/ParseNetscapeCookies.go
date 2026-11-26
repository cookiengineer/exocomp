package chromium

import "fmt"
import "strconv"
import "strings"

func ParseNetscapeCookies(content string) ([]Cookie, error) {

	cookies := make([]Cookie, 0)

	for _, line := range strings.Split(content, "\n") {

		line = strings.TrimSpace(line)
		http_only := false

		if strings.HasPrefix(line, "#HttpOnly_") == true {

			line = strings.TrimPrefix(line, "#HttpOnly_")
			http_only = true

		} else if line == "" || strings.HasPrefix(line, "#") == true {
			continue
		}

		parts := strings.Split(line, "\t")

		if len(parts) < 7 {
			continue
		}

		expires := float64(0)

		if value, err0 := strconv.ParseInt(strings.TrimSpace(parts[4]), 10, 64); err0 == nil && value > 0 {
			expires = float64(value)
		}

		cookies = append(cookies, Cookie{
			Domain:   strings.TrimSpace(parts[0]),
			Path:     strings.TrimSpace(parts[2]),
			Secure:   strings.ToUpper(strings.TrimSpace(parts[3])) == "TRUE",
			HTTPOnly: http_only,
			Expires:  expires,
			Name:     strings.TrimSpace(parts[5]),
			Value:    strings.TrimSpace(parts[6]),
		})

	}

	if len(cookies) > 0 {
		return cookies, nil
	} else {
		return nil, fmt.Errorf("chromium.ParseNetscapeCookies: No cookies found.")
	}

}
