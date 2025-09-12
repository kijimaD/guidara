import React, { useEffect } from "react";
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
import NewTalkDialog from "./NewTalkDialog";
import { useTalk } from "../contexts/TalkContext";

const MainLayout: React.FC = () => {
  const { talks, createTalk, updateTalk, currentTalk, setCurrentTalkId } = useTalk();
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

  // Auto-select the most recent talk on first load
  useEffect(() => {
    if (!currentTalk && talks.length > 0) {
      const mostRecentTalk = [...talks].sort(
        (a, b) =>
          new Date(b.lastActivity).getTime() -
          new Date(a.lastActivity).getTime(),
      )[0];
      setCurrentTalkId(mostRecentTalk.id);
    }
  }, [talks, currentTalk, setCurrentTalkId]);

  const handleTalkSelect = (talkId: string) => {
    setCurrentTalkId(talkId);
  };

  const handleNewTalk = () => {
    onNewSessionOpen(); // UI state remains the same for now
  };

  const handleCreateTalk = async (
    projectName: string,
    workingDir: string,
  ) => {
    const newTalk = await createTalk(projectName, workingDir);
    setCurrentTalkId(newTalk.id);
  };


  const handleTalkChange = (talkId: string | undefined) => {
    setCurrentTalkId(talkId);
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
            Start a new conversation with Claude Code by creating a talk.
            Your conversations will appear in the sidebar for easy access.
          </Text>
        </VStack>

        <Button
          leftIcon={<FiPlus />}
          colorScheme="blue"
          size="lg"
          onClick={handleNewTalk}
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
            <Text>• Talks are automatically saved locally</Text>
            <Text>• Click on any talk to resume conversation</Text>
          </VStack>
        </Box>
      </VStack>
    </Center>
  );

  const sidebarComponent = (
    <SessionSidebar
      currentTalkId={currentTalk?.id}
      onTalkSelect={(talkId) => {
        handleTalkSelect(talkId);
        if (isMobile) {
          onSidebarClose(); // モバイルでトーク選択時にサイドバーを閉じる
        }
      }}
      onNewTalk={() => {
        handleNewTalk();
        if (isMobile) {
          onSidebarClose(); // モバイルで新規トーク作成時にサイドバーを閉じる
        }
      }}
      workingDir={currentTalk?.workingDir || "/tmp"}
      projectName={currentTalk?.title || ""}
      onProjectNameChange={(name) => {
        if (currentTalk) {
          updateTalk(currentTalk.id, { title: name });
        }
      }}
      onWorkingDirChange={(dir) => {
        if (currentTalk) {
          updateTalk(currentTalk.id, { workingDir: dir });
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
              onClick={handleNewTalk}
            >
              New
            </Button>
          </Box>
        )}

        {/* チャットエリア */}
        <Box flex="1" position="relative">
          {currentTalk ? (
            <ChatInterface
              talkId={currentTalk.id}
              onTalkChange={handleTalkChange}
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

      {/* 新規トークダイアログ */}
      <NewTalkDialog
        isOpen={isNewSessionOpen}
        onClose={onNewSessionClose}
        onCreate={handleCreateTalk}
      />
    </Flex>
  );
};

export default MainLayout;
