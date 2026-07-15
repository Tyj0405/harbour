package model

import "gorm.io/gorm"

type PortType uint

const (
	UnknownPortType PortType = iota
	CargoPort
	BulkCargoPort
)

type Port struct {
	gorm.Model

	ID   uint
	Name string
}

type Dock struct {
	gorm.Model

	ID     uint
	PortID uint
	Port   Port
}

type DockOccupancy struct {
	gorm.Model
}

type VesselType uint

// https://en.wikipedia.org/wiki/Cargo_ship#Classification_of_Cargo_Ships
const (
	UnknownVesselType VesselType = iota
	ContainerShip
	Tanker
	Breakbulk // General cargo
	BulkCarrier
	ReeferShip
)

type Vessel struct {
	gorm.Model

	ID                uint
	Name              string
	Type              VesselType
	IMO               string // https://en.wikipedia.org/wiki/IMO_number
	MMSI              string // https://en.wikipedia.org/wiki/Maritime_Mobile_Service_Identity
	Callsign          string // https://en.wikipedia.org/wiki/Maritime_call_sign
	DisplacementTonne int
}

type Container struct {
	gorm.Model

	ID  uint
	CIN string `gorm:"size:11"` // https://www.bic-code.org/identification-number/
}
