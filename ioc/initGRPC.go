package ioc

import (
	"github.com/spf13/viper"
	"github.com/webook-project-go/webook-pkgs/grpcx"
	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc"
)

func InitGrpcServer(client *clientv3.Client) *grpcx.GrpcxServer {
	type Config struct {
		Addr     string `yaml:"addr"`
		Protocol string `yaml:"protocol"`
	}
	var cfg Config
	err := viper.UnmarshalKey("grpc.server", &cfg)
	if err != nil {
		panic(err)
	}
	server := grpcx.NewGrpcxServer(client, grpc.NewServer(), grpcx.Config{
		TTL:      30,
		Name:     "interactive",
		Addr:     cfg.Addr,
		Protocol: cfg.Protocol,
	})
	return server
}
