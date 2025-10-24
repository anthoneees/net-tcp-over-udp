// package main start UDP server and listen for incoming packets
package main

import (
	"fmt"
	"net"
)

func main() {
	// Bind to UDP socket
	addr := &net.UDPAddr{Port: 9999}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		fmt.Println("Failed to bind UDP:", err)
		return
	}
	defer conn.Close()

	fmt.Println("UDP server listening on port 9999...")

	buf := make([]byte, 1500)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error reading from UDP:", err)
			continue
		}

		// Only use the received bytes
		packetData := buf[:n]

		// Deserialize the packet
		tcpPkt := BytesToStruct(packetData)

		// Print packet details
		fmt.Printf("Received packet from %s:\n", clientAddr)
		fmt.Printf("SrcPort: %d, DstPort: %d, SeqNum: %d, AckNum: %d\n",
			tcpPkt.SrcPort, tcpPkt.DstPort, tcpPkt.SeqNum, tcpPkt.AckNum)
		fmt.Printf("Flags: %08b, Window: %d\n", tcpPkt.Flags, tcpPkt.Window)
		fmt.Printf("Payload: %s\n", string(tcpPkt.Payload))

		response := []byte("ACK received")
		_, err = conn.WriteToUDP(response, clientAddr)
		if err != nil {
			fmt.Println("Error sending response:", err)
		}
	}
}
