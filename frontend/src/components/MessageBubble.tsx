import React, { useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
import { oneLight, oneDark } from 'react-syntax-highlighter/dist/esm/styles/prism';
import {
  Box,
  Flex,
  Text,
  Button,
  Badge,
  HStack,
  VStack,
  useDisclosure,
  IconButton,
  Code,
} from '@chakra-ui/react';
import { FiCopy, FiChevronDown, FiChevronRight, FiClock, FiDollarSign, FiHash } from 'react-icons/fi';

interface MessageMetadata {
  duration_ms?: number;
  cost_usd?: number;
  usage?: {
    input_tokens?: number;
    output_tokens?: number;
  };
}

interface MessageBubbleProps {
  type: 'user' | 'assistant';
  content: string;
  timestamp: Date;
  isError?: boolean;
  metadata?: MessageMetadata;
}

const MessageBubble: React.FC<MessageBubbleProps> = ({
  type,
  content,
  timestamp,
  isError = false,
  metadata,
}) => {
  const [isDark] = useState(false); // TODO: Get from theme context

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

  const formatDuration = (ms: number): string => {
    if (ms < 1000) return `${ms}ms`;
    return `${(ms / 1000).toFixed(1)}s`;
  };

  const formatCost = (usd: number): string => {
    if (usd === 0) return '$0.00';
    if (usd < 0.01) return `$${usd.toFixed(4)}`;
    return `$${usd.toFixed(3)}`;
  };

  const CodeBlock = ({ language, children }: { language?: string; children: string }) => {
    const [copied, setCopied] = useState(false);

    const handleCopy = async () => {
      try {
        await navigator.clipboard.writeText(children);
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
      } catch (err) {
        console.error('Failed to copy:', err);
      }
    };

    return (
      <Box border="1px" borderColor="gray.200" borderRadius="md" overflow="hidden" my={2}>
        <Flex 
          justify="space-between" 
          align="center" 
          px={3} 
          py={2} 
          bg="gray.100" 
          borderBottom="1px" 
          borderColor="gray.200"
        >
          <Badge variant="outline" size="sm">
            {language || 'text'}
          </Badge>
          <IconButton
            aria-label={copied ? 'Copied!' : 'Copy to clipboard'}
            size="xs"
            variant="ghost"
            colorScheme={copied ? "green" : "gray"}
            onClick={handleCopy}
          >
            <FiCopy />
          </IconButton>
        </Flex>
        <Box overflow="auto">
          <SyntaxHighlighter
            style={isDark ? oneDark : oneLight}
            language={language || 'text'}
            PreTag="div"
            customStyle={{ margin: 0, background: 'transparent', fontSize: '0.875rem' }}
          >
            {children}
          </SyntaxHighlighter>
        </Box>
      </Box>
    );
  };

  const { isOpen: showMetadata, onToggle: toggleMetadata } = useDisclosure();
  
  const userBg = 'blue.500';
  const assistantBg = 'white';
  const errorBg = 'red.50';
  
  return (
    <Flex
      justify={type === 'user' ? 'flex-end' : 'flex-start'}
      mb={4}
    >
      <Box
        maxW="80%"
        bg={isError ? errorBg : type === 'user' ? userBg : assistantBg}
        color={type === 'user' ? 'white' : isError ? 'red.800' : 'gray.800'}
        borderRadius="lg"
        p={4}
        shadow="sm"
        border={type === 'assistant' && !isError ? '1px' : 'none'}
        borderColor={type === 'assistant' && !isError ? 'gray.200' : 'transparent'}
      >
        {/* Message Header */}
        <Flex justify="space-between" align="center" mb={2}>
          <Text fontSize="sm" fontWeight="bold" opacity={0.8}>
            {type === 'user' ? 'You' : 'Claude'}
          </Text>
          <Text fontSize="xs" opacity={0.6}>
            {formatTime(timestamp)}
          </Text>
        </Flex>
        
        {/* Message Content */}
        <Box>
          {type === 'assistant' && !isError ? (
            <ReactMarkdown
              components={{
                code({ inline, className, children, ...props }: any) {
                  const match = /language-(\w+)/.exec(className || '');
                  const language = match ? match[1] : undefined;
                  
                  if (inline) {
                    return (
                      <Code 
                        px={1} 
                        py={0.5} 
                        bg="gray.100" 
                        color="gray.800" 
                        fontSize="sm" 
                        {...props}
                      >
                        {children}
                      </Code>
                    );
                  }
                  
                  return (
                    <CodeBlock language={language}>
                      {String(children).replace(/\n$/, '')}
                    </CodeBlock>
                  );
                },
                p: ({ children }) => <Text mb={2} lineHeight="1.6">{children}</Text>,
                h1: ({ children }) => <Text fontSize="xl" fontWeight="bold" mb={2}>{children}</Text>,
                h2: ({ children }) => <Text fontSize="lg" fontWeight="bold" mb={2}>{children}</Text>,
                h3: ({ children }) => <Text fontSize="md" fontWeight="bold" mb={1}>{children}</Text>,
                ul: ({ children }) => <Box as="ul" pl={4} mb={2}>{children}</Box>,
                ol: ({ children }) => <Box as="ol" pl={4} mb={2}>{children}</Box>,
                li: ({ children }) => <Text as="li" mb={1}>{children}</Text>,
              }}
            >
              {content}
            </ReactMarkdown>
          ) : (
            <Text 
              color={isError ? 'red.700' : 'inherit'} 
              lineHeight="1.6"
              whiteSpace="pre-wrap"
            >
              {content}
            </Text>
          )}
        </Box>

        {/* Metadata */}
        {metadata && (
          <Box mt={3}>
            <Box borderBottom="1px solid" borderColor="gray.300" mb={2} opacity={0.3} />
            <Button
              size="xs"
              variant="ghost"
              onClick={toggleMetadata}
              color={type === 'user' ? 'whiteAlpha.800' : 'gray.600'}
              _hover={{
                bg: type === 'user' ? 'whiteAlpha.200' : 'gray.100'
              }}
            >
              {showMetadata ? <FiChevronDown /> : <FiChevronRight />}
              Details
            </Button>
            
            {showMetadata && (
              <VStack align="stretch" gap={2} mt={2} fontSize="xs">
                {metadata.duration_ms !== undefined && (
                  <HStack justify="space-between">
                    <HStack>
                      <FiClock />
                      <Text>Duration:</Text>
                    </HStack>
                    <Text fontFamily="mono">
                      {formatDuration(metadata.duration_ms)}
                    </Text>
                  </HStack>
                )}
                
                {metadata.cost_usd !== undefined && (
                  <HStack justify="space-between">
                    <HStack>
                      <FiDollarSign />
                      <Text>Cost:</Text>
                    </HStack>
                    <Text fontFamily="mono">
                      {formatCost(metadata.cost_usd)}
                    </Text>
                  </HStack>
                )}
                
                {metadata.usage && (
                  <HStack justify="space-between">
                    <HStack>
                      <FiHash />
                      <Text>Tokens:</Text>
                    </HStack>
                    <Text fontFamily="mono">
                      {metadata.usage.input_tokens || 0} in / {metadata.usage.output_tokens || 0} out
                    </Text>
                  </HStack>
                )}
              </VStack>
            )}
          </Box>
        )}
      </Box>
    </Flex>
  );
};

export default MessageBubble;