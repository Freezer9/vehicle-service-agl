package main

import (
	"fmt"
	"log"
	"net"

	"service/parser"
	pb "service/proto"
	"service/types"

	"google.golang.org/grpc"
)

const (
	F1_LISTEN_PORT = 20700 // Your UDP listening port
)

type VehicleParser struct {
	f1Conn   *net.UDPConn
	parser   *parser.VehicleParser
	sendChan chan *pb.VehicleMessage // Channel for sending to gRPC
}

func CreateParser(sendChan chan *pb.VehicleMessage) (*VehicleParser, error) {
	f1Addr := &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: F1_LISTEN_PORT,
	}
	f1Conn, err := net.ListenUDP("udp", f1Addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on F1 port: %v", err)
	}

	playerIndex := uint8(types.PLAYER_INDEX)
	f1Parser, err := parser.NewF1Parser(playerIndex)
	if err != nil {
		f1Conn.Close()
		return nil, fmt.Errorf("failed to create parser: %v", err)
	}

	f1ParserWrapper := &VehicleParser{
		f1Conn:   f1Conn,
		parser:   f1Parser,
		sendChan: sendChan,
	}

	// Set callbacks to send to channel
	f1Parser.PacketCarTelemetryData().SetCallback(func(telemetry *pb.VehicleMessage) {
		select {
		case f1ParserWrapper.sendChan <- telemetry:
		default:
			log.Printf("Send channel full, dropping telemetry message")
		}
	})

	f1Parser.PacketCarStatusData().SetCallback(func(status *pb.VehicleMessage) {
		select {
		case f1ParserWrapper.sendChan <- status:
		default:
			log.Printf("Send channel full, dropping status message")
		}
	})

	f1Parser.PacketCarDamageData().SetCallback(func(damage *pb.VehicleMessage) {
		select {
		case f1ParserWrapper.sendChan <- damage:
		default:
			log.Printf("Send channel full, dropping damage message")
		}
	})

	return f1ParserWrapper, nil
}

func (p *VehicleParser) Start() error {
	log.Printf("Listening for data on port %d", F1_LISTEN_PORT)

	buffer := make([]byte, 2048)

	for {
		n, _, err := p.f1Conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("Error reading: %v", err)
			continue
		}

		if n < 29 {
			continue
		}

		p.handlePacket(buffer[:n])
	}
}

func (p *VehicleParser) handlePacket(data []byte) {
	p.parser.Push(data)
}

func (p *VehicleParser) Close() {
	if p.f1Conn != nil {
		p.f1Conn.Close()
	}
}

type server struct {
	pb.UnimplementedVehicleServiceServer
	msgChan chan *pb.VehicleMessage
}

func (s *server) Subscribe(req *pb.SubscribeRequest, stream pb.VehicleService_SubscribeServer) error {
	log.Println("Client subscribed to vehicle data stream")
	for {
		select {
		case msg := <-s.msgChan:
			if err := stream.Send(msg); err != nil {
				log.Printf("Error sending to client: %v", err)
				return err
			}
		case <-stream.Context().Done():
			log.Println("Client disconnected from stream")
			return stream.Context().Err()
		}
	}
}

func main() {
	msgChan := make(chan *pb.VehicleMessage, 100)

	parser, err := CreateParser(msgChan)
	if err != nil {
		log.Fatalf("Failed to create parser: %v", err)
	}
	defer parser.Close()

	// Start UDP parser in a goroutine
	go func() {
		if err := parser.Start(); err != nil {
			log.Fatalf("Parser error: %v", err)
		}
	}()

	// Start gRPC server
	lis, err := net.Listen("tcp", ":20778")
	if err != nil {
		log.Fatalf("failed to listen gRPC: %v", err)
	}

	s := &server{msgChan: msgChan}
	grpcServer := grpc.NewServer()
	pb.RegisterVehicleServiceServer(grpcServer, s)

	log.Println("gRPC Server listening on :20778")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
