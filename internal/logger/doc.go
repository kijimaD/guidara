// Package logger provides structured logging functionality for Guidara
//
// このpackageは、Guidaraアプリケーションの構造化ログ機能を提供します。
// 異なるログタイプごとに専用のファイルに分離してログを出力し、
// 運用と監視を効率化します。
//
// 使い分け:
//   - Logger: 一般的なログ（起動、エラー、システム情報）
//   - APILogger: APIサーバ関連ログ（HTTP リクエスト/レスポンス）
//   - ClaudeLogger: Claude Code関連ログ（会話、ジョブ実行）
//
// 責務:
//   - 構造化ログの初期化と設定
//   - ログタイプごとの適切なファイルへの分離出力
//   - ログレベルとフォーマットの統一管理
//   - ログファイルパスの管理
//
// 仕様:
//   - JSON形式での構造化ログ出力
//   - 一般ログは標準出力とファイルの両方に出力
//   - API/Claudeログはファイルのみに出力
//   - タイムスタンプはRFC3339形式
//   - ログレベルはInfo以上
package logger
