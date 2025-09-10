import React from 'react';
import {
  Box,
  Flex,
  Text,
  HStack,
  Spinner,
} from '@chakra-ui/react';

interface LoadingIndicatorProps {
  text?: string;
}

const LoadingIndicator: React.FC<LoadingIndicatorProps> = ({ 
  text = 'Claude is thinking...' 
}) => {
  const formatTime = (date: Date | string): string => {
    try {
      const dateObj = date instanceof Date ? date : new Date(date);
      if (isNaN(dateObj.getTime())) {
        return new Date().toLocaleTimeString('en-US', {
          hour: '2-digit',
          minute: '2-digit',
          second: '2-digit',
        });
      }
      return dateObj.toLocaleTimeString('en-US', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      });
    } catch (error) {
      return new Date().toLocaleTimeString('en-US', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      });
    }
  };

  const assistantBg = 'white';
  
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
          <Text color="gray.600" fontSize="sm">
            {text}
          </Text>
        </HStack>
      </Box>
    </Flex>
  );
};

export default LoadingIndicator;