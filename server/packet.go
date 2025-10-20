// package main - packet struct serialize and deserialize pakets
package main

type TcpPacket struct {
	SrcPort           uint16
	DstPort           uint16
	SeqNum            uint32
	AckNum            uint32
	OffsetAndReserved uint8
	flags             uint8
	Window            uint16
	Checksum          uint16
	UrgentPointer     uint16
	Payload           []byte
}

// Set default variables
func CreateSynAck() {
}

func CreateAck() {
}

func CalcChecksum() {
}

func StructToByte() {
}

func ByteToStruct() {
}
