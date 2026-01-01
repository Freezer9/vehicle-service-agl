package parser

import (
	"fmt"
	"log"

	pb "service/proto"
	"service/types"
)

type PacketCarDamageParser struct {
	latestStatus   *pb.VehicleMessage
	onDataReceived func(*pb.VehicleMessage)
	playerIndex    uint8
}

func NewPacketCarDamageParser(playerIndex uint8) *PacketCarDamageParser {
	return &PacketCarDamageParser{
		playerIndex: playerIndex,
	}
}

func (p *PacketCarDamageParser) SetCallback(callback func(*pb.VehicleMessage)) {
	p.onDataReceived = callback
}

func (p *PacketCarDamageParser) SetPlayerIndex(index uint8) error {
	if index > 21 {
		return fmt.Errorf("player index must be between 0 and 21, got: %d", index)
	}
	p.playerIndex = index
	return nil
}

func (p *PacketCarDamageParser) Push(data []byte) {
	status := p.parse(data)
	if status != nil {
		p.latestStatus = status
		if p.onDataReceived != nil {
			p.onDataReceived(status)
		}
	}
}

func (p *PacketCarDamageParser) parse(data []byte) *pb.VehicleMessage {
	if len(data) < types.PacketHeaderSize {
		return nil
	}

	offset := types.PacketHeaderSize + (int(p.playerIndex) * types.CarDamageDataSize)

	if offset+types.CarDamageDataSize > len(data) {
		log.Printf("Packet too small for car damage data")
		return nil
	}

	damageData := data[offset:]

	damage := &pb.CarDamage{
		TyresWear: []float32{
			readFloat32(damageData[0:4]),
			readFloat32(damageData[4:8]),
			readFloat32(damageData[8:12]),
			readFloat32(damageData[12:16]),
		},
		TyresDamage: []uint32{
			uint32(damageData[16]),
			uint32(damageData[17]),
			uint32(damageData[18]),
			uint32(damageData[19]),
		},
		BrakesDamage: []uint32{
			uint32(damageData[20]),
			uint32(damageData[21]),
			uint32(damageData[22]),
			uint32(damageData[23]),
		},
	}

	msg := &pb.VehicleMessage{Payload: &pb.VehicleMessage_Damage{Damage: damage}}

	return msg
}
