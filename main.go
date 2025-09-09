// Package main provides the entry point for the Guidara application
package main

import (
	"context"
	"log"

	"guidara/internal/config"
	"guidara/internal/process"
	"guidara/internal/server"
	"guidara/internal/session"
)

func main() {
	// 設定を読み込む
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("設定の読み込みに失敗しました: %v", err)
	}

	// セッションストアを作成（メモリベース）
	sessionStore := session.NewMemoryStore()

	// PTYハンドラーとプロセスマネージャーを作成
	ptyHandler := process.NewPTYHandler()
	processManager := process.NewManager(ptyHandler)

	// セッションマネージャーを作成
	sessionManager := session.NewManager(sessionStore, processManager, cfg)

	// Ginサーバーを作成
	srv := server.NewGin(cfg, sessionManager)

	// コンテキストを作成
	ctx := context.Background()

	// サーバーを起動
	log.Printf("サーバーを起動します: http://%s:%d", cfg.Host, cfg.Port)
	if err := srv.Start(ctx); err != nil {
		log.Fatalf("サーバーの起動に失敗しました: %v", err)
	}
}
