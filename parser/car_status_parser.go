package parser

import (
	"encoding/binary"
	"fmt"
	"log"

	pb "service/proto"
	"service/types"
)

type PacketCarStatusParser struct {
	latestStatus   *pb.VehicleMessage
	onDataReceived func(*pb.VehicleMessage)
	playerIndex    uint8
}

func NewPacketCarStatusParser(playerIndex uint8) *PacketCarStatusParser {
	return &PacketCarStatusParser{
		playerIndex: playerIndex,
	}
}

func (p *PacketCarStatusParser) SetCallback(callback func(*pb.VehicleMessage)) {
	p.onDataReceived = callback
}

func (p *PacketCarStatusParser) SetPlayerIndex(index uint8) error {
	if index > 21 {
		return fmt.Errorf("player index must be between 0 and 21, got: %d", index)
	}
	p.playerIndex = index
	return nil
}

func (p *PacketCarStatusParser) Push(data []byte) {
	status := p.parse(data)
	if status != nil {
		p.latestStatus = status
		if p.onDataReceived != nil {
			p.onDataReceived(status)
		}
	}
}

func (p *PacketCarStatusParser) parse(data []byte) *pb.VehicleMessage {
	if len(data) < types.PacketHeaderSize {
		return nil
	}

	offset := types.PacketHeaderSize + (int(p.playerIndex) * types.CarStatusDataSize)

	if offset+types.CarStatusDataSize > len(data) {
		log.Printf("Packet too small for car status data")
		return nil
	}

	statusData := data[offset:]

	status := &pb.CarStatus{
		TractionControl:         uint32(statusData[0]),
		AntiLockBrakes:          uint32(statusData[1]),
		FuelMix:                 uint32(statusData[2]),
		FrontBrakeBias:          uint32(statusData[3]),
		PitLimiterStatus:        uint32(statusData[4]),
		FuelInTank:              readFloat32(statusData[5:9]),
		FuelCapacity:            readFloat32(statusData[9:13]),
		MaxRpm:                  uint32(binary.LittleEndian.Uint16(statusData[17:19])),
		IdleRpm:                 uint32(binary.LittleEndian.Uint16(statusData[19:21])),
		MaxGears:                uint32(statusData[21]),
		DrsAllowed:              uint32(statusData[22]),
		ErsStoreEnergy:          readFloat32(statusData[37:41]),
		ErsDeployMode:           uint32(statusData[41]),
	}

	msg := &pb.VehicleMessage{Payload: &pb.VehicleMessage_Status{Status: status}}

	return msg
}