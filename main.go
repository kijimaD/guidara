// Package main provides the entry point for the Guidara application
package main

import (
	"context"
	"log"

	"guidara/internal/config"
	"guidara/internal/server"
)

func main() {
	// 設定を読み込む
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("設定の読み込みに失敗しました: %v", err)
	}

	// Ginサーバーを作成（Claude Code APIモードのみ）
	srv := server.NewGin(cfg)

	// コンテキストを作成
	ctx := context.Background()

	// サーバーを起動
	log.Printf("サーバーを起動します: http://%s:%d", cfg.Host, cfg.Port)
	log.Printf("Claude Code APIエンドポイント: POST /api/claude/query")
	if err := srv.Start(ctx); err != nil {
		log.Fatalf("サーバーの起動に失敗しました: %v", err)
	}
}
