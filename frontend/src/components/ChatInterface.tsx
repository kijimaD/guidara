import React, {
  useState,
  useRef,
  useEffect,
  useCallback,
  useMemo,
  memo,
} from "react";
import { Box, VStack, Flex, Button } from "@chakra-ui/react";
import { useApi } from "../contexts/ApiContext";
import { useSession } from "../contexts/SessionContext";
import { ClaudeQueryRequestOutputFormatEnum } from "../generated";
import type { ConversationTurn } from "../types/api";
import MessageBubble from "./MessageBubble";
import FastInputBox from "./FastInputBox";
import LoadingIndicator from "./LoadingIndicator";
import { getDefaultTitleFromPath } from "../utils/sessionUtils";

// Memoized conversation turn component for performance
const ConversationTurnDisplay = memo<{
  turn: ConversationTurn;
  isSessionLoading: boolean;
  activeJobs: Map<string, { jobId: string; startTime: Date }>;
}>(({ turn, isSessionLoading, activeJobs }) => {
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
          content={turn.response || turn.error || "No response"}
          timestamp={turn.timestamp}
          isError={!!turn.error}
          metadata={{
            duration_ms: turn.duration_ms,
            usage: turn.usage,
          }}
        />
      ) : isSessionLoading ? (
        <LoadingIndicator 
          startTime={activeJobs.get(turn.id)?.startTime}
        />
      ) : null}
    </>
  );
});

ConversationTurnDisplay.displayName = "ConversationTurnDisplay";

interface ChatInterfaceProps {
  sessionId?: string;
  onSessionChange: (sessionId: string | undefined) => void;
}

const ChatInterface: React.FC<ChatInterfaceProps> = ({
  sessionId,
  onSessionChange,
}) => {
  const { claudeQueryAsync, claudeJobStatus, claudeJobResult } = useApi();
  const {
    currentSession,
    createSession,
    addConversationTurn,
    setCurrentSessionId,
    updateSession,
    setSessionLoading,
    isSessionLoading,
    getSession,
    loadSessionFromBackend,
    getDraftMessage,
    setDraftMessage,
    clearDraftMessage,
  } = useSession();
  const [input, setInput] = useState("");
  const [workingDir] = useState("/tmp");
  const [projectName] = useState("");
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const [activeJobs, setActiveJobs] = useState<Map<string, { jobId: string; startTime: Date }>>(new Map()); // turnId -> {jobId, startTime}
  const [messageQueue, setMessageQueue] = useState<string[]>([]); // メッセージキュー
  const previousSessionIdRef = useRef<string | undefined>(undefined);

  // Set current session when sessionId changes and load from backend
  useEffect(() => {
    const previousSessionId = previousSessionIdRef.current;

    // セッションが実際に変更された場合のみ処理
    if (previousSessionId !== sessionId) {
      // 前のセッションがある場合、現在の入力内容を保存
      if (previousSessionId && input.trim()) {
        setDraftMessage(previousSessionId, input);
      }

      // 新しいセッションの下書きメッセージを復元
      if (sessionId) {
        const draftMessage = getDraftMessage(sessionId);
        setInput(draftMessage);
      } else {
        setInput("");
      }

      // セッションID更新
      setCurrentSessionId(sessionId);
      previousSessionIdRef.current = sessionId;

      // Load session details from backend if sessionId is provided
      if (sessionId) {
        loadSessionFromBackend(sessionId).catch((error) => {
          console.error("Failed to load session details:", error);
        });
      }
    }
  }, [
    sessionId,
    setCurrentSessionId,
    loadSessionFromBackend,
    getDraftMessage,
    setDraftMessage,
    input,
  ]);

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [currentSession?.conversationHistory]);

  // Polling for job status
  const pollJobStatus = useCallback(
    async (jobId: string, turnId: string, sessionId: string) => {
      try {
        const status = await claudeJobStatus(jobId);

        if (status.status === "completed") {
          // Get result and update conversation
          const result = await claudeJobResult(jobId);

          // Result processing details are logged by backend

          // Find the existing turn to preserve original data
          const session = getSession(sessionId);
          const existingTurn = session?.conversationHistory.find(
            (t) => t.id === turnId,
          );

          // Warn if existing turn is not found, but continue processing
          if (!existingTurn) {
            console.warn(
              `Existing turn with ID ${turnId} not found in session ${sessionId}. This may cause message display issues.`,
            );
          }

          const completedTurn: ConversationTurn = {
            id: turnId,
            // Only provide prompt if not already set in existing turn
            prompt: existingTurn?.prompt || "", // This should not be empty due to addConversationTurn fix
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
          setActiveJobs((prev) => {
            const newMap = new Map(prev);
            newMap.delete(turnId);
            return newMap;
          });

          // キューに待機中のメッセージがある場合は処理
          processMessageQueue(sessionId);
        } else if (status.status === "failed") {
          // Handle failed job - preserve original turn data
          const session = getSession(sessionId);
          const existingTurn = session?.conversationHistory.find(
            (t) => t.id === turnId,
          );

          // Warn if existing turn is not found, but continue processing
          if (!existingTurn) {
            console.warn(
              `Existing turn with ID ${turnId} not found in session ${sessionId}. This may cause message display issues.`,
            );
          }

          const errorTurn: ConversationTurn = {
            id: turnId,
            prompt: existingTurn?.prompt || "", // This should not be empty due to addConversationTurn fix
            response: "",
            timestamp: existingTurn?.timestamp || new Date(), // Preserve original timestamp
            duration_ms: 0,
            usage: {},
            error: status.error || "Job failed",
          };

          addConversationTurn(sessionId, errorTurn);
          setSessionLoading(sessionId, false);

          // Remove from active jobs
          setActiveJobs((prev) => {
            const newMap = new Map(prev);
            newMap.delete(turnId);
            return newMap;
          });

          // エラー後もキューを処理
          processMessageQueue(sessionId);
        } else {
          // Still running or pending, continue polling
          setTimeout(() => pollJobStatus(jobId, turnId, sessionId), 1000);
        }
      } catch (error) {
        console.error("Failed to poll job status:", error);
        setSessionLoading(sessionId, false);

        // Remove from active jobs on error
        setActiveJobs((prev) => {
          const newMap = new Map(prev);
          newMap.delete(turnId);
          return newMap;
        });

        // エラー後もキューを処理
        processMessageQueue(sessionId);
      }
    },
    [
      claudeJobStatus,
      claudeJobResult,
      addConversationTurn,
      setSessionLoading,
      getSession,
    ],
  );

  // キューからメッセージを処理する関数
  const processMessageQueue = useCallback(
    async (sessionId: string) => {
      if (messageQueue.length === 0) return;

      // キューから最初のメッセージを取得
      const nextMessage = messageQueue[0];
      setMessageQueue((prev) => prev.slice(1));

      // メッセージを実際に送信
      await sendMessageInternal(nextMessage, sessionId);
    },
    [messageQueue],
  );

  // 内部的な送信処理（キューイング用）
  const sendMessageInternal = useCallback(
    async (message: string, targetSessionId?: string) => {
      // Create new session if none exists
      let activeSession = currentSession;
      if (!activeSession) {
        const defaultTitle = projectName || getDefaultTitleFromPath(workingDir);
        activeSession = await createSession(defaultTitle, workingDir);
        onSessionChange(activeSession.id);
      }

      // Use provided sessionId or current session
      const sessionId = targetSessionId || activeSession.id;

      if (!message.trim()) return;

      setSessionLoading(sessionId, true);

      const turnId = `turn-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;

      // Immediately add user message to conversation history (pending response)
      const pendingTurn: ConversationTurn = {
        id: turnId,
        prompt: message,
        response: "", // Empty response initially
        timestamp: new Date(),
        duration_ms: 0,
        usage: {},
      };

      addConversationTurn(sessionId, pendingTurn);

      try {
        // Prepare request params for async API
        const requestParams: any = {
          prompt: message,
          workingDir: activeSession.workingDir,
          outputFormat: ClaudeQueryRequestOutputFormatEnum.Json,
          dangerous: activeSession.allowDangerous,
        };

        // Always add sessionId for existing sessions
        requestParams.sessionId = sessionId;

        // Start async job
        const jobResponse = await claudeQueryAsync(requestParams);

        // Update session ID if Claude Code returned a different session ID
        let finalSessionId = sessionId;
        if (jobResponse.sessionId && jobResponse.sessionId !== sessionId) {
          finalSessionId = jobResponse.sessionId;
          // Update the session ID in our session manager
          updateSession(sessionId, { id: finalSessionId });
        }

        // Track the job for this turn
        setActiveJobs((prev) => new Map(prev).set(turnId, { 
          jobId: jobResponse.jobId, 
          startTime: new Date() 
        }));

        // Start polling for job completion
        pollJobStatus(jobResponse.jobId, turnId, finalSessionId);
      } catch (error: any) {
        // Update the conversation turn with error information
        const errorTurn: ConversationTurn = {
          id: turnId,
          prompt: message,
          response: "",
          timestamp: new Date(),
          duration_ms: 0,
          usage: {},
          error: error.message || "Failed to start async job",
        };

        // Replace the pending turn with the error one
        addConversationTurn(sessionId, errorTurn);
        setSessionLoading(sessionId, false);

        // エラー後もキューを処理
        if (currentSession) {
          processMessageQueue(currentSession.id);
        }
      }
    },
    [
      currentSession,
      createSession,
      onSessionChange,
      projectName,
      workingDir,
      setSessionLoading,
      addConversationTurn,
      claudeQueryAsync,
      setActiveJobs,
      pollJobStatus,
      updateSession,
      processMessageQueue,
    ],
  );

  // Direct input change handler - リアルタイム保存は避けてフォーカス離脱時に保存
  const handleInputChange = useCallback((newValue: string) => {
    setInput(newValue);
  }, []);

  // 入力フィールドからフォーカスが離れる時に下書きを保存
  const handleInputBlur = useCallback(() => {
    if (sessionId && input.trim()) {
      setDraftMessage(sessionId, input);
    }
  }, [sessionId, input, setDraftMessage]);

  // 入力フィールドは送信中でも有効にする（キューイング対応）
  const isInputDisabled = false;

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
    return (
      (currentSession?.conversationHistory?.length || 0) - MESSAGE_THRESHOLD
    );
  }, [currentSession?.conversationHistory?.length, hasHiddenMessages]);

  // Handler to load earlier messages
  const handleLoadEarlierMessages = useCallback(() => {
    setShowAllMessages(true);
  }, []);

  // Memoize session loading state to prevent re-renders
  const isCurrentSessionLoading = useMemo(() => {
    return currentSession ? isSessionLoading(currentSession.id) : false;
  }, [currentSession, isSessionLoading]);

  // 新しいメッセージ送信ハンドラー（キューイング対応）
  const handleSendMessage = useCallback(
    async (message: string) => {
      if (!message.trim()) return;

      // Create new session if none exists
      let activeSession = currentSession;
      if (!activeSession) {
        const defaultTitle = projectName || getDefaultTitleFromPath(workingDir);
        activeSession = await createSession(defaultTitle, workingDir);
        onSessionChange(activeSession.id);
      }

      // セッションがローディング中の場合はキューに追加
      if (isSessionLoading(activeSession.id)) {
        setMessageQueue((prev) => [...prev, message]);
        // キューに追加した後で入力と下書きをクリア
        setInput("");
        clearDraftMessage(activeSession.id);
        return;
      }

      // 直接送信の場合も送信後に入力と下書きをクリア
      setInput("");
      clearDraftMessage(activeSession.id);
      await sendMessageInternal(message, activeSession.id);
    },
    [
      currentSession,
      createSession,
      onSessionChange,
      projectName,
      workingDir,
      setInput,
      isSessionLoading,
      sendMessageInternal,
      clearDraftMessage,
    ],
  );

  return (
    <Flex direction="column" height="100vh">
      {/* Messages Area */}
      <Box
        flex="1"
        overflowY="auto"
        overflowX="hidden"
        p={{ base: 2, md: 4 }}
        bg="gray.50"
        display="flex"
        justifyContent="center"
      >
        <Box maxW={{ base: "100%", md: "800px" }} w="100%" minW="0" px={{ base: 2, md: 0 }}>
          <VStack gap={0} align="stretch">
            {/* Show load earlier messages button if there are hidden messages */}
            {hasHiddenMessages && (
              <Box textAlign="center" py={2}>
                <Button
                  size="sm"
                  variant="outline"
                  colorScheme="gray"
                  onClick={handleLoadEarlierMessages}
                >
                  Load {hiddenMessageCount} earlier message
                  {hiddenMessageCount !== 1 ? "s" : ""}
                </Button>
              </Box>
            )}

            {conversationHistory.map((turn: ConversationTurn) => (
              <VStack key={turn.id} gap={0} align="stretch">
                <ConversationTurnDisplay
                  turn={turn}
                  isSessionLoading={isCurrentSessionLoading}
                  activeJobs={activeJobs}
                />
              </VStack>
            ))}

            <Box ref={messagesEndRef} />
          </VStack>
        </Box>
      </Box>

      {/* Input Area */}
      <Box p={{ base: 1, md: 2 }} display="flex" justifyContent="center">
        <Box maxW={{ base: "100%", md: "800px" }} w="100%" minW="0" px={{ base: 1, md: 0 }}>
          <FastInputBox
            value={input}
            onChange={handleInputChange}
            onSend={handleSendMessage}
            onBlur={handleInputBlur}
            disabled={isInputDisabled}
            placeholder="Ask Claude Code anything..."
            queueCount={messageQueue.length}
          />
        </Box>
      </Box>
    </Flex>
  );
};

export default ChatInterface;
