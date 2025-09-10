import React, { createContext, useContext, useCallback } from 'react';
import { Configuration, ClaudeApi, HealthApi, SessionsApi } from '../generated';
import type { 
  ClaudeQueryRequest, 
  ClaudeQueryResponse, 
  HealthResponse,
  CreateSessionRequest,
  SessionResponse,
  UpdateSessionTitleRequest
} from '../generated';
import type { ApiError } from '../types/api';

interface ApiContextType {
  claudeQuery: (request: ClaudeQueryRequest) => Promise<ClaudeQueryResponse>;
  healthCheck: () => Promise<HealthResponse>;
  createSession: (request: CreateSessionRequest) => Promise<SessionResponse>;
  updateSessionTitle: (sessionId: string, request: UpdateSessionTitleRequest) => Promise<SessionResponse>;
}

const ApiContext = createContext<ApiContextType | undefined>(undefined);

export const useApi = (): ApiContextType => {
  const context = useContext(ApiContext);
  if (!context) {
    throw new Error('useApi must be used within an ApiProvider');
  }
  return context;
};

interface ApiProviderProps {
  children: React.ReactNode;
  baseURL?: string;
}

export const ApiProvider: React.FC<ApiProviderProps> = ({ 
  children, 
  baseURL = 'http://localhost:8010' 
}) => {
  const configuration = new Configuration({
    basePath: baseURL,
  });

  const claudeApi = new ClaudeApi(configuration);
  const healthApi = new HealthApi(configuration);
  const sessionsApi = new SessionsApi(configuration);

  const claudeQuery = useCallback(async (request: ClaudeQueryRequest): Promise<ClaudeQueryResponse> => {
    try {
      const response = await claudeApi.claudeQuery(request);
      return response.data;
    } catch (error: any) {
      // Convert axios error to our ApiError type
      const apiError: ApiError = new Error(error.message || 'API request failed');
      apiError.status = error.response?.status;
      apiError.response = error.response?.data;
      throw apiError;
    }
  }, [claudeApi]);

  const healthCheck = useCallback(async (): Promise<HealthResponse> => {
    try {
      const response = await healthApi.healthCheck();
      return response.data;
    } catch (error: any) {
      const apiError: ApiError = new Error(error.message || 'Health check failed');
      apiError.status = error.response?.status;
      apiError.response = error.response?.data;
      throw apiError;
    }
  }, [healthApi]);

  const createSession = useCallback(async (request: CreateSessionRequest): Promise<SessionResponse> => {
    try {
      const response = await sessionsApi.createSession(request);
      return response.data;
    } catch (error: any) {
      const apiError: ApiError = new Error(error.message || 'Session creation failed');
      apiError.status = error.response?.status;
      apiError.response = error.response?.data;
      throw apiError;
    }
  }, [sessionsApi]);

  const updateSessionTitle = useCallback(async (sessionId: string, request: UpdateSessionTitleRequest): Promise<SessionResponse> => {
    try {
      const response = await sessionsApi.updateSessionTitle(sessionId, request);
      return response.data;
    } catch (error: any) {
      const apiError: ApiError = new Error(error.message || 'Session title update failed');
      apiError.status = error.response?.status;
      apiError.response = error.response?.data;
      throw apiError;
    }
  }, [sessionsApi]);

  const value: ApiContextType = {
    claudeQuery,
    healthCheck,
    createSession,
    updateSessionTitle,
  };

  return (
    <ApiContext.Provider value={value}>
      {children}
    </ApiContext.Provider>
  );
};