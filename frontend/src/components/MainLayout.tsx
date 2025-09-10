import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  Text,
  VStack,
  Button,
  Center,
} from '@chakra-ui/react';
import { FiMessageSquare, FiPlus } from 'react-icons/fi';
import SessionSidebar from './SessionSidebar';
import ChatInterface from './ChatInterface';
import { useSession } from '../contexts/SessionContext';
import { getDefaultTitleFromPath } from '../utils/sessionUtils';

const MainLayout: React.FC = () => {
  const { sessions, createSession } = useSession();
  const [currentSessionId, setCurrentSessionId] = useState<string | undefined>();
  const [workingDir, setWorkingDir] = useState('/tmp');
  const [projectName, setProjectName] = useState('');

  // Auto-select the most recent session on first load
  useEffect(() => {
    if (!currentSessionId && sessions.length > 0) {
      const mostRecentSession = [...sessions].sort((a, b) => 
        new Date(b.lastActivity).getTime() - new Date(a.lastActivity).getTime()
      )[0];
      setCurrentSessionId(mostRecentSession.id);
    }
  }, [sessions, currentSessionId]);

  const handleSessionSelect = (sessionId: string) => {
    setCurrentSessionId(sessionId);
  };

  const handleNewSession = () => {
    // Create a new session immediately
    const defaultTitle = projectName || getDefaultTitleFromPath(workingDir);
    const newSession = createSession(defaultTitle, workingDir);
    setCurrentSessionId(newSession.id);
  };

  const handleSessionChange = (sessionId: string | undefined) => {
    setCurrentSessionId(sessionId);
  };

  const EmptyState: React.FC = () => (
    <Center height="100%" bg="gray.50">
      <VStack spacing={6} textAlign="center" maxW="400px">
        <Box
          p={6}
          rounded="full"
          bg="blue.50"
          color="blue.500"
        >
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

        <Box bg="blue.50" p={4} rounded="md" border="1px" borderColor="blue.200" w="100%">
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

  return (
    <Flex height="100vh" bg="white">
      {/* Left Sidebar */}
      <SessionSidebar
        currentSessionId={currentSessionId}
        onSessionSelect={handleSessionSelect}
        onNewSession={handleNewSession}
        workingDir={workingDir}
        projectName={projectName}
        onProjectNameChange={setProjectName}
        onWorkingDirChange={setWorkingDir}
      />

      {/* Main Content Area */}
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
  );
};

export default MainLayout;