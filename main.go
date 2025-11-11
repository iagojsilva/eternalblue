package main

import (
  "fmt"
  "net"
  "encoding/json"
)

type NetBiosService struct {
    MessageType int8
    Length int
}

func NewNetBiosSessionMessage(length int) NetBiosService {
    return NetBiosService{
        MessageType: 0x00,
        Length: length,
    }
}

const ProtocolSMB = "\xFFSMB"
const SMB_NEGOTIATE uint8 = 0x72

type SMBHeader struct {
    ProtocolID []byte
    Command uint8
    ErrorClass uint8
    Reserved uint8
    ErrorCode uint16
    Flags uint8
    Flags2 uint16
    ProcessIDHigh uint16
    Signature uint64
    Reserved2 uint16
    TreeID uint16
    ProcessID uint16
    UserID uint16
    MultiplexID uint16
}

func DefaultSMBHeader() SMBHeader {
    return SMBHeader{
      ProtocolID: []byte(ProtocolSMB),
      Command: SMB_NEGOTIATE,
      ErrorClass: 0x00,
      Reserved: 0x00,
      ErrorCode: 0x0000,
      Flags: 0x18,
      Flags2: 0x2801,
      ProcessIDHigh: 0x00,
      Signature: 0x00000000000000,
      Reserved2: 0x00,
      TreeID: 0x00,
      ProcessID: 0x711f,
      UserID: 0x0000,
      MultiplexID: 0x000,
    }
}

type Dialect struct {
    BufferFormat uint8
    Name []byte
}

func NewDialect(bufferFormat uint8, name []byte) Dialect {
    return Dialect{
        BufferFormat: bufferFormat,
        Name: name,
    }
}

type NegotiateProtocolRequest struct {
    WordCount uint8
    ByteCount uint16
    Dialects []Dialect 
}

func DefaultNegotiateProtocolRequest() NegotiateProtocolRequest {
    dialects := []Dialect{}
    names := []string{"LANMAN1.0", "LM1.2X002", "NT LANMAN 1.0", "NT LM 0.12"}

    for _, name := range names {
        dialect := NewDialect(0x2, []byte(name))
        dialects = append(dialects, dialect)
    }
    
    dialectBytes, err := json.Marshal(dialects)
    CheckError(err)

    byteCount := uint16(len(dialectBytes))
    return NegotiateProtocolRequest{
        WordCount: 0x00,
        ByteCount: byteCount,
        Dialects: dialects,
    }
}

const ADDR = "192.168.15.12"
const PORT = "445"
var FULL_ADDR = fmt.Sprintf("%s:%s", ADDR, PORT)

func main(){
    fmt.Printf("Connecting to %s...\n", FULL_ADDR)
    conn, err := net.Dial("tcp", FULL_ADDR)
    CheckError(err)
    fmt.Printf("Connected to %s!\n", FULL_ADDR)

    fmt.Printf("Crafting SMBHeader\n")
    smbHeader := DefaultSMBHeader()
    smbHeaderBytes, err := json.Marshal(smbHeader) 
    CheckError(err)

    fmt.Printf("Crafting Negotiate Protocol Request\n")
    negotiateProtocolRequest := DefaultNegotiateProtocolRequest()
    negotiateProtocolRequestBytes, err := json.Marshal(negotiateProtocolRequest) 
    CheckError(err)

    bodyBytes := append(negotiateProtocolRequestBytes, smbHeaderBytes...)

    fmt.Printf("Crafting NetBios Session Message\n")
    netBiosService := NewNetBiosSessionMessage(len(bodyBytes))
    netBiosServiceBytes, err := json.Marshal(netBiosService) 
    CheckError(err)

    finalBytes := append(bodyBytes, netBiosServiceBytes...)

    fmt.Printf("Sending packet...\n")
    _, err = conn.Write(finalBytes)
    CheckError(err)

    fmt.Printf("Packet sent!\n")
    fmt.Printf("Closing the connection\n")
    conn.Close()
    fmt.Printf("Connction closed!\n")
}

func CheckError(err error) {
    if err != nil {
        panic(err)
    }
}
