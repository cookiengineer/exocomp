package sandbox

import utils_env "exocomp/utils/env"
import "os"
import "path/filepath"

// prepareSandboxEnv prepares the private runtime environment for a sandboxed
// program. It returns the environment and the runtime paths that must be
// granted to the sandbox helper.
func prepareSandboxEnv(sandbox string) ([]string, []string, error) {

	base, err0 := sandboxRuntimeDir(sandbox)

	if err0 == nil {

		home := filepath.Join(base, "home")
		tmp := filepath.Join(base, "tmp")
		cache := filepath.Join(base, "cache")
		config := filepath.Join(base, "config")
		data := filepath.Join(base, "data")
		state := filepath.Join(base, "state")
		gopath := filepath.Join(base, "gopath")

		directories := []string{
			base,
			home,
			tmp,
			cache,
			config,
			data,
			state,
			gopath,
			filepath.Join(gopath, "pkg", "mod"),
		}

		err1 := prepareSandboxDirectories(directories)

		if err1 == nil {

			environment := os.Environ()

			environment = utils_env.Set(environment, "HOME", home)
			environment = utils_env.Set(environment, "XDG_CACHE_HOME", cache)
			environment = utils_env.Set(environment, "XDG_CONFIG_HOME", config)
			environment = utils_env.Set(environment, "XDG_DATA_HOME", data)
			environment = utils_env.Set(environment, "XDG_STATE_HOME", state)
			environment = utils_env.Set(environment, "XDG_RUNTIME_DIR", state)
			environment = utils_env.Set(environment, "TMPDIR", tmp)
			environment = utils_env.Set(environment, "TMP", tmp)
			environment = utils_env.Set(environment, "TEMP", tmp)
			environment = utils_env.Set(environment, "GOCACHE", cache)
			environment = utils_env.Set(environment, "GOTMPDIR", tmp)
			environment = utils_env.Set(environment, "GOPATH", gopath)
			environment = utils_env.Set(environment, "GOMODCACHE", filepath.Join(gopath, "pkg", "mod"))
			environment = utils_env.Set(environment, "GOENV", "off")
			environment = utils_env.Set(environment, "GOTOOLCHAIN", "local")
			environment = utils_env.Unset(environment, "EXOCOMP_SANDBOX")
			environment = utils_env.Unset(environment, "SSH_AUTH_SOCK")
			environment = utils_env.Unset(environment, "SSH_AGENT_PID")
			environment = utils_env.Unset(environment, "GPG_AGENT_INFO")
			environment = utils_env.Unset(environment, "DBUS_SESSION_BUS_ADDRESS")
			environment = utils_env.Unset(environment, "KRB5CCNAME")
			environment = utils_env.Unset(environment, "DISPLAY")
			environment = utils_env.Unset(environment, "WAYLAND_DISPLAY")

			for _, name := range secretEnvironmentVariables {
				environment = utils_env.Unset(environment, name)
			}

			return environment, []string{base}, nil

		} else {
			return nil, nil, err1
		}

	} else {
		return nil, nil, err0
	}

}
