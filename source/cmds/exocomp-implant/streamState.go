package main

import "net"

type streamState struct {
	conn net.Conn
}
