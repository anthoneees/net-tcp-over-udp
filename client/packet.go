// package main - packet struct serialize and deserialize pakets
package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

type TcpPacket struct {
	SrcPort           uint16
	DstPort           uint16
	SeqNum            uint32
	AckNum            uint32
	OffsetAndReserved uint8
	Flags             uint8
	Window            uint16
	Checksum          uint16
	UrgentPointer     uint16
	Options           []byte
	Payload           []byte
}

func StructToBytes(pkt *TcpPacket) []byte {
	length := 20 + len(pkt.Options) + len(pkt.Payload)
	bytes := make([]byte, 0, length)

	bytes = binary.BigEndian.AppendUint16(bytes, pkt.SrcPort)
	bytes = binary.BigEndian.AppendUint16(bytes, pkt.DstPort)
	bytes = binary.BigEndian.AppendUint32(bytes, pkt.SeqNum)
	bytes = binary.BigEndian.AppendUint32(bytes, pkt.AckNum)
	bytes = append(bytes, pkt.OffsetAndReserved)
	bytes = append(bytes, pkt.Flags)
	bytes = binary.BigEndian.AppendUint16(bytes, pkt.Window)
	bytes = binary.BigEndian.AppendUint16(bytes, pkt.Checksum)
	bytes = binary.BigEndian.AppendUint16(bytes, pkt.UrgentPointer)
	bytes = append(bytes, pkt.Options...)
	bytes = append(bytes, pkt.Payload...)

	return bytes
}

func BytesToStruct(pkt []byte) TcpPacket {
	pktStruct := TcpPacket{}

	pktStruct.SrcPort = binary.BigEndian.Uint16(pkt[0:2])
	pktStruct.DstPort = binary.BigEndian.Uint16(pkt[2:4])
	pktStruct.SeqNum = binary.BigEndian.Uint32(pkt[4:8])
	pktStruct.AckNum = binary.BigEndian.Uint32(pkt[8:12])
	pktStruct.OffsetAndReserved = pkt[12]
	pktStruct.Flags = pkt[13]
	pktStruct.Window = binary.BigEndian.Uint16(pkt[14:16])
	pktStruct.Checksum = binary.BigEndian.Uint16(pkt[16:18])
	pktStruct.UrgentPointer = binary.BigEndian.Uint16(pkt[18:20])

	// first 4 bits from OffsetAndReserved
	dataOffset := (pktStruct.OffsetAndReserved >> 4) * 4
	if dataOffset > 20 {
		pktStruct.Options = pkt[20:dataOffset]
	} else {
		pktStruct.Options = []byte{}
	}

	pktStruct.Payload = pkt[dataOffset:]

	return pktStruct
}

func CalcChecksum(structPkt *TcpPacket, srcIP, dstIP net.IP) uint16 {
	var buf []byte

	if srcIP.To4() != nil {

		src := srcIP.To4()
		dst := dstIP.To4()

		if src == nil || dst == nil {
			return 0
		}

		headerLength := uint16((structPkt.OffsetAndReserved >> 4) * 4)
		tcpLength := headerLength + uint16(len(structPkt.Payload))

		pktBytes := StructToBytes(structPkt)
		if tcpLength != uint16(len(pktBytes)) {
			fmt.Errorf("TCP lengths do not match up expected: %d actual: %d", len(pktBytes), tcpLength)
			return 0
		}

		buf = make([]byte, 0, tcpLength+12)
		buf = append(buf, src...)
		buf = append(buf, dst...)
		buf = append(buf, uint8(0))
		buf = append(buf, uint8(6))
		buf = binary.BigEndian.AppendUint16(buf, tcpLength)

		structPkt.Checksum = 0

		buf = append(buf, StructToBytes(structPkt)...)

	} else {

		src := srcIP.To16()
		dst := dstIP.To16()

		if src == nil || dst == nil {
			return 0
		}

		headerLength := uint32((structPkt.OffsetAndReserved >> 4) * 4)
		tcpLength := headerLength + uint32(len(structPkt.Payload))

		pktBytes := StructToBytes(structPkt)
		if tcpLength != uint32(len(pktBytes)) {
			fmt.Errorf("TCP lengths do not match up expected: %d actual: %d", len(pktBytes), tcpLength)
			return 0
		}

		buf = make([]byte, 0, tcpLength+40)
		buf = append(buf, src...)
		buf = append(buf, dst...)
		buf = binary.BigEndian.AppendUint32(buf, uint32(tcpLength))
		buf = append(buf, 0, 0, 0)
		buf = append(buf, uint8(6))

		structPkt.Checksum = 0

		buf = append(buf, StructToBytes(structPkt)...)
	}

	var sum uint32

	for i := 0; i < len(buf)-1; i += 2 {
		word := uint16(buf[i])<<8 | uint16(buf[i+1])
		sum += uint32(word)
	}

	if len(buf)%2 == 1 {
		lastByte := uint16(buf[len(buf)-1]) << 8
		sum += uint32(lastByte)
	}

	for (sum >> 16) > 0 {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}

	return ^uint16(sum)
}
