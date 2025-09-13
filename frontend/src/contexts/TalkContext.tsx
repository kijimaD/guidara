import React, {
  createContext,
  useContext,
  useState,
  useCallback,
  useEffect,
} from "react";
import type { Talk, ConversationTurn } from "../types/api";
import { useApi } from "./ApiContext";
import type {
  TalkResponse,
  CreateTalkRequest,
  UpdateTalkTitleRequest,
  UpdateTalkAllowDangerousRequest,
} from "../generated";

interface TalkContextType {
  talks: Talk[];
  currentTalk: Talk | undefined;
  loadingTalks: Set<string>;
  createTalk: (title?: string, workingDir?: string) => Promise<Talk>;
  getTalk: (talkId: string) => Talk | undefined;
  loadTalkFromBackend: (talkId: string) => Promise<Talk | undefined>;
  updateTalk: (talkId: string, updates: Partial<Talk>) => void;
  updateTalkTitle: (talkId: string, title: string) => Promise<void>;
  updateTalkAllowDangerous: (
    talkId: string,
    allowDangerous: boolean,
  ) => Promise<void>;
  deleteTalk: (talkId: string) => Promise<void>;
  addConversationTurn: (talkId: string, turn: ConversationTurn) => void;
  setCurrentTalkId: (talkId: string | undefined) => void;
  setTalkLoading: (talkId: string, isLoading: boolean) => void;
  isTalkLoading: (talkId: string) => boolean;
  loadTalksFromBackend: () => Promise<void>;
  // Draft message management
  getDraftMessage: (talkId: string) => string;
  setDraftMessage: (talkId: string, message: string) => void;
  clearDraftMessage: (talkId: string) => void;
}

const TalkContext = createContext<TalkContextType | undefined>(undefined);

export const useTalk = (): TalkContextType => {
  const context = useContext(TalkContext);
  if (!context) {
    throw new Error("useTalk must be used within a TalkProvider");
  }
  return context;
};

interface TalkProviderProps {
  children: React.ReactNode;
}

export const TalkProvider: React.FC<TalkProviderProps> = ({
  children,
}) => {
  const [talks, setTalks] = useState<Talk[]>([]);
  const [currentTalkId, setCurrentTalkIdState] = useState<
    string | undefined
  >(() => {
    // Restore from localStorage on page load
    const savedTalkId = localStorage.getItem('guidara-current-talk');
    return savedTalkId || undefined;
  });
  const [loadingTalks, setLoadingTalks] = useState<Set<string>>(
    new Set(),
  );
  const [draftMessages, setDraftMessages] = useState<Map<string, string>>(
    new Map(),
  );
  const api = useApi();

  const convertTalkResponseToTalk = (
    talkResponse: TalkResponse,
  ): Talk => {
    return {
      id: talkResponse.id,
      title: talkResponse.projectName,
      workingDir: talkResponse.workingDir || "/tmp",
      conversationHistory: [],
      createdAt: new Date(talkResponse.createdAt),
      lastActivity: new Date(
        talkResponse.lastActivity || talkResponse.createdAt,
      ),
      totalTurns: talkResponse.totalTurns || 0,
      allowDangerous: talkResponse.allowDangerous || false,
    };
  };

  const createTalk = useCallback(
    async (title?: string, workingDir = "/tmp"): Promise<Talk> => {
      try {
        const request: CreateTalkRequest = {
          projectName: title,
          workingDir,
        };
        const talkResponse = await api.createTalk(request);
        const talk = convertTalkResponseToTalk(talkResponse);
        setTalks((prev) => [...prev, talk]);
        return talk;
      } catch (error) {
        console.error("Failed to create talk:", error);
        throw error;
      }
    },
    [api],
  );

  const getTalk = useCallback(
    (talkId: string): Talk | undefined => {
      return talks.find((talk) => talk.id === talkId);
    },
    [talks],
  );

  const loadTalkFromBackend = useCallback(
    async (talkId: string): Promise<Talk | undefined> => {
      try {
        const talkResponse = await api.getTalk(talkId);

        // Convert the TalkDetailResponse to our Talk format
        const talk: Talk = {
          id: talkResponse.id,
          title: talkResponse.title,
          workingDir: talkResponse.workingDir || "/tmp",
          conversationHistory:
            talkResponse.conversationHistory?.map((turn) => ({
              id: turn.id,
              prompt: turn.prompt,
              response: turn.response,
              timestamp: new Date(turn.timestamp),
              durationMs: turn.durationMs,
              usage: {
                input_tokens: turn.usage?.inputTokens,
                output_tokens: turn.usage?.outputTokens,
              },
              error: turn.error,
            })) || [],
          createdAt: new Date(talkResponse.createdAt),
          lastActivity: new Date(
            talkResponse.lastActivity || talkResponse.createdAt,
          ),
          totalTurns: talkResponse.totalTurns || 0,
          allowDangerous: talkResponse.allowDangerous || false,
          claudeCodeSessionId: talkResponse.claudeCodeSessionId,
        };

        // Update the local talks state with the loaded talk
        setTalks((prev) => {
          const existingIndex = prev.findIndex((t) => t.id === talkId);
          if (existingIndex >= 0) {
            const updated = [...prev];
            updated[existingIndex] = talk;
            return updated;
          } else {
            return [...prev, talk];
          }
        });

        return talk;
      } catch (error) {
        console.error("Failed to load talk from backend:", talkId, error);
        return undefined;
      }
    },
    [api],
  );

  const updateTalk = useCallback(
    (talkId: string, updates: Partial<Talk>): void => {
      console.log(
        "updateTalk called for talkId:",
        talkId,
        "with updates:",
        updates,
      );
      setTalks((prev) => {
        const updatedTalks = prev.map((talk) =>
          talk.id === talkId
            ? { ...talk, ...updates, lastActivity: new Date() }
            : talk,
        );
        console.log("Talks updated:", updatedTalks);
        return updatedTalks;
      });
    },
    [],
  );

  const updateTalkTitle = useCallback(
    async (talkId: string, title: string): Promise<void> => {
      try {
        const trimmedTitle = title.trim() || undefined;
        const request: UpdateTalkTitleRequest = {
          title: trimmedTitle || "",
        };
        const talkResponse = await api.updateTalkTitle(
          talkId,
          request,
        );
        const updatedTalk = convertTalkResponseToTalk(talkResponse);
        setTalks((prev) =>
          prev.map((talk) =>
            talk.id === talkId ? updatedTalk : talk,
          ),
        );
      } catch (error) {
        console.error("Failed to update talk title:", error);
        throw error;
      }
    },
    [api],
  );

  const updateTalkAllowDangerous = useCallback(
    async (talkId: string, allowDangerous: boolean): Promise<void> => {
      try {
        const request: UpdateTalkAllowDangerousRequest = {
          allowDangerous,
        };
        await api.updateTalkAllowDangerous(talkId, request);

        // Update only the allowDangerous field in local state after successful backend update
        // Preserve other data like conversation history
        setTalks((prev) =>
          prev.map((talk) =>
            talk.id === talkId
              ? { ...talk, allowDangerous, lastActivity: new Date() }
              : talk,
          ),
        );
      } catch (error) {
        console.error("Failed to update talk allow dangerous:", error);
        throw error;
      }
    },
    [api],
  );

  const deleteTalk = useCallback(
    async (talkId: string): Promise<void> => {
      try {
        await api.deleteTalk(talkId);
        setTalks((prev) =>
          prev.filter((talk) => talk.id !== talkId),
        );
        // Clean up draft messages
        setDraftMessages((prev) => {
          const newMap = new Map(prev);
          newMap.delete(talkId);
          return newMap;
        });
        if (currentTalkId === talkId) {
          setCurrentTalkIdState(undefined);
        }
      } catch (error) {
        console.error("Failed to delete talk:", error);
        throw error;
      }
    },
    [api, currentTalkId],
  );

  const addConversationTurn = useCallback(
    (talkId: string, turn: ConversationTurn): void => {
      setTalks((prev) =>
        prev.map((talk) => {
          if (talk.id === talkId) {
            // Check if a turn with this ID already exists
            const existingTurnIndex = talk.conversationHistory.findIndex(
              (t) => t.id === turn.id,
            );

            let updatedHistory;
            let turnCountDifference = 0;

            if (existingTurnIndex >= 0) {
              // Merge with existing turn to preserve important fields like prompt
              const existingTurn =
                talk.conversationHistory[existingTurnIndex];
              updatedHistory = [...talk.conversationHistory];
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
              updatedHistory = [...talk.conversationHistory, turn];
              turnCountDifference = 1;
            }

            const updatedTalk = {
              ...talk,
              conversationHistory: updatedHistory,
              lastActivity: new Date(),
              totalTurns: talk.totalTurns + turnCountDifference,
            };

            return updatedTalk;
          }
          return talk;
        }),
      );
    },
    [],
  );

  const setCurrentTalkId = useCallback(
    (talkId: string | undefined): void => {
      setCurrentTalkIdState(talkId);
      // Save to localStorage
      if (talkId) {
        localStorage.setItem('guidara-current-talk', talkId);
      } else {
        localStorage.removeItem('guidara-current-talk');
      }
    },
    [],
  );

  const loadTalksFromBackend = useCallback(async (): Promise<void> => {
    try {
      const talkListResponse = await api.listTalks();
      const loadedTalks = talkListResponse.talks?.map((metadata) => ({
        id: metadata.id,
        title: metadata.title,
        workingDir: metadata.workingDir,
        conversationHistory: [],
        createdAt: new Date(metadata.createdAt),
        lastActivity: new Date(metadata.lastActivity),
        totalTurns: metadata.totalTurns,
        allowDangerous: false, // Will be loaded when talk is accessed
        claudeCodeSessionId: metadata.claudeCodeSessionId,
      })) || [];
      setTalks(loadedTalks);
    } catch (error) {
      console.error("Failed to load talks from backend:", error);
    }
  }, [api]);

  // Load talks from backend on mount
  useEffect(() => {
    loadTalksFromBackend();
  }, [loadTalksFromBackend]);

  // Clear saved talk ID if it no longer exists
  useEffect(() => {
    if (currentTalkId && talks.length > 0) {
      const talkExists = talks.some(talk => talk.id === currentTalkId);
      if (!talkExists) {
        localStorage.removeItem('guidara-current-talk');
        setCurrentTalkIdState(undefined);
      }
    }
  }, [currentTalkId, talks]);

  const currentTalk = currentTalkId
    ? getTalk(currentTalkId)
    : undefined;

  const setTalkLoading = useCallback(
    (talkId: string, isLoading: boolean): void => {
      setLoadingTalks((prev) => {
        const newSet = new Set(prev);
        if (isLoading) {
          newSet.add(talkId);
        } else {
          newSet.delete(talkId);
        }
        return newSet;
      });
    },
    [],
  );

  const isTalkLoading = useCallback(
    (talkId: string): boolean => {
      return loadingTalks.has(talkId);
    },
    [loadingTalks],
  );

  // Draft message management functions
  const getDraftMessage = useCallback(
    (talkId: string): string => {
      return draftMessages.get(talkId) || "";
    },
    [draftMessages],
  );

  const setDraftMessage = useCallback(
    (talkId: string, message: string): void => {
      setDraftMessages((prev) => {
        const newMap = new Map(prev);
        if (message.trim() === "") {
          newMap.delete(talkId);
        } else {
          newMap.set(talkId, message);
        }
        return newMap;
      });
    },
    [],
  );

  const clearDraftMessage = useCallback((talkId: string): void => {
    setDraftMessages((prev) => {
      const newMap = new Map(prev);
      newMap.delete(talkId);
      return newMap;
    });
  }, []);

  const value: TalkContextType = {
    talks,
    currentTalk,
    loadingTalks,
    createTalk,
    getTalk,
    loadTalkFromBackend,
    updateTalk,
    updateTalkTitle,
    updateTalkAllowDangerous,
    deleteTalk,
    addConversationTurn,
    setCurrentTalkId,
    setTalkLoading,
    isTalkLoading,
    loadTalksFromBackend,
    getDraftMessage,
    setDraftMessage,
    clearDraftMessage,
  };

  return (
    <TalkContext.Provider value={value}>{children}</TalkContext.Provider>
  );
};