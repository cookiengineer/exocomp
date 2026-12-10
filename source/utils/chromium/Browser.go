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
	Client            *Client
	Process           *os.Process
	UserDataDir       string
	PageSessionID     string
	TargetID          string
	network_mutex     *sync.RWMutex
	network           map[string]NetworkEntry
	network_order     []string
	intercept_mutex   *sync.RWMutex
	intercept_rules   []InterceptRule
	intercept_entries []InterceptEntry
	intercept_queue   chan fetchRequestPaused
	intercept_done    chan struct{}
	intercept_once    sync.Once
	intercept_started bool
	intercept_next_id int
}

func (browser *Browser) Close() {

	if browser.Client != nil {

		browser.disableInterception()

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

		if time.Now().After(deadline) == true {
			return false, fmt.Errorf("chromium.Wait: Timeout exceeded.")
		} else {

			select {

			case <-ctx.Done():
				return false, fmt.Errorf("chromium.Wait: Context canceled.")

			case <-time.After(100 * time.Millisecond):
				continue

			}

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

	if method == "Fetch.requestPaused" {

		parsed := fetchRequestPaused{}

		if json.Unmarshal(params, &parsed) == nil {

			select {

			case browser.intercept_queue <- parsed:
				// queued for the interception worker

			default:
				go func() { browser.intercept_queue <- parsed }()

			}

		}

	} else if method == "Network.requestWillBeSent" {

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
		} else if time.Now().After(deadline) == true {
			return fmt.Errorf("chromium.Navigate: Page load timeout.")
		}

		time.Sleep(100 * time.Millisecond)

	}

}
func (browser *Browser) AddInterceptRule(ctx context.Context, rule InterceptRule) (string, error) {

	browser.intercept_mutex.Lock()

	if rule.ID == "" {

		rule.ID = fmt.Sprintf("rule-%d", browser.intercept_next_id)
		browser.intercept_next_id++

	}

	browser.intercept_rules = append(browser.intercept_rules, rule)
	first := browser.intercept_started == false
	browser.intercept_started = true

	browser.intercept_mutex.Unlock()

	if first == true {

		patterns := []map[string]string{
			{"urlPattern": "*", "requestStage": "Request"},
			{"urlPattern": "*", "requestStage": "Response"},
		}

		_, err0 := browser.Client.Call(ctx, "Fetch.enable", map[string]any{"patterns": patterns}, browser.PageSessionID)

		if err0 != nil {

			browser.intercept_mutex.Lock()
			browser.intercept_started = false
			browser.intercept_rules = make([]InterceptRule, 0)
			browser.intercept_mutex.Unlock()
			return "", err0

		}

	}

	return rule.ID, nil

}

func (browser *Browser) RemoveInterceptRule(ctx context.Context, id string) error {

	browser.intercept_mutex.Lock()

	remaining := make([]InterceptRule, 0, len(browser.intercept_rules))

	for _, rule := range browser.intercept_rules {

		if id == "" || rule.ID == id {
			continue
		}

		remaining = append(remaining, rule)

	}

	browser.intercept_rules = remaining
	disable := len(remaining) == 0 && browser.intercept_started == true

	if disable == true {

		browser.intercept_started = false

	}

	browser.intercept_mutex.Unlock()

	if disable == true {

		_, err0 := browser.Client.Call(ctx, "Fetch.disable", nil, browser.PageSessionID)
		return err0

	}

	return nil

}

func (browser *Browser) InterceptEntries(limit int) []InterceptEntry {

	browser.intercept_mutex.RLock()
	defer browser.intercept_mutex.RUnlock()

	if limit <= 0 || limit > len(browser.intercept_entries) {

		limit = len(browser.intercept_entries)

	}

	start := len(browser.intercept_entries) - limit

	result := make([]InterceptEntry, 0, limit)

	for _, entry := range browser.intercept_entries[start:] {

		result = append(result, entry)

	}

	return result

}

func (browser *Browser) disableInterception() {

	browser.intercept_mutex.Lock()

	started := browser.intercept_started
	browser.intercept_started = false
	browser.intercept_rules = make([]InterceptRule, 0)

	browser.intercept_mutex.Unlock()

	if started == true && browser.Client != nil {

		ctx, cancel := context.WithTimeout(context.Background(), 2*timeSecond())
		_, _ = browser.Client.Call(ctx, "Fetch.disable", nil, browser.PageSessionID)
		cancel()

	}

	browser.intercept_once.Do(func() {
		close(browser.intercept_done)
	})

}

func (browser *Browser) interceptLoop() {

	for {

		select {

		case <-browser.intercept_done:
			return

		case event := <-browser.intercept_queue:

			ctx, cancel := context.WithTimeout(context.Background(), 10*timeSecond())
			browser.handleFetchRequestPaused(ctx, event)
			cancel()

		}

	}

}

func (browser *Browser) handleFetchRequestPaused(ctx context.Context, event fetchRequestPaused) {

	stage := "request"

	if event.ResponseStatusCode != 0 || event.ResponseErrorReason != "" {
		stage = "response"
	}

	rule, is_found := browser.findInterceptRule(event.Request.URL, stage, event.ResourceType)
	entry := InterceptEntry{
		URL:             event.Request.URL,
		Stage:           stage,
		Method:          event.Request.Method,
		Status:          event.ResponseStatusCode,
		RequestHeaders:  copyHeaderMap(event.Request.Headers),
		ResponseHeaders: headerMapFromEntries(event.ResponseHeaders),
		RequestBody:     event.Request.PostData,
	}

	if is_found == true {
		entry.RuleID = rule.ID
	}

	var err error

	if stage == "request" {
		entry, err = browser.handleFetchRequest(ctx, event, rule, is_found, entry)
	} else {
		entry, err = browser.handleFetchResponse(ctx, event, rule, is_found, entry)
	}

	if err != nil {
		entry.Error = err.Error()
	}

	browser.recordInterceptEntry(entry)

}

func (browser *Browser) findInterceptRule(url string, stage string, resource_type string) (InterceptRule, bool) {

	browser.intercept_mutex.RLock()
	defer browser.intercept_mutex.RUnlock()

	for _, rule := range browser.intercept_rules {

		if matchesInterceptRule(rule, url, stage, resource_type) == true {
			return rule, true
		}

	}

	return InterceptRule{}, false

}

func (browser *Browser) recordInterceptEntry(entry InterceptEntry) {

	if len(entry.RequestBody) > 64*1024 {
		entry.RequestBody = entry.RequestBody[0 : 64*1024]
	}

	if len(entry.ResponseBody) > 64*1024 {
		entry.ResponseBody = entry.ResponseBody[0 : 64*1024]
	}

	browser.intercept_mutex.Lock()
	defer browser.intercept_mutex.Unlock()

	browser.intercept_entries = append(browser.intercept_entries, entry)

	if len(browser.intercept_entries) > interceptMaxEntries {
		browser.intercept_entries = browser.intercept_entries[len(browser.intercept_entries)-interceptMaxEntries:]
	}

}

func (browser *Browser) handleFetchRequest(ctx context.Context, event fetchRequestPaused, rule InterceptRule, is_found bool, entry InterceptEntry) (InterceptEntry, error) {

	params := map[string]any{
		"requestId": event.RequestID,
	}

	if is_found == true {

		if rule.RewriteURL != "" {
			params["url"] = rule.RewriteURL
		}

		if rule.Method != "" {
			params["method"] = rule.Method
		}

		if rule.Body != "" {
			params["postData"] = base64.StdEncoding.EncodeToString([]byte(rule.Body))
		}

		if len(rule.SetHeaders) > 0 || len(rule.RemoveHeaders) > 0 {

			headers := applyHeaderChanges(event.Request.Headers, rule.SetHeaders, rule.RemoveHeaders)
			params["headers"] = headerEntriesFromMap(headers)
			entry.RequestHeaders = copyHeaderMap(headers)

		}

	}

	_, err0 := browser.Client.Call(ctx, "Fetch.continueRequest", params, browser.PageSessionID)

	if err0 == nil {

		if is_found == true && rule.Body != "" {
			entry.RequestBody = rule.Body
		}

		return entry, nil

	} else {

		fallback := map[string]any{"requestId": event.RequestID}
		_, err1 := browser.Client.Call(ctx, "Fetch.continueRequest", fallback, browser.PageSessionID)

		if err1 != nil {
			browser.failPausedRequest(ctx, event.RequestID)
		}

		return entry, err0

	}

}

func (browser *Browser) handleFetchResponse(ctx context.Context, event fetchRequestPaused, rule InterceptRule, is_found bool, entry InterceptEntry) (InterceptEntry, error) {

	if is_found == true && rule.ResponseBody != "" {
		return browser.fulfillFetchResponse(ctx, event, rule, entry)
	} else {

		params := map[string]any{
			"requestId": event.RequestID,
		}

		if is_found == true && (rule.Status > 0 || len(rule.SetHeaders) > 0 || len(rule.RemoveHeaders) > 0) {

			headers := applyHeaderChanges(headerMapFromEntries(event.ResponseHeaders), rule.SetHeaders, rule.RemoveHeaders)
			status := event.ResponseStatusCode

			if rule.Status > 0 {
				status = rule.Status
			}

			params["responseCode"] = status
			params["responseHeaders"] = headerEntriesFromMap(headers)
			entry.ResponseHeaders = headerMapFromEntries(headerEntriesFromMap(headers))
			entry.Status = status

		}

		_, err0 := browser.Client.Call(ctx, "Fetch.continueResponse", params, browser.PageSessionID)

		if err0 == nil {

			return entry, nil
		} else {

			browser.failPausedRequest(ctx, event.RequestID)
			return entry, err0

		}

	}

}

func (browser *Browser) fulfillFetchResponse(ctx context.Context, event fetchRequestPaused, rule InterceptRule, entry InterceptEntry) (InterceptEntry, error) {

	headers := applyHeaderChanges(headerMapFromEntries(event.ResponseHeaders), rule.SetHeaders, rule.RemoveHeaders)
	removeHeaderCaseInsensitive(headers, []string{"Content-Length", "Content-Encoding"})

	status := event.ResponseStatusCode

	if rule.Status > 0 {
		status = rule.Status
	}

	params := map[string]any{
		"requestId":       event.RequestID,
		"responseCode":    status,
		"responseHeaders": headerEntriesFromMap(headers),
		"body":            base64.StdEncoding.EncodeToString([]byte(rule.ResponseBody)),
	}

	_, err3 := browser.Client.Call(ctx, "Fetch.fulfillRequest", params, browser.PageSessionID)

	if err3 == nil {

		entry.Status = status
		entry.ResponseHeaders = headerMapFromEntries(headerEntriesFromMap(headers))
		entry.ResponseBody = rule.ResponseBody

		return entry, nil

	} else {
		return entry, err3
	}

}

func (browser *Browser) failPausedRequest(ctx context.Context, request_id string) {

	_, _ = browser.Client.Call(ctx, "Fetch.failRequest", map[string]any{
		"requestId":   request_id,
		"errorReason": "Failed",
	}, browser.PageSessionID)

}
