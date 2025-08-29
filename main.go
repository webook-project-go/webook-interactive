package main

import (
	"context"
	interactiveV1 "github.com/webook-project-go/webook-apis/gen/go/apis/interactive/v1"
	"github.com/webook-project-go/webook-interactive/ioc"
)

func main() {
	app := InitApp()
	for _, c := range app.Consumers {
		_ = c.Start()
	}
	shutdwon := ioc.InitOTEL()
	defer shutdwon(context.Background())
	interactiveV1.RegisterInteractiveServiceServer(app.Server, app.Service)
	err := app.Server.Serve()
	if err != nil {
		panic(err)
	}
}
