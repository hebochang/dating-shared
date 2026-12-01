package service

import (
	"os"

	"github.com/99xiangqin/dating-shared/auth"
	"github.com/99xiangqin/dating-shared/config"
	"github.com/99xiangqin/dating-shared/dependencies"
	"github.com/99xiangqin/dating-shared/tlsutil"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// RunRPC runs one RPC group's server. Register should bind all of its protobuf services.
func RunRPC(group string, register func(*grpc.Server)) {
	runCLI([]string{"rpc"}, group, func(c config.Config, _ *dependencies.Clients) (Process, error) {
		var rc zrpc.RpcServerConf
		if err := conf.FillDefault(&rc); err != nil {
			return Process{}, err
		}
		rc.ServiceConf, rc.ListenOn = c.ServiceConf, c.RPC.ListenOn
		rc.Middlewares.Stat = false // Request logging can include private message bodies.
		rc.Middlewares.Breaker = false

		server, err := zrpc.NewServer(rc, register)
		if err != nil {
			return Process{}, err
		}
		server.AddUnaryInterceptors(auth.ServiceInterceptor(os.Getenv(c.Security.ServiceTokenEnv)))
		if c.Security.TLS.Enabled {
			cfg, err := tlsutil.TLS(c.Security.TLS, true)
			if err != nil {
				server.Stop()
				return Process{}, err
			}
			server.AddOptions(grpc.Creds(credentials.NewTLS(cfg)))
			server.AddUnaryInterceptors(auth.AdminPeerInterceptor())
		}
		return Process{
			Start: func() error {
				server.Start()
				return nil
			},
			Close: server.Stop,
		}, nil
	})
}
