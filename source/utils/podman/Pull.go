package podman

import "time"

func Pull(image string) error {

	_, err0 := execute([]string{"pull", image}, 10*time.Minute, 0, "", image)

	if err0 == nil {
		return nil
	} else {
		return err0
	}

}
