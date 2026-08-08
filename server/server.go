package server

import (
	"go.uber.org/zap"
)

type FOTUServer interface {
	Run() error
	Stop() error
}

type fotuServer struct {
}

func (fotu *fotuServer) Run() error {
	zap.S().Infow("Server Starting")
	return nil
}

func (fotu *fotuServer) Stop() error {
	zap.S().Infow("Server Stopping")
	return nil
}

func CreateServer() (FOTUServer, error) {
	return &fotuServer{}, nil
}
