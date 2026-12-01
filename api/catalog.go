package api

import (
	_ "embed"

	// 加载动态 HTTP 网关使用的消息描述符和服务描述符。
	_ "github.com/99xiangqin/dating-shared/gen/dating/account/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/discovery/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/game/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/inbox/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/interaction/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/moderation/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/profile/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/verification/v1"
)

// RoutesJSON 把由描述符驱动的 HTTP 路由契约嵌入服务端二进制。
//
//go:embed routes.json
var RoutesJSON []byte
