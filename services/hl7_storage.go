package services

import (
	"hl7/models"
	"net"
)


type HL7Storage struct {
	Conn net.Conn
	Messages []*models.HL7Message
}

func NewHL7Storage(conn net.Conn, msg []*models.HL7Message) *HL7Storage {
	return &HL7Storage{
		Conn: conn,
		Messages: msg,
	}
}

