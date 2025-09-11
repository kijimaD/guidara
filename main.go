// Package main provides the entry point for the Guidara application
package main

import (
	"context"
	"log"

	"guidara/internal/config"
	"guidara/internal/logger"
	"guidara/internal/server"
	"guidara/internal/session"
)

func main() {
	// 設定を読み込む
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("設定の読み込みに失敗しました: %v", err)
	}

	// 構造化ロガーを初期化
	if err := logger.Init(cfg.LogDirectory); err != nil {
		log.Fatalf("ロガーの初期化に失敗しました: %v", err)
	}

	// セッションストレージを初期化
	sessionStorage, err := session.NewStorage(cfg.SessionDirectory)
	if err != nil {
		log.Fatalf("セッションストレージの初期化に失敗しました: %v", err)
	}

	// Ginサーバーを作成（Claude Code APIモードのみ）
	srv := server.NewGin(cfg, sessionStorage)

	// コンテキストを作成
	ctx := context.Background()

	// サーバーを起動
	logger.Logger.Info("サーバーを起動します",
		"host", cfg.Host,
		"port", cfg.Port,
		"log_directory", cfg.LogDirectory,
		"session_directory", cfg.SessionDirectory,
	)
	logger.Logger.Info("Claude Code APIエンドポイント", "endpoint", "POST /api/claude/query")

	if err := srv.Start(ctx); err != nil {
		logger.LogError("サーバーの起動に失敗しました", err)
		log.Fatalf("サーバーの起動に失敗しました: %v", err)
	}
}
