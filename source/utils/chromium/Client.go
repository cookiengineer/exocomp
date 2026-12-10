package chromium

import "context"
import "encoding/json"
import "fmt"
import "sync"

import "golang.org/x/net/websocket"

type Client struct {
	conn          *websocket.Conn
	mutex         *sync.Mutex
	write_mutex   *sync.Mutex
	next_id       int
	pending       map[int]chan cdpMessage
	closed        chan struct{}
	close_once    sync.Once
	event_handler func(method string, params json.RawMessage, session_id string)
}

func NewClient(url string) (*Client, error) {

	conn, err0 := websocket.Dial(url, "", "http://127.0.0.1")

	if err0 == nil {

		client := &Client{
			conn:        conn,
			mutex:       &sync.Mutex{},
			write_mutex: &sync.Mutex{},
			next_id:     1,
			pending:     make(map[int]chan cdpMessage),
			closed:      make(chan struct{}),
		}

		go client.readLoop()

		return client, nil

	} else {
		return nil, fmt.Errorf("chromium.NewClient: Cannot connect to the DevTools endpoint.")
	}

}

func (client *Client) SetEventHandler(handler func(method string, params json.RawMessage, session_id string)) {

	client.mutex.Lock()
	client.event_handler = handler
	client.mutex.Unlock()

}

func (client *Client) Call(ctx context.Context, method string, params any, session_id string) (json.RawMessage, error) {

	client.mutex.Lock()

	if client.next_id == 0 {
		client.next_id = 1
	}

	id := client.next_id
	client.next_id++

	response := make(chan cdpMessage, 1)
	client.pending[id] = response
	client.mutex.Unlock()

	defer func() {

		client.mutex.Lock()
		delete(client.pending, id)
		client.mutex.Unlock()

	}()

	request := map[string]any{
		"id":     id,
		"method": method,
	}

	if params != nil {
		request["params"] = params
	}

	if session_id != "" {
		request["sessionId"] = session_id
	}

	client.write_mutex.Lock()
	err0 := websocket.JSON.Send(client.conn, request)
	client.write_mutex.Unlock()

	if err0 == nil {

		select {

		case message := <-response:

			if message.Error != nil {
				return nil, fmt.Errorf("chromium.Client: %s", message.Error.Message)
			} else {
				return message.Result, nil
			}

		case <-ctx.Done():
			return nil, fmt.Errorf("chromium.Client: DevTools command timed out.")

		case <-client.closed:
			return nil, fmt.Errorf("chromium.Client: DevTools connection closed.")

		}
	} else {
		return nil, fmt.Errorf("chromium.Client: Cannot send DevTools command.")
	}

}

func (client *Client) Close() {

	client.close_once.Do(func() {

		close(client.closed)
		client.conn.Close()

	})

}

func (client *Client) readLoop() {

	for {

		message := cdpMessage{}
		err0 := websocket.JSON.Receive(client.conn, &message)

		if err0 == nil {

			if message.ID != 0 {

				client.mutex.Lock()
				response := client.pending[message.ID]
				client.mutex.Unlock()

				if response != nil {
					response <- message
				}

			} else if message.Method != "" {

				client.mutex.Lock()
				handler := client.event_handler
				client.mutex.Unlock()

				if handler != nil {
					handler(message.Method, message.Params, message.SessionID)
				}

			}
		} else {

			client.Close()
			return

		}

	}

}
