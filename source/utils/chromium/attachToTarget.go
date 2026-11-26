package chromium

import "context"
import "encoding/json"
import "fmt"

func attachToTarget(ctx context.Context, client *Client, target_id string) (string, error) {

	result, err0 := client.Call(ctx, "Target.attachToTarget", map[string]any{
		"targetId": target_id,
		"flatten":  true,
	}, "")

	if err0 == nil {

		parsed := struct {
			SessionID string `json:"sessionId"`
		}{}

		err1 := json.Unmarshal(result, &parsed)

		if err1 == nil && parsed.SessionID != "" {
			return parsed.SessionID, nil
		} else {
			return "", fmt.Errorf("chromium.AttachToTarget: Invalid session response.")
		}

	} else {
		return "", err0
	}

}
