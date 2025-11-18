package main

import (
	"fmt"
	"net"

	e "eternalblue/internal/encoder"
)

type NetBiosService struct {
	MessageType   uint8
	LengthInitial uint8
	Length        uint16
}

func NewNetBiosSessionMessage(length int) NetBiosService {
	return NetBiosService{
		MessageType:   0x00,
		LengthInitial: 0x00,
		Length:        uint16(length),
	}
}

const ProtocolSMB = "\xFFSMB"
const SMB_NEGOTIATE uint8 = 0x72

type SMBHeader struct {
	ProtocolID    []byte
	Command       uint8
	ErrorClass    uint8
	Reserved      uint8
	ErrorCode     uint16
	Flags         uint8
	Flags2        uint16
	ProcessIDHigh uint16
	Signature     uint64
	Reserved2     uint16
	TreeID        uint16
	ProcessID     uint16
	UserID        uint16
	MultiplexID   uint16
}

func DefaultSMBHeader() SMBHeader {
	return SMBHeader{
		ProtocolID:    []byte(ProtocolSMB),
		Command:       SMB_NEGOTIATE,
		ErrorClass:    0x00,
		Reserved:      0x00,
		ErrorCode:     0x0000,
		Flags:         0x18,
		Flags2:        0x0128,
		ProcessIDHigh: 0x00,
		Signature:     0x00000000000000,
		Reserved2:     0x00,
		TreeID:        0x00,
		ProcessID:     0x711f,
		UserID:        0x0000,
		MultiplexID:   0x000,
	}
}

type Dialect struct {
	BufferFormat uint8
	Name         []byte
}

func NewDialect(bufferFormat uint8, name []byte) Dialect {
	return Dialect{
		BufferFormat: bufferFormat,
		Name:         name,
	}
}

type NegotiateProtocolRequest struct {
	WordCount uint8
	ByteCount uint16
	Dialects  []Dialect
}

func DefaultNegotiateProtocolRequest() NegotiateProtocolRequest {
	dialects := []Dialect{}
	names := []string{"LANMAN1.0\x00", "LM1.2X002\x00", "NT LANMAN 1.0\x00", "NT LM 0.12\x00"}

	for _, name := range names {
		dialect := NewDialect(0x2, []byte(name))
		dialects = append(dialects, dialect)
	}

	encoder := e.NewEncoder()
	byteCount := encoder.Size(dialects)
	fmt.Printf("ByteCount: %d\n", byteCount)

	return NegotiateProtocolRequest{
		WordCount: 0x00,
		ByteCount: uint16(byteCount),
		Dialects:  dialects,
	}
}

const ADDR = "192.168.15.5"
const PORT = "445"

var FULL_ADDR = fmt.Sprintf("%s:%s", ADDR, PORT)

func main() {

	fmt.Printf("Connecting to %s...\n", FULL_ADDR)
	conn, err := net.Dial("tcp", FULL_ADDR)
	CheckError(err)
	fmt.Printf("Connected to %s!\n", FULL_ADDR)

	encoder := e.NewEncoder()

	fmt.Printf("Crafting SMBHeader\n")
	smbHeader := DefaultSMBHeader()
	smbHeaderSize := encoder.Size(smbHeader)

	fmt.Printf("Crafting Negotiate Protocol Request\n")
	negotiateProtocolRequest := DefaultNegotiateProtocolRequest()
	negotiateProtocolRequestSize := encoder.Size(negotiateProtocolRequest)

	fmt.Printf("Crafting NetBios Session Message\n")
	netBiosService := NewNetBiosSessionMessage(negotiateProtocolRequestSize + smbHeaderSize)
	encoder.Encode(netBiosService)
	encoder.Encode(smbHeader)
	encoder.Encode(negotiateProtocolRequest)

	fmt.Printf("Sending packet...\n")
	_, err = conn.Write(encoder.Encoded())
	defer conn.Close()
	CheckError(err)

	fmt.Printf("Encoded: %+v\n", encoder.Encoded())
	for i, b := range encoder.Encoded() {
		if i == 0 {
			fmt.Printf("Encoded: ")
		}
		fmt.Printf("%x", b)
	}
	fmt.Println()

	fmt.Printf("Packet sent!\n")
	fmt.Printf("Closing the connection\n")
	fmt.Printf("Connction closed!\n")
	for {
	}
}

func CheckError(err error) {
	if err != nil {
		panic(err)
	}
}
