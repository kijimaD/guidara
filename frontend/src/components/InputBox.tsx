import React, { useState, useRef, useEffect } from 'react';
import {
  Box,
  Textarea,
  Button,
  HStack,
  Text,
  Spinner,
  Icon
} from '@chakra-ui/react';
import { FiSend } from 'react-icons/fi';

interface InputBoxProps {
  value: string;
  onChange: (value: string) => void;
  onSend: (message: string) => void;
  disabled?: boolean;
  placeholder?: string;
}

const InputBox: React.FC<InputBoxProps> = ({
  value,
  onChange,
  onSend,
  disabled = false,
  placeholder = 'Type your message...',
}) => {
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const [isComposing, setIsComposing] = useState(false);

  // Auto-resize textarea
  useEffect(() => {
    const textarea = textareaRef.current;
    if (textarea) {
      textarea.style.height = 'auto';
      textarea.style.height = Math.min(textarea.scrollHeight, 200) + 'px';
    }
  }, [value]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (value.trim() && !disabled && !isComposing) {
      onSend(value);
      onChange('');
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey && !isComposing) {
      e.preventDefault();
      handleSubmit(e);
    }
  };

  const handleCompositionStart = () => {
    setIsComposing(true);
  };

  const handleCompositionEnd = () => {
    setIsComposing(false);
  };

  return (
    <Box as="form" onSubmit={handleSubmit} w="full">
      <HStack gap={3} align="flex-end">
        <Textarea
          ref={textareaRef}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          onKeyDown={handleKeyDown}
          onCompositionStart={handleCompositionStart}
          onCompositionEnd={handleCompositionEnd}
          placeholder={placeholder}
          disabled={disabled}
          resize="none"
          minH="44px"
          maxH="200px"
          rows={1}
          bg="white"
          border="1px"
          borderColor="gray.300"
          _focus={{
            borderColor: 'blue.500',
            boxShadow: '0 0 0 1px var(--chakra-colors-blue-500)',
          }}
          _disabled={{
            opacity: 0.6,
            cursor: 'not-allowed'
          }}
          flex="1"
        />
        <Button
          type="submit"
          disabled={!value.trim() || disabled || isComposing}
          colorScheme="blue"
          size="md"
          minW="44px"
          h="44px"
        >
          {disabled ? (
            <Spinner size="sm" />
          ) : (
            <Icon as={FiSend} />
          )}
        </Button>
      </HStack>
      <Text fontSize="xs" color="gray.500" mt={2} textAlign="center">
        Press Enter to send, Shift+Enter for new line
      </Text>
    </Box>
  );
};

export default InputBox;