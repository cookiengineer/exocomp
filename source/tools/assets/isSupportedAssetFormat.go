package assets

func isSupportedAssetFormat(format string) bool {

	switch format {

	case "httpx", "naabu", "subfinder", "dnsx", "tlsx", "katana", "gobuster", "urlfinder", "ffuf", "fingerprintx":
		return true

	default:
		return false

	}

}
