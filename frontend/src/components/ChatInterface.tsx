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
import { useTalk } from "../contexts/TalkContext";
import { OutputFormat } from "../generated";
import type { ConversationTurn } from "../types/api";
import MessageBubble from "./MessageBubble";
import FastInputBox from "./FastInputBox";
import LoadingIndicator from "./LoadingIndicator";
import { getDefaultTitleFromPath } from "../utils/talkUtils";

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
            duration_ms: turn.durationMs,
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
  talkId?: string;
  onTalkChange: (talkId: string | undefined) => void;
}

const ChatInterface: React.FC<ChatInterfaceProps> = ({
  talkId,
  onTalkChange,
}) => {
  const { claudeQueryAsync, claudeJobStatus, claudeJobResult } = useApi();
  const {
    currentTalk,
    createTalk,
    addConversationTurn,
    setCurrentTalkId,
    updateTalk,
    setTalkLoading,
    isTalkLoading,
    getTalk,
    loadTalkFromBackend,
    getDraftMessage,
    setDraftMessage,
    clearDraftMessage,
  } = useTalk();
  const [input, setInput] = useState("");
  const [workingDir] = useState("/tmp");
  const [projectName] = useState("");
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const [activeJobs, setActiveJobs] = useState<Map<string, { jobId: string; startTime: Date }>>(new Map()); // turnId -> {jobId, startTime}
  const [messageQueue, setMessageQueue] = useState<string[]>([]); // メッセージキュー
  const previousTalkIdRef = useRef<string | undefined>(undefined);

  // Set current talk when talkId changes and load from backend
  useEffect(() => {
    const previousTalkId = previousTalkIdRef.current;

    // トークが実際に変更された場合のみ処理
    if (previousTalkId !== talkId) {
      // 前のトークがある場合、現在の入力内容を保存
      if (previousTalkId && input.trim()) {
        setDraftMessage(previousTalkId, input);
      }

      // 新しいトークの下書きメッセージを復元
      if (talkId) {
        const draftMessage = getDraftMessage(talkId);
        setInput(draftMessage);
      } else {
        setInput("");
      }

      // トークID更新
      setCurrentTalkId(talkId);
      previousTalkIdRef.current = talkId;

      // Load talk details from backend if talkId is provided
      if (talkId) {
        loadTalkFromBackend(talkId).catch((error) => {
          console.error("Failed to load talk details:", error);
        });
      }
    }
  }, [
    talkId,
    setCurrentTalkId,
    loadTalkFromBackend,
    getDraftMessage,
    setDraftMessage,
    input,
  ]);

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [currentTalk?.conversationHistory]);

  // Polling for job status
  const pollJobStatus = useCallback(
    async (jobId: string, turnId: string, talkId: string) => {
      try {
        const status = await claudeJobStatus(jobId);

        if (status.status === "completed") {
          // Get result and update conversation
          const result = await claudeJobResult(jobId);

          // Result processing details are logged by backend

          // Find the existing turn to preserve original data
          const talk = getTalk(talkId);
          const existingTurn = talk?.conversationHistory.find(
            (t) => t.id === turnId,
          );

          // Warn if existing turn is not found, but continue processing
          if (!existingTurn) {
            console.warn(
              `Existing turn with ID ${turnId} not found in talk ${talkId}. This may cause message display issues.`,
            );
          }

          const completedTurn: ConversationTurn = {
            id: turnId,
            // Only provide prompt if not already set in existing turn
            prompt: existingTurn?.prompt || "", // This should not be empty due to addConversationTurn fix
            response: result.result,
            timestamp: existingTurn?.timestamp || new Date(), // Preserve original timestamp
            durationMs: result.durationMs,
            usage: {
              input_tokens: result.usage?.input_tokens,
              output_tokens: result.usage?.output_tokens,
            },
            error: result.isError ? result.error : undefined,
          };

          addConversationTurn(talkId, completedTurn);
          setTalkLoading(talkId, false);

          // Remove from active jobs
          setActiveJobs((prev) => {
            const newMap = new Map(prev);
            newMap.delete(turnId);
            return newMap;
          });

          // キューに待機中のメッセージがある場合は処理
          processMessageQueue(talkId);
        } else if (status.status === "failed") {
          // Handle failed job - preserve original turn data
          const talk = getTalk(talkId);
          const existingTurn = talk?.conversationHistory.find(
            (t) => t.id === turnId,
          );

          // Warn if existing turn is not found, but continue processing
          if (!existingTurn) {
            console.warn(
              `Existing turn with ID ${turnId} not found in talk ${talkId}. This may cause message display issues.`,
            );
          }

          const errorTurn: ConversationTurn = {
            id: turnId,
            prompt: existingTurn?.prompt || "", // This should not be empty due to addConversationTurn fix
            response: "",
            timestamp: existingTurn?.timestamp || new Date(), // Preserve original timestamp
            durationMs: 0,
            usage: {},
            error: status.error || "Job failed",
          };

          addConversationTurn(talkId, errorTurn);
          setTalkLoading(talkId, false);

          // Remove from active jobs
          setActiveJobs((prev) => {
            const newMap = new Map(prev);
            newMap.delete(turnId);
            return newMap;
          });

          // エラー後もキューを処理
          processMessageQueue(talkId);
        } else {
          // Still running or pending, continue polling
          setTimeout(() => pollJobStatus(jobId, turnId, talkId), 1000);
        }
      } catch (error) {
        console.error("Failed to poll job status:", error);
        setTalkLoading(talkId, false);

        // Remove from active jobs on error
        setActiveJobs((prev) => {
          const newMap = new Map(prev);
          newMap.delete(turnId);
          return newMap;
        });

        // エラー後もキューを処理
        processMessageQueue(talkId);
      }
    },
    [
      claudeJobStatus,
      claudeJobResult,
      addConversationTurn,
      setTalkLoading,
      getTalk,
    ],
  );

  // キューからメッセージを処理する関数
  const processMessageQueue = useCallback(
    async (talkId: string) => {
      if (messageQueue.length === 0) return;

      // キューから最初のメッセージを取得
      const nextMessage = messageQueue[0];
      setMessageQueue((prev) => prev.slice(1));

      // メッセージを実際に送信
      await sendMessageInternal(nextMessage, talkId);
    },
    [messageQueue],
  );

  // 内部的な送信処理（キューイング用）
  const sendMessageInternal = useCallback(
    async (message: string, targetTalkId?: string) => {
      // Create new talk if none exists
      let activeTalk = currentTalk;
      if (!activeTalk) {
        const defaultTitle = projectName || getDefaultTitleFromPath(workingDir);
        activeTalk = await createTalk(defaultTitle, workingDir);
        onTalkChange(activeTalk.id);
      }

      // Use provided talkId or current talk
      const talkId = targetTalkId || activeTalk.id;

      if (!message.trim()) return;

      setTalkLoading(talkId, true);

      const turnId = `turn-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;

      // Immediately add user message to conversation history (pending response)
      const pendingTurn: ConversationTurn = {
        id: turnId,
        prompt: message,
        response: "", // Empty response initially
        timestamp: new Date(),
        durationMs: 0,
        usage: {},
      };

      addConversationTurn(talkId, pendingTurn);

      try {
        // Prepare request params for async API
        const requestParams: any = {
          prompt: message,
          workingDir: activeTalk.workingDir,
          outputFormat: OutputFormat.Json,
          dangerous: activeTalk.allowDangerous,
        };

        // Always add talkId for existing talks
        requestParams.talkId = talkId;
        
        // Add Claude Code session ID for session continuity
        if (activeTalk.claudeCodeSessionId) {
          requestParams.sessionId = activeTalk.claudeCodeSessionId;
        }

        // Start async job
        const jobResponse = await claudeQueryAsync(requestParams);

        // Update talk ID if Claude Code returned a different talk ID
        let finalTalkId = talkId;
        if (jobResponse.talkId && jobResponse.talkId !== talkId) {
          finalTalkId = jobResponse.talkId;
          // Update the talk ID in our talk manager
          updateTalk(talkId, { id: finalTalkId });
        }

        // Track the job for this turn
        setActiveJobs((prev) => new Map(prev).set(turnId, { 
          jobId: jobResponse.jobId, 
          startTime: new Date() 
        }));

        // Start polling for job completion
        pollJobStatus(jobResponse.jobId, turnId, finalTalkId);
      } catch (error: any) {
        // Update the conversation turn with error information
        const errorTurn: ConversationTurn = {
          id: turnId,
          prompt: message,
          response: "",
          timestamp: new Date(),
          durationMs: 0,
          usage: {},
          error: error.message || "Failed to start async job",
        };

        // Replace the pending turn with the error one
        addConversationTurn(talkId, errorTurn);
        setTalkLoading(talkId, false);

        // エラー後もキューを処理
        if (currentTalk) {
          processMessageQueue(currentTalk.id);
        }
      }
    },
    [
      currentTalk,
      createTalk,
      onTalkChange,
      projectName,
      workingDir,
      setTalkLoading,
      addConversationTurn,
      claudeQueryAsync,
      setActiveJobs,
      pollJobStatus,
      updateTalk,
      processMessageQueue,
    ],
  );

  // Direct input change handler - リアルタイム保存は避けてフォーカス離脱時に保存
  const handleInputChange = useCallback((newValue: string) => {
    setInput(newValue);
  }, []);

  // 入力フィールドからフォーカスが離れる時に下書きを保存
  const handleInputBlur = useCallback(() => {
    if (talkId && input.trim()) {
      setDraftMessage(talkId, input);
    }
  }, [talkId, input, setDraftMessage]);

  // 入力フィールドは送信中でも有効にする（キューイング対応）
  const isInputDisabled = false;

  // State for conversation history virtualization
  const [showAllMessages, setShowAllMessages] = useState(false);
  const MESSAGE_THRESHOLD = 50; // Show only recent 50 messages by default

  // Memoize conversation history for performance with virtualization
  const conversationHistory = useMemo(() => {
    const history = currentTalk?.conversationHistory || [];

    // If conversation is large and user hasn't requested to see all messages
    if (history.length > MESSAGE_THRESHOLD && !showAllMessages) {
      return history.slice(-MESSAGE_THRESHOLD); // Show only recent messages
    }

    return history;
  }, [currentTalk?.conversationHistory, showAllMessages]);

  // Track if there are older messages hidden
  const hasHiddenMessages = useMemo(() => {
    const totalMessages = currentTalk?.conversationHistory?.length || 0;
    return totalMessages > MESSAGE_THRESHOLD && !showAllMessages;
  }, [currentTalk?.conversationHistory?.length, showAllMessages]);

  // Calculate how many messages are hidden
  const hiddenMessageCount = useMemo(() => {
    if (!hasHiddenMessages) return 0;
    return (
      (currentTalk?.conversationHistory?.length || 0) - MESSAGE_THRESHOLD
    );
  }, [currentTalk?.conversationHistory?.length, hasHiddenMessages]);

  // Handler to load earlier messages
  const handleLoadEarlierMessages = useCallback(() => {
    setShowAllMessages(true);
  }, []);

  // Memoize talk loading state to prevent re-renders
  const isCurrentTalkLoading = useMemo(() => {
    return currentTalk ? isTalkLoading(currentTalk.id) : false;
  }, [currentTalk, isTalkLoading]);

  // 新しいメッセージ送信ハンドラー（キューイング対応）
  const handleSendMessage = useCallback(
    async (message: string) => {
      if (!message.trim()) return;

      // Create new talk if none exists
      let activeTalk = currentTalk;
      if (!activeTalk) {
        const defaultTitle = projectName || getDefaultTitleFromPath(workingDir);
        activeTalk = await createTalk(defaultTitle, workingDir);
        onTalkChange(activeTalk.id);
      }

      // トークがローディング中の場合はキューに追加
      if (isTalkLoading(activeTalk.id)) {
        setMessageQueue((prev) => [...prev, message]);
        // キューに追加した後で入力と下書きをクリア
        setInput("");
        clearDraftMessage(activeTalk.id);
        return;
      }

      // 直接送信の場合も送信後に入力と下書きをクリア
      setInput("");
      clearDraftMessage(activeTalk.id);
      await sendMessageInternal(message, activeTalk.id);
    },
    [
      currentTalk,
      createTalk,
      onTalkChange,
      projectName,
      workingDir,
      setInput,
      isTalkLoading,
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
                  isSessionLoading={isCurrentTalkLoading}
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
