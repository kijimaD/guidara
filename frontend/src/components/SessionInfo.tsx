import React from 'react';
import {
  Box,
  Button,
  Flex,
  Heading,
  Text,
  Badge,
  Stat,
  StatLabel,
  StatNumber,
  StatGroup,
  VStack,
  HStack,
  Input,
  FormControl,
  FormLabel,
  Icon,
  useDisclosure,
  Card,
  CardBody,
  List,
  ListItem,
} from '@chakra-ui/react';
import { FiFolder, FiSettings, FiInfo } from 'react-icons/fi';
import type { Session } from '../types/api';
import { getSessionDisplayTitle } from '../utils/sessionUtils';

interface SessionInfoProps {
  session?: Session;
  projectName: string;
  workingDir: string;
  onProjectNameChange: (name: string) => void;
  onWorkingDirChange: (dir: string) => void;
  onTitleChange?: (sessionId: string, newTitle: string) => void;
}

const SessionInfo: React.FC<SessionInfoProps> = ({
  session,
  projectName,
  workingDir,
  onProjectNameChange,
  onWorkingDirChange,
  onTitleChange,
}) => {
  const { isOpen: showSettings, onToggle: toggleSettings } = useDisclosure();


  const handleTitleSubmit = (newTitle: string) => {
    console.log('handleTitleSubmit called with:', newTitle);
    console.log('session:', session);
    console.log('onTitleChange:', onTitleChange);
    if (session && onTitleChange) {
      console.log('Calling onTitleChange with sessionId:', session.id, 'and title:', newTitle);
      onTitleChange(session.id, newTitle);
    }
  };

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

  return (
    <Card mb={6}>
      <CardBody>
        <Flex justify="space-between" align="flex-start" gap={4}>
          {/* Session Info */}
          <Box flex="1">
            {session ? (
              <VStack align="stretch" gap={3}>
                <HStack>
                  <VStack align="start" flex="1" spacing={2}>
                    <Text 
                      fontSize="xl"
                      fontWeight="bold"
                      color="gray.800"
                    >
                      {getSessionDisplayTitle(session.title, session.workingDir)}
                    </Text>
                    <Input
                      size="sm"
                      placeholder="New title"
                      defaultValue={getSessionDisplayTitle(session.title, session.workingDir)}
                      onChange={(e) => {
                        handleTitleSubmit(e.target.value);
                      }}
                    />
                  </VStack>
                  <Badge colorScheme="blue" variant="subtle">
                    #{session.id.split('-')[0]}
                  </Badge>
                </HStack>
                
                <StatGroup>
                  <Stat>
                    <StatLabel>Turns</StatLabel>
                    <StatNumber>{session.totalTurns}</StatNumber>
                  </Stat>
                  <Stat>
                    <StatLabel>Cost</StatLabel>
                    <StatNumber>{formatCost(session.totalCost)}</StatNumber>
                  </Stat>
                  <Stat>
                    <StatLabel>Started</StatLabel>
                    <StatNumber fontSize="sm">{formatDate(session.createdAt)}</StatNumber>
                  </Stat>
                </StatGroup>

                <HStack bg="gray.50" p={2} rounded="md" border="1px" borderColor="gray.200">
                  <Icon as={FiFolder} color="gray.600" />
                  <Text fontSize="sm" fontFamily="mono" color="gray.700" noOfLines={1}>
                    {session.workingDir}
                  </Text>
                </HStack>
              </VStack>
            ) : (
              <VStack gap={2} textAlign="center" py={4}>
                <Heading size="md" color="gray.600">
                  No Active Session
                </Heading>
                <Text color="gray.500">
                  Start a new conversation with Claude Code
                </Text>
              </VStack>
            )}
          </Box>

          {/* Action Buttons */}
          <VStack gap={2}>
            <Button
              variant={showSettings ? "solid" : "outline"}
              colorScheme="gray"
              size="sm"
              onClick={toggleSettings}
            >
              <FiSettings />
              Settings
            </Button>
          </VStack>
        </Flex>

        {/* Settings Panel */}
        {showSettings && (
          <Box mt={4} p={4} bg="gray.50" rounded="md" border="1px" borderColor="gray.200">
            <VStack gap={4} align="stretch">
              <FormControl>
                <FormLabel fontSize="sm">Session Title</FormLabel>
                <Input
                  value={projectName}
                  onChange={(e) => onProjectNameChange(e.target.value)}
                  placeholder={getSessionDisplayTitle('', workingDir)}
                  size="sm"
                  bg="white"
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
                  bg="white"
                />
              </FormControl>
              
              <Box bg="blue.50" p={3} rounded="md" border="1px" borderColor="blue.200">
                <HStack mb={2}>
                  <Icon as={FiInfo} color="blue.600" />
                  <Text fontSize="sm" fontWeight="bold" color="blue.800">
                    Tips:
                  </Text>
                </HStack>
                <List fontSize="xs" color="blue.700">
                  <ListItem>Set a session title to organize your conversations</ListItem>
                  <ListItem>Default title is based on the working directory name</ListItem>
                  <ListItem>Working directory determines where Claude Code runs commands</ListItem>
                  <ListItem>Use absolute paths for working directory</ListItem>
                </List>
              </Box>
            </VStack>
          </Box>
        )}
      </CardBody>
    </Card>
  );
};

export default SessionInfo;