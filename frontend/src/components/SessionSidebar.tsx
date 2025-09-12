import React, { useState, useCallback } from "react";
import {
  Heading,
  Box,
  VStack,
  Button,
  Text,
  Flex,
  Badge,
  IconButton,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  Input,
  FormControl,
  FormLabel,
  HStack,
  Spinner,
  Checkbox,
} from "@chakra-ui/react";
import { FiPlus, FiTrash2, FiFolder, FiSettings } from "react-icons/fi";
import { useTalk } from "../contexts/TalkContext";
import { getTalkDisplayTitle } from "../utils/talkUtils";
import DirectorySelector from "./DirectorySelector";

interface SessionSidebarProps {
  currentTalkId?: string;
  onTalkSelect: (talkId: string) => void;
  onNewTalk: () => void;
  workingDir: string;
  projectName: string;
  onProjectNameChange: (name: string) => void;
  onWorkingDirChange: (dir: string) => void;
  isMobile?: boolean;
}

const SessionSidebar: React.FC<SessionSidebarProps> = ({
  currentTalkId,
  onTalkSelect,
  onNewTalk,
  workingDir,
  projectName,
  onProjectNameChange,
  onWorkingDirChange,
  isMobile = false,
}) => {
  const {
    talks,
    deleteTalk,
    isTalkLoading,
    currentTalk,
    updateTalkAllowDangerous,
  } = useTalk();
  const {
    isOpen: isSettingsOpen,
    onOpen: onSettingsOpen,
    onClose: onSettingsClose,
  } = useDisclosure();
  const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);
  const [showDirectorySelector, setShowDirectorySelector] = useState(false);

  // 危険な操作を許可するチェックボックスの変更ハンドラー
  const handleDangerousChange = useCallback(
    async (checked: boolean) => {
      if (currentTalk) {
        try {
          await updateTalkAllowDangerous(currentTalk.id, checked);
        } catch (error) {
          console.error("Failed to update talk allow dangerous:", error);
        }
      }
    },
    [currentTalk, updateTalkAllowDangerous],
  );

  const formatDate = (date: Date): string => {
    return date.toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  };

  const handleDeleteTalk = (talkId: string) => {
    deleteTalk(talkId);
    setDeleteConfirmId(null);

    // If the deleted talk was the current one, clear the selection
    if (currentTalkId === talkId) {
      // Don't automatically select another talk, let user choose
    }
  };

  // Sort talks by last activity (most recent first)
  const sortedTalks = [...talks].sort(
    (a, b) =>
      new Date(b.lastActivity).getTime() - new Date(a.lastActivity).getTime(),
  );

  return (
    <>
      <Box
        width={isMobile ? "100%" : "320px"}
        height={isMobile ? "100%" : "100vh"}
        bg="gray.50"
        borderRight={isMobile ? "none" : "1px"}
        borderColor="gray.200"
        overflowY="auto"
      >
        <VStack spacing={0} align="stretch">
          {/* Header */}
          <Box p={4} borderColor="gray.200" bg="white">
            <Flex justify="space-between" align="center">
              <Heading size="lg">Guidara</Heading>
              <HStack>
                <IconButton
                  aria-label="Settings"
                  icon={<FiSettings />}
                  size="sm"
                  variant="ghost"
                  onClick={onSettingsOpen}
                />
                <Button
                  leftIcon={<FiPlus />}
                  size="sm"
                  colorScheme="blue"
                  onClick={onNewTalk}
                >
                  New
                </Button>
              </HStack>
            </Flex>
          </Box>

          {/* Session List */}
          <VStack align="stretch" px={2}>
            {sortedTalks.length === 0 ? (
              <Box textAlign="center">
                <Text color="gray.500" fontSize="sm">
                  No talks yet
                </Text>
                <Text color="gray.400" fontSize="xs" mt={1}>
                  Click "New" to start a conversation
                </Text>
              </Box>
            ) : (
              sortedTalks.map((talk) => (
                <Box
                  key={talk.id}
                  p={3}
                  rounded="md"
                  cursor="pointer"
                  bg={currentTalkId === talk.id ? "blue.50" : "white"}
                  border="1px"
                  borderColor={
                    currentTalkId === talk.id ? "blue.200" : "gray.200"
                  }
                  _hover={{
                    bg:
                      currentTalkId === talk.id ? "blue.100" : "gray.50",
                    borderColor:
                      currentTalkId === talk.id ? "blue.300" : "gray.300",
                  }}
                  onClick={() => onTalkSelect(talk.id)}
                  position="relative"
                  role="group"
                >
                  <Flex justify="space-between" align="flex-start">
                    <VStack align="stretch" flex="1" spacing={2}>
                      <Text
                        fontSize="sm"
                        fontWeight="medium"
                        noOfLines={2}
                        color="gray.800"
                      >
                        {getTalkDisplayTitle(
                          talk.title,
                          talk.workingDir,
                        )}
                      </Text>

                      <HStack spacing={2} fontSize="xs" color="gray.500">
                        <FiFolder />
                        <Text noOfLines={1} fontFamily="mono" flex="1">
                          {talk.workingDir}
                        </Text>
                      </HStack>

                      <HStack
                        justify="space-between"
                        fontSize="xs"
                        color="gray.500"
                      >
                        <Text>{talk.totalTurns} turns</Text>
                        <Text color="gray.400">
                          {formatDate(talk.lastActivity)}
                        </Text>
                      </HStack>
                    </VStack>

                    <IconButton
                      aria-label="Delete talk"
                      icon={<FiTrash2 />}
                      size="xs"
                      variant="ghost"
                      colorScheme="red"
                      opacity={0}
                      _groupHover={{ opacity: 1 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        setDeleteConfirmId(talk.id);
                      }}
                    />
                  </Flex>

                  {/* Status badge - only show when processing */}
                  {isTalkLoading(talk.id) && (
                    <Badge
                      position="absolute"
                      top="2px"
                      right="2px"
                      size="xs"
                      colorScheme="orange"
                      variant="solid"
                      display="flex"
                      alignItems="center"
                      gap={1}
                    >
                      <Spinner size="xs" />
                      Processing...
                    </Badge>
                  )}
                </Box>
              ))
            )}
          </VStack>
        </VStack>
      </Box>

      {/* Settings Modal */}
      <Modal isOpen={isSettingsOpen} onClose={onSettingsClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Talk Settings</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4} align="stretch">
              <FormControl>
                <FormLabel fontSize="sm">Project Name</FormLabel>
                <Input
                  value={projectName}
                  onChange={(e) => onProjectNameChange(e.target.value)}
                  placeholder="Enter project name"
                  size="sm"
                />
              </FormControl>

              <FormControl>
                <FormLabel fontSize="sm">Working Directory</FormLabel>
                <HStack>
                  <Input
                    value={workingDir}
                    onChange={(e) => onWorkingDirChange(e.target.value)}
                    placeholder="/path/to/project"
                    size="sm"
                    fontFamily="mono"
                    flex="1"
                  />
                  <Button
                    size="sm"
                    onClick={() =>
                      setShowDirectorySelector(!showDirectorySelector)
                    }
                    variant="outline"
                  >
                    Browse
                  </Button>
                </HStack>
              </FormControl>

              {showDirectorySelector && (
                <Box
                  border="1px"
                  borderColor="gray.200"
                  rounded="md"
                  p={3}
                  maxH="300px"
                  overflowY="auto"
                >
                  <DirectorySelector
                    selectedPath={workingDir}
                    onPathChange={(path) => {
                      onWorkingDirChange(path);
                      setShowDirectorySelector(false);
                    }}
                  />
                </Box>
              )}

              {/* 危険な操作チェックボックス */}
              <FormControl>
                <FormLabel fontSize="sm">トーク設定</FormLabel>
                <Checkbox
                  isChecked={currentTalk?.allowDangerous || false}
                  onChange={(e) => handleDangerousChange(e.target.checked)}
                  colorScheme="red"
                  size="sm"
                  isDisabled={!currentTalk}
                >
                  <Text fontSize="sm" color="red.600" fontWeight="medium">
                    危険な操作を許可する
                  </Text>
                </Checkbox>
                {!currentTalk && (
                  <Text fontSize="xs" color="gray.500" mt={1}>
                    トークを選択してください
                  </Text>
                )}
              </FormControl>

              <Box
                bg="blue.50"
                p={3}
                rounded="md"
                border="1px"
                borderColor="blue.200"
              >
                <Text fontSize="sm" color="blue.800" mb={2}>
                  <strong>Tips:</strong>
                </Text>
                <VStack
                  align="start"
                  spacing={1}
                  fontSize="xs"
                  color="blue.700"
                >
                  <Text>• Project name is used as default talk title</Text>
                  <Text>• Working directory determines where commands run</Text>
                  <Text>
                    • Use "Browse" to select from available directories
                  </Text>
                  <Text>
                    •
                    危険な操作を許可すると、システムファイルの変更などが可能になります
                  </Text>
                </VStack>
              </Box>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button colorScheme="blue" onClick={onSettingsClose}>
              Done
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal
        isOpen={deleteConfirmId !== null}
        onClose={() => setDeleteConfirmId(null)}
        size="sm"
      >
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Delete Talk</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <Text>
              Are you sure you want to delete this talk? This action cannot
              be undone.
            </Text>
          </ModalBody>
          <ModalFooter>
            <Button
              variant="ghost"
              mr={3}
              onClick={() => setDeleteConfirmId(null)}
            >
              Cancel
            </Button>
            <Button
              colorScheme="red"
              onClick={() =>
                deleteConfirmId && handleDeleteTalk(deleteConfirmId)
              }
            >
              Delete
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </>
  );
};

export default SessionSidebar;
