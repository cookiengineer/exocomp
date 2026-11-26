package chromium

import "context"
import "encoding/json"
import "fmt"

func createTarget(ctx context.Context, client *Client) (string, error) {

	result, err0 := client.Call(ctx, "Target.createTarget", map[string]any{"url": "about:blank"}, "")

	if err0 == nil {

		parsed := struct {
			TargetID string `json:"targetId"`
		}{}

		err1 := json.Unmarshal(result, &parsed)

		if err1 == nil && parsed.TargetID != "" {
			return parsed.TargetID, nil
		} else {
			return "", fmt.Errorf("chromium.CreateTarget: Invalid target response.")
		}

	} else {
		return "", err0
	}

}
