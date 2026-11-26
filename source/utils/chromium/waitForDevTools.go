package chromium

import "fmt"
import "time"

func waitForDevTools(user_data_dir string, timeout time.Duration) (string, string, error) {

	deadline := time.Now().Add(timeout)

	for {

		port, path, err0 := readDevToolsActivePort(user_data_dir)

		if err0 == nil {
			return port, path, nil
		} else if time.Now().After(deadline) == true {
			return "", "", fmt.Errorf("chromium.Open: Chromium did not expose a DevTools port.")
		}

		time.Sleep(100 * time.Millisecond)

	}

}
