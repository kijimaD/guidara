import React, { useState, useMemo, useCallback } from "react";
import ReactMarkdown from "react-markdown";
import { Prism as SyntaxHighlighter } from "react-syntax-highlighter";
import {
  oneLight,
  oneDark,
} from "react-syntax-highlighter/dist/esm/styles/prism";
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
} from "@chakra-ui/react";
import {
  FiCopy,
  FiChevronDown,
  FiChevronRight,
  FiClock,
  FiHash,
} from "react-icons/fi";

interface MessageMetadata {
  duration_ms?: number;
  usage?: {
    input_tokens?: number;
    output_tokens?: number;
  };
}

interface MessageBubbleProps {
  type: "user" | "assistant";
  content: string;
  timestamp: Date;
  isError?: boolean;
  metadata?: MessageMetadata;
}

const MessageBubble: React.FC<MessageBubbleProps> = React.memo(
  ({ type, content, timestamp, isError = false, metadata }) => {
    const [isDark] = useState(false); // TODO: Get from theme context

    // Message display details are logged by backend

    const formattedTime = useMemo(() => {
      try {
        const dateObj =
          timestamp instanceof Date ? timestamp : new Date(timestamp);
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
    }, [timestamp]);

    const formatDuration = useCallback((ms: number): string => {
      if (ms < 1000) return `${ms}ms`;
      return `${(ms / 1000).toFixed(1)}s`;
    }, []);

    const CodeBlock = React.memo(
      ({ language, children }: { language?: string; children: string }) => {
        const [copied, setCopied] = useState(false);

        const handleCopy = useCallback(async () => {
          try {
            await navigator.clipboard.writeText(children);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
          } catch (err) {
            console.error("Failed to copy:", err);
          }
        }, [children]);

        return (
          <Box
            border="1px"
            borderColor="gray.200"
            borderRadius="md"
            overflow="hidden"
            my={2}
            maxW="100%"
          >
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
                {language || "text"}
              </Badge>
              <IconButton
                aria-label={copied ? "Copied!" : "Copy to clipboard"}
                size="xs"
                variant="ghost"
                colorScheme={copied ? "green" : "gray"}
                onClick={handleCopy}
              >
                <FiCopy />
              </IconButton>
            </Flex>
            <Box overflowX="auto" maxW="100%">
              <SyntaxHighlighter
                style={isDark ? oneDark : oneLight}
                language={language || "text"}
                PreTag="div"
                customStyle={{
                  margin: 0,
                  background: "transparent",
                  fontSize: "0.875rem",
                  maxWidth: "100%",
                  whiteSpace: "pre",
                }}
                wrapLines={false}
                wrapLongLines={false}
              >
                {children}
              </SyntaxHighlighter>
            </Box>
          </Box>
        );
      },
    );

    const { isOpen: showMetadata, onToggle: toggleMetadata } = useDisclosure();

    const userBg = "blue.500";
    const assistantBg = "white";
    const errorBg = "red.50";

    // Memoize ReactMarkdown components to prevent re-creation on every render
    const markdownComponents = useMemo(
      () =>
        ({
          code({ inline, className, children, ...props }: any) {
            const match = /language-(\w+)/.exec(className || "");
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
                {String(children).replace(/\n$/, "")}
              </CodeBlock>
            );
          },
          p: (props: any) => (
            <Text mb={2} fontSize={{ base: "xs", md: "sm" }}>
              {props.children}
            </Text>
          ),
          h1: (props: any) => (
            <Text fontSize="xl" fontWeight="bold" mb={2}>
              {props.children}
            </Text>
          ),
          h2: (props: any) => (
            <Text fontSize="lg" fontWeight="bold" mb={2}>
              {props.children}
            </Text>
          ),
          h3: (props: any) => (
            <Text fontSize="md" fontWeight="bold" mb={1}>
              {props.children}
            </Text>
          ),
          ul: (props: any) => (
            <Box as="ul" pl={4} mb={2}>
              {props.children}
            </Box>
          ),
          ol: (props: any) => (
            <Box as="ol" pl={4} mb={2}>
              {props.children}
            </Box>
          ),
          li: (props: any) => (
            <Text as="li" mb={1} fontSize={{ base: "xs", md: "sm" }}>
              {props.children}
            </Text>
          ),
        }) as any,
      [CodeBlock],
    );

    return (
      <Flex justify="flex-start" mb={4}>
        <Box
          maxW={{ base: "100%", md: "80%" }}
          minW="0"
          bg={isError ? errorBg : type === "user" ? userBg : assistantBg}
          color={type === "user" ? "white" : isError ? "red.800" : "gray.800"}
          borderRadius="lg"
          p={{ base: 3, md: 4 }}
          shadow="sm"
          border={type === "assistant" && !isError ? "1px" : "none"}
          borderColor={
            type === "assistant" && !isError ? "gray.200" : "transparent"
          }
          overflow="hidden"
          wordBreak="break-word"
        >
          {/* Message Header */}
          <Flex justify="space-between" align="center" mb={2}>
            <Text fontSize={{ base: "xs", md: "sm" }} fontWeight="bold" opacity={0.8}>
              {type === "user" ? "You" : "Claude"}
            </Text>
            <Text fontSize={{ base: "2xs", md: "xs" }} opacity={0.6}>
              {formattedTime}
            </Text>
          </Flex>

          {/* Message Content */}
          <Box>
            {type === "assistant" && !isError ? (
              <ReactMarkdown components={markdownComponents}>
                {content}
              </ReactMarkdown>
            ) : (
              <Text
                color={isError ? "red.700" : "inherit"}
                lineHeight="1.6"
                whiteSpace="pre-wrap"
                fontSize={{ base: "xs", md: "sm" }}
              >
                {content}
              </Text>
            )}
          </Box>

          {/* Metadata */}
          {metadata && (
            <Box mt={3}>
              <Box
                borderBottom="1px solid"
                borderColor="gray.300"
                mb={2}
                opacity={0.3}
              />
              <Button
                size="xs"
                variant="ghost"
                onClick={toggleMetadata}
                color={type === "user" ? "whiteAlpha.800" : "gray.600"}
                _hover={{
                  bg: type === "user" ? "whiteAlpha.200" : "gray.100",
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

                  {metadata.usage && (
                    <HStack justify="space-between">
                      <HStack>
                        <FiHash />
                        <Text>Tokens:</Text>
                      </HStack>
                      <Text fontFamily="mono">
                        {metadata.usage.input_tokens || 0} in /{" "}
                        {metadata.usage.output_tokens || 0} out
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
  },
);

MessageBubble.displayName = "MessageBubble";

export default MessageBubble;
