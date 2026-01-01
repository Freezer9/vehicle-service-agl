package parser

import (
	"encoding/binary"
	"fmt"
	"log"
	"unsafe"

	pb "service/proto"
	"service/types"
)

// PacketCarTelemetryParser handles parsing of car telemetry packets
type PacketCarTelemetryParser struct {
	latestTelemetry *pb.VehicleMessage
	onDataReceived  func(*pb.VehicleMessage)
	playerIndex     uint8 // Player index (0-21)
}

// NewPacketCarTelemetryParser creates a new car telemetry parser
func NewPacketCarTelemetryParser(playerIndex uint8) *PacketCarTelemetryParser {
	return &PacketCarTelemetryParser{
		playerIndex: playerIndex,
	}
}

// SetCallback sets a callback function to be called when new telemetry data is received
func (p *PacketCarTelemetryParser) SetCallback(callback func(*pb.VehicleMessage)) {
	p.onDataReceived = callback
}

// SetPlayerIndex sets the player index
func (p *PacketCarTelemetryParser) SetPlayerIndex(index uint8) error {
	if index > 21 {
		return fmt.Errorf("player index must be between 0 and 21, got: %d", index)
	}
	p.playerIndex = index
	return nil
}

// Push processes incoming car telemetry packet data
func (p *PacketCarTelemetryParser) Push(data []byte) {
	telemetry := p.parse(data)
	if telemetry != nil {
		p.latestTelemetry = telemetry
		if p.onDataReceived != nil {
			p.onDataReceived(telemetry)
		}
	}
}

// parse parses the packet and returns protobuf message
func (p *PacketCarTelemetryParser) parse(data []byte) *pb.VehicleMessage {
	if len(data) < types.PacketHeaderSize {
		return nil
	}

	// Offset for player car data
	offset := types.PacketHeaderSize + (int(p.playerIndex) * types.CarTelemetryDataSize)

	if offset+types.CarTelemetryDataSize > len(data) {
		log.Printf("Packet too small for car telemetry data")
		return nil
	}

	carData := data[offset:]

	speed := binary.LittleEndian.Uint16(carData[0:2])
	throttle := readFloat32(carData[2:6])
	brake := readFloat32(carData[10:14])
	gear := int8(carData[15])
	engineRPM := binary.LittleEndian.Uint16(carData[16:18])
	drs := uint32(carData[18])
	revLightsPercent := uint32(carData[19])

	brakesTemperature := make([]uint32, 4)
	for i := 0; i < 4; i++ {
		brakesTemperature[i] = uint32(binary.LittleEndian.Uint16(carData[22+i*2 : 24+i*2]))
	}

	tyresSurfaceTemperature := make([]uint32, 4)
	for i := 0; i < 4; i++ {
		tyresSurfaceTemperature[i] = uint32(carData[30+i])
	}

	tyresInnerTemperature := make([]uint32, 4)
	for i := 0; i < 4; i++ {
		tyresInnerTemperature[i] = uint32(carData[34+i])
	}

	engineTemperature := uint32(binary.LittleEndian.Uint16(carData[38:40]))

	tyresPressure := make([]float32, 4)
	for i := 0; i < 4; i++ {
		tyresPressure[i] = readFloat32(carData[40+i*4 : 44+i*4])
	}

	telemetry := &pb.CarTelemetry{
		Speed:                   uint32(speed),
		Throttle:                throttle,
		Brake:                   brake,
		Gear:                    int32(gear),
		EngineRpm:               uint32(engineRPM),
		Drs:                     drs,
		RevLightsPercent:        revLightsPercent,
		BrakesTemperature:       brakesTemperature,
		TyresSurfaceTemperature: tyresSurfaceTemperature,
		TyresInnerTemperature:   tyresInnerTemperature,
		EngineTemperature:       engineTemperature,
		TyresPressure:           tyresPressure,
	}

	msg := &pb.VehicleMessage{Payload: &pb.VehicleMessage_Telemetry{Telemetry: telemetry}}

	return msg
}

// readFloat32 reads a float32 from byte slice
func readFloat32(b []byte) float32 {
	bits := binary.LittleEndian.Uint32(b)
	return *(*float32)(unsafe.Pointer(&bits))
}