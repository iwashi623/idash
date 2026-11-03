# idash: ISUCON 練習用ポータル
#   make build            手元(開発)向けにビルド: web/dist → build/portal
#   make build-linux      ベンチサーバー向け(linux/amd64)にビルド: build/portal-linux-amd64
#   make test             Go のテスト
#   make dev              Go サーバー(:9000)を config.local.json で起動(別端末で make dev-web)
#   make dev-web          Vite の開発サーバー(:5173、/api は :9000 に転送)
export GOTOOLCHAIN ?= auto

.PHONY: build build-linux web test dev dev-web clean

web:
	cd web && npm install --no-fund --no-audit && rm -rf dist/assets && npm run build

build: web
	go build -o build/portal .

build-linux: web
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o build/portal-linux-amd64 .

test:
	go vet ./... && go test ./...

dev:
	go run . -config config.local.json -data data -addr :9000

dev-web:
	cd web && npm run dev

clean:
	rm -rf build web/dist/assets web/dist/index.html
