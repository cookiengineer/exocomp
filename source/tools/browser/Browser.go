package browser

import "exocomp/schemas"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_chromium "exocomp/utils/chromium"
import utils_findings "exocomp/utils/findings"
import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "context"
import "fmt"
import "os"
import "slices"
import "sort"
import "strings"
import "sync"
import "time"

const (
	browserMaxSessions = 4
	browserSessionTTL  = 30 * time.Minute
	browserMaxLogs     = 1024 * 1024
)

type browserSession struct {
	Browser *utils_chromium.Browser
	Started time.Time
}

type Browser struct {
	Methods      []string
	Playground   string
	Sandbox      string
	AgentName    string
	Capabilities *utils_capabilities.Set
	mutex        *sync.RWMutex
	sessions     map[string]*browserSession
}

func NewBrowser(methods []string, playground string, sandbox string, agent_name string, capabilities *utils_capabilities.Set) *Browser {

	return &Browser{
		Methods:      methods,
		Playground:   playground,
		Sandbox:      sandbox,
		AgentName:    agent_name,
		Capabilities: capabilities,
		mutex:        &sync.RWMutex{},
		sessions:     make(map[string]*browserSession),
	}

}

func (tool *Browser) Name() string {
	return "browser"
}

func (tool *Browser) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == true {

		parsed := utils_chat.Arguments(arguments)

		if method == "Open" {

			return tool.Open(parsed)

		} else if method == "Close" {

			id, ok := parsed.String("session_id")

			if ok == true {
				return tool.Close(id)
			} else {
				return "", fmt.Errorf("browser.%s: Invalid parameter \"session_id\" is not a string.", method)
			}

		} else if method == "List" {

			return tool.List()

		} else if method == "Navigate" {

			return tool.Navigate(parsed)

		} else if method == "Content" {

			return tool.Content(parsed)

		} else if method == "Eval" {

			return tool.Eval(parsed)

		} else if method == "Click" {

			return tool.Click(parsed)

		} else if method == "Type" {

			return tool.Type(parsed)

		} else if method == "Wait" {

			return tool.Wait(parsed)

		} else if method == "Network" {

			return tool.Network(parsed)

		} else if method == "Request" {

			return tool.Request(parsed)

		} else if method == "Intercept" {

			return tool.Intercept(parsed)

		} else if method == "InterceptList" {

			return tool.InterceptList(parsed)

		} else if method == "InterceptDisable" {

			return tool.InterceptDisable(parsed)

		} else if method == "Screenshot" {

			return tool.Screenshot(parsed)

		} else if method == "CookiesList" {

			return tool.CookiesList(parsed)

		} else if method == "CookiesImport" {

			return tool.CookiesImport(parsed)

		} else if method == "CookiesExport" {

			return tool.CookiesExport(parsed)

		} else {
			return "", fmt.Errorf("browser.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("browser.%s: Method not allowed.", method)
	}

}

func (tool *Browser) GetContent(id string) (any, error) {

	tool.mutex.RLock()
	defer tool.mutex.RUnlock()

	session, ok := tool.sessions[id]

	if ok == true {
		return session.Browser, nil
	} else {
		return nil, fmt.Errorf("browser.Get: No session found with the ID \"%s\".", id)
	}

}

func (tool *Browser) GetContentIdentifiers() []string {

	tool.mutex.RLock()
	defer tool.mutex.RUnlock()

	result := make([]string, 0, len(tool.sessions))

	for id := range tool.sessions {
		result = append(result, id)
	}

	sort.Strings(result)

	return result

}

func (tool *Browser) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Browser) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range BrowserSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Browser) Open(arguments utils_chat.Arguments) (string, error) {

	url, _ := arguments.String("url")

	tool.mutex.Lock()

	expired := tool.expiredSessions()

	if len(tool.sessions) >= browserMaxSessions {

		tool.mutex.Unlock()
		closeBrowserSessions(expired)
		return "", fmt.Errorf("browser.Open: Session limit reached (%d active sessions). Close a session first.", browserMaxSessions)

	}

	session_id := generateBrowserSessionID()

	tool.mutex.Unlock()

	closeBrowserSessions(expired)

	chromium_path, err0 := utils_chromium.FindChromium()

	if err0 == nil {

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		browser, err1 := utils_chromium.Open(ctx, tool.Sandbox, chromium_path, tool.Capabilities, session_id)

		if err1 == nil {

			if url != "" {

				_, err2 := browser.Navigate(ctx, url)

				if err2 != nil {

					browser.Close()
					return "", err2

				}

			}

			tool.mutex.Lock()
			tool.sessions[session_id] = &browserSession{Browser: browser, Started: time.Now()}
			tool.mutex.Unlock()

			return fmt.Sprintf("browser.Open: Session \"%s\" opened.", session_id), nil

		} else {
			return "", err1
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Close(id string) (string, error) {

	tool.mutex.Lock()
	session, ok := tool.sessions[id]

	if ok == true {
		delete(tool.sessions, id)
	}

	tool.mutex.Unlock()

	if ok == true {

		session.Browser.Close()

		return fmt.Sprintf("browser.Close: Session \"%s\" closed.", id), nil

	} else {
		return "", fmt.Errorf("browser.Close: Session \"%s\" does not exist.", id)
	}

}

func (tool *Browser) List() (string, error) {

	tool.mutex.Lock()

	expired := tool.expiredSessions()
	ids := make([]string, 0, len(tool.sessions))

	for id := range tool.sessions {
		ids = append(ids, id)
	}

	tool.mutex.Unlock()

	closeBrowserSessions(expired)

	sort.Strings(ids)

	lines := make([]string, 0, len(ids))

	for _, id := range ids {
		lines = append(lines, fmt.Sprintf("- Session: %s", id))
	}

	result := make([]string, 0)
	result = append(result, fmt.Sprintf("browser.List: %d sessions.", len(lines)))
	result = append(result, lines...)

	return strings.Join(result, "\n"), nil

}

func (tool *Browser) Navigate(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		url, ok := arguments.String("url")

		if ok == true {

			timeout_seconds := 60

			if value, ok := arguments.Int("timeout_seconds"); ok == true && value > 0 {
				timeout_seconds = value
			}

			ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout_seconds)*time.Second)
			defer cancel()

			location, err1 := session.Browser.Navigate(ctx, url)

			if err1 == nil {
				return fmt.Sprintf("browser.Navigate: %s", location), nil
			} else {
				return "", err1
			}

		} else {
			return "", fmt.Errorf("browser.Navigate: Invalid parameter \"url\" is not a string.")
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Content(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		format := "text"

		if value, ok := arguments.String("format"); ok == true {
			format = strings.ToLower(strings.TrimSpace(value))
		}

		if format != "html" && format != "text" {
			return "", fmt.Errorf("browser.Content: Invalid parameter \"format\".")
		} else {

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			content, err1 := session.Browser.Content(ctx, format)

			if err1 == nil {
				return utils_findings.LimitText(content, 256*1024), nil
			} else {
				return "", err1
			}

		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Eval(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		expression, ok := arguments.String("expression")

		if ok == true {

			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()

			value, err1 := session.Browser.Eval(ctx, expression)

			if err1 == nil {
				return utils_findings.LimitText(value, 256*1024), nil
			} else {
				return "", err1
			}

		} else {
			return "", fmt.Errorf("browser.Eval: Invalid parameter \"expression\" is not a string.")
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Click(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		selector, ok := arguments.String("selector")

		if ok == true {

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			clicked, err1 := session.Browser.Click(ctx, selector)

			if err1 == nil {
				return fmt.Sprintf("browser.Click: clicked=%t", clicked), nil
			} else {
				return "", err1
			}

		} else {
			return "", fmt.Errorf("browser.Click: Invalid parameter \"selector\" is not a string.")
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Type(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		selector, ok1 := arguments.String("selector")
		text, ok2 := arguments.String("text")

		if ok1 == true && ok2 == true {

			is_submit, _ := arguments.Bool("submit")

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			typed, err1 := session.Browser.Type(ctx, selector, text, is_submit)

			if err1 == nil {
				return fmt.Sprintf("browser.Type: typed=%t", typed), nil
			} else {
				return "", err1
			}

		} else {
			return "", fmt.Errorf("browser.Type: Invalid parameters \"selector\" and \"text\" are required.")
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Wait(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		selector, _ := arguments.String("selector")
		timeout_seconds := 10

		if value, ok := arguments.Int("timeout_seconds"); ok == true && value > 0 {
			timeout_seconds = value
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout_seconds+5)*time.Second)
		defer cancel()

		found, err1 := session.Browser.Wait(ctx, selector, time.Duration(timeout_seconds)*time.Second)

		if err1 == nil {
			return fmt.Sprintf("browser.Wait: found=%t", found), nil
		} else {
			return "", err1
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Network(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		limit := 50

		if value, ok := arguments.Int("limit"); ok == true && value > 0 {
			limit = value
		}

		if limit > 200 {
			limit = 200
		}

		entries := session.Browser.NetworkSnapshot(limit)
		lines := make([]string, 0, len(entries))

		for _, entry := range entries {

			line := fmt.Sprintf("- %s %s", entry.Method, entry.URL)

			if entry.Status != 0 {
				line = line + fmt.Sprintf(" -> %d", entry.Status)
			}

			if entry.MimeType != "" {
				line = line + fmt.Sprintf(" (%s)", entry.MimeType)
			}

			lines = append(lines, line)

		}

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("browser.Network: %d entries.", len(lines)))
		result = append(result, lines...)

		return strings.Join(result, "\n"), nil

	} else {
		return "", err0
	}

}

func (tool *Browser) Request(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		method := "GET"

		if value, ok := arguments.String("method"); ok == true {
			method = strings.ToUpper(strings.TrimSpace(value))
		}

		url, ok := arguments.String("url")

		if ok == true {

			headers := make(map[string]string)

			if values, ok := arguments.Object("headers"); ok == true {

				for key, value := range values {

					if text, ok := value.(string); ok == true {
						headers[key] = text
					}

				}

			}

			body, _ := arguments.String("body")
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()

			response, err1 := session.Browser.Request(ctx, method, url, headers, body)

			if err1 == nil {

				lines := []string{
					fmt.Sprintf("browser.Request: %d %s", response.Status, response.URL),
				}

				for key, values := range response.Headers {
					lines = append(lines, fmt.Sprintf("%s: %s", key, strings.Join(values, ", ")))
				}

				lines = append(lines, "")
				lines = append(lines, utils_findings.LimitText(response.Body, 256*1024))

				return strings.Join(lines, "\n"), nil

			} else {
				return "", err1
			}

		} else {
			return "", fmt.Errorf("browser.Request: Invalid parameter \"url\" is not a string.")
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Screenshot(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		data, err1 := session.Browser.Screenshot(ctx)

		if err1 == nil {

			session_id, _ := arguments.String("session_id")
			path := "./work/screenshots/" + session_id + ".png"

			if value, ok := arguments.String("path"); ok == true && strings.TrimSpace(value) != "" {
				path = value
			}

			resolved, err2 := utils_sandbox.ResolvePath(tool.Sandbox, path)

			if err2 == nil {

				err3 := utils_fs.WriteFileAtomic(resolved, data, 0600)

				if err3 == nil {
					return fmt.Sprintf("browser.Screenshot: Screenshot written to \"%s\".", path), nil
				} else {
					return "", fmt.Errorf("browser.Screenshot: Cannot write screenshot.")
				}

			} else {
				return "", fmt.Errorf("browser.Screenshot: Cannot resolve screenshot path.")
			}

		} else {
			return "", err1
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) CookiesList(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		cookies, err1 := session.Browser.GetCookies(ctx)

		if err1 == nil {

			lines := make([]string, 0, len(cookies))

			for _, cookie := range cookies {
				lines = append(lines, fmt.Sprintf("- %s=%s, domain=%s, path=%s, secure=%t, http_only=%t", cookie.Name, "[REDACTED]", cookie.Domain, cookie.Path, cookie.Secure, cookie.HTTPOnly))
			}

			result := make([]string, 0)
			result = append(result, fmt.Sprintf("browser.Cookies.List: %d cookies.", len(lines)))
			result = append(result, lines...)

			return strings.Join(result, "\n"), nil

		} else {
			return "", err1
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) CookiesImport(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		path, ok := arguments.String("path")

		if ok == true {

			resolved, err1 := utils_sandbox.ResolvePath(tool.Sandbox, path)

			if err1 == nil {

				stat, err2 := os.Stat(resolved)

				if err2 == nil && stat.Size() <= browserMaxLogs {

					buffer, err3 := os.ReadFile(resolved)

					if err3 == nil {

						cookies, err4 := utils_chromium.ParseNetscapeCookies(string(buffer))

						if err4 == nil {

							ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
							defer cancel()

							err5 := session.Browser.SetCookies(ctx, cookies)

							if err5 == nil {
								return fmt.Sprintf("browser.Cookies.Import: Imported %d cookies.", len(cookies)), nil
							} else {
								return "", err5
							}

						} else {
							return "", err4
						}

					} else {
						return "", fmt.Errorf("browser.Cookies.Import: Cannot read cookie file.")
					}

				} else {
					return "", fmt.Errorf("browser.Cookies.Import: Cookie file is missing or too large.")
				}

			} else {
				return "", fmt.Errorf("browser.Cookies.Import: Cannot resolve cookie file.")
			}

		} else {
			return "", fmt.Errorf("browser.Cookies.Import: Invalid parameter \"path\" is not a string.")
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) CookiesExport(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		cookies, err1 := session.Browser.GetCookies(ctx)

		if err1 == nil {

			session_id, _ := arguments.String("session_id")
			path := "./work/sessions/" + session_id + ".cookies.txt"

			if value, ok := arguments.String("path"); ok == true && strings.TrimSpace(value) != "" {
				path = value
			}

			resolved, err2 := utils_sandbox.ResolvePath(tool.Sandbox, path)

			if err2 == nil {

				err3 := utils_fs.WriteFileAtomic(resolved, []byte(utils_chromium.FormatNetscapeCookies(cookies)), 0600)

				if err3 == nil {
					return fmt.Sprintf("browser.Cookies.Export: Exported %d cookies to \"%s\".", len(cookies), path), nil
				} else {
					return "", fmt.Errorf("browser.Cookies.Export: Cannot write cookie file.")
				}

			} else {
				return "", fmt.Errorf("browser.Cookies.Export: Cannot resolve cookie path.")
			}

		} else {
			return "", err1
		}

	} else {
		return "", err0
	}

}

func (tool *Browser) Destroy() {

	tool.mutex.Lock()
	sessions := make([]*browserSession, 0, len(tool.sessions))

	for id, session := range tool.sessions {

		sessions = append(sessions, session)
		delete(tool.sessions, id)

	}

	tool.mutex.Unlock()

	for _, session := range sessions {
		session.Browser.Close()
	}

}

func (tool *Browser) expiredSessions() []*browserSession {

	now := time.Now()
	result := make([]*browserSession, 0)

	for id, session := range tool.sessions {

		if now.Sub(session.Started) > browserSessionTTL {

			result = append(result, session)
			delete(tool.sessions, id)

		}

	}

	return result

}

func (tool *Browser) session(arguments utils_chat.Arguments) (*browserSession, error) {

	id, ok := arguments.String("session_id")

	if ok == true {

		tool.mutex.RLock()
		session, found := tool.sessions[id]
		tool.mutex.RUnlock()

		if found == true {
			return session, nil
		} else {
			return nil, fmt.Errorf("browser: Session \"%s\" does not exist.", id)
		}

	} else {
		return nil, fmt.Errorf("browser: Invalid parameter \"session_id\" is not a string.")
	}

}
func (tool *Browser) Intercept(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		url_pattern, _ := arguments.String("url_pattern")
		stage, _ := arguments.String("stage")
		resource_type, _ := arguments.String("resource_type")

		stage = strings.ToLower(strings.TrimSpace(stage))

		if stage != "request" && stage != "response" {
			return "", fmt.Errorf("browser.Intercept: Invalid parameter \"stage\" must be \"request\" or \"response\".")
		} else {

			set_headers := make(map[string]string)

			if values, ok := arguments.Object("set_headers"); ok == true {

				for key, value := range values {

					if text, ok := value.(string); ok == true {
						set_headers[key] = text
					}

				}

			}

			remove_headers, _ := arguments.Strings("remove_headers")
			method, _ := arguments.String("method")
			body, _ := arguments.String("body")
			rewrite_url, _ := arguments.String("rewrite_url")
			response_body, _ := arguments.String("response_body")
			status := 0

			if value, ok := arguments.Int("status"); ok == true {
				status = value
			}

			if rewrite_url != "" {

				host, err1 := urlHost(rewrite_url)

				if err1 == nil {

					if canConnectHost(tool.Capabilities, host) == false {
						return "", fmt.Errorf("browser.Intercept: Missing network.Connect permission for \"%s\".", host)
					}
				} else {
					return "", fmt.Errorf("browser.Intercept: Invalid parameter \"rewrite_url\".")
				}

			}

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			rule_id, err2 := session.Browser.AddInterceptRule(ctx, utils_chromium.InterceptRule{
				URLPattern:    strings.TrimSpace(url_pattern),
				Stage:         stage,
				ResourceType:  strings.TrimSpace(resource_type),
				SetHeaders:    set_headers,
				RemoveHeaders: remove_headers,
				Method:        strings.TrimSpace(method),
				Body:          body,
				RewriteURL:    strings.TrimSpace(rewrite_url),
				Status:        status,
				ResponseBody:  response_body,
			})

			if err2 == nil {

				return fmt.Sprintf("browser.Intercept: Rule \"%s\" installed for %s requests matching \"%s\".", rule_id, stage, strings.TrimSpace(url_pattern)), nil
			} else {
				return "", fmt.Errorf("browser.Intercept: %s", err2.Error())
			}

		}

	} else {
		return "", err0
	}

}

func (tool *Browser) InterceptList(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		limit := 50

		if value, ok := arguments.Int("limit"); ok == true && value > 0 {
			limit = value
		}

		if limit > 200 {
			limit = 200
		}

		entries := session.Browser.InterceptEntries(limit)
		lines := make([]string, 0, len(entries))

		for _, entry := range entries {

			line := fmt.Sprintf("- [%s] %s %s", entry.RuleID, entry.Stage, entry.URL)

			if entry.Status != 0 {
				line = line + fmt.Sprintf(" -> %d", entry.Status)
			}

			lines = append(lines, line)

			for _, name := range sortedHeaderKeys(entry.RequestHeaders) {
				lines = append(lines, fmt.Sprintf("  request-header: %s: %s", name, entry.RequestHeaders[name]))
			}

			for _, name := range sortedHeaderKeys(entry.ResponseHeaders) {
				lines = append(lines, fmt.Sprintf("  response-header: %s: %s", name, entry.ResponseHeaders[name]))
			}

			if entry.RequestBody != "" {
				lines = append(lines, "  request-body: "+limitInterceptText(entry.RequestBody))
			}

			if entry.ResponseBody != "" {
				lines = append(lines, "  response-body: "+limitInterceptText(entry.ResponseBody))
			}

			if entry.Error != "" {
				lines = append(lines, "  error: "+entry.Error)
			}

		}

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("browser.InterceptList: %d entries.", len(entries)))
		result = append(result, lines...)

		return strings.Join(result, "\n"), nil

	} else {
		return "", err0
	}

}

func (tool *Browser) InterceptDisable(arguments utils_chat.Arguments) (string, error) {

	session, err0 := tool.session(arguments)

	if err0 == nil {

		rule_id, _ := arguments.String("rule_id")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err1 := session.Browser.RemoveInterceptRule(ctx, strings.TrimSpace(rule_id)); err1 == nil {

			if strings.TrimSpace(rule_id) == "" {
				return "browser.InterceptDisable: All interception rules removed.", nil
			} else {
				return fmt.Sprintf("browser.InterceptDisable: Rule \"%s\" removed.", strings.TrimSpace(rule_id)), nil
			}
		} else {
			return "", fmt.Errorf("browser.InterceptDisable: %s", err1.Error())
		}

	} else {
		return "", err0
	}

}
