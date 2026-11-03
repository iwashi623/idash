# idash

ISUCON 練習用ポータル。本戦のポータル(portal.isucon.net)のベンチマーク画面を模した、練習環境用の小さなポータル。ベンチサーバーの上で動き、ブラウザから Enqueue すると、その台でその大会のベンチコマンドを実行し、結果(Passed / Failed、Score、Reason、messages)と実行ログを画面に出す。チームの 3 人が同じ画面を同時に見る前提で、アクセス制限は無い。

本物の画面の観察メモは [docs/portal-observation-2026-11-03.md](docs/portal-observation-2026-11-03.md)。

## 使い方

```bash
# 練習環境を立てたあと(isucon-deploy)、ベンチを回す台(i1)に配る
./deploy.sh i1 isucon14
# 3 台構成で i2 / i3 にもベンチを向けられるようにする
./deploy.sh i1 isucon14 i2 i3
# ベンチコマンドを自分で指定する
./deploy.sh i1 custom --bench-cmd 'cd bench && ./bench -target 127.0.0.1'
```

終わると `http://<i1 の公開 IP>:9000/` が開ける。SG にポートを開けるには `--sg-id <sg-xxx>`(または環境変数 `ISUCON_SG_ID`)を渡す。hoge-times-context のサブモジュールとして使うときは `isucon-deploy/env.local` から自動で読む。

**注意**: 認証は無い。開いたポートに来た誰でも Enqueue(= 設定したベンチコマンドの実行)ができるので、練習環境以外には置かない。実行するコマンドは `config.json` に書いたものだけで、画面からコマンドは変えられない。

画面は本物と同じ 3 つ。

| 画面 | パス | 内容 |
|---|---|---|
| ダッシュボード | `/` | スコアの折れ線(Timeline)、Job Enqueue Form、直近のジョブ |
| ベンチマーク | `/benchmark_jobs` | Enqueue(Target と Enqueued by)、Status フィルタ、ジョブ一覧 |
| ジョブ詳細 | `/benchmark_jobs/<ID>` | Summary / Result / Conclusion(Reason、messages、Stdout)/ Re-Enqueue / Cancel |

本物と違うところ: 走行中も Stdout が流れる(過去問のベンチは途中スコアを出さないため)。Cancel がある。Leaderboard は無い。

ベンチ前後の計測は今までどおり手元から。本戦と同じ「`report.sh reset` → ポータルで Enqueue → `report.sh post --score N`」の流れになる(`isucon-bench-report` の「本戦の走行」)。

## 結果の読み取り

大会ごとの出力の違いは `contests.json` と `parse.go` で吸収する。順に試す。

1. 結果ファイル(`result_file`: isucon7 / 8 の `result.json`、isucon13 の `/tmp/result.json`)。走行開始より新しいときだけ使う
2. stdout 末尾の JSON(`{"pass":true,"score":N,"messages":[]}`。isucon9 / 10、ISUCON2026 の形)
3. isucon14 の `結果 pass=true スコア=N`
4. isucon11 / 12 系の `PASSED: true|false` と `SCORE: N (+base deduction(x%))`(base と deduction も埋める)
5. `スコア: N` / `score: N` の最後の値と、`最終チェックが成功しました` などの pass / fail の語
6. どれも無ければ exit code で pass を決め、score は 0(画面に「読み取り方が未設定」と出る)

実機で確認済み(2026-11-04): isucon14、isucon13、isucon9-qualify、isucon12-qualify。isucon12 は起動直後の `/initialize` が 30 秒を超えてベンチがタイムアウトするので、立ち上げから 2〜3 分待ってから Enqueue する(失敗しても画面に Failed と出るだけなので、Re-Enqueue すればよい)。

読めない大会があったら `contests.json` に `result_file` を足すか `parse.go` の正規表現を足す。`bench_cmd_remote` の `{{ip}}` は向き先、`{{bench_ip}}` はベンチサーバー自身のプライベート IP(isucon11 の JIA、isucon14 の payment のように、向き先からベンチサーバーへ戻ってくる URL に使う)。

## API

| メソッド | パス | 内容 |
|---|---|---|
| GET | `/api/config` | 大会 key、タイトル、targets、ベンチサーバーの IP |
| GET | `/api/jobs?status=<名前か 0〜4>` | ジョブ一覧(ID 降順) |
| POST | `/api/jobs` `{"target_index":0,"enqueued_by":"name"}` | Enqueue。201 で `{"job":...}` |
| GET | `/api/jobs/<id>` | `{"job":...,"stdout":"..."}`。`?stdout=0` で stdout を省く |
| POST | `/api/jobs/<id>/cancel` | 走行中なら SIGTERM。応答の status はまだ RUNNING のことがあるので、再取得して CANCELLED を確かめる |

```bash
# ブラウザを使わずに回す例
curl -s -X POST http://<ip>:9000/api/jobs -H 'Content-Type: application/json' -d '{"enqueued_by":"me"}'
curl -s http://<ip>:9000/api/jobs/1 | jq '.job.status, .job.result'
```

## 構成

- Go(標準ライブラリのみ、単一パッケージ)。依存は上から下への一方向。
  - `main.go` — flag、設定の読み込み、各部品の組み立て
  - `api.go` / `web.go` — HTTP(JSON の読み書き、`?status=0〜4` の変換)と、React のビルド物の配信(SPA フォールバック)
  - `portal.go` — ユースケース(Enqueue / Cancel / 参照)。HTTP 層はこれだけを使う
  - `runner.go` — PENDING を古い順に 1 本ずつ `bash -lc` で実行、Kill(SIGTERM → 5 秒後に SIGKILL)
  - `store.go` — `data/jobs/<id>.json` と `data/logs/<id>.log` への保存と読み出し。起動時に途中だったジョブを ERRORED にする
  - `job.go` — Job / Result / Target と状態遷移(start / finish / cancel / errored)
  - `parse.go` — 出力から pass / score を読む純粋関数
  - `config.go` — config.json と contests.json の既定値の補完
- `web/` — React + Vite + TypeScript。ビルド物 `web/dist` を Go に埋め込む(`//go:embed`)。
- `contests.json` — 大会ごとのベンチコマンドと結果ファイル。`isucon-deploy/contests.md` と対応。
- `deploy.sh` / `portal.service` — ビルドして scp、`isucon-portal.service` として起動、SG に tcp/9000 を開ける。
- `renovate.json` / `.github/workflows/ci.yml` — 依存の更新(Renovate)と、push / PR ごとのビルドとテスト。

## 開発

```bash
make test                       # Go のテスト
cp config.example.json config.local.json   # 手元でダミーのベンチ(dummy-bench.sh)を回す設定
make dev                        # :9000
make dev-web                    # :5173(別端末。/api は :9000 へ)
```

Go は go.mod の `go 1.27.3` に従って自動で取得される(`GOTOOLCHAIN=auto`)。Node は 20.19 以上(CI は 26 LTS)。
