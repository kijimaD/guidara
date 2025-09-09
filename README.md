# Guidara - Claude Code セッション管理ツール

複数のClaude Codeセッションを Web ブラウザから管理・監視できるツール。GitHub Actions のようなリアルタイムコンソール表示を提供します。

## 機能要件

### 主要機能
- **複数セッション管理**: 複数のClaude Codeセッションを同時実行・管理
- **リアルタイムステータス表示**: AI実行中、ユーザ入力待ち等の状態をリアルタイム表示
- **非同期コンソール更新**: GitHub Actions風のライブコンソール更新
- **日本語対応**: 日本語入力とIME完全サポート
- **キーボード操作**: 矢印キー等のインタラクティブ操作対応

### 非機能要件
- **ローカル使用**: LAN内のみでの利用（セキュリティ考慮最小限）
- **リアルタイム性**: WebSocketによる即座の状態同期
- **直感的UI**: 使いやすいWebインターフェース

## 技術スタック

### フロントエンド
- **React/Next.js**: モダンなSPA構築
- **TypeScript**: 型安全性の確保
- **Tailwind CSS**: 効率的なスタイリング
- **Shadcn/ui**: 高品質なUIコンポーネント
- **xterm.js**: 本格的な端末エミュレーター
- **Socket.io-client**: リアルタイム通信

### バックエンド
- **Go**: 高性能で並行処理に強い
- **Gin**: 軽量Webフレームワーク
- **gorilla/websocket**: WebSocket通信
- **os/exec + pty**: Claude Codeプロセス管理

## システムアーキテクチャ

```
┌─────────────────┐    WebSocket    ┌──────────────────┐    Process    ┌─────────────────┐
│   Web Browser   │ ←──────────────→ │   Go Backend     │ ←───────────→ │  Claude Code    │
│  (React/Next)   │                 │  (Gin + WS)      │               │   Processes     │
└─────────────────┘                 └──────────────────┘               └─────────────────┘
        │                                      │                               │
        │                                      │                               │
        ▼                                      ▼                               ▼
  - セッション一覧表示                    - セッション管理                    - 実際のClaude実行
  - リアルタイムコンソール                - WebSocket中継                    - PTY経由の入出力
  - 日本語入力UI                         - プロセス制御                      - インタラクティブ操作
  - キーボード操作                        - 状態管理
```

## データフロー

### セッション作成フロー
1. Web UI からセッション作成要求
2. Go Backend が Claude Code プロセスを起動
3. PTY（擬似端末）でプロセスと接続
4. WebSocket でフロントエンドに状態通知

### リアルタイム更新フロー
1. Claude Code プロセスからの出力をPTYで受信
2. Go Backend がWebSocketで全接続クライアントにブロードキャスト
3. React フロントエンドでリアルタイム表示更新

### ユーザ入力フロー
1. Web UI でキーボード入力（日本語IME含む）
2. WebSocket経由でGo Backendに送信
3. 該当PTYにデータ送信
4. Claude Code プロセスで処理

## プロジェクト構造

```
guidara/
├── frontend/                 # Next.js アプリケーション
│   ├── src/
│   │   ├── components/       # React コンポーネント
│   │   ├── pages/           # Next.js ページ
│   │   ├── hooks/           # カスタムフック
│   │   └── utils/           # ユーティリティ
│   ├── package.json
│   └── next.config.js
├── backend/                  # Go バックエンド
│   ├── cmd/
│   │   └── server/
│   │       └── main.go      # エントリーポイント
│   ├── internal/
│   │   ├── handlers/        # HTTPハンドラー
│   │   ├── websocket/       # WebSocket処理
│   │   ├── session/         # セッション管理
│   │   └── pty/            # PTY処理
│   ├── go.mod
│   └── go.sum
├── docker-compose.yml        # 開発環境
├── Makefile                 # ビルド・実行スクリプト
└── README.md
```

## 実装フェーズ

### Phase 1: 基本構成
- [ ] Go バックエンドの基本構造作成
- [ ] Next.js フロントエンドの基本構造作成
- [ ] WebSocket通信の基盤実装

### Phase 2: セッション管理
- [ ] Claude Code プロセス起動・終了
- [ ] PTY による入出力処理
- [ ] セッション状態管理

### Phase 3: UI実装
- [ ] セッション一覧画面
- [ ] コンソール表示画面
- [ ] リアルタイム更新機能

### Phase 4: 高度な機能
- [ ] 日本語入力対応
- [ ] キーボード操作（矢印キー等）
- [ ] セッション永続化

## 開発・実行方法

### 前提条件
- Go 1.21+
- Node.js 18+
- Claude Code CLI がインストール済み

## API仕様（予定）

### REST API
- `GET /api/sessions` - セッション一覧取得
- `POST /api/sessions` - 新規セッション作成
- `DELETE /api/sessions/:id` - セッション削除

### WebSocket API
- `session_output` - セッション出力データ
- `session_status` - セッション状態変更
- `user_input` - ユーザ入力データ
- `keyboard_event` - キーボードイベント

## 技術的課題と解決方針

1. **PTY制御の複雑さ**
   - Go の `github.com/creack/pty` パッケージを使用
   - 適切なバッファリングとシグナル処理

2. **日本語入力の処理**
   - フロントエンドでIMEイベントを適切にハンドリング
   - UTF-8エンコーディングの確実な処理

3. **WebSocket接続管理**
   - 接続断・再接続の適切な処理
   - セッション状態の整合性保持

4. **プロセス管理**
   - Graceful shutdown の実装
   - プロセスのメモリ・CPU使用量監視
   - 全Claudeプロセスの確実な終了処理

## プロセス管理詳細設計

### 1. プロセスライフサイクル管理

```go
type ProcessManager struct {
    processes map[string]*ClaudeSession
    mutex     sync.RWMutex
}

type ClaudeSession struct {
    ID           string
    Command      *exec.Cmd
    PTY          *os.File
    Status       SessionStatus
    WorkingDir   string    // 作業ディレクトリのフルパス
    DisplayName  string    // フロントエンド表示用の名前（ディレクトリ名）
    CreatedAt    time.Time
    LastActivity time.Time
}

type SessionStatus int
const (
    StatusStarting SessionStatus = iota
    StatusRunning
    StatusWaiting   // ユーザ入力待ち
    StatusStopping
    StatusStopped
)
```

### 2. シグナルハンドリング

```go
func (pm *ProcessManager) setupSignalHandler() {
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)

    go func() {
        <-c
        pm.shutdown()
        os.Exit(0)
    }()
}

func (pm *ProcessManager) shutdown() {
    pm.mutex.Lock()
    defer pm.mutex.Unlock()

    for _, session := range pm.processes {
        pm.terminateSession(session)
    }
}
```

### 3. セッション終了処理

**段階的終了手順:**
1. **SIGTERM送信** → Claudeに正常終了シグナル
2. **5秒待機** → 正常終了を待つ
3. **SIGKILL送信** → 強制終了
4. **PTY close** → 擬似端末のクリーンアップ
5. **リソース解放** → メモリとファイルハンドル

```go
func (pm *ProcessManager) terminateSession(session *ClaudeSession) error {
    // 1. 正常終了を試行
    if err := session.Command.Process.Signal(syscall.SIGTERM); err == nil {
        // 5秒間正常終了を待機
        done := make(chan error, 1)
        go func() { done <- session.Command.Wait() }()

        select {
        case <-done:
            // 正常終了完了
        case <-time.After(5 * time.Second):
            // 2. 強制終了
            session.Command.Process.Kill()
        }
    }

    // 3. PTYクリーンアップ
    if session.PTY != nil {
        session.PTY.Close()
    }

    session.Status = StatusStopped
    return nil
}
```

### 4. プロセス監視機能

```go
func (pm *ProcessManager) startHealthChecker() {
    ticker := time.NewTicker(30 * time.Second)
    go func() {
        for range ticker.C {
            pm.checkProcessHealth()
        }
    }()
}

func (pm *ProcessManager) checkProcessHealth() {
    pm.mutex.RLock()
    defer pm.mutex.RUnlock()

    for id, session := range pm.processes {
        // プロセス生存確認
        if session.Command.ProcessState != nil && session.Command.ProcessState.Exited() {
            log.Printf("Session %s has died unexpectedly", id)
            session.Status = StatusStopped
            // WebSocketでクライアントに通知
        }
    }
}
```

## ディレクトリベースセッション管理

### ユースケースフロー

1. **セッション作成要求**
   ```json
   POST /api/sessions
   {
     "workingDir": "/home/user/project1"
   }
   ```

2. **セッション作成処理**
   ```go
   func (pm *ProcessManager) CreateSession(workingDir string) (*ClaudeSession, error) {
       // ディレクトリ存在確認
       if _, err := os.Stat(workingDir); os.IsNotExist(err) {
           return nil, fmt.Errorf("directory does not exist: %s", workingDir)
       }

       // セッションID生成（UUID）
       sessionID := uuid.New().String()

       // 表示名生成（ディレクトリ名）
       displayName := filepath.Base(workingDir)

       // Claude Code起動
       cmd := exec.Command("claude")
       cmd.Dir = workingDir  // 作業ディレクトリ設定

       pty, err := pty.Start(cmd)
       if err != nil {
           return nil, err
       }

       session := &ClaudeSession{
           ID:           sessionID,
           Command:      cmd,
           PTY:          pty,
           Status:       StatusStarting,
           WorkingDir:   workingDir,
           DisplayName:  displayName,
           CreatedAt:    time.Now(),
           LastActivity: time.Now(),
       }

       pm.mutex.Lock()
       pm.processes[sessionID] = session
       pm.mutex.Unlock()

       return session, nil
   }
   ```

3. **フロントエンド表示データ**
   ```json
   GET /api/sessions
   [
     {
       "id": "uuid-1",
       "displayName": "project1",
       "workingDir": "/home/user/project1",
       "status": "running",
       "createdAt": "2024-01-01T10:00:00Z",
       "lastActivity": "2024-01-01T10:30:00Z"
     },
     {
       "id": "uuid-2",
       "displayName": "myapp",
       "workingDir": "/home/user/myapp",
       "status": "waiting",
       "createdAt": "2024-01-01T09:00:00Z",
       "lastActivity": "2024-01-01T10:25:00Z"
     }
   ]
   ```

### フロントエンド表示例
```
┌─────────────────────────────────────────────────────────┐
│ Claude Code Sessions                                    │
├─────────────────────────────────────────────────────────┤
│ 📁 project1        [🟢 Running]     10:30 AM           │
│ 📁 myapp          [🟡 Waiting]     10:25 AM           │
│ 📁 website        [🔴 Stopped]     09:45 AM           │
└─────────────────────────────────────────────────────────┘
```

### 同一ディレクトリの重複セッション制御

```go
func (pm *ProcessManager) checkDuplicateSession(workingDir string) bool {
    pm.mutex.RLock()
    defer pm.mutex.RUnlock()

    for _, session := range pm.processes {
        if session.WorkingDir == workingDir &&
           session.Status != StatusStopped {
            return true // 既に実行中
        }
    }
    return false
}
```

**セッション識別:**
- 同一ディレクトリで複数セッション起動可能
- 各セッションに連番またはタイムスタンプで区別

### セッション表示名の改良

```go
func (pm *ProcessManager) generateDisplayName(workingDir string) string {
    baseName := filepath.Base(workingDir)

    // 同一ディレクトリのセッション数をカウント
    pm.mutex.RLock()
    count := 0
    for _, session := range pm.processes {
        if session.WorkingDir == workingDir && session.Status != StatusStopped {
            count++
        }
    }
    pm.mutex.RUnlock()

    if count == 0 {
        return baseName // project1
    } else {
        return fmt.Sprintf("%s (%d)", baseName, count+1) // project1 (2)
    }
}
```

**フロントエンド表示例:**
```
📁 project1        [🟢 Running]     10:30 AM
📁 project1 (2)    [🟡 Waiting]     10:28 AM
📁 myapp          [🟢 Running]     10:25 AM
📁 myapp (2)      [🔴 Stopped]     09:45 AM
```

## 端末表示技術の詳細

### xterm.js の選定理由

**1. 本格的な端末エミュレーション**
```typescript
import { Terminal } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';
import { WebLinksAddon } from 'xterm-addon-web-links';

const terminal = new Terminal({
    cursorBlink: true,
    convertEol: true,
    fontSize: 14,
    fontFamily: '"Fira Code", monospace',
    theme: {
        background: '#1e1e1e',
        foreground: '#ffffff',
        cursor: '#ffffff',
        selection: '#264f78'
    }
});

// アドオンで機能拡張
terminal.loadAddon(new FitAddon());      // 自動サイズ調整
terminal.loadAddon(new WebLinksAddon()); // リンククリック対応
```

**2. ANSI エスケープシーケンス完全対応**
- **色表示**: `\033[32m緑色\033[0m`
- **カーソル制御**: `\033[2J` (画面クリア)
- **プログレスバー**: `\r[████████████] 100%`
- **太字・斜体**: `\033[1m太字\033[0m`

**3. 豊富な入力対応**
```typescript
terminal.onData((data) => {
    // data: 通常文字、特殊キー、日本語IME全て対応
    socket.emit('user_input', {
        sessionId: currentSessionId,
        input: data
    });
});

// 特殊キーの例
// ↑: "\u001b[A"
// ↓: "\u001b[B"
// Ctrl+C: "\u0003"
// Tab: "\t"
```

**4. 実績のある技術**
- **VSCode**: 内蔵ターミナルで使用
- **AWS Cloud9**: Webベース開発環境
- **Hyper**: 人気のターミナルアプリ
- **Theia IDE**: Eclipse の Web IDE

### 代替技術との比較

| 技術 | メリット | デメリット |
|------|----------|------------|
| **xterm.js** | ✅ 完全な端末エミュレーション<br>✅ 豊富な機能・アドオン<br>✅ 高性能 | ❌ サイズが大きい (200KB+) |
| **terminal.js** | ✅ 軽量 | ❌ 機能が限定的<br>❌ ANSI対応が不完全 |
| **自作div** | ✅ 軽量<br>✅ カスタマイズ容易 | ❌ 開発コスト大<br>❌ バグが多い |

### パフォーマンス最適化

```typescript
// 仮想化で大量出力に対応
import { CanvasAddon } from 'xterm-addon-canvas';
terminal.loadAddon(new CanvasAddon()); // GPU加速

// 出力バッファリング（100ms毎に更新）
let outputBuffer = '';
const flushOutput = () => {
    if (outputBuffer) {
        terminal.write(outputBuffer);
        outputBuffer = '';
    }
};
setInterval(flushOutput, 100);
```

**結論: xterm.jsが最適**
- Claude Codeの対話性を完全再現
- 実績豊富で安定性が高い
- React/Next.jsとの統合も容易

## 端末処理における責務分担

### バックエンド (Go) の責務

#### 1. プロセス管理
```go
// Claude Code プロセスの起動・制御
func (pm *ProcessManager) startClaudeProcess(workingDir string) (*ClaudeSession, error) {
    cmd := exec.Command("claude")
    cmd.Dir = workingDir

    // PTY（擬似端末）でプロセスを起動
    pty, err := pty.Start(cmd)
    if err != nil {
        return nil, err
    }

    session := &ClaudeSession{
        Command: cmd,
        PTY:     pty,
        // ...
    }

    return session, nil
}
```

#### 2. PTY 入出力制御
```go
// PTYからの出力読み取り（生バイト）
go func() {
    buf := make([]byte, 4096)
    for {
        n, err := session.PTY.Read(buf)
        if err != nil {
            break
        }

        // 生のバイト列をそのままWebSocketで送信
        // ANSIエスケープシーケンス、UTF-8文字列含む
        websocketHub.Broadcast(SessionOutput{
            SessionID: session.ID,
            Data:      buf[:n],  // 生データ
            Type:      "output",
        })
    }
}()

// フロントエンドからの入力をPTYに転送（生バイト）
func handleUserInput(sessionID string, inputData []byte) {
    session := pm.getSession(sessionID)
    if session != nil {
        // 特殊キー、日本語IME、通常文字をそのまま転送
        session.PTY.Write(inputData)
    }
}
```

#### 3. プロセス状態監視
```go
// プロセス生存監視とステータス管理
func (pm *ProcessManager) monitorProcess(session *ClaudeSession) {
    go func() {
        // プロセス終了を待機
        err := session.Command.Wait()

        // 終了時の状態をフロントエンドに通知
        websocketHub.Broadcast(SessionStatus{
            SessionID: session.ID,
            Status:    "stopped",
            ExitCode:  session.Command.ProcessState.ExitCode(),
        })
    }()
}
```

#### 4. リソース管理
```go
// プロセス終了とクリーンアップ
func (pm *ProcessManager) terminateSession(session *ClaudeSession) error {
    // 段階的終了: SIGTERM → 待機 → SIGKILL
    if err := session.Command.Process.Signal(syscall.SIGTERM); err == nil {
        // 正常終了を5秒待機
        select {
        case <-time.After(5 * time.Second):
            session.Command.Process.Kill() // 強制終了
        }
    }

    // PTYクリーンアップ
    session.PTY.Close()

    return nil
}
```

### フロントエンド (React + xterm.js) の責務

#### 1. 端末エミュレーション
```typescript
// xterm.js による完全な端末表示
import { Terminal } from 'xterm';

const terminal = new Terminal({
    cursorBlink: true,
    convertEol: true,
    fontSize: 14,
    rows: 30,
    cols: 120,
    theme: {
        background: '#1e1e1e',
        foreground: '#ffffff'
    }
});

// DOM要素にアタッチ
terminal.open(terminalRef.current);
```

#### 2. ANSI エスケープシーケンス処理
```typescript
// バックエンドから受信した生データを端末に表示
// xterm.jsが自動でANSIシーケンスを解釈・表示
socket.on('session_output', (data: SessionOutput) => {
    if (data.sessionId === currentSessionId) {
        // 生データをそのまま端末に書き込み
        // \033[32m緑色\033[0m → 緑色で表示
        // \033[2J → 画面クリア
        // \r[████████] → プログレスバー更新
        terminal.write(data.data);
    }
});
```

#### 3. ユーザー入力処理
```typescript
// キーボード入力の捕捉と送信
terminal.onData((data: string) => {
    // data: 入力文字、特殊キー、IME確定文字
    socket.emit('user_input', {
        sessionId: currentSessionId,
        input: data // 生データとして送信
    });
});

// 特殊キーの例:
// 矢印キー上: "\u001b[A"
// Ctrl+C:     "\u0003"
// Tab:        "\t"
// 日本語:     "こんにちは"
```

#### 4. IME・多言語入力対応
```typescript
// 日本語IME対応
terminal.onKey(({ key, domEvent }) => {
    // IME変換中は送信しない
    if (domEvent.isComposing) {
        return;
    }

    // 確定された文字のみ送信
    socket.emit('user_input', {
        sessionId: currentSessionId,
        input: key
    });
});
```

#### 5. セッション管理UI
```tsx
// セッション一覧とタブ切り替え
function SessionManager() {
    const [sessions, setSessions] = useState<Session[]>([]);
    const [activeSession, setActiveSession] = useState<string>('');

    return (
        <div className="session-manager">
            <div className="session-tabs">
                {sessions.map(session => (
                    <SessionTab
                        key={session.id}
                        session={session}
                        isActive={activeSession === session.id}
                        onClick={() => setActiveSession(session.id)}
                    />
                ))}
            </div>
            <Terminal sessionId={activeSession} />
        </div>
    );
}
```

### データフロー責務図

```
┌─────────────────┐    生バイト     ┌──────────────────┐    PTY I/O    ┌─────────────────┐
│  xterm.js       │ ←─────────────→ │   Go Backend     │ ←───────────→ │  Claude Code    │
│  (Frontend)     │   WebSocket     │                  │               │   Process       │
└─────────────────┘                 └──────────────────┘               └─────────────────┘
        │                                      │                               │
        ▼                                      ▼                               ▼

■ フロントエンド責務               ■ バックエンド責務                ■ Claude Code
- ANSI表示・解釈                  - プロセス起動・終了              - 実際の処理実行
- キーボード入力捕捉              - PTY制御                        - ANSI出力生成
- IME・多言語対応                 - バイト列の透過的転送            - ユーザー対話
- UI/UX (タブ、セッション管理)     - WebSocket通信                  - ファイル操作
- 端末サイズ調整                  - リソース管理                    - コード生成
```

### 重要な設計原則

**1. バックエンドは透過的パイプ**
- PTYの生バイト列をそのまま転送
- ANSIエスケープシーケンスの解釈はしない
- 文字エンコーディングの変換もしない

**2. フロントエンドが端末の責任**
- xterm.jsが全ての端末機能を担当
- カーソル制御、色表示、スクロールなど
- ユーザー操作の全てを処理

**3. セキュリティ境界の明確化**
- バックエンド: プロセス制御とシステムリソース
- フロントエンド: 表示とユーザーインターフェース

## ステータス管理の責務分担

### バックエンド (Go) - 真実の源 (Source of Truth)

#### 1. プロセスレベルステータス管理
```go
type SessionStatus int
const (
    StatusStarting SessionStatus = iota  // プロセス起動中
    StatusRunning                       // プロセス実行中
    StatusWaiting                       // ユーザ入力待ち
    StatusStopping                      // 終了処理中
    StatusStopped                       // 終了済み
    StatusError                         // エラー状態
)

type ClaudeSession struct {
    ID           string
    Status       SessionStatus    // 権威的なステータス
    LastActivity time.Time       // 最終アクティビティ時刻
    // その他フィールド...
}
```

#### 2. ステータス検知・更新
```go
// プロセス起動時
func (pm *ProcessManager) CreateSession(workingDir string) (*ClaudeSession, error) {
    session := &ClaudeSession{
        Status: StatusStarting,  // 初期状態
        // ...
    }

    // プロセス起動完了後
    session.Status = StatusRunning
    pm.broadcastStatusUpdate(session)

    return session, nil
}

// プロセス監視による自動ステータス更新
func (pm *ProcessManager) monitorProcess(session *ClaudeSession) {
    go func() {
        err := session.Command.Wait()  // プロセス終了を待機

        session.Status = StatusStopped
        session.LastActivity = time.Now()

        // フロントエンドに状態変更を通知
        pm.broadcastStatusUpdate(session)
    }()
}

// ヒューリスティック分析によるステータス推定
func (pm *ProcessManager) analyzeOutput(session *ClaudeSession, output []byte) {
    outputStr := string(output)

    // Claude Code特有のパターンから状態を推定
    switch {
    case strings.Contains(outputStr, "Enter your request:"):
        session.Status = StatusWaiting
    case strings.Contains(outputStr, "Processing..."):
        session.Status = StatusRunning
    case strings.Contains(outputStr, "Error:"):
        session.Status = StatusError
    }

    session.LastActivity = time.Now()
    pm.broadcastStatusUpdate(session)
}
```

#### 3. ステータス配信
```go
// WebSocketでリアルタイム通知
func (pm *ProcessManager) broadcastStatusUpdate(session *ClaudeSession) {
    statusUpdate := StatusUpdate{
        SessionID:    session.ID,
        Status:       session.Status.String(),
        LastActivity: session.LastActivity,
        DisplayName:  session.DisplayName,
        WorkingDir:   session.WorkingDir,
    }

    websocketHub.Broadcast(statusUpdate)
}

// REST APIでの一覧取得
func (h *Handler) GetSessions(c *gin.Context) {
    sessions := h.processManager.GetAllSessions()

    response := make([]SessionResponse, len(sessions))
    for i, session := range sessions {
        response[i] = SessionResponse{
            ID:           session.ID,
            DisplayName:  session.DisplayName,
            Status:       session.Status.String(),
            LastActivity: session.LastActivity,
            // ...
        }
    }

    c.JSON(200, response)
}
```

### フロントエンド (React) - 表示とローカル状態

#### 1. サーバーステータスの受信・保持
```typescript
// セッション状態のローカル管理
interface Session {
    id: string;
    displayName: string;
    status: 'starting' | 'running' | 'waiting' | 'stopping' | 'stopped' | 'error';
    lastActivity: Date;
    workingDir: string;
}

const [sessions, setSessions] = useState<Session[]>([]);

// WebSocketでリアルタイム更新受信
socket.on('status_update', (update: StatusUpdate) => {
    setSessions(prev => prev.map(session =>
        session.id === update.sessionId
            ? { ...session, status: update.status, lastActivity: new Date(update.lastActivity) }
            : session
    ));
});
```

#### 2. UI状態の管理
```typescript
// UI固有の状態（サーバーに保存不要）
const [activeSessionId, setActiveSessionId] = useState<string>('');
const [isConnecting, setIsConnecting] = useState(false);
const [selectedSessions, setSelectedSessions] = useState<string[]>([]);

// 表示用のステータス変換
function getStatusDisplay(status: string): { icon: string; color: string; text: string } {
    switch (status) {
        case 'running':   return { icon: '🟢', color: 'green', text: 'Running' };
        case 'waiting':   return { icon: '🟡', color: 'yellow', text: 'Waiting' };
        case 'stopped':   return { icon: '🔴', color: 'red', text: 'Stopped' };
        case 'error':     return { icon: '❌', color: 'red', text: 'Error' };
        default:          return { icon: '⚪', color: 'gray', text: 'Unknown' };
    }
}
```

#### 3. ユーザー操作の楽観的更新
```typescript
// セッション停止のユーザー操作
async function stopSession(sessionId: string) {
    // 1. 楽観的更新（即座にUIに反映）
    setSessions(prev => prev.map(session =>
        session.id === sessionId
            ? { ...session, status: 'stopping' }
            : session
    ));

    try {
        // 2. サーバーに停止要求
        await fetch(`/api/sessions/${sessionId}`, { method: 'DELETE' });
        // 成功時: WebSocketで実際のステータスが配信される
    } catch (error) {
        // 3. エラー時: 元の状態に戻す
        setSessions(prev => prev.map(session =>
            session.id === sessionId
                ? { ...session, status: 'running' }  // 元に戻す
                : session
        ));
    }
}
```

### ステータス管理のデータフロー

```
┌─────────────────────────────────────────────────────────────────┐
│                    ステータス管理フロー                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  1. プロセスイベント                                            │
│     Claude起動/終了 → Go Backend → ステータス更新               │
│                                                                 │
│  2. 出力解析                                                    │
│     Claude出力 → Go Backend → パターン分析 → ステータス推定      │
│                                                                 │
│  3. リアルタイム配信                                            │
│     Go Backend → WebSocket → React → UI更新                   │
│                                                                 │
│  4. ユーザー操作                                                │
│     React → REST API → Go Backend → プロセス制御               │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 責務の明確化

| ステータス種別 | バックエンド責務 | フロントエンド責務 |
|---------------|-----------------|------------------|
| **プロセス状態** | ✅ 権威的管理 | ⭕ 表示・キャッシュ |
| **セッション管理** | ✅ 永続化・制御 | ⭕ 一時的UI状態 |
| **リアルタイム更新** | ✅ 配信 | ✅ 受信・反映 |
| **ユーザー操作** | ⭕ 実行 | ✅ 発信・楽観的更新 |
| **エラーハンドリング** | ✅ 検知・通知 | ✅ 表示・回復 |

**設計原則:**
- **Single Source of Truth**: バックエンドが権威的な状態を管理
- **楽観的更新**: フロントエンドは即座にUI反映、後で同期
- **リアルタイム同期**: WebSocketで常に最新状態を保持

## スキーマ駆動開発

### OpenAPI仕様書

プロジェクトは `api/openapi.yaml` に定義されたOpenAPI 3.0仕様を中心とした**スキーマ駆動開発**を採用します。

#### 主要エンドポイント

| HTTP Method | Endpoint | 説明 |
|-------------|----------|------|
| `GET` | `/api/sessions` | セッション一覧取得 |
| `POST` | `/api/sessions` | 新規セッション作成 |
| `GET` | `/api/sessions/{id}` | セッション詳細取得 |
| `DELETE` | `/api/sessions/{id}` | セッション削除 |
| `POST` | `/api/sessions/{id}/input` | 入力送信 |
| `GET` | `/api/health` | ヘルスチェック |

#### WebSocket通信

```typescript
// クライアント → サーバー
{
  "type": "subscribe_session",
  "sessionId": "uuid"
}

{
  "type": "user_input",
  "sessionId": "uuid",
  "data": "input string"
}

// サーバー → クライアント
{
  "type": "session_output",
  "sessionId": "uuid",
  "data": "output bytes",
  "timestamp": "2024-01-01T10:00:00Z"
}

{
  "type": "session_status",
  "sessionId": "uuid",
  "status": "running",
  "timestamp": "2024-01-01T10:00:00Z"
}
```

### コード生成ワークフロー

```bash
# 1. OpenAPI仕様からGoサーバーコード生成
oapi-codegen -config backend/config/oapi-codegen.yaml api/openapi.yaml

# 2. OpenAPI仕様からTypeScriptクライアントコード生成
openapi-generator-cli generate \
  -i api/openapi.yaml \
  -g typescript-axios \
  -o frontend/src/api/generated

# 3. 生成されたコードをプロダクトで使用
```

#### 技術スタック（コード生成）

**Go（サーバー）:**
- **oapi-codegen**: OpenAPIからGo構造体・ハンドラー生成
- **自動生成**: リクエスト/レスポンス型、バリデーション
- **手動実装**: ビジネスロジック、PTY制御

**TypeScript（クライアント）:**
- **openapi-generator**: TypeScript Axios クライアント生成
- **自動生成**: API関数、型定義、リクエスト処理
- **手動実装**: UI コンポーネント、状態管理

#### メリット

1. **型安全性**: サーバー・クライアント間の型の一致保証
2. **開発効率**: 定型コードの自動生成
3. **仕様の一元管理**: OpenAPI仕様書が単一の真実
4. **ドキュメント自動生成**: Swagger UIで即座にAPI確認
5. **バリデーション**: リクエスト・レスポンス検証の自動化

#### 開発フロー

```
1. 機能設計 → OpenAPI仕様更新
2. コード生成 → Go/TypeScript更新
3. ビジネスロジック実装
4. テスト → 仕様との整合性確認
5. デプロイ
```

### テストの課題と対策

| 課題 | 対策 |
|------|------|
| **非同期性** | タイムアウト設定、メッセージ順序検証 |
| **接続状態管理** | モック接続、状態リセット |
| **並行性** | Goroutineセーフなテスト設計 |
| **リアルタイム性** | 適切な待機とポーリング |
| **ネットワーク依存** | ローカル環境、モックサーバー |

## テスト駆動設計原則

### 1. 依存性注入による疎結合設計

**Go バックエンド - インターフェース設計:**
```go
// internal/interfaces/interfaces.go
type PTYInterface interface {
    Start(cmd *exec.Cmd) (*os.File, error)
    Read(p []byte) (n int, err error)
    Write(p []byte) (n int, err error)
    Close() error
}

type WebSocketHub interface {
    Broadcast(message []byte)
    Register(client *Client)
    Unregister(client *Client)
}

type ProcessManager interface {
    CreateSession(workingDir string) (*ClaudeSession, error)
    GetSession(id string) (*ClaudeSession, error)
    TerminateSession(id string) error
    ListSessions() []*ClaudeSession
}

// テスト可能なセッション構造体
type ClaudeSession struct {
    ID          string
    PTY         PTYInterface      // インターフェース注入
    Hub         WebSocketHub      // インターフェース注入
    Status      SessionStatus
    // その他フィールド...
}

// コンストラクタで依存性注入
func NewClaudeSession(id string, pty PTYInterface, hub WebSocketHub) *ClaudeSession {
    return &ClaudeSession{
        ID:     id,
        PTY:    pty,
        Hub:    hub,
        Status: StatusStarting,
    }
}
```

**本番実装:**
```go
// internal/pty/real_pty.go
type RealPTY struct {
    file *os.File
}

func (r *RealPTY) Start(cmd *exec.Cmd) (*os.File, error) {
    return pty.Start(cmd)
}

func (r *RealPTY) Read(p []byte) (n int, err error) {
    return r.file.Read(p)
}

// internal/websocket/real_hub.go
type RealWebSocketHub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}
```

**テスト用モック:**
```go
// test/mocks/mock_pty.go
type MockPTY struct {
    ReadData    []byte
    WriteBuffer []byte
    ShouldError bool
}

func (m *MockPTY) Read(p []byte) (n int, err error) {
    if m.ShouldError {
        return 0, errors.New("mock error")
    }
    
    copy(p, m.ReadData)
    return len(m.ReadData), nil
}

func (m *MockPTY) Write(p []byte) (n int, err error) {
    m.WriteBuffer = append(m.WriteBuffer, p...)
    return len(p), nil
}

// test/mocks/mock_hub.go
type MockWebSocketHub struct {
    BroadcastCalls [][]byte
    mu            sync.Mutex
}

func (m *MockWebSocketHub) Broadcast(message []byte) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.BroadcastCalls = append(m.BroadcastCalls, message)
}

func (m *MockWebSocketHub) GetBroadcastCalls() [][]byte {
    m.mu.Lock()
    defer m.mu.Unlock()
    return append([][]byte(nil), m.BroadcastCalls...)
}
```

### 2. 純粋関数による状態管理

**ステータス更新の純粋関数化:**
```go
// internal/session/status.go
type StatusTransition struct {
    From   SessionStatus
    To     SessionStatus
    Event  string
    Reason string
}

// 純粋関数：状態遷移ロジック
func CalculateNextStatus(current SessionStatus, event string, output []byte) (SessionStatus, string) {
    switch event {
    case "process_started":
        if current == StatusStarting {
            return StatusRunning, "Process successfully started"
        }
        
    case "output_received":
        outputStr := string(output)
        switch {
        case strings.Contains(outputStr, "Enter your request:"):
            return StatusWaiting, "Waiting for user input"
        case strings.Contains(outputStr, "Processing..."):
            return StatusRunning, "Processing user request"  
        case strings.Contains(outputStr, "Error:"):
            return StatusError, "Claude Code error detected"
        }
        
    case "process_exited":
        return StatusStopped, "Process terminated"
    }
    
    return current, ""
}

// テスト例
func TestStatusTransitions(t *testing.T) {
    tests := []struct {
        name     string
        current  SessionStatus
        event    string
        output   []byte
        expected SessionStatus
        reason   string
    }{
        {
            name:     "プロセス開始",
            current:  StatusStarting,
            event:    "process_started",
            expected: StatusRunning,
            reason:   "Process successfully started",
        },
        {
            name:     "ユーザー入力待ち検出",
            current:  StatusRunning,
            event:    "output_received",
            output:   []byte("Enter your request: "),
            expected: StatusWaiting,
            reason:   "Waiting for user input",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            status, reason := CalculateNextStatus(tt.current, tt.event, tt.output)
            assert.Equal(t, tt.expected, status)
            assert.Equal(t, tt.reason, reason)
        })
    }
}
```

### 3. 設定可能なタイムアウトと制御

**テスト可能な非同期処理:**
```go
// internal/session/manager.go
type ManagerConfig struct {
    ProcessTimeout  time.Duration
    ReadTimeout     time.Duration
    ShutdownTimeout time.Duration
    BufferSize      int
}

type ProcessManager struct {
    sessions map[string]*ClaudeSession
    config   ManagerConfig
    clock    Clock  // 時間の抽象化
    mu       sync.RWMutex
}

// 時間の抽象化インターフェース
type Clock interface {
    Now() time.Time
    After(d time.Duration) <-chan time.Time
}

type RealClock struct{}
func (RealClock) Now() time.Time                         { return time.Now() }
func (RealClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// テスト用モッククロック
type MockClock struct {
    CurrentTime time.Time
    Timers      map[time.Duration]chan time.Time
}

func (m *MockClock) Now() time.Time { return m.CurrentTime }
func (m *MockClock) After(d time.Duration) <-chan time.Time {
    ch := make(chan time.Time, 1)
    m.Timers[d] = ch
    return ch
}

func (m *MockClock) Trigger(d time.Duration) {
    if ch, exists := m.Timers[d]; exists {
        ch <- m.CurrentTime
    }
}

// テスト可能な終了処理
func (pm *ProcessManager) terminateSession(session *ClaudeSession) error {
    // SIGTERM送信
    if err := session.Command.Process.Signal(syscall.SIGTERM); err == nil {
        // 設定可能なタイムアウトで待機
        select {
        case <-pm.clock.After(pm.config.ShutdownTimeout):
            // 強制終了
            return session.Command.Process.Kill()
        }
    }
    return nil
}

// テスト例
func TestTerminateSession(t *testing.T) {
    mockClock := &MockClock{Timers: make(map[time.Duration]chan time.Time)}
    config := ManagerConfig{ShutdownTimeout: 5 * time.Second}
    
    pm := &ProcessManager{
        config: config,
        clock:  mockClock,
    }
    
    // セッション終了開始
    go pm.terminateSession(session)
    
    // タイムアウトをトリガー
    mockClock.Trigger(5 * time.Second)
    
    // プロセスが強制終了されることを確認
    assert.True(t, session.wasKilled)
}
```

### 4. 段階的なエラー注入テスト

**エラーケースの網羅的テスト:**
```go
// test/integration/error_scenarios_test.go
func TestErrorScenarios(t *testing.T) {
    scenarios := []struct {
        name        string
        setupError  func(*MockPTY, *MockWebSocketHub)
        expectError string
        expectState SessionStatus
    }{
        {
            name: "PTY読み込みエラー",
            setupError: func(pty *MockPTY, hub *MockWebSocketHub) {
                pty.ShouldError = true
            },
            expectError: "failed to read from PTY",
            expectState: StatusError,
        },
        {
            name: "WebSocket送信エラー", 
            setupError: func(pty *MockPTY, hub *MockWebSocketHub) {
                hub.ShouldFailBroadcast = true
            },
            expectError: "failed to broadcast message",
            expectState: StatusRunning, // 送信エラーは状態に影響しない
        },
        {
            name: "プロセス異常終了",
            setupError: func(pty *MockPTY, hub *MockWebSocketHub) {
                pty.ProcessExitCode = 1
                pty.ShouldExit = true
            },
            expectError: "process exited with code 1",
            expectState: StatusStopped,
        },
    }
    
    for _, scenario := range scenarios {
        t.Run(scenario.name, func(t *testing.T) {
            // モック準備
            mockPTY := &MockPTY{}
            mockHub := &MockWebSocketHub{}
            scenario.setupError(mockPTY, mockHub)
            
            // セッション作成
            session := NewClaudeSession("test", mockPTY, mockHub)
            
            // エラー発生の監視
            errorOccurred := make(chan error, 1)
            go func() {
                err := session.Run()
                errorOccurred <- err
            }()
            
            // エラーと状態の確認
            select {
            case err := <-errorOccurred:
                assert.Contains(t, err.Error(), scenario.expectError)
                assert.Equal(t, scenario.expectState, session.Status)
            case <-time.After(1 * time.Second):
                t.Fatal("期待されたエラーが発生しませんでした")
            }
        })
    }
}
```

### 5. TypeScript フロントエンドの型安全テスト

**型レベルでのテスト:**
```typescript
// frontend/src/types/api.ts - 生成されたOpenAPI型を拡張
import { Session, SessionStatus } from './generated/api';

// 型レベルでの制約
type ValidStatusTransition = {
  from: SessionStatus;
  to: SessionStatus;
  allowed: boolean;
};

// コンパイル時に検証される状態遷移
const STATUS_TRANSITIONS: ValidStatusTransition[] = [
  { from: 'starting', to: 'running', allowed: true },
  { from: 'running', to: 'waiting', allowed: true },
  { from: 'running', to: 'stopped', allowed: true },
  { from: 'waiting', to: 'running', allowed: true },
  { from: 'stopped', to: 'starting', allowed: false }, // 不正な遷移
] as const;

// 型安全な状態更新関数
function updateSessionStatus(
  sessions: Session[],
  sessionId: string,
  newStatus: SessionStatus
): Session[] {
  return sessions.map(session => {
    if (session.id === sessionId) {
      // 型レベルで不正な遷移を検出
      const transition = STATUS_TRANSITIONS.find(
        t => t.from === session.status && t.to === newStatus
      );
      
      if (transition && !transition.allowed) {
        throw new Error(`Invalid status transition: ${session.status} -> ${newStatus}`);
      }
      
      return { ...session, status: newStatus };
    }
    return session;
  });
}

// テスト
describe('SessionStatusUpdate', () => {
  it('有効な状態遷移を許可', () => {
    const sessions: Session[] = [
      { id: '1', status: 'starting', displayName: 'test' }
    ];
    
    const updated = updateSessionStatus(sessions, '1', 'running');
    expect(updated[0].status).toBe('running');
  });
  
  it('無効な状態遷移を拒否', () => {
    const sessions: Session[] = [
      { id: '1', status: 'stopped', displayName: 'test' }
    ];
    
    expect(() => {
      updateSessionStatus(sessions, '1', 'starting');
    }).toThrow('Invalid status transition: stopped -> starting');
  });
});
```

### 6. プロパティベーステスト

**ランダムデータでの堅牢性テスト:**
```go
// test/property/session_test.go
func TestSessionPropertiesWithQuickCheck(t *testing.T) {
    // プロパティ：どんな有効な入力でもセッションIDは保持される
    property := func(sessionId string, workingDir string) bool {
        if len(sessionId) == 0 || len(workingDir) == 0 {
            return true // 無効入力はスキップ
        }
        
        mockPTY := &MockPTY{}
        mockHub := &MockWebSocketHub{}
        
        session := NewClaudeSession(sessionId, mockPTY, mockHub)
        return session.ID == sessionId
    }
    
    if err := quick.Check(property, nil); err != nil {
        t.Error(err)
    }
    
    // プロパティ：状態遷移の一貫性
    statusProperty := func(events []string) bool {
        session := NewClaudeSession("test", &MockPTY{}, &MockWebSocketHub{})
        
        for _, event := range events {
            oldStatus := session.Status
            newStatus, _ := CalculateNextStatus(oldStatus, event, []byte(""))
            
            // 不変条件：stopped状態からは他の状態に遷移できない
            if oldStatus == StatusStopped && newStatus != StatusStopped {
                return false
            }
        }
        
        return true
    }
    
    if err := quick.Check(statusProperty, nil); err != nil {
        t.Error(err)
    }
}
```

### 7. CI/CDでの自動テスト実行

```yaml
# .github/workflows/test-driven.yml
name: Test Driven Quality Gate

on: [push, pull_request]

jobs:
  test-quality-gate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      # 1. 静的解析
      - name: Run static analysis
        run: |
          golangci-lint run
          npm run lint
          
      # 2. 単体テスト（カバレッジ90%以上必須）
      - name: Unit tests with coverage
        run: |
          go test -coverprofile=coverage.out ./...
          go tool cover -func=coverage.out | grep "total:" | awk '{if($3+0 < 90) exit 1}'
          
      # 3. 統合テスト
      - name: Integration tests
        run: go test -tags=integration ./test/integration/...
        
      # 4. プロパティテスト
      - name: Property-based tests  
        run: go test -tags=property ./test/property/...
        
      # 5. テストが失敗したらデプロイブロック
      - name: Quality gate check
        run: |
          if [ $? -ne 0 ]; then
            echo "❌ Quality gate failed - deployment blocked"
            exit 1
          fi
          echo "✅ All tests passed - ready for deployment"
```

### テスト可能性のメリット

| 側面 | メリット |
|------|----------|
| **設計品質** | 疎結合、高凝集な設計が自然に生まれる |
| **バグ発見** | 実装前にエッジケースを特定 |
| **リファクタリング** | 安全な改修が可能 |
| **ドキュメント** | テストが実装の仕様書となる |
| **回帰防止** | 既存機能の破綻を即座に検出 |
| **開発速度** | 手動テスト時間の大幅短縮 |

**設計原則:**
- **テストファースト**: 実装前にテストを書く
- **依存性注入**: モックによる隔離テスト
- **純粋関数**: 副作用のない予測可能なロジック
- **エラー設計**: 失敗ケースの明示的な設計
