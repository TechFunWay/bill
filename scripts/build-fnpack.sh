#!/usr/bin/env bash
# 统一使用本机 zig cc 交叉编译，并同时构建直连版与飞牛网关版前端。
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
exec "$ROOT_DIR/scripts/build-fnpack-local.sh" "$@"
