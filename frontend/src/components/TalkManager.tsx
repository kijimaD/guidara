import React, { useState } from "react";
import { useTalk } from "../contexts/TalkContext";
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
import { getTalkDisplayTitle } from "../utils/talkUtils";

interface TalkManagerProps {
  onTalkSelect: (talkId: string) => void;
  currentTalkId?: string;
}

const TalkManager: React.FC<TalkManagerProps> = ({
  onTalkSelect,
  currentTalkId,
}) => {
  const { talks, deleteTalk } = useTalk();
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

  const filteredAndSortedTalks = talks
    .filter((talk) => {
      if (!filter.trim()) return true;
      const searchTerm = filter.toLowerCase();
      const displayTitle = getTalkDisplayTitle(
        talk.title,
        talk.workingDir,
      );
      return (
        displayTitle.toLowerCase().includes(searchTerm) ||
        talk.workingDir.toLowerCase().includes(searchTerm) ||
        talk.id.toLowerCase().includes(searchTerm)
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

  const totalTalks = talks.length;
  const totalTurns = talks.reduce(
    (sum, talk) => sum + talk.totalTurns,
    0,
  );

  const handleDeleteTalk = (talkId: string, event: React.MouseEvent) => {
    event.stopPropagation();
    if (
      window.confirm(
        "Are you sure you want to delete this talk? This action cannot be undone.",
      )
    ) {
      deleteTalk(talkId);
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
                Talk Manager
              </Heading>
              <HStack justify="space-around">
                <VStack>
                  <Text fontSize="sm" color="gray.600">
                    Talks
                  </Text>
                  <Text fontSize="xl" fontWeight="bold">
                    {totalTalks}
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
            placeholder="Search talks..."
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

        {/* Talk List */}
        <VStack gap={4} align="stretch">
          {filteredAndSortedTalks.length === 0 ? (
            <Card>
              <CardBody textAlign="center" py={8}>
                {filter.trim() ? (
                  <Text color="gray.500">
                    No talks match your search criteria.
                  </Text>
                ) : (
                  <VStack gap={2}>
                    <Heading size="md" color="gray.600">
                      No Talks Yet
                    </Heading>
                    <Text color="gray.500">
                      Start a new conversation to create your first talk.
                    </Text>
                  </VStack>
                )}
              </CardBody>
            </Card>
          ) : (
            filteredAndSortedTalks.map((talk) => (
              <Card
                key={talk.id}
                variant={currentTalkId === talk.id ? "filled" : "outline"}
                bg={currentTalkId === talk.id ? "blue.50" : "white"}
                borderColor={
                  currentTalkId === talk.id ? "blue.300" : "gray.200"
                }
                cursor="pointer"
                onClick={() => onTalkSelect(talk.id)}
                _hover={{
                  bg: currentTalkId === talk.id ? "blue.100" : "gray.50",
                }}
              >
                <CardBody>
                  <VStack align="stretch" gap={3}>
                    {/* Header */}
                    <Flex justify="space-between" align="center">
                      <HStack>
                        <Heading size="md" color="gray.800">
                          {getTalkDisplayTitle(
                            talk.title,
                            talk.workingDir,
                          )}
                        </Heading>
                        <Badge variant="outline" colorScheme="gray">
                          #{talk.id.split("-")[0]}
                        </Badge>
                        {currentTalkId === talk.id && (
                          <Badge colorScheme="blue" variant="solid">
                            Active
                          </Badge>
                        )}
                      </HStack>
                      <IconButton
                        aria-label="Delete talk"
                        size="sm"
                        variant="ghost"
                        colorScheme="red"
                        onClick={(e) => handleDeleteTalk(talk.id, e)}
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
                        📁 {talk.workingDir}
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
                          <Text>Created: {formatDate(talk.createdAt)}</Text>
                        </HStack>
                        <Text>
                          Last active: {formatDate(talk.lastActivity)}
                        </Text>
                      </VStack>
                      <VStack align="end" gap={1}>
                        <Text>{talk.totalTurns} turns</Text>
                        <HStack>
                          <FiDollarSign />
                          <Text fontWeight="medium">-</Text>
                        </HStack>
                      </VStack>
                    </HStack>

                    {/* Last Message Preview */}
                    {talk.conversationHistory.length > 0 && (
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
                          {talk.conversationHistory[
                            talk.conversationHistory.length - 1
                          ].prompt.substring(0, 120)}
                          {talk.conversationHistory[
                            talk.conversationHistory.length - 1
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

export default TalkManager;
