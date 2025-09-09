package config

import (
	"os"
	"testing"
)

func TestConfigLoad(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("設定の読み込みに失敗しました: %v", err)
	}

	if cfg == nil {
		t.Fatal("設定がnilです")
	}

	if cfg.Host == "" {
		t.Error("ホストが設定されていません")
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		t.Errorf("無効なポート番号: %d", cfg.Port)
	}
}

func TestEnvironmentVariables(t *testing.T) {
	originalHost := os.Getenv("HOST")
	originalPort := os.Getenv("PORT")

	defer func() {
		_ = os.Setenv("HOST", originalHost)
		_ = os.Setenv("PORT", originalPort)
	}()

	_ = os.Setenv("HOST", "test.example.com")
	_ = os.Setenv("PORT", "9999")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("設定の読み込みに失敗しました: %v", err)
	}

	if cfg.Host != "test.example.com" {
		t.Errorf("環境変数のホストが反映されていません: got %s, want test.example.com", cfg.Host)
	}
	if cfg.Port != 9999 {
		t.Errorf("環境変数のポートが反映されていません: got %d, want 9999", cfg.Port)
	}
}
