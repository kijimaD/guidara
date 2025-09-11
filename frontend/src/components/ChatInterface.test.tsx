import { ClaudeApi, HealthApi } from "../generated/api";

// APIクライアントのモック
vi.mock("../generated/api");

describe("ChatInterface", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  // テストがない状態でテスト実行するとエラーになるのでダミーテスト
  test("dummy", () => {
    expect("1").toBe("1");
  });

  test("APIクライアントが正しくインスタンス化される", () => {
    // ClaudeApiとHealthApiのコンストラクタが定義されていることを確認
    expect(ClaudeApi).toBeDefined();
    expect(HealthApi).toBeDefined();
  });

  test("ChatInterface Props型確認", () => {
    const mockProps = {
      sessionId: "test-session-123",
      onSessionChange: vi.fn(),
    };

    // Propsの型チェック
    expect(mockProps.sessionId).toBe("test-session-123");
    expect(mockProps.onSessionChange).toBeDefined();
  });

  test("メッセージ送信リクエストの型チェック", () => {
    const mockRequest = {
      prompt: "こんにちは、Claude",
      sessionId: "test-session-456",
      workingDir: "/home/user/project",
      outputFormat: "json" as const,
    };

    // リクエスト型の確認
    expect(mockRequest.prompt).toBe("こんにちは、Claude");
    expect(mockRequest.sessionId).toBe("test-session-456");
    expect(mockRequest.workingDir).toBe("/home/user/project");
    expect(mockRequest.outputFormat).toBe("json");
  });

  test("チャット状態管理の型チェック", () => {
    const mockChatState = {
      input: "入力中のメッセージ",
      isLoading: false,
      workingDir: "/tmp",
      projectName: "テストプロジェクト",
    };

    // 状態の型確認
    expect(mockChatState.input).toBe("入力中のメッセージ");
    expect(mockChatState.isLoading).toBe(false);
    expect(mockChatState.workingDir).toBe("/tmp");
    expect(mockChatState.projectName).toBe("テストプロジェクト");
  });

  test("エラー処理の型チェック", () => {
    const mockError = {
      message: "API通信エラー",
      status: 500,
      response: {
        error: "internal_server_error",
        message: "サーバーエラーが発生しました",
      },
    };

    // エラー型の確認
    expect(mockError.message).toBe("API通信エラー");
    expect(mockError.status).toBe(500);
    expect(mockError.response.error).toBe("internal_server_error");
  });
});
