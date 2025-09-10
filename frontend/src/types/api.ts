// Re-export specific generated types
export type {
  ClaudeQueryRequest,
  ClaudeQueryResponse,
  ClaudeQueryResponseUsage,
  HealthResponse
} from '../generated';

// Re-export generated values and classes
export {
  ClaudeQueryRequestOutputFormatEnum,
  Configuration,
  ClaudeApi,
  HealthApi
} from '../generated';

// Extended ApiError interface for frontend error handling
export interface ApiError extends Error {
  status?: number;
  response?: any;
}

// Frontend-specific types for session management
export interface ConversationTurn {
  id: string;
  prompt: string;
  response: string;
  timestamp: Date;
  duration_ms: number;
  cost_usd: number;
  usage: {
    input_tokens?: number;
    output_tokens?: number;
  };
  error?: string;
}

export interface Session {
  id: string;
  title?: string;  // Changed from projectName to title
  workingDir: string;
  conversationHistory: ConversationTurn[];
  createdAt: Date;
  lastActivity: Date;
  totalCost: number;
  totalTurns: number;
}