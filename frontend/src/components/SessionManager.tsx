import React, { useState } from "react";
import { useSession } from "../contexts/SessionContext";
import {
  Box,
  VStack,
  HStack,
  Input,
  Text,
  Heading,
  Badge,
  Select,
  Card,
  CardBody,
  Flex,
  IconButton,
} from "@chakra-ui/react";
import { FiTrash2, FiClock, FiDollarSign } from "react-icons/fi";
import { getSessionDisplayTitle } from "../utils/sessionUtils";

interface SessionManagerProps {
  onSessionSelect: (sessionId: string) => void;
  currentSessionId?: string;
}

const SessionManager: React.FC<SessionManagerProps> = ({
  onSessionSelect,
  currentSessionId,
}) => {
  const { sessions, deleteSession } = useSession();
  const [filter, setFilter] = useState("");
  const [sortBy, setSortBy] = useState<"lastActivity" | "createdAt">(
    "lastActivity",
  );

  const formatDate = (date: Date): string => {
    return date.toLocaleDateString("en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  };

  const filteredAndSortedSessions = sessions
    .filter((session) => {
      if (!filter.trim()) return true;
      const searchTerm = filter.toLowerCase();
      const displayTitle = getSessionDisplayTitle(
        session.title,
        session.workingDir,
      );
      return (
        displayTitle.toLowerCase().includes(searchTerm) ||
        session.workingDir.toLowerCase().includes(searchTerm) ||
        session.id.toLowerCase().includes(searchTerm)
      );
    })
    .sort((a, b) => {
      switch (sortBy) {
        case "lastActivity":
          return (
            new Date(b.lastActivity).getTime() -
            new Date(a.lastActivity).getTime()
          );
        case "createdAt":
          return (
            new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
          );
        default:
          return 0;
      }
    });

  const totalSessions = sessions.length;
  const totalTurns = sessions.reduce(
    (sum, session) => sum + session.totalTurns,
    0,
  );

  const handleDeleteSession = (sessionId: string, event: React.MouseEvent) => {
    event.stopPropagation();
    if (
      window.confirm(
        "Are you sure you want to delete this session? This action cannot be undone.",
      )
    ) {
      deleteSession(sessionId);
    }
  };

  return (
    <Box>
      <VStack gap={6} align="stretch">
        {/* Header with Stats */}
        <Card>
          <CardBody>
            <VStack gap={4} align="stretch">
              <Heading size="lg" color="gray.800">
                Session Manager
              </Heading>
              <HStack justify="space-around">
                <VStack>
                  <Text fontSize="sm" color="gray.600">
                    Sessions
                  </Text>
                  <Text fontSize="xl" fontWeight="bold">
                    {totalSessions}
                  </Text>
                </VStack>
                <VStack>
                  <Text fontSize="sm" color="gray.600">
                    Total Turns
                  </Text>
                  <Text fontSize="xl" fontWeight="bold">
                    {totalTurns}
                  </Text>
                </VStack>
                <VStack>
                  <Text fontSize="sm" color="gray.600">
                    Total Cost
                  </Text>
                  <Text fontSize="xl" fontWeight="bold">
                    -
                  </Text>
                </VStack>
              </HStack>
            </VStack>
          </CardBody>
        </Card>

        {/* Controls */}
        <HStack gap={4}>
          <Input
            placeholder="Search sessions..."
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            flex="1"
          />
          <Box minW="200px">
            <Select
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value as any)}
            >
              <option value="lastActivity">Last Activity</option>
              <option value="createdAt">Created</option>
            </Select>
          </Box>
        </HStack>

        {/* Session List */}
        <VStack gap={4} align="stretch">
          {filteredAndSortedSessions.length === 0 ? (
            <Card>
              <CardBody textAlign="center" py={8}>
                {filter.trim() ? (
                  <Text color="gray.500">
                    No sessions match your search criteria.
                  </Text>
                ) : (
                  <VStack gap={2}>
                    <Heading size="md" color="gray.600">
                      No Sessions Yet
                    </Heading>
                    <Text color="gray.500">
                      Start a new conversation to create your first session.
                    </Text>
                  </VStack>
                )}
              </CardBody>
            </Card>
          ) : (
            filteredAndSortedSessions.map((session) => (
              <Card
                key={session.id}
                variant={currentSessionId === session.id ? "filled" : "outline"}
                bg={currentSessionId === session.id ? "blue.50" : "white"}
                borderColor={
                  currentSessionId === session.id ? "blue.300" : "gray.200"
                }
                cursor="pointer"
                onClick={() => onSessionSelect(session.id)}
                _hover={{
                  bg: currentSessionId === session.id ? "blue.100" : "gray.50",
                }}
              >
                <CardBody>
                  <VStack align="stretch" gap={3}>
                    {/* Header */}
                    <Flex justify="space-between" align="center">
                      <HStack>
                        <Heading size="md" color="gray.800">
                          {getSessionDisplayTitle(
                            session.title,
                            session.workingDir,
                          )}
                        </Heading>
                        <Badge variant="outline" colorScheme="gray">
                          #{session.id.split("-")[0]}
                        </Badge>
                        {currentSessionId === session.id && (
                          <Badge colorScheme="blue" variant="solid">
                            Active
                          </Badge>
                        )}
                      </HStack>
                      <IconButton
                        aria-label="Delete session"
                        size="sm"
                        variant="ghost"
                        colorScheme="red"
                        onClick={(e) => handleDeleteSession(session.id, e)}
                      >
                        <FiTrash2 />
                      </IconButton>
                    </Flex>

                    {/* Working Directory */}
                    <HStack
                      bg="gray.50"
                      p={2}
                      rounded="md"
                      border="1px"
                      borderColor="gray.200"
                    >
                      <Text
                        fontSize="sm"
                        fontFamily="mono"
                        color="gray.700"
                        noOfLines={1}
                      >
                        📁 {session.workingDir}
                      </Text>
                    </HStack>

                    {/* Metadata */}
                    <HStack
                      justify="space-between"
                      fontSize="sm"
                      color="gray.600"
                    >
                      <VStack align="start" gap={1}>
                        <HStack>
                          <FiClock />
                          <Text>Created: {formatDate(session.createdAt)}</Text>
                        </HStack>
                        <Text>
                          Last active: {formatDate(session.lastActivity)}
                        </Text>
                      </VStack>
                      <VStack align="end" gap={1}>
                        <Text>{session.totalTurns} turns</Text>
                        <HStack>
                          <FiDollarSign />
                          <Text fontWeight="medium">-</Text>
                        </HStack>
                      </VStack>
                    </HStack>

                    {/* Last Message Preview */}
                    {session.conversationHistory.length > 0 && (
                      <Box
                        bg="gray.50"
                        p={2}
                        rounded="md"
                        border="1px"
                        borderColor="gray.200"
                      >
                        <Text
                          fontSize="xs"
                          color="gray.600"
                          fontWeight="bold"
                          mb={1}
                        >
                          Last message:
                        </Text>
                        <Text fontSize="sm" color="gray.700" noOfLines={2}>
                          {session.conversationHistory[
                            session.conversationHistory.length - 1
                          ].prompt.substring(0, 120)}
                          {session.conversationHistory[
                            session.conversationHistory.length - 1
                          ].prompt.length > 120
                            ? "..."
                            : ""}
                        </Text>
                      </Box>
                    )}
                  </VStack>
                </CardBody>
              </Card>
            ))
          )}
        </VStack>
      </VStack>
    </Box>
  );
};

export default SessionManager;
