import React, { useState, useEffect } from "react";
import { Box, Flex, Text, HStack, Spinner, VStack, Badge } from "@chakra-ui/react";

interface LoadingIndicatorProps {
  startTime?: Date;
}

const LoadingIndicator: React.FC<LoadingIndicatorProps> = ({
  startTime,
}) => {
  const [elapsedTime, setElapsedTime] = useState(0);

  // 経過時間を1秒ごとに更新
  useEffect(() => {
    if (!startTime) return;

    const interval = setInterval(() => {
      const elapsed = Math.floor((new Date().getTime() - startTime.getTime()) / 1000);
      setElapsedTime(elapsed);
    }, 1000);

    return () => clearInterval(interval);
  }, [startTime]);

  // 経過時間を表示用にフォーマット
  const formatElapsedTime = (seconds: number): string => {
    const minutes = Math.floor(seconds / 60);
    const remainingSeconds = seconds % 60;
    return `${minutes}:${remainingSeconds.toString().padStart(2, '0')}`;
  };

  const formatTime = (date: Date | string): string => {
    try {
      const dateObj = date instanceof Date ? date : new Date(date);
      if (isNaN(dateObj.getTime())) {
        return new Date().toLocaleTimeString("en-US", {
          hour: "2-digit",
          minute: "2-digit",
          second: "2-digit",
        });
      }
      return dateObj.toLocaleTimeString("en-US", {
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
      });
    } catch (error) {
      return new Date().toLocaleTimeString("en-US", {
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
      });
    }
  };

  const assistantBg = "white";

  return (
    <Flex justify="flex-start" mb={4}>
      <Box
        maxW="80%"
        bg={assistantBg}
        color="gray.800"
        borderRadius="lg"
        p={4}
        shadow="sm"
        border="1px"
        borderColor="gray.200"
      >
        {/* Message Header */}
        <Flex justify="space-between" align="center" mb={2}>
          <Text fontSize="sm" fontWeight="bold" opacity={0.8}>
            Claude
          </Text>
          <Text fontSize="xs" opacity={0.6}>
            {formatTime(new Date())}
          </Text>
        </Flex>

        {/* Loading Content */}
        <HStack gap={3}>
          <Spinner size="sm" color="blue.500" />
          <VStack gap={1} align="flex-start" flex="1">
            <Text color="gray.600" fontSize="sm">
              Claude is thinking...
            </Text>
            {startTime && (
              <Badge colorScheme="gray" fontSize="xs">
                実行時間: {formatElapsedTime(elapsedTime)}
              </Badge>
            )}
          </VStack>
        </HStack>
      </Box>
    </Flex>
  );
};

export default LoadingIndicator;
