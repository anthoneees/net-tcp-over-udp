// package main - server side connection state, seq #s, sliding window
package main

import (
	"net"
)

type Connection struct {
	State    string
	Seq      uint32
	Ack      uint32
	PeerAddr *net.UDPAddr
}
