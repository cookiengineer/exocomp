package chromium

import "context"
import "encoding/base64"
import "encoding/json"
import "fmt"
import "io"
import "net/http"
import "net/http/cookiejar"
import "net/url"
import "os"
import "strings"
import "sync"
import "time"

type Browser struct {
	Client        *Client
	Process       *os.Process
	UserDataDir   string
	PageSessionID string
	TargetID      string
	network_mutex *sync.RWMutex
	network       map[string]NetworkEntry
	network_order []string
}

func (browser *Browser) Close() {

	if browser.Client != nil {

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, _ = browser.Client.Call(ctx, "Browser.close", nil, "")
		cancel()
		browser.Client.Close()

	}

	if browser.Process != nil {

		browser.Process.Kill()
		browser.Process.Wait()

	}

	if browser.UserDataDir != "" {
		os.RemoveAll(browser.UserDataDir)
	}

}

func (browser *Browser) Navigate(ctx context.Context, url string) (string, error) {

	_, err0 := browser.Client.Call(ctx, "Page.navigate", map[string]any{"url": url}, browser.PageSessionID)

	if err0 == nil {

		err1 := browser.waitReady(ctx, 30*time.Second)

		if err1 == nil {

			location, err2 := browser.Eval(ctx, "location.href")

			if err2 == nil {
				return location, nil
			} else {
				return "", err2
			}

		} else {
			return "", err1
		}

	} else {
		return "", err0
	}

}

func (browser *Browser) Eval(ctx context.Context, expression string) (string, error) {

	result, err0 := browser.Client.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression":    expression,
		"awaitPromise":  true,
		"returnByValue": true,
	}, browser.PageSessionID)

	if err0 == nil {

		parsed := evaluateResult{}
		err1 := json.Unmarshal(result, &parsed)

		if err1 == nil {

			if parsed.ExceptionDetails != nil {
				return "", fmt.Errorf("chromium.Eval: %s", parsed.ExceptionDetails.Text)
			} else if parsed.Result.Type == "string" {

				value := ""

				if json.Unmarshal(parsed.Result.Value, &value) == nil {
					return value, nil
				} else {
					return "", fmt.Errorf("chromium.Eval: Cannot decode string result.")
				}

			} else if len(parsed.Result.Value) > 0 {
				return string(parsed.Result.Value), nil
			} else {
				return parsed.Result.Description, nil
			}

		} else {
			return "", fmt.Errorf("chromium.Eval: Cannot decode result.")
		}

	} else {
		return "", err0
	}

}

func (browser *Browser) Click(ctx context.Context, selector string) (bool, error) {

	selected, err0 := json.Marshal(selector)

	if err0 == nil {

		expression := fmt.Sprintf("(()=>{const e=document.querySelector(%s); if(!e) return false; e.click(); return true;})()", string(selected))
		value, err1 := browser.Eval(ctx, expression)

		if err1 == nil {
			return value == "true", nil
		} else {
			return false, err1
		}

	} else {
		return false, fmt.Errorf("chromium.Click: Cannot encode selector.")
	}

}

func (browser *Browser) Type(ctx context.Context, selector string, text string, is_submit bool) (bool, error) {

	selected, err0 := json.Marshal(selector)
	value, err1 := json.Marshal(text)

	if err0 == nil && err1 == nil {

		submit_value := "false"

		if is_submit == true {
			submit_value = "true"
		}

		expression := fmt.Sprintf("(()=>{const e=document.querySelector(%s); if(!e) return false; e.focus(); e.value=%s; e.dispatchEvent(new Event('input',{bubbles:true})); e.dispatchEvent(new Event('change',{bubbles:true})); if(%s && e.form) e.form.requestSubmit(); return true;})()", string(selected), string(value), submit_value)
		result, err2 := browser.Eval(ctx, expression)

		if err2 == nil {
			return result == "true", nil
		} else {
			return false, err2
		}

	} else {
		return false, fmt.Errorf("chromium.Type: Cannot encode parameters.")
	}

}

func (browser *Browser) Wait(ctx context.Context, selector string, timeout time.Duration) (bool, error) {

	deadline := time.Now().Add(timeout)

	for {

		expression := "document.readyState === 'complete'"

		if selector != "" {

			selected, err0 := json.Marshal(selector)

			if err0 == nil {
				expression = fmt.Sprintf("document.querySelector(%s) !== null", string(selected))
			} else {
				return false, fmt.Errorf("chromium.Wait: Cannot encode selector.")
			}

		}

		value, err1 := browser.Eval(ctx, expression)

		if err1 == nil {
			if value == "true" {
				return true, nil
			}
		} else {
			return false, err1
		}

		if time.Now().After(deadline) == true { //nolint:branch/guard
			return false, fmt.Errorf("chromium.Wait: Timeout exceeded.")
		}

		select {

		case <-ctx.Done():
			return false, fmt.Errorf("chromium.Wait: Context canceled.")

		case <-time.After(100 * time.Millisecond):
			continue

		}

	}

}

func (browser *Browser) Content(ctx context.Context, format string) (string, error) {

	if format == "html" {
		return browser.Eval(ctx, "document.documentElement.outerHTML")
	} else {
		return browser.Eval(ctx, "document.body ? document.body.innerText : ''")
	}

}

func (browser *Browser) Screenshot(ctx context.Context) ([]byte, error) {

	result, err0 := browser.Client.Call(ctx, "Page.captureScreenshot", map[string]any{
		"format":      "png",
		"fromSurface": true,
	}, browser.PageSessionID)

	if err0 == nil {

		parsed := screenshotResult{}
		err1 := json.Unmarshal(result, &parsed)

		if err1 == nil {

			data, err2 := base64.StdEncoding.DecodeString(parsed.Data)

			if err2 == nil {
				return data, nil
			} else {
				return nil, fmt.Errorf("chromium.Screenshot: Cannot decode screenshot.")
			}

		} else {
			return nil, fmt.Errorf("chromium.Screenshot: Cannot decode result.")
		}

	} else {
		return nil, err0
	}

}

func (browser *Browser) NetworkSnapshot(limit int) []NetworkEntry {

	browser.network_mutex.RLock()
	defer browser.network_mutex.RUnlock()

	result := make([]NetworkEntry, 0, len(browser.network_order))

	start := 0

	if len(browser.network_order) > limit {
		start = len(browser.network_order) - limit
	}

	for _, id := range browser.network_order[start:] {

		entry, ok := browser.network[id]

		if ok == true {
			result = append(result, entry)
		}

	}

	return result

}

func (browser *Browser) GetCookies(ctx context.Context) ([]Cookie, error) {

	result, err0 := browser.Client.Call(ctx, "Network.getAllCookies", nil, browser.PageSessionID)

	if err0 == nil {

		parsed := cookieResult{}
		err1 := json.Unmarshal(result, &parsed)

		if err1 == nil {
			return parsed.Cookies, nil
		} else {
			return nil, fmt.Errorf("chromium.GetCookies: Cannot decode cookies.")
		}

	} else {
		return nil, err0
	}

}

func (browser *Browser) SetCookies(ctx context.Context, cookies []Cookie) error {

	if len(cookies) > 0 {

		_, err0 := browser.Client.Call(ctx, "Network.setCookies", map[string]any{
			"cookies": cookies,
		}, browser.PageSessionID)

		if err0 == nil {
			return nil
		} else {
			return err0
		}

	} else {
		return nil
	}

}

func (browser *Browser) Request(ctx context.Context, method string, target_url string, headers map[string]string, body string) (Response, error) {

	cookies, err0 := browser.GetCookies(ctx)

	if err0 == nil {

		jar, err1 := cookiejar.New(nil)

		if err1 == nil {

			for _, cookie := range cookies {

				domain := strings.TrimPrefix(cookie.Domain, ".")

				if domain == "" {
					continue
				}

				cookie_url := url.URL{Scheme: "https", Host: domain, Path: cookie.Path}

				jar.SetCookies(&cookie_url, []*http.Cookie{
					{
						Name:     cookie.Name,
						Value:    cookie.Value,
						Path:     cookie.Path,
						Domain:   domain,
						Secure:   cookie.Secure,
						HttpOnly: cookie.HTTPOnly,
					},
				})

			}

			user_agent, _ := browser.Eval(ctx, "navigator.userAgent")
			request, err2 := http.NewRequestWithContext(ctx, method, target_url, strings.NewReader(body))

			if err2 == nil {

				for key, value := range headers {
					request.Header.Set(key, value)
				}

				if request.Header.Get("User-Agent") == "" && user_agent != "" {
					request.Header.Set("User-Agent", user_agent)
				}

				client := &http.Client{Jar: jar, Timeout: 30 * time.Second}
				response, err3 := client.Do(request)

				if err3 == nil {

					defer response.Body.Close()

					buffer, err4 := io.ReadAll(io.LimitReader(response.Body, 4*1024*1024+1))

					if err4 == nil {

						if len(buffer) > 4*1024*1024 {
							buffer = buffer[0 : 4*1024*1024]
						}

						updated_cookies := make([]Cookie, 0)

						for _, cookie := range jar.Cookies(response.Request.URL) {

							domain := cookie.Domain

							if domain == "" {
								domain = response.Request.URL.Hostname()
							}

							updated_cookies = append(updated_cookies, Cookie{
								Name:     cookie.Name,
								Value:    cookie.Value,
								Domain:   domain,
								Path:     cookie.Path,
								Secure:   cookie.Secure,
								HTTPOnly: cookie.HttpOnly,
							})

						}

						browser.SetCookies(ctx, updated_cookies)

						result := Response{
							Status:  response.StatusCode,
							Headers: response.Header,
							Body:    string(buffer),
							URL:     response.Request.URL.String(),
						}

						return result, nil

					} else {
						return Response{}, fmt.Errorf("chromium.Request: Cannot read response body.")
					}

				} else {
					return Response{}, fmt.Errorf("chromium.Request: Request failed.")
				}

			} else {
				return Response{}, fmt.Errorf("chromium.Request: Cannot create request.")
			}

		} else {
			return Response{}, fmt.Errorf("chromium.Request: Cannot create cookie jar.")
		}

	} else {
		return Response{}, err0
	}

}

func (browser *Browser) enableDomains(ctx context.Context) error {

	for _, method := range []string{"Page.enable", "Runtime.enable", "Network.enable"} {

		_, err0 := browser.Client.Call(ctx, method, nil, browser.PageSessionID)

		if err0 != nil {
			return err0
		}

	}

	return nil

}

func (browser *Browser) handleEvent(method string, params json.RawMessage, session_id string) {

	if session_id != browser.PageSessionID {
		return
	}

	if method == "Network.requestWillBeSent" {

		parsed := struct {
			RequestID string `json:"requestId"`
			Type      string `json:"type"`
			Request   struct {
				URL    string `json:"url"`
				Method string `json:"method"`
			} `json:"request"`
		}{}

		if json.Unmarshal(params, &parsed) == nil {

			browser.network_mutex.Lock()
			browser.network[parsed.RequestID] = NetworkEntry{
				RequestID: parsed.RequestID,
				Method:    parsed.Request.Method,
				URL:       parsed.Request.URL,
				Type:      parsed.Type,
			}
			browser.network_order = append(browser.network_order, parsed.RequestID)

			if len(browser.network_order) > 200 {

				old := browser.network_order[0]
				browser.network_order = browser.network_order[1:]
				delete(browser.network, old)

			}

			browser.network_mutex.Unlock()

		}

	} else if method == "Network.responseReceived" {

		parsed := struct {
			RequestID string `json:"requestId"`
			Type      string `json:"type"`
			Response  struct {
				Status   int    `json:"status"`
				MimeType string `json:"mimeType"`
			} `json:"response"`
		}{}

		if json.Unmarshal(params, &parsed) == nil {

			browser.network_mutex.Lock()
			entry, ok := browser.network[parsed.RequestID]

			if ok == true {

				entry.Status = parsed.Response.Status
				entry.MimeType = parsed.Response.MimeType
				entry.Type = parsed.Type
				browser.network[parsed.RequestID] = entry

			}

			browser.network_mutex.Unlock()

		}

	}

}

func (browser *Browser) waitReady(ctx context.Context, timeout time.Duration) error {

	deadline := time.Now().Add(timeout)

	for {

		value, err0 := browser.Eval(ctx, "document.readyState")

		if err0 == nil && value == "complete" {
			return nil
		} else if time.Now().After(deadline) == true { //nolint:branch/guard
			return fmt.Errorf("chromium.Navigate: Page load timeout.")
		}

		time.Sleep(100 * time.Millisecond)

	}

}
