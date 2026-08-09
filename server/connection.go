package server

import (
	"bufio"
	"io"
	"net"

	"github.com/mortedecai/fotumud/accounts"
)

type ConnectionState int

const (
	ConnectionInitiated ConnectionState = iota
	ConnectionLogin
	ConnectionCharacterSelect
	ConnectionCharacterCreation
	ConnectionActive
	ConnectionDisconnected
	ConnectionClosed
)

type Connection interface {
	io.Closer
	ReadLine() (string, error)
	WriteString(data string) (int, error)
	Write(data []byte) (int, error)
	RemoteAddr() net.Addr
	LocalAddr() net.Addr
	Account() accounts.Account
	State() ConnectionState
}

// InitializeConnection prepares a FotUMUD connection for use
func InitializeConnection(conn net.Conn) (Connection, error) {
	return &fotuConn{conn: conn, state: ConnectionInitiated, reader: bufio.NewReader(conn), writer: bufio.NewWriterSize(conn, 4096)}, nil
}

type fotuConn struct {
	conn   net.Conn
	state  ConnectionState
	reader *bufio.Reader
	writer *bufio.Writer
}

func (c *fotuConn) ReadLine() (string, error) {
	return c.reader.ReadString('\n')
}

func (c *fotuConn) WriteString(data string) (int, error) {
	n, err := c.writer.WriteString(data)
	c.writer.Flush()
	return n, err
}

func (c *fotuConn) Write(data []byte) (int, error) {
	n, err := c.writer.Write(data)
	c.writer.Flush()
	return n, err
}

func (c *fotuConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

func (c *fotuConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

func (c *fotuConn) Account() accounts.Account {
	return nil
}

func (c *fotuConn) State() ConnectionState {
	return c.state
}

func (c *fotuConn) Close() error {
	return c.conn.Close()
}
