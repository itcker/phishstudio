#!/usr/bin/env bash
# 下载 MaxMind GeoLite2 数据库到 static/db/（用于终端操作系统 / ASN 识别）
#
# 用法:
#   1. 注册免费 MaxMind 账号并申请 License Key:
#      https://www.maxmind.com/en/geolite2/signup
#   2. export MAXMIND_LICENSE_KEY=<你的 key>
#   3. ./scripts/download-geolite2.sh
#
# 说明: 未下载时平台可正常启动，仅「中招终端系统占比 / 归属 ASN」展示不可用。
# GeoLite2 数据由 MaxMind 提供，遵循 CC BY-SA 4.0 许可（https://www.maxmind.com/en/geolite2/eula）。
set -euo pipefail

KEY="${MAXMIND_LICENSE_KEY:-}"
if [ -z "$KEY" ]; then
  echo "错误: 请先设置环境变量 MAXMIND_LICENSE_KEY" >&2
  exit 1
fi

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="$ROOT/static/db"
mkdir -p "$OUT_DIR"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

fetch() {
  local edition="$1" dest="$2"
  echo ">> 下载 $edition ..."
  curl -sSfL "https://download.maxmind.com/app/geoip_download?edition_id=${edition}&license_key=${KEY}&suffix=tar.gz" \
    -o "$TMP/${edition}.tar.gz"
  tar -xzf "$TMP/${edition}.tar.gz" -C "$TMP"
  local f
  f="$(find "$TMP" -name "${edition}.mmdb" | head -1)"
  [ -n "$f" ] || { echo "!! 未找到 ${edition}.mmdb" >&2; exit 1; }
  mv "$f" "$OUT_DIR/$dest"
}

fetch GeoLite2-City geolite2-city.mmdb
fetch GeoLite2-ASN  geolite2-asn.mmdb

ls -lh "$OUT_DIR"/geolite2-*.mmdb
echo "完成。GeoLite2 数据由 MaxMind 提供，CC BY-SA 4.0。"
