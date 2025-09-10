// Extended types for the frontend application
export interface ApiError extends Error {
  status?: number;
  response?: any;
}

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
  projectName?: string;
  workingDir: string;
  conversationHistory: ConversationTurn[];
  createdAt: Date;
  lastActivity: Date;
  totalCost: number;
  totalTurns: number;
}

// Re-export generated types
export * from '../generated';