import React, { useRef, useState, useEffect } from "react";
import { FiSend } from "react-icons/fi";

interface FastInputBoxProps {
  value: string;
  onChange: (value: string) => void;
  onSend: (message: string) => void;
  onBlur?: () => void;
  disabled?: boolean;
  placeholder?: string;
  queueCount?: number; // キューに待機中のメッセージ数
}

const FastInputBox: React.FC<FastInputBoxProps> = ({
  value,
  onChange,
  onSend,
  onBlur,
  disabled = false,
  placeholder = "Type your message...",
  queueCount = 0,
}) => {
  const composingRef = useRef(false);
  const [isMobile, setIsMobile] = useState(false);

  // モバイル判定
  useEffect(() => {
    const checkIsMobile = () => {
      setIsMobile(window.innerWidth < 768);
    };
    
    checkIsMobile();
    window.addEventListener('resize', checkIsMobile);
    
    return () => window.removeEventListener('resize', checkIsMobile);
  }, []);

  const handleInputChange = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    onChange(e.target.value);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (value.trim() && !composingRef.current) {
      onSend(value);
      // onSendの実装側で入力クリアを行うため、ここでは呼ばない
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && !e.shiftKey && !composingRef.current) {
      e.preventDefault();
      handleSubmit(e);
    }
  };

  return (
    <div style={{ width: "100%", backgroundColor: "white" }}>
      <form
        onSubmit={handleSubmit}
        style={{ display: "flex", gap: isMobile ? "8px" : "12px", alignItems: "flex-end" }}
      >
        <textarea
          value={value}
          onChange={handleInputChange}
          onKeyDown={handleKeyDown}
          onCompositionStart={() => {
            composingRef.current = true;
          }}
          onCompositionEnd={() => {
            composingRef.current = false;
          }}
          placeholder={placeholder}
          disabled={disabled}
          rows={2}
          style={{
            flex: 1,
            height: isMobile ? "48px" : "60px",
            resize: "none",
            padding: isMobile ? "8px 12px" : "12px",
            fontSize: "16px", // モバイルでズーム防止のため16px固定
            lineHeight: "1.5",
            border: "1px solid #d1d5db",
            borderRadius: isMobile ? "6px" : "8px",
            backgroundColor: "white",
            outline: "none",
            fontFamily: "system-ui, -apple-system, sans-serif",
            transition: "border-color 0.15s ease-in-out",
            WebkitAppearance: "none", // iOS Safari用
            boxSizing: "border-box",
          }}
          onFocus={(e) => {
            e.target.style.borderColor = "#3b82f6";
            e.target.style.boxShadow = "0 0 0 1px #3b82f6";
          }}
          onBlur={(e) => {
            e.target.style.borderColor = "#d1d5db";
            e.target.style.boxShadow = "none";
            onBlur?.();
          }}
        />
        <button
          type="submit"
          disabled={!value.trim() || composingRef.current}
          style={{
            minWidth: isMobile ? "48px" : "60px",
            height: isMobile ? "48px" : "60px",
            backgroundColor:
              !value.trim() || composingRef.current ? "#94a3b8" : "#3b82f6",
            color: "white",
            border: "none",
            borderRadius: isMobile ? "6px" : "8px",
            fontSize: "16px",
            fontWeight: "500",
            cursor:
              !value.trim() || composingRef.current ? "not-allowed" : "pointer",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            transition: "background-color 0.15s ease-in-out",
            WebkitTapHighlightColor: "transparent", // タップハイライト除去
            touchAction: "manipulation", // タップ遅延除去
          }}
          onMouseOver={(e) => {
            if (!(!value.trim() || composingRef.current)) {
              e.currentTarget.style.backgroundColor = "#2563eb";
            }
          }}
          onMouseOut={(e) => {
            if (!(!value.trim() || composingRef.current)) {
              e.currentTarget.style.backgroundColor = "#3b82f6";
            }
          }}
        >
          <FiSend size={isMobile ? 16 : 20} />
        </button>
      </form>
      <div style={{ 
        textAlign: "center", 
        fontSize: isMobile ? "11px" : "12px", 
        color: "#6b7280",
        marginTop: "4px",
        padding: isMobile ? "0 4px" : "0"
      }}>
        {queueCount > 0 ? (
          <span>{queueCount}件のメッセージが待機中</span>
        ) : (
          isMobile ? "タップして送信" : "Press Enter to send, Shift+Enter for new line"
        )}
      </div>
    </div>
  );
};

export default FastInputBox;
