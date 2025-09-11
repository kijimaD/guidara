import React, { useState, useRef, useEffect, useCallback, useMemo, memo } from 'react';
import {
  Box,
  VStack,
  Flex,
  Button,
  Checkbox,
  HStack,
  Text,
} from '@chakra-ui/react';
import { useApi } from '../contexts/ApiContext';
import { useSession } from '../contexts/SessionContext';
import { ClaudeQueryRequestOutputFormatEnum } from '../generated';
import type { ConversationTurn } from '../types/api';
import MessageBubble from './MessageBubble';
import FastInputBox from './FastInputBox';
import LoadingIndicator from './LoadingIndicator';
import { getDefaultTitleFromPath } from '../utils/sessionUtils';

// Memoized conversation turn component for performance
const ConversationTurnDisplay = memo<{
  turn: ConversationTurn;
  isSessionLoading: boolean;
}>(({ turn, isSessionLoading }) => {
  return (
    <>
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
            usage: turn.usage,
          }}
        />
      ) : isSessionLoading ? (
        <LoadingIndicator />
      ) : null}
    </>
  );
});

ConversationTurnDisplay.displayName = 'ConversationTurnDisplay';

interface ChatInterfaceProps {
  sessionId?: string;
  onSessionChange: (sessionId: string | undefined) => void;
}

const ChatInterface: React.FC<ChatInterfaceProps> = ({ 
  sessionId, 
  onSessionChange
}) => {
  const { claudeQueryAsync, claudeJobStatus, claudeJobResult } = useApi();
  const { currentSession, createSession, addConversationTurn, setCurrentSessionId, updateSession, setSessionLoading, isSessionLoading, getSession, loadSessionFromBackend, updateSessionAllowDangerous } = useSession();
  const [input, setInput] = useState('');
  const [workingDir] = useState('/tmp');
  const [projectName] = useState('');
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const [, setActiveJobs] = useState<Map<string, string>>(new Map()); // turnId -> jobId

  // Set current session when sessionId changes and load from backend
  useEffect(() => {
    setCurrentSessionId(sessionId);
    
    // Load session details from backend if sessionId is provided
    if (sessionId) {
      loadSessionFromBackend(sessionId).catch(error => {
        console.error('Failed to load session details:', error);
      });
    }
  }, [sessionId, setCurrentSessionId, loadSessionFromBackend]);

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [currentSession?.conversationHistory]);

  // Polling for job status
  const pollJobStatus = useCallback(async (jobId: string, turnId: string, sessionId: string) => {
    try {
      const status = await claudeJobStatus(jobId);
      
      if (status.status === 'completed') {
        // Get result and update conversation
        const result = await claudeJobResult(jobId);
        
        // Result processing details are logged by backend
        
        // Find the existing turn to preserve original data
        const session = getSession(sessionId);
        const existingTurn = session?.conversationHistory.find(t => t.id === turnId);
        
        // Warn if existing turn is not found, but continue processing
        if (!existingTurn) {
          console.warn(`Existing turn with ID ${turnId} not found in session ${sessionId}. This may cause message display issues.`);
        }
        
        const completedTurn: ConversationTurn = {
          id: turnId,
          // Only provide prompt if not already set in existing turn
          prompt: existingTurn?.prompt || '', // This should not be empty due to addConversationTurn fix
          response: result.result,
          timestamp: existingTurn?.timestamp || new Date(), // Preserve original timestamp
          duration_ms: result.duration_ms,
          usage: {
            input_tokens: result.usage?.input_tokens,
            output_tokens: result.usage?.output_tokens,
          },
          error: result.is_error ? result.error : undefined,
        };

        addConversationTurn(sessionId, completedTurn);
        setSessionLoading(sessionId, false);
        
        // Remove from active jobs
        setActiveJobs(prev => {
          const newMap = new Map(prev);
          newMap.delete(turnId);
          return newMap;
        });
        
      } else if (status.status === 'failed') {
        // Handle failed job - preserve original turn data
        const session = getSession(sessionId);
        const existingTurn = session?.conversationHistory.find(t => t.id === turnId);
        
        // Warn if existing turn is not found, but continue processing
        if (!existingTurn) {
          console.warn(`Existing turn with ID ${turnId} not found in session ${sessionId}. This may cause message display issues.`);
        }
        
        const errorTurn: ConversationTurn = {
          id: turnId,
          prompt: existingTurn?.prompt || '', // This should not be empty due to addConversationTurn fix
          response: '',
          timestamp: existingTurn?.timestamp || new Date(), // Preserve original timestamp
          duration_ms: 0,
          usage: {},
          error: status.error || 'Job failed',
        };

        addConversationTurn(sessionId, errorTurn);
        setSessionLoading(sessionId, false);
        
        // Remove from active jobs
        setActiveJobs(prev => {
          const newMap = new Map(prev);
          newMap.delete(turnId);
          return newMap;
        });
        
      } else {
        // Still running or pending, continue polling
        setTimeout(() => pollJobStatus(jobId, turnId, sessionId), 1000);
      }
    } catch (error) {
      console.error('Failed to poll job status:', error);
      setSessionLoading(sessionId, false);
      
      // Remove from active jobs on error
      setActiveJobs(prev => {
        const newMap = new Map(prev);
        newMap.delete(turnId);
        return newMap;
      });
    }
  }, [claudeJobStatus, claudeJobResult, addConversationTurn, setSessionLoading, getSession]);



  // Direct input change handler - zero overhead
  const handleInputChange = (newValue: string) => {
    setInput(newValue);
  };

  // Memoize disabled state calculation
  const isInputDisabled = useMemo(() => {
    return currentSession ? isSessionLoading(currentSession.id) : false;
  }, [currentSession, isSessionLoading]);

  // State for conversation history virtualization
  const [showAllMessages, setShowAllMessages] = useState(false);
  const MESSAGE_THRESHOLD = 50; // Show only recent 50 messages by default

  // Memoize conversation history for performance with virtualization
  const conversationHistory = useMemo(() => {
    const history = currentSession?.conversationHistory || [];
    
    // If conversation is large and user hasn't requested to see all messages
    if (history.length > MESSAGE_THRESHOLD && !showAllMessages) {
      return history.slice(-MESSAGE_THRESHOLD); // Show only recent messages
    }
    
    return history;
  }, [currentSession?.conversationHistory, showAllMessages]);

  // Track if there are older messages hidden
  const hasHiddenMessages = useMemo(() => {
    const totalMessages = currentSession?.conversationHistory?.length || 0;
    return totalMessages > MESSAGE_THRESHOLD && !showAllMessages;
  }, [currentSession?.conversationHistory?.length, showAllMessages]);

  // Calculate how many messages are hidden
  const hiddenMessageCount = useMemo(() => {
    if (!hasHiddenMessages) return 0;
    return (currentSession?.conversationHistory?.length || 0) - MESSAGE_THRESHOLD;
  }, [currentSession?.conversationHistory?.length, hasHiddenMessages]);

  // Handler to load earlier messages
  const handleLoadEarlierMessages = useCallback(() => {
    setShowAllMessages(true);
  }, []);

  // Memoize session loading state to prevent re-renders
  const isCurrentSessionLoading = useMemo(() => {
    return currentSession ? isSessionLoading(currentSession.id) : false;
  }, [currentSession, isSessionLoading]);

  const handleSendMessage = useCallback(async (message: string) => {
    // Create new session if none exists
    let activeSession = currentSession;
    if (!activeSession) {
      const defaultTitle = projectName || getDefaultTitleFromPath(workingDir);
      activeSession = await createSession(defaultTitle, workingDir);
      onSessionChange(activeSession.id);
    }

    // Check if this specific session is already loading
    if (!message.trim() || !activeSession || isSessionLoading(activeSession.id)) return;

    setInput('');
    setSessionLoading(activeSession.id, true);

    const turnId = `turn-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
    
    // Immediately add user message to conversation history (pending response)
    const pendingTurn: ConversationTurn = {
      id: turnId,
      prompt: message,
      response: '', // Empty response initially
      timestamp: new Date(),
      duration_ms: 0,
      usage: {},
    };

    addConversationTurn(activeSession.id, pendingTurn);
    
    try {
      // Prepare request params for async API
      const requestParams: any = {
        prompt: message,
        workingDir: activeSession.workingDir,
        outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
        dangerous: activeSession.allowDangerous,
      };
      
      // Always add sessionId for existing sessions
      requestParams.sessionId = activeSession.id;
      
      // Start async job
      const jobResponse = await claudeQueryAsync(requestParams);
      
      // Update session ID if Claude Code returned a different session ID
      let finalSessionId = activeSession.id;
      if (jobResponse.sessionId && jobResponse.sessionId !== activeSession.id) {
        finalSessionId = jobResponse.sessionId;
        // Update the session ID in our session manager
        updateSession(activeSession.id, { id: finalSessionId });
      }

      // Track the job for this turn
      setActiveJobs(prev => new Map(prev).set(turnId, jobResponse.jobId));
      
      // Start polling for job completion
      pollJobStatus(jobResponse.jobId, turnId, finalSessionId);

    } catch (error: any) {
      // Update the conversation turn with error information
      const errorTurn: ConversationTurn = {
        id: turnId,
        prompt: message,
        response: '',
        timestamp: new Date(),
        duration_ms: 0,
        usage: {},
        error: error.message || 'Failed to start async job',
      };

      // Replace the pending turn with the error one
      addConversationTurn(activeSession.id, errorTurn);
      setSessionLoading(activeSession.id, false);
    }
  }, [currentSession, createSession, onSessionChange, projectName, workingDir, isSessionLoading, setInput, setSessionLoading, addConversationTurn, claudeQueryAsync, setActiveJobs, pollJobStatus, updateSession]);

  // 危険な操作を許可するチェックボックスの変更ハンドラー
  const handleDangerousChange = useCallback(async (checked: boolean) => {
    if (currentSession) {
      try {
        await updateSessionAllowDangerous(currentSession.id, checked);
      } catch (error) {
        console.error('Failed to update session allow dangerous:', error);
      }
    }
  }, [currentSession, updateSessionAllowDangerous]);

  return (
    <Flex direction="column" height="100vh">

      {/* Messages Area */}
      <Box 
        flex="1" 
        overflowY="auto" 
        p={4}
        bg="gray.50"
      >
        <VStack gap={4} align="stretch">
          {/* Show load earlier messages button if there are hidden messages */}
          {hasHiddenMessages && (
            <Box textAlign="center" py={2}>
              <Button
                size="sm"
                variant="outline"
                colorScheme="gray"
                onClick={handleLoadEarlierMessages}
              >
                Load {hiddenMessageCount} earlier message{hiddenMessageCount !== 1 ? 's' : ''}
              </Button>
            </Box>
          )}
          
          {conversationHistory.map((turn: ConversationTurn) => (
            <VStack key={turn.id} gap={2} align="stretch">
              <ConversationTurnDisplay
                turn={turn}
                isSessionLoading={isCurrentSessionLoading}
              />
            </VStack>
          ))}
          
          <Box ref={messagesEndRef} />
        </VStack>
      </Box>

      {/* Input Area */}
      <VStack spacing={2} p={4} borderTop="1px" borderColor="gray.200" bg="white">
        <HStack justify="flex-end" w="full">
          <Checkbox
            isChecked={currentSession?.allowDangerous || false}
            onChange={(e) => handleDangerousChange(e.target.checked)}
            colorScheme="red"
            size="sm"
          >
            <Text fontSize="sm" color="red.600" fontWeight="medium">
              危険な操作を許可する
            </Text>
          </Checkbox>
        </HStack>
        <FastInputBox
          value={input}
          onChange={handleInputChange}
          onSend={handleSendMessage}
          disabled={isInputDisabled}
          placeholder="Ask Claude Code anything..."
        />
      </VStack>
    </Flex>
  );
};

export default ChatInterface;