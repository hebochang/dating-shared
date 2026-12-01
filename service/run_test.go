package service

import (
	"testing"

	"github.com/99xiangqin/dating-shared/config"
)

func TestRoleBelongsToExecutable(t *testing.T) {
	c := config.Config{Role: "rpc", Domain: "account"}
	if err := validateRole(c, []string{"rpc"}, "account"); err != nil {
		t.Fatal(err)
	}
	if err := validateRole(c, []string{"rpc"}, "interaction"); err == nil {
		t.Fatal("account config accepted by interaction executable")
	}
	if err := validateRole(c, []string{"api", "admin", "websocket"}, ""); err == nil {
		t.Fatal("RPC config accepted by gateway executable")
	}
}
