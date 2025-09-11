import React, { useState, useEffect } from "react";
import {
  Box,
  Flex,
  Heading,
  Text,
  Badge,
  VStack,
  HStack,
  Input,
  Icon,
} from "@chakra-ui/react";
import { FiFolder, FiEdit3 } from "react-icons/fi";
import type { Session } from "../types/api";
import { getSessionDisplayTitle } from "../utils/sessionUtils";

interface SessionInfoProps {
  session?: Session;
  workingDir: string;
  onWorkingDirChange: (dir: string) => void;
  onTitleChange?: (sessionId: string, newTitle: string) => void;
}

const SessionInfo: React.FC<SessionInfoProps> = ({
  session,
  workingDir: _workingDir,
  onWorkingDirChange: _onWorkingDirChange,
  onTitleChange,
}) => {
  const [currentTitle, setCurrentTitle] = useState("");

  // Update local state when session changes
  useEffect(() => {
    if (session) {
      setCurrentTitle(
        getSessionDisplayTitle(session.title, session.workingDir),
      );
    } else {
      setCurrentTitle("");
    }
  }, [session]);

  const handleTitleChange = (newTitle: string) => {
    setCurrentTitle(newTitle);
    if (session && onTitleChange) {
      onTitleChange(session.id, newTitle);
    }
  };

  return (
    <Box mb={1}>
      <Flex
        justify="space-between"
        align="center"
        gap={1}
        p={1}
        bg="white"
        rounded="sm"
        border="1px"
        borderColor="gray.200"
        minH="12"
      >
        {session ? (
          <>
            {/* Editable Title - Left side */}
            <HStack flex="1" minW={0} spacing={1}>
              <Input
                size="xs"
                value={currentTitle}
                onChange={(e) => {
                  handleTitleChange(e.target.value);
                }}
                fontSize="xs"
                fontWeight="semibold"
                h="6"
                px="1"
                bg="transparent"
                border="none"
                borderRadius="0"
                _hover={{
                  bg: "gray.50",
                  borderRadius: "sm",
                }}
                _focus={{
                  bg: "white",
                  border: "1px",
                  borderColor: "blue.400",
                  borderRadius: "sm",
                  boxShadow: "0 0 0 1px var(--chakra-colors-blue-400)",
                  outline: "none",
                }}
                w="100%"
                variant="unstyled"
                placeholder="Enter session title"
                cursor="text"
              />
              <Icon
                as={FiEdit3}
                boxSize="2.5"
                color="gray.400"
                _hover={{ color: "gray.600" }}
                cursor="text"
              />
            </HStack>

            {/* Stats - Center */}
            <HStack spacing={1} fontSize="xs" color="gray.600" flexShrink={0}>
              <Text>{session.totalTurns}t</Text>
            </HStack>

            {/* Working Directory - Center Right */}
            <HStack
              spacing={1}
              fontSize="xs"
              color="gray.600"
              flexShrink={0}
              minW={0}
            >
              <Icon as={FiFolder} boxSize="3" />
              <Text fontFamily="mono" noOfLines={1} maxW="20">
                {session.workingDir.split("/").pop() || session.workingDir}
              </Text>
            </HStack>

            {/* Badge - Right side */}
            <HStack spacing={1} flexShrink={0}>
              <Badge colorScheme="blue" variant="subtle" fontSize="xs" px="1">
                #{session.id.split("-")[0]}
              </Badge>
            </HStack>
          </>
        ) : (
          <VStack spacing={0} textAlign="center" flex="1" py="1">
            <Heading size="xs" color="gray.600">
              No Active Session
            </Heading>
            <Text fontSize="xs" color="gray.500">
              Start a new conversation
            </Text>
          </VStack>
        )}
      </Flex>
    </Box>
  );
};

export default SessionInfo;
