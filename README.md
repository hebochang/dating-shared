# dating-shared

99 相亲的共享 Go 模块。RPC 定义在 `proto/`，生成的客户端和服务端接口在 `gen/`，HTTP 路由及 OpenAPI 在 `api/`。模块还提供服务启动、配置、身份验证、依赖连接、健康检查及 TLS 支持。各领域的业务实现在对应服务仓库。

```sh
make test check
make generate
```

生成代码使用 Go 1.27.4 和 protoc 33.0，可通过 `GO` 与 `PROTOC` 指定可执行文件。本地跨仓联调可在并列的 `dating-platform` 执行 `make workspace`。公共库以 Git 语义化标签发布，首版为 `v0.1.0`，各服务在各自的 `go.mod` 中选择版本。修改协议时，同时提交 `proto/`、`gen/`、`api/` 下相关文件。
