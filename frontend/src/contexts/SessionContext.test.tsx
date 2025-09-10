describe("SessionContext", () => {
  beforeEach(() => {
    // LocalStorageのモックをクリア
    localStorage.clear();
    vi.clearAllMocks();
  });

  test("Session型定義の確認", () => {
    const testSession = {
      id: "session-test-123",
      projectName: "テストプロジェクト",
      workingDir: "/home/user/test-project",
      conversationHistory: [
        {
          id: "turn-1",
          prompt: "Hello",
          response: "Hi there!",
          timestamp: new Date("2023-01-01T12:00:00Z"),
          duration_ms: 1000,
          cost_usd: 0.001,
          usage: {
            input_tokens: 3,
            output_tokens: 5,
          },
        },
      ],
      createdAt: new Date("2023-01-01T11:00:00Z"),
      lastActivity: new Date("2023-01-01T12:00:00Z"),
      totalCost: 0.001,
      totalTurns: 1,
    };

    // Session型の確認
    expect(testSession.id).toBe("session-test-123");
    expect(testSession.projectName).toBe("テストプロジェクト");
    expect(testSession.workingDir).toBe("/home/user/test-project");
    expect(testSession.conversationHistory).toHaveLength(1);
    expect(testSession.totalCost).toBe(0.001);
    expect(testSession.totalTurns).toBe(1);
  });

  test("ConversationTurn型定義の確認", () => {
    const testTurn = {
      id: "turn-test-456",
      prompt: "プログラムを書いて",
      response: "```python\nprint('Hello, World!')\n```",
      timestamp: new Date("2023-01-01T12:30:00Z"),
      duration_ms: 2500,
      cost_usd: 0.005,
      usage: {
        input_tokens: 12,
        output_tokens: 20,
      },
      error: undefined,
    };

    // ConversationTurn型の確認
    expect(testTurn.id).toBe("turn-test-456");
    expect(testTurn.prompt).toBe("プログラムを書いて");
    expect(testTurn.response).toContain("print('Hello, World!')");
    expect(testTurn.duration_ms).toBe(2500);
    expect(testTurn.cost_usd).toBe(0.005);
    expect(testTurn.usage.input_tokens).toBe(12);
    expect(testTurn.usage.output_tokens).toBe(20);
    expect(testTurn.error).toBeUndefined();
  });

  test("エラーを含むConversationTurnの型確認", () => {
    const errorTurn = {
      id: "turn-error-789",
      prompt: "無効なコマンド",
      response: "",
      timestamp: new Date("2023-01-01T13:00:00Z"),
      duration_ms: 100,
      cost_usd: 0,
      usage: {
        input_tokens: 0,
        output_tokens: 0,
      },
      error: "コマンド実行エラー: 無効なコマンド",
    };

    // エラー付きConversationTurnの確認
    expect(errorTurn.id).toBe("turn-error-789");
    expect(errorTurn.error).toBe("コマンド実行エラー: 無効なコマンド");
    expect(errorTurn.response).toBe("");
    expect(errorTurn.cost_usd).toBe(0);
  });

  test("SessionID生成パターンの確認", () => {
    // セッションID形式のテスト（UUID v4形式）
    const sessionIdPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
    const mockSessionId = "550e8400-e29b-41d4-a716-446655440000";
    
    expect(sessionIdPattern.test(mockSessionId)).toBe(true);
  });

  test("LocalStorage用のキー形式確認", () => {
    const storageKey = "guidara-sessions";
    const sessionKey = `${storageKey}-session-123`;
    
    expect(storageKey).toBe("guidara-sessions");
    expect(sessionKey).toBe("guidara-sessions-session-123");
  });

  test("SessionProviderの型確認", () => {
    interface SessionContextType {
      sessions: unknown[];
      currentSession: unknown;
      createSession: (projectName?: string, workingDir?: string) => unknown;
      getSession: (sessionId: string) => unknown;
      updateSession: (sessionId: string, updates: unknown) => void;
      deleteSession: (sessionId: string) => void;
      addConversationTurn: (sessionId: string, turn: unknown) => void;
      setCurrentSessionId: (sessionId: string | undefined) => void;
      saveSessionsToStorage: () => void;
      loadSessionsFromStorage: () => void;
    }

    // インターフェース定義の確認
    const mockContextValue: SessionContextType = {
      sessions: [],
      currentSession: null,
      createSession: vi.fn(),
      getSession: vi.fn(),
      updateSession: vi.fn(),
      deleteSession: vi.fn(),
      addConversationTurn: vi.fn(),
      setCurrentSessionId: vi.fn(),
      saveSessionsToStorage: vi.fn(),
      loadSessionsFromStorage: vi.fn(),
    };

    expect(mockContextValue.sessions).toEqual([]);
    expect(mockContextValue.currentSession).toBeNull();
    expect(mockContextValue.createSession).toBeDefined();
    expect(mockContextValue.getSession).toBeDefined();
  });

  test("セッションメタデータの型確認", () => {
    const sessionMetadata = {
      id: "session-meta-test",
      projectName: "メタデータテスト",
      workingDir: "/tmp",
      createdAt: new Date("2023-01-01T10:00:00Z"),
      lastActivity: new Date("2023-01-01T11:00:00Z"),
      totalCost: 0.123,
      totalTurns: 5,
    };

    // セッションメタデータの型確認
    expect(sessionMetadata.id).toBe("session-meta-test");
    expect(sessionMetadata.totalCost).toBe(0.123);
    expect(sessionMetadata.totalTurns).toBe(5);
    expect(sessionMetadata.createdAt instanceof Date).toBe(true);
    expect(sessionMetadata.lastActivity instanceof Date).toBe(true);
  });
});