import React from 'react';
import './LoadingIndicator.css';

interface LoadingIndicatorProps {
  text?: string;
}

const LoadingIndicator: React.FC<LoadingIndicatorProps> = ({ 
  text = 'Claude is thinking...' 
}) => {
  return (
    <div className="loading-indicator message-bubble assistant">
      <div className="message-header">
        <span className="message-sender">Claude</span>
        <span className="message-timestamp">
          {new Date().toLocaleTimeString('en-US', {
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit',
          })}
        </span>
      </div>
      
      <div className="message-content">
        <div className="loading-content">
          <div className="loading-dots">
            <div className="dot"></div>
            <div className="dot"></div>
            <div className="dot"></div>
          </div>
          <span className="loading-text">{text}</span>
        </div>
      </div>
    </div>
  );
};

export default LoadingIndicator;