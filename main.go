package main

import (
	"encoding/binary"
	"fmt"
)

const (
	carrierIDSize  = 4
	weightSize     = 2
	payloadLenSize = 4

	HeaderSize = carrierIDSize + weightSize + payloadLenSize
)

const (
	carrierIDOffset  = 0
	weightOffset     = carrierIDOffset + carrierIDSize
	payloadLenOffset = weightOffset + weightSize
)

func main() {
	carrierID := uint32(1234)
	weight := uint16(56)
	payloadLen := uint32(78)

	body := []byte("hello world")

	payloadLen = uint32(len(body))

	bytes := make([]byte, HeaderSize+len(body))

	binary.BigEndian.PutUint32(bytes[carrierIDOffset:], carrierID)
	binary.BigEndian.PutUint16(bytes[weightOffset:], weight)
	binary.BigEndian.PutUint32(bytes[payloadLenOffset:], payloadLen)

	copy(bytes[HeaderSize:], body)

	fmt.Printf("%x\n", bytes)
	resCarrierID, resWeight, resPayloadLen, resBody, err := deSerialization(bytes)
	if err != nil {
		fmt.Println("Deserialization error:", err)
		return
	}
	fmt.Printf("CarrierID: %d\nWeight: %d\nPayloadLen: %d\nBody: %s\n", resCarrierID, resWeight, resPayloadLen, string(resBody))
}

func deSerialization(data []byte) (uint32, uint16, uint32, []byte, error) {
	if len(data) < HeaderSize {
		return 0, 0, 0, nil, fmt.Errorf("invalid data length")
	}

	carrierID := binary.BigEndian.Uint32(data[carrierIDOffset:])
	weight := binary.BigEndian.Uint16(data[weightOffset:])
	payloadLen := binary.BigEndian.Uint32(data[payloadLenOffset:])

	if len(data) < int(HeaderSize+payloadLen) {
		return 0, 0, 0, nil, fmt.Errorf("invalid payload length")
	}

	body := data[HeaderSize : HeaderSize+payloadLen]

	return carrierID, weight, payloadLen, body, nil
}
