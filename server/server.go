package server

import (
	"fmt"
	"net"
	"os"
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

func (fotu *fotuServer) mainLoop(wg *sync.WaitGroup) error {
	fotu.running = true
	defer fotu.listener.Close()
	defer wg.Done()
	for {
		if !fotu.running {
			zap.S().Debugw("FOTUMud Shutting Down", "running", fotu.running)
			break
		}
		conn, err := fotu.listener.Accept()
		if err != nil {
			zap.S().Errorw("FOTUMUD Failed to Accept", "error", err)
			continue
		}
		zap.S().Debugw("FOTUMUD Accepting Connection", "remoteAddr", conn.RemoteAddr().String())
		fotuTxt, err := os.ReadFile("assets/ascii/login-screens/fotu.art")
		if err != nil {
			zap.S().Errorw("FOTUMUD Failed to Read Title File", "error", err)
		}
		fotuImage, err := os.ReadFile("assets/ascii/login-screens/unicorn-stampede.art")
		if err != nil {
			zap.S().Errorw("FOTUMUD Failed to Read Title File", "error", err)
		}
		conn.Write(fotuTxt)
		conn.Write([]byte("\n\n"))
		conn.Write(fotuImage)
		conn.Write([]byte("\n\n"))
		conn.Write([]byte("FOTUMUD is almost open for bizniss\n"))
		conn.Close()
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
		port: cfg.Port,
	}, nil
}
