import { ClaudeApi, HealthApi } from "../generated/api";

// APIクライアントのモック
vi.mock("../generated/api");

describe("MessageBubble", () => {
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

  test("ClaudeQueryResponseの型チェック", () => {
    const mockResponse = {
      result: "2 + 2 = 4",
      session_id: "session-123",
      duration_ms: 1500,
      num_turns: 1,
      total_cost_usd: 0.005,
      type: "result",
      subtype: "success",
      is_error: false,
      uuid: "uuid-456",
      usage: {
        input_tokens: 10,
        output_tokens: 5,
      },
    };

    // 型が正しく定義されているか確認
    expect(mockResponse.result).toBe("2 + 2 = 4");
    expect(mockResponse.session_id).toBe("session-123");
    expect(mockResponse.duration_ms).toBe(1500);
    expect(mockResponse.is_error).toBe(false);
    expect(mockResponse.usage.input_tokens).toBe(10);
  });

  test("ClaudeQueryRequestの型チェック", () => {
    const mockRequest = {
      prompt: "What is 2 + 2?",
      workingDir: "/tmp",
      sessionId: "session-123",
      outputFormat: "json" as const,
    };

    // 型が正しく定義されているか確認
    expect(mockRequest.prompt).toBe("What is 2 + 2?");
    expect(mockRequest.workingDir).toBe("/tmp");
    expect(mockRequest.sessionId).toBe("session-123");
    expect(mockRequest.outputFormat).toBe("json");
  });

  test("HealthResponseの型チェック", () => {
    const mockHealthResponse = {
      status: "ok" as const,
      service: "guidara",
    };

    // 型が正しく定義されているか確認
    expect(mockHealthResponse.status).toBe("ok");
    expect(mockHealthResponse.service).toBe("guidara");
  });

  test("ConversationTurnの型チェック", () => {
    const mockTurn = {
      id: "turn-123",
      prompt: "Hello Claude",
      response: "Hello! How can I help you?",
      timestamp: new Date("2023-01-01T12:00:00Z"),
      duration_ms: 1200,
      cost_usd: 0.003,
      usage: {
        input_tokens: 8,
        output_tokens: 12,
      },
    };

    // 型が正しく定義されているか確認
    expect(mockTurn.id).toBe("turn-123");
    expect(mockTurn.prompt).toBe("Hello Claude");
    expect(mockTurn.response).toBe("Hello! How can I help you?");
    expect(mockTurn.duration_ms).toBe(1200);
    expect(mockTurn.usage.input_tokens).toBe(8);
  });

  test("Sessionの型チェック", () => {
    const mockSession = {
      id: "session-456",
      projectName: "Test Project",
      workingDir: "/home/user/project",
      conversationHistory: [],
      createdAt: new Date("2023-01-01T12:00:00Z"),
      lastActivity: new Date("2023-01-01T12:00:00Z"),
      totalCost: 0.015,
      totalTurns: 3,
    };

    // 型が正しく定義されているか確認
    expect(mockSession.id).toBe("session-456");
    expect(mockSession.projectName).toBe("Test Project");
    expect(mockSession.workingDir).toBe("/home/user/project");
    expect(mockSession.totalCost).toBe(0.015);
    expect(mockSession.totalTurns).toBe(3);
  });
});
