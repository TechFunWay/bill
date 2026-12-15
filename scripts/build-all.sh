#!/bin/bash
set -e

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

APP_NAME="bill"
PACKAGE_PREFIX="techfunway-bill"
VERSION=$(cat VERSION | tr -d '\n')
BUILD_TIME=$(date +%Y-%m-%dT%H:%M:%S)
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS="-X smallgo/server/version.Version=${VERSION} -X smallgo/server/version.BuildTime=${BUILD_TIME} -X smallgo/server/version.GitCommit=${GIT_COMMIT} -X smallgo/server/version.AppName=${APP_NAME}"
LOCAL_GOCACHE="${GOCACHE:-/tmp/bill-go-build}"

echo "Building frontend..."
cd web && npm ci && npm run build && cd ..

echo "Copying frontend..."
mkdir -p server/static
rm -rf server/static/dist
cp -r web/dist server/static/dist

BUILD_DIR="release/${VERSION}"
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}"

# Ship the changelog with every release so the version directory is
# self-contained.
if [ -f CHANGELOG.md ]; then
  cp CHANGELOG.md "${BUILD_DIR}/CHANGELOG.md"
  echo "Copied CHANGELOG.md"
fi

# Ship the README screenshots with every release so the version directory is
# self-contained (the tracked source of truth stays docs/screenshots/).
if [ -d docs/screenshots ]; then
  mkdir -p "${BUILD_DIR}/screenshots"
  cp docs/screenshots/*.png "${BUILD_DIR}/screenshots/"
  # 只放目录，不再打 screenshots-<版本>.zip：发行版附件里不需要它
  # （2026-12-05 用户明确「截图不要弄压缩包，不上传到发行版」）。
  echo "Copied screenshots"
fi

PLATFORMS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
)

for PLATFORM in "${PLATFORMS[@]}"; do
  IFS="/" read -r GOOS GOARCH <<< "$PLATFORM"
  # 产物文件名里的系统名：Go 的 GOOS 叫 darwin，但用户只认 macos，
  # 产物一律写成 macos（2026-12-02 用户定调，全部应用统一）。
  LABEL="${GOOS/darwin/macos}"
  OUTPUT_NAME="${PACKAGE_PREFIX}-${VERSION}-${LABEL}-${GOARCH}"
  BINARY_NAME="${APP_NAME}-${GOOS}-${GOARCH}"

  echo "Building ${OUTPUT_NAME}..."

  if [ "$GOOS" = "linux" ]; then
    # Linux 交叉编译统一用本机 zig cc（2026-12-06 用户定调）：不再依赖
    # x86_64-linux-musl-gcc / aarch64-linux-musl-gcc 这两个 musl-cross 包装命令。
    ZIG_BIN="${ZIG:-}"
    if [ -z "$ZIG_BIN" ]; then
      for cand in "$ROOT_DIR"/../tmp/tools/zig-*/zig "$HOME"/tools/zig/zig "$(command -v zig 2>/dev/null || true)"; do
        if [ -x "$cand" ]; then ZIG_BIN="$cand"; break; fi
      done
    fi
    if [ -z "$ZIG_BIN" ] || [ ! -x "$ZIG_BIN" ]; then
      echo "Error: zig not found. Install zig or set ZIG=/path/to/zig" >&2
      exit 1
    fi
    case "$GOARCH" in
      amd64) ZIG_TARGET="x86_64-linux-musl" ;;
      arm64) ZIG_TARGET="aarch64-linux-musl" ;;
      *) echo "Unsupported linux arch: ${GOARCH}"; exit 1 ;;
    esac
    export ZIG_GLOBAL_CACHE_DIR="${ZIG_GLOBAL_CACHE_DIR:-${ROOT_DIR}/../tmp/tools/zig-cache}"
    export ZIG_LOCAL_CACHE_DIR="${ZIG_LOCAL_CACHE_DIR:-${ROOT_DIR}/../tmp/tools/zig-cache-local}"
    mkdir -p "$ZIG_GLOBAL_CACHE_DIR" "$ZIG_LOCAL_CACHE_DIR"
    cd server
    GOCACHE="$LOCAL_GOCACHE" CGO_ENABLED=1 GOOS=$GOOS GOARCH=$GOARCH CC="$ZIG_BIN cc -target $ZIG_TARGET" \
      go build -ldflags "${LDFLAGS} -extldflags -static" -o "${BINARY_NAME}" .
    cd "$ROOT_DIR"
  elif [ "$GOOS" = "windows" ]; then
    # Windows 也必须开 CGO：SQLite 驱动是 mattn/go-sqlite3，没有纯 Go 实现。交叉
    # 编译时 CGO_ENABLED 默认是 0，编出来的是官方 stub——程序能启动，但一碰数据库
    # 就报 "go-sqlite3 requires cgo to work"。v0.1.4 的 windows 包正是这个问题，
    # 改用 mingw 编真正的 CGO 二进制。
    if ! command -v x86_64-w64-mingw32-gcc >/dev/null 2>&1; then
      echo "Error: x86_64-w64-mingw32-gcc not found."
      echo "Install with: brew install mingw-w64"
      exit 1
    fi
    cd server
    GOCACHE="$LOCAL_GOCACHE" CGO_ENABLED=1 GOOS=$GOOS GOARCH=$GOARCH CC=x86_64-w64-mingw32-gcc \
      go build -ldflags "${LDFLAGS}" -o "${BINARY_NAME}.exe" .
    cd "$ROOT_DIR"
  else
    cd server
    GOCACHE="$LOCAL_GOCACHE" CGO_ENABLED=1 GOOS=$GOOS GOARCH=$GOARCH go build -ldflags "${LDFLAGS}" -o "${BINARY_NAME}" .
    cd "$ROOT_DIR"
  fi

  mkdir -p "${BUILD_DIR}/${OUTPUT_NAME}"

  if [ "$GOOS" = "windows" ]; then
    cp "server/${BINARY_NAME}.exe" "${BUILD_DIR}/${OUTPUT_NAME}/bill.exe"
    rm "server/${BINARY_NAME}.exe"
  else
    cp "server/${BINARY_NAME}" "${BUILD_DIR}/${OUTPUT_NAME}/bill"
    rm "server/${BINARY_NAME}"
  fi

  cp -r server/static/dist "${BUILD_DIR}/${OUTPUT_NAME}/www"

  cd "${ROOT_DIR}/${BUILD_DIR}"
  if [ "$GOOS" = "windows" ]; then
    zip -r "${OUTPUT_NAME}.zip" "${OUTPUT_NAME}"
  else
    COPYFILE_DISABLE=1 tar czf "${OUTPUT_NAME}.tar.gz" "${OUTPUT_NAME}"
  fi
  cd "$ROOT_DIR"

  rm -rf "${BUILD_DIR}/${OUTPUT_NAME}"

  echo "Built ${OUTPUT_NAME}"
done

# Copy the deployment compose files into the release directory. The version
# file gets its image tag replaced with the current version so it can run as
# soon as it is copied to the target host; the latest file tracks the latest
# image with Watchtower and is copied as-is.
sed "s|techfunways/bill:latest|techfunways/bill:${VERSION}|" deploy/docker-compose.yml > "${BUILD_DIR}/docker-compose.yml"
cp deploy/docker-compose.latest.yml "${BUILD_DIR}/docker-compose.latest.yml"
# 钉死版本的部署文件（镜像 tag 写死本版本，供稳定部署、不自动升级）。
if [ -f docker-compose.version.yml ]; then
  cp docker-compose.version.yml "${BUILD_DIR}/docker-compose.version.yml"
fi
echo "Copied docker-compose.yml and docker-compose.latest.yml"

find "${BUILD_DIR}" -name '.DS_Store' -delete 2>/dev/null || true

# 目录说明：告诉用户每个文件是什么、哪个能装飞牛（2026-12-02 实测有用户
# 把 docker-multiarch.oci.tar 当飞牛安装包导入，报「格式错误」）。
if [ -f "${ROOT_DIR}/scripts/RELEASE-README.txt" ]; then
  cp "${ROOT_DIR}/scripts/RELEASE-README.txt" "${BUILD_DIR}/"
fi

echo "All builds completed in ${BUILD_DIR}/"
