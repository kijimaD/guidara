import React, { useRef } from "react";
import { Box, Button, HStack, Text, Icon } from "@chakra-ui/react";
import { FiSend } from "react-icons/fi";

interface InputBoxProps {
  value: string;
  onChange: (value: string) => void;
  onSend: (message: string) => void;
  disabled?: boolean;
  placeholder?: string;
}

const InputBox: React.FC<InputBoxProps> = React.memo(
  ({
    value,
    onChange,
    onSend,
    disabled = false,
    placeholder = "Type your message...",
  }) => {
    const textareaRef = useRef<HTMLTextAreaElement>(null);

    // Minimal state - only track composition
    const composingRef = useRef(false);

    // Hyper-optimized handlers - no dependencies, direct calls
    const handleInputChange = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
      onChange(e.target.value);
    };

    const handleSubmit = (e: React.FormEvent) => {
      e.preventDefault();
      if (value.trim() && !composingRef.current) {
        onSend(value);
        onChange("");
      }
    };

    const handleKeyDown = (e: React.KeyboardEvent) => {
      if (e.key === "Enter" && !e.shiftKey && !composingRef.current) {
        e.preventDefault();
        handleSubmit(e);
      }
    };

    const handleCompositionStart = () => {
      composingRef.current = true;
    };

    const handleCompositionEnd = () => {
      composingRef.current = false;
    };

    // Inline calculation - fastest possible
    const isButtonDisabled = !value.trim() || composingRef.current;

    return (
      <Box as="form" onSubmit={handleSubmit} w="full">
        <HStack gap={2} align="flex-end">
          <textarea
            ref={textareaRef}
            value={value}
            onChange={handleInputChange}
            onKeyDown={handleKeyDown}
            onCompositionStart={handleCompositionStart}
            onCompositionEnd={handleCompositionEnd}
            placeholder={placeholder}
            disabled={disabled}
            rows={2}
            style={{
              width: "100%",
              minHeight: "42px",
              maxHeight: "80px",
              resize: "none",
              padding: "8px 10px",
              fontSize: "14px",
              lineHeight: "1.4",
              border: "1px solid #d1d5db",
              borderRadius: "6px",
              backgroundColor: "white",
              outline: "none",
              fontFamily: "inherit",
              flex: 1,
              transition: "border-color 0.15s ease-in-out",
            }}
            onFocus={(e) => {
              e.target.style.borderColor = "#3b82f6";
              e.target.style.boxShadow = "0 0 0 1px #3b82f6";
            }}
            onBlur={(e) => {
              e.target.style.borderColor = "#d1d5db";
              e.target.style.boxShadow = "none";
            }}
          />
          <Button
            type="submit"
            disabled={isButtonDisabled}
            colorScheme="blue"
            size="sm"
            minW="42px"
            h="42px"
          >
            <Icon as={FiSend} />
          </Button>
        </HStack>
        <Text fontSize="xs" color="gray.500" mt={1} textAlign="center">
          Press Enter to send, Shift+Enter for new line
        </Text>
      </Box>
    );
  },
);

export default InputBox;
