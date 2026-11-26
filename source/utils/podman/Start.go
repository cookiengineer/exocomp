package podman

import "time"

func Start(name string) error {

	_, err := runPodman([]string{"start", name}, 30*time.Second, 0, name, "")

	return err

}
