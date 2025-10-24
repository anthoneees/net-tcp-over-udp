// package main start UDP server and listen for incoming packets
package main

import (
	"fmt"
	"net"
)

func main() {
	serverAddr := "127.0.0.1:9999" // adjust if your server is remote
	udpAddr, err := net.ResolveUDPAddr("udp", serverAddr)
	if err != nil {
		fmt.Println("Failed to resolve server address:", err)
		return
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		fmt.Println("Failed to dial UDP:", err)
		return
	}
	defer conn.Close()

	// Build a sample packet
	pkt := TcpPacket{
		SrcPort:           12345,
		DstPort:           9999,
		SeqNum:            1,
		AckNum:            0,
		OffsetAndReserved: 0x50, // 20 bytes header
		Flags:             0x02, // SYN
		Window:            65535,
		Payload:           []byte("Hello server"),
	}

	data := StructToBytes(&pkt)

	_, err = conn.Write(data)
	if err != nil {
		fmt.Println("Failed to send packet:", err)
		return
	}

	fmt.Println("Packet sent to server!")
}
