// Package server provides HTTP server functionality for Guidara
package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"guidara/internal/config"
)

// TestDirectoryListingBaseDirectory tests directory listing at base directory
func TestDirectoryListingBaseDirectory(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "guidara_test_")
	require.NoError(t, err)
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Failed to remove temp dir: %v", err)
		}
	}()

	// テスト用のサブディレクトリを作成
	testDirs := []string{"subdir1", "subdir2", "subdir3"}
	for _, dir := range testDirs {
		err := os.Mkdir(filepath.Join(tempDir, dir), 0755)
		require.NoError(t, err)
	}

	// テスト用のファイルも作成（ディレクトリのみが返されることを確認するため）
	testFile := filepath.Join(tempDir, "testfile.txt")
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	require.NoError(t, err)

	cfg := &config.Config{
		Host:          "localhost",
		Port:          8010,
		BaseDirectory: tempDir,
	}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/directories", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response DirectoryListResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// レスポンス構造をチェック
	assert.Equal(t, tempDir, response.BaseDirectory)
	assert.Equal(t, tempDir, response.CurrentPath)
	assert.Nil(t, response.Error)
	assert.Len(t, response.Directories, len(testDirs)) // ファイルは除外される

	// ディレクトリ名をチェック
	dirNames := make([]string, len(response.Directories))
	for i, dir := range response.Directories {
		dirNames[i] = dir.Name
		assert.True(t, dir.IsDir)
		assert.Contains(t, dir.Path, tempDir)
	}

	for _, expectedDir := range testDirs {
		assert.Contains(t, dirNames, expectedDir)
	}
}

// TestDirectoryListingSubdirectory tests directory listing within subdirectory
func TestDirectoryListingSubdirectory(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "guidara_test_")
	require.NoError(t, err)
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Failed to remove temp dir: %v", err)
		}
	}()

	// サブディレクトリを作成
	subDir := filepath.Join(tempDir, "parent")
	err = os.Mkdir(subDir, 0755)
	require.NoError(t, err)

	// サブディレクトリ内にさらにディレクトリを作成
	subSubDirs := []string{"child1", "child2"}
	for _, dir := range subSubDirs {
		err := os.Mkdir(filepath.Join(subDir, dir), 0755)
		require.NoError(t, err)
	}

	cfg := &config.Config{
		Host:          "localhost",
		Port:          8010,
		BaseDirectory: tempDir,
	}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/directories?path="+subDir, nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response DirectoryListResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// レスポンス構造をチェック
	assert.Equal(t, tempDir, response.BaseDirectory)
	assert.Equal(t, subDir, response.CurrentPath)
	assert.Nil(t, response.Error)
	assert.Len(t, response.Directories, len(subSubDirs))

	// ディレクトリ名をチェック
	dirNames := make([]string, len(response.Directories))
	for i, dir := range response.Directories {
		dirNames[i] = dir.Name
		assert.True(t, dir.IsDir)
		assert.Contains(t, dir.Path, subDir)
	}

	for _, expectedDir := range subSubDirs {
		assert.Contains(t, dirNames, expectedDir)
	}
}

// TestDirectoryListingSecurityValidation tests security validation for paths outside base directory
func TestDirectoryListingSecurityValidation(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "guidara_test_")
	require.NoError(t, err)
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Failed to remove temp dir: %v", err)
		}
	}()

	cfg := &config.Config{
		Host:          "localhost",
		Port:          8010,
		BaseDirectory: tempDir,
	}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	// ベースディレクトリ外のパスを試行
	outsidePath := filepath.Dir(tempDir) // 親ディレクトリ

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/directories?path="+outsidePath, nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response DirectoryListResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// エラーレスポンスをチェック
	assert.NotNil(t, response.Error)
	assert.Contains(t, *response.Error, "not within allowed base directory")
}

// TestDirectoryListingNonExistentPath tests handling of non-existent paths
func TestDirectoryListingNonExistentPath(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "guidara_test_")
	require.NoError(t, err)
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Failed to remove temp dir: %v", err)
		}
	}()

	cfg := &config.Config{
		Host:          "localhost",
		Port:          8010,
		BaseDirectory: tempDir,
	}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	// 存在しないパスを指定
	nonExistentPath := filepath.Join(tempDir, "nonexistent")

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/directories?path="+nonExistentPath, nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response DirectoryListResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// エラーレスポンスをチェック
	assert.NotNil(t, response.Error)
	assert.Contains(t, *response.Error, "Failed to read directory")
}

// TestExpandHomePath tests home directory expansion function
func TestExpandHomePath(t *testing.T) {
	// ホームディレクトリのテスト
	expanded, err := expandHomePath("~")
	require.NoError(t, err)
	assert.NotEqual(t, "~", expanded)
	assert.True(t, filepath.IsAbs(expanded))

	// ホームディレクトリ + サブパスのテスト
	expanded, err = expandHomePath("~/test/path")
	require.NoError(t, err)
	assert.NotEqual(t, "~/test/path", expanded)
	assert.True(t, filepath.IsAbs(expanded))
	assert.Contains(t, expanded, "/test/path")

	// 通常のパスのテスト（変更されない）
	normalPath := "/tmp/test"
	expanded, err = expandHomePath(normalPath)
	require.NoError(t, err)
	assert.Equal(t, normalPath, expanded)
}

// TestDirectoryListingWithHomeExpansion tests directory listing with home directory expansion
func TestDirectoryListingWithHomeExpansion(t *testing.T) {
	cfg := &config.Config{
		Host:          "localhost",
		Port:          8010,
		BaseDirectory: "~", // ホームディレクトリを設定
	}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/directories", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response DirectoryListResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// ベースディレクトリがホームディレクトリに展開されていることを確認
	assert.NotEqual(t, "~", response.BaseDirectory)
	assert.True(t, filepath.IsAbs(response.BaseDirectory))
	assert.Equal(t, response.BaseDirectory, response.CurrentPath)
	assert.Nil(t, response.Error)
}
