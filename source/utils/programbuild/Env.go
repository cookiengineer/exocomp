package programbuild

func Env(environment []string, has_external bool, is_network_allowed bool) []string {

	environment = SetEnvValue(environment, "CGO_ENABLED", "0")
	environment = SetEnvValue(environment, "GOTOOLCHAIN", "local")
	environment = SetEnvValue(environment, "GOFLAGS", "")

	if has_external == true {

		environment = SetEnvValue(environment, "GO111MODULE", "on")
		environment = SetEnvValue(environment, "GOFLAGS", "-mod=readonly")

	} else {

		environment = SetEnvValue(environment, "GO111MODULE", "off")

	}

	if is_network_allowed == false {

		environment = SetEnvValue(environment, "GOPROXY", "off")

	}

	return environment

}
