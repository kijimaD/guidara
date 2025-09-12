import React, { createContext, useContext, useCallback } from "react";
import { ClaudeApi, HealthApi, TalksApi } from "../generated";
import type {
  ClaudeQueryRequest,
  ClaudeQueryResponse,
  HealthResponse,
  CreateTalkRequest,
  TalkResponse,
  TalkDetailResponse,
  UpdateTalkTitleRequest,
  UpdateTalkAllowDangerousRequest,
  AsyncJobResponse,
  JobStatusResponse,
  TalkListResponse,
} from "../generated";
import type { ApiError, DirectoryListResponse } from "../types/api";
import { API_CONFIG } from "../config/api";

interface ApiContextType {
  claudeQueryAsync: (request: ClaudeQueryRequest) => Promise<AsyncJobResponse>;
  claudeJobStatus: (jobId: string) => Promise<JobStatusResponse>;
  claudeJobResult: (jobId: string) => Promise<ClaudeQueryResponse>;
  healthCheck: () => Promise<HealthResponse>;
  createTalk: (request: CreateTalkRequest) => Promise<TalkResponse>;
  updateTalkTitle: (
    talkId: string,
    request: UpdateTalkTitleRequest,
  ) => Promise<TalkResponse>;
  updateTalkAllowDangerous: (
    talkId: string,
    request: UpdateTalkAllowDangerousRequest,
  ) => Promise<TalkResponse>;
  listTalks: () => Promise<TalkListResponse>;
  getTalk: (talkId: string) => Promise<TalkDetailResponse>;
  deleteTalk: (talkId: string) => Promise<void>;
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
}

export const ApiProvider: React.FC<ApiProviderProps> = ({
  children,
}) => {
  const claudeApi = new ClaudeApi(API_CONFIG);
  const healthApi = new HealthApi(API_CONFIG);
  const talksApi = new TalksApi(API_CONFIG);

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

  const createTalk = useCallback(
    async (request: CreateTalkRequest): Promise<TalkResponse> => {
      try {
        const response = await talksApi.createTalk(request);
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Talk creation failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [talksApi],
  );

  const updateTalkTitle = useCallback(
    async (
      talkId: string,
      request: UpdateTalkTitleRequest,
    ): Promise<TalkResponse> => {
      try {
        const response = await talksApi.updateTalkTitle(
          talkId,
          request,
        );
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Talk title update failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [talksApi],
  );

  const updateTalkAllowDangerous = useCallback(
    async (
      talkId: string,
      request: UpdateTalkAllowDangerousRequest,
    ): Promise<TalkResponse> => {
      try {
        const response = await talksApi.updateTalkAllowDangerous(
          talkId,
          request,
        );
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Talk allow dangerous update failed",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [talksApi],
  );

  const listTalks = useCallback(async (): Promise<TalkListResponse> => {
    try {
      const response = await talksApi.listTalks();
      return response.data;
    } catch (error: any) {
      const apiError: ApiError = new Error(
        error.message || "Failed to list talks",
      );
      apiError.status = error.response?.status;
      apiError.response = error.response?.data;
      throw apiError;
    }
  }, [talksApi]);

  const getTalk = useCallback(
    async (talkId: string): Promise<TalkDetailResponse> => {
      try {
        const response = await talksApi.getTalk(talkId);
        return response.data;
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Failed to get talk",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [talksApi],
  );

  const deleteTalk = useCallback(
    async (talkId: string): Promise<void> => {
      try {
        await talksApi.deleteTalk(talkId);
      } catch (error: any) {
        const apiError: ApiError = new Error(
          error.message || "Failed to delete talk",
        );
        apiError.status = error.response?.status;
        apiError.response = error.response?.data;
        throw apiError;
      }
    },
    [talksApi],
  );

  const getDirectories = useCallback(
    async (path?: string): Promise<DirectoryListResponse> => {
      try {
        const url = path
          ? `/api/directories?path=${encodeURIComponent(path)}`
          : "/api/directories";
        const response = await fetch(url); // 相対パスを使用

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
    [],
  );

  const value: ApiContextType = {
    claudeQueryAsync,
    claudeJobStatus,
    claudeJobResult,
    healthCheck,
    createTalk,
    updateTalkTitle,
    updateTalkAllowDangerous,
    listTalks,
    getTalk,
    deleteTalk,
    getDirectories,
  };

  return <ApiContext.Provider value={value}>{children}</ApiContext.Provider>;
};
