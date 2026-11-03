#!/usr/bin/env bash
# ISUCON 練習用ポータルをベンチサーバーに配って systemd で起動する。
#
#   deploy.sh <bench host> <contest key> [target host...] [--bench-cmd '...'] [--port 9000] [--no-sg]
#
#   <bench host>   ベンチを実行するサーバーの ssh 名(例: i1)。ポータルもここで動く。
#   <contest key>  contests.json の key(isucon9-qualify など)。custom なら --bench-cmd 必須。
#   [target host]  ベンチの向き先に加える台の ssh 名(例: i2 i3)。省略すると bench host 自身だけ。
#                  各台のプライベート IP は ssh して `hostname -I` で調べる。
#   --bench-cmd    大会の既定のベンチコマンドを上書きする(bench host 自身に向ける形で書く)。
#   --port         ポータルのポート(既定 9000)。SG にも同じポートを開ける。
#   --sg-id        ポートを開ける SG の ID。省略時は環境変数 ISUCON_SG_ID、無ければ
#                  hoge-times-context の isucon-deploy/env.local(このリポジトリがそのサブモジュールのとき)から読む。
#   --no-sg        SG の変更をしない。
#
# 前提: ssh <host> で isucon ユーザーに入れること(isucon-deploy が ~/.ssh/isucon.conf を書く)。
#       SG を開けるには AWS CLI(既定の profile は private。AWS_PROFILE で変更)。
set -euo pipefail
cd "$(dirname "$0")"

usage() { sed -n '2,16p' "$0"; exit 1; }
[ $# -ge 2 ] || usage
BENCH_HOST=$1; CONTEST=$2; shift 2
TARGET_HOSTS=(); BENCH_CMD=""; PORT=9000; SG=1; SG_ID="${ISUCON_SG_ID:-}"
while [ $# -gt 0 ]; do
  case "$1" in
    --bench-cmd) BENCH_CMD=$2; shift 2 ;;
    --port) PORT=$2; shift 2 ;;
    --sg-id) SG_ID=$2; shift 2 ;;
    --no-sg) SG=0; shift ;;
    -*) echo "unknown option: $1" >&2; usage ;;
    *) TARGET_HOSTS+=("$1"); shift ;;
  esac
done

if ! python3 -c "import json,sys; d=json.load(open('contests.json')); sys.exit(0 if '$CONTEST' in d else 1)"; then
  echo "!! 未知の大会 key です: $CONTEST(contests.json を参照)" >&2; exit 1
fi
if [ "$CONTEST" = custom ] && [ -z "$BENCH_CMD" ]; then
  echo "!! contest=custom のときは --bench-cmd が必要です" >&2; exit 1
fi

echo "== ビルド(web → Go, linux/amd64)"
make -s build-linux

echo "== 向き先のプライベート IP を調べます"
targets_json="[{\"name\":\"$BENCH_HOST\",\"ip\":\"127.0.0.1\"}"
for h in ${TARGET_HOSTS[@]+"${TARGET_HOSTS[@]}"}; do
  ip=$(ssh -o BatchMode=yes "$h" 'hostname -I | awk "{print \$1}"')
  [ -n "$ip" ] || { echo "!! $h のプライベート IP が取れません" >&2; exit 1; }
  echo "   $h = $ip"
  targets_json="$targets_json,{\"name\":\"$h\",\"ip\":\"$ip\"}"
done
targets_json="$targets_json]"

config=$(python3 - "$CONTEST" "$targets_json" "$BENCH_CMD" <<'PY'
import json, sys
contest, targets, bench_cmd = sys.argv[1], json.loads(sys.argv[2]), sys.argv[3]
cfg = {"contest": contest, "targets": targets}
if bench_cmd:
    cfg["bench_cmd"] = bench_cmd
print(json.dumps(cfg, ensure_ascii=False, indent=2))
PY
)

echo "== $BENCH_HOST に配ります(/home/isucon/portal)"
ssh -o BatchMode=yes "$BENCH_HOST" 'mkdir -p ~/portal/data'
scp -q build/portal-linux-amd64 "$BENCH_HOST:~/portal/portal.new"
printf '%s\n' "$config" | ssh "$BENCH_HOST" 'cat > ~/portal/config.json'
printf 'PORT=%s\n' "$PORT" | ssh "$BENCH_HOST" 'cat > ~/portal/env'
ssh "$BENCH_HOST" 'sudo tee /etc/systemd/system/isucon-portal.service >/dev/null' < portal.service
ssh "$BENCH_HOST" 'sudo systemctl stop isucon-portal 2>/dev/null || true; mv ~/portal/portal.new ~/portal/portal && chmod +x ~/portal/portal && sudo systemctl daemon-reload && sudo systemctl enable --now isucon-portal && sleep 1 && systemctl is-active isucon-portal'

if [ "$SG" = 1 ]; then
  if [ -z "$SG_ID" ]; then
    for env_local in ../../.claude/skills/isucon-deploy/env.local ../.claude/skills/isucon-deploy/env.local; do
      if [ -f "$env_local" ]; then
        SG_ID=$(awk -F= '/^ISUCON_SG_ID=/{print $2}' "$env_local")
        break
      fi
    done
  fi
  if [ -n "$SG_ID" ]; then
    echo "== SG $SG_ID に tcp/$PORT を開けます(既に開いていればそのまま)"
    err=$(mktemp)
    AWS_PROFILE="${AWS_PROFILE:-private}" aws ec2 authorize-security-group-ingress --region ap-northeast-1 \
      --group-id "$SG_ID" --protocol tcp --port "$PORT" --cidr 0.0.0.0/0 >/dev/null 2>"$err" \
      || { grep -q InvalidPermission.Duplicate "$err" && echo "   (開いていました)" || { cat "$err" >&2; echo "!! SG を開けられませんでした。--sg-id か --no-sg を付けて再実行するか、手で開けてください" >&2; }; }
    rm -f "$err"
  else
    echo "   SG の ID が分からないので触りません(--sg-id か ISUCON_SG_ID で指定)"
  fi
fi

PUB=$(ssh -G "$BENCH_HOST" | awk '/^hostname /{print $2}')
echo
echo "== 完了: http://$PUB:$PORT/"
curl -s --max-time 5 "http://$PUB:$PORT/api/config" || echo "(まだ応答がありません。数秒後に開いてください)"
echo
