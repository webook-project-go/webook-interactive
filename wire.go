//go:build wireinject

package main

import (
	"github.com/google/wire"
	_ "github.com/webook-project-go/webook-interactive/config"
	"github.com/webook-project-go/webook-interactive/ioc"
	"github.com/webook-project-go/webook-interactive/repository"
	"github.com/webook-project-go/webook-interactive/repository/cache"
	"github.com/webook-project-go/webook-interactive/repository/dao"
	"github.com/webook-project-go/webook-interactive/service"
)

var interactiveServiceProvider = wire.NewSet(
	service.NewInteractiveService,
	repository.NewInteractiveRepository,
	cache.NewInteractiveCache,
	dao.NewInterActiveDao,
)

var thirdPartyProvider = wire.NewSet(
	ioc.InitDatabase,
	ioc.InitRedis,
	ioc.InitKafka,
	ioc.InitLogger,
	ioc.InitConsumer,
	ioc.InitEtcd,
)

func InitApp() *App {
	wire.Build(
		wire.Struct(new(App), "*"),
		thirdPartyProvider,
		NewService,
		interactiveServiceProvider,
		ioc.InitGrpcServer,
	)
	return new(App)
}
