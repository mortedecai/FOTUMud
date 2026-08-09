package server

import (
	"fmt"
	"net"
	"sync"

	"go.uber.org/zap"
)

const (
	DefaultPort = 3160
)

type FOTUServer interface {
	Run() error
	Stop() error
}

type Config struct {
	Port int `validate:"required,gt=1024,lte=65535"`
}

func NewConfig() Config {
	return Config{Port: DefaultPort}
}

type fotuServer struct {
	port     int
	listener net.Listener
	running  bool
	greeter  Greeter
}

func (fotu *fotuServer) Run() error {
	zap.S().Infow("Server Starting")
	var err error
	if fotu.listener, err = net.Listen("tcp", fmt.Sprintf(":%d", fotu.port)); err != nil {
		return err
	}
	connGroup := sync.WaitGroup{}
	connGroup.Add(1)
	var mainErr error
	go func() {
		mainErr = fotu.mainLoop(&connGroup)
	}()
	connGroup.Wait()
	return mainErr
}

const fotuTitle = "assets/ascii/login-screens/fotu.art"
const stampedeArt = "assets/ascii/login-screens/unicorn-stampede.art"

func (fotu *fotuServer) mainLoop(wg *sync.WaitGroup) error {
	fotu.running = true
	defer fotu.listener.Close()
	defer wg.Done()
	for {
		if !fotu.running {
			zap.S().Debugw("FOTUMud Shutting Down", "running", fotu.running)
			break
		}
		c, err := fotu.listener.Accept()
		if err != nil {
			zap.S().Errorw("FOTUMUD Failed to Accept", "error", err)
			continue
		}
		go func() {
			wg.Add(1)
			defer wg.Done()
			conn, err := InitializeConnection(c)
			if err != nil {
				zap.S().Errorw("FOTUMUD Failed to Initialize", "error", err)
				return
			}
			zap.S().Debugw("FOTUMUD Accepting Connection", "remoteAddr", conn.RemoteAddr().String())

			if err = fotu.greeter.WriteTitle(conn); err != nil {
				zap.S().Errorw("FOTUMUD Failed to WriteTitle", "error", err)
			}
			if _, err = conn.Write([]byte("\n\n")); err != nil {
				zap.S().Errorw("FOTUMUD Failed to Write", "count", 1, "error", err)
			}
			if err = fotu.greeter.WriteGreeting(conn); err != nil {
				zap.S().Errorw("FOTUMUD Failed to WriteGreeting", "error", err)
			}
			if _, err = conn.Write([]byte("\n\n")); err != nil {
				zap.S().Errorw("FOTUMUD Failed to Write", "count", 2, "error", err)
			}
			if _, err = conn.Write([]byte("FOTUMUD is almost open for bizniss\n")); err != nil {
				zap.S().Errorw("FOTUMUD Failed to Write", "count", 3, "error", err)
			}
			zap.S().Debugw("FOTUMUD Wrote Connection", "remoteAddr", c.RemoteAddr().String(), "Sleep", 5)
			// TODO: Remove this once login works
			conn.Close()
		}()

	}
	return nil
}

func (fotu *fotuServer) Stop() error {
	zap.S().Infow("Server Stopping")
	fotu.running = false
	return nil
}

func CreateServer(cfg Config) (FOTUServer, error) {
	return &fotuServer{
		port:    cfg.Port,
		greeter: NewSimpleGreeter(stampedeArt, fotuTitle),
	}, nil
}
