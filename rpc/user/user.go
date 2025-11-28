package main

import (
	"flag"
	"fmt"

	"github.com/hjb2638/xiaoxiangquan/rpc/user/internal/config"
	"github.com/hjb2638/xiaoxiangquan/rpc/user/internal/server"
	"github.com/hjb2638/xiaoxiangquan/rpc/user/internal/svc"
	"github.com/hjb2638/xiaoxiangquan/rpc/user/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/user.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterUserServer(grpcServer, server.NewUserServer(ctx))

		if c.RpcServerConf.Mode == service.DevMode || c.RpcServerConf.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting user rpc server at %s...\n", c.RpcServerConf.ListenOn)
	s.Start()
}
