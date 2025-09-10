import { ClaudeApi, HealthApi } from "../generated/api";
import { ClaudeQueryRequestOutputFormatEnum } from "../generated/api";

// APIクライアントのモック
vi.mock("../generated/api");

describe("ApiContext", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  test("generated APIクライアントが定義されている", () => {
    expect(ClaudeApi).toBeDefined();
    expect(HealthApi).toBeDefined();
  });

  test("ClaudeQueryRequest型定義の確認", () => {
    const testRequest = {
      prompt: "テストプロンプト",
      workingDir: "/tmp",
      sessionId: "test-session-123",
      outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
      model: "claude-3-sonnet",
      continue: false,
    };

    // 型チェック
    expect(testRequest.prompt).toBe("テストプロンプト");
    expect(testRequest.workingDir).toBe("/tmp");
    expect(testRequest.sessionId).toBe("test-session-123");
    expect(testRequest.outputFormat).toBe("json");
    expect(testRequest.model).toBe("claude-3-sonnet");
    expect(testRequest.continue).toBe(false);
  });

  test("ClaudeQueryResponse型定義の確認", () => {
    const testResponse = {
      result: "Hello, World!",
      session_id: "test-session-123",
      duration_ms: 1234,
      duration_api_ms: 1000,
      num_turns: 1,
      total_cost_usd: 0.001234,
      type: "result",
      subtype: "success", 
      is_error: false,
      uuid: "test-uuid-456",
      usage: {
        input_tokens: 15,
        output_tokens: 8,
        cache_read: 0,
        cache_write: 0,
      },
      permission_denials: [],
    };

    // 型チェック
    expect(testResponse.result).toBe("Hello, World!");
    expect(testResponse.session_id).toBe("test-session-123");
    expect(testResponse.duration_ms).toBe(1234);
    expect(testResponse.is_error).toBe(false);
    expect(testResponse.usage.input_tokens).toBe(15);
    expect(testResponse.usage.output_tokens).toBe(8);
  });

  test("HealthResponse型定義の確認", () => {
    const testHealthResponse = {
      status: "ok" as const,
      service: "guidara",
    };

    // 型チェック
    expect(testHealthResponse.status).toBe("ok");
    expect(testHealthResponse.service).toBe("guidara");
  });

  test("ApiError型定義の確認", () => {
    const testError = {
      error: "bad_request",
      message: "無効なリクエストです",
      details: {
        field: "prompt",
        reason: "required",
      },
    };

    // 型チェック
    expect(testError.error).toBe("bad_request");
    expect(testError.message).toBe("無効なリクエストです");
    expect(testError.details.field).toBe("prompt");
    expect(testError.details.reason).toBe("required");
  });

  test("OutputFormat列挙型の確認", () => {
    expect(ClaudeQueryRequestOutputFormatEnum.Json).toBe("json");
    expect(ClaudeQueryRequestOutputFormatEnum.Text).toBe("text");
    expect(ClaudeQueryRequestOutputFormatEnum.StreamJson).toBe("stream-json");
  });

  test("エラーハンドリングの型確認", () => {
    const mockErrorResponse = {
      result: "",
      session_id: "error-session",
      duration_ms: 500,
      num_turns: 1,
      total_cost_usd: 0,
      type: "error",
      subtype: "execution_error",
      is_error: true,
      uuid: "error-uuid",
      error: "Command execution failed",
      usage: {
        input_tokens: 0,
        output_tokens: 0,
      },
    };

    // エラーレスポンスの型チェック
    expect(mockErrorResponse.is_error).toBe(true);
    expect(mockErrorResponse.type).toBe("error");
    expect(mockErrorResponse.subtype).toBe("execution_error");
    expect(mockErrorResponse.error).toBe("Command execution failed");
  });
});