package main

import (
	"github.com/webook-project-go/webook-interactive/events"
	"github.com/webook-project-go/webook-pkgs/grpcx"
)

type App struct {
	Server    *grpcx.GrpcxServer
	Service   *Service
	Consumers []events.Consumer
}
