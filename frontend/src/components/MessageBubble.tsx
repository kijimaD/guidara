import React, { useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
import { oneLight, oneDark } from 'react-syntax-highlighter/dist/esm/styles/prism';
import './MessageBubble.css';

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
  const [showMetadata, setShowMetadata] = useState(false);
  const [isDark] = useState(false); // TODO: Get from theme context

  const formatTime = (date: Date): string => {
    return date.toLocaleTimeString('en-US', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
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
      <div className="code-block">
        <div className="code-header">
          <span className="code-language">{language || 'text'}</span>
          <button
            className={`copy-button ${copied ? 'copied' : ''}`}
            onClick={handleCopy}
            title={copied ? 'Copied!' : 'Copy to clipboard'}
          >
            {copied ? '✓' : '📋'}
          </button>
        </div>
        <SyntaxHighlighter
          style={isDark ? oneDark : oneLight}
          language={language || 'text'}
          PreTag="div"
        >
          {children}
        </SyntaxHighlighter>
      </div>
    );
  };

  return (
    <div className={`message-bubble ${type} ${isError ? 'error' : ''}`}>
      <div className="message-header">
        <span className="message-sender">
          {type === 'user' ? 'You' : 'Claude'}
        </span>
        <span className="message-timestamp">
          {formatTime(timestamp)}
        </span>
      </div>
      
      <div className="message-content">
        {type === 'assistant' && !isError ? (
          <ReactMarkdown
            components={{
              code({ inline, className, children, ...props }: any) {
                const match = /language-(\w+)/.exec(className || '');
                const language = match ? match[1] : undefined;
                
                if (inline) {
                  return (
                    <code className="inline-code" {...props}>
                      {children}
                    </code>
                  );
                }
                
                return (
                  <CodeBlock language={language}>
                    {String(children).replace(/\n$/, '')}
                  </CodeBlock>
                );
              },
            }}
          >
            {content}
          </ReactMarkdown>
        ) : (
          <div className={`message-text ${isError ? 'error-text' : ''}`}>
            {content}
          </div>
        )}
      </div>

      {metadata && (
        <div className="message-footer">
          <button
            className="metadata-toggle"
            onClick={() => setShowMetadata(!showMetadata)}
          >
            {showMetadata ? '▼' : '▶'} Details
          </button>
          
          {showMetadata && (
            <div className="message-metadata">
              {metadata.duration_ms !== undefined && (
                <div className="metadata-item">
                  <span className="metadata-label">Duration:</span>
                  <span className="metadata-value">
                    {formatDuration(metadata.duration_ms)}
                  </span>
                </div>
              )}
              
              {metadata.cost_usd !== undefined && (
                <div className="metadata-item">
                  <span className="metadata-label">Cost:</span>
                  <span className="metadata-value">
                    {formatCost(metadata.cost_usd)}
                  </span>
                </div>
              )}
              
              {metadata.usage && (
                <div className="metadata-item">
                  <span className="metadata-label">Tokens:</span>
                  <span className="metadata-value">
                    {metadata.usage.input_tokens || 0} in / {metadata.usage.output_tokens || 0} out
                  </span>
                </div>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export default MessageBubble;