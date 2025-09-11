import React, { useState, useEffect } from "react";
import {
  Box,
  Flex,
  Text,
  VStack,
  Button,
  Center,
  useDisclosure,
  useBreakpointValue,
  IconButton,
  Drawer,
  DrawerBody,
  DrawerOverlay,
  DrawerContent,
  DrawerCloseButton,
} from "@chakra-ui/react";
import { FiMessageSquare, FiPlus, FiMenu } from "react-icons/fi";
import SessionSidebar from "./SessionSidebar";
import ChatInterface from "./ChatInterface";
import NewSessionDialog from "./NewSessionDialog";
import { useSession } from "../contexts/SessionContext";

const MainLayout: React.FC = () => {
  const { sessions, createSession, getSession, updateSession } = useSession();
  const [currentSessionId, setCurrentSessionId] = useState<
    string | undefined
  >();
  const {
    isOpen: isNewSessionOpen,
    onOpen: onNewSessionOpen,
    onClose: onNewSessionClose,
  } = useDisclosure();
  const {
    isOpen: isSidebarOpen,
    onOpen: onSidebarOpen,
    onClose: onSidebarClose,
  } = useDisclosure();
  
  // レスポンシブ対応：デスクトップかモバイルかを判定
  const isMobile = useBreakpointValue({ base: true, md: false });

  // Auto-select the most recent session on first load
  useEffect(() => {
    if (!currentSessionId && sessions.length > 0) {
      const mostRecentSession = [...sessions].sort(
        (a, b) =>
          new Date(b.lastActivity).getTime() -
          new Date(a.lastActivity).getTime(),
      )[0];
      setCurrentSessionId(mostRecentSession.id);
    }
  }, [sessions, currentSessionId]);

  const handleSessionSelect = (sessionId: string) => {
    setCurrentSessionId(sessionId);
  };

  const handleNewSession = () => {
    onNewSessionOpen();
  };

  const handleCreateSession = async (
    projectName: string,
    workingDir: string,
  ) => {
    const newSession = await createSession(projectName, workingDir);
    setCurrentSessionId(newSession.id);
  };

  // Get current session
  const currentSession = currentSessionId
    ? getSession(currentSessionId)
    : undefined;

  const handleSessionChange = (sessionId: string | undefined) => {
    setCurrentSessionId(sessionId);
  };

  const EmptyState: React.FC = () => (
    <Center height="100%" bg="gray.50">
      <VStack spacing={6} textAlign="center" maxW={{ base: "350px", md: "400px" }} px={{ base: 4, md: 0 }}>
        <Box p={6} rounded="full" bg="blue.50" color="blue.500">
          <FiMessageSquare size={48} />
        </Box>

        <VStack spacing={3}>
          <Text fontSize="xl" fontWeight="bold" color="gray.700">
            Welcome to Guidara
          </Text>
          <Text color="gray.500" lineHeight="1.6">
            Start a new conversation with Claude Code by creating a session.
            Your conversations will appear in the sidebar for easy access.
          </Text>
        </VStack>

        <Button
          leftIcon={<FiPlus />}
          colorScheme="blue"
          size="lg"
          onClick={handleNewSession}
        >
          Start New Session
        </Button>

        <Box
          bg="blue.50"
          p={4}
          rounded="md"
          border="1px"
          borderColor="blue.200"
          w="100%"
        >
          <Text fontSize="sm" color="blue.800" fontWeight="medium" mb={2}>
            Quick Tips:
          </Text>
          <VStack align="start" spacing={1} fontSize="sm" color="blue.700">
            <Text>• Set your working directory in settings</Text>
            <Text>• Sessions are automatically saved locally</Text>
            <Text>• Click on any session to resume conversation</Text>
          </VStack>
        </Box>
      </VStack>
    </Center>
  );

  const sidebarComponent = (
    <SessionSidebar
      currentSessionId={currentSessionId}
      onSessionSelect={(sessionId) => {
        handleSessionSelect(sessionId);
        if (isMobile) {
          onSidebarClose(); // モバイルでセッション選択時にサイドバーを閉じる
        }
      }}
      onNewSession={() => {
        handleNewSession();
        if (isMobile) {
          onSidebarClose(); // モバイルで新規セッション作成時にサイドバーを閉じる
        }
      }}
      workingDir={currentSession?.workingDir || "/tmp"}
      projectName={currentSession?.title || ""}
      onProjectNameChange={(name) => {
        if (currentSession) {
          updateSession(currentSession.id, { title: name });
        }
      }}
      onWorkingDirChange={(dir) => {
        if (currentSession) {
          updateSession(currentSession.id, { workingDir: dir });
        }
      }}
      isMobile={isMobile}
    />
  );

  return (
    <Flex height="100vh" bg="white">
      {/* デスクトップ用固定サイドバー */}
      {!isMobile && sidebarComponent}

      {/* メインコンテンツエリア */}
      <Flex flex="1" direction="column" position="relative">
        {/* モバイル用ヘッダー */}
        {isMobile && (
          <Box
            p={3}
            bg="white"
            borderBottom="1px"
            borderColor="gray.200"
            display="flex"
            alignItems="center"
            justifyContent="space-between"
          >
            <IconButton
              aria-label="Open sidebar"
              icon={<FiMenu />}
              onClick={onSidebarOpen}
              variant="ghost"
              size="sm"
            />
            <Text fontSize="lg" fontWeight="bold">
              Guidara
            </Text>
            <Button
              leftIcon={<FiPlus />}
              size="sm"
              colorScheme="blue"
              onClick={handleNewSession}
            >
              New
            </Button>
          </Box>
        )}

        {/* チャットエリア */}
        <Box flex="1" position="relative">
          {currentSessionId ? (
            <ChatInterface
              sessionId={currentSessionId}
              onSessionChange={handleSessionChange}
            />
          ) : (
            <EmptyState />
          )}
        </Box>
      </Flex>

      {/* モバイル用ドロワーサイドバー */}
      {isMobile && (
        <Drawer
          isOpen={isSidebarOpen}
          placement="left"
          onClose={onSidebarClose}
          size="sm"
        >
          <DrawerOverlay />
          <DrawerContent>
            <DrawerCloseButton />
            <DrawerBody p={0}>
              {sidebarComponent}
            </DrawerBody>
          </DrawerContent>
        </Drawer>
      )}

      {/* 新規セッションダイアログ */}
      <NewSessionDialog
        isOpen={isNewSessionOpen}
        onClose={onNewSessionClose}
        onCreate={handleCreateSession}
      />
    </Flex>
  );
};

export default MainLayout;
