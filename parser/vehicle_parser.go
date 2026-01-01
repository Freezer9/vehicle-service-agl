package parser

import (
	"fmt"
	"log"

	"service/types"
)

type VehicleParser struct {
	playerIndex              uint8 // Player index (0-21)
	packetCarTelemetryParser *PacketCarTelemetryParser
	packetCarStatusParser    *PacketCarStatusParser
	packetCarDamageParser    *PacketCarDamageParser
	// Add more packet parsers here as needed:
	// packetMotionParser       *PacketMotionParser
	// packetSessionParser      *PacketSessionParser
	// packetLapParser          *PacketLapParser
	// etc...
}

// NewF1Parser creates a new F1 parser instance with the specified player index
func NewF1Parser(playerIndex uint8) (*VehicleParser, error) {
	if playerIndex > 21 {
		return nil, fmt.Errorf("player index must be between 0 and 21, got: %d", playerIndex)
	}

	return &VehicleParser{
		packetCarTelemetryParser: NewPacketCarTelemetryParser(playerIndex),
		packetCarStatusParser:    NewPacketCarStatusParser(playerIndex),
		packetCarDamageParser:    NewPacketCarDamageParser(playerIndex),
		playerIndex:              playerIndex,
	}, nil
}

// Push processes incoming UDP packet data and routes to appropriate handler
func (p *VehicleParser) Push(data []byte) {
	if len(data) < types.PacketHeaderSize {
		log.Printf("Packet too small: %d bytes", len(data))
		return
	}

	packetID := data[6]

	switch packetID {
	case 6:
		p.packetCarTelemetryParser.SetPlayerIndex(p.playerIndex)
		p.packetCarTelemetryParser.Push(data)
	case 7:
		p.packetCarStatusParser.SetPlayerIndex(p.playerIndex)
		p.packetCarStatusParser.Push(data)
	case 10:
		p.packetCarDamageParser.SetPlayerIndex(p.playerIndex)
		p.packetCarDamageParser.Push(data)
	default:
		// Unknown or unhandled packet type
		log.Printf("Unhandled packet ID: %d", packetID)
	}
}

// PacketCarTelemetryData returns the car telemetry parser
func (p *VehicleParser) PacketCarTelemetryData() *PacketCarTelemetryParser {
	return p.packetCarTelemetryParser
}

func (p *VehicleParser) PacketCarStatusData() *PacketCarStatusParser {
	return p.packetCarStatusParser
}

func (p *VehicleParser) PacketCarDamageData() *PacketCarDamageParser {
	return p.packetCarDamageParser
}
