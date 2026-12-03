#!/usr/bin/env bash
# ============================================================
# 蓝绿发布脚本：新实例就绪后平滑切换 Caddy upstream，旧实例保留可即时回滚
# 用法: ./deploy.sh <新版本号>   例如: ./deploy.sh 0.3.11
# 注意: Caddyfile 必须保持 inode 原地写（cat > file），sed -i 的 rename
#       替换会让 bind mount 单文件脱钩，容器内永远看到旧内容！
# ============================================================
set -euo pipefail

NEW_TAG="${1:?用法: deploy.sh <新版本号>}"
DIR="$(cd "$(dirname "$0")" && pwd)"
COMPOSE="docker compose -f $DIR/docker-compose.yml --env-file $DIR/.env --profile next"
ACTIVE_FILE="$DIR/.deploy-active"

ACTIVE=$(cat "$ACTIVE_FILE" 2>/dev/null || echo "sub2api")
if [ "$ACTIVE" = "sub2api" ]; then
  STANDBY=sub2api-next; TAG_VAR=SUB2API_TAG_NEXT
else
  STANDBY=sub2api; TAG_VAR=SUB2API_TAG
fi

echo "[1/7] standby=$STANDBY 写入镜像 tag: $TAG_VAR=$NEW_TAG"
sed -i "s|^$TAG_VAR=.*|$TAG_VAR=$NEW_TAG|" "$DIR/.env"

echo "[2/7] 拉取镜像 ghcr.io/aealen/sub2api:$NEW_TAG"
$COMPOSE pull "$STANDBY"

echo "[3/7] 启动 standby 并等待健康（最长 150s）"
$COMPOSE up -d "$STANDBY"
STATUS="starting"
for i in $(seq 1 50); do
  STATUS=$(docker inspect --format '{{.State.Health.Status}}' "aowu-$STANDBY" 2>/dev/null || echo "starting")
  [ "$STATUS" = "healthy" ] && break
  sleep 3
done
if [ "$STATUS" != "healthy" ]; then
  echo "✗ standby 未就绪（status=$STATUS），中止发布：active($ACTIVE) 未动，流量无影响"
  exit 1
fi
echo "    standby healthy ✓"

echo "[4/7] 切换 Caddy upstream → $STANDBY:8080"
cp "$DIR/caddy/Caddyfile" "$DIR/caddy/Caddyfile.bak"
# Caddyfile 以目录挂载（./caddy -> /etc/caddy），宿主侧 sed -i 的 rename 在容器内立即可见
sed -i "s|reverse_proxy .*|reverse_proxy $STANDBY:8080|" "$DIR/caddy/Caddyfile"

# 防御：确认容器内 Caddyfile 真的更新了（bind mount inode 脱钩时会看到旧内容）
if ! docker exec aowu-caddy grep -q "$STANDBY:8080" /etc/caddy/Caddyfile; then
  echo "✗ 容器内 Caddyfile 未更新（inode 脱钩或写入失败），还原并中止，流量无影响"
  cp "$DIR/caddy/Caddyfile.bak" "$DIR/caddy/Caddyfile.tmp"
  cat "$DIR/caddy/Caddyfile.tmp" > "$DIR/caddy/Caddyfile"
  rm -f "$DIR/caddy/Caddyfile.tmp"
  exit 1
fi

RELOAD_OK=0
for i in 1 2 3; do
  if docker exec aowu-caddy caddy reload --config /etc/caddy/Caddyfile 2>/dev/null; then RELOAD_OK=1; break; fi
  echo "    reload 第 $i 次失败，重试..."; sleep 2
done
if [ "$RELOAD_OK" != "1" ]; then
  echo "✗ caddy reload 失败，还原 Caddyfile"
  cp "$DIR/caddy/Caddyfile.bak" "$DIR/caddy/Caddyfile.tmp"
  cat "$DIR/caddy/Caddyfile.tmp" > "$DIR/caddy/Caddyfile"
  rm -f "$DIR/caddy/Caddyfile.tmp"
  docker exec aowu-caddy caddy reload --config /etc/caddy/Caddyfile || true
  exit 1
fi
sleep 1
HTTP_PRE=$(curl -s -o /dev/null -w '%{http_code}' https://aowu-ai.moe/ || echo "000")
echo "    切流后预检（旧实例未停）: $HTTP_PRE"
if [ "$HTTP_PRE" != "200" ]; then
  echo "✗ 新实例预检非 200，还原 Caddyfile（旧实例未停，流量无影响）"
  cp "$DIR/caddy/Caddyfile.bak" "$DIR/caddy/Caddyfile.tmp"
  cat "$DIR/caddy/Caddyfile.tmp" > "$DIR/caddy/Caddyfile"
  rm -f "$DIR/caddy/Caddyfile.tmp"
  docker exec aowu-caddy caddy reload --config /etc/caddy/Caddyfile || true
  exit 1
fi

echo "[5/7] 停止旧实例 $ACTIVE（容器保留，回滚 = docker start aowu-$ACTIVE）"
$COMPOSE stop "$ACTIVE"

echo "$STANDBY" > "$ACTIVE_FILE"

echo "[6/7] 验证生产站点"
sleep 2
HTTP_CODE=$(curl -s -o /dev/null -w '%{http_code}' https://aowu-ai.moe/ || echo "000")
echo "    https://aowu-ai.moe → $HTTP_CODE"
if [ "$HTTP_CODE" != "200" ]; then
  echo "⚠ 站点非 200！回滚方法（见 ROLLBACK_HINT.txt）"
  exit 1
fi

echo "✅ 发布完成: active=$STANDBY ($NEW_TAG)"
cat > "$DIR/ROLLBACK_HINT.txt" <<HINT
# 回滚（把流量切回 $ACTIVE 旧实例）:
sed 's|reverse_proxy .*|reverse_proxy $ACTIVE:8080|' $DIR/caddy/Caddyfile > $DIR/caddy/Caddyfile.tmp
cat $DIR/caddy/Caddyfile.tmp > $DIR/caddy/Caddyfile && rm -f $DIR/caddy/Caddyfile.tmp
docker exec aowu-caddy caddy reload --config /etc/caddy/Caddyfile
docker start aowu-$ACTIVE
echo $ACTIVE > $DIR/.deploy-active
$COMPOSE stop $STANDBY
HINT

echo "[7/7] 清理旧镜像（保留最近 2 个版本：当前 + 上一个可回滚版本）"
KEEP_A=$(grep -E '^SUB2API_TAG=' "$DIR/.env" | cut -d= -f2)
KEEP_B=$(grep -E '^SUB2API_TAG_NEXT=' "$DIR/.env" | cut -d= -f2)
if [ -z "$KEEP_A" ] || [ -z "$KEEP_B" ]; then
  echo "    ⚠ .env 中缺少 SUB2API_TAG / SUB2API_TAG_NEXT，跳过清理（安全保护）"
else
  # 用 "tag + 空格" 精确匹配，避免 0.3.2 误命中 0.3.21
  OLD=$(docker images --format '{{.Repository}}:{{.Tag}} {{.ID}}' \
    | grep '^ghcr.io/aealen/sub2api:.* ' \
    | grep -vF -e "ghcr.io/aealen/sub2api:$KEEP_A " -e "ghcr.io/aealen/sub2api:$KEEP_B " \
    | awk '{print $2}' | sort -u || true)
  if [ -z "$OLD" ]; then
    echo "    无旧镜像需要清理"
  else
    echo "    保留 $KEEP_A / $KEEP_B，清理 $(printf '%s\n' "$OLD" | wc -l) 个旧镜像"
    printf '%s\n' "$OLD" | xargs -r docker rmi 2>&1 | tail -5 || echo "    （部分镜像被容器引用，已跳过，不影响使用）"
  fi
fi
