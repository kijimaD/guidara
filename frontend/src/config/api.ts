import { Configuration } from "../generated/configuration";

/**
 * 外部ホストからのアクセスでもlocalhostに固定されない
 */
export const API_CONFIG = new Configuration({
  basePath: "", // 相対パスを使用する
});

/**
 * WebSocket URL構築のヘルパー関数
 * セッションIDに基づいてWebSocketエンドポイントを構築する
 */
export function buildWebSocketUrl(sessionId: string): string {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const host = window.location.host;
  return `${protocol}//${host}/api/sessions/${sessionId}/terminal`;
}
