package sarif

import "net/url"
import "path/filepath"
import "strconv"
import "strings"

func ResultEndpoint(result Result, sandbox string) string {

	if len(result.Locations) == 0 {
		return ""
	} else {

		location := result.Locations[0].PhysicalLocation
		uri := strings.TrimSpace(location.ArtifactLocation.URI)

		if uri == "" {
			return ""
		} else {

			path := uri

			if strings.HasPrefix(uri, "file://") == true {

				if parsed, err := url.Parse(uri); err == nil {
					path = parsed.Path
				}

			}

			if filepath.IsAbs(path) == true && sandbox != "" {

				sandbox_abs, err0 := filepath.Abs(sandbox)

				if err0 != nil {
					path = filepath.Base(path)
				} else if relative, err1 := filepath.Rel(sandbox_abs, path); err1 == nil {

					if relative != ".." && strings.HasPrefix(relative, ".."+string(filepath.Separator)) == false {
						path = relative
					} else {
						path = filepath.Base(path)
					}

				} else {
					path = filepath.Base(path)
				}

			}

			path = filepath.ToSlash(path)

			if location.Region.StartLine > 0 {

				path = path + ":" + strconv.Itoa(location.Region.StartLine)

				if location.Region.StartColumn > 0 {
					path = path + ":" + strconv.Itoa(location.Region.StartColumn)
				}

			}

			return limitText(path, maxEndpoint)

		}

	}

}
