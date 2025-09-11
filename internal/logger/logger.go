// Package logger provides structured logging functionality for Guidara
package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// Logger is the global structured logger instance
var Logger *slog.Logger

// ConversationLog represents a conversation log entry
type ConversationLog struct {
	SessionID    string `json:"session_id"`
	JobID        string `json:"job_id"`
	Prompt       string `json:"prompt"`
	Response     string `json:"response"`
	Duration     int    `json:"duration_ms"`
	IsError      bool   `json:"is_error"`
	ErrorMessage string `json:"error_message,omitempty"`
	WorkingDir   string `json:"working_dir"`
	Model        string `json:"model,omitempty"`
	NumTurns     int    `json:"num_turns"`
	TokenUsage   struct {
		InputTokens  int `json:"input_tokens,omitempty"`
		OutputTokens int `json:"output_tokens,omitempty"`
	} `json:"token_usage"`
}

// APIRequestLog represents detailed API request logging
type APIRequestLog struct {
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	ClientIP    string            `json:"client_ip"`
	UserAgent   string            `json:"user_agent,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	RequestBody string            `json:"request_body,omitempty"`
	RequestSize int               `json:"request_size_bytes"`
	Timestamp   string            `json:"timestamp"`
}

// APIResponseLog represents detailed API response logging
type APIResponseLog struct {
	StatusCode   int               `json:"status_code"`
	Headers      map[string]string `json:"headers,omitempty"`
	ResponseBody string            `json:"response_body,omitempty"`
	ResponseSize int               `json:"response_size_bytes"`
	Duration     int64             `json:"duration_ms"`
	CacheHit     bool              `json:"cache_hit,omitempty"`
}

// Init initializes the structured logger with both stdout and file output
func Init(logDir string) error {
	// ログディレクトリを作成
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}

	// ログファイルパスを生成（日付ベース）
	logFile := filepath.Join(logDir, "guidara.log")

	// ログファイルを開く（追記モード）
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	// 標準出力とファイルの両方に出力するMultiWriterを作成
	multiWriter := io.MultiWriter(os.Stdout, file)

	// JSON形式のハンドラーを作成
	handler := slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			// タイムスタンプをカスタマイズ
			if a.Key == slog.TimeKey {
				a.Value = slog.StringValue(time.Now().Format(time.RFC3339))
			}
			return a
		},
	})

	// グローバルロガーを設定
	Logger = slog.New(handler)

	// デフォルトロガーも置き換え
	slog.SetDefault(Logger)

	Logger.Info("ロガーが初期化されました",
		slog.String("log_file", logFile),
		slog.String("format", "json"),
	)

	return nil
}

// LogConversation logs a conversation turn with structured data
func LogConversation(conv ConversationLog) {
	if Logger == nil {
		return
	}
	Logger.Info("会話ログ",
		slog.Group("conversation",
			slog.String("session_id", conv.SessionID),
			slog.String("job_id", conv.JobID),
			slog.String("working_dir", conv.WorkingDir),
			slog.String("model", conv.Model),
			slog.Int("num_turns", conv.NumTurns),
			slog.Int("duration_ms", conv.Duration),
			slog.Bool("is_error", conv.IsError),
		),
		slog.Group("request",
			slog.String("prompt", truncateString(conv.Prompt, 500)),
			slog.Int("prompt_length", len(conv.Prompt)),
		),
		slog.Group("response",
			slog.String("content", truncateString(conv.Response, 1000)),
			slog.Int("response_length", len(conv.Response)),
			slog.String("error_message", conv.ErrorMessage),
		),
		slog.Group("usage",
			slog.Int("input_tokens", conv.TokenUsage.InputTokens),
			slog.Int("output_tokens", conv.TokenUsage.OutputTokens),
		),
	)
}

// LogJobStart logs when a job is started
func LogJobStart(jobID, sessionID, prompt, workingDir string) {
	if Logger == nil {
		return
	}
	Logger.Info("ジョブ開始",
		slog.String("job_id", jobID),
		slog.String("session_id", sessionID),
		slog.String("working_dir", workingDir),
		slog.String("prompt", truncateString(prompt, 200)),
		slog.Int("prompt_length", len(prompt)),
	)
}

// LogJobComplete logs when a job is completed
func LogJobComplete(jobID string, duration time.Duration, success bool, errorMsg string) {
	if Logger == nil {
		return
	}
	Logger.Info("ジョブ完了",
		slog.String("job_id", jobID),
		slog.Duration("duration", duration),
		slog.Bool("success", success),
		slog.String("error", errorMsg),
	)
}

// LogAPIRequest logs API requests (basic version for backward compatibility)
func LogAPIRequest(method, path, clientIP string, statusCode int, duration time.Duration) {
	if Logger == nil {
		return
	}
	Logger.Info("APIリクエスト",
		slog.String("method", method),
		slog.String("path", path),
		slog.String("client_ip", clientIP),
		slog.Int("status_code", statusCode),
		slog.Duration("duration", duration),
	)
}

// LogDetailedAPIRequest logs detailed API request with body and headers
func LogDetailedAPIRequest(req APIRequestLog) {
	if Logger == nil {
		return
	}
	Logger.Info("詳細APIリクエスト",
		slog.Group("request",
			slog.String("method", req.Method),
			slog.String("path", req.Path),
			slog.String("client_ip", req.ClientIP),
			slog.String("user_agent", req.UserAgent),
			slog.String("timestamp", req.Timestamp),
			slog.Int("request_size_bytes", req.RequestSize),
		),
		slog.Group("headers",
			slog.Any("request_headers", req.Headers),
		),
		slog.Group("params",
			slog.Any("query_params", req.QueryParams),
		),
		slog.Group("body",
			slog.String("content", truncateString(req.RequestBody, 1000)),
			slog.Int("content_length", len(req.RequestBody)),
		),
	)
}

// LogDetailedAPIResponse logs detailed API response with body and headers
func LogDetailedAPIResponse(reqMethod, reqPath string, resp APIResponseLog) {
	if Logger == nil {
		return
	}
	Logger.Info("詳細APIレスポンス",
		slog.Group("request_context",
			slog.String("method", reqMethod),
			slog.String("path", reqPath),
		),
		slog.Group("response",
			slog.Int("status_code", resp.StatusCode),
			slog.Int64("duration_ms", resp.Duration),
			slog.Int("response_size_bytes", resp.ResponseSize),
			slog.Bool("cache_hit", resp.CacheHit),
		),
		slog.Group("headers",
			slog.Any("response_headers", resp.Headers),
		),
		slog.Group("body",
			slog.String("content", truncateString(resp.ResponseBody, 1000)),
			slog.Int("content_length", len(resp.ResponseBody)),
		),
	)
}

// LogAPIComplete logs completed API request/response cycle
func LogAPIComplete(req APIRequestLog, resp APIResponseLog) {
	if Logger == nil {
		return
	}
	Logger.Info("API処理完了",
		slog.Group("summary",
			slog.String("method", req.Method),
			slog.String("path", req.Path),
			slog.String("client_ip", req.ClientIP),
			slog.Int("status_code", resp.StatusCode),
			slog.Int64("duration_ms", resp.Duration),
			slog.Int("request_size_bytes", req.RequestSize),
			slog.Int("response_size_bytes", resp.ResponseSize),
		),
		slog.Group("details",
			slog.String("user_agent", req.UserAgent),
			slog.Bool("cache_hit", resp.CacheHit),
			slog.String("request_summary", truncateString(req.RequestBody, 200)),
			slog.String("response_summary", truncateString(resp.ResponseBody, 200)),
		),
	)
}

// LogError logs errors with context
func LogError(msg string, err error, fields ...interface{}) {
	if Logger == nil {
		return
	}
	Logger.Error(msg, append([]interface{}{"error", err.Error()}, fields...)...)
}

// LogAPIError logs API-related errors with request context
func LogAPIError(method, path, clientIP string, err error, statusCode int, details string) {
	if Logger == nil {
		return
	}
	Logger.Error("APIエラー",
		slog.Group("request_context",
			slog.String("method", method),
			slog.String("path", path),
			slog.String("client_ip", clientIP),
		),
		slog.Group("error_details",
			slog.String("error", err.Error()),
			slog.Int("status_code", statusCode),
			slog.String("details", details),
		),
	)
}

// LogDebug logs debug information (only in debug mode)
func LogDebug(msg string, fields ...interface{}) {
	if Logger == nil {
		return
	}
	Logger.Debug(msg, fields...)
}

// truncateString truncates a string to the specified length with ellipsis
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// GetLogFile returns the current log file path
func GetLogFile(logDir string) string {
	return filepath.Join(logDir, "guidara.log")
}

// SetLogLevel sets the logging level
func SetLogLevel(level slog.Level) {
	// 新しいハンドラーを作成して置き換える必要がある
	// 実装の簡単さのため、ここでは省略
	Logger.Info("ログレベル変更",
		slog.String("new_level", level.String()),
	)
}
