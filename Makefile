.DEFAULT_GOAL := help

.PHONY: build
build: ## ビルドする
	go build -o ./bin/guidara .

.PHONY: run
run: ## 実行する
	go run .

.PHONY: test
test: ## テストを実行する（統合テスト除く）
	go test -v -cover -shuffle=on ./...

.PHONY: test-integration
test-integration: ## 統合テストを実行する(実際のClaude Codeを使用するのでAPIコストが発生する可能性がある)
	go test -tags=integration -v ./...

.PHONY: fmt
fmt: ## フォーマットする
	goimports -w .

.PHONY: lint
lint: ## Linterを実行する
	@golangci-lint run -v ./...

.PHONY: tools-install
tools-install: ## 開発ツールをインストールする
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.61.0)

.PHONY: generate
generate: ## OpenAPIからコード生成する
	./oas/scripts/generate-api.sh && ./oas/scripts/generate-frontend.sh

.PHONY: check
check: test build fmt lint ## 一気にチェックする

.PHONY: frontend-install
frontend-install: ## フロントエンドの依存関係をインストール
	cd frontend && npm install

.PHONY: frontend-build
frontend-build: ## フロントエンドを本番用にビルド
	cd frontend && npm run build
	@echo "フロントエンドビルド出力をサーバーのdistディレクトリにコピー..."
	rm -rf internal/server/dist
	cp -r frontend/dist internal/server/dist

.PHONY: frontend-dev
frontend-dev: ## フロントエンド開発サーバを起動（ポート3000）
	cd frontend && npm run dev

.PHONY: api-dev
api-dev: generate ## 開発用バックエンドサーバーを起動
	go run .

.PHONY: production
production: tools-install generate frontend-install frontend-build build ## 本番用ビルド（フロントエンド + バックエンド統合）
	@echo "本番用ビルドが完了しました！"
	@echo "バイナリ: ./bin/guidara"
	@echo "起動: ./bin/guidara"
	@echo "アクセス: http://localhost:8010"

.PHONY: dev
dev: ## 開発環境を起動（フロントエンド + バックエンド並行実行）
	@echo "開発環境を起動中..."
	@echo "バックエンド: http://localhost:8010"
	@echo "フロントエンド: http://localhost:3000"
	@echo "Ctrl+C で停止"
	make -j2 dev-server frontend-dev

# ================

.PHONY: help
help: ## ヘルプを表示する
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
