#!/usr/bin/env bash
# 手元の動作確認用のダミーのベンチ。ISUCON2026 のベンチの出力に似せてある。
for d in 1 2 3; do
  for r in asia europe america; do
    echo "time=$(date -u +%Y-%m-%dT%H:%M:%S.000Z) level=INFO msg=\"$r $d 日目: $((RANDOM % 20 + 5)) 人\""
    sleep 0.5
  done
done
score=$((RANDOM % 3000 + 1000))
cat <<JSON
{
  "pass": true,
  "score": $score,
  "messages": [
    "asia の投稿期間を開けません: POST /api/admin/posting-window: 応答がタイムアウトしました"
  ]
}
JSON
