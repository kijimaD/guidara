import React, { createContext, useContext, useState, useCallback, useEffect } from 'react';
import type { Session, ConversationTurn } from '../types/api';
import { useApi } from './ApiContext';
import type { SessionResponse, CreateSessionRequest, UpdateSessionTitleRequest, UpdateSessionAllowDangerousRequest } from '../generated';

interface SessionContextType {
  sessions: Session[];
  currentSession: Session | undefined;
  loadingSessions: Set<string>;
  createSession: (title?: string, workingDir?: string) => Promise<Session>;
  getSession: (sessionId: string) => Session | undefined;
  updateSession: (sessionId: string, updates: Partial<Session>) => void;
  updateSessionTitle: (sessionId: string, title: string) => Promise<void>;
  updateSessionAllowDangerous: (sessionId: string, allowDangerous: boolean) => Promise<void>;
  deleteSession: (sessionId: string) => Promise<void>;
  addConversationTurn: (sessionId: string, turn: ConversationTurn) => void;
  setCurrentSessionId: (sessionId: string | undefined) => void;
  setSessionLoading: (sessionId: string, isLoading: boolean) => void;
  isSessionLoading: (sessionId: string) => boolean;
  loadSessionsFromBackend: () => Promise<void>;
}

const SessionContext = createContext<SessionContextType | undefined>(undefined);

export const useSession = (): SessionContextType => {
  const context = useContext(SessionContext);
  if (!context) {
    throw new Error('useSession must be used within a SessionProvider');
  }
  return context;
};

interface SessionProviderProps {
  children: React.ReactNode;
}

export const SessionProvider: React.FC<SessionProviderProps> = ({ children }) => {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [currentSessionId, setCurrentSessionIdState] = useState<string | undefined>();
  const [loadingSessions, setLoadingSessions] = useState<Set<string>>(new Set());
  const api = useApi();



  const convertSessionResponseToSession = (sessionResponse: SessionResponse): Session => {
    return {
      id: sessionResponse.id,
      title: sessionResponse.projectName,
      workingDir: sessionResponse.workingDir || '/tmp',
      conversationHistory: [],
      createdAt: new Date(sessionResponse.createdAt),
      lastActivity: new Date(sessionResponse.lastActivity || sessionResponse.createdAt),
      totalTurns: sessionResponse.totalTurns || 0,
      allowDangerous: sessionResponse.allowDangerous || false,
    };
  };

  const createSession = useCallback(async (title?: string, workingDir = '/tmp'): Promise<Session> => {
    try {
      const request: CreateSessionRequest = {
        projectName: title,
        workingDir,
      };
      const sessionResponse = await api.createSession(request);
      const session = convertSessionResponseToSession(sessionResponse);
      setSessions(prev => [...prev, session]);
      return session;
    } catch (error) {
      console.error('Failed to create session:', error);
      throw error;
    }
  }, [api]);

  const getSession = useCallback((sessionId: string): Session | undefined => {
    return sessions.find(session => session.id === sessionId);
  }, [sessions]);

  const updateSession = useCallback((sessionId: string, updates: Partial<Session>): void => {
    console.log('updateSession called for sessionId:', sessionId, 'with updates:', updates);
    setSessions(prev => {
      const updatedSessions = prev.map(session => 
        session.id === sessionId 
          ? { ...session, ...updates, lastActivity: new Date() }
          : session
      );
      console.log('Sessions updated:', updatedSessions);
      return updatedSessions;
    });
  }, []);

  const updateSessionTitle = useCallback(async (sessionId: string, title: string): Promise<void> => {
    try {
      const trimmedTitle = title.trim() || undefined;
      const request: UpdateSessionTitleRequest = {
        title: trimmedTitle || '',
      };
      const sessionResponse = await api.updateSessionTitle(sessionId, request);
      const updatedSession = convertSessionResponseToSession(sessionResponse);
      setSessions(prev => 
        prev.map(session => 
          session.id === sessionId ? updatedSession : session
        )
      );
    } catch (error) {
      console.error('Failed to update session title:', error);
      throw error;
    }
  }, [api]);

  const updateSessionAllowDangerous = useCallback(async (sessionId: string, allowDangerous: boolean): Promise<void> => {
    try {
      const request: UpdateSessionAllowDangerousRequest = {
        allowDangerous,
      };
      const sessionResponse = await api.updateSessionAllowDangerous(sessionId, request);
      const updatedSession = convertSessionResponseToSession(sessionResponse);
      setSessions(prev => 
        prev.map(session => 
          session.id === sessionId ? updatedSession : session
        )
      );
    } catch (error) {
      console.error('Failed to update session allow dangerous:', error);
      throw error;
    }
  }, [api]);

  const deleteSession = useCallback(async (sessionId: string): Promise<void> => {
    try {
      await api.deleteSession(sessionId);
      setSessions(prev => prev.filter(session => session.id !== sessionId));
      if (currentSessionId === sessionId) {
        setCurrentSessionIdState(undefined);
      }
    } catch (error) {
      console.error('Failed to delete session:', error);
      throw error;
    }
  }, [api, currentSessionId]);

  const addConversationTurn = useCallback((sessionId: string, turn: ConversationTurn): void => {
    setSessions(prev => 
      prev.map(session => {
        if (session.id === sessionId) {
          // Check if a turn with this ID already exists
          const existingTurnIndex = session.conversationHistory.findIndex(t => t.id === turn.id);
          
          let updatedHistory;
          let turnCountDifference = 0;
          
          if (existingTurnIndex >= 0) {
            // Replace existing turn
            updatedHistory = [...session.conversationHistory];
            updatedHistory[existingTurnIndex] = turn;
            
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
      })
    );
  }, []);

  const setCurrentSessionId = useCallback((sessionId: string | undefined): void => {
    setCurrentSessionIdState(sessionId);
  }, []);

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
        allowDangerous: false, // Default value for sessions loaded from metadata
      }));
      setSessions(loadedSessions);
    } catch (error) {
      console.error('Failed to load sessions from backend:', error);
    }
  }, [api]);

  // Load sessions from backend on mount
  useEffect(() => {
    loadSessionsFromBackend();
  }, [loadSessionsFromBackend]);

  const currentSession = currentSessionId ? getSession(currentSessionId) : undefined;

  const setSessionLoading = useCallback((sessionId: string, isLoading: boolean): void => {
    setLoadingSessions(prev => {
      const newSet = new Set(prev);
      if (isLoading) {
        newSet.add(sessionId);
      } else {
        newSet.delete(sessionId);
      }
      return newSet;
    });
  }, []);

  const isSessionLoading = useCallback((sessionId: string): boolean => {
    return loadingSessions.has(sessionId);
  }, [loadingSessions]);

  const value: SessionContextType = {
    sessions,
    currentSession,
    loadingSessions,
    createSession,
    getSession,
    updateSession,
    updateSessionTitle,
    updateSessionAllowDangerous,
    deleteSession,
    addConversationTurn,
    setCurrentSessionId,
    setSessionLoading,
    isSessionLoading,
    loadSessionsFromBackend,
  };

  return (
    <SessionContext.Provider value={value}>
      {children}
    </SessionContext.Provider>
  );
};