package main

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
)

func TestStructToBytesAndBack(t *testing.T) {
	cases := []TcpPacket{
		{
			SrcPort:           12345,
			DstPort:           80,
			SeqNum:            0x11223344,
			AckNum:            0x55667788,
			OffsetAndReserved: 0x50, // 20-byte header
			Flags:             0x18,
			Window:            65535,
			Checksum:          0,
			UrgentPointer:     0,
			Options:           []byte{},
			Payload:           []byte("hello world"),
		},
		{
			SrcPort:           1,
			DstPort:           2,
			SeqNum:            0,
			AckNum:            0,
			OffsetAndReserved: 0x60, // header with options 24 bytes
			Options:           []byte{1, 2, 3, 4},
			Payload:           []byte{},
		},
		{
			SrcPort:           8080,
			DstPort:           443,
			SeqNum:            0xFFFFFFFF,
			AckNum:            0x0,
			OffsetAndReserved: 0x50,
			Payload:           []byte{0x01, 0x02, 0x03}, // odd length
		},
	}

	for _, original := range cases {
		bytesOut := StructToBytes(&original)
		parsed := BytesToStruct(bytesOut)

		if parsed.SrcPort != original.SrcPort {
			t.Errorf("SrcPort mismatch: got %d, want %d", parsed.SrcPort, original.SrcPort)
		}
		if parsed.DstPort != original.DstPort {
			t.Errorf("DstPort mismatch: got %d, want %d", parsed.DstPort, original.DstPort)
		}
		if parsed.SeqNum != original.SeqNum {
			t.Errorf("SeqNum mismatch: got %d, want %d", parsed.SeqNum, original.SeqNum)
		}
		if !bytes.Equal(parsed.Payload, original.Payload) {
			t.Errorf("Payload mismatch: got %v, want %v", parsed.Payload, original.Payload)
		}
		if !bytes.Equal(parsed.Options, original.Options) {
			t.Errorf("Options mismatch: got %v, want %v", parsed.Options, original.Options)
		}
	}
}

func TestChecksumIPv4AndIPv6(t *testing.T) {
	cases := []struct {
		srcIP, dstIP net.IP
		payload      []byte
	}{
		{net.ParseIP("192.168.1.1"), net.ParseIP("192.168.1.2"), []byte("hello")},
		{net.ParseIP("10.0.0.1"), net.ParseIP("10.0.0.2"), []byte{}},
		{net.ParseIP("2001:db8::1"), net.ParseIP("2001:db8::2"), []byte("ipv6payload")},
		{net.ParseIP("::1"), net.ParseIP("::1"), []byte{}},
	}

	for _, c := range cases {
		pkt := TcpPacket{
			SrcPort:           1234,
			DstPort:           80,
			SeqNum:            0xAABBCCDD,
			AckNum:            0x11223344,
			OffsetAndReserved: 0x50,
			Flags:             0x10,
			Window:            0x4000,
			Checksum:          0,
			UrgentPointer:     0,
			Payload:           c.payload,
		}

		sum := CalcChecksum(&pkt, c.srcIP, c.dstIP)
		pkt.Checksum = sum

		data := StructToBytes(&pkt)
		computed := binary.BigEndian.Uint16(data[16:18])

		if computed != sum {
			t.Errorf("Checksum mismatch for %v -> %v: got %x, want %x", c.srcIP, c.dstIP, computed, sum)
		}
	}
}

func TestOddLengthPayload(t *testing.T) {
	payload := []byte{0x01, 0x02, 0x03} // 3 bytes
	pkt := TcpPacket{
		SrcPort:           1111,
		DstPort:           2222,
		OffsetAndReserved: 0x50,
		Payload:           payload,
	}

	srcIP := net.ParseIP("192.168.0.1")
	dstIP := net.ParseIP("192.168.0.2")
	sum := CalcChecksum(&pkt, srcIP, dstIP)
	pkt.Checksum = sum

	data := StructToBytes(&pkt)
	computed := binary.BigEndian.Uint16(data[16:18])
	if computed != sum {
		t.Errorf("Checksum mismatch for odd-length payload: got %x, want %x", computed, sum)
	}
}

func TestMinimumHeaderLength(t *testing.T) {
	pkt := TcpPacket{
		SrcPort: 1000,
		DstPort: 2000,
	}

	data := StructToBytes(&pkt)
	if len(data) < 20 {
		t.Errorf("Header too short: got %d bytes, want >= 20", len(data))
	}
}

func FuzzTcpSerialization(f *testing.F) {
	f.Add(uint16(1234), uint16(80), uint32(1), uint32(2))
	f.Fuzz(func(t *testing.T, src, dst uint16, seq, ack uint32) {
		pkt := TcpPacket{SrcPort: src, DstPort: dst, SeqNum: seq, AckNum: ack}
		data := StructToBytes(&pkt)
		parsed := BytesToStruct(data)
		if parsed.SrcPort != src || parsed.DstPort != dst {
			t.Errorf("Round-trip mismatch")
		}
	})
}

func TestChecksumDetectsChanges(t *testing.T) {
	srcIP := net.ParseIP("192.168.1.1")
	dstIP := net.ParseIP("192.168.1.2")

	pkt := TcpPacket{
		SrcPort:           4000,
		DstPort:           80,
		SeqNum:            0x12345678,
		AckNum:            0x87654321,
		OffsetAndReserved: 0x50,
		Flags:             0x18,
		Window:            0x4000,
		Payload:           []byte("important data"),
	}

	// Compute original checksum
	originalChecksum := CalcChecksum(&pkt, srcIP, dstIP)
	pkt.Checksum = originalChecksum

	// Tamper with payload
	pktTampered := pkt
	pktTampered.Payload[0] ^= 0xFF // flip first byte

	tamperedChecksum := CalcChecksum(&pktTampered, srcIP, dstIP)

	if originalChecksum == tamperedChecksum {
		t.Errorf("Checksum did not detect tampering: original=%x, tampered=%x", originalChecksum, tamperedChecksum)
	}

	// Tamper with source IP
	pktTamperedIP := pkt
	tamperedChecksumIP := CalcChecksum(&pktTamperedIP, net.ParseIP("192.168.1.99"), dstIP)

	if originalChecksum == tamperedChecksumIP {
		t.Errorf("Checksum did not detect source IP change: original=%x, tampered=%x", originalChecksum, tamperedChecksumIP)
	}

	// Tamper with destination port
	pktTamperedPort := pkt
	pktTamperedPort.DstPort = 8080
	tamperedChecksumPort := CalcChecksum(&pktTamperedPort, srcIP, dstIP)

	if originalChecksum == tamperedChecksumPort {
		t.Errorf("Checksum did not detect destination port change: original=%x, tampered=%x", originalChecksum, tamperedChecksumPort)
	}
}
