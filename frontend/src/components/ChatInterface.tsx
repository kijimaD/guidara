import React, { useState, useRef, useEffect } from 'react';
import {
  Box,
  VStack,
  Flex,
} from '@chakra-ui/react';
import { useApi } from '../contexts/ApiContext';
import { useSession } from '../contexts/SessionContext';
import { ClaudeQueryRequestOutputFormatEnum } from '../generated';
import type { ConversationTurn, Session } from '../types/api';
import MessageBubble from './MessageBubble';
import InputBox from './InputBox';
import SessionInfo from './SessionInfo';
import LoadingIndicator from './LoadingIndicator';

interface ChatInterfaceProps {
  sessionId?: string;
  onSessionChange: (sessionId: string | undefined) => void;
}

const ChatInterface: React.FC<ChatInterfaceProps> = ({ 
  sessionId, 
  onSessionChange 
}) => {
  const { claudeQuery, createSession: apiCreateSession } = useApi();
  const { currentSession, createSession, addConversationTurn, setCurrentSessionId, updateSession } = useSession();
  const [input, setInput] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [workingDir, setWorkingDir] = useState('/tmp');
  const [projectName, setProjectName] = useState('');
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // Set current session when sessionId changes
  useEffect(() => {
    setCurrentSessionId(sessionId);
  }, [sessionId, setCurrentSessionId]);

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [currentSession?.conversationHistory]);

  const handleNewSession = async () => {
    try {
      // Create session via API first
      const apiResponse = await apiCreateSession({
        projectName: projectName || undefined,
        workingDir: workingDir || '/tmp'
      });

      // Convert API response to local Session format
      const session: Session = {
        id: apiResponse.id,
        projectName: apiResponse.projectName,
        workingDir: apiResponse.workingDir,
        conversationHistory: [],
        createdAt: new Date(apiResponse.createdAt),
        lastActivity: apiResponse.lastActivity ? new Date(apiResponse.lastActivity) : new Date(),
        totalCost: apiResponse.totalCost,
        totalTurns: apiResponse.totalTurns,
      };

      // Add to local session management
      const localSession = createSession(session.projectName, session.workingDir);
      // Update local session with API-generated ID
      updateSession(localSession.id, { id: session.id });
      
      onSessionChange(session.id);
    } catch (error) {
      console.error('Failed to create session:', error);
      // Fallback to local session creation
      const session = createSession(projectName || undefined, workingDir);
      onSessionChange(session.id);
    }
  };

  const handleSendMessage = async (message: string) => {
    if (!message.trim() || isLoading) return;

    // Create new session if none exists
    let activeSession = currentSession;
    if (!activeSession) {
      activeSession = createSession(projectName || undefined, workingDir);
      onSessionChange(activeSession.id);
    }

    setInput('');
    setIsLoading(true);

    const turnId = `turn-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
    
    try {
      // Only pass sessionId if this session already has conversation history
      // For new sessions, let Claude Code create a new session
      const requestParams: any = {
        prompt: message,
        workingDir: activeSession.workingDir,
        outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
      };
      
      // Only add sessionId for existing sessions with conversation history
      if (activeSession.conversationHistory.length > 0) {
        requestParams.sessionId = activeSession.id;
      }
      
      const response = await claudeQuery(requestParams);

      // Update session ID if Claude Code returned a different session ID
      // This happens when we start a new conversation without specifying sessionId
      let finalSessionId = activeSession.id;
      if (response.session_id && response.session_id !== activeSession.id) {
        finalSessionId = response.session_id;
        // Update the session ID in our session manager
        updateSession(activeSession.id, { id: finalSessionId });
        // Update the current session ID for the UI
        onSessionChange(finalSessionId);
      }

      // Create conversation turn
      const turn: ConversationTurn = {
        id: turnId,
        prompt: message,
        response: response.result,
        timestamp: new Date(),
        duration_ms: response.duration_ms,
        cost_usd: response.total_cost_usd,
        usage: {
          input_tokens: response.usage?.input_tokens,
          output_tokens: response.usage?.output_tokens,
        },
        error: response.is_error ? response.error : undefined,
      };

      addConversationTurn(finalSessionId, turn);

    } catch (error: any) {
      // Create error turn
      const errorTurn: ConversationTurn = {
        id: turnId,
        prompt: message,
        response: '',
        timestamp: new Date(),
        duration_ms: 0,
        cost_usd: 0,
        usage: {},
        error: error.message || 'Failed to send message',
      };

      if (activeSession) {
        addConversationTurn(activeSession.id, errorTurn);
      }
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Flex direction="column" height="calc(100vh - 200px)">
      {/* Session Header */}
      <SessionInfo 
        session={currentSession}
        onNewSession={handleNewSession}
        projectName={projectName}
        workingDir={workingDir}
        onProjectNameChange={setProjectName}
        onWorkingDirChange={setWorkingDir}
      />

      {/* Messages Area */}
      <Box 
        flex="1" 
        overflowY="auto" 
        p={4}
        bg="white"
        borderRadius="md"
        border="1px"
        borderColor="gray.200"
        mb={4}
      >
        <VStack gap={4} align="stretch">
          {currentSession?.conversationHistory.map((turn: ConversationTurn) => (
            <VStack key={turn.id} gap={2} align="stretch">
              <MessageBubble
                type="user"
                content={turn.prompt}
                timestamp={turn.timestamp}
              />
              <MessageBubble
                type="assistant"
                content={turn.response || turn.error || 'No response'}
                timestamp={turn.timestamp}
                isError={!!turn.error}
                metadata={{
                  duration_ms: turn.duration_ms,
                  cost_usd: turn.cost_usd,
                  usage: turn.usage,
                }}
              />
            </VStack>
          ))}
          
          {isLoading && (
            <VStack gap={2} align="stretch">
              <MessageBubble
                type="user"
                content={input}
                timestamp={new Date()}
              />
              <LoadingIndicator />
            </VStack>
          )}
          
          <Box ref={messagesEndRef} />
        </VStack>
      </Box>

      {/* Input Area */}
      <InputBox
        value={input}
        onChange={setInput}
        onSend={handleSendMessage}
        disabled={isLoading}
        placeholder="Ask Claude Code anything..."
      />
    </Flex>
  );
};

export default ChatInterface;