# ISUCON2026 ポータル観察メモ(2026-11-03、portal.isucon.net)

## 画面と URL

| 画面 | URL | 内容 |
|---|---|---|
| ダッシュボード | /contestant | 日程と残り時間、Timeline(自チームのスコア折れ線、縦軸 Score、横軸 日付)、Leaderboard(All / General / Students タブ、# / Team / Best / Latest / Time、ピン留め、Show All)、Job Enqueue Form(Enqueue ボタン)、Job List(直近5件 + Show All) |
| ベンチマーク一覧 | /contestant/benchmark_jobs | Enqueue ボタン(「Enqueue を押すと計測を開始します。」)、Status フィルタ(select name=status: -----, 0=PENDING, 1=RUNNING, 2=ERRORED, 3=CANCELLED, 4=FINISHED、GET フォーム)、ジョブ表(ID / Score / Status / Time / Duration / Enqueued by、全件 65 行、ページング無し) |
| ジョブ詳細 | /contestant/benchmark_jobs/<ID> | 下記 |
| サーバーリスト | /contestant/contestant_instances | name / Public IPv4 / Private IPv4 / Status(RUNNING) / SSH Command Example、ルーター IP、CloudFormation テンプレートのダウンロード |

ナビ: ISUCON2026 Contest / ダッシュボード / サーバーリスト / ベンチマーク / 質問サポート / ドキュメント(チーム一覧・規約・レギュレーション・当日マニュアル・パブリックダッシュボード・Discord)/ 右上にユーザー名・チーム名・チーム ID。

## ジョブ詳細の構成(上から)

1. 見出し `Job #<ID>` と右上の Reload ボタン
2. **Summary**: ID / Target(`#1: 192.168.1.10 (<public IP>)` 形式。2026 は固定で選べない)/ Status バッジ(PENDING 黒、RUNNING 黄、FINISHED 緑)/ Enqueued By(アイコン + ユーザー名)/ Enqueued At / Updated At / Started At / Finished At(未定は N/A)。時刻は `2026-11-03 23:11:41.885` 形式(ミリ秒まで)
3. **Result**: バッジ `Finished`(青)+ `Passed`(緑)または `Failed`(赤)。走行中は `In progress`(黄)だけ / Marked At / Score / Score Breakdown(`base=2965, deduction=0`)
4. **Conclusion**(終了後のみ): Reason(`実行終了` / `初期化に失敗しました` / `負荷走行を打ち切りました`)/ 見出し Stdout と灰色の等幅ボックス。Stderr の節は 2026 では出なかった
5. **Re-Enqueue**(右側/下): ボタンと「同一ベンチ対象サーバーで再度 Enqueue できます。」

## 動き

- Enqueue を押すと直ちにジョブ詳細へ遷移(PENDING)。1 秒ほどで RUNNING。
- ジョブ詳細は **2〜3 秒ごとに `GET /api/contestant/benchmark_jobs/<ID>` をポーリング**、約 10 秒ごとに `GET /api/contestant/notifications?after=`。ページ再読み込みは無し(React、packs/contestant-*.js)。
- **走行中は Score が途中経過で増えていく**(57 → 1347 → 2965)。Stdout は走行中は出ず、FINISHED になった時点でまとめて出る。
- 走行は約 2 分(23:11:42 → 23:13:45)。
- ジョブ一覧の Duration は `a few seconds` / `a minute` / `2 minutes` の相対表記。

## Stdout の形(ISUCON2026 のベンチマーカー)

```
time=2026-11-03T14:12:22.075Z level=INFO msg="europe 1 日目: 7 人"
time=2026-11-03T14:12:22.198Z level=INFO msg="america 1 日目: 6 人"
...
time=2026-10-31T08:44:38.416Z level=INFO msg="user moved" user=muma.5271 from=asia to=europe
time=2026-11-03T14:13:12.115Z level=INFO msg="asia 最終日（グランプリ）: 18 人"
time=2026-11-03T14:13:13.528Z level=INFO msg="グランプリ: アジア 4 人, ヨーロッパ 0 人, アメリカ 0 人"
{
  "pass": true,
  "score": 2965,
  "messages": []
}
```

- 末尾の JSON(`pass` / `score` / `messages`)がポータルの Passed / Failed と Score の元。
- `messages` は pass でも入る(例: `asia の投稿期間を開けません: POST /api/admin/posting-window: 応答がタイムアウトしました`)。
- 失敗例:
  - `初期化に失敗しました: POST /api/initialize: 応答がタイムアウトしました（上限 1m0s）`(Reason: 初期化に失敗しました、Stdout は JSON だけ)
  - `負荷走行を打ち切りました: 0s〜5s のエラー率 95.2%（4330/4550 件）が上限 10.0% を超えました` に続いて、ユーザー別のエラー行が多数(`<user>: ログインできません: POST /api/auth/login: ステータスコード 502 が返りました（期待値 200、unknown）`)

## 今回の走行

| Job | 結果 | Score | 備考 |
|---|---|---|---|
| #42747 | Failed | 0 | 起動直後、initialize タイムアウト |
| #42828 | Passed | 2965 | messages 無し |
| #42869 | Passed | 2645 | posting-window のタイムアウト 5 件 |
