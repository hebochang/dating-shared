#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
protoc_bin="$(command -v "${PROTOC:-protoc}")" || {
  echo "Install protoc 33.0 or set PROTOC to its executable." >&2
  exit 1
}
if [[ "$("$protoc_bin" --version)" != 'libprotoc 33.0' ]]; then
  echo "Protocol regeneration requires protoc 33.0." >&2
  exit 1
fi
go_bin="${GO_BIN:-go}"
plugin_dir="$PWD/.tools/bin"
mkdir -p "$plugin_dir"
GOBIN="$plugin_dir" "$go_bin" install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
GOBIN="$plugin_dir" "$go_bin" install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2

module=github.com/99xiangqin/dating-shared
LC_ALL=C
export LC_ALL
PATH="$plugin_dir:$PATH" "$protoc_bin" --proto_path=proto \
  --go_out=. --go_opt="module=$module" \
  --go-grpc_out=. --go-grpc_opt="module=$module" \
  proto/dating/*/v1/*.proto

"$go_bin" run ./api/specgen
