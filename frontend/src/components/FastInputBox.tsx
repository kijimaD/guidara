import React, { useRef } from 'react';
import { FiSend } from 'react-icons/fi';

interface FastInputBoxProps {
  value: string;
  onChange: (value: string) => void;
  onSend: (message: string) => void;
  disabled?: boolean;
  placeholder?: string;
}

const FastInputBox: React.FC<FastInputBoxProps> = ({
  value,
  onChange,
  onSend,
  disabled = false,
  placeholder = 'Type your message...',
}) => {
  const composingRef = useRef(false);

  const handleInputChange = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    onChange(e.target.value);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (value.trim() && !disabled && !composingRef.current) {
      onSend(value);
      onChange('');
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey && !composingRef.current) {
      e.preventDefault();
      handleSubmit(e);
    }
  };

  return (
    <div style={{ width: '100%', padding: '16px', backgroundColor: 'white', borderTop: '1px solid #e2e8f0' }}>
      <form onSubmit={handleSubmit} style={{ display: 'flex', gap: '12px', alignItems: 'flex-end' }}>
        <textarea
          value={value}
          onChange={handleInputChange}
          onKeyDown={handleKeyDown}
          onCompositionStart={() => { composingRef.current = true; }}
          onCompositionEnd={() => { composingRef.current = false; }}
          placeholder={placeholder}
          disabled={disabled}
          rows={4}
          style={{
            flex: 1,
            height: '120px',
            resize: 'none',
            padding: '12px',
            fontSize: '16px',
            lineHeight: '1.5',
            border: '1px solid #d1d5db',
            borderRadius: '8px',
            backgroundColor: 'white',
            outline: 'none',
            fontFamily: 'system-ui, -apple-system, sans-serif',
            transition: 'border-color 0.15s ease-in-out',
          }}
          onFocus={(e) => {
            e.target.style.borderColor = '#3b82f6';
            e.target.style.boxShadow = '0 0 0 1px #3b82f6';
          }}
          onBlur={(e) => {
            e.target.style.borderColor = '#d1d5db';
            e.target.style.boxShadow = 'none';
          }}
        />
        <button
          type="submit"
          disabled={!value.trim() || disabled || composingRef.current}
          style={{
            minWidth: '60px',
            height: '60px',
            backgroundColor: (!value.trim() || disabled || composingRef.current) ? '#94a3b8' : '#3b82f6',
            color: 'white',
            border: 'none',
            borderRadius: '8px',
            fontSize: '16px',
            fontWeight: '500',
            cursor: (!value.trim() || disabled || composingRef.current) ? 'not-allowed' : 'pointer',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            transition: 'background-color 0.15s ease-in-out',
          }}
          onMouseOver={(e) => {
            if (!(!value.trim() || disabled || composingRef.current)) {
              e.currentTarget.style.backgroundColor = '#2563eb';
            }
          }}
          onMouseOut={(e) => {
            if (!(!value.trim() || disabled || composingRef.current)) {
              e.currentTarget.style.backgroundColor = '#3b82f6';
            }
          }}
        >
          {disabled ? '送信中...' : <FiSend size={20} />}
        </button>
      </form>
      <div style={{ textAlign: 'center', marginTop: '8px', fontSize: '12px', color: '#6b7280' }}>
        Press Enter to send, Shift+Enter for new line
      </div>
    </div>
  );
};

export default FastInputBox;