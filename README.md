# Guidara - Claude Code API Gateway

**Guidara**はClaude Codeへの統一されたAPIアクセスを提供するWebアプリケーションです。

## 特徴

- 🚀 **シンプルなREST API**: Claude CodeをHTTP APIとして利用
- 📝 **JSON形式の応答**: クリーンで扱いやすい出力
- 🔄 **セッション管理**: ステートフルな会話をサポート
- ⚡ **高速**: PTYの複雑さを排除したシンプルな実装
- 🌐 **Web UI**: ブラウザから直接Claude Codeを操作

## クイックスタート

### 1. 起動

```bash
# デフォルトポート 8010 で起動
go run .

# カスタムポート
PORT=3000 go run .
```

### 2. APIの使用

#### 基本的なクエリ
```bash
curl -X POST http://localhost:8010/api/claude/query \
  -H "Content-Type: application/json" \
  -d '{"prompt": "Create a simple hello.go file"}'
```

#### セッション付きクエリ（ステートフル）
```bash
# 最初のクエリ
curl -X POST http://localhost:8010/api/claude/query \
  -H "Content-Type: application/json" \
  -d '{"prompt": "Create a calculator function"}'

# 続きのクエリ（同じセッション）
curl -X POST http://localhost:8010/api/claude/query \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Add error handling to the calculator",
    "sessionId": "your-session-id-from-previous-response"
  }'
```

## API仕様

### POST `/api/claude/query`

Claude Codeにクエリを送信します。

#### リクエスト

```json
{
  "prompt": "あなたの質問やタスク",
  "workingDir": "/path/to/working/directory",
  "sessionId": "optional-session-id-for-stateful-conversation",
  "model": "optional-model-name",
  "outputFormat": "json"
}
```

#### レスポンス

```json
{
  "type": "result",
  "subtype": "success",
  "is_error": false,
  "duration_ms": 1500,
  "num_turns": 1,
  "result": "Claude Codeからの応答テキスト",
  "session_id": "新しいまたは継続セッションのID",
  "total_cost_usd": 0.001,
  "usage": {
    "input_tokens": 10,
    "output_tokens": 25
  }
}
```

### GET `/health`

サーバーの状態確認

## Web UI

ブラウザで `http://localhost:8010` にアクセスすると、シンプルなWebインターフェースが利用できます。

## 設定

環境変数で設定をカスタマイズできます：

```bash
# サーバー設定
HOST=localhost                    # デフォルト: localhost
PORT=8010                        # デフォルト: 8010

# Claude Code設定
CLAUDE_CODE_COMMAND=claude       # デフォルト: claude
CLAUDE_CODE_PATH=""              # デフォルト: empty (PATHから検索)
```

## アーキテクチャ

```
[ブラウザ/APIクライアント]
    ↓ HTTP/JSON
[Guidara Server]
    ↓ claude --print --output-format json
[Claude Code CLI]
```

### 設計思想

- **シンプル**: PTYやWebSocketの複雑さを排除
- **API優先**: RESTfulなHTTP APIとしてClaude Codeを提供
- **ステートレス/ステートフル**: 用途に応じて選択可能
- **Web統合**: ブラウザアプリケーションに最適化

## 開発・テスト

### ユニットテスト（高速・モック使用）

```bash
# 全てのユニットテストを実行
go test -v ./...

# カバレッジ付きで実行
go test -v -cover ./...

# 特定のパッケージのテスト
go test -v ./internal/server
go test -v ./internal/claude
```

### 統合テスト（実際のClaude Codeを使用）

**注意**: 統合テストは実際のClaude Codeを使用し、APIコストが発生する可能性があります。

```bash
# サーバーを起動
./guidara &

# 統合テストを実行（integrationタグ付き）
go test -tags=integration -v ./...

# 特定の統合テストのみ実行
go test -tags=integration -v -run TestIntegrationSimpleQuery
go test -tags=integration -v -run TestIntegrationConversationFlow
```

#### 統合テストの種類

- **ヘルスチェック**: サーバーの正常性確認
- **シンプルクエリ**: 基本的なClaude応答テスト
- **会話フロー**: 複数ターンの対話テスト
- **コード生成**: プログラムコード生成能力のテスト
- **作業ディレクトリ**: ディレクトリ指定機能のテスト
- **パフォーマンス**: 応答時間とリソース使用量の測定
- **エラーハンドリング**: エラー条件の適切な処理
- **並行処理**: 複数同時リクエストの処理

#### CI/CD設定

統合テストは`integration`ビルドタグが必要なため、通常のCIパイプライン（`go test ./...`）では実行されません：

```yaml
# .github/workflows/ci.yml (例)
- name: ユニットテスト
  run: go test -v ./...  # 統合テストは実行されない

- name: 統合テスト (手動)
  run: |
    ./guidara &
    sleep 5
    go test -tags=integration -v ./...
  if: github.event_name == 'workflow_dispatch'  # 手動実行のみ
```

## 技術スタック

- **Backend**: Go + Gin
- **Claude Code統合**: `--print --output-format json`
- **Frontend**: HTML + JavaScript
- **API**: REST JSON
- **テスト**: testify, stretchr

## TODO

- [x] セッションを開いてチャット画面を開ける
- [ ] バックエンド設定にベースURLを書いておき、APIサーバがそれをもとにディレクトリ一覧を返す。フロントではそれを選んでセッションを開始するディレクトリを選べる
- [x] セッションのタイトルを設定できるようにして。タイトル名のフロントのデフォルト値は末尾のディレクトリ名にして
- 左メニューにセッション一覧(+セッション情報)を出して、それを押すとチャット画面が出るようにして。
- [x] 命令を送ったときに、自分のメッセージは即表示して。現在は、レスポンスが帰ってこないと表示されない
- [x] サイドメニューにステータスを表示しているが、AIの処理待ちステータスが表示されない
- [x] 右画面のタイトル+更新フォームは、1つのタイトルにしてそれを編集可能にして

## ライセンス

MIT License
