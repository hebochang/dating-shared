package api

import (
	_ "embed"

	// Load the message and service descriptors used by the dynamic HTTP gateway.
	_ "github.com/99xiangqin/dating-shared/gen/dating/account/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/discovery/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/game/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/inbox/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/interaction/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/moderation/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/profile/v1"
	_ "github.com/99xiangqin/dating-shared/gen/dating/verification/v1"
)

// RoutesJSON embeds the descriptor-driven HTTP routing contract in the server binary.
//
//go:embed routes.json
var RoutesJSON []byte
