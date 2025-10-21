// package main start UDP server and listen for incoming packets
package main

import (
	"fmt"
	"net"
)

func main() {
	// Bind to UDP socket
	conn, err := net.ListenUDP("udp:", &net.UDPAddr{Port: 9999})
	if err != nil {
		return
	}
	defer conn.Close()

	buf := make([]byte, 1500)

	for {
		_, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}

		fmt.Printf("Received packet: %s", buf)

		// listen for Syn Packet - ignore the rest
		// if syn create connection (store in conn state)
		// send back syn ack
		// listen for ack and establish connection in state
		// start listening for more data
		// send back ack after each packet

		// response := []byte("")
		// _, err = conn.WriteToUDP(response, addr)
		// if err != nil {
		// 	return
		// }

	}
}
