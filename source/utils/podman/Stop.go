package podman

import "time"

func Stop(name string) error {

	_, err := runPodman([]string{"stop", name}, 30*time.Second, 0, name, "")

	return err

}
