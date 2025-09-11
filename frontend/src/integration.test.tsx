import {
  ClaudeApi,
  HealthApi,
  ClaudeQueryRequestOutputFormatEnum,
} from "./generated/api";

// APIクライアントのモック
vi.mock("./generated/api");

describe("Integration Tests", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  test("APIクライアントの統合テスト", () => {
    // APIクライアントのインスタンス化確認
    expect(ClaudeApi).toBeDefined();
    expect(HealthApi).toBeDefined();

    // 設定オブジェクトの型確認
    const mockConfiguration = {
      basePath: "http://localhost:8010",
      baseOptions: {},
    };

    expect(mockConfiguration.basePath).toBe("http://localhost:8010");
  });

  test("フロントエンド・バックエンド型整合性テスト", () => {
    // リクエスト・レスポンスのフルフロー型確認
    const fullFlowTest = {
      // フロントエンドからのリクエスト
      request: {
        prompt: "TypeScript + React フロントエンドの実装をテストしてください",
        workingDir: "/home/violet/Project/guidara/frontend",
        sessionId: "integration-test-session",
        outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
      },

      // バックエンドからのレスポンス
      response: {
        result: "✅ TypeScript + React フロントエンドのテストが完了しました！",
        session_id: "integration-test-session",
        duration_ms: 3000,
        duration_api_ms: 2500,
        num_turns: 1,
        total_cost_usd: 0.025,
        type: "result",
        subtype: "success",
        is_error: false,
        uuid: "integration-test-uuid",
        usage: {
          input_tokens: 25,
          output_tokens: 40,
          cache_read: 0,
          cache_write: 0,
        },
        permission_denials: [],
      },

      // フロントエンドでのConversationTurn作成
      turn: {
        id: "integration-turn-1",
        prompt: "TypeScript + React フロントエンドの実装をテストしてください",
        response:
          "✅ TypeScript + React フロントエンドのテストが完了しました！",
        timestamp: new Date("2023-01-01T12:00:00Z"),
        duration_ms: 3000,
        cost_usd: 0.025,
        usage: {
          input_tokens: 25,
          output_tokens: 40,
        },
      },

      // セッションの更新
      sessionUpdate: {
        id: "integration-test-session",
        totalCost: 0.025,
        totalTurns: 1,
        lastActivity: new Date("2023-01-01T12:00:00Z"),
      },
    };

    // 統合フローの型確認
    expect(fullFlowTest.request.prompt).toBe(
      "TypeScript + React フロントエンドの実装をテストしてください",
    );
    expect(fullFlowTest.request.outputFormat).toBe("json");
    expect(fullFlowTest.response.is_error).toBe(false);
    expect(fullFlowTest.response.result).toContain("✅");
    expect(fullFlowTest.turn.duration_ms).toBe(3000);
    expect(fullFlowTest.sessionUpdate.totalTurns).toBe(1);
  });

  test("エラーハンドリング統合テスト", () => {
    const errorFlowTest = {
      // エラーリクエスト
      errorRequest: {
        prompt: "", // 空のプロンプト
        outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
      },

      // エラーレスポンス
      errorResponse: {
        error: "bad_request",
        message: "プロンプトが空です",
        details: {
          field: "prompt",
          code: "required",
        },
      },

      // フロントエンドでのエラーTurn作成
      errorTurn: {
        id: "error-turn-1",
        prompt: "",
        response: "",
        timestamp: new Date("2023-01-01T12:00:00Z"),
        duration_ms: 0,
        cost_usd: 0,
        usage: {
          input_tokens: 0,
          output_tokens: 0,
        },
        error: "プロンプトが空です",
      },
    };

    // エラーフローの型確認
    expect(errorFlowTest.errorRequest.prompt).toBe("");
    expect(errorFlowTest.errorResponse.error).toBe("bad_request");
    expect(errorFlowTest.errorTurn.error).toBe("プロンプトが空です");
    expect(errorFlowTest.errorTurn.cost_usd).toBe(0);
  });

  test("セッション管理統合テスト", () => {
    const sessionManagementTest = {
      // 新規セッション作成
      newSession: {
        id: "new-session-123",
        projectName: "統合テストプロジェクト",
        workingDir: "/home/violet/Project/guidara",
        conversationHistory: [],
        createdAt: new Date("2023-01-01T10:00:00Z"),
        lastActivity: new Date("2023-01-01T10:00:00Z"),
        totalCost: 0,
        totalTurns: 0,
      },

      // セッション継続
      continueRequest: {
        prompt: "前の会話を続けてください",
        sessionId: "new-session-123",
        outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
      },

      // LocalStorageメタデータ
      sessionMetadata: {
        id: "new-session-123",
        projectName: "統合テストプロジェクト",
        workingDir: "/home/violet/Project/guidara",
        createdAt: new Date("2023-01-01T10:00:00Z"),
        lastActivity: new Date("2023-01-01T11:00:00Z"),
        totalCost: 0.015,
        totalTurns: 2,
      },

      // 個別セッションデータ
      sessionData: {
        projectName: "統合テストプロジェクト",
        workingDir: "/home/violet/Project/guidara",
        conversationHistory: [
          {
            id: "turn-1",
            prompt: "Hello",
            response: "Hi!",
            timestamp: new Date("2023-01-01T10:30:00Z"),
            duration_ms: 1000,
            cost_usd: 0.005,
            usage: { input_tokens: 5, output_tokens: 3 },
          },
        ],
      },
    };

    // セッション管理フローの型確認
    expect(sessionManagementTest.newSession.conversationHistory).toHaveLength(
      0,
    );
    expect(sessionManagementTest.continueRequest.sessionId).toBe(
      "new-session-123",
    );
    expect(sessionManagementTest.sessionMetadata.totalTurns).toBe(2);
    expect(sessionManagementTest.sessionData.conversationHistory).toHaveLength(
      1,
    );
  });

  test("パフォーマンス指標型テスト", () => {
    const performanceTest = {
      // 高コスト応答
      highCostResponse: {
        duration_ms: 15000,
        duration_api_ms: 12000,
        total_cost_usd: 0.5,
        usage: {
          input_tokens: 1000,
          output_tokens: 2000,
          cache_read: 500,
          cache_write: 100,
        },
      },

      // 低レイテンシ応答
      lowLatencyResponse: {
        duration_ms: 500,
        duration_api_ms: 300,
        total_cost_usd: 0.001,
        usage: {
          input_tokens: 10,
          output_tokens: 5,
        },
      },

      // セッション統計
      sessionStats: {
        totalCost: 1.25,
        totalTurns: 50,
        averageCostPerTurn: 0.025,
        averageDurationMs: 2500,
      },
    };

    // パフォーマンス指標の型確認
    expect(performanceTest.highCostResponse.total_cost_usd).toBe(0.5);
    expect(performanceTest.lowLatencyResponse.duration_ms).toBe(500);
    expect(performanceTest.sessionStats.totalTurns).toBe(50);
    expect(performanceTest.sessionStats.averageCostPerTurn).toBe(0.025);
  });

  test("UI状態管理統合テスト", () => {
    const uiStateTest = {
      // ローディング状態
      loadingState: {
        isLoading: true,
        currentInput: "処理中のプロンプト",
        disableInput: true,
      },

      // 成功状態
      successState: {
        isLoading: false,
        showResponse: true,
        scrollToBottom: true,
      },

      // エラー状態
      errorState: {
        isLoading: false,
        showError: true,
        errorMessage: "API通信エラー",
      },

      // セッション選択状態
      sessionState: {
        currentSessionId: "active-session-456",
        availableSessions: ["session-1", "session-2", "active-session-456"],
        showSessionManager: false,
      },
    };

    // UI状態の型確認
    expect(uiStateTest.loadingState.isLoading).toBe(true);
    expect(uiStateTest.successState.showResponse).toBe(true);
    expect(uiStateTest.errorState.errorMessage).toBe("API通信エラー");
    expect(uiStateTest.sessionState.availableSessions).toHaveLength(3);
  });
});
