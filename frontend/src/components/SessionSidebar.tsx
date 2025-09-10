import React, { useState } from 'react';
import {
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
} from '@chakra-ui/react';
import { FiPlus, FiTrash2, FiFolder, FiSettings } from 'react-icons/fi';
import { useSession } from '../contexts/SessionContext';
import { getSessionDisplayTitle } from '../utils/sessionUtils';

interface SessionSidebarProps {
  currentSessionId?: string;
  onSessionSelect: (sessionId: string) => void;
  onNewSession: () => void;
  workingDir: string;
  projectName: string;
  onProjectNameChange: (name: string) => void;
  onWorkingDirChange: (dir: string) => void;
}

const SessionSidebar: React.FC<SessionSidebarProps> = ({
  currentSessionId,
  onSessionSelect,
  onNewSession,
  workingDir,
  projectName,
  onProjectNameChange,
  onWorkingDirChange,
}) => {
  const { sessions, deleteSession } = useSession();
  const { isOpen: isSettingsOpen, onOpen: onSettingsOpen, onClose: onSettingsClose } = useDisclosure();
  const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);

  const formatCost = (usd: number): string => {
    if (usd === 0) return '$0.00';
    if (usd < 0.01) return `$${usd.toFixed(4)}`;
    return `$${usd.toFixed(3)}`;
  };

  const formatDate = (date: Date): string => {
    return date.toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const handleDeleteSession = (sessionId: string) => {
    deleteSession(sessionId);
    setDeleteConfirmId(null);
    
    // If the deleted session was the current one, clear the selection
    if (currentSessionId === sessionId) {
      // Don't automatically select another session, let user choose
    }
  };

  // Sort sessions by last activity (most recent first)
  const sortedSessions = [...sessions].sort((a, b) => 
    new Date(b.lastActivity).getTime() - new Date(a.lastActivity).getTime()
  );

  return (
    <>
      <Box
        width="320px"
        height="100vh"
        bg="gray.50"
        borderRight="1px"
        borderColor="gray.200"
        overflowY="auto"
      >
        <VStack spacing={0} align="stretch">
          {/* Header */}
          <Box p={4} borderBottom="1px" borderColor="gray.200" bg="white">
            <Flex justify="space-between" align="center" mb={3}>
              <Text fontSize="lg" fontWeight="bold" color="gray.800">
                Sessions
              </Text>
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
                  onClick={onNewSession}
                >
                  New
                </Button>
              </HStack>
            </Flex>
            
            {/* Current working directory indicator */}
            <HStack spacing={2} fontSize="sm" color="gray.600">
              <FiFolder />
              <Text noOfLines={1} fontFamily="mono">
                {workingDir}
              </Text>
            </HStack>
          </Box>

          {/* Session List */}
          <VStack spacing={1} align="stretch" p={2}>
            {sortedSessions.length === 0 ? (
              <Box p={6} textAlign="center">
                <Text color="gray.500" fontSize="sm">
                  No sessions yet
                </Text>
                <Text color="gray.400" fontSize="xs" mt={1}>
                  Click "New" to start a conversation
                </Text>
              </Box>
            ) : (
              sortedSessions.map((session) => (
                <Box
                  key={session.id}
                  p={3}
                  rounded="md"
                  cursor="pointer"
                  bg={currentSessionId === session.id ? 'blue.50' : 'white'}
                  border="1px"
                  borderColor={currentSessionId === session.id ? 'blue.200' : 'gray.200'}
                  _hover={{
                    bg: currentSessionId === session.id ? 'blue.100' : 'gray.50',
                    borderColor: currentSessionId === session.id ? 'blue.300' : 'gray.300',
                  }}
                  onClick={() => onSessionSelect(session.id)}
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
                        {getSessionDisplayTitle(session.title, session.workingDir)}
                      </Text>
                      
                      <HStack justify="space-between" fontSize="xs" color="gray.500">
                        <Text>{session.totalTurns} turns</Text>
                        <Text>{formatCost(session.totalCost)}</Text>
                      </HStack>
                      
                      <Text fontSize="xs" color="gray.400">
                        {formatDate(session.lastActivity)}
                      </Text>
                    </VStack>
                    
                    <IconButton
                      aria-label="Delete session"
                      icon={<FiTrash2 />}
                      size="xs"
                      variant="ghost"
                      colorScheme="red"
                      opacity={0}
                      _groupHover={{ opacity: 1 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        setDeleteConfirmId(session.id);
                      }}
                    />
                  </Flex>
                  
                  {currentSessionId === session.id && (
                    <Badge
                      position="absolute"
                      top="2px"
                      right="2px"
                      size="xs"
                      colorScheme="blue"
                      variant="solid"
                    >
                      Active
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
          <ModalHeader>Session Settings</ModalHeader>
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
                <Input
                  value={workingDir}
                  onChange={(e) => onWorkingDirChange(e.target.value)}
                  placeholder="/path/to/project"
                  size="sm"
                  fontFamily="mono"
                />
              </FormControl>
              
              <Box bg="blue.50" p={3} rounded="md" border="1px" borderColor="blue.200">
                <Text fontSize="sm" color="blue.800" mb={2}>
                  <strong>Tips:</strong>
                </Text>
                <VStack align="start" spacing={1} fontSize="xs" color="blue.700">
                  <Text>• Project name is used as default session title</Text>
                  <Text>• Working directory determines where commands run</Text>
                  <Text>• Use absolute paths for working directory</Text>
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
          <ModalHeader>Delete Session</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <Text>
              Are you sure you want to delete this session? This action cannot be undone.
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
              onClick={() => deleteConfirmId && handleDeleteSession(deleteConfirmId)}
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