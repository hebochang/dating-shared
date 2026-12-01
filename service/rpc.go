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

// RunRPC 启动一个 RPC 分组的服务。Register 应绑定该分组的全部 protobuf 服务。
func RunRPC(group string, register func(*grpc.Server)) {
	RunRPCWithClients(group, func(server *grpc.Server, _ config.Config, _ *dependencies.Clients) {
		register(server)
	})
}

// RunRPCWithClients 在注册处理器时提供已配置的依赖。
// 运行时持有这些客户端，并在进程关闭时关闭它们。
func RunRPCWithClients(group string, register func(*grpc.Server, config.Config, *dependencies.Clients)) {
	runCLI([]string{"rpc"}, group, func(c config.Config, clients *dependencies.Clients) (Process, error) {
		var rc zrpc.RpcServerConf
		if err := conf.FillDefault(&rc); err != nil {
			return Process{}, err
		}
		rc.ServiceConf, rc.ListenOn = c.ServiceConf, c.RPC.ListenOn
		rc.MethodTimeouts = c.RPC.MethodTimeouts
		rc.Middlewares.Stat = false // 请求日志可能包含私密消息正文。
		rc.Middlewares.Breaker = false

		server, err := zrpc.NewServer(rc, func(server *grpc.Server) {
			register(server, c, clients)
		})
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
