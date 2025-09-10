import React, { createContext, useContext, useState, useCallback, useEffect } from 'react';
import type { Session, ConversationTurn } from '../types/api';

interface SessionContextType {
  sessions: Session[];
  currentSession: Session | undefined;
  createSession: (title?: string, workingDir?: string) => Session;
  getSession: (sessionId: string) => Session | undefined;
  updateSession: (sessionId: string, updates: Partial<Session>) => void;
  updateSessionTitle: (sessionId: string, title: string) => void;
  deleteSession: (sessionId: string) => void;
  addConversationTurn: (sessionId: string, turn: ConversationTurn) => void;
  setCurrentSessionId: (sessionId: string | undefined) => void;
  saveSessionsToStorage: () => void;
  loadSessionsFromStorage: () => void;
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

const STORAGE_KEY = 'guidara-sessions';

export const SessionProvider: React.FC<SessionProviderProps> = ({ children }) => {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [currentSessionId, setCurrentSessionIdState] = useState<string | undefined>();

  // Load sessions from localStorage on mount
  useEffect(() => {
    loadSessionsFromStorage();
  }, []);

  // Auto-save sessions when they change
  useEffect(() => {
    if (sessions.length > 0) {
      saveSessionsToStorage();
    }
  }, [sessions]);

  const generateSessionId = (): string => {
    // Generate a UUID v4 format compatible session ID
    return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
      const r = Math.random() * 16 | 0;
      const v = c === 'x' ? r : (r & 0x3 | 0x8);
      return v.toString(16);
    });
  };

  const createSession = useCallback((title?: string, workingDir = '/tmp'): Session => {
    const now = new Date();
    const session: Session = {
      id: generateSessionId(),
      title,
      workingDir,
      conversationHistory: [],
      createdAt: now,
      lastActivity: now,
      totalCost: 0,
      totalTurns: 0,
    };

    setSessions(prev => [...prev, session]);
    return session;
  }, []);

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

  const updateSessionTitle = useCallback((sessionId: string, title: string): void => {
    console.log('updateSessionTitle called:', sessionId, title);
    const trimmedTitle = title.trim() || undefined;
    console.log('Updating session with title:', trimmedTitle);
    updateSession(sessionId, { title: trimmedTitle });
  }, [updateSession]);

  const deleteSession = useCallback((sessionId: string): void => {
    setSessions(prev => prev.filter(session => session.id !== sessionId));
    if (currentSessionId === sessionId) {
      setCurrentSessionIdState(undefined);
    }
    
    // Remove from localStorage if exists
    const sessionKey = `${STORAGE_KEY}-${sessionId}`;
    localStorage.removeItem(sessionKey);
  }, [currentSessionId]);

  const addConversationTurn = useCallback((sessionId: string, turn: ConversationTurn): void => {
    setSessions(prev => 
      prev.map(session => {
        if (session.id === sessionId) {
          // Check if a turn with this ID already exists
          const existingTurnIndex = session.conversationHistory.findIndex(t => t.id === turn.id);
          
          let updatedHistory;
          let costDifference = 0;
          let turnCountDifference = 0;
          
          if (existingTurnIndex >= 0) {
            // Replace existing turn
            const oldTurn = session.conversationHistory[existingTurnIndex];
            updatedHistory = [...session.conversationHistory];
            updatedHistory[existingTurnIndex] = turn;
            
            // Calculate cost difference (new cost - old cost)
            costDifference = turn.cost_usd - oldTurn.cost_usd;
            turnCountDifference = 0; // No change in turn count
          } else {
            // Add new turn
            updatedHistory = [...session.conversationHistory, turn];
            costDifference = turn.cost_usd;
            turnCountDifference = 1;
          }
          
          const updatedSession = {
            ...session,
            conversationHistory: updatedHistory,
            lastActivity: new Date(),
            totalCost: session.totalCost + costDifference,
            totalTurns: session.totalTurns + turnCountDifference,
          };
          
          // Save individual session data to localStorage
          const sessionKey = `${STORAGE_KEY}-${sessionId}`;
          localStorage.setItem(sessionKey, JSON.stringify({
            title: updatedSession.title,
            workingDir: updatedSession.workingDir,
            conversationHistory: updatedSession.conversationHistory,
          }));
          
          return updatedSession;
        }
        return session;
      })
    );
  }, []);

  const setCurrentSessionId = useCallback((sessionId: string | undefined): void => {
    setCurrentSessionIdState(sessionId);
  }, []);

  const saveSessionsToStorage = useCallback((): void => {
    const sessionMetadata = sessions.map(session => ({
      id: session.id,
      title: session.title,
      workingDir: session.workingDir,
      createdAt: session.createdAt,
      lastActivity: session.lastActivity,
      totalCost: session.totalCost,
      totalTurns: session.totalTurns,
    }));
    localStorage.setItem(STORAGE_KEY, JSON.stringify(sessionMetadata));
  }, [sessions]);

  const loadSessionsFromStorage = useCallback((): void => {
    try {
      const stored = localStorage.getItem(STORAGE_KEY);
      if (stored) {
        const sessionMetadata = JSON.parse(stored);
        const loadedSessions: Session[] = sessionMetadata.map((meta: any) => {
          // Load individual session data
          const sessionKey = `${STORAGE_KEY}-${meta.id}`;
          const sessionData = localStorage.getItem(sessionKey);
          let conversationHistory: ConversationTurn[] = [];
          
          if (sessionData) {
            try {
              const parsed = JSON.parse(sessionData);
              conversationHistory = (parsed.conversationHistory || []).map((turn: any) => ({
                ...turn,
                timestamp: turn.timestamp ? new Date(turn.timestamp) : new Date(),
              }));
            } catch (e) {
              console.warn(`Failed to parse session data for ${meta.id}:`, e);
            }
          }

          return {
            ...meta,
            createdAt: new Date(meta.createdAt),
            lastActivity: new Date(meta.lastActivity),
            conversationHistory,
          };
        });
        
        setSessions(loadedSessions);
      }
    } catch (error) {
      console.error('Failed to load sessions from storage:', error);
    }
  }, []);

  const currentSession = currentSessionId ? getSession(currentSessionId) : undefined;

  const value: SessionContextType = {
    sessions,
    currentSession,
    createSession,
    getSession,
    updateSession,
    updateSessionTitle,
    deleteSession,
    addConversationTurn,
    setCurrentSessionId,
    saveSessionsToStorage,
    loadSessionsFromStorage,
  };

  return (
    <SessionContext.Provider value={value}>
      {children}
    </SessionContext.Provider>
  );
};