# 业务协议边界

`routes.json` 是 HTTP 到 RPC 的路由表。JSON 请求体遵循对应 protobuf 的 ProtoJSON 格式，字段使用 `lowerCamelCase`，也接受 protobuf 的 `snake_case`。64 位整数以十进制字符串传输。所有操作使用 POST，避免认证参数出现在 URL 和访问日志中。

HTTP 成功响应使用 protobuf 输出消息本身。错误由网关返回 HTTP 状态码和统一错误对象。业务未实现时返回 gRPC `Unimplemented`，HTTP 对应 501。

受保护路由使用 `Authorization: Bearer <token>`。公开登录接口通过路由表显式声明。`x-request-id` 用于链路关联。写操作的 `Idempotency-Key` 由网关校验并注入 protobuf `idempotency_key`，请求体出现不同值时应拒绝。

用户身份从经过验证的访问令牌和可信 RPC metadata 取得。接口里的 `target_user_id`、`user_id` 等资源标识不是调用者身份。`admin` 路由只能由独立管理入口调用，最终业务权限仍由服务端负责。

生成的 protobuf 注册在 Go 的全局 descriptor registry。RPC 的完整方法名可以定位输入输出消息类型，便于网关使用 `dynamicpb.NewMessage` 和 `protojson` 做类型安全转发。

8 个 protobuf Service 分别注册到 3 个 RPC 进程。账号、资料、发现由 `account-rpc` 承载，互动、收件箱、游戏由 `interaction-rpc` 承载，认证和审核由 `verification-rpc` 承载。各服务仓库负责实现自己承载的 RPC 方法。

## 微信登录与注册

客户端完成微信开放平台移动应用 SDK 授权后，校验授权回调的 state，再将一次性 code 提交给账号接口。两个端点都要求请求头 `Content-Type: application/json` 和 `Idempotency-Key`。同一次操作的网络重试应复用请求体和同一个幂等键，每次新授权或下一次令牌刷新应更换幂等键。

| 端点 | JSON 请求示例 | 用途 |
| --- | --- | --- |
| `POST /v1/account/login` | `{"code":"<微信 SDK 返回的 code>","deviceId":"<可选安装标识>"}` | 首次授权时创建账号，再次登录返回同一 userId |
| `POST /v1/account/refresh` | `{"refreshToken":"<当前应用刷新令牌>","deviceId":"<同一安装标识>"}` | 轮换刷新令牌并签发新的访问令牌 |

成功响应包含 `userId`、`accessToken`、`refreshToken` 和访问令牌到期时间 `expiresAt`。首次创建账号时返回 `isNewUser: true`。按 ProtoJSON 默认规则，该字段缺省表示 false。客户端刷新后应当同时保存新返回的两个令牌。HTTP 请求使用 `Authorization: Bearer <accessToken>`，WebSocket 在连接后的第一帧发送 `{"type":"authenticate","token":"<accessToken>"}`。

## 协议生成

重新生成 Go 协议代码执行 `bash proto/generate.sh`，依赖 Go 和 protoc 33.0，脚本会安装固定版本的 Go 插件，同时更新 HTTP 文档。单独更新 HTTP 文档执行 `go run ./api/specgen`。`openapi.json` 与 `dating.api` 用于接口设计和客户端对接，路由和消息定义以 `routes.json` 与 `proto/` 为准。
