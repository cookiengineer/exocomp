package cdp

import "encoding/base64"
import "encoding/json"
import "fmt"
import "os"

type Page struct {
	client  *Client
	session string
}

func (page *Page) Send(method string, params any) (json.RawMessage, error) {

	return page.client.Send(method, params, page.session)

}

func (page *Page) Navigate(url string) error {

	if _, err := page.Send("Page.enable", nil); err == nil {

		_, err := page.Send("Page.navigate", map[string]any{"url": url})
		return err

	} else {
		return err
	}

}

func (page *Page) Eval(expression string) (string, error) {

	result, err := page.Send("Runtime.evaluate", map[string]any{

		"expression":    expression,
		"returnByValue": true,
		"awaitPromise":  true,
	})

	if err == nil {

		var evaluated struct {
			Result struct {
				Value any `json:"value"`
			} `json:"result"`

			ExceptionDetails *struct {
				Text string `json:"text"`
			} `json:"exceptionDetails"`
		}

		err := json.Unmarshal(result, &evaluated)

		if err == nil {

			if evaluated.ExceptionDetails == nil {

				switch value := evaluated.Result.Value.(type) {

				case nil:
					return "", nil

				case string:
					return value, nil

				default:
					encoded, _ := json.Marshal(value)
					return string(encoded), nil

				}

			} else {
				return "", fmt.Errorf("cdp.Eval: %s", evaluated.ExceptionDetails.Text)
			}

		} else {
			return "", err
		}

	} else {
		return "", err
	}

}

func (page *Page) CaptureScreenshot(path string) error {

	result, err := page.Send("Page.captureScreenshot", map[string]any{
		"format":      "png",
		"fromSurface": true,
	})

	if err == nil {

		var captured struct {
			Data string `json:"data"`
		}

		if err := json.Unmarshal(result, &captured); err == nil {

			decoded, err := base64.StdEncoding.DecodeString(captured.Data)

			if err == nil {
				return os.WriteFile(path, decoded, 0644)
			} else {
				return err
			}

		} else {
			return err
		}

	} else {
		return err
	}

}

func (page *Page) SetViewport(width int, height int) error {

	_, err := page.Send("Emulation.setDeviceMetricsOverride", map[string]any{

		"width":             width,
		"height":            height,
		"deviceScaleFactor": 1,
		"mobile":            false,
	})
	return err

}

func (page *Page) InsertText(text string) error {

	_, err := page.Send("Input.insertText", map[string]any{"text": text})
	return err

}

func (page *Page) Press(key Key) error {

	modifiers := 0

	if key.Alt == true {

		modifiers |= 1

	}

	if key.Ctrl == true {

		modifiers |= 2

	}

	if key.Meta == true {

		modifiers |= 4

	}

	if key.Shift == true {

		modifiers |= 8

	}

	down := map[string]any{

		"type":                  "keyDown",
		"key":                   key.Key,
		"code":                  key.Code,
		"windowsVirtualKeyCode": key.KeyCode,
		"nativeVirtualKeyCode":  key.KeyCode,
		"modifiers":             modifiers,
	}

	if key.Text != "" {

		down["text"] = key.Text

	}

	if _, err := page.Send("Input.dispatchKeyEvent", down); err == nil {

		up := map[string]any{

			"type":                  "keyUp",
			"key":                   key.Key,
			"code":                  key.Code,
			"windowsVirtualKeyCode": key.KeyCode,
			"nativeVirtualKeyCode":  key.KeyCode,
			"modifiers":             modifiers,
		}

		_, err := page.Send("Input.dispatchKeyEvent", up)
		return err

	} else {
		return err
	}

}

func (page *Page) Close() {

	_, _ = page.Send("Target.closeTarget", map[string]any{"targetId": ""})

}
