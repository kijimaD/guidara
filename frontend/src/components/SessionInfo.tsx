import React, { useState } from 'react';
import type { Session } from '../types/api';
import './SessionInfo.css';

interface SessionInfoProps {
  session?: Session;
  onNewSession: () => void;
  projectName: string;
  workingDir: string;
  onProjectNameChange: (name: string) => void;
  onWorkingDirChange: (dir: string) => void;
}

const SessionInfo: React.FC<SessionInfoProps> = ({
  session,
  onNewSession,
  projectName,
  workingDir,
  onProjectNameChange,
  onWorkingDirChange,
}) => {
  const [showSettings, setShowSettings] = useState(false);

  const formatCost = (usd: number): string => {
    if (usd === 0) return '$0.00';
    if (usd < 0.01) return `$${usd.toFixed(4)}`;
    return `$${usd.toFixed(3)}`;
  };

  const formatDate = (date: Date): string => {
    return date.toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  return (
    <div className="session-info">
      <div className="session-main">
        {session ? (
          <div className="session-active">
            <div className="session-title">
              <h3>{session.projectName || 'Untitled Session'}</h3>
              <span className="session-id">#{session.id.split('-')[0]}</span>
            </div>
            <div className="session-stats">
              <div className="stat">
                <span className="stat-label">Turns:</span>
                <span className="stat-value">{session.totalTurns}</span>
              </div>
              <div className="stat">
                <span className="stat-label">Cost:</span>
                <span className="stat-value">{formatCost(session.totalCost)}</span>
              </div>
              <div className="stat">
                <span className="stat-label">Started:</span>
                <span className="stat-value">{formatDate(session.createdAt)}</span>
              </div>
            </div>
            <div className="session-working-dir">
              <span className="working-dir-label">📁</span>
              <span className="working-dir-path">{session.workingDir}</span>
            </div>
          </div>
        ) : (
          <div className="session-inactive">
            <div className="no-session">
              <h3>No Active Session</h3>
              <p>Start a new conversation with Claude Code</p>
            </div>
          </div>
        )}

        <div className="session-actions">
          <button
            className="action-button new-session"
            onClick={onNewSession}
            title="Start new session"
          >
            ✨ New
          </button>
          <button
            className={`action-button settings ${showSettings ? 'active' : ''}`}
            onClick={() => setShowSettings(!showSettings)}
            title="Session settings"
          >
            ⚙️ Settings
          </button>
        </div>
      </div>

      {showSettings && (
        <div className="session-settings">
          <div className="settings-group">
            <label className="setting-label">
              Project Name:
              <input
                type="text"
                value={projectName}
                onChange={(e) => onProjectNameChange(e.target.value)}
                placeholder="My Project"
                className="setting-input"
              />
            </label>
          </div>
          
          <div className="settings-group">
            <label className="setting-label">
              Working Directory:
              <input
                type="text"
                value={workingDir}
                onChange={(e) => onWorkingDirChange(e.target.value)}
                placeholder="/path/to/project"
                className="setting-input"
              />
            </label>
          </div>
          
          <div className="settings-help">
            <p>💡 <strong>Tips:</strong></p>
            <ul>
              <li>Set a project name to organize your sessions</li>
              <li>Working directory determines where Claude Code runs commands</li>
              <li>Use absolute paths for working directory</li>
            </ul>
          </div>
        </div>
      )}
    </div>
  );
};

export default SessionInfo;