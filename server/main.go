// package main start UDP server and listen for incoming packets
package main

import "net"

func main() {
	// Bind to UDP socket
	conn, err := net.ListenUDP("udp:", &net.UDPAddr{Port: 9999})
	if err != nil {
		return
	}
	defer conn.Close()

	buf := make([]byte, 1500)

	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}

		response := []byte("")
		_, err = conn.WriteToUDP(response, addr)
		if err != nil {
			return
		}

	}
}
