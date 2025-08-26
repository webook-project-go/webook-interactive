package main

import (
	interactiveV1 "github.com/webook-project-go/webook-apis/gen/go/apis/interactive/v1"
)

func main() {
	app := InitApp()
	for _, c := range app.Consumers {
		_ = c.Start()
	}
	interactiveV1.RegisterInteractiveServiceServer(app.Server, app.Service)
	err := app.Server.Serve()
	if err != nil {
		panic(err)
	}
}
