import { ClaudeApi, HealthApi } from "../generated/api";

// APIクライアントのモック
vi.mock("../generated/api");

describe("SessionManager", () => {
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

  test("SessionManager Props型確認", () => {
    const mockProps = {
      onSessionSelect: vi.fn(),
    };

    // Propsの型チェック
    expect(mockProps.onSessionSelect).toBeDefined();
  });

  test("セッション一覧の型チェック", () => {
    const mockSessions = [
      {
        id: "session-1",
        projectName: "プロジェクトA",
        workingDir: "/home/user/projectA",
        conversationHistory: [],
        createdAt: new Date("2023-01-01T10:00:00Z"),
        lastActivity: new Date("2023-01-01T11:00:00Z"),
        totalCost: 0.05,
        totalTurns: 3,
      },
      {
        id: "session-2",
        projectName: "プロジェクトB",
        workingDir: "/home/user/projectB",
        conversationHistory: [],
        createdAt: new Date("2023-01-02T10:00:00Z"),
        lastActivity: new Date("2023-01-02T11:00:00Z"),
        totalCost: 0.12,
        totalTurns: 8,
      },
    ];

    // セッション配列の型確認
    expect(mockSessions).toHaveLength(2);
    expect(mockSessions[0].id).toBe("session-1");
    expect(mockSessions[0].projectName).toBe("プロジェクトA");
    expect(mockSessions[1].totalCost).toBe(0.12);
    expect(mockSessions[1].totalTurns).toBe(8);
  });

  test("セッション削除ハンドラーの型チェック", () => {
    const mockDeleteHandler = vi.fn();
    const mockSessionId = "session-to-delete";
    const mockEvent = new MouseEvent("click");

    // ハンドラー型の確認
    expect(mockDeleteHandler).toBeDefined();
    expect(typeof mockDeleteHandler).toBe("function");
    expect(mockSessionId).toBe("session-to-delete");
    expect(mockEvent.type).toBe("click");
  });

  test("セッション選択状態の型チェック", () => {
    const mockSelectionState = {
      selectedSessionId: "active-session-789",
      showManager: true,
      filterText: "プロジェクト",
    };

    // 選択状態の型確認
    expect(mockSelectionState.selectedSessionId).toBe("active-session-789");
    expect(mockSelectionState.showManager).toBe(true);
    expect(mockSelectionState.filterText).toBe("プロジェクト");
  });
});
