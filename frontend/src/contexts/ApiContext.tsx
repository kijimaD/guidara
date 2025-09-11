import React, { createContext, useContext, useCallback } from "react";
import { Configuration, ClaudeApi, HealthApi, SessionsApi } from "../generated";
import type {
  ClaudeQueryRequest,
  ClaudeQueryResponse,
  HealthResponse,
  CreateSessionRequest,
  SessionResponse,
  SessionDetailResponse,
  UpdateSessionTitleRequest,
  UpdateSessionAllowDangerousRequest,
  AsyncJobResponse,
  JobStatusResponse,
  SessionListResponse,
} from "../generated";
import type { ApiError, DirectoryListResponse } from "../types/api";

interface ApiContextType {
  claudeQueryAsync: (request: ClaudeQueryRequest) => Promise<AsyncJobResponse>;
  claudeJobStatus: (jobId: string) => Promise<JobStatusResponse>;
  claudeJobResult: (jobId: string) => Promise<ClaudeQueryResponse>;
  healthCheck: () => Promise<HealthResponse>;
  createSession: (request: CreateSessionRequest) => Promise<SessionResponse>;
  updateSessionTitle: (
    sessionId: string,
    request: UpdateSessionTitleRequest,
  ) => Promise<SessionResponse>;
  updateSessionAllowDangerous: (
    sessionId: string,
    request: UpdateSessionAllowDangerousRequest,
  ) => Promise<SessionResponse>;
  listSessions: () => Promise<SessionListResponse>;
  getSession: (sessionId: string) => Promise<SessionDetailResponse>;
  deleteSession: (sessionId: string) => Promise<void>;
  getDirectories: (path?: string) => Promise<DirectoryListResponse>;
}

const ApiContext = createContext<ApiContextType | undefined>(undefined);

export const useApi = (): ApiContextType => {
  const context = useContext(ApiContext);
  if (!context) {
    throw new Error("useApi must be used within an ApiProvider");
  }
  return context;
};

interface ApiProviderProps {
  children: React.ReactNode;
  baseURL?: string;
}

export const ApiProvider: React.FC<ApiProviderProps> = ({
  children,
  baseURL = "http://localhost:8010",
}) => {
  const configuration = new Configuration({
    basePath: baseURL,
  });

  const claudeApi = new ClaudeApi(configuration);
  const healthApi = new HealthApi(configuration);
  const sessionsApi = new SessionsApi(configuration);

  const claudeQueryAsync = useCallback(
    async (request: ClaudeQueryRequest): Promise<AsyncJobResponse> => {
      try {
        const response = await claudeApi.claudeQueryAsync(request);
        return response.data;
      } catch (error: any) {
        // Convert axios error to our ApiError type
        const apiError: ApiError = new Error(
          error.message || "Async query request failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [claudeApi],
  );

  const claudeJobStatus = useCallback(
    async (jobId: string): Promise<JobStatusResponse> => {
      try {
        const response = await claudeApi.claudeJobStatus(jobId);
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Job status request failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [claudeApi],
  );

  const claudeJobResult = useCallback(
    async (jobId: string): Promise<ClaudeQueryResponse> => {
      try {
        const response = await claudeApi.claudeJobResult(jobId);
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Job result request failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [claudeApi],
  );

  const healthCheck = useCallback(async (): Promise<HealthResponse> => {
    try {
      const response = await healthApi.healthCheck();
      return response.data;
    } catch (error: any) {
      const apiError: ApiError = new Error(
        error.message || "Health check failed",
      );
      apiError.status = error.response?.status;
      apiError.response = error.response?.data;
      throw apiError;
    }
  }, [healthApi]);

  const createSession = useCallback(
    async (request: CreateSessionRequest): Promise<SessionResponse> => {
      try {
        const response = await sessionsApi.createSession(request);
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Session creation failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [sessionsApi],
  );

  const updateSessionTitle = useCallback(
    async (
      sessionId: string,
      request: UpdateSessionTitleRequest,
    ): Promise<SessionResponse> => {
      try {
        const response = await sessionsApi.updateSessionTitle(
          sessionId,
          request,
        );
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Session title update failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [sessionsApi],
  );

  const updateSessionAllowDangerous = useCallback(
    async (
      sessionId: string,
      request: UpdateSessionAllowDangerousRequest,
    ): Promise<SessionResponse> => {
      try {
        const response = await sessionsApi.updateSessionAllowDangerous(
          sessionId,
          request,
        );
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Session allow dangerous update failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [sessionsApi],
  );

  const listSessions = useCallback(async (): Promise<SessionListResponse> => {
    try {
      const response = await sessionsApi.listSessions();
      return response.data;
    } catch (error: any) {
      const apiError: ApiError = new Error(
        error.message || "Failed to list sessions",
      );
      apiError.status = error.response?.status;
      apiError.response = error.response?.data;
      throw apiError;
    }
  }, [sessionsApi]);

  const getSession = useCallback(
    async (sessionId: string): Promise<SessionDetailResponse> => {
      try {
        const response = await sessionsApi.getSession(sessionId);
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Failed to get session",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [sessionsApi],
  );

  const deleteSession = useCallback(
    async (sessionId: string): Promise<void> => {
      try {
        await sessionsApi.deleteSession(sessionId);
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Failed to delete session",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [sessionsApi],
  );

  const getDirectories = useCallback(
    async (path?: string): Promise<DirectoryListResponse> => {
      try {
        const url = path
          ? `/api/directories?path=${encodeURIComponent(path)}`
          : "/api/directories";
        const response = await fetch(`${baseURL}${url}`);

        if (!response.ok) {
          const errorData = await response.json();
          throw new Error(errorData.error || "Failed to fetch directories");
        }

        return await response.json();
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Directory listing failed",
        );
        apiError.status = error.status;
        throw apiError;
      }
    },
    [baseURL],
  );

  const value: ApiContextType = {
    claudeQueryAsync,
    claudeJobStatus,
    claudeJobResult,
    healthCheck,
    createSession,
    updateSessionTitle,
    updateSessionAllowDangerous,
    listSessions,
    getSession,
    deleteSession,
    getDirectories,
  };

  return <ApiContext.Provider value={value}>{children}</ApiContext.Provider>;
};
