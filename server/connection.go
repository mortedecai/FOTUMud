package server

import (
	"errors"
	"io"
	"net"

	"github.com/mortedecai/fotumud/users"
)

type Connection interface {
	io.ByteScanner
	io.ByteWriter
	io.ByteReader
	RemoteAddr() net.Addr
	LocalAddr() net.Addr
	Player() users.Profile
}

func InitializeConnection(conn net.Conn) (Connection, error) {
	return nil, errors.New("Not Yet Implmeented")
}
