package cdp

import "fmt"

import "golang.org/x/net/websocket"

func Dial(url string) (*Client, error) {

	conn, err := websocket.Dial(url, "", "http://127.0.0.1/")

	if err == nil {

		client := &Client{

			conn:    conn,
			pending: make(map[int]chan response),
			closed:  make(chan struct{}),
		}

		go client.read()
		return client, nil

	} else {
		return nil, fmt.Errorf("cdp.Dial: %w", err)
	}

}
