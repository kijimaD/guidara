import React, { useState, useRef, useEffect } from 'react';
import {
  Box,
  VStack,
  Flex,
} from '@chakra-ui/react';
import { useApi } from '../contexts/ApiContext';
import { useSession } from '../contexts/SessionContext';
import { ClaudeQueryRequestOutputFormatEnum } from '../generated';
import type { ConversationTurn } from '../types/api';
import MessageBubble from './MessageBubble';
import InputBox from './InputBox';
import SessionInfo from './SessionInfo';
import LoadingIndicator from './LoadingIndicator';
import { getDefaultTitleFromPath } from '../utils/sessionUtils';

interface ChatInterfaceProps {
  sessionId?: string;
  onSessionChange: (sessionId: string | undefined) => void;
}

const ChatInterface: React.FC<ChatInterfaceProps> = ({ 
  sessionId, 
  onSessionChange 
}) => {
  const { claudeQuery } = useApi();
  const { currentSession, createSession, addConversationTurn, setCurrentSessionId, updateSession, updateSessionTitle } = useSession();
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


  const handleSendMessage = async (message: string) => {
    if (!message.trim() || isLoading) return;

    // Create new session if none exists
    let activeSession = currentSession;
    if (!activeSession) {
      const defaultTitle = projectName || getDefaultTitleFromPath(workingDir);
      activeSession = createSession(defaultTitle, workingDir);
      onSessionChange(activeSession.id);
    }

    setInput('');
    setIsLoading(true);

    const turnId = `turn-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
    
    // Immediately add user message to conversation history (pending response)
    const pendingTurn: ConversationTurn = {
      id: turnId,
      prompt: message,
      response: '', // Empty response initially
      timestamp: new Date(),
      duration_ms: 0,
      cost_usd: 0,
      usage: {},
    };

    addConversationTurn(activeSession.id, pendingTurn);
    
    try {
      // Only pass sessionId if this session already has conversation history
      // For new sessions, let Claude Code create a new session
      const requestParams: any = {
        prompt: message,
        workingDir: activeSession.workingDir,
        outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
      };
      
      // Only add sessionId for existing sessions with conversation history
      if (activeSession.conversationHistory.length > 1) { // Changed from > 0 to > 1 because we just added the pending turn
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

      // Update the conversation turn with the response
      const completedTurn: ConversationTurn = {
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

      // Replace the pending turn with the completed one
      addConversationTurn(finalSessionId, completedTurn);

    } catch (error: any) {
      // Update the conversation turn with error information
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

      // Replace the pending turn with the error one
      addConversationTurn(activeSession.id, errorTurn);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Flex direction="column" height="100vh">
      {/* Session Header */}
      <Box borderBottom="1px" borderColor="gray.200" bg="white" p={4}>
        <SessionInfo 
          session={currentSession}
          projectName={projectName}
          workingDir={workingDir}
          onProjectNameChange={setProjectName}
          onWorkingDirChange={setWorkingDir}
          onTitleChange={updateSessionTitle}
        />
      </Box>

      {/* Messages Area */}
      <Box 
        flex="1" 
        overflowY="auto" 
        p={4}
        bg="gray.50"
      >
        <VStack gap={4} align="stretch">
          {currentSession?.conversationHistory.map((turn: ConversationTurn) => (
            <VStack key={turn.id} gap={2} align="stretch">
              <MessageBubble
                type="user"
                content={turn.prompt}
                timestamp={turn.timestamp}
              />
              {turn.response || turn.error ? (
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
              ) : isLoading ? (
                <LoadingIndicator />
              ) : null}
            </VStack>
          ))}
          
          <Box ref={messagesEndRef} />
        </VStack>
      </Box>

      {/* Input Area */}
      <Box borderTop="1px" borderColor="gray.200" bg="white" p={4}>
        <InputBox
          value={input}
          onChange={setInput}
          onSend={handleSendMessage}
          disabled={isLoading}
          placeholder="Ask Claude Code anything..."
        />
      </Box>
    </Flex>
  );
};

export default ChatInterface;