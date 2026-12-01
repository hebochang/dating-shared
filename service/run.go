// Package service runs a go-zero process with the shared CLI, management endpoints
// and dependency lifecycle.
package service

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/99xiangqin/dating-shared/config"
	"github.com/99xiangqin/dating-shared/dependencies"
	"github.com/99xiangqin/dating-shared/health"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/proc"
	zmetrics "github.com/zeromicro/go-zero/core/prometheus"
)

// Process describes the lifecycle of a single configured role. Start blocks until
// shutdown. Check and Close are optional. Close runs before dependencies are closed.
type Process struct {
	Start func() error
	Check func(context.Context) error
	Close func()
}

// Run loads the service configuration and runs a process for one of the given roles.
func Run(roles []string, prepare func(config.Config, *dependencies.Clients) (Process, error)) {
	runCLI(roles, "", prepare)
}

func runCLI(roles []string, group string, prepare func(config.Config, *dependencies.Clients) (Process, error)) {
	path := flag.String("f", "/app/config.yaml", "service configuration")
	check := flag.Bool("check", false, "validate configuration and exit")
	flag.Parse()
	c, err := config.Load(*path)
	if err == nil {
		err = validateRole(c, roles, group)
	}
	if err == nil && !*check {
		err = run(c, prepare)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func validateRole(c config.Config, roles []string, group string) error {
	if !slices.Contains(roles, c.Role) {
		return fmt.Errorf("unsupported role %q for this executable (expected %v)", c.Role, roles)
	}
	if group != "" && c.Domain != group {
		return fmt.Errorf("unsupported RPC group %q for this executable (expected %q)", c.Domain, group)
	}
	return nil
}

func run(c config.Config, prepare func(config.Config, *dependencies.Clients) (Process, error)) error {
	// Serve only metrics on a private mux. The default mux also registers pprof.
	if c.Prometheus.Host != "" {
		listener, err := net.Listen("tcp", net.JoinHostPort(c.Prometheus.Host, strconv.Itoa(c.Prometheus.Port)))
		if err != nil {
			return err
		}
		mux := http.NewServeMux()
		mux.Handle("GET "+c.Prometheus.Path, promhttp.Handler())
		metrics := &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second, WriteTimeout: 10 * time.Second}
		go func() { _ = metrics.Serve(listener) }()
		defer metrics.Close()
		c.Prometheus.Host = ""
		zmetrics.Enable()
	}
	c.DevServer.Enabled = false
	clients, err := dependencies.Open(c)
	if err != nil {
		return err
	}
	defer clients.Close()
	process, err := prepare(c, clients)
	if err != nil {
		return err
	}
	if process.Close != nil {
		defer process.Close()
	}

	management := health.New(c, func(ctx context.Context) error {
		if err := clients.Check(ctx); err != nil {
			return err
		}
		if process.Check != nil {
			return process.Check(ctx)
		}
		return nil
	})
	listener, err := net.Listen("tcp", management.HTTP.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	go func() {
		if err := management.HTTP.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logx.Error("management listener stopped")
		}
	}()
	defer management.HTTP.Close()
	proc.AddWrapUpListener(func() { management.Draining.Store(true) })
	return process.Start()
}
