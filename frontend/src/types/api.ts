// Re-export specific generated types
export type {
  ClaudeQueryRequest,
  ClaudeQueryResponse,
  TokenUsage,
  HealthResponse,
  CreateTalkRequest,
  TalkResponse,
  TalkListResponse,
  TalkDetailResponse,
  TalkMetadata,
  UpdateTalkTitleRequest,
  UpdateTalkAllowDangerousRequest,
} from "../generated";

// Re-export generated values and classes
export {
  OutputFormat,
  Configuration,
  ClaudeApi,
  HealthApi,
  TalksApi,
} from "../generated";

// Extended ApiError interface for frontend error handling
export interface ApiError extends Error {
  status?: number;
  response?: any;
}

// Frontend-specific types for talk management
export interface ConversationTurn {
  id: string;
  prompt: string;
  response: string;
  timestamp: Date;
  durationMs: number;
  usage: {
    input_tokens?: number;
    output_tokens?: number;
  };
  error?: string;
}

export interface Talk {
  id: string;
  title?: string; // Changed from projectName to title
  workingDir: string;
  conversationHistory: ConversationTurn[];
  createdAt: Date;
  lastActivity: Date;
  totalTurns: number;
  allowDangerous: boolean;
  claudeCodeSessionId?: string; // Claude Code session ID for session continuity
}

// Directory listing types
export interface DirectoryEntry {
  name: string;
  path: string;
  isDir: boolean;
  modified: string;
}

export interface DirectoryListResponse {
  baseDirectory: string;
  currentPath: string;
  directories: DirectoryEntry[];
  error?: string;
}
