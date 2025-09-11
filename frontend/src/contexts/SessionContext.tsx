import React, {
  createContext,
  useContext,
  useState,
  useCallback,
  useEffect,
} from "react";
import type { Session, ConversationTurn } from "../types/api";
import { useApi } from "./ApiContext";
import type {
  SessionResponse,
  CreateSessionRequest,
  UpdateSessionTitleRequest,
  UpdateSessionAllowDangerousRequest,
} from "../generated";

interface SessionContextType {
  sessions: Session[];
  currentSession: Session | undefined;
  loadingSessions: Set<string>;
  createSession: (title?: string, workingDir?: string) => Promise<Session>;
  getSession: (sessionId: string) => Session | undefined;
  loadSessionFromBackend: (sessionId: string) => Promise<Session | undefined>;
  updateSession: (sessionId: string, updates: Partial<Session>) => void;
  updateSessionTitle: (sessionId: string, title: string) => Promise<void>;
  updateSessionAllowDangerous: (
    sessionId: string,
    allowDangerous: boolean,
  ) => Promise<void>;
  deleteSession: (sessionId: string) => Promise<void>;
  addConversationTurn: (sessionId: string, turn: ConversationTurn) => void;
  setCurrentSessionId: (sessionId: string | undefined) => void;
  setSessionLoading: (sessionId: string, isLoading: boolean) => void;
  isSessionLoading: (sessionId: string) => boolean;
  loadSessionsFromBackend: () => Promise<void>;
  // Draft message管理
  getDraftMessage: (sessionId: string) => string;
  setDraftMessage: (sessionId: string, message: string) => void;
  clearDraftMessage: (sessionId: string) => void;
}

const SessionContext = createContext<SessionContextType | undefined>(undefined);

export const useSession = (): SessionContextType => {
  const context = useContext(SessionContext);
  if (!context) {
    throw new Error("useSession must be used within a SessionProvider");
  }
  return context;
};

interface SessionProviderProps {
  children: React.ReactNode;
}

export const SessionProvider: React.FC<SessionProviderProps> = ({
  children,
}) => {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [currentSessionId, setCurrentSessionIdState] = useState<
    string | undefined
  >();
  const [loadingSessions, setLoadingSessions] = useState<Set<string>>(
    new Set(),
  );
  const [draftMessages, setDraftMessages] = useState<Map<string, string>>(
    new Map(),
  );
  const api = useApi();

  const convertSessionResponseToSession = (
    sessionResponse: SessionResponse,
  ): Session => {
    return {
      id: sessionResponse.id,
      title: sessionResponse.projectName,
      workingDir: sessionResponse.workingDir || "/tmp",
      conversationHistory: [],
      createdAt: new Date(sessionResponse.createdAt),
      lastActivity: new Date(
        sessionResponse.lastActivity || sessionResponse.createdAt,
      ),
      totalTurns: sessionResponse.totalTurns || 0,
      allowDangerous: sessionResponse.allowDangerous || false,
    };
  };

  const createSession = useCallback(
    async (title?: string, workingDir = "/tmp"): Promise<Session> => {
      try {
        const request: CreateSessionRequest = {
          projectName: title,
          workingDir,
        };
        const sessionResponse = await api.createSession(request);
        const session = convertSessionResponseToSession(sessionResponse);
        setSessions((prev) => [...prev, session]);
        return session;
      } catch (error) {
        console.error("Failed to create session:", error);
        throw error;
      }
    },
    [api],
  );

  const getSession = useCallback(
    (sessionId: string): Session | undefined => {
      return sessions.find((session) => session.id === sessionId);
    },
    [sessions],
  );

  const loadSessionFromBackend = useCallback(
    async (sessionId: string): Promise<Session | undefined> => {
      try {
        const sessionResponse = await api.getSession(sessionId);

        // Convert the SessionDetailResponse to our Session format
        const session: Session = {
          id: sessionResponse.id,
          title: sessionResponse.title,
          workingDir: sessionResponse.workingDir || "/tmp",
          conversationHistory:
            sessionResponse.conversationHistory?.map((turn) => ({
              id: turn.id,
              prompt: turn.prompt,
              response: turn.response,
              timestamp: new Date(turn.timestamp),
              duration_ms: turn.duration_ms,
              usage: turn.usage || {},
              error: turn.error,
            })) || [],
          createdAt: new Date(sessionResponse.createdAt),
          lastActivity: new Date(
            sessionResponse.lastActivity || sessionResponse.createdAt,
          ),
          totalTurns: sessionResponse.totalTurns || 0,
          allowDangerous: sessionResponse.allowDangerous || false,
        };

        // Update the local sessions state with the loaded session
        setSessions((prev) => {
          const existingIndex = prev.findIndex((s) => s.id === sessionId);
          if (existingIndex >= 0) {
            const updated = [...prev];
            updated[existingIndex] = session;
            return updated;
          } else {
            return [...prev, session];
          }
        });

        return session;
      } catch (error) {
        console.error("Failed to load session from backend:", sessionId, error);
        return undefined;
      }
    },
    [api],
  );

  const updateSession = useCallback(
    (sessionId: string, updates: Partial<Session>): void => {
      console.log(
        "updateSession called for sessionId:",
        sessionId,
        "with updates:",
        updates,
      );
      setSessions((prev) => {
        const updatedSessions = prev.map((session) =>
          session.id === sessionId
            ? { ...session, ...updates, lastActivity: new Date() }
            : session,
        );
        console.log("Sessions updated:", updatedSessions);
        return updatedSessions;
      });
    },
    [],
  );

  const updateSessionTitle = useCallback(
    async (sessionId: string, title: string): Promise<void> => {
      try {
        const trimmedTitle = title.trim() || undefined;
        const request: UpdateSessionTitleRequest = {
          title: trimmedTitle || "",
        };
        const sessionResponse = await api.updateSessionTitle(
          sessionId,
          request,
        );
        const updatedSession = convertSessionResponseToSession(sessionResponse);
        setSessions((prev) =>
          prev.map((session) =>
            session.id === sessionId ? updatedSession : session,
          ),
        );
      } catch (error) {
        console.error("Failed to update session title:", error);
        throw error;
      }
    },
    [api],
  );

  const updateSessionAllowDangerous = useCallback(
    async (sessionId: string, allowDangerous: boolean): Promise<void> => {
      try {
        const request: UpdateSessionAllowDangerousRequest = {
          allowDangerous,
        };
        await api.updateSessionAllowDangerous(sessionId, request);

        // バックエンドの更新が成功した場合のみ、ローカルステートの allowDangerous フィールドのみを更新
        // 会話履歴などの他のデータは保持する
        setSessions((prev) =>
          prev.map((session) =>
            session.id === sessionId
              ? { ...session, allowDangerous, lastActivity: new Date() }
              : session,
          ),
        );
      } catch (error) {
        console.error("Failed to update session allow dangerous:", error);
        throw error;
      }
    },
    [api],
  );

  const deleteSession = useCallback(
    async (sessionId: string): Promise<void> => {
      try {
        await api.deleteSession(sessionId);
        setSessions((prev) =>
          prev.filter((session) => session.id !== sessionId),
        );
        // 下書きメッセージもクリーンアップ
        setDraftMessages((prev) => {
          const newMap = new Map(prev);
          newMap.delete(sessionId);
          return newMap;
        });
        if (currentSessionId === sessionId) {
          setCurrentSessionIdState(undefined);
        }
      } catch (error) {
        console.error("Failed to delete session:", error);
        throw error;
      }
    },
    [api, currentSessionId],
  );

  const addConversationTurn = useCallback(
    (sessionId: string, turn: ConversationTurn): void => {
      setSessions((prev) =>
        prev.map((session) => {
          if (session.id === sessionId) {
            // Check if a turn with this ID already exists
            const existingTurnIndex = session.conversationHistory.findIndex(
              (t) => t.id === turn.id,
            );

            let updatedHistory;
            let turnCountDifference = 0;

            if (existingTurnIndex >= 0) {
              // Merge with existing turn to preserve important fields like prompt
              const existingTurn =
                session.conversationHistory[existingTurnIndex];
              updatedHistory = [...session.conversationHistory];
              updatedHistory[existingTurnIndex] = {
                ...existingTurn, // Keep existing data first
                ...turn, // Apply new data
                // Explicitly preserve prompt if it exists in the existing turn and is missing in new turn
                prompt: turn.prompt || existingTurn.prompt,
                // Preserve timestamp if it exists in the existing turn and is missing in new turn
                timestamp: existingTurn.timestamp || turn.timestamp,
              };

              turnCountDifference = 0; // No change in turn count
            } else {
              // Add new turn
              updatedHistory = [...session.conversationHistory, turn];
              turnCountDifference = 1;
            }

            const updatedSession = {
              ...session,
              conversationHistory: updatedHistory,
              lastActivity: new Date(),
              totalTurns: session.totalTurns + turnCountDifference,
            };

            return updatedSession;
          }
          return session;
        }),
      );
    },
    [],
  );

  const setCurrentSessionId = useCallback(
    (sessionId: string | undefined): void => {
      setCurrentSessionIdState(sessionId);
    },
    [],
  );

  const loadSessionsFromBackend = useCallback(async (): Promise<void> => {
    try {
      const sessionListResponse = await api.listSessions();
      const loadedSessions = sessionListResponse.sessions.map((metadata) => ({
        id: metadata.id,
        title: metadata.title,
        workingDir: metadata.workingDir,
        conversationHistory: [],
        createdAt: new Date(metadata.createdAt),
        lastActivity: new Date(metadata.lastActivity),
        totalTurns: metadata.totalTurns,
        allowDangerous: false, // Will be loaded when session is accessed
      }));
      setSessions(loadedSessions);
    } catch (error) {
      console.error("Failed to load sessions from backend:", error);
    }
  }, [api]);

  // Load sessions from backend on mount
  useEffect(() => {
    loadSessionsFromBackend();
  }, [loadSessionsFromBackend]);

  const currentSession = currentSessionId
    ? getSession(currentSessionId)
    : undefined;

  const setSessionLoading = useCallback(
    (sessionId: string, isLoading: boolean): void => {
      setLoadingSessions((prev) => {
        const newSet = new Set(prev);
        if (isLoading) {
          newSet.add(sessionId);
        } else {
          newSet.delete(sessionId);
        }
        return newSet;
      });
    },
    [],
  );

  const isSessionLoading = useCallback(
    (sessionId: string): boolean => {
      return loadingSessions.has(sessionId);
    },
    [loadingSessions],
  );

  // Draft message管理関数
  const getDraftMessage = useCallback(
    (sessionId: string): string => {
      return draftMessages.get(sessionId) || "";
    },
    [draftMessages],
  );

  const setDraftMessage = useCallback(
    (sessionId: string, message: string): void => {
      setDraftMessages((prev) => {
        const newMap = new Map(prev);
        if (message.trim() === "") {
          newMap.delete(sessionId);
        } else {
          newMap.set(sessionId, message);
        }
        return newMap;
      });
    },
    [],
  );

  const clearDraftMessage = useCallback((sessionId: string): void => {
    setDraftMessages((prev) => {
      const newMap = new Map(prev);
      newMap.delete(sessionId);
      return newMap;
    });
  }, []);

  const value: SessionContextType = {
    sessions,
    currentSession,
    loadingSessions,
    createSession,
    getSession,
    loadSessionFromBackend,
    updateSession,
    updateSessionTitle,
    updateSessionAllowDangerous,
    deleteSession,
    addConversationTurn,
    setCurrentSessionId,
    setSessionLoading,
    isSessionLoading,
    loadSessionsFromBackend,
    getDraftMessage,
    setDraftMessage,
    clearDraftMessage,
  };

  return (
    <SessionContext.Provider value={value}>{children}</SessionContext.Provider>
  );
};
