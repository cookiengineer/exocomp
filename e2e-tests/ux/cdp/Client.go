// Package cdp contains the narrow Chrome DevTools Protocol client used by UX
// tests. It intentionally covers only commands the harness needs.
package cdp

import "encoding/json"
import "fmt"
import "sync"
import "time"

import "golang.org/x/net/websocket"

type Client struct {
	conn     *websocket.Conn
	mutex    sync.Mutex
	pending  map[int]chan response
	nextID   int
	closed   chan struct{}
	readErr  error
	readDone sync.Once
}

type response struct {
	ID     int             `json:"id"`
	Result json.RawMessage `json:"result"`

	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (client *Client) read() {

	defer close(client.closed)

	for {

		var payload string
		err := websocket.Message.Receive(client.conn, &payload)

		if err == nil {

			var message response

			if json.Unmarshal([]byte(payload), &message) != nil || message.ID == 0 {
				continue
			} else {

				client.mutex.Lock()
				channel, ok := client.pending[message.ID]

				if ok == true {

					delete(client.pending, message.ID)

				}

				client.mutex.Unlock()

				if ok == true {

					channel <- message

				}

			}

		} else {

			client.mutex.Lock()
			client.readErr = err

			for id, channel := range client.pending {

				close(channel)
				delete(client.pending, id)

			}

			client.mutex.Unlock()
			return

		}

	}

}

func (client *Client) Send(method string, params any, session string) (json.RawMessage, error) {

	request := map[string]any{

		"id":     client.nextID + 1,
		"method": method,
	}

	client.mutex.Lock()
	client.nextID++
	request["id"] = client.nextID

	if params != nil {

		request["params"] = params

	}

	if session != "" {

		request["sessionId"] = session

	}

	channel := make(chan response, 1)
	client.pending[client.nextID] = channel
	client.mutex.Unlock()

	encoded, err := json.Marshal(request)

	if err == nil {

		client.mutex.Lock()
		err = websocket.Message.Send(client.conn, string(encoded))
		client.mutex.Unlock()

		if err == nil {

			return client.receive(method, channel)

		} else {

			return nil, fmt.Errorf("cdp.Send: Cannot send %s: %w", method, err)

		}

	} else {

		return nil, err

	}

}

func (client *Client) receive(method string, channel chan response) (json.RawMessage, error) {

	select {

	case reply, ok := <-channel:

		if ok == false {

			client.mutex.Lock()
			read_err := client.readErr
			client.mutex.Unlock()
			return nil, fmt.Errorf("cdp.Send: Connection closed while waiting for %s: %v", method, read_err)

		} else if reply.Error != nil {

			return nil, fmt.Errorf("cdp.Send: %s failed: %s", method, reply.Error.Message)

		} else {

			return reply.Result, nil

		}

	case <-time.After(10 * time.Second):
		return nil, fmt.Errorf("cdp.Send: Timed out waiting for %s", method)

	}

}

func (client *Client) Close() {

	if client.conn != nil {

		_ = client.conn.Close()

	}

}

func (client *Client) Page(targetID string) (*Page, error) {

	result, err := client.Send("Target.attachToTarget", map[string]any{

		"targetId": targetID,
		"flatten":  true,
	}, "")

	if err == nil {

		var attached struct {
			SessionID string `json:"sessionId"`
		}

		if err := json.Unmarshal(result, &attached); err == nil {

			if attached.SessionID == "" {

				return nil, fmt.Errorf("cdp.Page: Missing session id")

			} else {

				return &Page{

					client:  client,
					session: attached.SessionID,
				}, nil

			}

		} else {

			return nil, err

		}

	} else {

		return nil, err

	}

}

func (client *Client) NewPage() (*Page, error) {

	result, err := client.Send("Target.createTarget", map[string]any{
		"url": "about:blank",
	}, "")

	if err == nil {

		var target struct {
			TargetID string `json:"targetId"`
		}

		if err := json.Unmarshal(result, &target); err == nil {

			return client.Page(target.TargetID)

		} else {

			return nil, err

		}

	} else {

		return nil, err

	}

}
