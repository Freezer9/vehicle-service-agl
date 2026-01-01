package types

const (
	// Packet sizes
	PacketHeaderSize     = 29 // Size of PacketHeader in bytes
	CarTelemetryDataSize = 60 // Size of CarTelemetryData in bytes
	CarStatusDataSize    = 55 // Size of CarStatusData in bytes
	CarDamageDataSize    = 42 // Size of CarDamageData in bytes
	MaxCars              = 22 // Maximum number of cars

	// Packet IDs
	PacketIDCarTelemetry = 6  // Telemetry packet ID
	PLAYER_INDEX         = 21 //! Change this to your player car index (0-21)
)
