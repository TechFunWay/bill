#!/usr/bin/env bash
# ---- 飞牛打包签名（统一口径，源自父仓库 fnos-signing/README.md）----
# 有开发者证书 -> 签名打包；无证书 -> --nosign 打调试包(不能上架)；旧版 fnpack 无 cert 子命令 -> 原样构建。
fnpack_build() {
  if ! fnpack cert --help >/dev/null 2>&1; then
    fnpack build
    return
  fi
  if fnpack cert status 2>&1 | grep -qi 'not configured'; then
    echo "⚠️  本机未导入飞牛开发者证书，改用 --nosign 打调试包（此包不能提交上架）" >&2
    fnpack build --nosign
  else
    fnpack build
  fi
}

# build-fnpack-local.sh — 不用 Docker，直接用 zig cc 交叉编译并打飞牛 fpk
#
# 用法: ./scripts/build-fnpack-local.sh [amd64|arm64|both]
# 产物: release/<版本>/techfunway-bill_v<版本>_{x86,arm64}.fpk
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

# DSH 会把 HOME 重定向到内网仓库，Go/zig 的默认缓存目录可能不可写。
# 与 build-all.sh 保持一致，显式落到父仓库 tmp/tools 下。
export GOCACHE="${GOCACHE:-$ROOT_DIR/../tmp/tools/go-build-cache}"
export ZIG_GLOBAL_CACHE_DIR="${ZIG_GLOBAL_CACHE_DIR:-$ROOT_DIR/../tmp/tools/zig-cache}"
export ZIG_LOCAL_CACHE_DIR="${ZIG_LOCAL_CACHE_DIR:-$ROOT_DIR/../tmp/tools/zig-cache-local}"
mkdir -p "$GOCACHE" "$ZIG_GLOBAL_CACHE_DIR" "$ZIG_LOCAL_CACHE_DIR"

TARGETS="${1:-both}"
ZIG="${ZIG:-$ROOT_DIR/../tmp/tools/zig-macos-aarch64-0.13.0/zig}"
[ -x "$ZIG" ] || ZIG="$(command -v zig || true)"
[ -n "$ZIG" ] && [ -x "$ZIG" ] || { echo "未找到 zig，请设置 ZIG 指向 zig 可执行文件"; exit 1; }

APP_NAME=$(python3 -c "import json; print(json.load(open('app.json'))['appname'])")
FNOS_PKG_NAME=$(awk -F'=' '/^appname/ {gsub(/^[ \t]+|[ \t]+$/, "", $2); print $2}' fnpack/manifest)
VERSION=$(cat VERSION | tr -d '\n')
BUILD_TIME=$(date +%Y-%m-%dT%H:%M:%S)
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS="-X smallgo/server/version.Version=${VERSION} -X smallgo/server/version.BuildTime=${BUILD_TIME} -X smallgo/server/version.GitCommit=${GIT_COMMIT} -X smallgo/server/version.AppName=${APP_NAME}"

# 飞牛应用中心 2026-12-21 审核驳回：统一网关入口要求 os_min_version ≥ 1.1.3100。
# 真源是 fnpack/manifest 与 app.json 的 os_min_version；这里做构建期硬门禁，
# 低于 1.1.3100 直接打包失败，防止下次再因旧版本声明被打回。
check_os_min_version() {
  python3 - "$@" <<'PY'
import json, re, sys

need = (1, 1, 3100)

def value_of(path):
    if path.endswith(".json"):
        return json.load(open(path, encoding="utf-8"))["fnos"]["os_min_version"]
    m = re.search(r"^os_min_version\s*=\s*(\S+)", open(path, encoding="utf-8").read(), re.M)
    return m.group(1) if m else ""

bad = False
for path in sys.argv[1:]:
    v = value_of(path)
    print(f"os_min_version  {path} = {v}")
    try:
        ok = tuple(int(x) for x in v.split(".")) >= need
    except ValueError:
        ok = False
    if not ok:
        bad = True
if bad:
    sys.exit("错误：os_min_version 低于统一网关要求的 1.1.3100，飞牛上架会被审核驳回")
PY
}

check_os_min_version app.json fnpack/manifest

# 桌面主入口必须是统一网关 + type=url（新页面打开）
python3 - <<'PY'
import json
with open("fnpack/app/ui/config", encoding="utf-8") as source:
    config = json.load(source)
entries = config[".url"]
main = entries.get("techfunway-bill.main")
login = entries.get("techfunway-bill.FnOSLogin")
if not main or main.get("type") != "url":
    raise SystemExit("fnOS main entry must use type=url")
if main.get("protocol") != "" or main.get("gatewayPrefix") != "/app/techfunway-bill" or main.get("gatewaySocket") != "app.sock":
    raise SystemExit("fnOS main entry must be a unified-gateway entry")
if main.get("url") != "/app/techfunway-bill":
    raise SystemExit("fnOS main entry must land on the gateway-prefixed SPA root")
if not login or login.get("gatewayPrefix") != "/app/techfunway-bill" or not login.get("noDisplay") or login.get("url") != "/app/techfunway-bill/fnos-entry.html":
    raise SystemExit("fnOS hidden entry must point to the login trampoline and stay hidden")
PY

echo "构建前端（直连版 + 网关前缀版）…"
npm --prefix web ci --no-audit --no-fund >/dev/null
rm -rf tmp/fnos-direct-web tmp/fnos-gateway-web
mkdir -p tmp/fnos-direct-web tmp/fnos-gateway-web
VITE_FNOS_APP=false npm --prefix web run build >/dev/null
cp -R web/dist/. tmp/fnos-direct-web/
VITE_FNOS_APP=true VITE_BASE_PATH="/app/${FNOS_PKG_NAME}/" npm --prefix web run build >/dev/null
cp -R web/dist/. tmp/fnos-gateway-web/

BUILD_DIR="release/${VERSION}"
mkdir -p "${BUILD_DIR}"
mkdir -p tmp

build_one() {
  local ARCH="$1" FILE_ARCH="$2" ZTARGET="$3" FNOS_PLATFORM="$4"
  echo "编译 linux/${ARCH}（zig cc）…"
  ( cd server && CGO_ENABLED=1 CC="${ZIG} cc -target ${ZTARGET}" GOOS=linux GOARCH="${ARCH}" \
      go build -ldflags "${LDFLAGS} -linkmode external -extldflags -static" -o "../tmp/bill-linux-${ARCH}" . )

  local BUILD_PACK="${BUILD_DIR}/${APP_NAME}_${ARCH}"
  rm -rf "${BUILD_PACK}"
  mkdir -p "${BUILD_PACK}/app"
  cp -r fnpack/cmd fnpack/config fnpack/wizard "${BUILD_PACK}/"
  cp -r fnpack/app/ui "${BUILD_PACK}/app/"
  cp fnpack/ICON.PNG fnpack/ICON_256.PNG "${BUILD_PACK}/"
  cp "tmp/bill-linux-${ARCH}" "${BUILD_PACK}/app/bill"
  chmod +x "${BUILD_PACK}/app/bill"
  cp -R tmp/fnos-direct-web/. "${BUILD_PACK}/app/www/"
  cp -R tmp/fnos-gateway-web/. "${BUILD_PACK}/app/ui/"
  sed "s/^platform.*/platform                   = ${FNOS_PLATFORM}/" fnpack/manifest > "${BUILD_PACK}/manifest"
  sed -i '' "s/^version.*/version                    = ${VERSION#v}/" "${BUILD_PACK}/manifest" 2>/dev/null || \
    sed -i "s/^version.*/version                    = ${VERSION#v}/" "${BUILD_PACK}/manifest"
  check_os_min_version "${BUILD_PACK}/manifest"
  find "${BUILD_PACK}" -name '.DS_Store' -delete

  ( cd "${BUILD_PACK}" && fnpack_build )
  if [ -f "${BUILD_PACK}/${FNOS_PKG_NAME}.fpk" ]; then
    mv "${BUILD_PACK}/${FNOS_PKG_NAME}.fpk" "${BUILD_DIR}/${FNOS_PKG_NAME}_${VERSION}_${FILE_ARCH}.fpk"
  elif [ -f "${BUILD_PACK}/../${FNOS_PKG_NAME}.fpk" ]; then
    mv "${BUILD_PACK}/../${FNOS_PKG_NAME}.fpk" "${BUILD_DIR}/${FNOS_PKG_NAME}_${VERSION}_${FILE_ARCH}.fpk"
  else
    echo "打包失败：未找到 fpk"; exit 1
  fi
  rm -rf "${BUILD_PACK}"
  echo "完成 ${FNOS_PKG_NAME}_${VERSION}_${FILE_ARCH}.fpk"
}

case "${TARGETS}" in
  amd64|x86) build_one amd64 x86 x86_64-linux-musl x86 ;;
  arm64)     build_one arm64 arm64 aarch64-linux-musl arm ;;
  both)      build_one amd64 x86 x86_64-linux-musl x86; build_one arm64 arm64 aarch64-linux-musl arm ;;
  *) echo "用法: $0 [amd64|arm64|both]"; exit 1 ;;
esac

echo "恢复标准前端构建（直连端口用）…"
rm -rf tmp/fnos-direct-web tmp/fnos-gateway-web
VITE_FNOS_APP=false npm --prefix web run build >/dev/null
rm -rf server/static/dist
mkdir -p server/static
cp -R web/dist/. server/static/dist/

echo "产物："
ls -lh "${BUILD_DIR}"/*.fpk
