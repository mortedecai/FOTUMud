package server

import (
	"errors"
	"os"

	"go.uber.org/zap"
)

var (
	GreetingErrCouldNotReadFile = errors.New("could not read file")
)

type Greeter interface {
	WriteGreeting(conn Connection) error
	WriteTitle(conn Connection) error
}

type simpleGreeter struct {
	greetingFile string
	titleFile    string
}

func NewSimpleGreeter(greetingFile string, titleFile string) Greeter {
	return simpleGreeter{greetingFile: greetingFile, titleFile: titleFile}
}

func (g simpleGreeter) WriteGreeting(conn Connection) error {
	return g.writeFile(g.greetingFile, conn)
}

func (g simpleGreeter) WriteTitle(conn Connection) error {
	return g.writeFile(g.titleFile, conn)
}

func (g simpleGreeter) writeFile(fname string, conn Connection) error {
	data, err := os.ReadFile(fname)
	if err != nil {
		return GreetingErrCouldNotReadFile
	}
	n := 0
	n, err = conn.Write(data)
	zap.S().Debugw("WriteGreeting", "file", fname, "n", n, "error", err)
	return err
}
